import { Assets, Container, Graphics, Sprite, Text, TextStyle, type Texture } from 'pixi.js';
import { getWeaponSpriteMeta, resolveItemIconKey, type SpriteRegistry } from '../assets';
import type { GroundItemView, WorldSnapshot } from '../types';
import { CONTAINER_ASSET_MAP } from './containerAssetMap';
import { SpritePool, TextPool, setTextIfChanged, setTintIfChanged, type PoolStats } from './objectPool';
import { resolvePrefabTexture, type PrefabRegistry } from './prefabRegistry';

interface ChestEntry {
  sprite: Sprite;
  badge: Text;
}

interface CorpseEntry {
  sprite: Sprite | null;
  label: Text;
}

interface ItemEntry {
  sprite: Sprite | null;
  label: Text;
  groundRotation: number;
}

/**
 * Split-Layer batched render pass for chests, corpses, and sensed ground items.
 * Eliminates per-entity Containers, per-frame vector resets per node, and
 * unguarded TextStyle mutations (colors ride on GPU `tint` multiply).
 */
export class PropDevicePass {
  private readonly chestSpritePool: SpritePool;
  private readonly chestLabelPool: TextPool;
  private readonly chestEntries = new Map<number, ChestEntry>();

  private readonly corpseSpritePool: SpritePool;
  private readonly corpseLabelPool: TextPool;
  private readonly corpseEntries = new Map<number, CorpseEntry>();

  private readonly itemSpritePool: SpritePool;
  private readonly itemLabelPool: TextPool;
  private readonly itemEntries = new Map<number, ItemEntry>();
  private readonly containerTexCache = new Map<string, Texture | 'loading' | null>();

  private dpr = 1;

  /** Reports whether all requested container textures finished loading. */
  isSettled(): boolean {
    for (const v of this.containerTexCache.values()) {
      if (v === 'loading') return false;
    }
    return true;
  }

