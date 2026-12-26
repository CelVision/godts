<template>
  <section v-if="pending" role="dialog" aria-label="选择替换物品" class="field-exchange">
    <div>
      <img :src="itemIconUrl(pending.row.item)" alt="" />
      <div><small>拿取</small><strong :title="pending.row.item.name">{{ pending.row.item.name }}</strong></div>
      <FieldIcon name="switch" />
      <div v-if="pending.previous">
        <small>{{ pending.mix ? '混合后带毒' : pending.row.origin === '容器' ? '放回容器' : '放在脚边' }} · 第 {{ pending.slot }} 格</small>
        <strong :title="pending.previous.name">{{ pending.previous.name }}</strong>
      </div>
      <div v-else><small>背包已满</small><strong>选择第 2～7 格</strong></div>
    </div>
    <footer>
      <button type="button" class="field-control" @click="cancel">取消 <kbd>Esc</kbd></button>
      <button v-if="pending.slot" type="button" class="field-promote" @click="confirm">{{ pending.mix ? '确认混合' : '确认替换' }} <kbd>{{ fieldKeys.F }}</kbd></button>
      <span v-else>点选背包格或按数字键</span>
    </footer>
  </section>
</template>
<script setup lang="ts">
import { itemIconUrl } from '../../game/assets';
import { fieldKeys } from '../../game/fieldKeys';
import { useFieldLoot } from '../../game/fieldLoot';
import FieldIcon from './FieldIcon.vue';
const { pending, confirm, cancel } = useFieldLoot();
</script>
<style scoped>
.field-exchange { background: #0e1d21fa; border: 1px solid #705e3e; border-left: 3px solid var(--field-gold); padding: 14px; }
.field-exchange > div { display: grid; grid-template-columns: 44px minmax(0, 1fr) 20px minmax(0, 1fr); align-items: center; gap: 8px; }
img { width: 44px; height: 44px; object-fit: contain; }
small { font-size: 13px; color: #96f2d6; }
div:last-child > small { color: #ffb389; }
strong { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 15px; }
footer { display: flex; align-items: center; justify-content: space-between; gap: 4px; margin-top: 13px; }
footer button { height: 36px !important; min-width: 110px !important; }
footer span { font-size: 13px; color: #dfc28d; }
</style>
