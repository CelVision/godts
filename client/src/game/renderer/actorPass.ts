import { Container, Graphics, Sprite, Text, TextStyle } from 'pixi.js';
import { getOrLoadCircularPortrait, type SpriteRegistry } from '../assets';
import { getOrLoadCustomTexture, resolveWorldOnlyAssetUrl } from '../itemArtRegistry';
import type { ActorView } from '../types';
import { MAP_SIZE, formatShortStatus, wrapCoord, wrapDelta } from './math';
import { SpritePool, TextPool, setTextIfChanged, setTintIfChanged, type PoolStats } from './objectPool';
import { drawActorAuraLayer } from './actorAuraDraw';
import type { FieldLabels } from './fieldLabels';
import type { SmoothedPos } from './vfxDraw';
import type { ActorMotionSample } from './combatFxPass';

interface ActorRenderState {
  portrait: Sprite | null;
  heldWeapon: Sprite | null;
  label: Text;
  statusLabel: Text;
  smoothed: SmoothedPos;
  history: Array<{ tick: number; x: number; y: number }>;
  lastSampleTick: number;
  moveYaw: number;
  moveIdleSec: number;
}

interface ScreenActorHit {
  actor: ActorView;
  sx: number;
  sy: number;
  r: number;
}

/**
 * Split-Layer batched actor render pass:
 *   1. `actorGroundGfx`     — club/tier/aura/status rings, aim wedge, windup halo, barrier, shield flash
 *   2. `actorPortraitLayer` — flat SpritePool of offscreen-baked circular portraits (ZERO WebGL Stencil masks)
 *   3. `actorHudGfx`        — HP bar background, fill, and Damage Control ('h') cap notch
 *   4. `actorLabelLayer`    — shared-style TextPool nameplates and status badges with dirty guards
 */
export class ActorPass {
  private readonly portraitPool: SpritePool;
  private readonly heldWeaponPool: SpritePool;
  private readonly labelPool: TextPool;
  private readonly statusPool: TextPool;
  private readonly states = new Map<number, ActorRenderState>();
  private readonly screenActors: ScreenActorHit[] = [];
  private screenActorCount = 0;
  private dpr = 1;

  constructor(
    private readonly groundGfx: Graphics,
    portraitLayer: Container,
    private readonly hudGfx: Graphics,
    labelLayer: Container,
  ) {
    this.portraitPool = new SpritePool(portraitLayer, 96);
    this.heldWeaponPool = new SpritePool(portraitLayer, 32);
    const labelStyle = new TextStyle({
      fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
      fontSize: 11,
      fill: 0xffffff,
      stroke: { color: 0x020617, width: 2.5 },
    });
    const statusStyle = new TextStyle({
      fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
      fontSize: 11,
      fontWeight: 'bold',
      fill: 0xffffff,
      stroke: { color: 0x020617, width: 2.5 },
    });
    this.labelPool = new TextPool(labelLayer, labelStyle, () => this.dpr, 96);
    this.statusPool = new TextPool(labelLayer, statusStyle, () => this.dpr, 96);
  }

  setDpr(dpr: number): void {
    this.dpr = Math.min(2, Math.max(1, dpr));
  }

  resetHistory(): void {
    for (const st of this.states.values()) {
      st.history.length = 0;
      st.lastSampleTick = -1;
      st.moveIdleSec = 1;
    }
  }

  getMotion(actor: ActorView): ActorMotionSample {
    const st = this.states.get(actor.id);
    return {
      x: st ? st.smoothed.x : actor.x,
      y: st ? st.smoothed.y : actor.y,
      moveYaw: st ? st.moveYaw : actor.aimYaw,
      isMoving: st ? st.moveIdleSec < 0.09 : true,
    };
  }

  populateScreenPos(out: Map<number, { sx: number; sy: number }>, selfId: number, sxSelf: number, sySelf: number): void {
    out.clear();
    out.set(selfId, { sx: sxSelf, sy: sySelf });
    for (let i = 0; i < this.screenActorCount; i++) {
      const entry = this.screenActors[i];
      out.set(entry.actor.id, { sx: entry.sx, sy: entry.sy });
    }
  }

