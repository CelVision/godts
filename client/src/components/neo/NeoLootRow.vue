<template>
  <NeoItemTile nearby :item="row.money ? undefined : row.item" :equipment="equipment" class="field-loot"
    :class="{ current: selected }" role="button" tabindex="0"
    :aria-label="'拾取 ' + row.item.name + ' · ' + row.label + ' · ' + (row.money ?? gauge.label)">
    <FieldIcon v-if="row.money" name="cash" :size="28" />
    <img v-else :src="itemIconUrl(row.item)" alt="" draggable="false" />
    <div class="loot-copy">
      <strong class="truncate">{{ row.item.name }}</strong>
      <small class="truncate">{{ row.label }}<template v-if="!row.money"> · {{ itemSummary(row.item) }}</template></small>
    </div>
    <span v-if="selected && !listing" class="loot-verb">{{ plan }}</span>
    <b>{{ row.money ? '￥' + row.money : gauge.compact }}</b>
    <FieldIcon v-if="listing" name="plus" :size="14" />
  </NeoItemTile>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { itemIconUrl } from '../../game/assets';
import { itemGauge } from '../../game/itemGauge';
import { itemSummary, type LootRow } from '../../game/fieldLoot';
import NeoItemTile from './NeoItemTile.vue';
import FieldIcon from './FieldIcon.vue';
import type { EquipSlotView } from '../../game/types';
const props = defineProps<{ row: LootRow; equipment?: EquipSlotView[]; selected: boolean; listing?: boolean; plan: string }>();
const gauge = computed(() => itemGauge(props.row.item));
</script>
