import { Container, Graphics, Text, TextStyle } from 'pixi.js';
import type { WorldSnapshot } from '../types';
import type { ExactSceneItem } from './exactScenePass';
import { MAP_SIZE } from './math';
import { doorOutline } from './doorOutline';
import { bushSpans } from './bushMask';

export interface InspectOverlayOptions {
  showPhysicsOverlay: boolean;
  showLayoutAnchors: boolean;
  showZoneRegions?: boolean;
  showLabels: boolean;
}

function drawDashedPolygon(
  g: Graphics,
  pts: Array<{ x: number; y: number }>,
  color: number,
  width: number,
  alpha: number,
  dash = 6,
): void {
  if (pts.length < 2) return;
  for (let i = 0; i < pts.length; i++) {
    const a = pts[i];
    const b = pts[(i + 1) % pts.length];
    const dx = b.x - a.x;
    const dy = b.y - a.y;
    const len = Math.hypot(dx, dy);
    if (len < 0.5) continue;
    const ux = dx / len;
    const uy = dy / len;
    for (let d = 0; d < len; d += dash * 2) {
      const e = Math.min(len, d + dash);
      g.moveTo(a.x + ux * d, a.y + uy * d).lineTo(a.x + ux * e, a.y + uy * e);
    }
  }
  g.stroke({ color, width, alpha });
}

function zoneRegionStyle(tags?: string[]): { fill: number; stroke: number; dashed: boolean; short: string } {
  const t = new Set(tags ?? []);
  if (t.has('void')) return { fill: 0x6d28d9, stroke: 0xc4b5fd, dashed: false, short: '禁行' };
  if (t.has('water_deep')) return { fill: 0x1d4ed8, stroke: 0x60a5fa, dashed: false, short: '深水/禁TP' };
  if (t.has('water_wadeable')) return { fill: 0x06b6d4, stroke: 0x22d3ee, dashed: false, short: '浅水/禁TP' };
  if (t.has('no_player_tp')) return { fill: 0xe11d48, stroke: 0xfb7185, dashed: true, short: '禁TP' };
  if (t.has('npc_forbidden')) return { fill: 0xf43f5e, stroke: 0xfda4af, dashed: true, short: '禁NPC' };
  if (t.has('player_tp_safe')) return { fill: 0x10b981, stroke: 0x34d399, dashed: false, short: 'TP安全' };
  if (t.has('indoor_shelter')) return { fill: 0x64748b, stroke: 0xcbd5e1, dashed: true, short: '室内' };
  return { fill: 0x38bdf8, stroke: 0x7dd3fc, dashed: true, short: (tags ?? []).slice(0, 2).join(',') || 'zone' };
}

function drawDashedRect(
  g: Graphics,
  x: number,
  y: number,
  w: number,
  h: number,
  color: number,
  width: number,
  alpha: number,
  dash = 6,
): void {
  const seg = (x1: number, y1: number, x2: number, y2: number) => {
    const dx = x2 - x1;
    const dy = y2 - y1;
    const len = Math.hypot(dx, dy);
    if (len < 0.5) return;
    const ux = dx / len;
    const uy = dy / len;
    for (let d = 0; d < len; d += dash * 2) {
      const e = Math.min(len, d + dash);
      g.moveTo(x1 + ux * d, y1 + uy * d).lineTo(x1 + ux * e, y1 + uy * e);
    }
  };
  seg(x, y, x + w, y);
  seg(x + w, y, x + w, y + h);
  seg(x + w, y + h, x, y + h);
  seg(x, y + h, x, y);
  g.stroke({ color, width, alpha });
}

function addLabel(layer: Container, style: TextStyle, text: string, x: number, y: number, color: number): void {
  const t = new Text({ text, style });
  t.anchor.set(0.5, 0.5);
  t.position.set(x, y);
  t.tint = color;
  layer.addChild(t);
}

/**
 * Draws full-map diagnostic vector overlays (10m ruler, water zones, solid/baked walls,
 * covers, pillars, bushes, canopies, doors, containers, devices, hidden items, and
 * scene_layouts container/door anchor comparisons).
 */
