<template>
  <div v-if="!listing && pending" data-ui-panel="true" class="field-tray" :style="trayStyle">
    <FieldExchange />
  </div>
  <section v-else-if="listing || total || dropping" data-drop-zone="ground" data-ui-panel="true"
    class="field-nearby" :class="{ listing, 'is-dropping': dropping }"
    :style="listing ? undefined : trayStyle" aria-label="附近物资" @wheel="wheel">
    <header class="kit-heading">
      <template v-if="listing"><FieldIcon name="aim" /><h3>附近物资</h3><i></i><span>{{ total }} 件</span></template>
      <template v-else>
        <button type="button" @click="compact = !compact" :aria-expanded="!compact">
          <FieldIcon name="cube" :size="16" />附近物资 <span>{{ total }}</span>
          <FieldIcon :name="compact ? 'down' : 'lift'" :size="14" />
        </button>
        <button v-if="rows.length || interactFirst" type="button" @click="interact()"><kbd>{{ fieldKeys.F }}</kbd> {{ interactFirst ? '交互' : plan }}</button>
      </template>
    </header>
    <div ref="list" class="field-loot-scroll" :style="{ '--rows': tray.rows }">
      <button v-for="nc in visible.chests" :key="'ch-' + nc.chest.id" type="button" class="field-chest"
        :class="{ current: !listing && nc.chest.id === chests[chestIndex]?.chest.id }"
        :disabled="nc.chest.dormant || nc.chest.id !== chestTargetId(snap)" :title="chestDetails(nc.chest)"
        @click="emit('cmd', $event, 'interact')">
        <FieldIcon name="cube" /><span class="truncate">{{ nc.chest.label || '容器' }}</span>
        <small>{{ nc.chest.dormant || nc.chest.id === chestTargetId(snap) ? chestPrompt(nc.chest) : '未打开' }}</small>
        <span v-if="nc.dist != null">{{ nc.dist.toFixed(1) }}m</span>
      </button>
      <NeoLootRow v-for="row in visible.rows" :key="row.key" :equipment="snap.self.equipment" :row="row"
        :selected="(listing || chestIndex < 0) && row.key === selected?.key" :plan="plan" :listing="listing" @pointerdown="start($event, row)"
        @pointerenter="listing && !pending && !dragState.active && choose(row)" @focus="listing && !pending && choose(row)"
        @keydown.enter.stop.prevent="!pending && take(row)" />
      <div v-if="!total" class="field-empty"><FieldIcon v-if="listing" name="aim" :size="28" />{{ dropping ? '松手丢弃至脚边地面' : '附近没有物资' }}</div>
    </div>
    <footer v-if="listing && visible.pages > 1" aria-label="附近物资分页">
      <button :disabled="visible.page === 0" aria-label="上一页附近物资" @click="turn(-1)"><FieldIcon name="arrow" class="rotate-180" /></button>
      {{ visible.page + 1 }} / {{ visible.pages }} · 每页 12 件
      <button :disabled="visible.page + 1 === visible.pages" aria-label="下一页附近物资" @click="turn(1)"><FieldIcon name="arrow" /></button>
    </footer>
    <footer v-if="!listing && total > tray.rows">
      <button aria-label="上一件" @click="step(-1)"><FieldIcon name="lift" :size="15" /></button>
      {{ visibleIndex + 1 }} / {{ total }} {{ chests.length ? '滚轮浏览' : '滚轮选择' }}
      <button aria-label="下一件" @click="step(1)"><FieldIcon name="down" :size="15" /></button>
    </footer>
    <div v-if="dropping" class="drop-hint">松手丢弃到脚边</div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { dragState, startDragWithThreshold, type DragCommitHandler } from '../../game/dragDrop';
