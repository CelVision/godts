<template>
  <div class="space-y-3 text-xs">
    <!-- Top toolbar -->
    <div class="adm-card p-3 flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="selectedId" class="adm-input min-w-[220px]" @change="selectShell(selectedId)">
          <option value="" disabled>选择房间壳...</option>
          <option v-for="sh in shells" :key="sh.shellId" :value="sh.shellId">
            {{ sh.shellId }} · {{ sh.name }} ({{ sh.worldW }}×{{ sh.worldH }}m)
          </option>
        </select>
        <button type="button" class="adm-btn" @click="createShell">+ 新建</button>
        <button type="button" class="adm-btn" :disabled="!draft" @click="duplicateShell">复制</button>
        <button type="button" class="adm-btn text-rose-300" :disabled="!draft || !isExisting" @click="removeShell">删除</button>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <label class="flex items-center gap-1 text-slate-300">
          缩放:
          <input v-model.number="displayScale" type="range" min="0.5" max="2.5" step="0.1" class="w-20" />
          <span class="font-mono w-10">{{ Math.round(displayScale * 100) }}%</span>
        </label>
        <button type="button" class="adm-btn adm-btn-primary" :disabled="!draft || saving" @click="saveShell">
          {{ saving ? '保存中...' : '保存并热重载' }}
        </button>
      </div>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/60 px-3 py-2 text-emerald-200">{{ statusMsg }}</div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/60 px-3 py-2 text-rose-200">{{ errorMsg }}</div>

    <!-- Tool bar -->
    <div v-if="draft" class="adm-card p-2 flex flex-wrap items-center gap-2">
      <button v-for="t in tools" :key="t.id" type="button" class="adm-btn py-1 px-2.5" :class="tool === t.id ? 'adm-btn-primary' : ''" @click="setTool(t.id)">
        {{ t.label }}
      </button>
      <template v-if="tool === 'collider-poly' && polyPts.length > 0">
        <button type="button" class="adm-btn text-emerald-300 py-1 px-2" @click="finishPolygon">完成多边形 ({{ polyPts.length }} 点)</button>
        <button type="button" class="adm-btn text-slate-300 py-1 px-2" @click="polyPts = []">取消</button>
      </template>
      <span class="text-slate-400 font-mono ml-auto">{{ hoverCoord }}</span>
    </div>

    <!-- Main workspace -->
    <div v-if="draft" class="grid grid-cols-1 xl:grid-cols-[1fr_360px] gap-4 items-start">
      <div class="adm-card p-2 bg-[#05060a] overflow-auto max-h-[760px]">
        <canvas
          ref="canvasRef"
          :width="canvasW"
          :height="canvasH"
          class="cursor-crosshair border border-slate-700/60 block"
          @mousedown="onDown"
          @mousemove="onMove"
          @mouseup="onUp"
          @mouseleave="onUp"
          @dblclick="onDblClick"
        ></canvas>
      </div>

      <!-- Right Inspector -->
      <div class="space-y-3 max-h-[760px] overflow-y-auto pr-1">
        <!-- Basic Shell Info -->
        <div class="adm-card p-3 space-y-2">
          <div class="font-bold text-slate-200">房间壳属性</div>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">shellId</span><input v-model="draft.shellId" class="adm-input w-full font-mono" :disabled="isExisting" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">名称</span><input v-model="draft.name" class="adm-input w-full" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">宽 (m)</span><input v-model.number="draft.worldW" type="number" min="1" step="0.5" class="adm-input w-full font-mono" @change="draw" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">高 (m)</span><input v-model.number="draft.worldH" type="number" min="1" step="0.5" class="adm-input w-full font-mono" @change="draw" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">pxPerMeter</span><input v-model.number="draft.pxPerMeter" type="number" min="8" step="1" class="adm-input w-full font-mono" @change="draw" /></label>
            <label class="space-y-0.5">
              <span class="text-slate-400">渲染层</span>
              <select v-model="draft.visual.layer" class="adm-input w-full"><option value="L1">L1</option><option value="L2">L2</option><option value="L3">L3</option></select>
            </label>
          </div>
          <div class="space-y-1">
            <span class="text-slate-400">底图资产 (visual.asset)</span>
            <select v-model="draft.visual.asset" class="adm-input w-full font-mono text-[11px]" @change="loadShellImage">
              <option value="">-- 选择资产 --</option>
              <option v-for="a in assets" :key="a.path" :value="a.path">[{{ a.category }}] {{ a.name }}</option>
            </select>
            <input v-model="draft.visual.asset" class="adm-input w-full font-mono text-[11px]" placeholder="/assets/room_shells/xxx.png" @change="loadShellImage" />
          </div>
          <div class="grid grid-cols-2 gap-2 pt-1 border-t border-slate-700/60">
            <label class="space-y-0.5">
              <span class="text-slate-400">屋顶模式</span>
              <select v-model="roofMode" class="adm-input w-full"><option value="none">无屋顶</option><option value="dark_room_fade">dark_room_fade</option></select>
            </label>
            <label v-if="roofMode === 'dark_room_fade'" class="space-y-0.5">
              <span class="text-slate-400">屋顶贴图</span>
              <select v-model="roofAsset" class="adm-input w-full font-mono text-[11px]">
                <option value="">-- 选择 --</option>
                <option v-for="a in assets" :key="a.path" :value="a.path">{{ a.name }}</option>
              </select>
            </label>
          </div>
        </div>

        <!-- Selected Item Inspector -->
        <div v-if="selectedCollider" class="adm-card p-3 space-y-2 border-red-500/40">
          <div class="flex items-center justify-between">
            <span class="font-bold text-red-300">碰撞体: {{ selectedCollider.id }}</span>
            <button type="button" class="text-rose-400 hover:underline" @click="deleteSelected">删除</button>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">ID</span><input v-model="selectedCollider.id" class="adm-input w-full font-mono" /></label>
            <label class="space-y-0.5">
              <span class="text-slate-400">高度类</span>
              <select v-model="selectedCollider.heightClass" class="adm-input w-full">
                <option value="high">high (高墙)</option><option value="low">low (矮掩体)</option><option value="glass">glass (玻璃)</option>
              </select>
            </label>
          </div>
          <div class="grid grid-cols-2 gap-1 text-[11px]">
            <label class="flex items-center gap-1"><input v-model="selectedCollider.blocksMove" type="checkbox" /> 阻移动</label>
            <label class="flex items-center gap-1"><input v-model="selectedCollider.blocksBullets" type="checkbox" /> 挡子弹</label>
            <label class="flex items-center gap-1"><input v-model="selectedCollider.blocksBlast" type="checkbox" /> 挡爆炸</label>
            <label class="flex items-center gap-1"><input v-model="selectedCollider.blocksVision" type="checkbox" /> 挡视野</label>
            <label class="flex items-center gap-1"><input v-model="selectedCollider.castsShadow" type="checkbox" /> 投阴影</label>
          </div>
        </div>

        <div v-if="selectedDoor" class="adm-card p-3 space-y-2 border-cyan-500/40">
          <div class="flex items-center justify-between">
            <span class="font-bold text-cyan-300">门槽: {{ selectedDoor.id }}</span>
            <button type="button" class="text-rose-400 hover:underline" @click="deleteSelected">删除</button>
          </div>
          <div v-if="doorClearWidth(selectedDoor) < DEFAULT_MIN_DOOR_WIDTH_M" class="rounded bg-amber-950/70 border border-amber-500/50 px-2 py-1 text-[11px] text-amber-200">
            ⚠ 门洞净宽 {{ doorClearWidth(selectedDoor).toFixed(2) }}m 小于建议值 {{ DEFAULT_MIN_DOOR_WIDTH_M }}m
          </div>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">ID</span><input v-model="selectedDoor.id" class="adm-input w-full font-mono" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">默认设备</span><input v-model="selectedDoor.defaultDevice" class="adm-input w-full font-mono" placeholder="auto_door" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">w (m)</span><input v-model.number="selectedDoor.w" type="number" step="0.1" class="adm-input w-full font-mono" @change="draw" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">h (m)</span><input v-model.number="selectedDoor.h" type="number" step="0.1" class="adm-input w-full font-mono" @change="draw" /></label>
          </div>
        </div>

        <div v-if="selectedContainer" class="adm-card p-3 space-y-2 border-amber-500/40">
          <div class="flex items-center justify-between">
            <span class="font-bold text-amber-300">容器槽: {{ selectedContainer.id }}</span>
            <button type="button" class="text-rose-400 hover:underline" @click="deleteSelected">删除</button>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-0.5"><span class="text-slate-400">ID</span><input v-model="selectedContainer.id" class="adm-input w-full font-mono" /></label>
            <label class="space-y-0.5"><span class="text-slate-400">旋转 (°)</span><input v-model.number="selectedContainer.rotDeg" type="number" step="15" class="adm-input w-full font-mono" @change="draw" /></label>
          </div>
        </div>

        <!-- Interior Zone -->
        <div class="adm-card p-3 space-y-2">
          <div class="flex items-center justify-between">
            <span class="font-bold text-slate-200">室内区域 (interiorZone)</span>
            <button v-if="draft.interiorZone" type="button" class="text-rose-400 hover:underline" @click="draft.interiorZone = null; draw()">清除</button>
          </div>
          <div v-if="!draft.interiorZone" class="text-slate-400 text-[11px]">使用「室内区域」工具在画布拖拽框选</div>
          <template v-else>
            <div class="font-mono text-[11px] text-slate-400">
              {{ draft.interiorZone.x?.toFixed(1) }}, {{ draft.interiorZone.y?.toFixed(1) }} · {{ draft.interiorZone.w?.toFixed(1) }}×{{ draft.interiorZone.h?.toFixed(1) }}m
            </div>
            <div class="grid grid-cols-2 gap-1 text-[11px]">
              <label v-for="tg in ZONE_TAG_META" :key="tg.id" class="flex items-center gap-1 cursor-pointer">
                <input type="checkbox" :checked="draft.interiorZone.tags?.includes(tg.id)" @change="toggleInteriorTag(tg.id)" />
                <span>{{ tg.short }}</span>
              </label>
            </div>
          </template>
        </div>

        <!-- Counts Summary -->
        <div class="adm-card p-3 space-y-1 text-[11px] font-mono text-slate-300">
          <div>碰撞体: {{ draft.colliders?.length ?? 0 }} · 门槽: {{ draft.doorSlots?.length ?? 0 }} · 容器槽: {{ draft.containerSlots?.length ?? 0 }}</div>
          <div class="flex flex-wrap gap-1 pt-1">
            <button v-for="c in draft.colliders ?? []" :key="c.id" type="button" class="px-1.5 py-0.5 rounded bg-red-950/60 border border-red-500/40" @click="sel = { kind: 'collider', id: c.id }; draw()">{{ c.id }}</button>
            <button v-for="d in draft.doorSlots ?? []" :key="d.id" type="button" class="px-1.5 py-0.5 rounded bg-cyan-950/60 border border-cyan-500/40" @click="sel = { kind: 'door', id: d.id }; draw()">{{ d.id }}</button>
            <button v-for="ct in draft.containerSlots ?? []" :key="ct.id" type="button" class="px-1.5 py-0.5 rounded bg-amber-950/60 border border-amber-500/40" @click="sel = { kind: 'container', id: ct.id }; draw()">{{ ct.id }}</button>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="adm-card p-6 text-center text-slate-400">暂无房间壳，请点击上方「+ 新建」创建首个复合房间壳。</div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { apiDevAssetsList, apiDevDeleteRoomShell, apiDevRoomShells, apiDevSaveRoomShell } from '../api';