  hitTestEnemyAtScreen(px: number, py: number): ActorView | null {
    let best: ActorView | null = null;
    let bestD2 = Infinity;
    for (let i = 0; i < this.screenActorCount; i++) {
      const entry = this.screenActors[i];
      const hitR = entry.r + 12;
      const dx = px - entry.sx;
      const dy = py - entry.sy;
      const d2 = dx * dx + dy * dy;
      if (d2 <= hitR * hitR && d2 < bestD2) {
        bestD2 = d2;
        best = entry.actor;
      }
    }
    return best;
  }

  getPoolStats(): Record<string, PoolStats> {
    return {
      actors: { active: this.states.size, pooled: 0, created: this.states.size },
      actorPortraits: this.portraitPool.getStats(),
      actorLabels: this.labelPool.getStats(),
      actorStatuses: this.statusPool.getStats(),
    };
  }

  render(
    actors: readonly ActorView[],
    reg: SpriteRegistry,
    snapTick: number,
    interpTick: number,
    dtSec: number,
    nowMs: number,
    selfId: number,
    selfTeamId: string,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    aliveScratch: Set<number>,
    labels?: FieldLabels,
  ): void {
    aliveScratch.clear();
    this.groundGfx.clear();
    this.hudGfx.clear();
    this.screenActorCount = 0;
    let localActor: ActorView | undefined;
    let localX = 0, localY = 0, localRadius = 0;
    const safeDt = Math.max(0.001, Math.min(0.1, dtSec));

    for (let i = 0; i < actors.length; i++) {
      const a = actors[i];
      aliveScratch.add(a.id);
      const isSelf = a.id === selfId;

      let st = this.states.get(a.id);
      if (!st) {
        const label = this.labelPool.acquire();
        label.anchor.set(0.5, 1);
        const statusLabel = this.statusPool.acquire();
        statusLabel.anchor.set(0.5, 0);
        st = {
          portrait: null,
          heldWeapon: null,
          label,
          statusLabel,
          smoothed: { x: a.x, y: a.y },
          history: [{ tick: snapTick, x: a.x, y: a.y }],
          lastSampleTick: snapTick,
          moveYaw: a.aimYaw,
          moveIdleSec: 1,
        };
        this.states.set(a.id, st);
      }

      const prevSmoothX = st.smoothed.x;
      const prevSmoothY = st.smoothed.y;
      if (isSelf) {
        st.smoothed.x = a.x;
        st.smoothed.y = a.y;
      } else {
        this.updateRemoteInterp(st, a, snapTick, interpTick);
      }

      this.updateMoveYaw(st, a, isSelf, prevSmoothX, prevSmoothY, safeDt);

      const sx = toScreenX(st.smoothed.x);
      const sy = toScreenY(st.smoothed.y);
      const radiusPx = Math.max(11, (a.radiusM || 0.45) * ppm * 1.28);

      if (!isSelf) {
        let hit = this.screenActors[this.screenActorCount];
        if (!hit) {
          hit = { actor: a, sx, sy, r: radiusPx };
          this.screenActors.push(hit);
        } else {
          hit.actor = a;
          hit.sx = sx;
          hit.sy = sy;
          hit.r = radiusPx;
        }
        this.screenActorCount++;
      }

      const isMate = !isSelf && !!selfTeamId && a.teamId === selfTeamId;
      const phaseLeft = a.phaseLeft ?? 0;
      const windupPct = a.phaseWindupPct ?? 0;
      const isEnemyMaterializingGhost = !isSelf && !isMate && phaseLeft > 0;
      let rootAlpha = a.invulnerable ? 0.38 : a.stealth ? 0.45 : 1.0;
      if (isEnemyMaterializingGhost) {
        const ghostFrac = Math.max(0, Math.min(1, 1 - phaseLeft / 0.5));
        rootAlpha = 0.16 + 0.46 * ghostFrac;
      } else if (phaseLeft > 0) {
        rootAlpha = phaseLeft <= 0.5 ? 0.52 : 0.35;
      }

      // Layer 12a: Ground rings, aura, phase halo, barrier, aim wedge (alpha synced to rootAlpha)
      drawActorAuraLayer(this.groundGfx, {
        actor: a,
        sx,
        sy,
        radiusPx,
        isSelf,
        isMate,
        phaseLeft,
        windupPct,
        moveYaw: st.moveYaw,
        moveIdleSec: st.moveIdleSec,
        alpha: rootAlpha,
        nowMs,
        ppm,
      });

      // Layer 12b: Flat circular-baked portrait Sprite (ZERO Stencil masks)
      const pTex = getOrLoadCircularPortrait(reg, a.avatar, this.dpr);
      if (pTex) {
        if (!st.portrait) {
          st.portrait = this.portraitPool.acquire(pTex);
          st.portrait.anchor.set(0.5);
        } else if (st.portrait.texture !== pTex) {
          st.portrait.texture = pTex;
        }
        const d = Math.max(16, (radiusPx - 2) * 2);
        st.portrait.visible = true;
        st.portrait.position.set(sx, sy);
        st.portrait.width = d;
        st.portrait.height = d;
        st.portrait.alpha = rootAlpha;
        setTintIfChanged(st.portrait, phaseLeft > 0 ? 0x93c5fd : 0xffffff);
      } else if (st.portrait) {
        st.portrait.visible = false;
      }

      // Layer 12b+: Top-down held weapon slot (rendered only when a dual_side_top worldAsset exists)
      const worldWepUrl = a.alive && a.weaponIconId ? resolveWorldOnlyAssetUrl({ iconId: a.weaponIconId }) : '';
      const worldWepTex = worldWepUrl ? getOrLoadCustomTexture(reg, worldWepUrl) : null;
      if (worldWepTex) {
        if (!st.heldWeapon) {
          st.heldWeapon = this.heldWeaponPool.acquire(worldWepTex);
          st.heldWeapon.anchor.set(0.22, 0.5);
        } else if (st.heldWeapon.texture !== worldWepTex) {
          st.heldWeapon.texture = worldWepTex;
        }
        const wepSize = Math.max(22, radiusPx * 2.15);
        const offsetPx = radiusPx * 0.62;
        st.heldWeapon.visible = true;
        st.heldWeapon.position.set(sx + Math.cos(a.aimYaw) * offsetPx, sy + Math.sin(a.aimYaw) * offsetPx);
        st.heldWeapon.width = wepSize;
        st.heldWeapon.height = wepSize;
        st.heldWeapon.rotation = a.aimYaw;
        st.heldWeapon.alpha = rootAlpha;
      } else if (st.heldWeapon) {
        st.heldWeapon.visible = false;
      }

      // Layer 12c: HP bar & Damage Control ('h') cap notch
      const bar = labels?.reserveActor(sx, sy, radiusPx);
      const barX = bar?.x ?? sx;
      const barW = Math.max(38, radiusPx * 2.4);
      const barY = bar?.y ?? sy - radiusPx - 9;
      this.hudGfx.rect(barX - barW * 0.5 - 1, barY - 1, barW + 2, 7).fill({ color: 0x090d16, alpha: rootAlpha });
      if (isSelf) {
        const pct = Math.max(0, Math.min(1, a.hp / Math.max(1, a.maxHp)));
        this.hudGfx.rect(barX - barW * 0.5, barY, barW * pct, 5).fill({ color: pct <= 0.25 ? 0xff7765 : 0x58dab1, alpha: rootAlpha });
      } else {
        const col = a.hpState === '生命危险' ? 0xef4444 : a.hpState === '伤痕累累' ? 0xf59e0b : 0x38bdf8;
        const wRatio = a.hpState === '生命危险' ? 0.25 : a.hpState === '伤痕累累' ? 0.6 : 1.0;
        this.hudGfx.rect(barX - barW * 0.5, barY, barW * wRatio, 5).fill({ color: col, alpha: rootAlpha });
      }
      if (((a.barrierMask ?? 0) & 4) !== 0) {
        const tickX = barX + barW * 0.18;
        this.hudGfx.moveTo(tickX, barY - 1.5).lineTo(tickX, barY + 6.5).stroke({ color: 0xfacc15, width: 1.8, alpha: 0.95 * rootAlpha });
      }

      st.label.alpha = rootAlpha;
      if (!labels) this.placeLabels(st, a, sx, sy, radiusPx, isSelf, isMate);
      else if (isSelf) {
        localActor = a;
        localX = sx;
        localY = sy;
        localRadius = radiusPx;
      }
    }

    // Reserve every portrait first. The local name gets first choice of remaining space.
    if (labels) {
      if (localActor) {
        this.placeLabels(this.states.get(selfId)!, localActor, localX, localY, localRadius, true, false, labels);
      }
      for (let i = 0; i < this.screenActorCount; i++) {
        const { actor, sx, sy, r } = this.screenActors[i];
        const st = this.states.get(actor.id)!;
        this.placeLabels(st, actor, sx, sy, r, false, !!selfTeamId && actor.teamId === selfTeamId, labels);
      }
    }

    for (const [id, st] of this.states.entries()) {
      if (!aliveScratch.has(id)) {
        if (st.portrait) {
          this.portraitPool.release(st.portrait);
        }
        if (st.heldWeapon) {
          this.heldWeaponPool.release(st.heldWeapon);
        }
        this.labelPool.release(st.label);
        this.statusPool.release(st.statusLabel);
        this.states.delete(id);
      } else if (labels && st.statusLabel.visible) {
        // Multi-status text is secondary to nearby portraits, bars and nameplates.
        const tag = st.statusLabel;
        tag.visible = labels.claim(tag.x, tag.y + 15, tag.text.length, 11);
      }
    }
  }

