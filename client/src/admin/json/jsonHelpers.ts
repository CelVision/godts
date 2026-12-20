import type { AdminConfigRefsResponse } from '../types';

export type JsonPath = Array<string | number>;
export type JsonValueType = 'string' | 'number' | 'boolean' | 'null' | 'array' | 'object';

export interface LineDiffEntry {
  kind: 'same' | 'add' | 'del';
  text: string;
  oldLine?: number;
  newLine?: number;
}

export interface DetectedArrayTarget {
  path: JsonPath;
  pathKey: string;
  label: string;
  length: number;
}

export const CONFIG_FILE_LABELS: Record<string, string> = {
  'achievements.json': '成就定义',
  'ai_templates.json': 'NPC 行为蓝图与套招',
  'audio.json': '音效与 BGM 索引',
  'clubs_base6.json': '社团与基础六维',
  'combat_math.json': '战斗公式与天气参数',
  'dialogues.json': 'NPC / 剧情对话',
  'items_behavior.json': '道具行为定义',
  'loot_pools.json': '随机掉落池',
  'npcs.json': 'NPC 模板总表',
  'recipes.json': '常规合成配方',
  'setitems.json': '套装效果配置',
  'shops.json': '商店货架目录',
  'skills.json': '统一技能模组总表',
  'spawn_rules.json': 'NPC 阶段刷新规则',
  'special_craft.json': '特殊合成 (同调/超量/换装)',
  'titles.json': '头衔定义与加成',
  'weapon_actions.json': '武器攻击动作与前摇',
  'items/accessories.json': '图鉴 · 饰品',
  'items/ammo_traps.json': '图鉴 · 弹药与陷阱',
  'items/armor.json': '图鉴 · 防具',
  'items/consumables.json': '图鉴 · 补给消耗品',
  'items/special_materials.json': '图鉴 · 特殊与材料',
  'items/weapons.json': '图鉴 · 武器',
  'maps/index.json': '地图索引表',
};

export function resolveConfigDisplayLabel(path: string, refs: AdminConfigRefsResponse | null): string {
  if (CONFIG_FILE_LABELS[path]) return CONFIG_FILE_LABELS[path];
  const m = /^maps\/map_(\d+)\.json$/i.exec(path);
  if (m) {
    const idStr = String(Number(m[1]));
    const mapName = refs?.maps?.[idStr]?.name;
    return mapName ? `地图 #${idStr} · ${mapName}` : `地图 #${idStr}`;
  }
  return '';
}

export function isPlainObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

export function getValueType(v: unknown): JsonValueType {
  if (v === null) return 'null';
  if (Array.isArray(v)) return 'array';
  if (typeof v === 'object') return 'object';
  if (typeof v === 'number') return 'number';
  if (typeof v === 'boolean') return 'boolean';
  return 'string';
}

export function pathToKey(path: JsonPath): string {
  if (path.length === 0) return '$';
  return '$' + path.map((seg) => (typeof seg === 'number' ? `[${seg}]` : `.${seg}`)).join('');
}

export function getByPath(root: unknown, path: JsonPath): unknown {
  let cur: any = root;
  for (const seg of path) {
    if (cur === null || cur === undefined) return undefined;
    cur = cur[seg];
  }
  return cur;
}

function cloneContainer(v: unknown): any {
  if (Array.isArray(v)) return v.slice();
  if (isPlainObject(v)) return { ...v };
  return v;
}

export function setByPath(root: unknown, path: JsonPath, value: unknown): unknown {
  if (path.length === 0) return value;
  const clone = cloneContainer(root);
  const [head, ...rest] = path;
  if (Array.isArray(clone) && typeof head === 'number') {
    clone[head] = setByPath(clone[head], rest, value);
    return clone;
  }
  if (isPlainObject(clone) && typeof head === 'string') {
    clone[head] = setByPath(clone[head], rest, value);
    return clone;
  }
  return root;
}

export function deleteByPath(root: unknown, path: JsonPath): unknown {
  if (path.length === 0) return root;
  const parentPath = path.slice(0, -1);
  const last = path[path.length - 1];
  const parent = getByPath(root, parentPath);
  if (Array.isArray(parent) && typeof last === 'number') {
    const next = parent.slice();
    next.splice(last, 1);
    return setByPath(root, parentPath, next);
  }
  if (isPlainObject(parent) && typeof last === 'string') {
    const next = { ...parent };
    delete next[last];
    return setByPath(root, parentPath, next);
  }
  return root;
}

