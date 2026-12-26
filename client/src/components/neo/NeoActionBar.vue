<template>
  <div data-ui-panel="true" class="neo-action-bar" aria-label="战斗快捷栏">
    <div class="field-actions">
      <template v-if="activeClub">
        <button v-if="move" type="button" class="field-skill mobility" :data-state="move.state"
          title="位移 [Space / Shift] · 使用移动方向，无方向时采用战场内最后的瞄准方向"
          @pointerdown="startMobility" @lostpointercapture="stopMobility" @pointercancel="stopMobility"
          @pointerup="stopMobility" @click="onMoveClick">
          <NeoSkillFace :id="activeClub.mobility.id" :name="activeClub.mobility.name" hotkey="Shift" :readout="move" />
        </button>
        <button v-if="activeClub.active?.id && active" type="button" class="field-skill special" :data-state="active.state"
          :title="`[${fieldKeys.E}] ${activeClub.active.name} · ${activeClub.active.description ?? ''}`"
          @click="$emit('click-active', $event)">
          <NeoSkillFace :id="activeClub.active.id" :name="activeClub.active.name" :hotkey="fieldKeys.E" :readout="active" />
        </button>
        <button v-for="{ item, readout } in tree" :key="item.key" type="button"
          class="field-skill technique" :data-state="readout.state"
          :title="skillHint(item)" @click="$emit('trigger-skill', $event, item)">
          <NeoSkillFace :id="item.skill?.id ?? ''" :name="item.needsBranchChoice ? '抉择' : item.skill?.name ?? '空位'"
            :hotkey="fieldKeys[item.key]" :readout="readout" />
        </button>
        <button v-if="quickSwitchSkill" type="button" class="field-aux" :title="quickSwitchSkill.description"
          @click="$emit('quick-switch', $event, quickSwitchSkill.id)">
          <strong>{{ quickSwitchSkill.name }}</strong><small>{{ quickSwitchLabel(quickSwitchSkill.id) }}</small>
        </button>
      </template>
      <template v-else>
        <span class="field-basics"><kbd>WASD</kbd> 移动 <kbd>左键 / {{ fieldKeys.J }}</kbd> 攻击 <kbd>{{ fieldKeys.F }}</kbd> 交互</span>
        <button type="button" class="field-promote" @click="$emit('open-skills', $event)">选择社团，解锁技能</button>
      </template>
      <button v-if="equippedSongCard" type="button" class="field-aux song" :title="equippedSongCard.name"
        :disabled="(s.singCd ?? 0) > 0 || (s.ss ?? 0) < (equippedSongCard.effect || 1)" @click="$emit('sing', $event)">
        <strong>{{ equippedSongCard.name }}</strong>
        <small>{{ (s.singCd ?? 0) > 0 ? `${s.singCd?.toFixed(1)}s` : `歌唱 -${equippedSongCard.effect}` }}</small>
      </button>
      <button v-if="s.weaponAltKey" type="button" class="field-aux" title="滚轮或点击切换复合武器攻击模组，保留装填进度"
        @click="$emit('compound-switch', $event)">
        <strong>滚轮切换</strong>
        <small>{{ weaponShortLabel(s.weaponKey) }} ⇄ {{ weaponShortLabel(s.weaponAltKey) }}</small>
      </button>
      <button v-if="s.weaponFlags?.includes('j')" type="button" class="field-aux" :class="{ caution: irreversible }"
        :title="wepChangeInfo ? `转为「${wepChangeInfo.result.name}」${irreversible ? '（不可逆）' : ''}` : '切换形态'"
        @click="$emit('weapon-swap', $event)">
        <strong>{{ irreversible ? '素材化' : '切形态' }}</strong>
        <small>{{ irreversible ? '不可逆' : '点击切换' }}</small>
      </button>
      <button v-if="s.weaponKey === 'WD' || (s.armedMines ?? 0) + (s.pendingMines ?? 0) > 0"
        type="button" class="field-aux caution" @click="$emit('detonate', $event)">
        <strong>右键起爆</strong><small>{{ s.armedMines ?? 0 }} 枚就绪</small>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { fieldKeys } from '../../game/fieldKeys';
import { computed, onBeforeUnmount } from 'vue';
import NeoSkillFace from './NeoSkillFace.vue';
import { clubActionReadout, treeActionReadout, type ActionHotbarSlot } from '../../game/fieldActions';
import { weaponShortLabel } from '../../game/itemMeta';
import type { ClubInfoSummary, ClubTreeSkill, EquipSlotView, WepChangeRecipeDef, WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  activeClub: ClubInfoSummary | null;
  hotbarTreeSlots: ActionHotbarSlot[];
  quickSwitchSkill: ClubTreeSkill | null;
  equippedSongCard: EquipSlotView | null;
  wepChangeInfo: WepChangeRecipeDef | null;
}>();

const emit = defineEmits<{
  (e: 'mobility', held: boolean): void;
  (e: 'click-active', ev: Event): void;
  (e: 'trigger-skill', ev: Event, item: ActionHotbarSlot): void;
  (e: 'quick-switch', ev: Event, skillId: string): void;
  (e: 'open-skills', ev: Event): void;
  (e: 'sing', ev: Event): void;
  (e: 'weapon-swap', ev: Event): void;
  (e: 'compound-switch', ev: Event): void;
  (e: 'detonate', ev: Event): void;
}>();

function quickSwitchLabel(skillId: string): string {
  const val = props.snap.self.skillChoices?.[skillId];
  if (skillId === 'c3_offset') return val === 'off' ? '已关' : '已开';
  if (skillId === 'c5_focus') return val === '1' ? '索敌+视野' : val === '2' ? '探物+寻宝' : '中立';
  return `防:${weaponShortLabel(val || 'WD')}`;
}

const s = computed(() => props.snap.self);
const move = computed(() => props.activeClub && clubActionReadout(s.value, props.activeClub.mobility, true));
const active = computed(() => props.activeClub?.active && clubActionReadout(s.value, props.activeClub.active));
const tree = computed(() => props.hotbarTreeSlots.map((item) => ({
  item, readout: treeActionReadout(s.value, item, props.activeClub?.skillTree),
})));
const irreversible = computed(() => props.wepChangeInfo && !props.wepChangeInfo.reversible);

function skillHint(item: ActionHotbarSlot): string {
  if (item.needsBranchChoice) return '点击进入技能页，选择分支';
  const skill = item.skill;
  if (!skill) return '空位';
  const cost = skill.rageCost ? ` · ${skill.rageCost} 怒` : '';
  return `[${fieldKeys.value[item.key]}] ${skill.name}${cost} · ${skill.description}`;
}

let heldPointer: number | null = null;
function startMobility(ev: PointerEvent): void {
  if (ev.button !== 0 || heldPointer !== null) return;
  (ev.currentTarget as HTMLElement).setPointerCapture(ev.pointerId);
  heldPointer = ev.pointerId;
  emit('mobility', true);
}

function stopMobility(ev?: PointerEvent): void {
  if (heldPointer === null || (ev && ev.pointerId !== heldPointer)) return;
  heldPointer = null;
  emit('mobility', false);
}

function onMoveClick(ev: MouseEvent): void {
  (ev.currentTarget as HTMLElement).blur();
  if (ev.detail === 0) {
    emit('mobility', true);
    emit('mobility', false);
  }
}
onBeforeUnmount(stopMobility);
</script>