import type { DevAssetEntry, RoomShellDef, ShellColliderDef, ShellContainerSlot, ShellDoorSlot, Vec2 } from '../types';
import { DEFAULT_MIN_DOOR_WIDTH_M, DEFAULT_PX_PER_METER, ZONE_TAG_META, round2, sanitizeSlug, toggleTagInList } from './workshopConstants';
import { drawRoomShellCanvas, type DragState } from './workshopCanvas';

type Tool = 'select' | 'collider-rect' | 'collider-poly' | 'door' | 'container' | 'interior';
const tools: Array<{ id: Tool; label: string }> = [
  { id: 'select', label: '选择/拖动' },
  { id: 'collider-rect', label: '画矩形墙' },
  { id: 'collider-poly', label: '画多边形墙' },
  { id: 'door', label: '画门槽' },
  { id: 'container', label: '放容器槽' },
  { id: 'interior', label: '室内区域' },
];

const props = defineProps<{ token: string }>();
const shells = ref<RoomShellDef[]>([]);
const assets = ref<DevAssetEntry[]>([]);
const selectedId = ref('');
const draft = ref<RoomShellDef | null>(null);
const displayScale = ref(1.0);
const tool = ref<Tool>('select');
const saving = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');
const hoverCoord = ref('-');
const canvasRef = ref<HTMLCanvasElement | null>(null);
const sel = ref<{ kind: 'collider' | 'door' | 'container'; id: string } | null>(null);
const polyPts = ref<Vec2[]>([]);
const drag = ref<DragState | null>(null);
let loadedImg: HTMLImageElement | null = null;
let loadedImgUrl = '';

