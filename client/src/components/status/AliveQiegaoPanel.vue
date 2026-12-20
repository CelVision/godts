<template>
  <section
    v-if="gamble"
    :class="isNeoUi ? 'bg-[#f6f1e6] border-[1.5px] border-[#23201c] text-xs' : 'border border-[#2c3342] bg-[#0b0e14] text-xs'"
  >
    <button
      type="button"
      class="w-full px-3 py-2 flex flex-wrap items-center justify-between gap-2 text-left cursor-pointer hover:opacity-90"
      :class="isNeoUi ? 'bg-[#ede5d2] border-b border-[#23201c]/20 text-[#23201c]' : 'bg-[#121824] border-b border-[#2c3342] text-slate-100'"
      @click="expanded = !expanded"
    >
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <strong class="tracking-wide">切糕刚不灵 &amp; 切糕点外卖</strong>
        <span :class="gamble.open ? 'lime b' : 'grey'">
          {{ gamble.open ? '开放中' : '已封盘/未开放' }}
        </span>
        <span class="font-mono">
          当前赔率 <strong class="yellow">{{ gamble.currentOdds.toFixed(2) }}x</strong>
        </span>
        <span class="font-mono">
          总奖池 <strong class="gold">{{ gamble.totalPool }}</strong> 切糕
        </span>
        <span v-if="gamble.myTotalStake > 0" class="font-mono">
          我的押注 <strong class="clan">{{ gamble.myTargetName }}</strong>
          ({{ gamble.myTotalStake }} 切糕 @ {{ (gamble.myLockedOdds ?? gamble.currentOdds).toFixed(2) }}x)
        </span>
      </div>
      <span class="grey font-mono">{{ expanded ? '收起 ▲' : '展开 ▼' }}</span>
    </button>

    <div v-if="expanded" class="p-3 space-y-3">
      <div v-if="!gamble.allowed || gamble.reason" class="text-[11px]" :class="isNeoUi ? 'text-[#7c2d12]' : 'yellow'">
        {{ gamble.reason || '当前房间暂未开放切糕刚不灵与外卖空投。' }}
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <!-- 切糕刚不灵 -->
        <div :class="isNeoUi ? 'p-2.5 bg-[#fcfaf4] border border-[#23201c]/30 space-y-2' : 'p-2.5 border border-[#2c3342] bg-[#0e131d] space-y-2'">
          <div class="flex items-center justify-between gap-2">
            <strong :class="isNeoUi ? 'text-[#23201c]' : 'text-slate-100'">切糕刚不灵 · 冠军竞猜</strong>
            <span class="font-mono grey">
              单笔上限 {{ gamble.perBetCap }} · 个人上限 {{ gamble.userStakeCap }}
            </span>
          </div>
          <div class="flex items-center justify-between text-[11px] font-mono">
            <span class="grey">我的切糕：<strong class="gold">{{ gamble.myCredits2 }}</strong></span>
            <span class="grey">已押：<strong class="yellow">{{ gamble.myTotalStake }}</strong> / {{ gamble.userStakeCap }}</span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <select
              v-model.number="betTargetId"
              :disabled="!gamble.open || !players.length"
              class="flex-1 min-w-[140px] px-2 py-1 text-xs font-mono border"
              :class="isNeoUi ? 'bg-white border-[#23201c]/40 text-[#23201c]' : 'bg-[#090c11] border-[#495264] text-slate-100'"
            >
              <option :value="0">选择押注幸存者...</option>
              <option v-for="p in players" :key="p.actorId" :value="p.actorId">
                {{ p.displayName }} (Lv.{{ p.level }} · 杀{{ p.kills }})
              </option>
            </select>
            <input
              v-model.number="betAmount"
              type="number"
              min="1"
              :max="gamble.perBetCap"
              :disabled="!gamble.open"
              class="w-24 px-2 py-1 text-xs font-mono border"
              :class="isNeoUi ? 'bg-white border-[#23201c]/40 text-[#23201c]' : 'bg-[#090c11] border-[#495264] text-slate-100'"
            />
            <button
              type="button"
              :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-3' : 'dts-classic-btn'"
              :disabled="!gamble.open || submittingBet || !betTargetId || betAmount <= 0"
              @click="submitBet"
            >
              {{ submittingBet ? '下注中...' : '确认押注' }}
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <button
              v-for="preset in [10, 50, 100, 200]"
              :key="preset"
              type="button"
              class="px-2 py-0.5 text-[11px] font-mono border cursor-pointer disabled:opacity-40"
              :class="isNeoUi ? 'bg-[#f1ead8] border-[#23201c]/30 text-[#23201c]' : 'bg-[#161e2c] border-[#384457] text-slate-200'"
              :disabled="!gamble.open || preset > gamble.perBetCap"
              @click="betAmount = Math.min(preset, gamble.perBetCap)"
            >
              +{{ preset }}
            </button>
          </div>

          <div v-if="gamble.targets?.length" class="pt-1 border-t border-current/10 space-y-1 max-h-24 overflow-y-auto">
            <div
              v-for="t in gamble.targets"
              :key="t.actorId"
              class="flex items-center justify-between text-[11px] font-mono"
            >
              <span>{{ t.displayName }} <span class="grey">({{ t.bettorCount }}人)</span></span>
              <span class="gold">{{ t.totalStake }} 切糕</span>
            </div>
          </div>
          <div v-if="betFeedback" class="text-[11px]" :class="betFeedbackOk ? 'lime' : 'red'">
            {{ betFeedback }}
          </div>
        </div>

        <!-- 切糕点外卖 -->
        <div :class="isNeoUi ? 'p-2.5 bg-[#fcfaf4] border border-[#23201c]/30 space-y-2' : 'p-2.5 border border-[#2c3342] bg-[#0e131d] space-y-2'">
          <div class="flex items-center justify-between gap-2">
            <strong :class="isNeoUi ? 'text-[#23201c]' : 'text-slate-100'">切糕点外卖 · 搬运工空投</strong>
            <span :class="sponsorOpen ? 'lime font-mono' : 'grey font-mono'">
              {{ sponsorOpen ? '可派送' : '通道已关闭' }}
            </span>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <select
              v-model.number="sponsorTargetId"
              :disabled="!sponsorOpen || !players.length"
              class="flex-1 min-w-[140px] px-2 py-1 text-xs font-mono border"
              :class="isNeoUi ? 'bg-white border-[#23201c]/40 text-[#23201c]' : 'bg-[#090c11] border-[#495264] text-slate-100'"
            >
              <option :value="0">选择受援参战者...</option>
              <option v-for="p in players" :key="p.actorId" :value="p.actorId">
                {{ p.displayName }} (Lv.{{ p.level }})
              </option>
            </select>
            <select
              v-model.number="sponsorShopIndex"
              :disabled="!sponsorOpen || !availableShopItems.length"
              class="flex-1 min-w-[160px] px-2 py-1 text-xs font-mono border"
              :class="isNeoUi ? 'bg-white border-[#23201c]/40 text-[#23201c]' : 'bg-[#090c11] border-[#495264] text-slate-100'"
            >
              <option :value="-1">选择空投补给...</option>
              <option v-for="entry in availableShopItems" :key="entry.index" :value="entry.index">
                {{ entry.item.name }} ({{ entry.costQiegao }} 切糕 / {{ entry.price }}元)
              </option>
            </select>
            <button
              type="button"
              :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-3' : 'dts-classic-btn'"
              :disabled="!sponsorOpen || submittingSponsor || !sponsorTargetId || sponsorShopIndex < 0"
              @click="submitSponsor"
            >
              {{ submittingSponsor ? '派遣中...' : '派遣外卖' }}
            </button>
          </div>
          <div v-if="selectedShopItem" class="text-[11px] font-mono grey">
            预计消耗：<strong class="gold">{{ selectedShopItem.costQiegao }}</strong> 切糕（每 50 元折算 1 切糕，最低 1 切糕）。
          </div>
          <div v-if="sponsorFeedback" class="text-[11px]" :class="sponsorFeedbackOk ? 'lime' : 'red'">
            {{ sponsorFeedback }}
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { apiRoomGamble, apiRoomSponsor } from '../../game/api';
import { getShopsCatalog } from '../../game/configCache';
import type { RoomAlivePlayer, RoomGambleSummary, RoomSummary, ShopCatalog } from '../../game/types';
import { isNeoUi } from '../../game/uiTheme';

