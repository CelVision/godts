<template>
  <div class="space-y-3 text-xs">
    <!-- Top Controls -->
    <div class="adm-card p-3 flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="selectedTid" class="adm-input min-w-[260px]" :disabled="busy" @change="loadMap(selectedTid)">
          <option v-for="t in templates" :key="t.templateId" :value="t.templateId">
            {{ String(t.slotId).padStart(2, '0') }} · {{ t.name }} ({{ t.templateId }}) [v{{ t.schemaVersion || 1 }}]
          </option>
        </select>
        <span
          v-if="tmpl"
          class="px-2 py-0.5 rounded font-mono text-[11px]"
          :class="tmpl.schemaVersion === 2 ? 'bg-emerald-900/70 text-emerald-200' : 'bg-slate-700 text-slate-200'"
        >
          Schema v{{ tmpl.schemaVersion || 1 }}
        </span>
        <button v-if="tmpl && tmpl.schemaVersion !== 2" type="button" class="adm-btn" @click="tmpl.schemaVersion = 2">
          启用 V2 字段
        </button>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="adm-btn" :disabled="busy || !tmpl" @click="refreshInspect">刷新渲染</button>
        <button type="button" class="adm-btn adm-btn-primary" :disabled="busy || !tmpl" @click="saveTemplate">
          {{ saving ? '保存中...' : '保存并热重载' }}
        </button>
      </div>
    </div>

    <!-- Tool Strip & Layer Toggles -->
    <div class="adm-card p-2 flex flex-wrap items-center gap-2">
      <button v-for="t in tools" :key="t.id" type="button" class="adm-btn py-1 px-2.5" :class="tool === t.id ? 'adm-btn-primary' : ''" @click="tool = t.id">
        {{ t.label }}
      </button>
      <div class="w-px h-5 bg-slate-700 mx-1"></div>
      <label class="flex items-center gap-1 cursor-pointer"><input v-model="layers.showGroundBase" type="checkbox" @change="renderBase" />底模</label>
      <label class="flex items-center gap-1 cursor-pointer"><input v-model="layers.showExactScene" type="checkbox" @change="renderBase" />旧摆件</label>
      <label class="flex items-center gap-1 cursor-pointer"><input v-model="layers.showLiveEntities" type="checkbox" @change="renderBase" />实体</label>
      <label class="flex items-center gap-1 cursor-pointer"><input v-model="layers.showPhysicsOverlay" type="checkbox" @change="renderBase" />碰撞叠加</label>
      <label class="flex items-center gap-1 cursor-pointer"><input v-model="showV2Overlay" type="checkbox" @change="drawOverlay" />V2层</label>
      <span class="font-mono text-slate-400 ml-auto">{{ hoverCoord }}</span>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/60 px-3 py-2 text-emerald-200">{{ statusMsg }}</div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/60 px-3 py-2 text-rose-200">{{ errorMsg }}</div>

    <!-- Main 900x900 Canvas + Inspector -->
    <div class="grid grid-cols-1 xl:grid-cols-[900px_1fr] gap-4 items-start">
      <div class="adm-card p-2 bg-[#05060a] overflow-auto">
        <div class="relative w-[900px] h-[900px] shrink-0">
          <div ref="pixiHost" class="absolute inset-0 w-[900px] h-[900px]"></div>
          <canvas
            ref="overlayRef"
            width="900"
            height="900"
            class="absolute inset-0 w-[900px] h-[900px] cursor-crosshair"
            @mousedown="onDown"
            @mousemove="onMove"
            @mouseup="onUp"
            @mouseleave="onUp"
          ></canvas>
        </div>
      </div>

      <div class="space-y-3 max-h-[916px] overflow-y-auto pr-1">
        <!-- Tool Options -->
        <div v-if="tool === 'place-shell'" class="adm-card p-3 space-y-2 border-emerald-500/40">
          <div class="font-bold text-emerald-300">选择要装配的房间壳</div>
          <select v-model="placeShellId" class="adm-input w-full">
            <option value="">-- 请先在房间壳工坊创建 --</option>
            <option v-for="sh in shells" :key="sh.shellId" :value="sh.shellId">{{ sh.shellId }} · {{ sh.name }} ({{ sh.worldW }}×{{ sh.worldH }}m)</option>
          </select>
          <div class="text-[11px] text-slate-400">点击左侧地图放置房间壳左上角坐标</div>
        </div>

        <div v-if="tool === 'place-entity'" class="adm-card p-3 space-y-2 border-purple-500/40">
          <div class="font-bold text-purple-300">新对象模板</div>
          <input v-model="newEnt.prefabId" class="adm-input w-full font-mono" placeholder="prefabId (e.g. prop.crate)" />
          <select v-model="newEnt.asset" class="adm-input w-full font-mono text-[11px]">
            <option value="">-- 选择贴图 --</option>
            <option v-for="a in assets" :key="a.path" :value="a.path">[{{ a.category }}] {{ a.name }}</option>
          </select>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">宽 (m)</span><input v-model.number="newEnt.w" type="number" step="0.5" class="adm-input w-full font-mono" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">高 (m)</span><input v-model.number="newEnt.h" type="number" step="0.5" class="adm-input w-full font-mono" /></label>
          </div>
          <div class="text-[11px] text-slate-400">点击左侧地图放置对象中心点</div>
        </div>

        <!-- Selected Item Inspector -->
        <div v-if="selFrame" class="adm-card p-3 space-y-2 border-emerald-500/40">
          <div class="flex items-center justify-between">
            <span class="font-bold text-emerald-300">房间实例: {{ selFrame.id }}</span>
            <button type="button" class="text-rose-400 hover:underline" @click="deleteSelected">删除</button>
          </div>
          <div class="font-mono text-[11px] text-slate-400">shellId: {{ selFrame.shellId }}</div>
          <div class="grid grid-cols-3 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">X</span><input v-model.number="selFrame.x" type="number" step="0.5" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">Y</span><input v-model.number="selFrame.y" type="number" step="0.5" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">旋转°</span><input v-model.number="selFrame.rotDeg" type="number" step="15" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
          </div>
          <div class="flex gap-2">
            <button type="button" class="adm-btn py-1 px-2" @click="rotateFrame(-90)">-90°</button>
            <button type="button" class="adm-btn py-1 px-2" @click="rotateFrame(90)">+90°</button>
          </div>
        </div>

        <div v-if="selEntity" class="adm-card p-3 space-y-2 border-purple-500/40">
          <div class="flex items-center justify-between">
            <span class="font-bold text-purple-300">对象: {{ selEntity.id }}</span>
            <button type="button" class="text-rose-400 hover:underline" @click="deleteSelected">删除</button>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">X</span><input v-model.number="selEntity.x" type="number" step="0.5" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">Y</span><input v-model.number="selEntity.y" type="number" step="0.5" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">W</span><input v-model.number="selEntity.w" type="number" step="0.5" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">H</span><input v-model.number="selEntity.h" type="number" step="0.5" class="adm-input w-full font-mono" @change="drawOverlay" /></label>
          </div>
          <div class="grid grid-cols-2 gap-1 text-[11px]">
            <label class="flex items-center gap-1"><input v-model="selEntity.blocksMove" type="checkbox" /> 阻移动</label>
            <label class="flex items-center gap-1"><input v-model="selEntity.blocksVision" type="checkbox" /> 挡视野</label>
            <label class="flex items-center gap-1"><input v-model="selEntity.blocksBullets" type="checkbox" /> 挡子弹</label>
            <label class="flex items-center gap-1"><input v-model="selEntity.castsShadow" type="checkbox" /> 投阴影</label>
          </div>
        </div>

        <div v-if="selZone" class="adm-card p-3 space-y-2 border-sky-500/40">
          <div class="flex items-center justify-between">
            <span class="font-bold text-sky-300">语义区: {{ selZone.id }}</span>
            <button type="button" class="text-rose-400 hover:underline" @click="deleteSelected">删除</button>
          </div>
          <input v-model="selZone.label" class="adm-input w-full" placeholder="区域中文标签" />
          <div class="grid grid-cols-2 gap-1 text-[11px]">
            <label v-for="tg in ZONE_TAG_META" :key="tg.id" class="flex items-center gap-1 cursor-pointer">
              <input type="checkbox" :checked="selZone.tags?.includes(tg.id)" @change="selZone.tags = toggleTagInList(selZone.tags, tg.id); drawOverlay()" />
              <span :style="{ color: tg.stroke }">{{ tg.short }}</span>
            </label>
          </div>
        </div>

        <!-- Base Floor -->
        <div v-if="tmpl" class="adm-card p-3 space-y-2">
          <div class="font-bold text-slate-200">L0 底模声明 (baseFloor)</div>
          <select v-model="baseFloorAsset" class="adm-input w-full font-mono text-[11px]">
            <option value="">-- 未指定（沿用 v1）--</option>
            <option v-for="a in tileAssets" :key="a.path" :value="a.path">{{ a.name }}</option>
          </select>
          <div v-if="tmpl.baseFloor" class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">tileMeters</span><input v-model.number="tmpl.baseFloor.tileMeters" type="number" class="adm-input w-full font-mono" /></label>
            <label class="flex items-center gap-1 pt-4"><input v-model="tmpl.baseFloor.isFullMap" type="checkbox" /> 整图底模</label>
          </div>
        </div>

        <!-- Lists -->
        <div v-if="tmpl" class="adm-card p-3 space-y-2 text-[11px] font-mono">
          <div class="font-bold text-slate-200 font-sans">V2 装配清单</div>
          <div class="text-slate-400">L3 建筑 ({{ tmpl.buildings?.length ?? 0 }})</div>
          <div class="flex flex-wrap gap-1">
            <span v-for="bp in tmpl.buildings ?? []" :key="bp.id" class="px-1.5 py-0.5 rounded bg-teal-950/60 border border-teal-500/40 text-teal-200">{{ bp.id }} · {{ bp.buildingId }}</span>
          </div>
          <div class="text-slate-400">L4 室外散件 ({{ tmpl.outdoorEntities?.length ?? 0 }})</div>
          <div class="text-slate-400">房间壳 ({{ tmpl.roomFrames?.length ?? 0 }})</div>
          <div class="flex flex-wrap gap-1">
            <button v-for="rf in tmpl.roomFrames ?? []" :key="rf.id" type="button" class="px-1.5 py-0.5 rounded bg-emerald-950/60 border border-emerald-500/40" @click="sel = { kind: 'frame', id: rf.id }; drawOverlay()">{{ rf.id }}</button>
          </div>
          <div class="text-slate-400">独立对象 ({{ tmpl.entities?.length ?? 0 }})</div>
          <div class="flex flex-wrap gap-1">
            <button v-for="en in tmpl.entities ?? []" :key="en.id" type="button" class="px-1.5 py-0.5 rounded bg-purple-950/60 border border-purple-500/40" @click="sel = { kind: 'entity', id: en.id }; drawOverlay()">{{ en.id }}</button>
          </div>
          <div class="text-slate-400">语义区 ({{ tmpl.zoneRegions?.length ?? 0 }})</div>
          <div class="flex flex-wrap gap-1">
            <button v-for="zr in tmpl.zoneRegions ?? []" :key="zr.id" type="button" class="px-1.5 py-0.5 rounded bg-sky-950/60 border border-sky-500/40" @click="sel = { kind: 'zone', id: zr.id }; drawOverlay()">{{ zr.label || zr.id }}</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { ArenaRenderer, type ArenaInspectOptions } from '../../game/renderer';
