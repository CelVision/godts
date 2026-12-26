<template>
  <div class="pack">
    <section class="nearby" data-note="附近物资" @dragover.prevent @drop.prevent="dropNearby">
      <h2><Icon name="aim" />附近物资<i></i><small>{{ kit.ground.length }} 件</small></h2>
      <div class="ground-list">
        <div v-for="entry in visibleGround" :key="entry.item.art+entry.index" class="loot"
          :class="{ chosen: isChosen('附近',entry.index) }">
          <button class="inspect" :title="entry.item.name + ' · ' + entry.item.stat" @click="kit.pickup(entry.index)">
            <img :src="art(entry.item)" alt="" draggable="false">
            <span class="loot-name"><b>{{ entry.item.name }} <em v-if="entry.item.count > 1">×{{ entry.item.count }}</em></b>
              <small>{{ entry.item.stat }}</small>
            </span>
            <small>{{ entry.item.distance?.toFixed(1) }} m</small>
          </button>
          <button class="take" :aria-label="'拾取' + entry.item.name" title="拾取" @click="kit.pickup(entry.index)"><Icon name="plus"/></button>
        </div>
        <div v-if="!kit.ground.length" class="empty"><Icon name="aim" :size="26"/>附近没有物资</div>
      </div>
      <div v-if="pageCount > 1" class="ground-pages" aria-label="附近物资分页">
        <button :disabled="groundPage===0" aria-label="上一页附近物资" @click="groundPage--"><Icon name="arrow" class="previous"/></button>
        <small>{{ groundPage+1 }} / {{ pageCount }} · 每页最多 12 件</small>
        <button :disabled="groundPage===pageCount-1" aria-label="下一页附近物资" @click="groundPage++"><Icon name="arrow"/></button>
      </div>
    </section>
    <section class="inventory" data-note="随身背包">
      <h2><Icon name="bag"/>随身背包<i></i><small :class="{ full: occupied===6 }">{{ occupied }} / 6</small></h2>
      <div class="bag-grid" :class="{ replacing: kit.replacing !== null }">
        <button v-for="(item,i) in kit.bag" :key="i" class="slot"
          :class="{ vacant: !item, chosen: isChosen('背包', i) || kit.replacing === i, over: over === i, 'drop-craft': kit.dragging?.from==='craft' }"
          :aria-label="(i+2)+' 号格 '+(item?.name ?? '空位')" :title="item?.name" :draggable="!!item"
          @dragstart="begin($event, 'bag', i)" @dragend="kit.clearDragging(); over=-1"
          @dragover.prevent="over=i" @dragleave="over=-1" @drop.prevent="releaseBag(i)"
          @click="kit.replacing !== null ? kit.pickSlot(i) : item ? kit.use(i) : kit.select('背包',i)"
          @contextmenu.prevent="kit.replacing !== null ? kit.pickSlot(i) : kit.select('背包',i)">
          <kbd>{{ i + 2 }}</kbd>
          <template v-if="item">
            <img :src="art(item)" alt="" draggable="false">
            <em>×{{ item.count }}</em>
            <span>{{ item.name }}</span>
          </template>
          <Icon v-else name="plus" :size="24"/>
        </button>
      </div>
    </section>
    <section class="inspection" data-note="物品详情与操作">
      <template v-if="kit.replacing !== null">
        <div class="exchange">
          <strong>{{ kit.replacing === -1 ? '选择要替换的背包格' : '替换 ' + (kit.replacing + 2) + ' 号格' }}</strong>
          <small>{{ kit.replacing === -1 ? '点选格子或按 2 – 7，原物将放在地上' : '放下' + kit.bag[kit.replacing]?.name + '，拾取' + item?.name }}</small>
        </div>
        <div class="buttons"><button class="ghost" @click="kit.cancelExchange">取消</button>
          <button class="primary" :disabled="kit.replacing===-1" @click="kit.confirm"><kbd>F</kbd>确认替换</button></div>
      </template>
      <template v-else-if="item">
        <div class="info">
          <img :src="art(item)" alt="">
          <div><strong>{{ item.name }}</strong><span class="kind">{{ item.kind }}</span>
            <small>{{ effect }}</small>
          </div>
        </div>
        <div class="buttons">
          <button v-if="!isGround" class="ghost" @click="kit.drop(kit.choice.index)">放下</button>
          <button class="primary" :disabled="!isGround && item.kind==='弹药'" @click="kit.confirm">
            <kbd v-if="isGround || item.kind!=='弹药'">F</kbd>{{ action }}
          </button>
        </div>
      </template>
      <div v-else class="empty"><Icon name="move"/>可拖入附近物资或背包物品</div>
    </section>
    <div class="hint"><Icon name="pointer" :size="14"/>点击附近物资拾取<span></span>点击背包物品使用<span></span>拖到装备、合成格或战场</div>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import Icon from '../components/neo/FieldIcon.vue';