export function addObjectProperty(root: unknown, parentPath: JsonPath, key: string, value: unknown): unknown {
  const cleanKey = key.trim();
  if (!cleanKey) return root;
  const parent = getByPath(root, parentPath);
  if (!isPlainObject(parent)) return root;
  if (Object.prototype.hasOwnProperty.call(parent, cleanKey)) return root;
  return setByPath(root, parentPath, { ...parent, [cleanKey]: value });
}

export function appendArrayItem(root: unknown, arrayPath: JsonPath, value: unknown): unknown {
  const arr = getByPath(root, arrayPath);
  if (!Array.isArray(arr)) return root;
  return setByPath(root, arrayPath, [...arr, value]);
}

export function duplicateArrayItem(root: unknown, arrayPath: JsonPath, index: number): unknown {
  const arr = getByPath(root, arrayPath);
  if (!Array.isArray(arr) || index < 0 || index >= arr.length) return root;
  const cloned = JSON.parse(JSON.stringify(arr[index]));
  const next = arr.slice();
  next.splice(index + 1, 0, cloned);
  return setByPath(root, arrayPath, next);
}

export function moveArrayItem(root: unknown, arrayPath: JsonPath, index: number, delta: -1 | 1): unknown {
  const arr = getByPath(root, arrayPath);
  if (!Array.isArray(arr)) return root;
  const target = index + delta;
  if (index < 0 || index >= arr.length || target < 0 || target >= arr.length) return root;
  const next = arr.slice();
  const tmp = next[index];
  next[index] = next[target];
  next[target] = tmp;
  return setByPath(root, arrayPath, next);
}

export function convertLeafType(cur: unknown, nextType: JsonValueType): unknown {
  switch (nextType) {
    case 'string':
      return cur === null || cur === undefined ? '' : typeof cur === 'object' ? JSON.stringify(cur) : String(cur);
    case 'number': {
      const n = Number(cur);
      return Number.isFinite(n) ? n : 0;
    }
    case 'boolean':
      return Boolean(cur);
    case 'null':
      return null;
    case 'array':
      return Array.isArray(cur) ? cur : [];
    case 'object':
      return isPlainObject(cur) ? cur : {};
  }
}

export function resolveRefBadge(
  key: string | number,
  value: unknown,
  parentKey: string | number | undefined,
  refs: AdminConfigRefsResponse | null,
): string {
  if (!refs) return '';
  const kStr = String(key);
  const pStr = parentKey === undefined ? '' : String(parentKey);

  if (kStr === 'templateId' && typeof value === 'string' && value) {
    const it = refs.items?.[value];
    return it ? `${it.name} · ${it.kind} · 效${it.effect}/耐${it.stack}` : `未解析物品: ${value}`;
  }

  if (pStr === 'npcSpawns' && (typeof key === 'string' || typeof key === 'number')) {
    const npc = refs.npcs?.[kStr];
    return npc ? `${npc.name} (${npc.tier})` : '';
  }

  if ((kStr === 'npcId' || kStr === 'id') && pStr === 'npcs' && typeof value === 'number') {
    const npc = refs.npcs?.[String(value)];
    return npc ? npc.name : '';
  }

  if ((kStr === 'mapId' || pStr === 'mapIds' || pStr === 'exclude') && typeof value === 'number') {
    const mp = refs.maps?.[String(value)];
    return mp ? mp.name : '';
  }

  return '';
}

export function summarizeContainer(val: unknown, refs: AdminConfigRefsResponse | null): string {
  if (Array.isArray(val)) {
    return `[${val.length} 项]`;
  }
  if (!isPlainObject(val)) return '';
  const keys = Object.keys(val);

  // itemSpawns row preview
  if ('item' in val && isPlainObject(val.item) && typeof val.item.templateId === 'string') {
    const tid = val.item.templateId;
    const itemName = refs?.items?.[tid]?.name || (typeof val.item.name === 'string' ? val.item.name : tid);
    const stage = 'areaStage' in val ? `${val.areaStage}禁` : '';
    const cnt = 'count' in val ? `×${val.count}` : '';
    const tier = typeof val.spawnTier === 'string' ? val.spawnTier : '';
    return [stage, cnt, tier, itemName].filter(Boolean).join(' · ');
  }

  // Direct item / template preview
  if (typeof val.templateId === 'string' && val.templateId) {
    const it = refs?.items?.[val.templateId];
    const name = typeof val.name === 'string' && val.name ? val.name : it?.name || val.templateId;
    const kind = typeof val.kind === 'string' && val.kind ? val.kind : it?.kind || '';
    const eff = typeof val.effect === 'number' ? val.effect : it?.effect;
    return kind && eff !== undefined ? `${name} · ${kind} · 效${eff}` : `${name}`;
  }

  // NPC preview
  if (typeof val.name === 'string' && isPlainObject(val.aiProfile)) {
    const tier = typeof val.aiProfile.tier === 'string' ? val.aiProfile.tier : '';
    const idPrefix = typeof val.id === 'number' ? `#${val.id} ` : '';
    return `${idPrefix}${val.name}${tier ? ` · ${tier}` : ''}`;
  }

  // Spawn rule preview
  if ('typeId' in val && 'spawnStage' in val) {
    return `typeId=${val.typeId} · ${val.spawnStage} · ×${val.num ?? 0}`;
  }

  // Named object
  if (typeof val.name === 'string' && val.name) {
    const idPrefix = typeof val.id === 'number' ? `#${val.id} ` : '';
    return `${idPrefix}${val.name} {${keys.length}}`;
  }

  return `{${keys.length} 字段}`;
}

