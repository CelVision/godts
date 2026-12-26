<template>
  <section class="other" :data-note="tab">
    <h2><Icon :name="icon"/>{{ tab }}<i></i><button class="back" @click="emit('close')">返回整备 <Icon name="arrow" :size="15"/></button></h2>
    <template v-if="tab==='技能'">
      <div class="sub"><span>见敌必斩 · 斩系</span><b>可用点数 {{ kit.vitals.points }}</b></div>
      <div class="list abilities">
        <button v-for="(s,i) in abilities" :key="s.id" :class="{ chosen:i===skill, locked:s.locked }" @click="skill=i">
          <Ability :id="s.id"/><span><b>{{ s.name }}</b><small>{{ s.brief }}</small></span><kbd v-if="!s.locked">{{ s.key }}</kbd><small v-else>{{ s.locked }} 级</small>
        </button>
      </div>
      <div class="detail">
        <strong>{{ current.name }}</strong><small>{{ current.detail }}</small>
      </div>
      <div class="buttons"><button class="primary" :disabled="!!current.locked || !kit.vitals.points || upgraded.includes(skill)" @click="upgrade">
        {{ current.locked ? current.locked+' 级解锁' : upgraded.includes(skill) ? '已强化' : kit.vitals.points ? '强化 · 1 技能点' : '技能点不足' }}
      </button></div>
    </template>
    <template v-if="tab==='地图'">
      <div class="sub"><span>区域传送 · 点击坐标格前往该区域</span><small>施法 3s · 落地保护 1s</small></div>
      <div class="teleport-layout">
        <div class="teleport-board" role="grid" aria-label="地图坐标">
          <span class="map-axis map-corner">图</span>
          <span v-for="col in columns" :key="'col-' + col" class="map-axis">{{ col }}</span>
          <template v-for="row in rows" :key="row">
            <span class="map-axis">{{ row }}</span>
            <button
              v-for="col in columns"
              :key="row + '-' + col"
              type="button"
              role="gridcell"
              :aria-label="mapAt(row, col) ? mapAt(row, col)!.map.name + ' ' + row + '-' + col : '空区域 ' + row + '-' + col"
              :aria-pressed="mapAt(row, col)?.index === scene"
              :class="['map-cell', { occupied: mapAt(row, col), current: mapAt(row, col)?.index === scene, inspected: mapAt(row, col)?.index === inspectedIndex }]"
              :disabled="!mapAt(row, col)"
              @mouseenter="inspectedIndex = mapAt(row, col)?.index ?? null"
              @mouseleave="inspectedIndex = null"
              @focus="inspectedIndex = mapAt(row, col)?.index ?? null"
              @blur="inspectedIndex = null"
              @click="mapAt(row, col) && emit('scene', mapAt(row, col)!.index)"
            >
              <span v-if="mapAt(row, col)">{{ mapAt(row, col)!.map.name }}</span>
            </button>
          </template>
        </div>
        <aside class="map-detail" aria-live="polite">
          <MapPreview :scene="displayedMap.index"/>
          <div>
            <strong>{{ displayedMap.map.name }}</strong>
            <small>{{ displayedMap.map.weather }} · {{ displayedMap.map.cell }}<template v-if="displayedMap.index === scene"> · 当前区域</template></small>
            <p>{{ displayedMap.map.description }}</p>
            <small>点击坐标格传送到对应区域。</small>
          </div>
        </aside>
      </div>
      <section class="map-subpanel" aria-label="战场子面板">
        <div><strong>战场控制子面板</strong><span class="locked-badge">未解锁</span></div>
        <small>在游戏进程中解锁后开放天气覆写、数据检索、生命探测和禁区控制。当前地图页只负责区域传送。</small>
      </section>
    </template>
    <template v-if="tab==='商店'">
      <div class="sub">补给与弹药<b>余额 {{ kit.vitals.cash }}</b></div>
      <div class="list">
        <button v-for="(it,i) in stock" :key="it.name" @click="kit.buy(i)" :disabled="kit.vitals.cash<prices[i]">
          <img :src="art(it)" alt=""><span>{{ it.name }} ×{{ it.count }}<small>{{ it.stat }}</small></span>
          <Icon name="cash" :size="16"/>{{ prices[i] }}
        </button>
      </div>
      <small>点击购买到背包，仅使用本页示例金钱。</small>
    </template>
    <template v-if="tab==='合成'">
      <div class="sub recipe-heading"><span>工作台 · 咖喱面包</span><b>生命 +140</b></div>
      <p class="craft-instructions">把随身背包物品拖进左侧材料池。点击材料即可放回背包，拖到战场可丢弃。快速配方会自动添加材料。</p>
      <div class="workbench">
        <div class="craft-pool" aria-label="合成材料池" @dragover.prevent="craftOver=0" @drop.prevent="dropCraftList($event)">
          <div v-if="!kit.craftPool.some(Boolean)" class="craft-pool-empty"><Icon name="plus" :size="23"/><span>拖入背包素材</span><small>可放入任意数量的配方材料</small></div>
          <template v-for="(item,i) in kit.craftPool" :key="i">
            <button v-if="item" class="craft-item" :draggable="true"
              :aria-label="'合成材料 ' + item.name" @dragstart="kit.setDragging('craft',i)" @dragend="kit.clearDragging()"
              @click="kit.returnCraftToBag(i)">
              <img :src="art(item)" :alt="item.name" draggable="false"><span>{{ item.name }}</span><b>×{{ item.count }}</b><small>点击退回</small>
            </button>
          </template>
        </div>
        <Icon class="craft-arrow" name="arrow" :size="20"/>
        <div class="craft-result" :class="{ ready:!kit.recipeHint }" aria-label="合成结果">
          <template v-if="!kit.recipeHint">
            <img :src="art(recipeOutput)" :alt="recipeOutput.name">
            <span>{{ recipeOutput.name }}<small>{{ recipeOutput.stat }}</small></span>
          </template>
          <span v-else><Icon name="aim" :size="23"/><small>{{ kit.recipeHint }}</small></span>
        </div>
      </div>
      <div class="recipe-check">
        <span v-for="it in ingredients" :key="it.name" :class="{ ready:kit.poolCount(it.name)>0 }">
          <Icon :name="kit.poolCount(it.name)>0 ? 'check' : 'cross'" :size="13"/>{{ it.name }} {{ kit.poolCount(it.name) }} / 1
        </span>
      </div>
      <div class="buttons">
        <button class="ghost quick-recipe" @click="kit.quickRecipe"><Icon name="star" :size="15"/>快速配方</button>
        <button class="primary" :disabled="!!kit.recipeHint" @click="kit.craftFromPool">合成</button>
      </div>
      <small>合成成功后会将成品放入背包，并消耗合成格中的材料。</small>
    </template>
    <template v-if="tab==='队伍'">
      <div class="sub">队伍成员<b>2 / 4</b></div>
      <div class="list">
        <div><img class="avatar" :src="player.avatar" alt=""><span>{{ player.name }}<small>见敌必斩 · Lv. 08</small></span>队长</div>
        <div><img class="avatar" :src="'/img/f_5.gif'" alt=""><span>千夏<small>街头霸王 · Lv. 06</small></span>{{ maps[scene].cell }}</div>
      </div>
      <div class="detail"><strong>队伍标记</strong><small>示例队员与当前角色同区</small></div>
      <div class="buttons"><button class="ghost" :aria-pressed="rally" @click="rally=!rally">{{ rally?'取消集合标记':'在当前位置集合' }}</button></div>
      <small v-if="rally">已标记 {{ maps[scene].name }} · {{ maps[scene].cell }}，仅在预览中可见。</small>
    </template>
    <template v-if="tab==='人物属性'">
      <div class="sub">见敌必斩<b>经验 72 / 120</b></div>
      <div class="list">
        <div v-for="[name,value] in stats" :key="name"><span>{{ name }}</span><b>{{ value }}</b></div>
      </div>
      <div class="sub">武器熟练度</div>
      <div class="skills">
        <div v-for="(word,i) in ['殴','斩','射','投','爆','灵']" :key="word">{{ word }} <b>{{ [12,68,25,4,8,0][i] }}</b></div>
      </div>
    </template>
  </section>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { art, player, maps, tabs, stock, prices, ingredients, type Inventory, type Tab } from './inventory';
