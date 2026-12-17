<template>
  <div class="mx-auto max-w-[980px] space-y-4 pb-6">
    <!-- Top Help Sub-Navigation (.menutbl) -->
    <div class="overflow-x-auto">
      <table class="dts-table menutbl w-full min-w-[540px]">
        <tbody>
          <tr>
            <td class="b2">
              <a href="/help/intro" :class="{ 'is-active': section === 'intro' }" @click.prevent="go('/help/intro')">
                &gt;&gt; 玩法介绍与社团
              </a>
            </td>
            <td class="b2">
              <a href="/help/mix" :class="{ 'is-active': section === 'mix' }" @click.prevent="go('/help/mix')">
                &gt;&gt; 合成表一览
              </a>
            </td>
            <td class="b2">
              <a href="/help/map" :class="{ 'is-active': section === 'map' }" @click.prevent="go('/help/map')">
                &gt;&gt; 地图百科与刷新
              </a>
            </td>
            <td class="b2">
              <a href="/help/npc" :class="{ 'is-active': section === 'npc' }" @click.prevent="go('/help/npc')">
                &gt;&gt; NPC 图鉴
              </a>
            </td>
            <td class="b2">
              <a href="/help/items" :class="{ 'is-active': section === 'items' }" @click.prevent="go('/help/items')">
                &gt;&gt; 道具商店图鉴
              </a>
            </td>
            <td class="b2">
              <a href="/help/calculator" :class="{ 'is-active': section === 'calculator' }" @click.prevent="go('/help/calculator')">
                &gt;&gt; 伤害计算器
              </a>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Scoped Help Body -->
    <div class="dts-help-intro p-3 sm:p-4 space-y-4">
      <HelpIntroTab v-if="section === 'intro'" />
      <HelpMixTab v-else-if="section === 'mix'" />
      <HelpMapTab v-else-if="section === 'map'" />
      <HelpNpcTab v-else-if="section === 'npc'" />
      <HelpItemsTab v-else-if="section === 'items'" />
      <HelpCalculatorTab v-else-if="section === 'calculator'" />
    </div>
  </div>
</template>

<script setup lang="ts">
import HelpCalculatorTab from '../components/help/HelpCalculatorTab.vue';
import HelpIntroTab from '../components/help/HelpIntroTab.vue';
import HelpItemsTab from '../components/help/HelpItemsTab.vue';
import HelpMapTab from '../components/help/HelpMapTab.vue';
import HelpMixTab from '../components/help/HelpMixTab.vue';
import HelpNpcTab from '../components/help/HelpNpcTab.vue';
import { navigateTo, type AppRoutePath } from '../router';

defineProps<{
  section: 'intro' | 'mix' | 'map' | 'npc' | 'items' | 'calculator';
}>();

function go(path: AppRoutePath): void {
  navigateTo(path);
}
</script>