export function drawInspectOverlay(
  gfx: Graphics,
  labelLayer: Container,
  snap: WorldSnapshot,
  manifestItems: readonly ExactSceneItem[],
  toScreenX: (wx: number) => number,
  toScreenY: (wy: number) => number,
  ppm: number,
  opts: InspectOverlayOptions,
): void {
  gfx.clear();
  for (let i = labelLayer.children.length - 1; i >= 0; i--) {
    labelLayer.children[i].destroy();
  }
  if (!opts.showPhysicsOverlay && !opts.showLayoutAnchors && !opts.showZoneRegions) {
    return;
  }

  const labelStyle = new TextStyle({
    fontFamily: 'Consolas, Microsoft YaHei, monospace',
    fontSize: 9,
    fontWeight: 'bold',
    fill: 0xffffff,
    stroke: { color: 0x020617, width: 2.5 },
  });

  const ox = toScreenX(0);
  const oy = toScreenY(0);
  const side = MAP_SIZE * ppm;

  // 10m ruler grid & perimeter frame
  for (let m = 0; m <= MAP_SIZE; m += 10) {
    const major = m === 0 || m === 45 || m === MAP_SIZE;
    const gx = toScreenX(m);
    const gy = toScreenY(m);
    gfx.moveTo(gx, oy).lineTo(gx, oy + side).stroke({ color: 0xe2e8f0, width: major ? 1.2 : 0.7, alpha: major ? 0.42 : 0.18 });
    gfx.moveTo(ox, gy).lineTo(ox + side, gy).stroke({ color: 0xe2e8f0, width: major ? 1.2 : 0.7, alpha: major ? 0.42 : 0.18 });
    if (opts.showLabels && m < MAP_SIZE && m > 0) {
      addLabel(labelLayer, labelStyle, `${m}`, gx, oy + 8, 0xcbd5e1);
      addLabel(labelLayer, labelStyle, `${m}`, ox + 10, gy, 0xcbd5e1);
    }
  }
  gfx.rect(ox, oy, side, side).stroke({ color: 0x38bdf8, width: 2, alpha: 0.7 });

  if (opts.showZoneRegions) {
    for (const zr of snap.zoneRegions ?? []) {
      const st = zoneRegionStyle(zr.tags);
      if (zr.shape === 'rect') {
        const x = toScreenX(zr.x ?? 0);
        const y = toScreenY(zr.y ?? 0);
        const w = (zr.w ?? 0) * ppm;
        const h = (zr.h ?? 0) * ppm;
        gfx.rect(x, y, w, h).fill({ color: st.fill, alpha: 0.14 });
        if (st.dashed) drawDashedRect(gfx, x, y, w, h, st.stroke, 1.6, 0.88, 6);
        else gfx.rect(x, y, w, h).stroke({ color: st.stroke, width: 1.6, alpha: 0.85 });
        if (opts.showLabels) addLabel(labelLayer, labelStyle, `${st.short}:${zr.label || zr.id}`, x + w * 0.5, y + 11, st.stroke);
      } else if (zr.shape === 'circle') {
        const cx = toScreenX(zr.cx ?? 0);
        const cy = toScreenY(zr.cy ?? 0);
        const r = (zr.r ?? 1) * ppm;
        gfx.circle(cx, cy, r).fill({ color: st.fill, alpha: 0.14 }).stroke({ color: st.stroke, width: 1.6, alpha: 0.88 });
        if (opts.showLabels) addLabel(labelLayer, labelStyle, `${st.short}:${zr.label || zr.id}`, cx, cy, st.stroke);
      } else if (zr.shape === 'polygon' && zr.points && zr.points.length >= 3) {
        const spts = zr.points.map((p) => ({ x: toScreenX(p.x), y: toScreenY(p.y) }));
        gfx.poly(spts.flatMap((p) => [p.x, p.y])).fill({ color: st.fill, alpha: 0.14 });
        if (st.dashed) drawDashedPolygon(gfx, spts, st.stroke, 1.7, 0.9, 6);
        else gfx.poly(spts.flatMap((p) => [p.x, p.y])).stroke({ color: st.stroke, width: 1.6, alpha: 0.88 });
        if (opts.showLabels) {
          const mx = spts.reduce((acc, p) => acc + p.x, 0) / spts.length;
          const my = spts.reduce((acc, p) => acc + p.y, 0) / spts.length;
          addLabel(labelLayer, labelStyle, `${st.short}:${zr.label || zr.id}`, mx, my, st.stroke);
        }
      }
    }
  }

  if (opts.showPhysicsOverlay) {
    // Water and dry, impassable terrain
    for (const tz of snap.terrainZones ?? []) {
      const isVoid = tz.kind === 'void';
      const isDeep = tz.kind === 'water_deep';
      const fill = isVoid ? 0x6d28d9 : isDeep ? 0x1d4ed8 : 0x06b6d4;
      const stroke = isVoid ? 0xc4b5fd : isDeep ? 0x60a5fa : 0x22d3ee;
      const x = toScreenX(tz.x);
      const y = toScreenY(tz.y);
      const w = tz.w * ppm;
      const h = tz.h * ppm;
      const shape = tz.points ? gfx.poly(tz.points.flatMap(p => [toScreenX(p.x), toScreenY(p.y)])) : gfx.rect(x, y, w, h);
      shape.fill({ color: fill, alpha: isVoid || isDeep ? 0.22 : 0.15 })
        .stroke({ color: stroke, width: 1.8, alpha: 0.85 });
      if (opts.showLabels) addLabel(labelLayer, labelStyle, isVoid ? '禁行' : `${tz.kind}`, x + w * 0.5, y + 10, stroke);
    }

    // Bushes & canopies
    for (const bu of snap.bushes ?? []) {
      if (bu.bushMask) {
        const spans = bushSpans(bu.bushMask);
        const dx = bu.w * ppm / bu.bushMask.cols, dy = bu.h * ppm / bu.bushMask.rows;
        const x = toScreenX(bu.x), y = toScreenY(bu.y);
        for (let i = 0; i < spans.length; i += 3) {
          gfx.rect(x + spans[i] * dx, y + spans[i+1] * dy, spans[i+2] * dx, dy);
        }
        gfx.fill({ color: 0x84cc16, alpha: 0.38 });
        continue;
      }
      drawDashedRect(gfx, toScreenX(bu.x), toScreenY(bu.y), bu.w * ppm, bu.h * ppm, 0x84cc16, 1.3, 0.85, 4);
    }
    for (const sc of snap.scenery ?? []) {
      if (sc.kind === 'canopy') {
        drawDashedRect(gfx, toScreenX(sc.x), toScreenY(sc.y), sc.w * ppm, sc.h * ppm, 0x10b981, 1.2, 0.72, 5);
      }
    }

    // Obstacles (walls / baked_walls / covers / pillars / trees)
    for (const ob of snap.obstacles ?? []) {
      const x = toScreenX(ob.x);
      const y = toScreenY(ob.y);
      const w = ob.w * ppm;
      const h = ob.h * ppm;
      if (ob.points) {
        const color = ob.kind === 'pillar' ? 0xfacc15 : ob.kind === 'wall' ? 0xef4444 : 0xf97316;
        gfx.poly(ob.points.flatMap(p => [toScreenX(p.x), toScreenY(p.y)]))
          .fill({ color, alpha: 0.2 }).stroke({ color, width: 2, alpha: 0.95 });
      } else if (ob.kind === 'wall') {
        if (ob.style === 'baked_wall') {
          gfx.rect(x, y, w, h).fill({ color: 0xf43f5e, alpha: 0.16 });
          drawDashedRect(gfx, x, y, w, h, 0xfb7185, 2.0, 0.95, 5);
        } else {
          gfx.rect(x, y, w, h).fill({ color: 0xef4444, alpha: 0.22 }).stroke({ color: 0xef4444, width: 2.0, alpha: 0.95 });
        }
      } else if (ob.kind === 'pillar' || ob.kind === 'tree' || ob.kind === 'fountain') {
        const cx = x + w * 0.5;
        const cy = y + h * 0.5;
        const rad = Math.max(3, Math.min(w, h) * 0.5);
        gfx.circle(cx, cy, rad).fill({ color: 0xeab308, alpha: 0.18 }).stroke({ color: 0xfacc15, width: 1.6, alpha: 0.92 });
      } else {
        gfx.rect(x, y, w, h).fill({ color: 0xf97316, alpha: 0.2 }).stroke({ color: 0xf97316, width: 1.6, alpha: 0.92 });
      }
    }

    // Doors (cyan)
    for (const dr of snap.doors ?? []) {
      const cx = toScreenX(dr.x + dr.w / 2), cy = toScreenY(dr.y + dr.h / 2);
      const shape = doorOutline(gfx, dr, cx, cy, ppm);
      if (!dr.open) shape.fill({ color: 0x06b6d4, alpha: 0.34 });
      shape.stroke({ color: 0x22d3ee, width: 2.4, alpha: dr.open ? 0.4 : 1 });
      if (opts.showLabels) addLabel(labelLayer, labelStyle, `D:${dr.id}`, cx, cy - dr.h * ppm / 2 - 5, 0x67e8f9);
    }

    // Devices (purple diamond)
    for (const dev of snap.devices ?? []) {
      const cx = toScreenX(dev.x + dev.w * 0.5);
      const cy = toScreenY(dev.y + dev.h * 0.5);
      const r = Math.max(6, Math.min(dev.w, dev.h) * ppm * 0.5);
      gfx.moveTo(cx, cy - r).lineTo(cx + r, cy).lineTo(cx, cy + r).lineTo(cx - r, cy).closePath()
        .fill({ color: 0xa855f7, alpha: 0.28 }).stroke({ color: 0xd8b4fe, width: 2.0, alpha: 0.98 });
      if (opts.showLabels) addLabel(labelLayer, labelStyle, dev.id, cx, cy - r - 6, 0xe9d5ff);
    }

    // Containers / Chests (gold square + crosshair)
    for (const ch of snap.chests ?? []) {
      const cw = (ch.colliderW && ch.colliderW > 0 ? ch.colliderW : 1.6) * ppm;
      const chH = (ch.colliderH && ch.colliderH > 0 ? ch.colliderH : 1.6) * ppm;
      const cx = toScreenX(ch.x);
      const cy = toScreenY(ch.y);
      gfx.rect(cx - cw * 0.5, cy - chH * 0.5, cw, chH)
        .fill({ color: 0xfacc15, alpha: 0.24 }).stroke({ color: 0xfef08a, width: 2.0, alpha: 1.0 });
      gfx.moveTo(cx - 4, cy).lineTo(cx + 4, cy).moveTo(cx, cy - 4).lineTo(cx, cy + 4)
        .stroke({ color: 0xfef08a, width: 1.4, alpha: 1.0 });
      if (opts.showLabels) addLabel(labelLayer, labelStyle, `C:${ch.containerId || ch.tier}`, cx, cy + chH * 0.5 + 7, 0xfef08a);
    }

    // Ground items (highlight ground_hidden in pink!)
    for (const gi of snap.items ?? []) {
      const cx = toScreenX(gi.x);
      const cy = toScreenY(gi.y);
      const isHidden = gi.tier === 'ground_hidden' || gi.tier === 'hidden';
      if (isHidden) {
        gfx.circle(cx, cy, 8).stroke({ color: 0xf472b6, width: 2.4, alpha: 1.0 });
        if (opts.showLabels) addLabel(labelLayer, labelStyle, `暗:${gi.name}`, cx, cy - 11, 0xf9a8d4);
      } else {
        gfx.circle(cx, cy, 2.5).fill({ color: 0x34d399, alpha: 0.85 });
      }
    }
  }

  // Design layout container & door anchors (dashed magenta boxes) to expose server-vs-art drift
  if (opts.showLayoutAnchors) {
    const serverContainers = snap.chests ?? [];
    for (const it of manifestItems) {
      if (it.layer !== 'container' && it.layer !== 'door') continue;
      const w = Math.max(8, it.w * ppm);
      const h = Math.max(8, it.h * ppm);
      const cx = toScreenX(it.cx);
      const cy = toScreenY(it.cy);
      const col = it.layer === 'door' ? 0xf472b6 : 0xe879f9;
      if (it.rotDeg) {
        // Layout rotations use the same counter-clockwise convention as ExactScenePass.
        const angle = -it.rotDeg * Math.PI / 180;
        const c = Math.cos(angle), s = Math.sin(angle);
        const pts = [[-w, -h], [w, -h], [w, h], [-w, h]].map(([x, y]) => ({
          x: cx + (x * c - y * s) / 2, y: cy + (x * s + y * c) / 2,
        }));
        drawDashedPolygon(gfx, pts, col, 2, 0.95, 5);
      } else {
        drawDashedRect(gfx, cx - w * 0.5, cy - h * 0.5, w, h, col, 2, 0.95, 5);
      }
      // Draw drift connector line to nearest server container if > 2m away
      if (it.layer === 'container' && serverContainers.length > 0) {
        let bestD = Infinity;
        let bestC = serverContainers[0];
        for (const sc of serverContainers) {
          const d = Math.hypot(sc.x - it.cx, sc.y - it.cy);
          if (d < bestD) {
            bestD = d;
            bestC = sc;
          }
        }
        if (bestD > 2.0) {
          gfx.moveTo(cx, cy).lineTo(toScreenX(bestC.x), toScreenY(bestC.y))
            .stroke({ color: 0xf472b6, width: 1.1, alpha: 0.5 });
        }
      }
      if (opts.showLabels) {
        const short = it.url.split('/').pop()?.replace('.png', '').replace(/^(container|prop)_m\d+_/, '') ?? '';
        addLabel(labelLayer, labelStyle, `${it.layer === 'door' ? '稿门' : '稿箱'}:${short.slice(0, 14)}`, cx, cy, 0xf5d0fe);
      }
    }
  }
}
