<template>
  <div :class="square ? 'w-full h-full flex flex-col' : dense ? 'space-y-1.5' : 'space-y-2.5'">
    <!-- Legend Strip -->
    <div
      v-if="!hideChrome"
      class="flex flex-wrap items-center justify-between gap-1.5 border"
      :class="[
        dense ? 'px-1.5 py-0.5 text-[10px]' : 'px-2.5 py-1.5 text-[11px] gap-2',
        isNeoUi ? 'neo-panel-soft' : 'bg-[#0b0e14] border-[#2c3342]',
      ]"
    >
      <div class="flex flex-wrap items-center gap-y-0.5" :class="dense ? 'gap-x-2' : 'gap-x-3 gap-y-1'">
        <span class="inline-flex items-center gap-1 text-[#7dff7d] font-bold">
          <span class="inline-block w-2 h-2 bg-[#173628] border border-[#4ade80]/70"></span>
          {{ dense ? '开放' : '开放安全区' }}
        </span>
        <span class="inline-flex items-center gap-1 text-[#ffea33] font-bold">
          <span class="inline-block w-2 h-2 bg-[#4d3b07] border border-dashed border-amber-300"></span>
          {{ dense ? '下轮禁' : '下轮即将禁区' }}
        </span>
        <span class="inline-flex items-center gap-1 text-[#ff6b6b] font-bold">
          <span
            class="inline-block w-2 h-2 border border-rose-500"
            style="background: repeating-linear-gradient(-45deg, rgba(244,63,94,0.45) 0 2px, rgba(74,14,22,0.9) 2px 4px);"
          ></span>
          {{ dense ? '已禁' : '已禁区（斜纹·不可传）' }}
        </span>
        <span v-if="hacked" class="inline-flex items-center gap-1 text-cyan-200 font-bold">
          <span class="inline-block w-2 h-2 bg-cyan-950 border border-cyan-400"></span>
          {{ dense ? '解禁' : '已黑入解禁' }}
        </span>
        <span v-if="currentMapId >= 0" class="inline-flex items-center gap-1 text-[#98fb98]">
          <span class="inline-block w-2 h-2 border-2 border-[#98fb98]"></span>
          {{ dense ? '当前' : '当前所在' }}
        </span>
      </div>
      <span class="text-slate-300 font-mono shrink-0">
        {{ dense ? `${openCount}/${maps.length}` : `开放 ${openCount}/${maps.length} 区` }}
      </span>
    </div>

    <!-- 10x10 Classic Chessboard Map over /img/map/neomap.jpg -->
    <div
      class="dts-chessboard-canvas"
      :class="square ? 'w-full flex-1 min-h-0 overflow-hidden' : 'overflow-x-auto pb-0.5'"
    >
      <table
        class="mx-auto border-collapse select-none"
        :class="square ? 'w-full h-full' : ''"
        :style="tableStyle"
      >
        <thead>
          <tr>
            <th
              class="border border-[#334155] bg-[#185138]/75 text-[#eee] font-bold text-center p-0 whitespace-nowrap"
              :class="square ? 'w-[22px] h-[20px] text-[9px]' : dense ? 'w-5 h-[18px] text-[9px]' : compact ? 'w-6 h-6 text-[10px]' : 'w-[52px] h-[36px] text-xs'"
            >
              {{ square || dense || compact ? '图' : '坐标' }}
            </th>
            <th
              v-for="col in COLS"
              :key="col"
              class="border border-[#334155] bg-[#185138]/75 text-[#eee] font-bold text-center font-mono p-0"
              :class="square ? 'w-[calc((100%-22px)/10)] h-[20px] text-[10px]' : dense ? 'h-[18px] text-[9px]' : compact ? 'h-6 text-[10px]' : 'w-[52px] h-[36px] text-xs'"
            >
              {{ col }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="rowChar in ROWS" :key="rowChar">
            <td
              class="border border-[#334155] bg-[#185138]/75 text-[#eee] font-bold text-center font-mono p-0"
              :class="square ? 'w-[22px] h-[calc((100%-20px)/10)] text-[10px]' : dense ? 'w-5 h-[31px] xl:h-[35px] 2xl:h-[40px] text-[9px]' : compact ? 'w-6 h-[52px] text-[10px]' : 'w-[52px] h-[58px] text-xs'"
            >
              {{ rowChar }}
            </td>
            <td
              v-for="col in COLS"
              :key="`${rowChar}-${col}`"
              class="border p-0 align-middle relative"
              :class="[
                square ? 'w-[calc((100%-22px)/10)] h-[calc((100%-20px)/10)]' : dense ? 'h-[31px] xl:h-[35px] 2xl:h-[40px]' : compact ? 'h-[52px]' : 'w-[52px] h-[58px]',
                cellBorderClass(cellLookup.get(`${rowChar}-${col}`)),
              ]"
            >
              <template v-if="cellLookup.get(`${rowChar}-${col}`)">
                <button
                  type="button"
                  class="w-full h-full relative flex flex-col items-center justify-between text-center transition-colors focus:outline-none overflow-hidden"
                  :class="[
                    square ? 'px-0.5 py-0.5' : dense ? 'px-0.5 py-0' : 'px-0.5 py-0.5',
                    cellButtonClass(cellLookup.get(`${rowChar}-${col}`)!),
                  ]"
                  :disabled="interactive && !isCellClickable(cellLookup.get(`${rowChar}-${col}`)!)"
                  :title="cellTooltip(cellLookup.get(`${rowChar}-${col}`)!)"
                  @mouseenter="hoveredMapId = cellLookup.get(`${rowChar}-${col}`)!.id"
                  @mouseleave="hoveredMapId = null"
                  @focus="hoveredMapId = cellLookup.get(`${rowChar}-${col}`)!.id"
                  @click="onCellClick(cellLookup.get(`${rowChar}-${col}`)!)"
                >
                  <!-- In-flow Top Tag Strip (prevents badge overlap over map title) -->
                  <span
                    class="w-full flex items-center justify-between gap-0.5 leading-none shrink-0"
                    :class="square || dense ? 'min-h-[9px]' : 'min-h-[11px]'"
                  >
                    <span
                      v-if="cellLookup.get(`${rowChar}-${col}`)!.isShop || cellLookup.get(`${rowChar}-${col}`)!.id === 34"
                      class="px-0.5 leading-none font-bold bg-black/80 rounded-[2px]"
                      :class="[
                        dense ? 'text-[8px]' : square ? 'text-[8px] leading-tight' : 'text-[9px] leading-tight',
                        cellLookup.get(`${rowChar}-${col}`)!.id === 34 ? 'text-violet-300' : 'text-amber-300',
                      ]"
                    >
                      {{ cellLookup.get(`${rowChar}-${col}`)!.id === 34 ? '殿' : '商' }}
                    </span>
                    <span v-else></span>

                    <span
                      v-if="cellLookup.get(`${rowChar}-${col}`)!.id === currentMapId"
                      class="px-0.5 leading-none font-bold bg-[#98fb98] text-[#051b11] rounded-[2px]"
                      :class="dense || square ? 'text-[8px]' : 'text-[9px] leading-tight'"
                    >
                      我
                    </span>
                    <span
                      v-else-if="cellLookup.get(`${rowChar}-${col}`)!.restricted && !hacked"
                      class="px-0.5 leading-none font-bold bg-rose-950/90 text-rose-300 rounded-[2px]"
                      :class="dense || square ? 'text-[8px]' : 'text-[9px] leading-tight'"
                    >
                      禁
                    </span>
                    <span
                      v-else-if="cellLookup.get(`${rowChar}-${col}`)!.nextRestricted"
                      class="px-0.5 leading-none font-bold bg-amber-950/90 text-amber-300 rounded-[2px]"
                      :class="dense || square ? 'text-[8px]' : 'text-[9px] leading-tight'"
                    >
                      预
                    </span>
                  </span>

                  <!-- Map Name -->
                  <span
                    class="block w-full break-words px-0.5 my-auto"
                    :class="[
                      square ? 'text-[10px] leading-[1.08] line-clamp-2' : dense ? 'text-[9px] xl:text-[10px] leading-[1.05] line-clamp-2' : compact ? 'text-[10px] leading-[1.1]' : 'text-[11px] leading-[1.1]',
                      cellTextClass(cellLookup.get(`${rowChar}-${col}`)!),
                    ]"
                  >
                    {{ cellLookup.get(`${rowChar}-${col}`)!.name }}
                  </span>

                  <!-- Subtle bottom actor presence dot (dense or square) or pill -->
                  <template v-if="dense || square">
                    <span
                      v-if="cellLookup.get(`${rowChar}-${col}`)!.npcCount > 0"
                      class="absolute bottom-0.5 right-0.5 flex items-center gap-0.5 pointer-events-none"
                    >
                      <span class="w-1 h-1 rounded-full bg-slate-400"></span>
                    </span>
                  </template>
                  <template v-else>
                    <span
                      v-if="cellLookup.get(`${rowChar}-${col}`)!.npcCount > 0"
                      class="px-1 text-[9px] leading-tight font-mono bg-black/65 text-slate-200 rounded-xs shrink-0"
                    >
                      N{{ cellLookup.get(`${rowChar}-${col}`)!.npcCount }}
                    </span>
                    <span v-else class="min-h-[4px]"></span>
                  </template>
                </button>
              </template>
              <div
                v-else
                class="w-full h-full bg-[#070b12]/65"
              ></div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Hover / Current Map Detail Strip -->
    <div
      v-if="!hideChrome && inspectedMap"
      class="flex items-center border text-xs"
      :class="[
        dense ? 'gap-2 p-1.5' : 'gap-3 p-2.5',
        isNeoUi ? 'neo-panel-soft' : 'border-[#2c3342] bg-[#0c0f15]',
      ]"
    >
      <img
        :src="`/img/location/${inspectedMap.id}.jpg`"
        :alt="inspectedMap.name"
        class="object-cover border border-[#495264] shrink-0 bg-[#05070c]"
        :class="dense ? 'w-11 h-8' : 'w-16 h-11'"
      />
      <div class="flex-1 min-w-0 space-y-0.5">
        <div class="flex items-center gap-1.5 flex-wrap">
          <span class="font-bold text-[#cceafa] truncate">
            [{{ inspectedMap.id }}] {{ inspectedMap.name }}
          </span>
          <span v-if="inspectedMap.gridCoord" class="font-mono text-[10px] text-slate-400">
            ({{ inspectedMap.gridCoord }})
          </span>
          <span v-if="inspectedMap.isShop" class="px-1 text-[10px] bg-amber-950 text-amber-300 border border-amber-700">商店</span>
          <span v-if="inspectedMap.id === 34" class="px-1 text-[10px] bg-violet-950 text-violet-300 border border-violet-600">英灵殿</span>
          <span v-if="inspectedMap.restricted && !hacked" class="px-1 text-[10px] bg-rose-950 text-rose-300 border border-rose-700">已禁区</span>
          <span v-else-if="inspectedMap.restricted && hacked" class="px-1 text-[10px] bg-cyan-950 text-cyan-300 border border-cyan-600">解禁</span>
          <span v-else-if="inspectedMap.nextRestricted" class="px-1 text-[10px] bg-amber-950/90 text-amber-300 border border-amber-500/70">即将禁区</span>
          <span v-else-if="inspectedMap.isDeepZone" class="px-1 text-[10px] bg-slate-900 text-slate-300 border border-slate-700">深区</span>
          <span v-else class="px-1 text-[10px] bg-emerald-950 text-[#98fb98] border border-emerald-700/70">开放</span>
        </div>
        <div class="text-[11px] text-slate-400" :class="dense ? 'line-clamp-2' : ''">
          {{ inspectedMap.description || '暂无区域说明。' }}
        </div>
        <div class="flex items-center justify-between gap-2 text-[11px] text-slate-300">
          <span class="font-mono">NPC:{{ inspectedMap.npcCount }}</span>
          <span v-if="interactive" class="font-bold truncate" :class="actionHintClass(inspectedMap)">
            {{ actionHintText(inspectedMap) }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { MapListEntry } from '../game/types';
import { isNeoUi } from '../game/uiTheme';

const ROWS = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J'] as const;
const COLS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as const;

const props = withDefaults(
  defineProps<{
    maps: MapListEntry[];
    currentMapId?: number;
    hacked?: boolean;
    interactive?: boolean;
    teleportTargetName?: string;
    compact?: boolean;
    dense?: boolean;
    square?: boolean;
    hideChrome?: boolean;
    inspectable?: boolean;
  }>(),
  {
    currentMapId: -1,
    hacked: false,
    interactive: true,
    teleportTargetName: '',
    compact: false,
    dense: false,
    square: false,
    hideChrome: false,
    inspectable: false,
  },
);

const emit = defineEmits<{
  (e: 'select', map: MapListEntry): void;
  (e: 'inspect', map: MapListEntry | null): void;
}>();

const hoveredMapId = ref<number | null>(null);
const pinnedMapId = ref<number | null>(null);

const tableStyle = computed(() => ({
  backgroundImage: "linear-gradient(rgba(6, 10, 18, 0.62), rgba(6, 10, 18, 0.62)), url('/img/map/neomap.jpg')",
  backgroundRepeat: 'no-repeat',
  backgroundPosition: 'right bottom',
  backgroundSize: 'cover',
  tableLayout: props.square || props.compact || props.dense ? ('fixed' as const) : ('auto' as const),
  width: props.square || props.compact || props.dense ? '100%' : 'auto',
  height: props.square ? '100%' : 'auto',
}));

const cellLookup = computed(() => {
  const map = new Map<string, MapListEntry>();
  for (const m of props.maps) {
    const coord = (m.gridCoord ?? '').trim().toUpperCase();
    if (coord) {
      map.set(coord, m);
    }
  }
  return map;
});

const openCount = computed(() => props.maps.filter((m) => !m.restricted).length);

const inspectedMap = computed<MapListEntry | null>(() => {
  if (!props.maps.length) return null;
  if (hoveredMapId.value !== null) {
    const hovered = props.maps.find((m) => m.id === hoveredMapId.value);
    if (hovered) return hovered;
  }
  if (pinnedMapId.value !== null) {
    const pinned = props.maps.find((m) => m.id === pinnedMapId.value);
    if (pinned) return pinned;
  }
  if (props.currentMapId >= 0) {
    const cur = props.maps.find((m) => m.id === props.currentMapId);
    if (cur) return cur;
  }
  return props.maps[0] ?? null;
});

watch(
  inspectedMap,
  (m) => {
    emit('inspect', m);
  },
  { immediate: true },
);

function isCellClickable(m: MapListEntry): boolean {
  if (!props.interactive) return false;
  if (m.id === props.currentMapId) return false;
  return !m.restricted || props.hacked;
}

function cellBorderClass(m?: MapListEntry): string {
  if (!m) return 'border-[#25303f]/80';
  if (props.teleportTargetName && props.teleportTargetName === m.name) {
    return 'border-sky-400 animate-pulse';
  }
  if (m.restricted && !props.hacked) return 'border-rose-500/80';
  if (m.restricted && props.hacked) return 'border-cyan-400/80';
  if (m.nextRestricted) return 'border-dashed border-amber-400/95';
  return 'border-[#2c3f36]';
}

function cellButtonClass(m: MapListEntry): string[] {
  const classes: string[] = [];
  if (m.restricted && !props.hacked) {
    classes.push('bg-[repeating-linear-gradient(-45deg,rgba(244,63,94,0.18)_0_4px,rgba(56,10,16,0.88)_4px_8px)]');
  } else if (m.restricted && props.hacked) {
    classes.push('bg-cyan-950/78');
    if (isCellClickable(m)) classes.push('hover:bg-cyan-900/88');
  } else if (m.nextRestricted) {
    classes.push('bg-[#4d3b07]/84');
    if (isCellClickable(m)) classes.push('hover:bg-[#664e09]/92');
  } else {
    classes.push('bg-[#0b1312]/78');
    if (isCellClickable(m)) classes.push('hover:bg-[#173628]/90');
  }

  if (m.id === props.currentMapId) {
    classes.push('ring-2 ring-inset ring-[#98fb98] shadow-[inset_0_0_10px_rgba(152,251,152,0.45)]');
  } else if (props.inspectable && pinnedMapId.value === m.id) {
    classes.push('ring-1 ring-inset ring-cyan-300/90 shadow-[inset_0_0_8px_rgba(56,189,248,0.35)]');
  } else if (props.teleportTargetName && props.teleportTargetName === m.name) {
    classes.push('ring-2 ring-inset ring-sky-400');
  }

  if (isCellClickable(m) || (!props.interactive && props.inspectable)) {
    classes.push('cursor-pointer');
  } else if (props.interactive && m.restricted && !props.hacked) {
    classes.push('cursor-not-allowed');
  } else {
    classes.push('cursor-default');
  }
  return classes;
}

function cellTextClass(m: MapListEntry): string {
  if (m.restricted && !props.hacked) return 'text-[#ff5252] line-through font-bold';
  if (m.restricted && props.hacked) return 'text-cyan-200 font-bold';
  if (m.nextRestricted) return 'text-[#ffea33] font-bold';
  return 'text-[#7dff7d] font-bold';
}

function cellTooltip(m: MapListEntry): string {
  const status = m.restricted
    ? (props.hacked ? '已黑入解禁' : '已禁区')
    : m.nextRestricted
      ? '下轮即将禁区'
      : '开放安全区';
  return `[${m.id}] ${m.name} (${m.gridCoord || '-'}) · ${status} · NPC ${m.npcCount}`;
}

function actionHintText(m: MapListEntry): string {
  if (m.id === props.currentMapId) return '当前所在区域';
  if (m.restricted && !props.hacked) return '禁区已封闭';
  if (m.restricted && props.hacked) return '已黑入：点击传送 (3s+1s)';
  if (m.nextRestricted) return '警告下轮禁区：点击传送 (3s+1s)';
  return '点击棋盘格立即传送 (3s+1s)';
}

function actionHintClass(m: MapListEntry): string {
  if (m.id === props.currentMapId) return 'text-[#98fb98]';
  if (m.restricted && !props.hacked) return 'text-rose-400';
  if (m.restricted && props.hacked) return 'text-cyan-300';
  if (m.nextRestricted) return 'text-amber-300';
  return 'text-[#98fb98]';
}

function onCellClick(m: MapListEntry): void {
  if (isCellClickable(m)) {
    emit('select', m);
    return;
  }
  if (!props.interactive && props.inspectable) {
    pinnedMapId.value = pinnedMapId.value === m.id ? null : m.id;
  }
}
</script>