import { art, type Inventory } from './inventory';
const { kit } = defineProps<{ kit: Inventory }>();
const occupied = computed(() => kit.bag.filter(Boolean).length);
const groundPage = ref(0);
const pageCount = computed(() => Math.max(1, Math.ceil(kit.ground.length / 12)));
const visibleGround = computed(() => kit.ground
  .slice(groundPage.value * 12, groundPage.value * 12 + 12)
  .map((item, index) => ({ item, index: groundPage.value * 12 + index })));
watch(pageCount, pages => { if (groundPage.value >= pages) groundPage.value = pages - 1; });
const item = computed(() => kit.selected);
const isGround = computed(() => kit.choice.zone === '附近');
const action = computed(() => {
  if (!isGround.value) return item.value?.slot ? '装备' : item.value?.kind === '弹药' ? '随枪械使用' : '使用';
  if (kit.bag.some(o => o?.name === item.value?.name && !o?.slot)) return '拾取并合并';
  return occupied.value === 6 ? '选择替换格' : '拾取';
});
const effect = computed(() => {
  const it = item.value;
  if (!it) return '';
  const effect = it.hp ? '恢复 ' + it.hp + ' 点生命' : it.sp ? '恢复 ' + it.sp + ' 点体力' : it.stat;
  return effect + ' · ' + (isGround.value ? '地面' : '背包 ' + (kit.choice.index + 2) + ' 号格');
});
function isChosen(zone: string, i: number) { return kit.choice.zone === zone && kit.choice.index === i; }
const over = ref(-1);
function begin(event: DragEvent, from: 'bag', index: number) {
  if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
  kit.setDragging(from, index);
}
function releaseBag(to: number) {
  const drag = kit.dragging;
  if (!drag) return;
  if (drag.from === 'craft') kit.returnCraftToBag(drag.index, to);
  if (drag.from === 'bag') kit.swap(drag.index, to);
  if (drag.from === 'ground') kit.pickup(drag.index, to);
  over.value = -1;
}
function dropNearby() {
  const drag = kit.dragging;
  if (drag?.from === 'bag') kit.drop(drag.index);
  else if (drag?.from === 'craft') kit.dropCraft(drag.index);
}
</script>

