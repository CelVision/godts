import { visionObstacle } from '../obstacleGeometry';
import type { ObstacleView, WorldSnapshot } from '../types';
import { MAP_SIZE, wrapDelta } from './math';

export class FogWalls {
  readonly list: ObstacleView[] = [];
  private mapId = -1;
  private source?: ObstacleView[];
  private sourceLength = -1;
  private staticCount = 0;

  // Static geometry is cached by the network layer. Doors are visibility
  // filtered and replaced every snapshot, so compare the actual opaque set.
  sync(snap: WorldSnapshot): boolean {
    const source = snap.obstacles;
    const length = source?.length ?? 0;
    let dirty = snap.mapId !== this.mapId || source !== this.source || length !== this.sourceLength;
    if (dirty) {
      this.mapId = snap.mapId;
      this.source = source;
      this.sourceLength = length;
      this.list.length = 0;
      if (source) {
        for (const ob of source) {
          const wall = visionObstacle(ob);
          if (wall) this.list.push(wall);
        }
      }
      this.staticCount = this.list.length;
    }
    let n = this.staticCount;
    if (snap.doors) {
      for (const d of snap.doors) {
        if (d.open || d.deviceKind === 'door_glass' || d.deviceKind === 'door_iron' || d.w <= 0 || d.h <= 0) continue;
        const old = this.list[n];
        if (!old || old.id !== d.id || old.x !== d.x || old.y !== d.y || old.w !== d.w || old.h !== d.h ||
          old.points?.[0]?.x !== d.points?.[0]?.x || old.points?.[0]?.y !== d.points?.[0]?.y) {
          this.list[n] = { id: d.id, kind: 'door_closed', points: d.points, x: d.x, y: d.y, w: d.w, h: d.h };
          dirty = true;
        }
        n++;
      }
    }
    if (this.list.length !== n) {
      this.list.length = n;
      dirty = true;
    }
    return dirty;
  }
}

// All coordinates are relative to the viewer. Only far-facing edges cast a
// shadow, keeping the visible face of the wall lit. All subpaths wind alike.
function projectEdge(ctx: CanvasRenderingContext2D, ax: number, ay: number, bx: number, by: number, reach: number) {
  if (ax * by - ay * bx <= 0) return;
  const la = Math.hypot(ax, ay);
  const lb = Math.hypot(bx, by);
  const ux = ax / la, uy = ay / la;
  const vx = bx / lb, vy = by / lb;
  ctx.moveTo(ax, ay);
  ctx.lineTo(bx, by);
  ctx.lineTo(bx + vx * reach, by + vy * reach);
  // At close range the endpoints of a long wall can be almost 180° apart.
  // Split the outer chord so it cannot cut back through the visible canvas.
  if (ux * vx + uy * vy < 0) {
    const mx = vy - uy, my = ux - vx;
    const scale = reach / Math.hypot(mx, my);
    ctx.lineTo(mx * scale, my * scale);
  }
  ctx.lineTo(ax + ux * reach, ay + uy * reach);
  ctx.closePath();
}

function projectWalls(
  ctx: CanvasRenderingContext2D, walls: readonly ObstacleView[], selfX: number, selfY: number,
  size: number, pixelsPerMeter: number, group?: string, nearby?: Set<string>,
): void {
  const half = size * 0.5;
  const reach = size * 1.6;
  ctx.save();
  ctx.translate(half, half);
  ctx.globalCompositeOperation = 'source-over';
  ctx.fillStyle = '#fff';
  ctx.beginPath();
  for (const ob of walls) {
    if (group && ob.shadowGroup !== group) continue;
    const dx = wrapDelta(ob.x + ob.w * 0.5 - selfX, MAP_SIZE) * pixelsPerMeter;
    const dy = wrapDelta(ob.y + ob.h * 0.5 - selfY, MAP_SIZE) * pixelsPerMeter;
    const hw = ob.w * 0.5 * pixelsPerMeter;
    const hh = ob.h * 0.5 * pixelsPerMeter;
    if (Math.abs(dx) > half + hw || Math.abs(dy) > half + hh) continue;
    if (!group && ob.shadowGroup) {
      nearby?.add(ob.shadowGroup);
      continue;
    }
    const x0 = dx - hw, y0 = dy - hh;
    if (ob.points && ob.points.length >= 3) {
      const last = ob.points[ob.points.length - 1];
      let ax = x0 + (last.x - ob.x) * pixelsPerMeter;
      let ay = y0 + (last.y - ob.y) * pixelsPerMeter;
      for (const p of ob.points) {
        const bx = x0 + (p.x - ob.x) * pixelsPerMeter;
        const by = y0 + (p.y - ob.y) * pixelsPerMeter;
        projectEdge(ctx, ax, ay, bx, by, reach);
        ax = bx;
        ay = by;
      }
    } else if (ob.kind === 'pillar') {
      const r = Math.min(hw, hh) * 0.92;
      const dist = Math.hypot(dx, dy);
      if (dist <= r + 1) continue;
      const tx = -dy * r / dist, ty = dx * r / dist;
      const scale = 1 + reach / Math.hypot(dx + tx, dy + ty);
      ctx.moveTo(dx + tx, dy + ty);
      ctx.lineTo((dx + tx) * scale, (dy + ty) * scale);
      ctx.lineTo((dx - tx) * scale, (dy - ty) * scale);
      ctx.lineTo(dx - tx, dy - ty);
      ctx.arc(dx, dy, r, Math.atan2(-ty, -tx), Math.atan2(ty, tx));
      ctx.closePath();
    } else {
      const x1 = dx + hw, y1 = dy + hh;
      if (x0 < 0 && x1 > 0 && y0 < 0 && y1 > 0) continue;
      projectEdge(ctx, x0, y0, x1, y0, reach);
      projectEdge(ctx, x1, y0, x1, y1, reach);
      projectEdge(ctx, x1, y1, x0, y1, reach);
      projectEdge(ctx, x0, y1, x0, y0, reach);
    }
  }
  // Rasterize the union once. Independent anti-aliased fills leave hairline
  // slits along shared projection rays, even with perfectly touching walls.
  ctx.fill('nonzero');
  ctx.restore();
}