import { apiDevAssetsList, apiDevGetTemplate, apiDevInspectMap, apiDevPrefabs, apiDevRoomShells, apiDevSaveTemplate, apiDevTemplates } from '../api';
import type { DevAssetEntry, DevInspectMapResponse, DevPrefabAtomSummary, DevPrefabBuildingSummary, DevTemplateSummary, MapTemplateV2, RoomFramePlacement, RoomShellDef, SceneEntity, ZoneRegion } from '../types';
import { MAP_SIZE_M, ZONE_TAG_META, round2, toggleTagInList } from './workshopConstants';
import { drawWorkshopV2Overlay, type DragState } from './workshopCanvas';

type Tool = 'select' | 'place-shell' | 'place-entity' | 'zone-rect' | 'zone-circle';
const tools: Array<{ id: Tool; label: string }> = [
  { id: 'select', label: '选择/拖动' },
  { id: 'place-shell', label: '放房间壳' },
  { id: 'place-entity', label: '放独立对象' },
  { id: 'zone-rect', label: '画矩形语义区' },
  { id: 'zone-circle', label: '画圆形语义区' },
];
const SCALE = 900 / MAP_SIZE_M; // 10 px/m

const props = defineProps<{ token: string }>();
const pixiHost = ref<HTMLElement | null>(null);
const overlayRef = ref<HTMLCanvasElement | null>(null);
const templates = ref<DevTemplateSummary[]>([]);
const shells = ref<RoomShellDef[]>([]);
const assets = ref<DevAssetEntry[]>([]);
const prefabAtoms = ref<DevPrefabAtomSummary[]>([]);
const prefabBuildings = ref<DevPrefabBuildingSummary[]>([]);
const selectedTid = ref('');
const tmpl = ref<MapTemplateV2 | null>(null);
const inspectDetail = ref<DevInspectMapResponse | null>(null);
const busy = ref(false);
const saving = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');
const hoverCoord = ref('-');
const tool = ref<Tool>('select');
const showV2Overlay = ref(true);
const placeShellId = ref('');
const newEnt = reactive({ prefabId: 'prop.custom', asset: '', w: 3, h: 3 });
const sel = ref<{ kind: 'frame' | 'entity' | 'zone'; id: string } | null>(null);
const drag = ref<DragState | null>(null);
const layers = reactive<ArenaInspectOptions>({ fullLight: true, showGroundBase: true, showExactScene: true, showLiveEntities: true, showPhysicsOverlay: true, showLayoutAnchors: false, showLabels: false });
let renderer: ArenaRenderer | null = null;
const shellMap = computed(() => new Map(shells.value.map((s) => [s.shellId, s])));
const buildingMap = computed(() => new Map(prefabBuildings.value.map((b) => [b.buildingId, b])));
const atomMap = computed(() => new Map(prefabAtoms.value.map((a) => [a.atomId, a])));
const tileAssets = computed(() => assets.value.filter((a) => a.category === 'tiles'));