import { chestDetails, chestPrompt, chestTargetId } from '../../game/nearbyChests';
import { useFieldLoot, pickupPlan, lootPage, type LootRow } from '../../game/fieldLoot';
import { fieldKeys } from '../../game/fieldKeys';
import { useFieldLayout, boxStyle, nearbyPosition } from '../../game/fieldLayout';
import type { WorldSnapshot } from '../../game/types';
import NeoLootRow from './NeoLootRow.vue';
import FieldIcon from './FieldIcon.vue';
import FieldExchange from './FieldExchange.vue';

const props = defineProps<{ snap: WorldSnapshot; listing?: boolean; onDragCommit: DragCommitHandler }>();
const emit = defineEmits<{ (e: 'cmd', ev: Event, type: string, payload?: unknown): void }>();
const { rows, chests, selected, pending, compact, index, interactFirst, interact, shift, take, choose } = useFieldLoot();
const { boxes, metrics, prefs } = useFieldLayout();
const list = ref<HTMLElement>();
const chestIndex = ref(-1);
const visibleIndex = computed(() => chestIndex.value >= 0 ? chestIndex.value : Math.max(0, chests.value.length + index.value));
const total = computed(() => rows.value.length + chests.value.length);
const page = ref(0);
const visible = computed(() => props.listing ? lootPage(chests.value, rows.value, page.value) :
  { chests: chests.value, rows: rows.value, page: 0, pages: 1 });
function turn(delta: number) {
  page.value = visible.value.page + delta;
  if (visible.value.rows.length && !pending.value) choose(visible.value.rows[0]);
}
watch(() => props.snap.mapId, () => { page.value = 0; });
watch(() => visible.value.page, n => { page.value = n; });
watch(() => visible.value.rows.map(r => r.key).join(','), () => {
  if (!props.listing || pending.value || !visible.value.rows.length) return;
  if (!visible.value.rows.some(row => row.key === selected.value?.key)) choose(visible.value.rows[0]);
});
const tray = computed(() => nearbyPosition(metrics.value, boxes.value, compact.value ? 1 : prefs.value.rows));
const trayStyle = computed(() => ({ ...boxStyle(tray.value.box, metrics.value.scale), height: 'auto' }));
const plan = computed(() => selected.value && pickupPlan(props.snap, selected.value, prefs.value.merge) < 0 ? '替换' : '拾取');
const dropping = computed(() => dragState.active && ['weapon', 'bag', 'offhand'].includes(dragState.source?.sourceKind ?? ''));
function start(ev: PointerEvent, row: LootRow) {
  if (ev.button !== 0 || pending.value) return;
  if (row.money) { take(row); return; }
  startDragWithThreshold(ev, row.source, props.onDragCommit, () => take(row));
}
function step(delta: number) {
  if (!chests.value.length) return shift(delta);
  const n = (visibleIndex.value + delta + total.value) % total.value;
  if (n < chests.value.length) chestIndex.value = n;
  else {
    chestIndex.value = -1;
    choose(rows.value[n - chests.value.length]);
  }
}
let last = 0;
function wheel(ev: WheelEvent) {
  if (props.listing || !ev.deltaY || ev.ctrlKey) return;
  ev.preventDefault();
  ev.stopPropagation();
  const now = performance.now();
  if (now - last > 60) {
    step(Math.sign(ev.deltaY));
    last = now;
  }
}
watch([() => chestTargetId(props.snap), () => chests.value.map(e => e.chest.id).join(','), () => rows.value.length > 0], () => {
  const target = chests.value.findIndex(e => e.chest.id === chestTargetId(props.snap));
  chestIndex.value = target >= 0 ? target : !rows.value.length && chests.value.length ? 0 : -1;
}, { immediate: true });
watch([visibleIndex, () => tray.value.rows, total, list], () => {
  if (!list.value || props.listing) return;
  const row = visibleIndex.value;
  const top = list.value.scrollTop;
  const height = tray.value.rows * 51;
  if (row * 51 < top) list.value.scrollTop = row * 51;
  else if ((row + 1) * 51 > top + height) list.value.scrollTop = (row + 1) * 51 - height;
}, { flush: 'post' });
</script>