const ppm = computed(() => Math.max(8, draft.value?.pxPerMeter || DEFAULT_PX_PER_METER) * displayScale.value);
const canvasW = computed(() => Math.max(256, Math.round((draft.value?.worldW ?? 16) * ppm.value)));
const canvasH = computed(() => Math.max(256, Math.round((draft.value?.worldH ?? 12) * ppm.value)));
const isExisting = computed(() => Boolean(draft.value && shells.value.some((s) => s.shellId === draft.value!.shellId)));

const roofMode = computed({
  get: () => draft.value?.roof?.mode || 'none',
  set: (v: string) => {
    if (!draft.value) return;
    draft.value.roof = { ...(draft.value.roof ?? {}), mode: v };
  },
});
const roofAsset = computed({
  get: () => draft.value?.roof?.asset || '',
  set: (v: string) => {
    if (!draft.value) return;
    draft.value.roof = { ...(draft.value.roof ?? {}), mode: draft.value.roof?.mode || 'dark_room_fade', asset: v };
  },
});

const selectedCollider = computed(() => (sel.value?.kind === 'collider' ? draft.value?.colliders?.find((c) => c.id === sel.value!.id) ?? null : null));
const selectedDoor = computed(() => (sel.value?.kind === 'door' ? draft.value?.doorSlots?.find((d) => d.id === sel.value!.id) ?? null : null));
const selectedContainer = computed(() => (sel.value?.kind === 'container' ? draft.value?.containerSlots?.find((c) => c.id === sel.value!.id) ?? null : null));

