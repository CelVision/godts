<template>
  <section class="workbench" aria-label="合成工作台">
    <header>
      <FieldIcon name="link" /><h3>合成材料池</h3><span>{{ pool.length }} / 6</span>
      <button v-if="pool.length" class="field-control" @click="reserve([])">全部退回</button>
    </header>
    <div class="mix-pool" data-drop-zone="craft" aria-label="合成材料池"
      :class="{ 'is-valid': dragState.target.kind === 'craft' && dragState.source?.sourceKind === 'bag' && dragState.source.item.stack !== 0 }"
      @dragover.prevent @drop.prevent="nativeDrop">
      <div v-if="!pool.length" class="pool-placeholder">
        <FieldIcon name="plus" :size="26" />
        <span>{{ docked ? '从左侧背包拖入材料' : '从下方背包选择材料' }}</span>
        <small>点击池内物品退回背包</small>
      </div>
      <button v-for="it in pool" :key="it.slot" type="button" class="ingredient item-gauge"
        :style="itemGauge(it).style" :aria-label="'退回 ' + it.name" @click="remove(it.slot)">
        <img :src="itemIconUrl(it)" alt="" draggable="false" /><kbd>{{ it.slot }}</kbd>
        <span class="truncate">{{ it.name }}</span><small>{{ itemGauge(it).compact }}</small>
        <FieldIcon name="undo" :size="16" />
      </button>
    </div>
    <div v-if="!docked" class="field-materials">
      <label v-for="it in available" :key="it.slot" :title="it.name" draggable="true"
        @dragstart="$event.dataTransfer?.setData('text/plain', String(it.slot))">
        <input type="checkbox" :checked="slots.includes(it.slot)" @change="slots.includes(it.slot) ? remove(it.slot) : add(it.slot)" />
        <span class="truncate">[{{ it.slot }}] {{ it.name }}</span>
        <small v-if="extractStar(it.kind)">★{{ extractStar(it.kind) }}</small>
        <small v-if="it.flags?.includes('s')">调</small><small v-if="it.flags?.includes('J')">材</small>
      </label>
    </div>
    <section class="workbench-output" aria-label="合成产物" aria-live="polite">
      <div v-if="!outputs.length" class="output-placeholder">
        <FieldIcon name="cube" :size="28" />
        <span>{{ pool.length < 2 ? '放入至少两件材料以查看产物' : '没有匹配的配方，请调整材料' }}</span>
        <button class="field-control" disabled>确认合成</button>
      </div>
      <div v-for="cand in outputs" :key="cand.type + '-' + cand.recipeIdx" class="mix-output">
        <img :src="itemIconUrl(cand.result)" alt="" />
        <div>
          <strong>{{ cand.result.name }}</strong>
          <small>{{ itemKindLabel(cand.result.kind) }} · 效果 {{ cand.result.effect }} · {{ itemGauge(cand.result).label }}</small>
        </div>
        <button class="dts-btn active" @click="confirm(cand)">{{ cand.type === 'normal' ? '确认合成' : cand.type === 'synchro' ? '同调召唤' : '超量召唤' }}</button>
      </div>
    </section>
    <header><FieldIcon name="stack" /><h3>快速配方</h3><span>{{ ready.length + specials.length }} 组可用</span></header>
    <input v-model="query" type="search" placeholder="搜索产物或材料" aria-label="搜索配方" />
    <div class="formula-list">
      <button v-for="group in specials" :key="group.key" class="recipe" @click="fill(group.bagSlots)">
        <div>
          <strong>{{ group.type === 'synchro' ? '同调 ★' : '超量 ☆' }}{{ group.star }} · {{ group.candidates.map(c => c.result.name).join(' / ') }}</strong>
          <small>{{ group.materialNames.join(' + ') }}</small>
        </div>
        <span>放入</span>
      </button>
      <button v-for="r in ready" :key="r.index" class="recipe" @click="fill(r.slots)">
        <img :src="itemIconUrl(r.recipe.result)" alt="" loading="lazy" />
        <div><strong>{{ r.recipe.result.name }}</strong><small>{{ r.recipe.stuff.join(' + ') }}</small></div>
        <span>放入</span>
      </button>
      <p v-if="!ready.length && !specials.length">暂无材料齐全的配方</p>
    </div>
    <details v-if="partial.length" :open="!!query">
      <summary>待补材料的配方 · {{ partial.length }}</summary>
      <p v-for="r in partial" :key="r.index">{{ r.recipe.result.name }}<small>缺少 {{ r.missing.join('、') }}</small></p>
    </details>
    <details v-if="synchro.length || overlay.length" :open="!!query">
      <summary>同调与超量图鉴 · {{ synchro.length + overlay.length }}</summary>
      <p v-for="(r, i) in synchro" :key="'s'+i">同调 ★{{ r.star }} · {{ r.result.name }}
        <small>{{ r.reqTuner && r.reqTuner !== '-1' ? '指定调整 ' + r.reqTuner : '1 张调整与其余素材星级相加' }} · 效果 {{ r.result.effect }}</small></p>
      <p v-for="(r, i) in overlay" :key="'o'+i">超量 ☆{{ r.star }} · {{ r.result.name }}
        <small>{{ r.materialCount }} 张 ★{{ r.star }} 素材 · 效果 {{ r.result.effect }}</small></p>
    </details>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, watch } from 'vue';