export function isEditableObjectArray(val: unknown): boolean {
  if (!Array.isArray(val)) return false;
  if (val.length === 0) return false;
  let objCount = 0;
  const sampleLen = Math.min(val.length, 10);
  for (let i = 0; i < sampleLen; i++) {
    if (isPlainObject(val[i])) objCount++;
  }
  return objCount === sampleLen;
}

export function detectObjectArrays(root: unknown, maxDepth = 4): DetectedArrayTarget[] {
  const out: DetectedArrayTarget[] = [];
  function walk(node: unknown, path: JsonPath, depth: number): void {
    if (depth > maxDepth) return;
    if (Array.isArray(node)) {
      if (isEditableObjectArray(node) || (node.length === 0 && path.length > 0)) {
        const key = pathToKey(path);
        const label = path
          .map((seg, idx) => (typeof seg === 'number' ? `[${seg}]` : idx === 0 ? seg : `.${seg}`))
          .join('');
        out.push({ path, pathKey: key, label: `${label} (${node.length})`, length: node.length });
      }
      const cap = Math.min(node.length, 6);
      for (let i = 0; i < cap; i++) {
        if (isPlainObject(node[i])) walk(node[i], [...path, i], depth + 1);
      }
      return;
    }
    if (isPlainObject(node)) {
      for (const k of Object.keys(node)) {
        walk(node[k], [...path, k], depth + 1);
      }
    }
  }
  walk(root, [], 0);
  return out;
}

export function extractTableColumns(arr: unknown[]): string[] {
  const cols: string[] = [];
  const seen = new Set<string>();
  const addCol = (c: string) => {
    if (!seen.has(c)) {
      seen.add(c);
      cols.push(c);
    }
  };
  const scanCount = Math.min(arr.length, 40);
  for (let i = 0; i < scanCount; i++) {
    const row = arr[i];
    if (!isPlainObject(row)) continue;
    for (const k of Object.keys(row)) {
      if (k === 'item' && isPlainObject(row[k])) {
        const sub = row[k] as Record<string, unknown>;
        addCol('item.templateId');
        for (const sk of Object.keys(sub)) {
          if (sk !== 'templateId') addCol(`item.${sk}`);
        }
      } else {
        addCol(k);
      }
    }
  }
  return cols;
}

export function getCellByColumn(row: Record<string, unknown>, col: string): unknown {
  if (col.startsWith('item.')) {
    const subKey = col.slice(5);
    return isPlainObject(row.item) ? row.item[subKey] : undefined;
  }
  return row[col];
}

export function columnToSubPath(rowIndex: number, col: string): JsonPath {
  if (col.startsWith('item.')) {
    return [rowIndex, 'item', col.slice(5)];
  }
  return [rowIndex, col];
}

export function createDefaultArrayItem(arr: unknown[]): unknown {
  for (let i = 0; i < arr.length; i++) {
    const sample = arr[i];
    if (isPlainObject(sample)) {
      const skeleton: Record<string, unknown> = {};
      for (const [k, v] of Object.entries(sample)) {
        if (k === 'item' && isPlainObject(v)) {
          skeleton[k] = { templateId: '' };
        } else if (typeof v === 'number') {
          skeleton[k] = 0;
        } else if (typeof v === 'boolean') {
          skeleton[k] = false;
        } else if (Array.isArray(v)) {
          skeleton[k] = [];
        } else if (isPlainObject(v)) {
          skeleton[k] = {};
        } else {
          skeleton[k] = '';
        }
      }
      return skeleton;
    }
  }
  return {};
}

