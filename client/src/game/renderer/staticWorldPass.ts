import { Container, Graphics, Sprite, Texture, TilingSprite } from 'pixi.js';
import type { BiomeId, SpriteRegistry } from '../assets';
import type { WorldSnapshot } from '../types';

export class StaticWorldPass {
  public readonly sceneryLayer = new Container();
  public readonly sceneryGfx = new Graphics();
  public readonly obstacleGfx = new Graphics();
  public readonly propLayer = new Container();
  public readonly bushLayer = new Container();

  private crateSprites = new Map<string, Sprite>();
  private wallSprites = new Map<string, TilingSprite>();
  private obstacleDecorSprites = new Map<string, Sprite>();
  private sceneryTileSprites = new Map<string, TilingSprite>();
  private sceneryDecorSprites = new Map<string, Sprite>();
  private bushSprites = new Map<string, Sprite>();

  private activeTilesScratch = new Set<string>();
  private activeDecorScratch = new Set<string>();
  private activeCratesScratch = new Set<string>();
  private activeWallsScratch = new Set<string>();
  private activeObsDecorScratch = new Set<string>();
  private activeBushesScratch = new Set<string>();

  clearPools(): void {
    this.bushSprites.clear();
    this.crateSprites.clear();
    this.wallSprites.clear();
    this.obstacleDecorSprites.clear();
    this.sceneryTileSprites.clear();
    this.sceneryDecorSprites.clear();
  }