const props = defineProps<{
  roomId: string;
  room: RoomSummary | null;
  players: RoomAlivePlayer[];
  gamble?: RoomGambleSummary;
  sponsorOpen?: boolean;
}>();

const emit = defineEmits<{
  (e: 'refresh-alive'): void;
}>();

const expanded = ref(false);
const shops = ref<ShopCatalog | null>(null);
const loadingShops = ref(false);

const betTargetId = ref(0);
const betAmount = ref(10);
const submittingBet = ref(false);
const betFeedback = ref('');
const betFeedbackOk = ref(false);

const sponsorTargetId = ref(0);
const sponsorShopIndex = ref(-1);
const submittingSponsor = ref(false);
const sponsorFeedback = ref('');
const sponsorFeedbackOk = ref(false);

const availableShopItems = computed(() => {
  const stage = props.room?.restrictStage ?? 0;
  const list = shops.value?.items ?? [];
  return list
    .map((entry, index) => ({
      index,
      price: entry.price,
      area: entry.area,
      item: entry.item,
      costQiegao: Math.max(1, Math.floor((entry.price + 49) / 50)),
    }))
    .filter((entry) => entry.price > 0 && entry.area <= stage && Boolean(entry.item?.name));
});

const selectedShopItem = computed(() =>
  availableShopItems.value.find((entry) => entry.index === sponsorShopIndex.value) ?? null,
);

