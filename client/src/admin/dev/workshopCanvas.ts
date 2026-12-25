import type { DevPrefabAtomSummary, DevPrefabBuildingSummary, MapTemplateV2, RoomShellDef, Vec2 } from '../types';
import { DEFAULT_MIN_DOOR_WIDTH_M, getZoneColors } from './workshopConstants';

export interface DragState {
  sx: number;
  sy: number;
  cx: number;
  cy: number;
  mode: 'draw' | 'move';
  origX: number;
  origY: number;
}

export function drawRoomShellCanvas(
  canvas: HTMLCanvasElement,
  shell: RoomShellDef,
  ppm: number,
  img: HTMLImageElement | null,
  sel: { kind: 'collider' | 'door' | 'container'; id: string } | null,
  polyPts: Vec2[],
  drag: DragState | null,
): void {
  const ctx = canvas.getContext('2d');
  if (!ctx) return;
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  ctx.fillStyle = '#0f172a';
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  if (img) ctx.drawImage(img, 0, 0, canvas.width, canvas.height);

  ctx.strokeStyle = 'rgba(148,163,184,0.18)';
  ctx.lineWidth = 1;
  for (let m = 0; m <= shell.worldW; m++) {
    ctx.beginPath();
    ctx.moveTo(m * ppm, 0);
    ctx.lineTo(m * ppm, canvas.height);
    ctx.stroke();
  }
  for (let m = 0; m <= shell.worldH; m++) {
    ctx.beginPath();
    ctx.moveTo(0, m * ppm);
    ctx.lineTo(canvas.width, m * ppm);
    ctx.stroke();
  }

  const iz = shell.interiorZone;
  if (iz && iz.shape === 'rect') {
    ctx.fillStyle = 'rgba(16,185,129,0.16)';
    ctx.strokeStyle = '#34d399';
    ctx.lineWidth = 1.5;
    ctx.fillRect((iz.x ?? 0) * ppm, (iz.y ?? 0) * ppm, (iz.w ?? 0) * ppm, (iz.h ?? 0) * ppm);
    ctx.strokeRect((iz.x ?? 0) * ppm, (iz.y ?? 0) * ppm, (iz.w ?? 0) * ppm, (iz.h ?? 0) * ppm);
  }

  for (const col of shell.colliders ?? []) {
    const active = sel?.kind === 'collider' && sel.id === col.id;
    ctx.fillStyle = col.heightClass === 'low' ? 'rgba(249,115,22,0.30)' : 'rgba(239,68,68,0.32)';
    ctx.strokeStyle = active ? '#fef08a' : col.heightClass === 'low' ? '#fb923c' : '#f87171';
    ctx.lineWidth = active ? 2.5 : 1.5;
    if (col.shape === 'rect') {
      ctx.fillRect((col.x ?? 0) * ppm, (col.y ?? 0) * ppm, (col.w ?? 0) * ppm, (col.h ?? 0) * ppm);
      ctx.strokeRect((col.x ?? 0) * ppm, (col.y ?? 0) * ppm, (col.w ?? 0) * ppm, (col.h ?? 0) * ppm);
    } else if (col.shape === 'polygon' && col.points && col.points.length >= 3) {
      ctx.beginPath();
      col.points.forEach((pt, idx) => (idx === 0 ? ctx.moveTo(pt.x * ppm, pt.y * ppm) : ctx.lineTo(pt.x * ppm, pt.y * ppm)));
      ctx.closePath();
      ctx.fill();
      ctx.stroke();
    }
  }

  for (const ds of shell.doorSlots ?? []) {
    const warn = Math.max(ds.w, ds.h) < DEFAULT_MIN_DOOR_WIDTH_M;
    const active = sel?.kind === 'door' && sel.id === ds.id;
    ctx.fillStyle = warn ? 'rgba(251,191,36,0.35)' : 'rgba(34,211,238,0.32)';
    ctx.strokeStyle = active ? '#fef08a' : warn ? '#fbbf24' : '#22d3ee';
    ctx.lineWidth = active ? 2.5 : 1.5;
    ctx.save();
    ctx.translate((ds.x + ds.w / 2) * ppm, (ds.y + ds.h / 2) * ppm);
    ctx.rotate(((ds.rotDeg ?? 0) * Math.PI) / 180);
    const w = ds.w * ppm, h = ds.h * ppm;
    ctx.fillRect(-w / 2, -h / 2, w, h);
    ctx.strokeRect(-w / 2, -h / 2, w, h);
    ctx.restore();
  }

  for (const ct of shell.containerSlots ?? []) {
    const active = sel?.kind === 'container' && sel.id === ct.id;
    ctx.beginPath();
    ctx.arc(ct.x * ppm, ct.y * ppm, Math.max(6, ppm * 0.35), 0, Math.PI * 2);
    ctx.fillStyle = 'rgba(250,204,21,0.38)';
    ctx.fill();
    ctx.strokeStyle = active ? '#fff' : '#facc15';
    ctx.lineWidth = active ? 2.5 : 1.5;
    ctx.stroke();
  }

  if (polyPts.length > 0) {
    ctx.strokeStyle = '#fef08a';
    ctx.lineWidth = 2;
    ctx.beginPath();
    polyPts.forEach((pt, idx) => (idx === 0 ? ctx.moveTo(pt.x * ppm, pt.y * ppm) : ctx.lineTo(pt.x * ppm, pt.y * ppm)));
    ctx.stroke();
    ctx.fillStyle = '#fef08a';
    polyPts.forEach((pt) => ctx.fillRect(pt.x * ppm - 3, pt.y * ppm - 3, 6, 6));
  }

  if (drag?.mode === 'draw') {
    const x = Math.min(drag.sx, drag.cx) * ppm;
    const y = Math.min(drag.sy, drag.cy) * ppm;
    ctx.strokeStyle = '#38bdf8';
    ctx.setLineDash([5, 4]);
    ctx.strokeRect(x, y, Math.abs(drag.cx - drag.sx) * ppm, Math.abs(drag.cy - drag.sy) * ppm);
    ctx.setLineDash([]);
  }
}