  renderScenery(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
    nowSec: number,
    viewW: number,
    viewH: number,
  ): void {
    this.sceneryGfx.clear();
    const activeTiles = this.activeTilesScratch;
    const activeDecor = this.activeDecorScratch;
    activeTiles.clear();
    activeDecor.clear();
    const cullMargin = Math.max(96, ppm * 2.5);

    const syncFloorTileSprite = (id: string, tex: Texture, sx: number, sy: number, sw: number, sh: number, tint = 0xffffff, alpha = 0.92) => {
      activeTiles.add(id);
      let sp = this.sceneryTileSprites.get(id);
      if (!sp) {
        sp = new TilingSprite({ texture: tex, width: sw, height: sh });
        this.sceneryLayer.addChild(sp);
        this.sceneryTileSprites.set(id, sp);
      } else if (sp.texture !== tex) {
        sp.texture = tex;
      }
      const ts = ppm / 44;
      sp.visible = true;
      sp.position.set(sx, sy);
      sp.width = sw;
      sp.height = sh;
      sp.tileScale.set(ts, ts);
      sp.tint = tint;
      sp.alpha = alpha;
    };

    for (const sc of snap.scenery ?? []) {
      const sw = sc.w * ppm;
      const sh = sc.h * ppm;
      const sx = toScreenX(sc.x + sc.w * 0.5) - sw * 0.5;
      const sy = toScreenY(sc.y + sc.h * 0.5) - sh * 0.5;
      if (sx + sw < -cullMargin || sx > viewW + cullMargin || sy + sh < -cullMargin || sy > viewH + cullMargin) {
        const spTile = this.sceneryTileSprites.get(sc.id);
        if (spTile) {
          spTile.visible = false;
          activeTiles.add(sc.id);
        }
        const spDec = this.sceneryDecorSprites.get(sc.id);
        if (spDec) {
          spDec.visible = false;
          activeDecor.add(sc.id);
        }
        continue;
      }
      const cx = sx + sw * 0.5;
      const cy = sy + sh * 0.5;

      switch (sc.kind) {
        case 'road': {
          const isSnow = sc.style === 'snow';
          const isDirt = sc.style === 'dirt';
          const baseCol = isSnow ? 0x334155 : isDirt ? 0x3f2e21 : 0x1e293b;
          const borderCol = isSnow ? 0x64748b : isDirt ? 0x6b4f35 : 0x475569;
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: baseCol, alpha: 0.72 })
            .stroke({ color: borderCol, width: 1.5, alpha: 0.48 });
          if (!isDirt && !isSnow) {
            if (sc.w >= sc.h) {
              for (let dx = 10; dx < sw - 10; dx += 24) {
                this.sceneryGfx.moveTo(sx + dx, cy).lineTo(sx + dx + 10, cy);
              }
            } else {
              for (let dy = 10; dy < sh - 10; dy += 24) {
                this.sceneryGfx.moveTo(cx, sy + dy).lineTo(cx, sy + dy + 10);
              }
            }
            this.sceneryGfx.stroke({ color: 0x94a3b8, width: 1.4, alpha: 0.3 });
          }
          break;
        }
        case 'plaza':
        case 'snow_plaza':
        case 'ruin_pad': {
          const fill = sc.kind === 'snow_plaza' ? 0x334155 : sc.kind === 'ruin_pad' ? 0x292524 : 0x273244;
          const rim = sc.kind === 'snow_plaza' ? 0x93c5fd : sc.kind === 'ruin_pad' ? 0x78716c : 0x64748b;
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: fill, alpha: 0.65 })
            .stroke({ color: rim, width: 2, alpha: 0.52 });
          const step = Math.max(24, ppm * 4);
          for (let gx = sx + step; gx < sx + sw - 4; gx += step) {
            this.sceneryGfx.moveTo(gx, sy).lineTo(gx, sy + sh);
          }
          for (let gy = sy + step; gy < sy + sh - 4; gy += step) {
            this.sceneryGfx.moveTo(sx, gy).lineTo(sx + sw, gy);
          }
          this.sceneryGfx.stroke({ color: rim, width: 1, alpha: 0.2 });
          break;
        }
        case 'floor':
        case 'floor_wood':
        case 'floor_tile':
        case 'floor_metal':
        case 'floor_stone':
        case 'floor_shrine': {
          let tex: Texture | undefined;
          let tint = 0xffffff;
          let lineCol: number;
          let fill: number;
          if (sc.kind === 'floor_wood' || sc.kind === 'floor_shrine' || sc.style === 'shrine') {
            tex = reg.archFloors.wood;
            tint = sc.kind === 'floor_shrine' ? 0xf5d0c5 : 0xffffff;
            fill = sc.kind === 'floor_shrine' ? 0x3b1d1a : 0x2c241d;
            lineCol = sc.kind === 'floor_shrine' ? 0xd97706 : 0x5c4738;
          } else if (sc.kind === 'floor_metal' || sc.style === 'scifi') {
            tex = reg.archFloors.metal;
            fill = 0x162230;
            lineCol = 0x22d3ee;
          } else {
            tex = reg.archFloors.tile;
            tint = sc.kind === 'floor_stone' ? 0xcbd5e1 : 0xffffff;
            fill = sc.kind === 'floor_stone' ? 0x252830 : 0x283142;
            lineCol = sc.kind === 'floor_stone' ? 0x64748b : 0x4b5c78;
          }
          if (tex) {
            syncFloorTileSprite(sc.id, tex, sx, sy, sw, sh, tint, 0.90);
            this.sceneryGfx
              .rect(sx, sy, sw, sh)
              .stroke({ color: lineCol, width: 1.5, alpha: 0.45 });
          } else {
            this.sceneryGfx
              .rect(sx, sy, sw, sh)
              .fill({ color: fill, alpha: 0.88 })
              .stroke({ color: lineCol, width: 1.5, alpha: 0.45 });
            const spacing = sc.kind === 'floor_wood' ? Math.max(12, ppm * 1.4) : Math.max(20, ppm * 2.5);
            for (let gy = sy + spacing; gy < sy + sh - 4; gy += spacing) {
              this.sceneryGfx.moveTo(sx + 2, gy).lineTo(sx + sw - 2, gy);
            }
            if (sc.kind !== 'floor_wood') {
              for (let gx = sx + spacing; gx < sx + sw - 4; gx += spacing) {
                this.sceneryGfx.moveTo(gx, sy + 2).lineTo(gx, sy + sh - 2);
              }
            }
            this.sceneryGfx.stroke({ color: lineCol, width: 1, alpha: sc.kind === 'floor_metal' ? 0.16 : 0.24 });
          }
          break;
        }
        case 'water_pond': {
          const isIce = sc.style === 'ice';
          const waterTex = reg.archFloors.water;
          if (waterTex) {
            syncFloorTileSprite(sc.id, waterTex, sx, sy, sw, sh, isIce ? 0xbae6fd : 0xffffff, isIce ? 0.88 : 0.94);
            const sp = this.sceneryTileSprites.get(sc.id);
            if (sp && !isIce) {
              sp.tilePosition.set(Math.sin(nowSec * 0.45 + sc.x) * 8, Math.cos(nowSec * 0.35 + sc.y) * 6);
            }
          } else {
            this.sceneryGfx
              .roundRect(sx, sy, sw, sh, 4)
              .fill({ color: isIce ? 0x1e3a5f : 0x0c4a6e, alpha: 0.88 });
          }
          // Rectangular stone basin rim matching the exact rectangular water footprint
          this.sceneryGfx
            .roundRect(sx, sy, sw, sh, 4)
            .stroke({ color: isIce ? 0xbae6fd : 0x38bdf8, width: 2.2, alpha: 0.65 });
          if (sw > 12 && sh > 12) {
            const inset = 4 + Math.sin(nowSec * 1.9 + sc.x) * 1.2;
            this.sceneryGfx
              .roundRect(sx + inset, sy + inset, sw - inset * 2, sh - inset * 2, 3)
              .stroke({ color: isIce ? 0xe0f2fe : 0x7dd3fc, width: 1.1, alpha: 0.28 });
          }
          break;
        }
        case 'flower_bed': {
          this.sceneryGfx
            .roundRect(sx, sy, sw, sh, 6)
            .fill({ color: 0x14532d, alpha: 0.65 })
            .stroke({ color: 0x4ade80, width: 1.2, alpha: 0.4 });
          const cols = [0xfef08a, 0xf9a8d4, 0xf8fafc, 0x93c5fd];
          const nx = Math.max(2, Math.floor(sc.w * 0.7));
          const ny = Math.max(2, Math.floor(sc.h * 0.7));
          for (let ix = 0; ix < nx; ix++) {
            for (let iy = 0; iy < ny; iy++) {
              const bx = sx + ((ix + 0.5) / nx) * sw;
              const by = sy + ((iy + 0.5) / ny) * sh;
              this.sceneryGfx.circle(bx, by, 2.2).fill({ color: cols[(ix + iy * 3) % cols.length], alpha: 0.75 });
            }
          }
          break;
        }
        case 'torii_gate':
        case 'torii': {
          const toriiTex = reg.archProps.torii;
          const beamH = Math.max(6, sh * 0.55);
          this.sceneryGfx
            .rect(sx + 3, sy + 4, sw, beamH)
            .fill({ color: 0x020617, alpha: 0.42 });
          if (toriiTex) {
            activeDecor.add(sc.id);
            let sp = this.sceneryDecorSprites.get(sc.id);
            if (!sp) {
              sp = new Sprite(toriiTex);
              sp.anchor.set(0.5);
              this.sceneryLayer.addChild(sp);
              this.sceneryDecorSprites.set(sc.id, sp);
            } else if (sp.texture !== toriiTex) {
              sp.texture = toriiTex;
            }
            sp.visible = true;
            sp.position.set(cx, cy);
            sp.width = sw + 10;
            sp.height = Math.max(sh + 8, (sw + 10) * 0.34);
            sp.rotation = 0;
            sp.alpha = 0.96;
          } else {
            this.sceneryGfx
              .rect(sx - 4, sy, sw + 8, beamH)
              .fill({ color: 0xdc2626, alpha: 0.94 })
              .stroke({ color: 0x450a0a, width: 1.5 });
            this.sceneryGfx
              .circle(sx + sw * 0.16, cy, Math.max(5, beamH * 0.6))
              .fill({ color: 0xb91c1c })
              .stroke({ color: 0x450a0a, width: 1.5 });
            this.sceneryGfx
              .circle(sx + sw * 0.84, cy, Math.max(5, beamH * 0.6))
              .fill({ color: 0xb91c1c })
              .stroke({ color: 0x450a0a, width: 1.5 });
          }
          break;
        }
        case 'helipad': {
          const r = Math.min(sw, sh) * 0.46;
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: 0x111827, alpha: 0.76 })
            .stroke({ color: 0x38bdf8, width: 1.5, alpha: 0.4 });
          this.sceneryGfx
            .circle(cx, cy, r)
            .stroke({ color: 0xfacc15, width: 2.2, alpha: 0.72 });
          const hs = r * 0.42;
          this.sceneryGfx
            .moveTo(cx - hs * 0.6, cy - hs).lineTo(cx - hs * 0.6, cy + hs)
            .moveTo(cx + hs * 0.6, cy - hs).lineTo(cx + hs * 0.6, cy + hs)
            .moveTo(cx - hs * 0.6, cy).lineTo(cx + hs * 0.6, cy)
            .stroke({ color: 0xfacc15, width: 2.5, alpha: 0.78 });
          break;
        }
        case 'runic_circle': {
          const runicTex = reg.archProps.runic_circle;
          if (runicTex) {
            activeDecor.add(sc.id);
            let sp = this.sceneryDecorSprites.get(sc.id);
            if (!sp) {
              sp = new Sprite(runicTex);
              sp.anchor.set(0.5);
              this.sceneryLayer.addChild(sp);
              this.sceneryDecorSprites.set(sc.id, sp);
            } else if (sp.texture !== runicTex) {
              sp.texture = runicTex;
            }
            const d = Math.min(sw, sh) * 0.94;
            sp.visible = true;
            sp.position.set(cx, cy);
            sp.width = d;
            sp.height = d;
            sp.rotation = nowSec * 0.14;
            sp.alpha = 0.82;
          } else {
            const r = Math.min(sw, sh) * 0.46;
            this.sceneryGfx
              .circle(cx, cy, r)
              .fill({ color: 0x090d1a, alpha: 0.72 })
              .stroke({ color: 0x2dd4bf, width: 1.8, alpha: 0.46 });
            this.sceneryGfx
              .circle(cx, cy, r * 0.72)
              .stroke({ color: 0x818cf8, width: 1.2, alpha: 0.42 });
            for (let k = 0; k < 6; k++) {
              const a = (k * Math.PI) / 3 + nowSec * 0.12;
              this.sceneryGfx
                .moveTo(cx + Math.cos(a) * r * 0.35, cy + Math.sin(a) * r * 0.35)
                .lineTo(cx + Math.cos(a) * r * 0.94, cy + Math.sin(a) * r * 0.94);
            }
            this.sceneryGfx.stroke({ color: 0x38bdf8, width: 1.1, alpha: 0.34 });
          }
          break;
        }
        default: {
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: 0x1e293b, alpha: 0.42 })
            .stroke({ color: 0x475569, width: 1, alpha: 0.35 });
          break;
        }
      }
    }

    for (const [id, sp] of this.sceneryTileSprites.entries()) {
      if (!activeTiles.has(id)) {
        this.sceneryLayer.removeChild(sp);
        this.sceneryTileSprites.delete(id);
      }
    }
    for (const [id, sp] of this.sceneryDecorSprites.entries()) {
      if (!activeDecor.has(id)) {
        this.sceneryLayer.removeChild(sp);
        this.sceneryDecorSprites.delete(id);
      }
    }
  }

  syncObstacles(snap: WorldSnapshot, reg: SpriteRegistry, currentBiomeId: BiomeId, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number, viewW: number, viewH: number): void {
    this.obstacleGfx.clear();
    const activeCrates = this.activeCratesScratch;
    const activeWalls = this.activeWallsScratch;
    const activeObsDecor = this.activeObsDecorScratch;
    activeCrates.clear();
    activeWalls.clear();
    activeObsDecor.clear();
    const cullMargin = Math.max(96, ppm * 2.5);
    const coverTex = reg.biomeCovers[currentBiomeId] ?? reg.coverCrate;

    for (const ob of snap.obstacles ?? []) {
      const ow = ob.w * ppm;
      const oh = ob.h * ppm;
      const sx = toScreenX(ob.x + ob.w * 0.5) - ow * 0.5;
      const sy = toScreenY(ob.y + ob.h * 0.5) - oh * 0.5;
      if (sx + ow < -cullMargin || sx > viewW + cullMargin || sy + oh < -cullMargin || sy > viewH + cullMargin) {
        const ws = this.wallSprites.get(ob.id);
        if (ws) {
          ws.visible = false;
          activeWalls.add(ob.id);
        }
        const spDec = this.obstacleDecorSprites.get(ob.id);
        if (spDec) {
          spDec.visible = false;
          activeObsDecor.add(ob.id);
        }
        const spCr = this.crateSprites.get(ob.id);
        if (spCr) {
          spCr.visible = false;
          activeCrates.add(ob.id);
        }
        continue;
      }
      const kind = ob.kind || 'cover';

      if (kind === 'wall') {
        let body: number;
        let top: number;
        let edge: number;
        let wallTex: Texture | undefined;
        let tint = 0xffffff;
        switch (ob.style) {
          case 'shrine_wall':
            body = 0x451a03;
            top = 0x7c2d12;
            edge = 0xf87171;
            wallTex = reg.archWalls.shrine ?? reg.archWalls.urban;
            break;
          case 'scifi_bulkhead':
            body = 0x1e293b;
            top = 0x334155;
            edge = 0x22d3ee;
            wallTex = reg.archWalls.scifi ?? reg.archWalls.urban;
            break;
          case 'snow_wall':
            body = 0x334155;
            top = 0xcbd5e1;
            edge = 0x7dd3fc;
            wallTex = reg.archWalls.urban;
            tint = 0xe0f2fe;
            break;
          case 'ruin_wall':
            body = 0x44403c;
            top = 0x57534e;
            edge = 0xa8a29e;
            wallTex = reg.archWalls.ruin ?? reg.archWalls.urban;
            break;
          case 'moonless_wall':
            body = 0x0f172a;
            top = 0x1e293b;
            edge = 0x2dd4bf;
            wallTex = reg.archWalls.ruin ?? reg.archWalls.scifi;
            tint = 0xcfd8dc;
            break;
          case 'wood_wall':
            body = 0x422006;
            top = 0x713f12;
            edge = 0xd97706;
            wallTex = reg.archWalls.shrine ?? reg.archWalls.urban;
            tint = 0xf5deb3;
            break;
          default: // urban_wall
            body = 0x334155;
            top = 0x64748b;
            edge = 0xcbd5e1;
            wallTex = reg.archWalls.urban;
            break;
        }
        this.obstacleGfx
          .rect(sx + 4, sy + 5, ow, oh)
          .fill({ color: 0x020617, alpha: 0.45 });
        if (wallTex) {
          activeWalls.add(ob.id);
          let ws = this.wallSprites.get(ob.id);
          if (!ws) {
            ws = new TilingSprite({ texture: wallTex, width: ow, height: oh });
            this.propLayer.addChild(ws);
            this.wallSprites.set(ob.id, ws);
          } else if (ws.texture !== wallTex) {
            ws.texture = wallTex;
          }
          const ts = ppm / 56;
          ws.visible = true;
          ws.position.set(sx, sy);
          ws.width = ow;
          ws.height = oh;
          ws.tileScale.set(ts, ts);
          ws.tint = tint;
          this.obstacleGfx
            .rect(sx, sy, ow, oh)
            .stroke({ color: 0x020617, width: 2, alpha: 0.92 });
          if (ow > 6 && oh > 6) {
            this.obstacleGfx
              .rect(sx + 1, sy + 1, ow - 2, oh - 2)
              .stroke({ color: edge, width: 1, alpha: 0.36 });
          }
        } else {
          this.obstacleGfx
            .rect(sx, sy, ow, oh)
            .fill({ color: body, alpha: 0.96 })
            .stroke({ color: 0x020617, width: 2, alpha: 0.9 });
          if (ow > 6 && oh > 6) {
            this.obstacleGfx
              .rect(sx + 2, sy + 2, ow - 4, Math.min(oh - 4, Math.max(3, oh * 0.34)))
              .fill({ color: top, alpha: 0.85 });
            this.obstacleGfx
              .rect(sx + 1, sy + 1, ow - 2, oh - 2)
              .stroke({ color: edge, width: 1, alpha: 0.42 });
          }
        }
        continue;
      }

      if (kind === 'pillar' || kind === 'fountain') {
        const cx = sx + ow * 0.5;
        const cy = sy + oh * 0.5;
        const rad = Math.min(ow, oh) * 0.48;
        this.obstacleGfx
          .circle(cx + 3, cy + 4, rad)
          .fill({ color: 0x020617, alpha: 0.42 });
        if (kind === 'fountain') {
          const fTex = reg.archProps.fountain;
          if (fTex) {
            activeObsDecor.add(ob.id);
            let sp = this.obstacleDecorSprites.get(ob.id);
            if (!sp) {
              sp = new Sprite(fTex);
              sp.anchor.set(0.5);
              this.propLayer.addChild(sp);
              this.obstacleDecorSprites.set(ob.id, sp);
            } else if (sp.texture !== fTex) {
              sp.texture = fTex;
            }
            sp.visible = true;
            sp.position.set(cx, cy);
            sp.width = rad * 2.15;
            sp.height = rad * 2.15;
          } else {
            this.obstacleGfx
              .circle(cx, cy, rad)
              .fill({ color: 0x0369a1, alpha: 0.9 })
              .stroke({ color: 0xe2e8f0, width: 2.5 });
            this.obstacleGfx
              .circle(cx, cy, rad * 0.42)
              .fill({ color: 0x94a3b8 });
          }
        } else {
          let pillarTex: Texture | undefined;
          switch (ob.style) {
            case 'shrine_pillar':
              pillarTex = reg.archPillars.shrine;
              break;
            case 'grave_monolith':
              pillarTex = reg.archPillars.grave;
              break;
            case 'moonless_wall':
              pillarTex = reg.archPillars.moonless;
              break;
            case 'stone':
              pillarTex = reg.archPillars.stone;
              break;
            default:
              pillarTex =
                currentBiomeId === 'shrine_eastern'
                  ? reg.archPillars.shrine
                  : currentBiomeId === 'wasteland_grave'
                    ? reg.archPillars.grave
                    : currentBiomeId === 'moonless'
                      ? reg.archPillars.moonless
                      : reg.archPillars.stone;
              break;
          }
          if (!pillarTex) {
            pillarTex = reg.archPillars.stone ?? reg.archPillars.moonless;
          }
          if (pillarTex) {
            activeObsDecor.add(ob.id);
            let sp = this.obstacleDecorSprites.get(ob.id);
            if (!sp) {
              sp = new Sprite(pillarTex);
              sp.anchor.set(0.5);
              this.propLayer.addChild(sp);
              this.obstacleDecorSprites.set(ob.id, sp);
            } else if (sp.texture !== pillarTex) {
              sp.texture = pillarTex;
            }
            sp.visible = true;
            sp.position.set(cx, cy);
            sp.width = rad * 2.18;
            sp.height = rad * 2.18;
          } else {
            const fill = ob.style === 'shrine_pillar' ? 0x991b1b : ob.style === 'grave_monolith' ? 0x57534e : 0x475569;
            const rim = ob.style === 'shrine_pillar' ? 0xfbbf24 : ob.style === 'moonless_wall' ? 0x2dd4bf : 0xcbd5e1;
            this.obstacleGfx
              .circle(cx, cy, rad)
              .fill({ color: fill, alpha: 0.95 })
              .stroke({ color: 0x020617, width: 2 });
            this.obstacleGfx
              .circle(cx, cy, rad * 0.62)
              .stroke({ color: rim, width: 1.5, alpha: 0.65 });
          }
        }
        continue;
      }

      if (kind === 'tree') {
        const cx = sx + ow * 0.5;
        const cy = sy + oh * 0.5;
        const trunkR = Math.max(4, Math.min(ow, oh) * 0.24);
        const canopyR = Math.max(10, Math.min(ow, oh) * 0.62);
        this.obstacleGfx
          .circle(cx + 4, cy + 5, canopyR * 0.95)
          .fill({ color: 0x020617, alpha: 0.36 });
        const treeTex =
          ob.style === 'sakura'
            ? reg.archProps.tree_sakura
            : ob.style === 'snow_pine'
              ? reg.archProps.tree_snow
              : reg.archProps.tree_forest;
        if (treeTex) {
          activeObsDecor.add(ob.id);
          let sp = this.obstacleDecorSprites.get(ob.id);
          if (!sp) {
            sp = new Sprite(treeTex);
            sp.anchor.set(0.5);
            this.propLayer.addChild(sp);
            this.obstacleDecorSprites.set(ob.id, sp);
          } else if (sp.texture !== treeTex) {
            sp.texture = treeTex;
          }
          sp.visible = true;
          sp.position.set(cx, cy);
          sp.width = canopyR * 2.25;
          sp.height = canopyR * 2.25;
        } else {
          const leafOuter =
            ob.style === 'sakura'
              ? 0xf472b6
              : ob.style === 'snow_pine'
                ? 0xbae6fd
                : 0x166534;
          const leafInner =
            ob.style === 'sakura'
              ? 0xfbcfe8
              : ob.style === 'snow_pine'
                ? 0xe0f2fe
                : 0x22c55e;
          this.obstacleGfx
            .circle(cx, cy, trunkR)
            .fill({ color: 0x451a03 })
            .stroke({ color: 0x1c1917, width: 1.5 });
          this.obstacleGfx
            .circle(cx, cy, canopyR)
            .fill({ color: leafOuter, alpha: 0.84 })
            .stroke({ color: 0x052e16, width: 1.5, alpha: 0.55 });
          this.obstacleGfx
            .circle(cx - canopyR * 0.16, cy - canopyR * 0.16, canopyR * 0.58)
            .fill({ color: leafInner, alpha: 0.45 });
        }
        continue;
      }

      // Standard tactical cover (rendered with soft rounded shadow + style/biome transparent cover texture)
      let obCoverTex = coverTex;
      switch (ob.style) {
        case 'school_desk':
          obCoverTex = reg.biomeCovers.school_urban ?? coverTex;
          break;
        case 'forest_stone':
          obCoverTex = reg.biomeCovers.daisy_forest ?? coverTex;
          break;
        case 'shrine_pillar':
          obCoverTex = reg.biomeCovers.shrine_eastern ?? coverTex;
          break;
        case 'scifi_unit':
          obCoverTex = reg.biomeCovers.scifi_facility ?? coverTex;
          break;
        case 'snow_bench':
          obCoverTex = reg.biomeCovers.snow_frost ?? coverTex;
          break;
        case 'grave_monolith':
          obCoverTex = reg.biomeCovers.wasteland_grave ?? coverTex;
          break;
        case 'moonless_wall':
        case 'crate':
          obCoverTex = reg.biomeCovers.moonless ?? reg.coverCrate ?? coverTex;
          break;
      }
      const shadowRad = Math.min(ow, oh) * 0.22;
      this.obstacleGfx
        .roundRect(sx + 4, sy + 5, Math.max(4, ow - 2), Math.max(4, oh - 2), shadowRad)
        .fill({ color: 0x020617, alpha: 0.26 });
      activeCrates.add(ob.id);
      let sp = this.crateSprites.get(ob.id);
      if (!sp) {
        sp = obCoverTex ? new Sprite(obCoverTex) : new Sprite();
        this.propLayer.addChild(sp);
        this.crateSprites.set(ob.id, sp);
      } else if (obCoverTex && sp.texture !== obCoverTex) {
        sp.texture = obCoverTex;
      }
      sp.visible = true;
      sp.position.set(sx, sy);
      sp.width = ow;
      sp.height = oh;
    }
    for (const [id, sp] of this.crateSprites.entries()) {
      if (!activeCrates.has(id)) {
        this.propLayer.removeChild(sp);
        this.crateSprites.delete(id);
      }
    }
    for (const [id, ws] of this.wallSprites.entries()) {
      if (!activeWalls.has(id)) {
        this.propLayer.removeChild(ws);
        this.wallSprites.delete(id);
      }
    }
    for (const [id, sp] of this.obstacleDecorSprites.entries()) {
      if (!activeObsDecor.has(id)) {
        this.propLayer.removeChild(sp);
        this.obstacleDecorSprites.delete(id);
      }
    }
  }

  syncBushes(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    selfX: number,
    selfY: number,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
    viewW: number,
    viewH: number,
  ): void {
    const active = this.activeBushesScratch;
    active.clear();
    const cullMargin = Math.max(96, ppm * 2.5);
    for (const b of snap.bushes ?? []) {
      active.add(b.id);
      const cx = b.x + b.w * 0.5;
      const cy = b.y + b.h * 0.5;
      const sx = toScreenX(cx);
      const sy = toScreenY(cy);
      const bw = b.w * ppm * 1.04;
      const bh = b.h * ppm * 1.04;
      if (sx + bw * 0.5 < -cullMargin || sx - bw * 0.5 > viewW + cullMargin || sy + bh * 0.5 < -cullMargin || sy - bh * 0.5 > viewH + cullMargin) {
        const spOld = this.bushSprites.get(b.id);
        if (spOld) spOld.visible = false;
        continue;
      }
      const isVertical = b.h > b.w;
      const tex = isVertical
        ? (reg.grassBushPatchV ?? reg.grassBushPatch)
        : (reg.grassBushPatch ?? reg.grassBushPatchV);
      let sp = this.bushSprites.get(b.id);
      if (!sp) {
        sp = tex ? new Sprite(tex) : new Sprite();
        sp.anchor.set(0.5);
        this.bushLayer.addChild(sp);
        this.bushSprites.set(b.id, sp);
      } else if (tex && sp.texture !== tex) {
        sp.texture = tex;
      }
      sp.visible = true;
      sp.position.set(sx, sy);
      // Tight 1.04x leafy blade overhang aligns rectangular foliage edges with the rectangular stealth hitbox
      sp.width = bw;
      sp.height = bh;
      const selfInside = selfX >= b.x && selfX <= b.x + b.w && selfY >= b.y && selfY <= b.y + b.h;
      sp.alpha = selfInside ? 0.44 : 0.90;
    }
    for (const [id, sp] of this.bushSprites.entries()) {
      if (!active.has(id)) {
        this.bushLayer.removeChild(sp);
        this.bushSprites.delete(id);
      }
    }
  }
}
