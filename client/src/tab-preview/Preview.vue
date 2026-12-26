<template>
  <main class="arena" :style="{ '--ratio': layout.width + 'vw', '--opacity': layout.opacity/100 }">
    <Battlefield ref="field" :scene="layout.scene" :hp="kit.vitals.hp" :nearby="kit.ground" :paused="!!review?.active"
      :active="opened && kit.choice.zone==='附近' ? kit.choice.index : -1" @drop-item="discardOnField"/>
    <div v-show="opened" class="terminal" :inert="!!review?.blocking" aria-label="战术整备">
      <aside class="panel left" aria-label="整备与背包" data-note="左侧菜单">
        <header class="title" data-note="标题与收起">
          <Icon name="mark" :size="36"/><h1>战术整备</h1><i class="stripes"></i>
          <button class="exit" @click="toggle"><kbd>Tab</kbd>收起</button>
        </header>
        <Pack :kit="kit"/>
        <footer class="review-tools" data-note="调整与批注">
          <span class="sample"><i></i>布局预览</span>
          <button @click="review?.adjust()"><Icon name="frame" :size="16"/>调整</button>
          <button @click="review?.annotate()"><Icon name="pin" :size="16"/>批注{{ review?.count ? ' ' + review.count : '' }}</button>
        </footer>
        <div v-if="kit.notice" class="notice" role="status">{{ kit.notice }}</div>
      </aside>
      <aside class="panel right" aria-label="人物与战况" data-note="右侧菜单">
        <section class="profile" data-note="人物与生命体力">
          <button class="portrait" aria-label="人物属性" @click="profile=!profile" :aria-expanded="profile">
            <img :src="player.avatar" alt=""><span>Lv. 08</span>
          </button>
          <div class="vitals">
            <div class="name"><strong>{{ player.name }}</strong><small>见敌必斩</small></div>
            <div v-for="stat in bars" :key="stat.key" :class="['stat',stat.key]">
              <Icon :name="stat.key" :size="17"/><span>{{ stat.name }}</span>
              <i><b :style="{width:kit.vitals[stat.key]/4+'%'}"></b></i>
              <em>{{ kit.vitals[stat.key] }}<small> / 400</small></em>
            </div>
          </div>
        </section>
        <div class="resources" data-note="战斗资源">
          <span><Icon name="rage"/>怒气 <b>45</b></span><span><Icon name="ss"/>歌魂 <b>100</b></span>
          <span><Icon name="skull"/>击杀 <b>2</b></span><span><Icon name="cash"/><b>{{ kit.vitals.cash }}</b></span>
        </div>
        <nav data-note="功能导航" aria-label="功能菜单">
          <button v-for="t in tabs" :key="t.name" :aria-pressed="!profile && t.name===tab" @click="choose(t.name)">
            <Icon :name="t.icon" :size="21"/>{{ t.name }}
            <sup v-if="t.name==='技能' && kit.vitals.points">{{ kit.vitals.points }}</sup>
          </button>
        </nav>
        <Loadout v-show="tab==='整备' && !profile" :key="'gear'+resetKey" :kit="kit"/>
        <OtherPages v-show="tab!=='整备' || profile" :tab="profile?'人物属性':tab" :kit="kit" :scene="layout.scene" :key="resetKey"
          @close="choose('整备')" @scene="layout.scene=$event" @shop="choose('商店')"/>
        <button class="location" data-note="位置与禁区" @click="choose(tab==='地图'?'整备':'地图')">
          <span class="place"><b><Icon name="point" :size="18"/>{{ map.name }} <em>{{ map.cell }}</em></b>
            <small>{{ map.weather }}<i></i>存活 18 人<i></i>区域 NPC 4</small>
          </span>
          <span class="timer"><small><Icon name="timer" :size="14"/>下次禁区</small><b>{{ clock }}</b></span>
        </button>
      </aside>
    </div>
    <section v-if="!opened" class="hud" aria-label="模拟战场界面">
      <div class="hud-bag glass">
        <span><Icon name="bag"/>随身背包</span>
        <div><button v-for="(it,i) in kit.bag" :key="i" @click="kit.use(i)">
          <kbd>{{ i+2 }}</kbd><img v-if="it" :src="art(it)" :alt="it.name"><em v-if="it">×{{ it.count }}</em>
        </button></div>
      </div>
      <div class="hud-clock glass"><Icon name="timer"/>下次禁区 <b>{{ clock }}</b></div>
      <button class="hud-map glass" @click="choose('地图')">
        <span>{{ map.name }} <small>{{ map.cell }}</small><small>{{ map.weather }} · 存活 18 人</small></span>
        <i><MapPreview :scene="layout.scene"/></i>
      </button>
      <div class="hud-profile glass"><img :src="player.avatar" alt="">
        <div>{{ player.name }} <small>Lv. 08</small>
          <span v-for="stat in bars" :key="stat.key" :class="['stat',stat.key]">
            <Icon :name="stat.key"/><i><b :style="{ width:kit.vitals[stat.key]/4+'%' }"></b></i>{{ kit.vitals[stat.key] }}
          </span>
        </div>
      </div>
      <div class="hud-weapon glass">
        <img v-if="kit.gear.主手" :src="art(kit.gear.主手)" alt=""><span>{{ kit.gear.主手?.name ?? '空手' }}
        <small>{{ kit.gear.主手?.stat }}</small></span>
        <button @click="kit.switchHands()"><kbd>Q</kbd>换手</button>
      </div>
      <button class="hud-open primary" @click="toggle"><kbd>Tab</kbd> 战术整备</button>
    </section>
    <Review ref="review" v-model="layout" :tab="profile ? '人物属性' : tab"
      @reset="reset" @visit="visit" />
  </main>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import Icon from '../components/neo/FieldIcon.vue';
