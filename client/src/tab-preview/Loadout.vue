<template>
  <div class="loadout">
    <section data-note="装备部位" class="wear">
      <h2><Icon name="shield"/>人物装备<i></i><small><Icon name="sword" :size="16"/>攻击 <b>{{ attack }}</b></small>
        <small><Icon name="shield" :size="16"/>防御 <b>{{ defense }}</b></small>
      </h2>
      <div ref="chart" class="body-chart">
        <div class="scope"></div>
        <Figure class="body"/>
        <svg class="lines" fill="none" aria-hidden="true">
          <g v-for="p in leads" :key="p.slot" :class="{ marked: focus===p.slot }">
            <path :d="p.path"/><circle :cx="p.x" :cy="p.y" r="3.2"/>
          </g>
        </svg>
        <button v-for="(part,i) in slots.slice(0,5)" :key="part" :title="gear[part]?.name + ' · 可拖放对应装备'"
          :aria-label="part+' 装备槽，'+(gear[part]?.name??'空位')+'，拖放可装备'"
          :class="['node','n'+i,{ blank:!gear[part],current:focus===part,'drop-target':dropTarget===part }]"
          :aria-pressed="part===focus" @click="inspect(part)" @dragover.prevent="dropTarget=part"
          @dragleave="dropTarget=null" @drop.prevent="equipDrop($event,part)">
          <img v-if="gear[part]" :src="art(gear[part]!)" alt="">
          <svg v-else class="outline" viewBox="0 0 40 40" stroke="currentColor" fill="none" stroke-linejoin="round" stroke-width="1.7" aria-hidden="true">
            <path v-if="part==='头部'" d="M5 22C5 13 8 6 18 6C26 6 33 12 33 19L36 22H23L20 30L16 32L10 31L9 27L5 26Z M6 21L12 19H33M12 19V28H17V21M22 24L29 32H32L34 25"/>
            <path v-else d="M8 6H23L22 18L27 23L35 26L36 32H6L5 24L8 19Z M7 28H35M8 13H23M16 18L23 16M18 21L25 19M20 24L27 22"/>
          </svg>
          <span>{{ part }}</span><small>{{ gear[part]?.name ?? '未装备' }}</small>
        </button>
      </div>
    </section>
    <section class="weapon-area" data-note="主副武器">
      <h2><Icon name="sword"/>武器<i></i><button class="switch" @click="kit.switchHands()"><kbd>Q</kbd><Icon name="switch" :size="16"/>换手</button></h2>
      <div class="hands">
        <button v-for="hand in slots.slice(5)" :key="hand" class="weapon" :title="gear[hand]?.name + ' · 可拖放对应装备'"
          :aria-label="hand+' 装备槽，'+(gear[hand]?.name??'空位')+'，拖放可装备'"
          :class="{ current: focus===hand, 'drop-target':dropTarget===hand }" @click="inspect(hand)"
          @dragover.prevent="dropTarget=hand" @dragleave="dropTarget=null" @drop.prevent="equipDrop($event,hand)">
          <span>{{ hand }}</span>
          <img v-if="gear[hand]" :src="art(gear[hand]!)" alt="">
          <Icon v-else name="plus"/>
          <div><b>{{ gear[hand]?.name ?? '未装备' }}</b>
            <small>{{ gear[hand]?.stat ?? '空槽' }}{{ hand==='副手' ? ' · 弹药 '+kit.vitals.ammo : '' }}</small>
          </div>
        </button>
      </div>
    </section>
    <div v-if="focus" class="details" data-note="装备详情">
      <div><b>{{ focus }} · {{ gear[focus]?.name ?? '空槽' }}</b><small>{{ gear[focus]?.stat ?? '背包里暂无适用装备' }}</small></div>
      <button v-if="gear[focus]" class="ghost" @click="kit.unequip(focus)">卸下</button>
      <button aria-label="关闭装备详情" @click="focus=null"><Icon name="cross"/></button>
    </div>
    <div v-else class="condition" data-note="身体状况"><Icon name="hp"/>身体状况<i></i><Icon name="check" :size="16"/>无伤病</div>
  </div>