const baseFloorAsset = computed({
  get: () => tmpl.value?.baseFloor?.asset ?? '',
  set: (v: string) => {
    if (!tmpl.value) return;
    tmpl.value.baseFloor = v ? { asset: v, tileMeters: tmpl.value.baseFloor?.tileMeters ?? 90, isFullMap: tmpl.value.baseFloor?.isFullMap ?? true } : undefined;
  },
});

const selFrame = computed<RoomFramePlacement | null>(() => (sel.value?.kind === 'frame' ? tmpl.value?.roomFrames?.find((f) => f.id === sel.value!.id) ?? null : null));
const selEntity = computed<SceneEntity | null>(() => (sel.value?.kind === 'entity' ? tmpl.value?.entities?.find((e) => e.id === sel.value!.id) ?? null : null));
const selZone = computed<ZoneRegion | null>(() => (sel.value?.kind === 'zone' ? tmpl.value?.zoneRegions?.find((z) => z.id === sel.value!.id) ?? null : null));

function ensureArrays(): void {
  if (!tmpl.value) return;
  tmpl.value.roomFrames = tmpl.value.roomFrames ?? [];
  tmpl.value.entities = tmpl.value.entities ?? [];
  tmpl.value.zoneRegions = tmpl.value.zoneRegions ?? [];
}

