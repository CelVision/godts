<template>
  <div class="space-y-4">
    <!-- Controls -->
    <div class="adm-card p-3 flex flex-wrap items-center justify-between gap-2 text-xs">
      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="adm-btn" :disabled="busy || currentIdx <= 0" @click="stepMap(-1)">← 上一张</button>
        <select
          v-model="selectedTid"
          class="adm-input min-w-[260px]"
          :disabled="busy"
          @change="selectMap(selectedTid)"
        >
          <option v-for="m in maps" :key="m.templateId" :value="m.templateId">
            {{ String(m.slotId).padStart(2, '0') }} · {{ m.name }} ({{ m.templateId }}){{ m.issueCount > 0 ? ` [${m.issueCount} 异常]` : '' }}
          </option>
        </select>
        <button type="button" class="adm-btn" :disabled="busy || currentIdx < 0 || currentIdx >= maps.length - 1" @click="stepMap(1)">下一张 →</button>
        <span class="text-slate-400 font-mono">房间: {{ roomId || '-' }} · {{ maps.length }} 张模板</span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="adm-btn" :disabled="busy || !detail" @click="captureCurrent()">保存当前截图 (clean+overlay)</button>
        <button type="button" class="adm-btn adm-btn-primary" :disabled="busy || maps.length === 0" @click="batchCaptureAll()">
          {{ batchRunning ? `巡检中 ${batchDone}/${maps.length}...` : '一键批量巡检全部地图' }}
        </button>
      </div>
    </div>

    <!-- Layer Toggles & Legend -->
    <div class="adm-card p-3 flex flex-wrap items-center gap-4 text-xs">
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.fullLight" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>全照亮 (去迷雾)</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showGroundBase" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>底模 (L0)</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showExactScene" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>精确摆件 (scene_layouts)</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showLiveEntities" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>服务端实体</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showPhysicsOverlay" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>物理碰撞叠加层</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showLayoutAnchors" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>设计稿容器/门锚点</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showZoneRegions" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>语义区域 (ZoneRegions)</span>
      </label>
      <label class="flex items-center gap-1.5 cursor-pointer select-none">
        <input v-model="opts.showLabels" type="checkbox" class="accent-sky-400" @change="redraw" />
        <span>文字标签</span>
      </label>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/60 px-3 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/60 px-3 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <!-- Main Split: 900x900 Canvas + Audit Panel -->
    <div class="grid grid-cols-1 xl:grid-cols-[900px_1fr] gap-4 items-start">
      <div class="adm-card p-2 bg-[#05060a] flex items-center justify-center overflow-auto">
        <div ref="canvasHost" class="w-[900px] h-[900px] shrink-0 relative"></div>
      </div>

      <div class="space-y-3">
        <!-- Legend -->
        <div class="adm-card p-3 space-y-2 text-xs">
          <div class="font-bold text-slate-200">图例</div>
          <div class="grid grid-cols-2 gap-1.5 text-[11px] text-slate-300">
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-red-500/40 border border-red-500"></i>实心墙 (wall)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-rose-500/30 border border-dashed border-rose-400"></i>烘焙墙 (baked_wall)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-orange-500/30 border border-orange-400"></i>低掩体 (cover)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 rounded-full bg-yellow-400/30 border border-yellow-400"></i>柱 / 树</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-cyan-400/40 border border-cyan-300"></i>门禁 (door)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-yellow-300/30 border border-yellow-200"></i>容器 (container)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-purple-400/30 border border-purple-300"></i>设备 (device)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-fuchsia-400/20 border border-dashed border-fuchsia-400"></i>设计稿容器/门锚点</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-blue-500/30 border border-blue-400"></i>水体 (water)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 rounded-full border-2 border-pink-400"></i>隐藏道具 (hidden)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-emerald-500/25 border border-emerald-400"></i>TP安全区 (player_tp_safe)</span>
            <span class="flex items-center gap-1.5"><i class="inline-block w-3 h-3 bg-rose-600/25 border border-dashed border-rose-400"></i>禁TP区 (no_player_tp)</span>
          </div>
        </div>

        <!-- Audit Counts -->
        <div v-if="detail" class="adm-card p-3 space-y-2 text-xs">
          <div class="font-bold text-slate-200">{{ detail.snapshot.mapName }} · 实体统计</div>
          <div class="grid grid-cols-2 gap-y-1 gap-x-3 font-mono text-[11px] text-slate-300">
            <div>墙体: {{ detail.audit.walls }} (烘焙 {{ detail.audit.bakedWalls }})</div>
            <div>掩体/柱/树: {{ detail.audit.covers }}/{{ detail.audit.pillars }}/{{ detail.audit.trees }}</div>
            <div>草丛/林冠: {{ detail.audit.bushes }}/{{ detail.audit.canopies }}</div>
            <div>地形区域: {{ detail.audit.terrainZones }}</div>
            <div>容器/门/设备: {{ detail.audit.containers }}/{{ detail.audit.doors }}/{{ detail.audit.devices }}</div>
            <div>地面/隐藏/NPC: {{ detail.audit.groundItems }}/{{ detail.audit.hiddenItems }}/{{ detail.audit.npcs }}</div>
          </div>
          <div class="text-[11px] text-slate-400 font-mono">
            已存截图: clean={{ detail.hasSavedClean ? 'Y' : 'N' }} · overlay={{ detail.hasSavedOverlay ? 'Y' : 'N' }}
          </div>
        </div>

        <!-- Audit Issues -->
        <div v-if="detail" class="adm-card p-3 space-y-2 text-xs max-h-[380px] overflow-y-auto">
          <div class="font-bold text-slate-200">
            服务端自动巡检异常 ({{ detail.audit.issues.length }})
          </div>
          <div v-if="detail.audit.issues.length === 0" class="text-emerald-300 text-[11px]">
            0 项服务端结构/落点异常（视觉与底模对齐仍需人工对照左图确认）
          </div>
          <ul v-else class="space-y-1.5 text-[11px]">
            <li
              v-for="(is, idx) in detail.audit.issues"
              :key="idx"
              class="rounded border px-2 py-1"
              :class="is.severity === 'error'
                ? 'border-rose-500/40 bg-rose-950/40 text-rose-200'
                : 'border-amber-500/40 bg-amber-950/40 text-amber-200'"
            >
              <div class="font-mono font-semibold">[{{ is.code }}] ({{ is.x.toFixed(1) }}, {{ is.y.toFixed(1) }})</div>
              <div>{{ is.message }}</div>
            </li>
          </ul>
        </div>

        <!-- Batch Log -->
        <div v-if="batchLog.length > 0" class="adm-card p-3 space-y-1 text-[11px] font-mono text-slate-300 max-h-[200px] overflow-y-auto">
          <div class="font-bold text-slate-200">批量巡检日志</div>
          <div v-for="(line, i) in batchLog" :key="i">{{ line }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { ArenaRenderer, type ArenaInspectOptions } from '../../game/renderer';
import { apiDevInspectMap, apiDevInspectMaps, apiDevSaveInspectScreenshot } from '../api';
import type { DevInspectMapResponse, DevInspectMapSummary } from '../types';

const props = defineProps<{ token: string }>();

interface InspectDebugHook {
  selectMap: (templateId: string) => Promise<void>;
  captureCurrent: () => Promise<{ cleanBytes: number; overlayBytes: number }>;
  batchCaptureAll: () => Promise<{ captured: number; failed: string[] }>;
}

const canvasHost = ref<HTMLElement | null>(null);
const maps = ref<DevInspectMapSummary[]>([]);
const roomId = ref('');
const selectedTid = ref('');
const detail = ref<DevInspectMapResponse | null>(null);
const busy = ref(false);
const batchRunning = ref(false);
const batchDone = ref(0);
const batchLog = ref<string[]>([]);
const statusMsg = ref('');
const errorMsg = ref('');

const opts = reactive<ArenaInspectOptions>({
  fullLight: true,
  showGroundBase: true,
  showExactScene: true,
  showLiveEntities: true,
  showPhysicsOverlay: true,
  showLayoutAnchors: true,
  showZoneRegions: true,
  showLabels: true,
});

const currentIdx = computed(() => maps.value.findIndex((m) => m.templateId === selectedTid.value));

let renderer: ArenaRenderer | null = null;
let disposed = false;

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

function redraw(): void {
  if (!renderer || !detail.value) return;
  renderer.renderInspect(detail.value.snapshot, { ...opts });
}

async function waitForSettle(timeoutMs = 4500): Promise<void> {
  if (!renderer || !detail.value) return;
  const start = performance.now();
  while (!disposed && performance.now() - start < timeoutMs) {
    renderer.renderInspect(detail.value.snapshot, { ...opts });
    if (renderer.isInspectSettled(detail.value.snapshot)) break;
    await sleep(60);
  }
  for (let i = 0; i < 3; i++) {
    if (disposed) return;
    renderer.renderInspect(detail.value.snapshot, { ...opts });
    await sleep(30);
  }
}

async function selectMap(templateId: string): Promise<void> {
  if (!templateId) return;
  selectedTid.value = templateId;
  errorMsg.value = '';
  try {
    const resp = await apiDevInspectMap(props.token, templateId, roomId.value || undefined);
    detail.value = resp;
    await waitForSettle(4500);
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  }
}

async function stepMap(delta: number): Promise<void> {
  const next = maps.value[currentIdx.value + delta];
  if (next) await selectMap(next.templateId);
}

async function captureCurrent(): Promise<{ cleanBytes: number; overlayBytes: number }> {
  if (!renderer || !detail.value) throw new Error('巡检画布尚未就绪');
  const tid = detail.value.snapshot.templateId || selectedTid.value;
  const savedOpts = { ...opts };

  // 1) Clean full-lit render (no vector overlays, no fog)
  renderer.renderInspect(detail.value.snapshot, {
    ...savedOpts,
    fullLight: true,
    showPhysicsOverlay: false,
    showLayoutAnchors: false,
    showLabels: false,
  });
  await sleep(30);
  const cleanUrl = renderer.capturePngDataUrl();
  const cleanRes = await apiDevSaveInspectScreenshot(props.token, tid, 'clean', cleanUrl);

  // 2) Overlay diagnostic render
  renderer.renderInspect(detail.value.snapshot, {
    ...savedOpts,
    fullLight: true,
    showPhysicsOverlay: true,
    showLayoutAnchors: true,
    showLabels: true,
  });
  await sleep(30);
  const overlayUrl = renderer.capturePngDataUrl();
  const overlayRes = await apiDevSaveInspectScreenshot(props.token, tid, 'overlay', overlayUrl);

  // Restore user toggle state
  renderer.renderInspect(detail.value.snapshot, savedOpts);
  detail.value.hasSavedClean = true;
  detail.value.hasSavedOverlay = true;
  statusMsg.value = `已保存 ${tid}: clean=${cleanRes.bytes}B, overlay=${overlayRes.bytes}B`;
  return { cleanBytes: cleanRes.bytes, overlayBytes: overlayRes.bytes };
}

async function batchCaptureAll(): Promise<{ captured: number; failed: string[] }> {
  if (!renderer || maps.value.length === 0) return { captured: 0, failed: [] };
  busy.value = true;
  batchRunning.value = true;
  batchDone.value = 0;
  batchLog.value = [];
  errorMsg.value = '';
  const failed: string[] = [];
  let captured = 0;

  try {
    for (const m of maps.value) {
      if (disposed) break;
      try {
        await selectMap(m.templateId);
        const res = await captureCurrent();
        captured++;
        batchLog.value.push(`[OK] ${m.templateId} clean=${res.cleanBytes}B overlay=${res.overlayBytes}B issues=${m.issueCount}`);
      } catch (err) {
        const msg = err instanceof Error ? err.message : String(err);
        failed.push(`${m.templateId}: ${msg}`);
        batchLog.value.push(`[FAIL] ${m.templateId}: ${msg}`);
      }
      batchDone.value++;
    }
    statusMsg.value = `批量巡检完成：成功 ${captured}/${maps.value.length}，失败 ${failed.length}`;
  } finally {
    batchRunning.value = false;
    busy.value = false;
  }
  return { captured, failed };
}

onMounted(async () => {
  if (!canvasHost.value) return;
  renderer = new ArenaRenderer({ preserveDrawingBuffer: true });
  await renderer.init(canvasHost.value);
  try {
    const resp = await apiDevInspectMaps(props.token);
    roomId.value = resp.roomId;
    maps.value = resp.maps;
    if (resp.maps.length > 0) {
      const m21 = resp.maps.find((x) => x.templateId === 'm21_st_gradius');
      await selectMap((m21 ?? resp.maps[0]).templateId);
    }
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err);
  }
  (window as unknown as { __dtsDevInspect?: InspectDebugHook }).__dtsDevInspect = {
    selectMap,
    captureCurrent,
    batchCaptureAll,
  };
});

onBeforeUnmount(() => {
  disposed = true;
  delete (window as unknown as { __dtsDevInspect?: InspectDebugHook }).__dtsDevInspect;
  renderer?.destroy();
  renderer = null;
});
</script>