export function collectDefaultExpandedKeys(root: unknown, maxDepth = 2): Set<string> {
  const keys = new Set<string>(['$']);
  function walk(node: unknown, path: JsonPath, depth: number): void {
    if (depth >= maxDepth) return;
    if (Array.isArray(node)) {
      keys.add(pathToKey(path));
      const cap = Math.min(node.length, 4);
      for (let i = 0; i < cap; i++) {
        if (isPlainObject(node[i]) || Array.isArray(node[i])) {
          walk(node[i], [...path, i], depth + 1);
        }
      }
      return;
    }
    if (isPlainObject(node)) {
      keys.add(pathToKey(path));
      for (const k of Object.keys(node)) {
        walk(node[k], [...path, k], depth + 1);
      }
    }
  }
  walk(root, [], 0);
  return keys;
}

export function findMatchingPaths(
  root: unknown,
  query: string,
  refs: AdminConfigRefsResponse | null,
  maxMatches = 300,
): { matchKeys: Set<string>; ancestorKeys: Set<string> } {
  const matchKeys = new Set<string>();
  const ancestorKeys = new Set<string>(['$']);
  const q = query.trim().toLowerCase();
  if (!q) return { matchKeys, ancestorKeys };

  function markAncestors(path: JsonPath): void {
    for (let i = 0; i <= path.length; i++) {
      ancestorKeys.add(pathToKey(path.slice(0, i)));
    }
  }

  function walk(node: unknown, path: JsonPath, parentKey?: string | number): void {
    if (matchKeys.size >= maxMatches) return;
    const key = path.length > 0 ? path[path.length - 1] : '$';
    const keyStr = String(key).toLowerCase();
    const pk = pathToKey(path);

    if (path.length > 0 && keyStr.includes(q)) {
      matchKeys.add(pk);
      markAncestors(path);
    }

    if (Array.isArray(node)) {
      for (let i = 0; i < node.length; i++) {
        walk(node[i], [...path, i], key);
        if (matchKeys.size >= maxMatches) return;
      }
      return;
    }

    if (isPlainObject(node)) {
      for (const k of Object.keys(node)) {
        walk(node[k], [...path, k], k);
        if (matchKeys.size >= maxMatches) return;
      }
      return;
    }

    const valStr = String(node).toLowerCase();
    const refBadge = resolveRefBadge(key, node, parentKey, refs).toLowerCase();
    if (valStr.includes(q) || (refBadge && refBadge.includes(q))) {
      matchKeys.add(pk);
      markAncestors(path);
    }
  }

  walk(root, [], undefined);
  return { matchKeys, ancestorKeys };
}

export function computeLineDiff(beforeText: string, afterText: string): LineDiffEntry[] {
  const a = beforeText.split('\n');
  const b = afterText.split('\n');

  // Guard against quadratic blowup on huge files (e.g., weapons.json > 17k lines)
  if (a.length * b.length > 900_000) {
    const out: LineDiffEntry[] = [];
    const maxLen = Math.max(a.length, b.length);
    for (let i = 0; i < maxLen; i++) {
      const av = i < a.length ? a[i] : undefined;
      const bv = i < b.length ? b[i] : undefined;
      if (av === bv && av !== undefined) {
        out.push({ kind: 'same', text: av, oldLine: i + 1, newLine: i + 1 });
      } else {
        if (av !== undefined) out.push({ kind: 'del', text: av, oldLine: i + 1 });
        if (bv !== undefined) out.push({ kind: 'add', text: bv, newLine: i + 1 });
      }
      if (out.length > 1500) break;
    }
    return out;
  }

  const n = a.length;
  const m = b.length;
  const dp: Uint16Array[] = Array.from({ length: n + 1 }, () => new Uint16Array(m + 1));
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
    }
  }

  const out: LineDiffEntry[] = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      out.push({ kind: 'same', text: a[i], oldLine: i + 1, newLine: j + 1 });
      i++;
      j++;
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      out.push({ kind: 'del', text: a[i], oldLine: i + 1 });
      i++;
    } else {
      out.push({ kind: 'add', text: b[j], newLine: j + 1 });
      j++;
    }
  }
  while (i < n) {
    out.push({ kind: 'del', text: a[i], oldLine: i + 1 });
    i++;
  }
  while (j < m) {
    out.push({ kind: 'add', text: b[j], newLine: j + 1 });
    j++;
  }
  return out;
}