watch(expanded, async (isOpen) => {
  if (!isOpen || shops.value || loadingShops.value) return;
  loadingShops.value = true;
  try {
    shops.value = await getShopsCatalog();
  } catch {
    // Non-fatal: bet panel stays usable even if shop catalog fails transiently.
  } finally {
    loadingShops.value = false;
  }
});

watch(
  () => props.gamble?.myTargetActorId,
  (tid) => {
    if (tid && tid > 0) {
      betTargetId.value = tid;
    }
  },
  { immediate: true },
);

async function submitBet(): Promise<void> {
  if (!props.roomId || !betTargetId.value || betAmount.value <= 0) return;
  submittingBet.value = true;
  betFeedback.value = '';
  try {
    const res = await apiRoomGamble(props.roomId, betTargetId.value, Math.floor(betAmount.value));
    betFeedbackOk.value = true;
    betFeedback.value = `已押注「${res.targetName}」${res.amount} 切糕（锁定赔率 ${res.lockedOdds.toFixed(2)}x），剩余 ${res.newCredits2} 切糕。`;
    emit('refresh-alive');
  } catch (e: any) {
    betFeedbackOk.value = false;
    betFeedback.value = e?.message || '下注失败';
  } finally {
    submittingBet.value = false;
  }
}

async function submitSponsor(): Promise<void> {
  if (!props.roomId || !sponsorTargetId.value || sponsorShopIndex.value < 0) return;
  submittingSponsor.value = true;
  sponsorFeedback.value = '';
  try {
    const res = await apiRoomSponsor(props.roomId, sponsorTargetId.value, sponsorShopIndex.value);
    sponsorFeedbackOk.value = true;
    sponsorFeedback.value = `已派遣搬运工向「${res.targetName}」空投「${res.itemName}」（消耗 ${res.costQiegao} 切糕，剩余 ${res.newCredits2} 切糕）。`;
    emit('refresh-alive');
  } catch (e: any) {
    sponsorFeedbackOk.value = false;
    sponsorFeedback.value = e?.message || '派遣外卖失败';
  } finally {
    submittingSponsor.value = false;
  }
}
</script>