  private placeLabels(
    st: ActorRenderState, a: ActorView, x: number, y: number, r: number,
    self: boolean, mate: boolean, labels?: FieldLabels,
  ): void {
    const size = self ? 11 : 10;
    const prefix = mate ? '[队]' : a.tier === 'boss' ? '★' : a.tier === 'artisan' ? '◆' : a.tier === 'hologram' ? '◈' : '';
    const role = a.isBot && a.npcTypeName ? ' [' + a.npcTypeName + ']' : '';
    const name = prefix + a.name;
    let caption = name + role;
    let bottom = y - r - 13;
    let free = !labels || labels.claim(x, bottom, caption.length, size);
    if (labels && !free) {
      caption = name;
      if (role) free = labels.claim(x, bottom, name.length, size);
      if (!free) {
        bottom = y + r + size + 8;
        free = labels.claim(x, bottom, name.length, size);
        if (!free) {
          bottom += 10;
          free = labels.claim(x, bottom, name.length, size);
        }
      }
    }
    st.label.visible = free;
    if (free) {
      st.label.position.set(x, bottom);
      st.label.scale.set(size / 11);
      setTintIfChanged(st.label, self ? 0xfffaeb : mate ? 0x9beee7 : a.tier === 'boss' ? 0xffcc93 : 0xf1f5f9);
      setTextIfChanged(st.label, caption);
    }
    const status = formatShortStatus(a);
    st.statusLabel.visible = !!status;
    if (st.statusLabel.visible) {
      st.statusLabel.position.set(x, y + r + 4);
      st.statusLabel.scale.set(size / 11);
      st.statusLabel.alpha = st.label.alpha;
      setTintIfChanged(st.statusLabel, 0xff917f);
      setTextIfChanged(st.statusLabel, status);
    }
  }