export function drawWorkshopV2Overlay(
  canvas: HTMLCanvasElement,
  tmpl: MapTemplateV2 | null,
  shellMap: Map<string, RoomShellDef>,
  scale: number,
  showV2Overlay: boolean,
  sel: { kind: 'frame' | 'entity' | 'zone'; id: string } | null,
  tool: string,
  drag: DragState | null,
  buildingMap?: Map<string, DevPrefabBuildingSummary>,
  atomMap?: Map<string, DevPrefabAtomSummary>,
): void {
  const ctx = canvas.getContext('2d');
  if (!ctx) return;
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  if (!showV2Overlay || !tmpl) return;
  ctx.font = 'bold 11px monospace';

  for (const zr of tmpl.zoneRegions ?? []) {
    const { fill, stroke } = getZoneColors(zr.tags);
    const active = sel?.kind === 'zone' && sel.id === zr.id;
    ctx.fillStyle = fill;
    ctx.strokeStyle = active ? '#fef08a' : stroke;
    ctx.lineWidth = active ? 2.5 : 1.5;
    if (zr.shape === 'rect') {
      const x = (zr.x ?? 0) * scale;
      const y = (zr.y ?? 0) * scale;
      ctx.fillRect(x, y, (zr.w ?? 0) * scale, (zr.h ?? 0) * scale);
      ctx.strokeRect(x, y, (zr.w ?? 0) * scale, (zr.h ?? 0) * scale);
      ctx.fillStyle = '#fff';
      ctx.fillText(zr.label || zr.id, x + 4, y + 13);
    } else if (zr.shape === 'circle') {
      const cx = (zr.cx ?? 0) * scale;
      const cy = (zr.cy ?? 0) * scale;
      ctx.beginPath();
      ctx.arc(cx, cy, (zr.r ?? 1) * scale, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
      ctx.fillStyle = '#fff';
      ctx.fillText(zr.label || zr.id, cx - 20, cy + 4);
    } else if (zr.shape === 'polygon' && zr.points && zr.points.length >= 3) {
      ctx.beginPath();
      zr.points.forEach((pt, idx) => (idx === 0 ? ctx.moveTo(pt.x * scale, pt.y * scale) : ctx.lineTo(pt.x * scale, pt.y * scale)));
      ctx.closePath();
      ctx.fill();
      ctx.stroke();
      const mx = zr.points.reduce((a, p) => a + p.x, 0) / zr.points.length * scale;
      const my = zr.points.reduce((a, p) => a + p.y, 0) / zr.points.length * scale;
      ctx.fillStyle = '#fff';
      ctx.fillText(zr.label || zr.id, mx - 20, my + 4);
    }
  }

  for (const bp of tmpl.buildings ?? []) {
    const bdef = buildingMap?.get(bp.buildingId);
    const w = (bdef?.worldW ?? 10) * scale;
    const h = (bdef?.worldH ?? 10) * scale;
    ctx.save();
    ctx.translate(bp.x * scale + w * 0.5, bp.y * scale + h * 0.5);
    ctx.rotate(((bp.rotDeg ?? 0) * Math.PI) / 180);
    ctx.fillStyle = 'rgba(20,184,166,0.16)';
    ctx.strokeStyle = bdef?.skinEnabled ? '#2dd4bf' : '#5eead4';
    ctx.lineWidth = 2;
    ctx.fillRect(-w * 0.5, -h * 0.5, w, h);
    ctx.strokeRect(-w * 0.5, -h * 0.5, w, h);
    ctx.fillStyle = '#ccfbf1';
    ctx.fillText(`${bp.id} [${bp.buildingId}]`, -w * 0.5 + 4, -h * 0.5 + 14);
    ctx.restore();
  }

  for (const oe of tmpl.outdoorEntities ?? []) {
    const adef = atomMap?.get(oe.atomId);
    if (adef && adef.category === 'tile') continue;
    const r = Math.max(3, Math.min(8, ((adef?.worldW ?? 2) * 0.25) * scale));
    ctx.beginPath();
    ctx.arc(oe.x * scale, oe.y * scale, r, 0, Math.PI * 2);
    ctx.fillStyle = 'rgba(251,191,36,0.35)';
    ctx.fill();
    ctx.strokeStyle = '#fbbf24';
    ctx.lineWidth = 1.2;
    ctx.stroke();
  }

  for (const rf of tmpl.roomFrames ?? []) {
    const sh = shellMap.get(rf.shellId);
    const w = (sh?.worldW ?? 10) * scale;
    const h = (sh?.worldH ?? 10) * scale;
    const active = sel?.kind === 'frame' && sel.id === rf.id;
    ctx.save();
    ctx.translate(rf.x * scale + w * 0.5, rf.y * scale + h * 0.5);
    ctx.rotate(((rf.rotDeg ?? 0) * Math.PI) / 180);
    ctx.fillStyle = 'rgba(16,185,129,0.22)';
    ctx.strokeStyle = active ? '#fef08a' : '#34d399';
    ctx.lineWidth = active ? 2.5 : 2;
    ctx.fillRect(-w * 0.5, -h * 0.5, w, h);
    ctx.strokeRect(-w * 0.5, -h * 0.5, w, h);
    ctx.fillStyle = '#d1fae5';
    ctx.fillText(`${rf.id} (${rf.shellId})`, -w * 0.5 + 4, -h * 0.5 + 14);
    ctx.restore();
  }

  for (const en of tmpl.entities ?? []) {
    const active = sel?.kind === 'entity' && sel.id === en.id;
    const w = Math.max(10, (en.w ?? 2) * scale);
    const h = Math.max(10, (en.h ?? 2) * scale);
    ctx.fillStyle = 'rgba(192,132,252,0.30)';
    ctx.strokeStyle = active ? '#fef08a' : '#c084fc';
    ctx.lineWidth = active ? 2.5 : 1.5;
    ctx.fillRect(en.x * scale - w * 0.5, en.y * scale - h * 0.5, w, h);
    ctx.strokeRect(en.x * scale - w * 0.5, en.y * scale - h * 0.5, w, h);
  }

  if (drag?.mode === 'draw') {
    ctx.strokeStyle = '#38bdf8';
    ctx.setLineDash([6, 4]);
    if (tool === 'zone-rect') {
      ctx.strokeRect(
        Math.min(drag.sx, drag.cx) * scale,
        Math.min(drag.sy, drag.cy) * scale,
        Math.abs(drag.cx - drag.sx) * scale,
        Math.abs(drag.cy - drag.sy) * scale,
      );
    } else if (tool === 'zone-circle') {
      ctx.beginPath();
      ctx.arc(drag.sx * scale, drag.sy * scale, Math.hypot(drag.cx - drag.sx, drag.cy - drag.sy) * scale, 0, Math.PI * 2);
      ctx.stroke();
    }
    ctx.setLineDash([]);
  }
}
