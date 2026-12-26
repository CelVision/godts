<template>
  <span class="field-skill-icon">
    <NeoAbilityIcon :id="id" />
    <i v-if="readout.sweep" :style="{ '--sweep': readout.sweep + 'turn' }"></i>
  </span>
  <span class="field-skill-copy">
    <strong>{{ name }}</strong>
    <small v-if="readout.label !== '就绪'">{{ readout.label }}</small>
  </span>
  <kbd>{{ hotkey }}</kbd>
</template>

<script setup lang="ts">
import NeoAbilityIcon from './NeoAbilityIcon.vue';
import type { ActionReadout } from '../../game/fieldActions';

defineProps<{ id: string; name: string; hotkey: string; readout: ActionReadout }>();
</script>