  private updateRemoteInterp(st: ActorRenderState, a: ActorView, snapTick: number, interpTick: number): void {
    if (snapTick > st.lastSampleTick) {
      const lastSample = st.history[st.history.length - 1];
      if (lastSample) {
        const jx = wrapDelta(a.x - lastSample.x, MAP_SIZE);
        const jy = wrapDelta(a.y - lastSample.y, MAP_SIZE);
        if (Math.hypot(jx, jy) > 4.5) {
          st.history.length = 0;
        }
      }
      st.history.push({ tick: snapTick, x: a.x, y: a.y });
      st.lastSampleTick = snapTick;
      if (st.history.length > 12) {
        st.history.shift();
      }
    }

    const h = st.history;
    if (h.length === 0) {
      st.smoothed.x = a.x;
      st.smoothed.y = a.y;
    } else if (h.length === 1 || interpTick <= h[0].tick) {
      st.smoothed.x = h[0].x;
      st.smoothed.y = h[0].y;
    } else {
      const last = h[h.length - 1];
      if (interpTick >= last.tick) {
        const prev = h[h.length - 2];
        const span = Math.max(1, last.tick - prev.tick);
        const extraTicks = Math.min(1.5, interpTick - last.tick);
        const vxTick = wrapDelta(last.x - prev.x, MAP_SIZE) / span;
        const vyTick = wrapDelta(last.y - prev.y, MAP_SIZE) / span;
        st.smoothed.x = wrapCoord(last.x + vxTick * extraTicks, MAP_SIZE);
        st.smoothed.y = wrapCoord(last.y + vyTick * extraTicks, MAP_SIZE);
      } else {
        let s0 = h[0];
        let s1 = last;
        for (let hi = 0; hi < h.length - 1; hi++) {
          if (h[hi].tick <= interpTick && h[hi + 1].tick >= interpTick) {
            s0 = h[hi];
            s1 = h[hi + 1];
            break;
          }
        }
        const span = Math.max(1e-4, s1.tick - s0.tick);
        const t = Math.max(0, Math.min(1, (interpTick - s0.tick) / span));
        st.smoothed.x = wrapCoord(s0.x + wrapDelta(s1.x - s0.x, MAP_SIZE) * t, MAP_SIZE);
        st.smoothed.y = wrapCoord(s0.y + wrapDelta(s1.y - s0.y, MAP_SIZE) * t, MAP_SIZE);
      }
    }
  }

