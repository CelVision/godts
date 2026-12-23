import type { ZoneTag } from '../types';

export const DEFAULT_PX_PER_METER = 32;
export const DEFAULT_MIN_DOOR_WIDTH_M = 2.2;
export const MAP_SIZE_M = 90;

export interface ZoneTagMeta {
  id: ZoneTag;
  label: string;
  short: string;
  fill: string;
  stroke: string;
}

export const ZONE_TAG_META: ZoneTagMeta[] = [
  { id: 'player_tp_safe', label: '玩家传送安全区', short: 'TP安全', fill: 'rgba(16, 185, 129, 0.22)', stroke: '#34d399' },
  { id: 'no_player_tp', label: '禁止玩家传送/出生', short: '禁TP', fill: 'rgba(225, 29, 72, 0.22)', stroke: '#fb7185' },
  { id: 'npc_forbidden', label: 'NPC 禁入区', short: '禁NPC', fill: 'rgba(244, 63, 94, 0.22)', stroke: '#fda4af' },
  { id: 'no_loot_spawn', label: '禁止刷物', short: '禁物', fill: 'rgba(245, 158, 11, 0.22)', stroke: '#fbbf24' },
  { id: 'no_trap_spawn', label: '禁止布雷', short: '禁雷', fill: 'rgba(249, 115, 22, 0.20)', stroke: '#fb923c' },
  { id: 'indoor_shelter', label: '室内避雨', short: '室内', fill: 'rgba(148, 163, 184, 0.24)', stroke: '#cbd5e1' },
  { id: 'full_lit_interior', label: '全照明室内', short: '全亮', fill: 'rgba(253, 224, 71, 0.20)', stroke: '#fde047' },
  { id: 'dark_room_roof', label: '可揭顶暗房', short: '暗房顶', fill: 'rgba(168, 85, 247, 0.22)', stroke: '#c084fc' },
  { id: 'water_deep', label: '深水禁行区', short: '深水', fill: 'rgba(37, 99, 235, 0.28)', stroke: '#60a5fa' },
  { id: 'water_wadeable', label: '浅水涉水区', short: '浅水', fill: 'rgba(6, 182, 212, 0.24)', stroke: '#22d3ee' },
];

export const ZONE_TAG_MAP = new Map<string, ZoneTagMeta>(ZONE_TAG_META.map((m) => [m.id, m]));

export function getZoneColors(tags?: string[]): { fill: string; stroke: string } {
  if (tags && tags.length > 0) {
    const meta = ZONE_TAG_MAP.get(tags[0]);
    if (meta) return { fill: meta.fill, stroke: meta.stroke };
  }
  return { fill: 'rgba(56, 189, 248, 0.18)', stroke: '#38bdf8' };
}

export function round2(v: number): number {
  return Math.round(v * 100) / 100;
}

export function toggleTagInList(list: string[] | undefined, tag: string): string[] {
  const cur = new Set(list ?? []);
  if (cur.has(tag)) cur.delete(tag);
  else cur.add(tag);
  return Array.from(cur);
}

export function sanitizeSlug(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_]+/g, '_')
    .replace(/^_+|_+$/g, '');
}