function doorClearWidth(d: ShellDoorSlot): number {
  return Math.max(d.w, d.h);
}

function setTool(t: Tool): void {
  tool.value = t;
  polyPts.value = [];
  drag.value = null;
  draw();
}

async function loadAll(): Promise<void> {
  errorMsg.value = '';
  try {
    const [shRes, asRes] = await Promise.all([apiDevRoomShells(props.token), apiDevAssetsList(props.token)]);
    shells.value = shRes.shells;
    assets.value = asRes.assets;
    if (shells.value.length > 0 && !selectedId.value) {
      selectShell(shells.value[0].shellId);
    }
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  }
}

function selectShell(id: string): void {
  const found = shells.value.find((s) => s.shellId === id);
  if (!found) return;
  selectedId.value = id;
  draft.value = JSON.parse(JSON.stringify(found)) as RoomShellDef;
  draft.value.colliders = draft.value.colliders ?? [];
  draft.value.doorSlots = draft.value.doorSlots ?? [];
  draft.value.containerSlots = draft.value.containerSlots ?? [];
  sel.value = null;
  polyPts.value = [];
  loadShellImage();
  void nextTick(draw);
}

function createShell(): void {
  const id = `shell_${Date.now().toString(36).slice(-5)}`;
  draft.value = {
    shellId: id,
    name: '新房间壳',
    pxPerMeter: DEFAULT_PX_PER_METER,
    worldW: 16,
    worldH: 12,
    visual: { asset: assets.value.find((a) => a.category === 'room_shells')?.path ?? assets.value[0]?.path ?? '', layer: 'L2' },
    roof: { mode: 'none', asset: '' },
    colliders: [],
    doorSlots: [],
    containerSlots: [],
    interiorZone: null,
  };
  selectedId.value = '';
  sel.value = null;
  loadShellImage();
  void nextTick(draw);
}

function duplicateShell(): void {
  if (!draft.value) return;
  const copy = JSON.parse(JSON.stringify(draft.value)) as RoomShellDef;
  copy.shellId = sanitizeSlug(`${copy.shellId}_copy_${Date.now().toString(36).slice(-3)}`);
  copy.name = `${copy.name} 副本`;
  draft.value = copy;
  selectedId.value = '';
  sel.value = null;
  void nextTick(draw);
}