function renderBase(): void {
  if (!renderer || !inspectDetail.value) return;
  renderer.renderInspect(inspectDetail.value.snapshot, layers);
}

async function initAll(): Promise<void> {
  busy.value = true;
  errorMsg.value = '';
  try {
    if (pixiHost.value && !renderer) {
      renderer = new ArenaRenderer();
      await renderer.init(pixiHost.value);
    }
    const [tRes, sRes, aRes, pRes] = await Promise.all([apiDevTemplates(props.token), apiDevRoomShells(props.token), apiDevAssetsList(props.token), apiDevPrefabs(props.token)]);
    templates.value = tRes.templates;
    shells.value = sRes.shells;
    assets.value = aRes.assets;
    prefabAtoms.value = pRes.atoms;
    prefabBuildings.value = pRes.buildings;
    if (shells.value.length > 0 && !placeShellId.value) placeShellId.value = shells.value[0].shellId;
    if (templates.value.length > 0) await loadMap(templates.value[0].templateId);
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    busy.value = false;
  }
}

async function loadMap(tid: string): Promise<void> {
  if (!tid) return;
  busy.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  sel.value = null;
  try {
    selectedTid.value = tid;
    const [t, insp] = await Promise.all([apiDevGetTemplate(props.token, tid), apiDevInspectMap(props.token, tid)]);
    tmpl.value = t;
    ensureArrays();
    inspectDetail.value = insp;
    renderBase();
    drawOverlay();
    window.setTimeout(() => { renderBase(); drawOverlay(); }, 350);
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    busy.value = false;
  }
}

