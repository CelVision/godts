<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
    @click.self="emit('close')"
  >
    <div
      class="w-full max-w-lg border p-4 space-y-3 shadow-2xl text-sm"
      :class="isNeo ? 'neo-card border-rose-400/50 bg-[#0d1118]' : 'bg-[#12161f] border-[#4b5563]'"
    >
      <div
        class="flex items-center justify-between border-b pb-2"
        :class="isNeo ? 'border-rose-400/25' : 'border-[#374151]'"
      >
        <div>
          <div class="font-bold text-rose-200 tracking-wide">■DeathNote■ · 姓名写入</div>
          <div class="text-[11px] text-slate-400">
            名字、性别与头像全部吻合的目标将立即心脏麻痹死亡（不可写入自己或队友）
          </div>
        </div>
        <button type="button" class="dts-btn !py-0.5 !px-2 text-xs" @click="emit('close')">合上笔记</button>
      </div>

      <div class="space-y-3 text-xs">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="block text-slate-300 font-bold">目标角色姓名</label>
            <input
              v-model.trim="targetName"
              type="text"
              maxlength="32"
              placeholder="输入参战者准确名字..."
              class="w-full bg-[#090c12] border border-[#495264] px-2.5 py-1.5 text-sm text-white outline-none focus:border-rose-400"
            />
          </div>

          <div class="space-y-1">
            <label class="block text-slate-300 font-bold">目标性别</label>
            <div class="flex gap-2 h-[34px]">
              <button
                type="button"
                class="flex-1 border font-bold cursor-pointer transition-colors"
                :class="gender === 'f' ? 'bg-rose-950/70 border-rose-400 text-rose-100' : 'bg-[#090c12] border-[#374151] text-slate-300'"
                @click="selectGender('f')"
              >女性 (f)</button>
              <button
                type="button"
                class="flex-1 border font-bold cursor-pointer transition-colors"
                :class="gender === 'm' ? 'bg-sky-950/70 border-sky-400 text-sky-100' : 'bg-[#090c12] border-[#374151] text-slate-300'"
                @click="selectGender('m')"
              >男性 (m)</button>
            </div>
          </div>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between">
            <span class="text-slate-300 font-bold">目标外貌头像（{{ gender === 'f' ? '女性 16 档' : '男性 16 档' }}）</span>
            <div class="flex items-center gap-2 font-mono text-[11px] text-amber-200">
              <img :src="`/img/${avatar}`" :alt="avatar" class="w-6 h-6 object-cover border border-[#4b5563]" />
              <span>已选：{{ avatar }}</span>
            </div>
          </div>
          <div class="grid grid-cols-8 gap-1.5 p-2 bg-[#090c12] border border-[#2c3342]">
            <button
              v-for="av in avatarPool"
              :key="av"
              type="button"
              class="p-0.5 border cursor-pointer transition-all"
              :class="avatar === av ? 'border-rose-400 ring-1 ring-rose-400 bg-rose-950/40' : 'border-[#252c39] opacity-75 hover:opacity-100'"
              :title="av"
              @click="avatar = av"
            >
              <img :src="`/img/${av}`" :alt="av" class="w-full aspect-square object-cover block" />
            </button>
          </div>
        </div>

        <div class="space-y-1">
          <label class="block text-slate-300 font-bold">死因描述（留空默认为「心脏麻痹」，最多 32 字）</label>
          <input
            v-model.trim="deathCause"
            type="text"
            maxlength="32"
            placeholder="例如：心脏麻痹"
            class="w-full bg-[#090c12] border border-[#495264] px-2.5 py-1.5 text-sm text-white outline-none focus:border-rose-400"
          />
        </div>
      </div>

      <div class="flex items-center justify-end gap-2 pt-2 border-t" :class="isNeo ? 'border-rose-400/20' : 'border-[#374151]'">
        <button type="button" class="dts-btn px-3 py-1 text-xs" @click="emit('close')">取消</button>
        <button
          type="button"
          class="dts-btn px-4 py-1 text-xs font-bold !border-rose-500 !text-rose-200 hover:!bg-rose-950/70 disabled:opacity-40"
          :disabled="!targetName"
          @click="submitNote"
        >写下名字（消耗{{ itemName || '笔记' }}）</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { UseDeathNotePayload } from '../game/types';

const props = defineProps<{
  open: boolean;
  bagSlot: number;
  itemName: string;
  isNeo: boolean;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'submit', payload: UseDeathNotePayload): void;
}>();

const targetName = ref('');
const gender = ref<'f' | 'm'>('f');
const avatar = ref('f_0.gif');
const deathCause = ref('');

const femalePool = Array.from({ length: 16 }, (_, i) => `f_${i}.gif`);
const malePool = Array.from({ length: 16 }, (_, i) => `m_${i}.gif`);
const avatarPool = computed(() => (gender.value === 'm' ? malePool : femalePool));

function selectGender(g: 'f' | 'm'): void {
  if (gender.value === g) return;
  gender.value = g;
  avatar.value = g === 'm' ? 'm_0.gif' : 'f_0.gif';
}

function submitNote(): void {
  if (!targetName.value.trim()) return;
  emit('submit', {
    slot: props.bagSlot,
    targetName: targetName.value.trim(),
    gender: gender.value,
    avatar: avatar.value,
    deathCause: deathCause.value.trim(),
  });
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      targetName.value = '';
      gender.value = 'f';
      avatar.value = 'f_0.gif';
      deathCause.value = '';
    }
  },
);
</script>