</template>
<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import Icon from '../components/neo/FieldIcon.vue';
import Figure from '../components/neo/EquipmentFigure.vue';
import { art, slots, type Slot, type Inventory } from './inventory';
const { kit } = defineProps<{ kit: Inventory }>();
const gear = kit.gear;
const focus = ref<Slot | null>(null);
const dropTarget = ref<Slot | null>(null);
const chart = ref<HTMLDivElement>();
const size = ref({ width:0, height:0 });
const observer = new ResizeObserver(([entry]) => { size.value = entry.contentRect; });
onMounted(() => { if (chart.value) observer.observe(chart.value); });
onBeforeUnmount(() => observer.disconnect());
// Match the figure's 144 × 308 viewBox and xMidYMid meet scaling even when a column gets taller.
const anchors = [
  [72,18,.26,.145], [72,91,.74,.60], [22,126,.26,.5], [81,55,.74,.24], [42,284,.26,.855],
];
const leads = computed(() => {
  const { width:w, height:h } = size.value;
  const scale = Math.min(w*.46/144, h/308);
  return anchors.map(([fx,fy,edge,level],i) => {
    const x = w/2 + (fx-72)*scale, y = h/2 + (fy-154)*scale;
    const sx = w*edge, sy = h*level;
    const path = 'M'+sx+' '+sy+'H'+(sx+(x-sx)*.38)+'L'+(x-(x-sx)*.25)+' '+y+'H'+x;
    return { slot:slots[i], path, x, y };
  });
});
function inspect(part: Slot) { focus.value = focus.value === part ? null : part; }
function equipDrop(event: DragEvent, part: Slot) {
  event.preventDefault();
  const drag = kit.dragging;
  if (drag?.from === 'bag') kit.equipFromBag(drag.index, part);
  dropTarget.value = null;
}
function value(slot: Slot) { return Number(gear[slot]?.stat.split('+')[1] || 0); }
const attack = computed(() => 47 + value('主手'));
const defense = computed(() => slots.slice(0,5).reduce((sum, slot) => sum + value(slot),31));
</script>
<style scoped>
.loadout,.wear { display: flex; flex-direction: column; flex: 1; min-height: 0; }
.loadout { gap: var(--gap); min-height: 25rem; }
.wear h2 small { display: flex; align-items: center; font-size: .82rem; color: var(--muted); gap: .25rem; }
.wear h2 b { color: var(--paper); font: bold 1.05rem var(--num); }
.body-chart { flex: 1; min-height: 12rem; position: relative; isolation: isolate; background: radial-gradient(ellipse closest-side,#50887c27, transparent 100%); }
.body-chart::before { content: ''; position: absolute; inset: 0; background-image: linear-gradient(#a5e2cf15 1px,transparent 1px),linear-gradient(90deg,#a5e2cf15 1px,transparent 1px); background-size: 1.05rem 1.05rem; background-position: center; mask-image: radial-gradient(ellipse,#000 45%,transparent 85%); }
.scope { position: absolute; width: 56%; aspect-ratio: 1; border: 1px solid #8eccbd33; border-radius: 50%; top: 50%; left: 50%; transform: translate(-50%,-50%); }
.scope::before { content:''; position:absolute; inset: 10%; border: 1px dashed #a6dac633; border-radius: 50%; }
.body { height: 100%; width: 46%; position: absolute; left: 27%; filter: drop-shadow(1px 3px 4px #030f1580); }
.lines { position: absolute; inset: 0; width: 100%; height: 100%; stroke: #f4ce8aa8; stroke-width: 1; }
.lines circle { fill: #ffcf7e; stroke: #3f4034; }
.marked { stroke: #fff5bd; stroke-width: 2; }
.node { position: absolute; height: 29%; width: 26%; display: grid; grid-template-columns:minmax(0,1fr); grid-template-rows: minmax(0,1fr) auto auto; justify-items: center; padding: .25rem .1rem; border: 1px solid #87aeab60; background: linear-gradient(145deg,#41595772,#11232699); }
.node img,.outline { height: 96%; max-width: 94%; object-fit: contain; }
.node span,.weapon span { font-weight: 600; font-size: .93rem; color: var(--gold); }
.node small { font-size: .8rem; color: var(--paper); }
.blank { border-style: dashed; background: #0e202457; color: #9bb8b4; }
.blank small { color: var(--muted); }
.n0,.n2,.n4 { left: 0; }
.n1,.n3 { right: 0; }
.n0 { top: 0; }
.n1 { top: 45.5%; }
.n2 { top: 35.5%; }
.n3 { top: 9.5%; }
.n4 { bottom: 0; }
.switch { font-size: .87rem; gap: .35rem; color: var(--muted); }
.hands { display: flex; gap: .5rem; }
.weapon { flex: 1; position: relative; background: #809e9912; border: 1px solid #9bb7b749; justify-content: flex-start; text-align: left; gap: .55rem; padding: .36rem .55rem; min-height: 4.7rem; }
.weapon img,.weapon>svg { width: 33%; height: 3.4rem; object-fit: contain; }
.weapon img[src*="semi"] { transform: rotate(-12deg); }
.weapon { overflow:clip; }
.weapon,.weapon div { min-width:0; }
.weapon div { display: grid; gap: .1rem; grid-template-columns:minmax(0,1fr); }
.weapon b,.node small { max-width:100%; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.details { overflow-wrap:anywhere; }
.weapon span { position: absolute; top: .3rem; left: calc(33% + .75rem); font-size: .77rem; }
.weapon b { margin-top: 1rem; font-size: .96rem; }
.weapon small { font: .82rem var(--text); }
.node.current,.weapon.current,.node.drop-target,.weapon.drop-target { border: 1px solid var(--gold); background-color: #ac7c3229; box-shadow:0 0 0 2px #edcd8260; }
.condition,.details { display: flex; align-items: center; gap: .5rem; min-height: 3.15rem; padding: .25rem .75rem; }
.condition { color: var(--mint); background: linear-gradient(90deg,#54dfac20,#2f9a7710); border-left: 2px solid var(--mint); font-size: .92rem; }
.condition i { flex:1; }
.details { background: #060f1299; border-left: 2px solid var(--gold); }
.details div { flex: 1; }
.details small { display:block; }
.details .ghost { height: 2.1rem; }
@media(max-height: 790px) {
  .loadout { min-height: 23.5rem; }
  .body-chart { min-height: 11.5rem; }
  .node { padding-block: .15rem; }
  .weapon { min-height: 4.1rem; padding-block: .2rem; }
}
@media(max-width: 1100px) {
  .weapon { padding: .28rem; gap: .25rem; }
  .weapon span { left: calc(33% + .35rem); }
  .weapon b { font-size: .9rem; }
}
@media(max-height:620px), (max-width:560px) and (orientation:portrait) {
  .loadout { min-height:22rem; }
  .condition,.details { min-height:2.7rem; }
  .node { display:flex; flex-direction:column; gap:0; }
  .node img,.outline { max-height:calc(100% - 1.43rem); }
  .node small { display:none; }
  .node span { font-size:.88rem; }
}
@media(max-height:520px), (max-width:560px) and (orientation:portrait) {
  .loadout { min-height:28rem; }
}
</style>