async function refreshInspect(): Promise<void> {
  if (!selectedTid.value) return;
  inspectDetail.value = await apiDevInspectMap(props.token, selectedTid.value);
  renderBase();
  drawOverlay();
}

async function saveTemplate(): Promise<void> {
  if (!tmpl.value) return;
  saving.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    await apiDevSaveTemplate(props.token, tmpl.value.templateId, tmpl.value);
    await refreshInspect();
    templates.value = (await apiDevTemplates(props.token)).templates;
    statusMsg.value = `已保存并热重载 ${tmpl.value.templateId}`;
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    saving.value = false;
  }
}

function rotateFrame(delta: number): void {
  if (!selFrame.value) return;
  selFrame.value.rotDeg = (((selFrame.value.rotDeg ?? 0) + delta) % 360 + 360) % 360;
  drawOverlay();
}

function deleteSelected(): void {
  if (!tmpl.value || !sel.value) return;
  if (sel.value.kind === 'frame') tmpl.value.roomFrames = tmpl.value.roomFrames?.filter((f) => f.id !== sel.value!.id);
  else if (sel.value.kind === 'entity') tmpl.value.entities = tmpl.value.entities?.filter((e) => e.id !== sel.value!.id);
  else if (sel.value.kind === 'zone') tmpl.value.zoneRegions = tmpl.value.zoneRegions?.filter((z) => z.id !== sel.value!.id);
  sel.value = null;
  drawOverlay();
}

function pointerMeters(ev: MouseEvent): { x: number; y: number } {
  const c = overlayRef.value;
  if (!c) return { x: 0, y: 0 };
  const r = c.getBoundingClientRect();
  return { x: round2(Math.max(0, Math.min(MAP_SIZE_M, (ev.clientX - r.left) / SCALE))), y: round2(Math.max(0, Math.min(MAP_SIZE_M, (ev.clientY - r.top) / SCALE))) };
}

function hitTest(mx: number, my: number): { kind: 'frame' | 'entity' | 'zone'; id: string; ox: number; oy: number } | null {
  if (!tmpl.value) return null;
  for (const en of [...(tmpl.value.entities ?? [])].reverse()) {
    if (Math.hypot(mx - en.x, my - en.y) <= Math.max(1.5, (en.w ?? 2) * 0.5)) return { kind: 'entity', id: en.id, ox: en.x, oy: en.y };
  }
  for (const rf of [...(tmpl.value.roomFrames ?? [])].reverse()) {
    const sh = shellMap.value.get(rf.shellId);
    const w = sh?.worldW ?? 10;
    const h = sh?.worldH ?? 10;
    if (mx >= rf.x && mx <= rf.x + w && my >= rf.y && my <= rf.y + h) return { kind: 'frame', id: rf.id, ox: rf.x, oy: rf.y };
  }
  for (const zr of [...(tmpl.value.zoneRegions ?? [])].reverse()) {
    if (zr.shape === 'rect' && mx >= (zr.x ?? 0) && mx <= (zr.x ?? 0) + (zr.w ?? 0) && my >= (zr.y ?? 0) && my <= (zr.y ?? 0) + (zr.h ?? 0)) {
      return { kind: 'zone', id: zr.id, ox: zr.x ?? 0, oy: zr.y ?? 0 };
    }
    if (zr.shape === 'circle' && Math.hypot(mx - (zr.cx ?? 0), my - (zr.cy ?? 0)) <= (zr.r ?? 1)) {
      return { kind: 'zone', id: zr.id, ox: zr.cx ?? 0, oy: zr.cy ?? 0 };
    }
  }
  return null;
}