  private updateMoveYaw(st: ActorRenderState, a: ActorView, isSelf: boolean, prevX: number, prevY: number, safeDt: number): void {
    const mdx = wrapDelta(st.smoothed.x - prevX, MAP_SIZE);
    const mdy = wrapDelta(st.smoothed.y - prevY, MAP_SIZE);
    const mStep = Math.hypot(mdx, mdy);
    if (mStep > 0.002 && mStep < 4.5) {
      st.moveYaw = Math.atan2(mdy, mdx);
      st.moveIdleSec = 0;
      return;
    }
    st.moveIdleSec = Math.min(1, st.moveIdleSec + safeDt);
    if (!isSelf && st.history.length >= 2 && st.moveIdleSec > 0.08) {
      const prev = st.history[st.history.length - 2];
      const last = st.history[st.history.length - 1];
      const hdx = wrapDelta(last.x - prev.x, MAP_SIZE);
      const hdy = wrapDelta(last.y - prev.y, MAP_SIZE);
      const hStep = Math.hypot(hdx, hdy);
      if (hStep > 0.004 && hStep < 4.5) {
        st.moveYaw = Math.atan2(hdy, hdx);
        st.moveIdleSec = 0;
      }
    }
  }

  destroy(): void {
    for (const st of this.states.values()) {
      if (st.portrait) this.portraitPool.release(st.portrait);
      if (st.heldWeapon) this.heldWeaponPool.release(st.heldWeapon);
      this.labelPool.release(st.label);
      this.statusPool.release(st.statusLabel);
    }
    this.states.clear();
    this.screenActors.length = 0;
    this.screenActorCount = 0;
    this.portraitPool.clear();
    this.heldWeaponPool.clear();
    this.labelPool.clear();
    this.statusPool.clear();
  }
}
