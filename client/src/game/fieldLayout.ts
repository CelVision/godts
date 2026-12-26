import { computed, inject, onBeforeUnmount, onMounted, provide, ref, shallowRef, type InjectionKey } from 'vue';

export const panelNames = { pack: '背包', life: '角色状态', radar: '小地图', actions: '技能栏', arms: '武器栏' } as const;
export const presetNames = { standard: '标准', south: '左手集中', mirrored: '左右镜像' };
export type Preset = keyof typeof presetNames;
export type PanelId = keyof typeof panelNames;
export const panelIds = Object.keys(panelNames) as PanelId[];
type Point = [number, number];
export type Positions = Record<PanelId, Point>;
type Size = { width: number; height: number };
export type Box = Size & { x: number; y: number };
export type PanelBoxes = Record<PanelId, Box>;
type Preferences = {
  preset: Preset | 'custom';
  layout: Positions;
  rows: 1 | 2 | 3 | 4;
  merge: boolean;
  ask: boolean;
  names: boolean;
  rings: boolean;
};
const key = 'dts2d_neo_field_v1';
const dimensions: Record<PanelId, Size> = {
  pack: { width: 358, height: 119 },
  life: { width: 336, height: 202 },
  radar: { width: 278, height: 234 },
  actions: { width: 426, height: 150 },
  arms: { width: 248, height: 120 },
};

export function presetLayout(id: Preset): Positions {
  const left = id === 'mirrored' ? 1 : 0;
  return { pack: [left, 0], life: [left, 1], radar: [1 - left, 0], actions: [0.5, 1], arms: [1 - left, 1] };
}

export function parseFieldPreferences(raw: string | null): Preferences {
  const pref: Preferences = {
    preset: 'standard', layout: presetLayout('standard'), rows: 3, merge: true, ask: true, names: false, rings: false,
  };
  try {
    const value = JSON.parse(raw ?? 'null');
    if (!value || typeof value !== 'object') return pref;
    if ([1, 2, 3, 4].includes(value.rows)) pref.rows = value.rows;
    for (const k of ['merge', 'ask', 'names', 'rings'] as const) {
      if (typeof value[k] === 'boolean') pref[k] = value[k];
    }
    if (typeof value.preset === 'string' && Object.hasOwn(presetNames, value.preset)) {
      pref.preset = value.preset;
      pref.layout = presetLayout(value.preset);
    } else if (value.preset === 'custom' && panelIds.every(id => {
      const p = value.layout?.[id];
      return Array.isArray(p) && p.length === 2 && p.every(n => Number.isFinite(n) && n >= 0 && n <= 1);
    })) {
      pref.preset = 'custom';
      pref.layout = Object.fromEntries(panelIds.map(id => [id, value.layout[id]])) as Positions;
    }
  } catch { /* A corrupt preference must not block a match. */ }
  return pref;
}

export function fieldMetrics(w: number, h: number) {
  const scale = Math.max(0.2, Math.min(1.16, w / 1220, h / 825, Math.max(1, w / 1800)));
  const margin = Math.round(26 * scale);
  const width = w - 2 * margin;
  const height = h - margin - Math.ceil(39 * scale);
  const aim = { x: w / 2 - 210 * scale, y: h / 2 - 165 * scale, width: 420 * scale, height: 330 * scale };
  const time = { x: w / 2 - 164 * scale, y: margin, width: 328 * scale, height: 72 * scale };
  return { scale, margin, width, height, aim, time };
}
export type Metrics = ReturnType<typeof fieldMetrics>;

export function panelBoxes(m: Metrics, layout: Positions, south = false): PanelBoxes {
  const boxes = {} as PanelBoxes;
  for (const id of panelIds) {
    const width = Math.round(dimensions[id].width * m.scale);
    const height = Math.round(dimensions[id].height * m.scale);
    boxes[id] = { width, height, x: Math.round(m.margin + (m.width - width) * layout[id][0]),
      y: Math.round(m.margin + (m.height - height) * layout[id][1]) };
  }
  if (south) boxes.pack.y = boxes.life.y - boxes.pack.height - Math.round(9 * m.scale);
  return boxes;
}
export function relativePositions(m: Metrics, boxes: PanelBoxes): Positions {
  const clamp = (v: number) => Math.min(1, Math.max(0, v));
  const points = {} as Positions;
  for (const id of panelIds) {
    const b = boxes[id];
    points[id] = [clamp((b.x - m.margin) / (m.width - b.width)), clamp((b.y - m.margin) / (m.height - b.height))];
  }
  return points;
}