  private getContainerTexture(prefabId: string | undefined, activeState: boolean): Texture | null {
    if (!prefabId) return null;
    const entry = CONTAINER_ASSET_MAP[prefabId];
    if (!entry) return null;
    const path = entry.default ?? (activeState ? entry.active ?? entry.dormant : entry.dormant ?? entry.active);
    if (!path) return null;
    const cached = this.containerTexCache.get(path);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.containerTexCache.set(path, 'loading');
      void Assets.load<Texture>(path)
        .then((tex) => {
          this.containerTexCache.set(path, tex ?? null);
        })
        .catch(() => {
          this.containerTexCache.set(path, null);
        });
    }
    return null;
  }

  constructor(
    private readonly propGroundGfx: Graphics,
    propSpriteLayer: Container,
    propLabelLayer: Container,
    private readonly corpseGroundGfx: Graphics,
    corpseSpriteLayer: Container,
    corpseLabelLayer: Container,
    private readonly itemGroundGfx: Graphics,
    itemSpriteLayer: Container,
    itemLabelLayer: Container,
    private readonly prefabs: PrefabRegistry,
  ) {
    this.chestSpritePool = new SpritePool(propSpriteLayer, 64);
    this.chestLabelPool = new TextPool(
      propLabelLayer,
      new TextStyle({
        fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
        fontSize: 11,
        fontWeight: 'bold',
        fill: 0xffffff,
        stroke: { color: 0x020617, width: 3 },
      }),
      () => this.dpr,
      64,
    );

    this.corpseSpritePool = new SpritePool(corpseSpriteLayer, 64);
    this.corpseLabelPool = new TextPool(
      corpseLabelLayer,
      new TextStyle({
        fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
        fontSize: 12,
        fill: 0xfca5a5,
        stroke: { color: 0x020617, width: 3 },
      }),
      () => this.dpr,
      64,
    );

    this.itemSpritePool = new SpritePool(itemSpriteLayer, 96);
    this.itemLabelPool = new TextPool(
      itemLabelLayer,
      new TextStyle({
        fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
        fontSize: 9.5,
        fill: 0xffffff,
        stroke: { color: 0x020617, width: 2 },
      }),
      () => this.dpr,
      96,
    );
  }

  setDpr(dpr: number): void {
    this.dpr = Math.min(2, Math.max(1, dpr));
  }

  getPoolStats(): Record<string, PoolStats> {
    return {
      chests: { active: this.chestEntries.size, pooled: 0, created: this.chestEntries.size },
      chestSprites: this.chestSpritePool.getStats(),
      corpses: { active: this.corpseEntries.size, pooled: 0, created: this.corpseEntries.size },
      corpseSprites: this.corpseSpritePool.getStats(),
      items: { active: this.itemEntries.size, pooled: 0, created: this.itemEntries.size },
      itemSprites: this.itemSpritePool.getStats(),
    };
  }

  syncChests(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    showDebugRings: boolean,
    activeScratch: Set<number>,
  ): void {
    activeScratch.clear();
    this.propGroundGfx.clear();
    const nearId = snap.nearChestId ?? 0;
    const chests = snap.chests ?? [];

    for (let i = 0; i < chests.length; i++) {
      const ch = chests[i];
      activeScratch.add(ch.id);
      const isLarge = (ch.tier || 'large') === 'large';
      const cnt = ch.itemCount ?? (ch.opened ? 0 : 1);
      const isNear = ch.id === nearId;
      const isDormant = Boolean(ch.dormant);
      const isLocked = Boolean(ch.locked) && !ch.opened;
      const progress = ch.searchProgress ?? 0;
      const depleted = !isDormant && ch.opened && cnt === 0;
      const sx = toScreenX(ch.x);
      const sy = toScreenY(ch.y);
      const fallbackPrefab = isLarge ? 'prop.chest_large' : 'prop.chest_small';
      const prefabDef = (ch.prefabId ? this.prefabs.get(ch.prefabId) : undefined) ?? this.prefabs.get(fallbackPrefab);
      const chestPart = prefabDef?.parts[0];
      const realContainerTex = this.getContainerTexture(ch.prefabId, !isDormant);
      const chestTex = realContainerTex ?? (chestPart ? resolvePrefabTexture(reg, chestPart.textureKey) : null) ?? reg.chestSupply;
      const colSpan = ch.colliderW && ch.colliderH ? Math.max(ch.colliderW, ch.colliderH) * 1.15 : 0;
      const size = realContainerTex
        ? Math.max(1.5, colSpan || (isLarge ? 2.1 : 1.75)) * ppm
        : (chestPart?.scale ?? (isLarge ? 1.75 : 1.2)) * ppm;
      const label = ch.label || (isLarge ? '稀有宝箱' : '补给箱');
      const verb = ch.verb || '开启';

      let entry = this.chestEntries.get(ch.id);
      if (!entry) {
        const sprite = this.chestSpritePool.acquire(chestTex);
        sprite.anchor.set(0.5);
        const badge = this.chestLabelPool.acquire();
        badge.anchor.set(0.5, 1);
        entry = { sprite, badge };
        this.chestEntries.set(ch.id, entry);
      } else if (chestTex && entry.sprite.texture !== chestTex) {
        entry.sprite.texture = chestTex;
      }

      entry.sprite.visible = Boolean(chestTex);
      entry.sprite.position.set(sx, sy);
      const furniture = !!(ch.visualW && ch.visualH && ch.colliderW && ch.colliderH);
      entry.sprite.width = furniture ? ch.visualW! * ppm : size;
      entry.sprite.height = furniture ? ch.visualH! * ppm : size;
      entry.sprite.alpha = depleted ? 0.28 : isDormant ? 0.42 : 1.0;
      const baseTint = realContainerTex ? 0xffffff : (chestPart?.tint ?? (isLarge ? 0xffe49e : 0xa5f3fc));
      setTintIfChanged(entry.sprite, depleted || isDormant ? 0x64748b : baseTint);

      const boxR = size * 0.62;
      if (furniture) {
        const w = ch.colliderW! * ppm, h = ch.colliderH! * ppm;
        const left = sx - w * 0.5, top = sy - h * 0.5;
        if (isNear && showDebugRings) {
          const reach = 2.6 * ppm;
          this.propGroundGfx.roundRect(left - reach, top - reach, w + 2 * reach, h + 2 * reach, reach)
            .stroke({ color: 0x98fb98, width: 1.2, alpha: 0.35 });
        }
        if (!depleted) {
          const color = isDormant ? 0x64748b : isLocked ? 0xf87171 : ch.opened ? 0x98fb98 : isNear ? 0x5eead4 : 0x38bdf8;
          this.propGroundGfx.roundRect(left - 3, top - 3, w + 6, h + 6, 5)
            .stroke({ color, width: isNear ? 2.2 : 1.1, alpha: isNear ? 0.9 : 0.45 });
          if (progress > 0 && !ch.opened) {
            this.propGroundGfx.rect(left, top - 7, w, 4).fill(0x1e293b);
            this.propGroundGfx.rect(left, top - 7, w * Math.min(1, progress), 4).fill(0xfacc15);
          }
        }
      } else if (isDormant) {
        this.propGroundGfx.circle(sx, sy, boxR + 2).stroke({ color: 0x64748b, width: 1.4, alpha: isNear ? 0.85 : 0.45 });
      } else if (progress > 0 && !ch.opened) {
        this.propGroundGfx.circle(sx, sy, boxR + 5).stroke({ color: 0x1e293b, width: 3.0, alpha: 0.75 });
        const startA = -Math.PI * 0.5;
        const endA = startA + Math.PI * 2 * Math.max(0.02, Math.min(1, progress));
        this.propGroundGfx.arc(sx, sy, boxR + 5, startA, endA).stroke({ color: 0xfacc15, width: 3.0, alpha: 0.98 });
      } else if (isNear && !depleted) {
        if (showDebugRings) {
          this.propGroundGfx.circle(sx, sy, 2.6 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.35 });
        }
        const nearCol = isLocked ? 0xf87171 : isLarge ? 0xfacc15 : 0x5eead4;
        this.propGroundGfx.circle(sx, sy, boxR + 4).stroke({ color: nearCol, width: 2.2, alpha: 0.9 });
      } else if (isLocked) {
        this.propGroundGfx.circle(sx, sy, boxR + 2).stroke({ color: 0xf87171, width: 1.6, alpha: 0.72 });
      } else if (!ch.opened) {
        this.propGroundGfx.circle(sx, sy, boxR + 2).stroke({
          color: isLarge ? 0xf59e0b : 0x38bdf8,
          width: isLarge ? 1.8 : 1.1,
          alpha: isLarge ? 0.72 : 0.45,
        });
      } else if (cnt > 0) {
        this.propGroundGfx.circle(sx, sy, boxR + 2).stroke({ color: 0x98fb98, width: 1.4, alpha: 0.65 });
      }

      entry.badge.position.set(sx, sy - (furniture ? ch.colliderH! * ppm * 0.5 + 9 : size * 0.56 + 2));
      if (depleted) {
        entry.badge.visible = false;
      } else if (progress > 0 && !ch.opened) {
        entry.badge.visible = true;
        setTextIfChanged(entry.badge, `${verb}${label} ${Math.round(progress * 100)}%`);
        setTintIfChanged(entry.badge, 0xfef08a);
      } else if (isDormant) {
        if (isNear) {
          entry.badge.visible = true;
          setTextIfChanged(entry.badge, `[封锁] ${label} · ${ch.unlockStage ?? 1}禁解锁`);
          setTintIfChanged(entry.badge, 0x94a3b8);
        } else {
          entry.badge.visible = false;
        }
      } else if (isNear) {
        entry.badge.visible = true;
        if (ch.opened) {
          setTextIfChanged(entry.badge, `[F] ${label} (${cnt})`);
          setTintIfChanged(entry.badge, 0x98fb98);
        } else if (isLocked) {
          setTextIfChanged(entry.badge, `[F] 需「${ch.unlockKey || '钥匙'}」${verb}${label}`);
          setTintIfChanged(entry.badge, 0xfca5a5);
        } else {
          const hint = ch.interactScript === 'channel_noisy' && (ch.searchSec ?? 0) > 0
            ? ` (${(ch.searchSec ?? 0).toFixed(1)}s)`
            : (ch.spCost ?? 0) > 0
              ? ` (-${ch.spCost}体)`
              : '';
          setTextIfChanged(entry.badge, `[F] ${verb}${label}${hint}`);
          setTintIfChanged(entry.badge, isLarge ? 0xfef08a : 0x67e8f9);
        }
      } else if (ch.opened && cnt > 0) {
        entry.badge.visible = true;
        setTextIfChanged(entry.badge, `${label}(${cnt})`);
        setTintIfChanged(entry.badge, 0x98fb98);
      } else if (isLarge || (ch.containerId && ch.containerId !== 'chest_supply' && ch.containerId !== 'cardboard_box' && ch.containerId !== 'trash_can')) {
        entry.badge.visible = true;
        setTextIfChanged(entry.badge, ch.label || '稀有箱');
        setTintIfChanged(entry.badge, isLocked ? 0xfca5a5 : 0xfbbf24);
      } else {
        entry.badge.visible = false;
      }
    }

    for (const [id, entry] of this.chestEntries.entries()) {
      if (!activeScratch.has(id)) {
        this.chestSpritePool.release(entry.sprite);
        this.chestLabelPool.release(entry.badge);
        this.chestEntries.delete(id);
      }
    }
  }

  syncCorpses(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    showDebugRings: boolean,
    activeScratch: Set<number>,
  ): void {
    activeScratch.clear();
    this.corpseGroundGfx.clear();
    const corpses = snap.corpses ?? [];
    const corpseDef = this.prefabs.get('prop.corpse');
    const corpseTex = (corpseDef?.parts[0] ? resolvePrefabTexture(reg, corpseDef.parts[0].textureKey) : null) ?? reg.propCorpse;

    for (let i = 0; i < corpses.length; i++) {
      const cp = corpses[i];
      activeScratch.add(cp.id);
      const sx = toScreenX(cp.x);
      const sy = toScreenY(cp.y);
      const isNear = cp.id === snap.nearCorpseId;

      let entry = this.corpseEntries.get(cp.id);
      if (!entry) {
        let sprite: Sprite | null = null;
        if (corpseTex) {
          sprite = this.corpseSpritePool.acquire(corpseTex);
          sprite.anchor.set(0.5);
          sprite.width = 28;
          sprite.height = 28;
        }
        const label = this.corpseLabelPool.acquire();
        label.anchor.set(0.5, 1);
        entry = { sprite, label };
        this.corpseEntries.set(cp.id, entry);
      }
      if (!entry.sprite && corpseTex) {
        const spr = this.corpseSpritePool.acquire(corpseTex);
        spr.anchor.set(0.5);
        spr.width = 28;
        spr.height = 28;
        entry.sprite = spr;
      }
      if (entry.sprite) {
        entry.sprite.visible = true;
        entry.sprite.position.set(sx, sy);
      }

      if (isNear && showDebugRings) {
        this.corpseGroundGfx.circle(sx, sy, 2.5 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.4 });
      }
      this.corpseGroundGfx.ellipse(sx, sy + 10, 13, 5).fill({ color: 0x020617, alpha: 0.55 });
      if (isNear) {
        this.corpseGroundGfx.circle(sx, sy, 17).stroke({ color: 0x98fb98, width: 2, alpha: 0.78 });
      } else {
        this.corpseGroundGfx.circle(sx, sy, 15).stroke({ color: 0xf43f5e, width: 1.2, alpha: 0.38 });
      }
      if (!entry.sprite) {
        this.corpseGroundGfx.rect(sx - 9, sy - 11, 18, 22).fill({ color: 0x334155, alpha: 0.9 }).stroke({ color: 0x94a3b8, width: 1.5 });
      }

      entry.label.visible = true;
      entry.label.position.set(sx, sy - 17);
      setTextIfChanged(entry.label, `[遗体] ${cp.name}`);
    }

    for (const [id, entry] of this.corpseEntries.entries()) {
      if (!activeScratch.has(id)) {
        if (entry.sprite) this.corpseSpritePool.release(entry.sprite);
        this.corpseLabelPool.release(entry.label);
        this.corpseEntries.delete(id);
      }
    }
  }

  syncItemSense(
    items: readonly GroundItemView[],
    reg: SpriteRegistry,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    nowMs: number,
    activeScratch: Set<number>,
  ): void {
    activeScratch.clear();
    this.itemGroundGfx.clear();
    const bobSec = nowMs * 0.003;

    for (let i = 0; i < items.length; i++) {
      const it = items[i];
      activeScratch.add(it.id);
      const sx = toScreenX(it.x);
      const sy = toScreenY(it.y);
      const isOrbXP = it.tier === 'xp_orb';
      const isOrbGold = it.tier === 'gold_orb';
      const isChestLoot = it.tier === 'chest';
      const isHidden = it.tier === 'ground_hidden';
      const col = isOrbXP ? 0x38bdf8 : isOrbGold ? 0xfacc15 : isChestLoot ? 0xfacc15 : 0x98fb98;
      const iconKey = resolveItemIconKey(it);
      const iconTex = reg.itemIcons[iconKey] ?? null;
      const groundRotation = getWeaponSpriteMeta(iconKey).groundRotation;

      let entry = this.itemEntries.get(it.id);
      if (!entry) {
        let sprite: Sprite | null = null;
        if (!isOrbXP && !isOrbGold && iconTex) {
          sprite = this.itemSpritePool.acquire(iconTex);
          sprite.anchor.set(0.5);
          sprite.width = 24;
          sprite.height = 24;
          sprite.rotation = groundRotation;
        }
        const label = this.itemLabelPool.acquire();
        label.anchor.set(0.5, 1);
        entry = { sprite, label, groundRotation };
        this.itemEntries.set(it.id, entry);
      }
      if (!entry.sprite && iconTex && !isOrbXP && !isOrbGold) {
        const spr = this.itemSpritePool.acquire(iconTex);
        spr.anchor.set(0.5);
        spr.width = 24;
        spr.height = 24;
        spr.rotation = groundRotation;
        entry.sprite = spr;
      }

      if (isHidden) {
        // Rule #11: flat embedded look, zero glow ring, zero floating bob, zero overhead name!
        if (entry.sprite) {
          entry.sprite.visible = true;
          entry.sprite.position.set(sx, sy);
          entry.sprite.width = 16;
          entry.sprite.height = 16;
          entry.sprite.alpha = 0.56;
          setTintIfChanged(entry.sprite, 0x94a3b8);
        } else {
          this.itemGroundGfx.circle(sx, sy, 3.8).fill({ color: 0x64748b, alpha: 0.45 });
        }
        entry.label.visible = false;
        continue;
      }

      if (isOrbXP || isOrbGold) {
        this.itemGroundGfx.circle(sx, sy, isOrbGold ? 5.5 : 6.2).fill({ color: col, alpha: 0.9 }).stroke({ color: 0xffffff, width: 1.2, alpha: 0.85 });
      } else {
        this.itemGroundGfx.ellipse(sx, sy + 9, 10, 4).fill({ color: 0x020617, alpha: 0.45 });
      }

      if (entry.sprite) {
        entry.sprite.visible = true;
        entry.sprite.width = 24;
        entry.sprite.height = 24;
        entry.sprite.alpha = 1.0;
        setTintIfChanged(entry.sprite, 0xffffff);
        entry.sprite.position.set(sx, sy + Math.sin(bobSec + it.id * 0.7) * 1.3);
        entry.sprite.rotation = entry.groundRotation;
      }

      entry.label.visible = true;
      entry.label.position.set(sx, sy - 13);
      setTintIfChanged(entry.label, col);
      setTextIfChanged(entry.label, it.name);
    }

    for (const [id, entry] of this.itemEntries.entries()) {
      if (!activeScratch.has(id)) {
        if (entry.sprite) this.itemSpritePool.release(entry.sprite);
        this.itemLabelPool.release(entry.label);
        this.itemEntries.delete(id);
      }
    }
  }

  destroy(): void {
    for (const entry of this.chestEntries.values()) {
      this.chestSpritePool.release(entry.sprite);
      this.chestLabelPool.release(entry.badge);
    }
    this.chestEntries.clear();
    for (const entry of this.corpseEntries.values()) {
      if (entry.sprite) this.corpseSpritePool.release(entry.sprite);
      this.corpseLabelPool.release(entry.label);
    }
    this.corpseEntries.clear();
    for (const entry of this.itemEntries.values()) {
      if (entry.sprite) this.itemSpritePool.release(entry.sprite);
      this.itemLabelPool.release(entry.label);
    }
    this.itemEntries.clear();
    this.chestSpritePool.clear();
    this.chestLabelPool.clear();
    this.corpseSpritePool.clear();
    this.corpseLabelPool.clear();
    this.itemSpritePool.clear();
    this.itemLabelPool.clear();
  }
}