function onDown(ev: MouseEvent): void {
  if (!tmpl.value) return;
  ensureArrays();
  const p = pointerMeters(ev);
  if (tool.value === 'place-shell' && placeShellId.value) {
    const id = `rf_${(tmpl.value.roomFrames?.length ?? 0) + 1}`;
    tmpl.value.schemaVersion = 2;
    tmpl.value.roomFrames!.push({ id, shellId: placeShellId.value, x: p.x, y: p.y, rotDeg: 0 });
    sel.value = { kind: 'frame', id };
    drawOverlay();
    return;
  }
  if (tool.value === 'place-entity') {
    const id = `ent_${(tmpl.value.entities?.length ?? 0) + 1}`;
    tmpl.value.schemaVersion = 2;
    tmpl.value.entities!.push({ id, prefabId: newEnt.prefabId || 'prop.custom', asset: newEnt.asset || undefined, x: p.x, y: p.y, w: newEnt.w, h: newEnt.h, blocksMove: true, blocksVision: false });
    sel.value = { kind: 'entity', id };
    drawOverlay();
    return;
  }
  if (tool.value === 'select') {
    const hit = hitTest(p.x, p.y);
    if (hit) {
      sel.value = { kind: hit.kind, id: hit.id };
      drag.value = { sx: p.x, sy: p.y, cx: p.x, cy: p.y, mode: 'move', origX: hit.ox, origY: hit.oy };
    } else sel.value = null;
    drawOverlay();
    return;
  }
  drag.value = { sx: p.x, sy: p.y, cx: p.x, cy: p.y, mode: 'draw', origX: 0, origY: 0 };
}

function onMove(ev: MouseEvent): void {
  const p = pointerMeters(ev);
  hoverCoord.value = `${p.x.toFixed(1)}m, ${p.y.toFixed(1)}m`;
  if (!drag.value || !tmpl.value) return;
  drag.value.cx = p.x;
  drag.value.cy = p.y;
  if (drag.value.mode === 'move' && sel.value) {
    const nx = round2(drag.value.origX + (p.x - drag.value.sx));
    const ny = round2(drag.value.origY + (p.y - drag.value.sy));
    if (sel.value.kind === 'frame' && selFrame.value) { selFrame.value.x = nx; selFrame.value.y = ny; }
    else if (sel.value.kind === 'entity' && selEntity.value) { selEntity.value.x = nx; selEntity.value.y = ny; }
    else if (sel.value.kind === 'zone' && selZone.value) {
      if (selZone.value.shape === 'rect') { selZone.value.x = nx; selZone.value.y = ny; }
      else if (selZone.value.shape === 'circle') { selZone.value.cx = nx; selZone.value.cy = ny; }
    }
  }
  drawOverlay();
}

function onUp(): void {
  if (!drag.value || !tmpl.value) return;
  const d = drag.value;
  drag.value = null;
  if (d.mode !== 'draw') return;
  ensureArrays();
  if (tool.value === 'zone-rect') {
    const x = round2(Math.min(d.sx, d.cx));
    const y = round2(Math.min(d.sy, d.cy));
    const w = round2(Math.abs(d.cx - d.sx));
    const h = round2(Math.abs(d.cy - d.sy));
    if (w >= 0.5 && h >= 0.5) {
      const id = `zr_${(tmpl.value.zoneRegions?.length ?? 0) + 1}`;
      tmpl.value.schemaVersion = 2;
      tmpl.value.zoneRegions!.push({ id, label: '新语义区', shape: 'rect', x, y, w, h, tags: ['player_tp_safe'] });
      sel.value = { kind: 'zone', id };
    }
  } else if (tool.value === 'zone-circle') {
    const r = round2(Math.hypot(d.cx - d.sx, d.cy - d.sy));
    if (r >= 0.5) {
      const id = `zr_${(tmpl.value.zoneRegions?.length ?? 0) + 1}`;
      tmpl.value.schemaVersion = 2;
      tmpl.value.zoneRegions!.push({ id, label: '新圆形区', shape: 'circle', cx: d.sx, cy: d.sy, r, tags: ['npc_forbidden'] });
      sel.value = { kind: 'zone', id };
    }
  }
  drawOverlay();
}

function drawOverlay(): void {
  if (!overlayRef.value) return;
  drawWorkshopV2Overlay(overlayRef.value, tmpl.value, shellMap.value, SCALE, showV2Overlay.value, sel.value, tool.value, drag.value, buildingMap.value, atomMap.value);
}

onMounted(() => void initAll());
onBeforeUnmount(() => {
  renderer?.destroy();
  renderer = null;
});
</script>
