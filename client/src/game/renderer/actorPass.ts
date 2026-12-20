import { Container, Graphics, Sprite, Text, TextStyle } from 'pixi.js';
import { getOrLoadCircularPortrait, type SpriteRegistry } from '../assets';
import type { ActorView } from '../types';
import { MAP_SIZE, formatShortStatus, wrapCoord, wrapDelta } from './math';
import { SpritePool, TextPool, setTextIfChanged, setTintIfChanged, type PoolStats } from './objectPool';
import { drawActorAuraLayer } from './actorAuraDraw';
import type { SmoothedPos } from './vfxDraw';
import type { ActorMotionSample } from './combatFxPass';

interface ActorRenderState {
  portrait: Sprite | null;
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
  ): void {
    aliveScratch.clear();
    this.groundGfx.clear();
    this.hudGfx.clear();
    this.screenActorCount = 0;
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

      // Layer 12c: HP bar & Damage Control ('h') cap notch
      const barW = Math.max(38, radiusPx * 2.4);
      const barY = sy - radiusPx - 9;
      this.hudGfx.rect(sx - barW * 0.5, barY, barW, 5).fill({ color: 0x090d16, alpha: rootAlpha });
      if (isSelf) {
        const pct = Math.max(0, Math.min(1, a.hp / Math.max(1, a.maxHp)));
        this.hudGfx.rect(sx - barW * 0.5, barY, barW * pct, 5).fill({ color: 0x4ade80, alpha: rootAlpha });
      } else {
        const col = a.hpState === '生命危险' ? 0xef4444 : a.hpState === '伤痕累累' ? 0xf59e0b : 0x38bdf8;
        const wRatio = a.hpState === '生命危险' ? 0.25 : a.hpState === '伤痕累累' ? 0.6 : 1.0;
        this.hudGfx.rect(sx - barW * 0.5, barY, barW * wRatio, 5).fill({ color: col, alpha: rootAlpha });
      }
      if (((a.barrierMask ?? 0) & 4) !== 0) {
        const tickX = sx + barW * 0.18;
        this.hudGfx.moveTo(tickX, barY - 1.5).lineTo(tickX, barY + 6.5).stroke({ color: 0xfacc15, width: 1.8, alpha: 0.95 * rootAlpha });
      }

      // Layer 12d: Shared-style pooled nameplates & status tags with dirty guards
      const labelScale = isSelf ? 1 : 10 / 11;
      const tierPrefix = isMate ? '[队]' : a.tier === 'boss' ? '★' : a.tier === 'artisan' ? '◆' : a.tier === 'hologram' ? '◈' : '';
      const npcRoleTag = a.isBot && a.npcTypeName ? ` [${a.npcTypeName}]` : '';
      st.label.position.set(sx, barY - 3);
      st.label.scale.set(labelScale, labelScale);
      st.label.alpha = rootAlpha;
      setTintIfChanged(st.label, 0xf1f5f9);
      setTextIfChanged(st.label, `${tierPrefix}${a.name}${npcRoleTag}`);

      const shortSt = formatShortStatus(a);
      if (shortSt) {
        st.statusLabel.visible = true;
        st.statusLabel.position.set(sx, sy + radiusPx + 4);
        st.statusLabel.scale.set(labelScale, labelScale);
        st.statusLabel.alpha = rootAlpha;
        setTintIfChanged(st.statusLabel, 0xf87171);
        setTextIfChanged(st.statusLabel, shortSt);
      } else if (st.statusLabel.visible) {
        st.statusLabel.visible = false;
      }
    }

    for (const [id, st] of this.states.entries()) {
      if (!aliveScratch.has(id)) {
        if (st.portrait) {
          this.portraitPool.release(st.portrait);
        }
        this.labelPool.release(st.label);
        this.statusPool.release(st.statusLabel);
        this.states.delete(id);
      }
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
      this.labelPool.release(st.label);
      this.statusPool.release(st.statusLabel);
    }
    this.states.clear();
    this.screenActors.length = 0;
    this.screenActorCount = 0;
    this.portraitPool.clear();
    this.labelPool.clear();
    this.statusPool.clear();
  }
}