import Icon from '../components/neo/FieldIcon.vue';
import Ability from '../components/neo/NeoAbilityIcon.vue';
import MapPreview from './MapPreview.vue';
const { tab, kit, scene } = defineProps<{ tab: Tab | '人物属性'; kit: Inventory; scene: number }>();
const emit = defineEmits<{ close: []; scene: [index: number]; shop: [] }>();
const icon = computed(() => tabs.find(t => t.name === tab)?.icon ?? 'person');
const skill = ref(0), rally = ref(false);
const inspectedIndex = ref<number | null>(null);
const rows = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J'];
const columns = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
const mapAt = (row: string, col: number) => {
  const index = maps.findIndex(map => map.cell === `${row}-${col}`);
  return index < 0 ? null : { map: maps[index], index };
};
const displayedMap = computed(() => {
  const index = inspectedIndex.value ?? scene;
  return { map: maps[index] ?? maps[0], index };
});
const craftOver = ref<number | null>(null);
const recipeOutput = { name:'咖喱面包', art:'item_bread', stat:'生命 +140', hp:140, count:1, kind:'补给' as const };
function dropCraft(event: DragEvent, target: number) {
  event.preventDefault();
  const drag = kit.dragging;
  if (drag?.from === 'bag') kit.addToCraft(drag.index,target);
  else if (drag?.from === 'craft') kit.moveCraft(drag.index,target);
  craftOver.value = null;
}
function dropCraftList(event: DragEvent) {
  event.preventDefault();
  const drag = kit.dragging;
  if (drag?.from === 'bag') {
    const target = kit.craftPool.findIndex((item) => !item);
    if (target >= 0) kit.addToCraft(drag.index, target);
    else kit.say('材料池已满');
  }
  kit.clearDragging();
  craftOver.value = null;
}
const abilities = [
  { id:'wk_dash',name:'定向冲刺',brief:'移动 · 18 体力',key:'Shift',detail:'向指定方向冲刺 2.5 米，冷却 4 秒。' },
  { id:'wk_deflect',name:'偏折',brief:'防御 · 20 体力',key:'E',detail:'摆出防御架势，偏折并反弹射系子弹，冷却 6 秒。' },
  { id:'c2_butcher',name:'解牛',brief:'战技 · 5 怒气',key:'Z',detail:'强化下一次普攻，附加真实伤害，武器耐久损耗减半。' },
  { id:'c2_raiding',name:'强袭',brief:'战技 · 70 怒气',locked:15,detail:'下次普通攻击的最终伤害提升 40%。' },
  { id:'c2_annihil',name:'歼灭',brief:'主动 · 冷却 90 秒',locked:21,detail:'持续 25 秒，斩系攻击有机会造成双倍最终伤害。' },
];
const current = computed(() => abilities[skill.value]);
const upgraded = ref<number[]>([]);
function upgrade() {
  if (current.value.locked || upgraded.value.includes(skill.value) || !kit.spendPoint()) return;
  upgraded.value.push(skill.value);
}
const stats = [['基础攻击','47'],['基础防御','31'],['移动速度','3 m/s'],['战斗姿态','探物'],['伤势与异常','无']];
</script>
<style scoped>
.other { display: flex; flex-direction:column; flex:1; min-height: 24rem; gap: .72rem; overflow:auto; scrollbar-gutter:stable; padding-right: .18rem; }
h2 { margin-bottom: 0; }
.back { gap:.18rem; font-size:.86rem; color:var(--muted); }
.sub { display:flex; justify-content:space-between; align-items:center; color:var(--gold); }
.list { display:grid; gap:.33rem; }
.list>* { padding:.58rem .65rem; display:flex; align-items:center; gap:.8rem; text-align:left; border:1px solid var(--line); background: #badcd50d; }
.list span { flex:1; }
.list img, .field-glyph { width:2.55rem; height:2.55rem; object-fit:contain; }
.list .avatar { width:3.4rem; object-fit:cover; }
.field-glyph { color:var(--mint); }
small { display:block; margin-top:.2rem; }
.chosen { border-color:var(--gold); background:#eeb65222; }
.chosen .field-glyph,.chosen b { color: var(--gold); }
.locked { opacity:.74; }
.locked .field-glyph { color:var(--muted); }
.detail { border-left:2px solid var(--gold); background:#0c1a1cbf; padding:.72rem; }
.skills { display:grid; grid-template-columns:repeat(3,1fr); gap:.5rem; }
.skills div { background: #84a69917; border:1px solid var(--line); padding:.6rem; text-align:center; }
.skills b { color: var(--gold); }
.teleport-layout { display:grid; grid-template-columns:minmax(0,1.2fr) minmax(9rem,.8fr); align-items:center; gap:.7rem; min-height:15rem; }
.teleport-board { display:grid; grid-template-columns:1.25rem repeat(10,minmax(0,1fr)); width:100%; aspect-ratio:1; border:1px solid #93b5a755; background:linear-gradient(#071417b8,#071417e8),url('/img/map/neomap.jpg') center/cover; }
.map-axis,.map-cell { display:grid; place-items:center; min-width:0; border:1px solid #879b8a44; font:600 .65rem ui-monospace,monospace; }
.map-axis { color:#e6c783; background:#15342bd9; }
.map-cell { overflow:hidden; padding:.05rem; color:#819b91; background:#08141882; font-size:clamp(.38rem,1.15vw,.62rem); line-height:1.05; text-align:center; }
.map-cell:disabled { cursor:default; }
.map-cell.occupied { color:var(--mint); background:#123a2bcc; cursor:pointer; font-weight:700; }
.map-cell.current { outline:2px solid #8fffd8; outline-offset:-2px; background:#185641e8; color:#eaffdd; }
.map-cell.inspected { box-shadow:inset 0 0 0 2px var(--gold); }
.map-detail { display:grid; justify-items:center; gap:.6rem; padding:.65rem; border:1px solid var(--line); background:#061518aa; text-align:center; }
.map-detail svg { width:min(100%,8rem); aspect-ratio:1; }
.map-detail>div { width:100%; }
.map-detail strong { display:block; color:var(--gold); }
.map-detail p { margin:.4rem 0; color:var(--muted); font-size:.78rem; line-height:1.4; }
.map-subpanel { border:1px solid #ba7a8b55; background:#1c101a99; padding:.65rem .75rem; color:var(--muted); }
.map-subpanel>div { display:flex; align-items:center; justify-content:space-between; gap:.5rem; color:var(--paper); }
.map-subpanel small { line-height:1.45; }
.locked-badge { border:1px solid #e47d9666; color:#f0a2b1; padding:.1rem .34rem; font:700 .67rem ui-monospace,monospace; }
@media(max-width:560px) { .teleport-layout { grid-template-columns:1fr; } .map-detail { grid-template-columns:5.5rem minmax(0,1fr); text-align:left; } .map-detail svg { width:5rem; } }
.recipe-heading { margin-bottom:-.3rem; }
.craft-instructions { color:var(--muted); font-size:.84rem; }
.workbench { display:grid; grid-template-columns:minmax(0,1fr) 1.5rem minmax(0,.82fr); align-items:center; gap:.5rem; }
.craft-pool { display:flex; flex-direction:column; gap:.35rem; min-height:min(34vh,16rem); max-height:min(44vh,20rem); overflow:auto; border:1px dashed #b5d6cb66; background:#9ac9c615; padding:.42rem; }
.craft-pool-empty { flex:1; min-height:8rem; display:grid; place-content:center; justify-items:center; gap:.3rem; color:var(--muted); text-align:center; }
.craft-pool-empty svg { color:var(--gold); opacity:.7; }
.craft-item { display:grid; grid-template-columns:2.2rem minmax(0,1fr) auto; align-items:center; gap:.38rem; min-height:2.45rem; padding:.25rem .4rem; border:1px solid #c8b37770; background:#c39c3b19; text-align:left; cursor:pointer; }
.craft-item img { width:2rem; height:2rem; object-fit:contain; }
.craft-item span { min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.craft-item b { color:var(--gold); font-size:.78rem; }
.craft-item small { grid-column:2 / 4; margin:0; color:var(--muted); font-size:.66rem; }
.craft-arrow { justify-self:center; color:var(--gold); transform:rotate(0); }
.craft-result { display:grid; align-content:center; justify-items:center; gap:.42rem; min-width:0; aspect-ratio:.83; border:1px solid var(--line); background:#061518aa; text-align:center; padding:.45rem; }
.craft-result>img { width:min(70%,5.5rem); max-height:5.5rem; object-fit:contain; }
.craft-result>span { display:grid; justify-items:center; gap:.3rem; font-size:.87rem; color:var(--muted); overflow-wrap:anywhere; }
.craft-result.ready { border-color:#e8cb7a91; background:linear-gradient(145deg,#dcbf5f24,#7c975f12); color:var(--gold); }
.craft-result.ready>span { color:var(--paper); }
.craft-result small { font-size:.76rem; }
.recipe-check { display:flex; justify-content:center; gap:1rem; color:var(--muted); font-size:.78rem; }
.recipe-check span { display:flex; align-items:center; gap:.2rem; }
.recipe-check .ready { color:var(--mint); }
.quick-recipe { white-space:nowrap; }
@media(max-height:790px) { .other { gap:.49rem; min-height: 22rem; } .list>* { padding-block:.38rem; } }
.abilities { flex:1; max-height:21.5rem; grid-auto-rows:minmax(3rem,1fr); overflow-y:auto; }
.abilities>button { padding-block:0; }
@media(max-height:690px) {
  .abilities { max-height:16rem; grid-auto-rows:minmax(2.3rem,1fr); gap:.24rem; }
  .abilities>button { padding-inline:.4rem; gap:.45rem; }
  .abilities .field-glyph { width:1.8rem; height:1.8rem; }
  .abilities span small { display:inline; margin-left:.45rem; }
  .abilities + .detail { padding-block:.4rem; }
}
</style>