async function saveShell(): Promise<void> {
  if (!draft.value) return;
  draft.value.shellId = sanitizeSlug(draft.value.shellId);
  saving.value = true;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    const res = await apiDevSaveRoomShell(props.token, draft.value.shellId, draft.value);
    const listRes = await apiDevRoomShells(props.token);
    shells.value = listRes.shells;
    selectedId.value = res.shellId;
    statusMsg.value = `已保存并热重载房间壳 ${res.shellId}`;
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  } finally {
    saving.value = false;
  }
}

async function removeShell(): Promise<void> {
  if (!draft.value || !isExisting.value) return;
  errorMsg.value = '';
  statusMsg.value = '';
  try {
    await apiDevDeleteRoomShell(props.token, draft.value.shellId);
    shells.value = (await apiDevRoomShells(props.token)).shells;
    draft.value = null;
    selectedId.value = '';
    if (shells.value.length > 0) selectShell(shells.value[0].shellId);
    statusMsg.value = '已删除房间壳';
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  }
}

function loadShellImage(): void {
  const url = draft.value?.visual?.asset ?? '';
  if (!url) {
    loadedImg = null;
    loadedImgUrl = '';
    draw();
    return;
  }
  if (url === loadedImgUrl && loadedImg) {
    draw();
    return;
  }
  loadedImgUrl = url;
  const img = new Image();
  img.onload = () => {
    loadedImg = img;
    draw();
  };
  img.onerror = () => {
    loadedImg = null;
    draw();
  };
  img.src = url;
}

function pointerMeters(ev: MouseEvent): { x: number; y: number } {
  const c = canvasRef.value;
  if (!c) return { x: 0, y: 0 };
  const r = c.getBoundingClientRect();
  return { x: round2((ev.clientX - r.left) / ppm.value), y: round2((ev.clientY - r.top) / ppm.value) };
}

function hitTest(mx: number, my: number): { kind: 'collider' | 'door' | 'container'; id: string; ox: number; oy: number } | null {
  if (!draft.value) return null;
  for (const ct of [...(draft.value.containerSlots ?? [])].reverse()) {
    if (Math.hypot(mx - ct.x, my - ct.y) <= 0.8) return { kind: 'container', id: ct.id, ox: ct.x, oy: ct.y };
  }
  for (const d of [...(draft.value.doorSlots ?? [])].reverse()) {
    if (mx >= d.x && mx <= d.x + d.w && my >= d.y && my <= d.y + d.h) return { kind: 'door', id: d.id, ox: d.x, oy: d.y };
  }
  for (const c of [...(draft.value.colliders ?? [])].reverse()) {
    if (c.shape === 'rect' && mx >= (c.x ?? 0) && mx <= (c.x ?? 0) + (c.w ?? 0) && my >= (c.y ?? 0) && my <= (c.y ?? 0) + (c.h ?? 0)) {
      return { kind: 'collider', id: c.id, ox: c.x ?? 0, oy: c.y ?? 0 };
    }
  }
  return null;
}

function onDown(ev: MouseEvent): void {
  if (!draft.value) return;
  const p = pointerMeters(ev);
  if (tool.value === 'collider-poly') {
    polyPts.value.push(p);
    draw();
    return;
  }
  if (tool.value === 'container') {
    const id = `ctr_${(draft.value.containerSlots?.length ?? 0) + 1}`;
    const slot: ShellContainerSlot = { id, x: p.x, y: p.y, rotDeg: 0 };
    draft.value.containerSlots!.push(slot);
    sel.value = { kind: 'container', id };
    draw();
    return;
  }
  if (tool.value === 'select') {
    const hit = hitTest(p.x, p.y);
    if (hit) {
      sel.value = { kind: hit.kind, id: hit.id };
      drag.value = { sx: p.x, sy: p.y, cx: p.x, cy: p.y, mode: 'move', origX: hit.ox, origY: hit.oy };
    } else {
      sel.value = null;
    }
    draw();
    return;
  }
  drag.value = { sx: p.x, sy: p.y, cx: p.x, cy: p.y, mode: 'draw', origX: 0, origY: 0 };
}