function intersects(a: Box, b: Box, gap: number): boolean {
  return a.x < b.x + b.width + gap && a.x + a.width + gap > b.x &&
    a.y < b.y + b.height + gap && a.y + a.height + gap > b.y;
}

export function fits(m: Metrics, b: PanelBoxes): boolean {
  const occupied = [m.aim, m.time];
  for (const id of panelIds) {
    const box = b[id];
    if (occupied.some(other => intersects(box, other, Math.round(m.scale * 5)))) return false;
    occupied.push(box);
  }
  return !!findNearbyPosition(m, b, 1);
}

// The loot list follows the bag, with a free corner as fallback for custom layouts.
function findNearbyPosition(m: Metrics, boxes: PanelBoxes, rows: number) {
  const { pack } = boxes;
  const { scale, margin } = m;
  const gap = Math.round(13 * scale);
  const obstacles = [...Object.values(boxes), m.aim, m.time];
  const width = pack.width;
  const right = margin + m.width - width;
  for (let n = rows; n >= 1; n--) {
    const height = Math.ceil(Math.max(136, 70 + 51 * n) * scale);
    const bottom = m.height + margin - height;
    const xs = [pack.x, margin, right];
    const ys = [pack.y + pack.height + gap, pack.y - height - gap, margin, bottom];
    // The edges of an available rectangle meet another panel or the viewport.
    for (const b of obstacles) {
      xs.push(b.x + b.width + 3, b.x - width - 3);
      ys.push(b.y + b.height + 3, b.y - height - 3);
    }
    for (const x of xs) {
      if (x < margin || x > right) continue;
      for (const y of ys) {
        if (y < margin || y > bottom) continue;
        const box = { x, y, width, height };
        if (!obstacles.some(b => intersects(box, b, 3))) return { box, rows: n };
      }
    }
  }
}

export function nearbyPosition(m: Metrics, boxes: PanelBoxes, rows: number) {
  return findNearbyPosition(m, boxes, rows) ?? {
    box: { x: m.margin, y: m.margin, width: boxes.pack.width, height: 136 * m.scale }, rows: 1,
  };
}

export function boxStyle(box: Box, scale: number) {
  return { left: box.x + 'px', top: box.y + 'px', width: (box.width / scale) + 'px',
    height: (box.height / scale) + 'px', transform: 'scale(' + scale + ')', transformOrigin: 'top left' };
}

function makeLayout() {
  const profileOpen = ref(false);
  const saved = ref(true);
  let initial: string | null = null;
  try { initial = localStorage.getItem(key); } catch { saved.value = false; }
  const prefs = ref(parseFieldPreferences(initial));
  const metrics = shallowRef(fieldMetrics(window.innerWidth, window.innerHeight));
  const resize = () => { metrics.value = fieldMetrics(window.innerWidth, window.innerHeight); };
  onMounted(() => window.addEventListener('resize', resize));
  onBeforeUnmount(() => window.removeEventListener('resize', resize));

  const editing = ref(false);
  const draft = shallowRef<Positions>(prefs.value.layout);
  const configured = computed(() => panelBoxes(metrics.value, prefs.value.layout, prefs.value.preset === 'south'));
  const fallback = computed(() => !fits(metrics.value, configured.value));
  const boxes = computed(() => editing.value ? panelBoxes(metrics.value, draft.value) :
    fallback.value ? panelBoxes(metrics.value, presetLayout('standard')) : configured.value);
  const valid = computed(() => fits(metrics.value, boxes.value));
  function save(changes: Partial<Preferences>) {
    Object.assign(prefs.value, changes);
    try {
      localStorage.setItem(key, JSON.stringify(prefs.value));
      saved.value = true;
    } catch { saved.value = false; }
  }
  function preset(id: Preset) { save({ preset: id, layout: presetLayout(id) }); }
  function edit() {
    draft.value = relativePositions(metrics.value, boxes.value);
    editing.value = true;
  }
  function finish(accept: boolean) {
    if (accept && !valid.value) return;
    if (accept) save({ layout: draft.value, preset: 'custom' });
    editing.value = false;
  }
  return { profileOpen, prefs, saved, save, preset, metrics, boxes, editing, valid, fallback, edit, finish, draft };
}
const layoutKey: InjectionKey<ReturnType<typeof makeLayout>> = Symbol('fieldLayout');
export function provideFieldLayout() {
  const layout = makeLayout();
  provide(layoutKey, layout);
  return layout;
}
export function useFieldLayout() { return inject(layoutKey)!; }
