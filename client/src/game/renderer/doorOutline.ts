import type { Graphics } from 'pixi.js';
import type { DoorView } from '../types';

// Project corners relative to the displayed center so a wrapped door stays together.
export function doorOutline(g: Graphics, dr: DoorView, cx: number, cy: number, ppm: number): Graphics {
  const p = dr.points;
  if (p?.length !== 4) {
    const w = dr.w * ppm, h = dr.h * ppm;
    return g.rect(cx - w / 2, cy - h / 2, w, h);
  }
  const x = dr.x + dr.w / 2, y = dr.y + dr.h / 2;
  g.moveTo(cx + (p[0].x - x) * ppm, cy + (p[0].y - y) * ppm);
  for (let i = 1; i < 4; i++) {
    g.lineTo(cx + (p[i].x - x) * ppm, cy + (p[i].y - y) * ppm);
  }
  return g.closePath();
}