function onMove(ev: MouseEvent): void {
  const p = pointerMeters(ev);
  hoverCoord.value = `${p.x.toFixed(1)}m, ${p.y.toFixed(1)}m`;
  if (!drag.value || !draft.value) return;
  drag.value.cx = p.x;
  drag.value.cy = p.y;
  if (drag.value.mode === 'move' && sel.value) {
    const nx = round2(drag.value.origX + (p.x - drag.value.sx));
    const ny = round2(drag.value.origY + (p.y - drag.value.sy));
    if (sel.value.kind === 'collider' && selectedCollider.value?.shape === 'rect') {
      selectedCollider.value.x = nx;
      selectedCollider.value.y = ny;
    } else if (sel.value.kind === 'door' && selectedDoor.value) {
      selectedDoor.value.x = nx;
      selectedDoor.value.y = ny;
    } else if (sel.value.kind === 'container' && selectedContainer.value) {
      selectedContainer.value.x = nx;
      selectedContainer.value.y = ny;
    }
  }
  draw();
}

function onUp(): void {
  if (!drag.value || !draft.value) return;
  const d = drag.value;
  drag.value = null;
  if (d.mode !== 'draw') return;
  const x = round2(Math.min(d.sx, d.cx));
  const y = round2(Math.min(d.sy, d.cy));
  const w = round2(Math.abs(d.cx - d.sx));
  const h = round2(Math.abs(d.cy - d.sy));
  if (w < 0.2 || h < 0.2) {
    draw();
    return;
  }
  if (tool.value === 'collider-rect') {
    const id = `col_${(draft.value.colliders?.length ?? 0) + 1}`;
    const col: ShellColliderDef = { id, shape: 'rect', x, y, w, h, heightClass: 'high', blocksMove: true, blocksBullets: true, blocksBlast: true, blocksVision: true, castsShadow: true };
    draft.value.colliders!.push(col);
    sel.value = { kind: 'collider', id };
  } else if (tool.value === 'door') {
    const id = `door_${(draft.value.doorSlots?.length ?? 0) + 1}`;
    const slot: ShellDoorSlot = { id, x, y, w, h, rotDeg: 0, defaultDevice: 'auto_door' };
    draft.value.doorSlots!.push(slot);
    sel.value = { kind: 'door', id };
  } else if (tool.value === 'interior') {
    draft.value.interiorZone = { id: 'interior', label: `${draft.value.name}内部`, shape: 'rect', x, y, w, h, tags: ['indoor_shelter'] };
  }
  draw();
}

function onDblClick(): void {
  if (tool.value === 'collider-poly' && polyPts.value.length >= 3) finishPolygon();
}

function finishPolygon(): void {
  if (!draft.value || polyPts.value.length < 3) return;
  const id = `poly_${(draft.value.colliders?.length ?? 0) + 1}`;
  draft.value.colliders!.push({ id, shape: 'polygon', points: [...polyPts.value], heightClass: 'high', blocksMove: true, blocksBullets: true, blocksBlast: true, blocksVision: true, castsShadow: true });
  sel.value = { kind: 'collider', id };
  polyPts.value = [];
  draw();
}

function deleteSelected(): void {
  if (!draft.value || !sel.value) return;
  if (sel.value.kind === 'collider') draft.value.colliders = draft.value.colliders?.filter((c) => c.id !== sel.value!.id);
  else if (sel.value.kind === 'door') draft.value.doorSlots = draft.value.doorSlots?.filter((d) => d.id !== sel.value!.id);
  else if (sel.value.kind === 'container') draft.value.containerSlots = draft.value.containerSlots?.filter((c) => c.id !== sel.value!.id);
  sel.value = null;
  draw();
}

function toggleInteriorTag(tag: string): void {
  if (!draft.value?.interiorZone) return;
  draft.value.interiorZone.tags = toggleTagInList(draft.value.interiorZone.tags, tag);
  draw();
}

function draw(): void {
  if (!canvasRef.value || !draft.value) return;
  drawRoomShellCanvas(canvasRef.value, draft.value, ppm.value, loadedImg, sel.value, polyPts.value, drag.value);
}

watch(displayScale, () => void nextTick(draw));
onMounted(() => void loadAll());
</script>