// Keep the range mask and unrelated casters intact. Removing a footprint
// directly from the fog would reveal a rock even behind a closed door.
function excludeSurface(
  ctx: CanvasRenderingContext2D, walls: readonly ObstacleView[], group: string,
  selfX: number, selfY: number, size: number, ppm: number,
): void {
  const half = size / 2;
  ctx.save();
  ctx.translate(half, half);
  ctx.globalCompositeOperation = 'destination-out';
  ctx.fillStyle = ctx.strokeStyle = '#fff';
  ctx.beginPath();
  for (const ob of walls) {
    if (ob.shadowGroup !== group) continue;
    const x = (wrapDelta(ob.x + ob.w / 2 - selfX, MAP_SIZE) - ob.w / 2) * ppm;
    const y = (wrapDelta(ob.y + ob.h / 2 - selfY, MAP_SIZE) - ob.h / 2) * ppm;
    if (ob.points && ob.points.length >= 3) {
      for (let i = 0; i < ob.points.length; i++) {
        const p = ob.points[i];
        const px = x + (p.x - ob.x) * ppm;
        const py = y + (p.y - ob.y) * ppm;
        if (i === 0) ctx.moveTo(px, py);
        else ctx.lineTo(px, py);
      }
      ctx.closePath();
    } else {
      ctx.rect(x, y, ob.w * ppm, ob.h * ppm);
    }
  }
  ctx.fill('nonzero');
  // A simplified edge can leave a subpixel gap between two convex pieces.
  // Feather only this group's silhouette, never the final range/LOS mask.
  ctx.lineJoin = 'round';
  ctx.lineWidth = 1 + ppm * 0.10;
  ctx.stroke();
  ctx.restore();
}

interface ShadowBuffer {
  groups: Set<string>;
  layer?: CanvasRenderingContext2D;
}

const buffers = new WeakMap<CanvasRenderingContext2D, ShadowBuffer>();

export function drawWallShadows(
  ctx: CanvasRenderingContext2D, walls: readonly ObstacleView[], selfX: number, selfY: number,
  size: number, pixelsPerMeter: number,
): void {
  let buffer = buffers.get(ctx);
  if (!buffer) {
    buffer = { groups: new Set() };
    buffers.set(ctx, buffer);
  }
  buffer.groups.clear();
  projectWalls(ctx, walls, selfX, selfY, size, pixelsPerMeter, undefined, buffer.groups);
  if (!buffer.groups.size) return;
  const layer = buffer.layer ??= document.createElement('canvas').getContext('2d')!;
  if (layer.canvas.width !== size || layer.canvas.height !== size) {
    layer.canvas.width = layer.canvas.height = size;
  }
  ctx.save();
  ctx.globalCompositeOperation = 'source-over';
  for (const group of buffer.groups) {
    layer.clearRect(0, 0, size, size);
    projectWalls(layer, walls, selfX, selfY, size, pixelsPerMeter, group);
    excludeSurface(layer, walls, group, selfX, selfY, size, pixelsPerMeter);
    ctx.drawImage(layer.canvas, 0, 0);
  }
  ctx.restore();
}