<style scoped>
.pack { flex: 1; min-height: 35rem; display: grid; grid-template-rows: minmax(16rem,1.55fr) minmax(11.5rem,.85fr) auto auto; gap: var(--gap); }
.pack,.ground-list,.inspection { grid-template-columns:minmax(0,1fr); }
.nearby,.inventory,.ground-list,.inspection,.info div,.slot { min-width:0; }
.nearby,.inventory { display: flex; flex-direction: column; min-height: 0; }
.ground-list { display: grid; grid-template-rows: repeat(12,minmax(0,1fr)); gap: .12rem; flex: 1; min-height:0; overflow:hidden; }
.loot { display: flex; align-items: stretch; min-height: 0; background: #95bcbc0b; border: 1px solid #a6c6be21; border-left: 2px solid #a6c6be42; }
.loot.chosen,.slot.chosen,.slot.over { background: linear-gradient(100deg,#ecb5542c,#f8c35b0e); border-color: #f4ca75b5; }
.loot.chosen { border-left-color: var(--gold); }
.inspect { flex: 1; display: flex; align-items: center; justify-content: flex-start; min-width: 0; height:100%; padding: 0 .35rem; gap: .38rem; text-align: left; }
.inspect img { height: 1.48rem; width: 1.48rem; min-width: 0; object-fit: contain; }
.loot-name { flex: 1; min-width:0; font-weight: 600; font-size: .84rem; }
.loot-name b,.loot-name small,.slot span { display:block; max-width:100%; text-overflow:ellipsis; white-space:nowrap; overflow:hidden; }
.loot-name,.inspect>small { font-size:.78rem; }
.loot-name small,.info small,.exchange small { display: block; margin-top: .14rem; font-weight: 400; }
.loot-name small { display:none; }
em { color: var(--paper); font: bold .93rem var(--num); }
.take { width: 1.65rem; align-self: center; height: 76%; border-left: 1px solid var(--line); color: var(--gold); }
.take svg { width:1rem; height:1rem; }
.ground-pages { min-height:1.4rem; display:flex; align-items:center; justify-content:center; gap:.5rem; }
.ground-pages button { width:1.4rem; height:1.25rem; border:1px solid var(--line); }
.ground-pages button:disabled { opacity:.3; }
.ground-pages svg { width:.85rem; height:.85rem; }
.ground-pages .previous { transform:rotate(180deg); }
.ground-pages small { font-size:.73rem; }
.take:hover { background: #e8c77f2a; }
.empty { grid-row: span 3; display: flex; gap: .6rem; align-items: center; justify-content: center; color: var(--muted); }
.bag-grid { flex: 1; display: grid; grid-template: repeat(2,minmax(0,1fr)) / repeat(3,minmax(0,1fr)); gap: .42rem; min-height: 0; }
.full { color: var(--gold); }
.slot { display: flex; flex-direction: column; position: relative; gap: .1rem; min-height: 0; background: linear-gradient(165deg,#a3d3d313,#7baca80a); border: 1px solid #c6efea3b; padding: .36rem .1rem; }
.slot img { height: calc(100% - 1.35rem); object-fit: contain; width: 72%; pointer-events: none; filter: drop-shadow(0 3px 3px #07131399); }
.slot span { font-size: .91rem; }
.slot kbd { position: absolute; left: .28rem; top: .26rem; padding: .04rem .26rem; font-size: .78rem; }
.slot em { position: absolute; bottom: 1.64rem; right: .42rem; text-shadow: 0 1px 4px #000,1px 0 2px #000; }
.vacant { background: #03141530; border: 1px dashed #a3bdbf52; color: #a9c6bd77; }
.vacant kbd { opacity: .5; }
.replacing .slot:not(.chosen) { border-color: #f0c17d94; border-style: dashed; }
.inspection { display: flex; flex-direction: column; justify-content: center; gap: .58rem; min-height: 7.5rem; border-top: 1px solid var(--line); padding-top: .6rem; }
.info { display: flex; align-items: center; gap: .75rem; min-height: 3.4rem; }
.info img { width: 3.3rem; height: 3.3rem; object-fit: contain; }
.info strong,.exchange strong { font-size: 1.15rem; }
.info div,.exchange { overflow-wrap:anywhere; }
.kind { color: var(--mint); font-size: .78rem; border: 1px solid #7fe2c550; padding: .04rem .33rem; margin-left: .6rem; }
.hint { color: var(--muted); display: flex; align-items: center; justify-content: center; font-size: .8rem; gap: .45rem; white-space: nowrap; }
.hint span { width: 2px; height: 2px; background: currentColor; }
@media(max-height: 790px) { .pack { min-height: 32rem; } .hint { display:none; } .pack { grid-template-rows: minmax(16rem,1.55fr) minmax(11.5rem,.85fr) auto; } }
@media(max-width: 1080px) { .inspect { gap: .45rem; padding-inline: .4rem; } .take { width: 2rem; } .hint { font-size: .74rem; } }
@media(max-height:620px) and (orientation:landscape) {
  .pack { min-height:26rem; grid-template-rows:minmax(11rem,1.1fr) minmax(9rem,.9fr) auto; }
  .ground-list { grid-template:repeat(6,minmax(0,1fr))/repeat(2,minmax(0,1fr)); gap:.15rem; }
  .inspect { padding-inline:.2rem; gap:.2rem; }
  .inspect>small,.take { display:none; }
  .inspect img { width:1.2rem; height:1.2rem; }
  .loot-name { font-size:.72rem; }
  .loot-name small { display:none; }
  .inspect img { width:2.4rem; }
  .inspection { min-height:3.5rem; padding-top:.4rem; display:grid; align-items:center; grid-template-columns:1fr auto; }
  .info,.exchange { min-height:3.15rem; gap:.4rem; }
  .info img { width:2.4rem; height:2.4rem; }
  .info strong, .exchange strong { font-size:1rem; }
  .info small,.exchange small { font-size:.77rem; }
  .kind { display:none; }
  .buttons { gap:.3rem; }
  .buttons button { padding:.35rem .48rem; font-size:.88rem; white-space:nowrap; }
  .buttons kbd { display:none; }
  .empty { font-size:.9rem; }
}
@media(max-height:520px), (max-width:560px) and (orientation:portrait) {
  .pack { min-height:34rem; }
}
@media(max-width:560px) and (orientation:portrait) {
  .pack { min-height:38rem; }
}
</style>