import type { BagItemView, RecipeDef, SpecialCraftCatalog } from '../game/types';
import { dragState } from '../game/dragDrop';
import { itemIconUrl } from '../game/assets';
import { itemGauge } from '../game/itemGauge';
import { itemKindLabel } from '../game/itemMeta';
import {
  evaluateBagSelection, extractStar, matchRecipeSlots, materialSignature, scanReadySpecialMixGroups, type MixCandidateView,
} from '../game/crafting';
import FieldIcon from './neo/FieldIcon.vue';

const props = defineProps<{
  docked: boolean;
  inventory: BagItemView[];
  recipes: RecipeDef[];
  specialCraft: SpecialCraftCatalog | null;
}>();
const emit = defineEmits<{ (e: 'cmd', type: string, data?: unknown): void; (e: 'reveal'): void }>();
const query = ref('');
const search = computed(() => query.value.trim().toLowerCase());
const matches = (s: string) => s.toLowerCase().includes(search.value);
const pool = shallowRef<BagItemView[]>([]);
const available = shallowRef<BagItemView[]>([]);
// Don't rescan the entire catalog for new snapshot objects with unchanged contents.
watch(() => props.inventory.map(materialSignature).join('\n'), () => {
  available.value = props.inventory.filter(it => it.name && it.stack !== 0);
  const valid = new Set(available.value.map(materialSignature));
  pool.value = pool.value.filter(it => valid.has(materialSignature(it)));
}, { immediate: true });
const slots = computed(() => pool.value.map(it => it.slot));
const outputs = computed(() => evaluateBagSelection(pool.value, props.recipes, props.specialCraft));
const formulas = computed(() => props.recipes.map((recipe, index) => ({
  recipe, index, ...matchRecipeSlots(available.value, recipe.stuff),
})).filter(r => r.recipe.stuff.length >= 2 && (r.slots.length || search.value) &&
  (matches(r.recipe.result.name) || r.recipe.stuff.some(matches))));
const ready = computed(() => formulas.value.filter(r => !r.missing.length));
const partial = computed(() => formulas.value.filter(r => r.missing.length));
const groups = computed(() => scanReadySpecialMixGroups(available.value, props.specialCraft));
const specials = computed(() => groups.value.filter(g => g.materialNames.some(matches) || g.candidates.some(c => matches(c.result.name))));
const synchro = computed(() => (props.specialCraft?.synchro ?? []).filter(r => matches(r.result.name) || matches(r.reqTuner ?? '')));
const overlay = computed(() => (props.specialCraft?.overlay ?? []).filter(r => matches(r.result.name)));

function reserve(numbers: number[]) {
  const unique = new Set(numbers);
  const found = available.value.filter(it => unique.has(it.slot));
  if (found.length === unique.size) pool.value = found;
}
function fill(numbers: number[]) {
  reserve(numbers);
  void nextTick(() => emit('reveal'));
}
function add(slot: number) {
  if (!slots.value.includes(slot)) reserve([...slots.value, slot]);
}
function remove(slot: number) { reserve(slots.value.filter(n => n !== slot)); }
function nativeDrop(ev: DragEvent) {
  if (!props.docked) add(Number(ev.dataTransfer?.getData('text/plain')));
}
function confirm(cand: MixCandidateView) {
  if (!outputs.value.includes(cand) || slots.value.length < 2) return;
  emit('cmd', 'craft_mix', { bagSlots: [...slots.value], mixType: cand.type, resultTemplateId: cand.result.templateId || '' });
  reserve([]);
}
defineExpose({ add, slots });
</script>

<style scoped>
.workbench { display: grid; grid-template-columns: minmax(0,1fr); gap: 10px; }
.workbench header,.ingredient,.recipe,.mix-output,.output-placeholder,.field-materials label { display: flex; align-items: center; gap: 7px; min-width: 0; }
header { color: #e8c782; }
header h3 { font-size: 15px; font-weight: bold; color: #f2efe4; }
header span { margin-left: auto; font-size: 12px; }
header button { font-size: 12px; }
.mix-pool { min-height: 120px; padding: 6px; border: 1px dashed #88cdb7a1; background: #04151873; display: grid; grid-template-columns: minmax(0,1fr); align-content: center; gap: 4px; }
.pool-placeholder { display: grid; justify-items: center; color: #b6d4cc; gap: 4px; font-size: 14px; }
.ingredient,.recipe { text-align: left; width: 100%; padding: 5px 7px; font-size: 13px; border: 1px solid #79969450; }
img { width: 29px; height: 29px; object-fit: contain; flex: none; }
small,.formula-list p { display: block; font-size: 12px; color: #b5c8c8; }
.ingredient small,.recipe span { margin-left: auto; color: #eed29b; white-space: nowrap; }
.ingredient:hover,.recipe:hover { border-color: #e8c782; }
.workbench-output { display: grid; gap: 4px; }
.mix-output,.output-placeholder { justify-content: space-between; padding: 9px 7px; background: #24413a73; border-left: 2px solid #7de8c6; font-size: 13px; }
.output-placeholder { color: #a7bbb7; border-color: #687875; background: #60767920; }
.workbench-output button { flex: none; font-size: 12px; }
input[type=search] { min-width: 0; padding: 6px 8px; background: #09171b91; border: 1px solid #94b5af52; font-size: 13px; }
.formula-list,.field-materials { display: grid; gap: 5px; }
.field-materials { grid-template-columns: repeat(2, minmax(0,1fr)); }
.field-materials label { background: #10191f; padding: 5px; cursor: pointer; }
.recipe { background: #12282ba8; }
details { border-top: 1px solid #8eada94a; font-size: 13px; }
summary { color: #e8c782; padding-block: 6px; cursor: pointer; }
details p { padding: 5px; border-bottom: 1px solid #8eada92e; }
</style>
