<template>
  <div v-if="open && prompt" class="fixed inset-0 z-[58] flex items-center justify-center p-4 bg-black/46 backdrop-blur-[1px]" @click.self="$emit('close')">
    <section class="item-prompt" :class="`item-prompt-${prompt.kind}`" role="dialog" aria-modal="true" :aria-label="prompt.title">
      <header><span class="item-prompt-signal">{{ prompt.kind === 'hint' ? 'FIELD NOTE' : prompt.kind === 'alert' ? 'ALERT' : 'ITEM NOTICE' }}</span><button type="button" aria-label="关闭提示" @click="$emit('close')">×</button></header>
      <div class="item-prompt-rule"></div>
      <p v-if="prompt.deviceName" class="item-prompt-device">{{ prompt.deviceName }}</p>
      <h2>{{ prompt.title }}</h2>
      <p class="item-prompt-body">{{ prompt.body }}</p>
      <footer><span>提示已记录到战场日志</span><button type="button" @click="$emit('close')">继续战斗</button></footer>
    </section>
  </div>
</template>
<script setup lang="ts">
import type { ItemPromptView } from '../game/types';
defineProps<{ open: boolean; prompt: ItemPromptView | null }>();
defineEmits<{ (e: 'close'): void }>();
</script>
<style scoped>
.item-prompt { width:min(520px,92vw); border:1px solid rgba(116,238,212,.6); background:linear-gradient(145deg,rgba(6,23,27,.98),rgba(7,14,23,.97)); box-shadow:0 24px 90px rgba(0,0,0,.65),inset 0 0 0 1px rgba(224,196,115,.12); color:#effaf5; padding:1rem 1.1rem .9rem; }
.item-prompt-hint { border-color:rgba(232,203,122,.72); } .item-prompt-alert { border-color:rgba(251,113,133,.82); }
.item-prompt header,.item-prompt footer { display:flex; align-items:center; justify-content:space-between; gap:.75rem; }
.item-prompt header button { color:#a6c8c4; font-size:1.4rem; line-height:1; background:none; border:0; cursor:pointer; }
.item-prompt-signal { font:700 .67rem ui-monospace,monospace; letter-spacing:.16em; color:#71e6d0; } .item-prompt-hint .item-prompt-signal { color:#e8cb7a; } .item-prompt-alert .item-prompt-signal { color:#fb7185; }
.item-prompt-rule { height:1px; margin:.55rem 0 .85rem; background:linear-gradient(90deg,#71e6d0,transparent); opacity:.7; }
.item-prompt-device { margin:0 0 .3rem; color:#9eb8b5; font:.72rem ui-monospace,monospace; } .item-prompt h2 { margin:0; font-size:1.2rem; color:#f6d889; }
.item-prompt-body { margin:.85rem 0 1.1rem; white-space:pre-wrap; line-height:1.7; color:#e3efea; }
.item-prompt footer { border-top:1px solid rgba(152,251,152,.18); padding-top:.65rem; color:#8fa9a6; font-size:.72rem; }
.item-prompt footer button { border:1px solid rgba(116,238,212,.45); background:rgba(17,69,68,.45); color:#c9fff1; padding:.35rem .7rem; cursor:pointer; }
</style>