import Battlefield from './Battlefield.vue';
import Pack from './Pack.vue';
import Loadout from './Loadout.vue';
import OtherPages from './OtherPages.vue';
import MapPreview from './MapPreview.vue';
import Review from './Review.vue';
import { art, maps, player, tabs, useInventory, type Tab } from './inventory';
const kit = useInventory();
const bars = [{ name: '生命', key: 'hp' },{ name: '体力', key: 'sp' }] as const;
const opened = ref(true);
const tab = ref<Tab>('整备');
const profile = ref(false);
const field = ref<InstanceType<typeof Battlefield>>();
const review = ref<InstanceType<typeof Review>>();
const layout = ref({ width: 26, opacity: 66, scene: 0 });
const map = computed(() => maps[layout.value.scene]);
const resetKey = ref(0);
const seconds = ref(725);
const ticker = window.setInterval(() => { seconds.value = seconds.value > 0 ? seconds.value-1 : 725; }, 1000);
const pad = (n: number) => String(n).padStart(2,'0');
const clock = computed(() => pad(Math.floor(seconds.value/60)) + ':' + pad(seconds.value%60));
function choose(next: Tab) {
  opened.value = true;
  tab.value = next;
  profile.value = false;
  kit.replacing = null;
}
function visit(next: Tab | '人物属性') {
  choose(next==='人物属性'?'整备':next);
  profile.value = next==='人物属性';
}
function toggle() {
  opened.value = !opened.value;
  kit.replacing = null;
}
function reset() {
  kit.reset();
  field.value?.recenter();
  seconds.value = 725;
  resetKey.value++;
  choose('整备');
}
function discardOnField() {
  const drag = kit.dragging;
  if (drag?.from === 'bag') kit.drop(drag.index);
  else if (drag?.from === 'craft') kit.dropCraft(drag.index);
  kit.clearDragging();
}
function hotkey(e: KeyboardEvent) {
  if (e.isComposing || e.altKey || e.ctrlKey || e.metaKey || review.value?.active) return;
  if (e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLInputElement) return;
  if (e.code==='Tab' && !e.shiftKey) {
    e.preventDefault();
    if (!e.repeat) toggle();
    return;
  }
  if (e.repeat) return;
  if (e.code==='Escape') {
    if (kit.replacing!==null) kit.replacing=null;
    else if (profile.value) profile.value=false;
    else if (opened.value) toggle();
  }
  if (e.code==='KeyM') choose(opened.value && tab.value==='地图' ? '整备' : '地图');
  if (e.code==='KeyQ') kit.switchHands();
  if (opened.value && e.code==='KeyF') kit.confirm();
  if (opened.value && e.code==='KeyB') review.value?.annotate();
  if (/^Digit[2-7]$/.test(e.code)) {
    const n = Number(e.code.slice(-1))-2;
    if (opened.value) kit.pickSlot(n);
    else kit.use(n);
  }
}
window.addEventListener('keydown', hotkey);
onBeforeUnmount(() => { clearInterval(ticker); window.removeEventListener('keydown', hotkey); });
</script>
