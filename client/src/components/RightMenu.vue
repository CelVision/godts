<template>
  <aside
    v-if="mode === 'docked' || open"
    data-ui-panel="true"
    :class="[
      mode === 'docked'
        ? 'relative w-full h-full min-h-0 flex flex-col bg-[#070a0f] text-[13px]'
        : 'dts-panel fixed top-0 right-0 bottom-0 z-30 flex flex-col border-l text-[13px] ' +
          (isNeoUi ? 'neo-drawer border-teal-400/35' : 'border-[#5b657d] bg-[#10131a]/95 w-[640px] max-w-[56vw]'),
    ]"
  >
    <!-- Header + Tabs (Deduplicated in docked mode: Money lives in LeftVitals) -->
    <div
      v-if="mode === 'docked'"
      class="flex items-center justify-between px-2 py-1 border-b border-slate-800/80 bg-[#090d14] shrink-0"
    >
      <div class="flex items-center gap-2 flex-wrap text-[11px]">
        <span class="text-slate-300 font-mono neo-tabular">
          技能点 <b :class="(snap.self.skillPoints ?? 0) > 0 ? 'text-emerald-300' : 'text-slate-400'">{{ snap.self.skillPoints ?? 0 }}</b>
        </span>
        <span v-if="snap.self.consoleUnlocked" class="text-[10.5px] font-mono neo-tabular px-1.5 py-0 rounded-xs bg-emerald-950/75 border border-emerald-500/45 text-emerald-300">
          信道 {{ snap.consoleApi ?? 0 }}/{{ snap.consoleApiMax ?? 0 }}
        </span>
      </div>
      <div class="flex items-center gap-1 shrink-0">
        <button
          type="button"
          class="px-1.5 py-0.5 rounded-xs border border-slate-700/80 bg-[#0e141f] hover:border-slate-500 text-slate-300 text-[10.5px] font-mono cursor-pointer"
          title="Tab 向右切换"
          @click="$emit('cycle-tab')"
        >Tab ▸</button>
      </div>
    </div>
    <div
      v-else
      class="flex items-center justify-between px-3.5 py-2.5 border-b"
      :class="isNeoUi ? 'border-teal-400/20 bg-[#080d17]/95' : 'border-[#3b4252] bg-[#161b26]'"
    >
      <div>
        <div v-if="isNeoUi" class="neo-eyebrow text-teal-300/80 mb-0.5">TERMINAL // TACTICAL LOADOUT</div>
        <div class="flex items-center gap-3 flex-wrap">
          <span class="font-bold text-base text-[#cceafa]">战术终端</span>
          <span class="text-sm text-amber-300 font-mono neo-tabular">￥{{ snap.self.money ?? 0 }}</span>
          <span class="text-sm text-[#98fb98] font-mono neo-tabular">技能点 {{ snap.self.skillPoints ?? 0 }}</span>
          <span v-if="snap.self.consoleUnlocked" class="text-[11px] font-mono neo-tabular px-1.5 py-0.2 rounded-xs bg-emerald-950/80 border border-emerald-500/50 text-[#98fb98]">
            信道 {{ snap.consoleApi ?? 0 }}/{{ snap.consoleApiMax ?? 0 }}
          </span>
        </div>
      </div>
      <button class="dts-btn text-xs shrink-0" @click="$emit('close')">[M / Esc] 收起</button>
    </div>

    <div
      class="grid border-b text-xs shrink-0"
      :class="[
        mode === 'docked' ? 'grid-cols-6 border-slate-800/80 bg-[#070a0f]' : 'grid-cols-7 ' + (isNeoUi ? 'border-teal-400/20 bg-[#070b14]' : 'border-[#3b4252] bg-[#131720]'),
      ]"
    >
      <button
        v-for="t in visibleTabs"
        :key="t.id"
        class="text-center border-r last:border-r-0 hover:text-slate-100 cursor-pointer relative transition-colors whitespace-nowrap"
        :class="[
          mode === 'docked' ? 'py-1.5 px-0.5 text-[11.5px]' : 'py-2.5',
          isNeoUi || mode === 'docked' ? 'border-slate-800/70' : 'border-[#2c3342]',
          activeTab === t.id
            ? (mode === 'docked' ? 'bg-slate-800/65 text-slate-100 font-bold border-b-2 border-b-emerald-400/80' : isNeoUi ? 'bg-teal-950/45 text-teal-200 font-bold border-b-2 border-b-teal-300' : 'bg-[#1f2937] text-[#98fb98] font-bold border-b-2 border-b-[#98fb98]')
            : 'text-slate-400',
        ]"
        @click="$emit('update:activeTab', t.id)"
      >
        {{ t.label }}
        <span
          v-if="t.id === 'nearby' && nearbyCount > 0"
          class="inline-block px-1 min-w-4 text-[10px] rounded-xs bg-amber-400 text-black font-bold ml-0.5 align-middle"
        >{{ nearbyCount }}</span>
        <span
          v-else-if="mode === 'docked' && t.id === 'skills' && (snap.self.skillPoints ?? 0) > 0"
          class="inline-block w-1.5 h-1.5 rounded-full bg-[#98fb98] ml-0.5 align-middle"
        ></span>
        <span
          v-else-if="mode === 'docked' && t.id === 'shop' && currentMapIsShop"
          class="inline-block w-1.5 h-1.5 rounded-full bg-amber-300 ml-0.5 align-middle"
        ></span>
      </button>
    </div>

    <!-- Tab Body -->
    <div
      class="flex-1 overflow-y-auto text-[13px]"
      :class="mode === 'docked' ? 'p-2.5 space-y-2.5' : 'p-3.5 space-y-3.5'"
    >
      <!-- 1. 装备 / 状态 -->
      <template v-if="activeTab === 'equip'">
        <div
          class="p-3 space-y-2"
          :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0c0f15] border border-[#2c3342]'"
        >
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-2 text-xs font-mono neo-tabular">
            <div>总攻击: <b class="text-rose-300">{{ snap.self.att }}</b></div>
            <div>总防御: <b class="text-sky-300">{{ snap.self.def }}</b></div>
            <div>业力 RP: <b class="text-amber-200">{{ snap.self.rp ?? 0 }}</b></div>
          </div>
          <div class="grid grid-cols-3 sm:grid-cols-6 gap-1.5 text-xs font-mono neo-tabular pt-1 border-t border-slate-800/70" v-if="snap.self.proficiencies">
            <div
              v-for="pm in profDisplayList"
              :key="'eqp-' + pm.key"
              class="px-1.5 py-1 text-center rounded-xs border"
              :class="pm.key === snap.self.clubWeaponKey ? 'border-amber-400/60 bg-amber-950/25 text-amber-200' : 'border-slate-700/60 bg-[#090d16] text-slate-300'"
            >
              <span class="text-slate-400">{{ pm.label }}</span>
              <b class="ml-1">{{ snap.self.proficiencies[pm.key] ?? 0 }}</b>
            </div>
          </div>
        </div>

        <div>
          <div class="font-bold text-[#cceafa] mb-1.5">已穿戴装备 (6 槽位)</div>
          <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 py-1" :class="mode === 'docked' ? 'w-14' : 'w-20'">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-10 py-1">效</th>
                <th class="b1 w-10 py-1">耐</th>
                <th v-if="mode !== 'docked'" class="b1 w-28 py-1">词条</th>
                <th class="b1 py-1" :class="mode === 'docked' ? 'w-14' : 'w-20'">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="eq in snap.self.equipment" :key="eq.slot">
                <td class="b2 py-1 px-1 whitespace-nowrap">
                  <span :class="eq.name ? 'text-slate-100' : 'text-slate-500'">{{ itemKindLabel(eq.kind, eq.slot) }}</span>
                </td>
                <td class="b3 py-1 px-1.5 text-left">
                  <div v-if="eq.name" class="flex items-center gap-1.5 flex-wrap">
                    <img
                      v-if="mode === 'docked' || isNeoUi"
                      :src="itemIconUrl(eq)"
                      alt=""
                      draggable="false"
                      class="w-4 h-4 object-contain shrink-0 drop-shadow-[0_1px_2px_rgba(0,0,0,0.85)] pointer-events-none"
                    />
                    <span
                      class="font-bold text-slate-100"
                      :title="eq.originName && eq.originName !== eq.name ? `原名: ${eq.originName}` : undefined"
                    >{{ eq.name }}</span>
                    <span
                      v-if="eq.originName && eq.originName !== eq.name"
                      class="px-1 py-0.2 text-[10px] bg-slate-800/90 text-slate-300 border border-slate-600/70"
                      :title="`原名: ${eq.originName}`"
                    >原:{{ eq.originName }}</span>
                    <span
                      v-if="mode !== 'docked' && eq.slot === 'weapon' && snap.self.clubId === 0"
                      class="px-1 py-0.2 text-[10px] bg-cyan-950/80 text-cyan-200 border border-cyan-500/60 cursor-pointer"
                      @click="$emit('update:activeTab', 'skills')"
                    >
                      去选社团
                    </span>
                    <span
                      v-else-if="eq.slot === 'weapon' && snap.self.clubId > 0 && !snap.self.weaponMatched"
                      class="px-1 py-0.2 text-[10px] bg-rose-950/90 text-amber-300 border border-amber-500/60"
                    >
                      非本系(需{{ weaponKeyLabel(snap.self.clubWeaponKey) }})
                    </span>
                    <template v-if="mode === 'docked' && eq.flags?.length">
                      <span
                        v-for="fl in formatItemFlags(eq.flags)"
                        :key="'df-' + fl.code"
                        class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                        :title="fl.code"
                      >{{ fl.label }}</span>
                    </template>
                  </div>
                  <span v-else class="text-slate-500">无</span>
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-[#98fb98]">
                  {{ eq.name ? eq.effect : '-' }}
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-amber-200">
                  {{ eq.name ? formatDurability(eq.stack, eq.kind) : '-' }}
                </td>
                <td v-if="mode !== 'docked'" class="b3 py-1.5 px-1 text-center">
                  <div v-if="eq.flags?.length" class="flex flex-wrap justify-center gap-0.5">
                    <span
                      v-for="fl in formatItemFlags(eq.flags)"
                      :key="fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                      :title="fl.code"
                    >{{ fl.label }}</span>
                  </div>
                  <span v-else class="text-slate-500">-</span>
                </td>
                <td class="b3 py-1 px-1 text-center whitespace-nowrap">
                  <div class="inline-flex items-center gap-1">
                    <button
                      v-if="eq.slot === 'weapon' && eq.name && eq.kind !== 'WN' && eq.flags?.includes('j')"
                      class="dts-btn !py-0.5 !px-1.5 text-xs"
                      :class="isIrreversibleSwap(eq) ? 'text-amber-300' : 'text-cyan-200'"
                      :title="wepSwapTitle(eq)"
                      @click="$emit('cmd', 'weapon_swap', { slot: 1 })"
                    >{{ isIrreversibleSwap(eq) ? '素材' : '形态' }}</button>
                    <button
                      v-if="eq.slot === 'accessory' && eq.name && eq.kind.startsWith('ss')"
                      class="dts-btn !py-0.5 !px-1.5 text-xs text-fuchsia-300"
                      :disabled="(snap.self.singCd ?? 0) > 0"
                      title="消耗歌魂唱响歌词卡片"
                      @click="$emit('cmd', 'sing')"
                    >{{ (snap.self.singCd ?? 0) > 0 ? `${(snap.self.singCd ?? 0).toFixed(0)}s` : '歌唱' }}</button>
                    <button
                      v-if="eq.name && !(eq.slot === 'weapon' && eq.kind === 'WN')"
                      class="dts-btn !py-0.5 !px-1.5 text-xs text-amber-200"
                      @click="$emit('cmd', 'unequip_slot', { slot: eq.slot })"
                    >卸下</button>
                    <span v-else class="text-slate-600">-</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          </div>
        </div>

        <!-- Classic drawer keeps unified 1~7 table; Neo docked mode uses dedicated Left Bag bar to avoid duplication -->
        <div v-if="mode !== 'docked'">
          <div class="flex items-center justify-between mb-1.5">
            <span class="font-bold text-[#cceafa]">武器与随身包裹 (1~7)</span>
            <span class="text-[11px] text-slate-400">按住左侧 ⋮⋮ 可拖拽合并/换位、或拖到地图丢弃</span>
          </div>
          <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 w-6 py-1">拖</th>
                <th class="b1 w-20 py-1">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-12 py-1">效果</th>
                <th class="b1 w-12 py-1">耐久</th>
                <th class="b1 w-24 py-1">词条</th>
                <th class="b1 w-24 py-1">操作</th>
              </tr>
            </thead>
            <tbody>
              <!-- [1] Primary Weapon Row inside unified 1~7 table -->
              <tr
                data-drop-zone="weapon"
                class="border-b-2 border-teal-400/35"
                :class="weaponRowHighlightClass"
              >
                <td
                  v-if="snap.self.weaponKey && snap.self.weaponKey !== 'WN'"
                  class="b2 p-0 w-6 text-center select-none cursor-grab active:cursor-grabbing text-[#98fb98] bg-[#0c1a16] hover:bg-[#163026]"
                  title="按住拖动到空槽卸下 / 拖到武器槽互换 / 拖到地图丢弃"
                  @pointerdown="onDragWeaponRow($event)"
                >⋮⋮</td>
                <td v-else class="b2 p-0 w-6 text-center font-mono font-bold text-[#98fb98] bg-[#0c1a16] select-none">1</td>
                <td class="b2 py-1.5 px-1.5 whitespace-nowrap text-[#98fb98]">
                  {{ itemKindLabel(snap.self.weaponKey, 'weapon') }}
                </td>
                <td class="b3 py-1.5 px-2 text-left">
                  <div class="flex items-center gap-1 flex-wrap">
                    <span class="font-mono text-[10px] text-teal-300 font-bold">[1·{{ weaponShortLabel(snap.self.weaponKey) }}]</span>
                    <span class="font-bold text-[#98fb98]">{{ snap.self.weaponName }}</span>
                    <span
                      v-if="snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ'"
                      class="font-mono text-[10px]"
                      :class="snap.self.gunButtReady ? 'text-orange-300' : 'text-amber-200'"
                    >
                      <template v-if="snap.self.reloadLeft > 0">换弹{{ snap.self.reloadLeft.toFixed(1) }}s</template>
                      <template v-else-if="snap.self.unreloadable">{{ snap.self.magAmmo > 0 ? `弹${snap.self.magAmmo}` : '空仓' }}</template>
                      <template v-else>{{ snap.self.magAmmo }}/{{ snap.self.magMax }}</template>
                    </span>
                  </div>
                </td>
                <td class="b3 py-1.5 px-1 text-center font-mono text-[#98fb98]">
                  {{ snap.self.weaponEffect ?? 0 }}
                </td>
                <td class="b3 py-1.5 px-1 text-center font-mono text-amber-200">
                  {{ formatDurability(snap.self.weaponStack ?? -1, snap.self.weaponKey) }}
                </td>
                <td class="b3 py-1.5 px-1 text-center">
                  <div v-if="snap.self.weaponFlags?.length" class="flex flex-wrap justify-center gap-0.5">
                    <span
                      v-for="fl in formatItemFlags(snap.self.weaponFlags)"
                      :key="'wf-' + fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                      :title="fl.code"
                    >{{ fl.label }}</span>
                  </div>
                  <span v-else class="text-slate-500">-</span>
                </td>
                <td class="b3 py-1.5 px-1 text-center whitespace-nowrap">
                  <div class="inline-flex items-center gap-1">
                    <button
                      v-if="(snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ') && snap.self.reloadLeft === 0 && !snap.self.unreloadable && snap.self.magAmmo < snap.self.magMax"
                      class="dts-btn !py-0.5 !px-1 text-xs"
                      title="装弹 [R]"
                      @click="$emit('cmd', 'reload')"
                    >装弹</button>
                    <button
                      v-if="equippedWeaponSlot && equippedWeaponSlot.name && equippedWeaponSlot.kind !== 'WN' && equippedWeaponSlot.flags?.includes('j')"
                      class="dts-btn !py-0.5 !px-1 text-xs"
                      :class="isIrreversibleSwap(equippedWeaponSlot) ? 'text-amber-300' : 'text-cyan-200'"
                      :title="wepSwapTitle(equippedWeaponSlot)"
                      @click="$emit('cmd', 'weapon_swap', { slot: 1 })"
                    >{{ isIrreversibleSwap(equippedWeaponSlot) ? '素材' : '形态' }}</button>
                    <button
                      v-if="snap.self.weaponKey && snap.self.weaponKey !== 'WN'"
                      class="dts-btn !py-0.5 !px-1 text-xs text-amber-200"
                      @click="$emit('cmd', 'unequip_slot', { slot: 'weapon' })"
                    >卸下</button>
                    <span v-else class="text-slate-600">-</span>
                  </div>
                </td>
              </tr>

              <!-- [2..7] Bag Rows -->
              <tr
                v-for="slotNum in [2, 3, 4, 5, 6, 7]"
                :key="'bag-' + slotNum"
                data-drop-zone="bag"
                :data-slot="slotNum"
                :class="bagRowHighlightClass(slotNum)"
              >
                <template v-if="bagItemAt(slotNum)">
                  <td
                    class="b2 p-0 w-6 text-center select-none cursor-grab active:cursor-grabbing text-slate-400 hover:text-[#98fb98] hover:bg-[#1e2636]"
                    title="按住拖动换位或拖出到地图丢弃"
                    @pointerdown="onDragBagRow($event, slotNum, bagItemAt(slotNum)!)"
                  >⋮⋮</td>
                  <td class="b2 py-1.5 px-1.5 whitespace-nowrap">
                    {{ itemKindLabel(bagItemAt(slotNum)!.kind) }}
                  </td>
                  <td class="b3 py-1.5 px-2 text-left">
                    <div class="flex items-center gap-1 flex-wrap">
                      <span class="text-slate-400 font-mono">[{{ slotNum }}]</span>
                      <span class="font-bold text-slate-100">{{ bagItemAt(slotNum)!.name }}</span>
                    </div>
                  </td>
                  <td class="b3 py-1.5 px-1 text-center font-mono text-[#98fb98]">
                    {{ bagItemAt(slotNum)!.effect }}
                  </td>
                  <td class="b3 py-1.5 px-1 text-center font-mono text-amber-200">
                    {{ formatDurability(bagItemAt(slotNum)!.stack, bagItemAt(slotNum)!.kind) }}
                  </td>
                  <td class="b3 py-1.5 px-1 text-center">
                    <div v-if="bagItemAt(slotNum)!.flags?.length" class="flex flex-wrap justify-center gap-0.5">
                      <span
                        v-for="fl in formatItemFlags(bagItemAt(slotNum)!.flags)"
                        :key="fl.code"
                        class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                        :title="fl.code"
                      >{{ fl.label }}</span>
                    </div>
                    <span v-else class="text-slate-500">-</span>
                  </td>
                  <td class="b3 py-1.5 px-1 text-center whitespace-nowrap">
                    <div class="inline-flex items-center gap-1">
                      <button
                        v-if="bagItemAt(slotNum)!.isEquipment"
                        class="dts-btn !py-0.5 !px-1.5 text-xs"
                        @click="$emit('cmd', 'equip_slot', { slot: slotNum })"
                      >装备</button>
                      <button
                        v-if="bagItemAt(slotNum)!.isEquipment && bagItemAt(slotNum)!.kind.startsWith('W') && bagItemAt(slotNum)!.flags?.includes('j')"
                        class="dts-btn !py-0.5 !px-1.5 text-xs"
                        :class="isIrreversibleSwap(bagItemAt(slotNum)) ? 'text-amber-300' : 'text-cyan-200'"
                        :title="wepSwapTitle(bagItemAt(slotNum))"
                        @click="$emit('cmd', 'weapon_swap', { slot: slotNum })"
                      >{{ isIrreversibleSwap(bagItemAt(slotNum)) ? '素材' : '形态' }}</button>
                      <button
                        v-else-if="bagItemAt(slotNum)!.isAmmo"
                        class="dts-btn !py-0.5 !px-1.5 text-xs text-amber-200"
                        @click="$emit('cmd', 'use_slot', { slot: slotNum })"
                      >装弹</button>
                      <button
                        v-else
                        class="dts-btn !py-0.5 !px-1.5 text-xs"
                        @click="$emit('use-slot', slotNum)"
                      >使用</button>
                      <button
                        class="dts-btn !py-0.5 !px-1 text-xs text-rose-300"
                        @click="$emit('cmd', 'drop_slot', { slot: slotNum })"
                      >丢弃</button>
                    </div>
                  </td>
                </template>
                <template v-else>
                  <td class="b2 p-0 w-6 text-center text-slate-600 select-none">·</td>
                  <td class="b2 py-1.5 px-1.5 text-slate-500">包裹{{ slotNum - 1 }}</td>
                  <td class="b3 py-1.5 px-2 text-left text-slate-500">[{{ slotNum }}] 空位</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                  <td class="b3 py-1.5 px-1 text-center text-slate-600">-</td>
                </template>
              </tr>
            </tbody>
          </table>
          </div>
        </div>

        <div
          class="p-3 space-y-2"
          :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0c0f15] border border-[#2c3342]'"
        >
          <div class="font-bold text-[#cceafa]">部位致伤与异常状态清理</div>
          <div class="flex items-center gap-3">
            <TacticalBodySilhouette
              v-if="isNeoUi || mode === 'docked'"
              :injuries="snap.self.injuries"
              @heal-injury="$emit('cmd', 'heal_injury')"
            />
            <div class="flex-1 min-w-0 space-y-2">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-slate-300">负伤:</span>
                <template v-if="snap.self.injuries">
                  <span
                    v-for="inj in snap.self.injuries.split('').filter(Boolean)"
                    :key="'rmi-' + inj"
                    class="inline-flex items-center gap-0.5 px-1.5 py-0.5 text-[11px] bg-amber-950/85 border border-amber-500/65 text-amber-200 rounded-xs font-bold"
                  >
                    <UiIcon :name="`inj_${inj}`" group="status" :size="12" />
                    <span>{{ formatInjuries(inj) }}</span>
                  </span>
                </template>
                <b v-else class="text-emerald-300/85">无</b>
                <button class="dts-btn !py-0.5 !px-2 text-xs" @click="$emit('cmd', 'heal_injury')">50体力包扎</button>
              </div>
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-slate-300">异常:</span>
                <template v-if="snap.self.ailments">
                  <span
                    v-for="ail in snap.self.ailments.split('').filter(Boolean)"
                    :key="'rma-' + ail"
                    class="inline-flex items-center gap-0.5 px-1.5 py-0.5 text-[11px] bg-purple-950/85 border border-fuchsia-500/65 text-fuchsia-200 rounded-xs font-bold"
                  >
                    <UiIcon :name="`ail_${ail}`" group="status" :size="12" />
                    <span>{{ formatAilments(ail) }}</span>
                  </span>
                </template>
                <b v-else class="text-emerald-300/85">无</b>
                <button class="dts-btn !py-0.5 !px-2 text-xs" @click="$emit('cmd', 'heal_ailment')">200体力净化</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 2. 自动合成 / 同调 / 超量 -->
      <template v-else-if="activeTab === 'craft'">
        <div class="flex items-center gap-2">
          <input
            v-model="craftQuery"
            type="text"
            placeholder="搜索配方、同调、超量产物或材料..."
            class="flex-1 bg-[#0b0e14] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-[#98fb98]"
          />
          <span class="text-slate-400">总 {{ recipes.length }} + 特召 {{ (specialCraft?.synchro?.length ?? 0) + (specialCraft?.overlay?.length ?? 0) }} 条</span>
        </div>

        <!-- 手选背包素材合成台 (支持同调 / 超量多结果选择) -->
        <div class="p-2.5 bg-[#0c1018] border border-cyan-700/50 space-y-2">
          <div class="flex items-center justify-between">
            <span class="font-bold text-cyan-300">自由组合台（手选 2+ 包裹素材：常规 / 同调 / 超量）</span>
            <button v-if="effectiveMixSlots.length" class="dts-btn !py-0.5 !px-1.5 text-[11px]" @click="selectedMixSlots = []">清空勾选</button>
          </div>
          <div v-if="bagMixItems.length" class="grid grid-cols-2 gap-1.5 text-xs">
            <label
              v-for="it in bagMixItems"
              :key="'mix-slot-' + it.slot"
              class="flex items-center gap-1.5 px-2 py-1 border cursor-pointer select-none"
              :class="effectiveMixSlots.includes(it.slot) ? 'border-cyan-400 bg-cyan-950/35 text-cyan-100' : 'border-[#2c3342] bg-[#111520] text-slate-300'"
            >
              <input
                type="checkbox"
                class="accent-cyan-400"
                :checked="effectiveMixSlots.includes(it.slot)"
                @change="toggleMixSlot(it.slot)"
              />
              <span class="font-mono text-slate-400">[{{ it.slot }}]</span>
              <span class="truncate font-semibold">{{ it.name }}</span>
              <span v-if="extractStar(it.kind) > 0" class="shrink-0 text-amber-300 font-mono">★{{ extractStar(it.kind) }}</span>
              <span v-if="it.flags?.includes('s')" class="shrink-0 px-1 bg-fuchsia-950 border border-fuchsia-500/60 text-fuchsia-300 text-[10px]">调</span>
              <span v-if="it.flags?.includes('J')" class="shrink-0 px-1 bg-amber-950 border border-amber-500/60 text-amber-300 text-[10px]">材</span>
            </label>
          </div>
          <div v-else class="text-xs text-slate-500">背包暂无可用素材。</div>

          <div v-if="effectiveMixSlots.length >= 2" class="space-y-1.5 pt-1 border-t border-[#263042]">
            <div v-if="selectedMixCandidates.length" class="text-xs">
              <div class="font-bold mb-1" :class="selectedMixCandidates.length > 1 ? 'text-amber-300' : 'text-[#98fb98]'">
                {{ selectedMixCandidates.length > 1 ? `请选择召唤 / 合成结果（共 ${selectedMixCandidates.length} 种可选）：` : '可执行以下合成：' }}
              </div>
              <div class="space-y-1">
                <div
                  v-for="(cand, cIdx) in selectedMixCandidates"
                  :key="'cand-' + cand.type + '-' + (cand.result.templateId || cand.result.name) + '-' + cIdx"
                  class="flex items-center justify-between gap-2 p-2 border bg-[#121c24]"
                  :class="cand.type === 'synchro' ? 'border-slate-300/60' : cand.type === 'overlay' ? 'border-amber-500/60' : 'border-emerald-500/50'"
                >
                  <div class="min-w-0">
                    <div class="font-bold text-slate-100">
                      <span
                        class="inline-block px-1 mr-1 text-[10px] border"
                        :class="cand.type === 'synchro' ? 'border-white/60 bg-slate-800 text-white' : cand.type === 'overlay' ? 'border-amber-400/70 bg-amber-950 text-amber-200' : 'border-emerald-400/70 bg-emerald-950 text-emerald-200'"
                      >{{ cand.type === 'synchro' ? '同调' : cand.type === 'overlay' ? '超量' : '通常' }}</span>
                      {{ cand.result.name }}
                      <span class="text-xs font-normal text-slate-300">({{ itemKindLabel(cand.result.kind) }} 效{{ cand.result.effect }} 耐{{ formatDurability(cand.result.stack, cand.result.kind) }})</span>
                    </div>
                  </div>
                  <button class="dts-btn active shrink-0 text-xs" @click="executeSelectedMix(cand)">
                    {{ cand.type === 'synchro' ? '同调召唤' : cand.type === 'overlay' ? '超量召唤' : '合成' }}
                  </button>
                </div>
              </div>
            </div>
            <div v-else class="text-xs text-rose-300/90">
              当前所选素材未匹配任何常规、同调（需全员有星级且恰有 1 名带「调整」属性）或超量（需同星 2+ 张且带「超量素材」属性或真实★卡）公式。
            </div>
          </div>
        </div>

        <!-- 自动检测到的同调 / 超量可召唤组合 -->
        <div v-if="readySpecialGroups.length">
          <div class="font-bold text-amber-300 mb-1.5">当前可直接特召（同调 / 超量 {{ readySpecialGroups.length }} 组）</div>
          <div class="space-y-1.5">
            <div
              v-for="grp in readySpecialGroups"
              :key="grp.key"
              class="p-2.5 bg-[#171422] border border-amber-500/50 space-y-1.5"
            >
              <div class="flex items-center justify-between text-xs">
                <span class="font-bold text-amber-200">
                  {{ grp.type === 'synchro' ? `同调 ★${grp.star}` : `超量 ☆${grp.star} × ${grp.bagSlots.length}` }}
                  · {{ grp.candidates.length }} 种结果可选
                </span>
                <span class="text-slate-300">{{ grp.materialNames.join(' + ') }}</span>
              </div>
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="(c, ci) in grp.candidates"
                  :key="grp.key + '-' + ci"
                  class="dts-btn !py-1 !px-2 text-xs border-amber-400/70 text-amber-100 hover:bg-amber-900/40"
                  :title="`${itemKindLabel(c.result.kind)} 效${c.result.effect} 耐${formatDurability(c.result.stack, c.result.kind)}`"
                  @click="executeGroupMix(grp.bagSlots, c)"
                >{{ c.result.name }} ({{ itemKindLabel(c.result.kind) }} 效{{ c.result.effect }})</button>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="font-bold text-[#98fb98] mb-1.5">当前可直接常规合成 ({{ readyRecipes.length }})</div>
          <div class="space-y-1.5">
            <div
              v-for="r in readyRecipes"
              :key="r.idx"
              class="flex items-center justify-between p-2.5 bg-[#12221a] border border-[#98fb98]/50"
            >
              <div class="min-w-0">
                <div class="font-bold text-[#98fb98]">{{ r.rec.result.name }} <span class="text-xs font-normal text-slate-300">({{ itemKindLabel(r.rec.result.kind) }} 效{{ r.rec.result.effect }})</span></div>
                <div class="text-xs text-emerald-200">{{ r.rec.stuff.join(' + ') }}</div>
              </div>
              <button class="dts-btn active shrink-0" @click="$emit('cmd', 'craft', { recipeIdx: r.idx })">合成</button>
            </div>
            <div v-if="!readyRecipes.length" class="text-slate-500 py-1">当前背包暂无凑齐材料的常规配方（可在无月之影中心拾取 杂炊+松茸 或 咖喱+面包 测试）。</div>
          </div>
        </div>

        <div>
          <div class="font-bold text-slate-300 mb-1.5">已有部分材料的潜力配方 ({{ partialRecipes.length }})</div>
          <div class="space-y-1.5">
            <div
              v-for="r in partialRecipes.slice(0, 25)"
              :key="r.idx"
              class="p-2.5 bg-[#0e1118] border border-[#2c3342] opacity-80"
            >
              <div class="text-slate-200 font-bold">{{ r.rec.result.name }} <span class="font-normal text-slate-400">({{ itemKindLabel(r.rec.result.kind) }})</span></div>
              <div class="flex flex-wrap gap-1 mt-1 text-xs">
                <span
                  v-for="(m, mi) in r.rec.stuff"
                  :key="mi"
                  class="px-1.5 py-0.5 border"
                  :class="bagProcNames.has(processMixName(m)) ? 'border-emerald-500/60 text-emerald-300 bg-emerald-950/40' : 'border-slate-700 text-slate-500'"
                >{{ m }}</span>
              </div>
            </div>
            <div v-if="!partialRecipes.length" class="text-slate-500 py-1">未匹配到部分材料配方。</div>
          </div>
        </div>

        <div v-if="filteredSynchroList.length || filteredOverlayList.length" class="space-y-1.5 pt-1 border-t border-[#2c3342]">
          <div class="font-bold text-slate-300">游戏王同调 / 超量图鉴 ({{ filteredSynchroList.length + filteredOverlayList.length }})</div>
          <div class="grid grid-cols-1 gap-1 text-xs">
            <div
              v-for="(sr, si) in filteredSynchroList"
              :key="'syn-' + si"
              class="flex items-center justify-between px-2 py-1.5 bg-[#0d1017] border border-[#2c3342]"
            >
              <span class="text-slate-100 font-semibold">[同调 ★{{ sr.star }}] {{ sr.result.name }} <span class="text-slate-400 font-normal">({{ itemKindLabel(sr.result.kind) }} 效{{ sr.result.effect }})</span></span>
              <span class="text-cyan-300">{{ sr.reqTuner && sr.reqTuner !== '-1' ? `指定: ${sr.reqTuner}` : '1 调整 + 任意同星差素材' }}</span>
            </div>
            <div
              v-for="(ov, oi) in filteredOverlayList"
              :key="'ovl-' + oi"
              class="flex items-center justify-between px-2 py-1.5 bg-[#0d1017] border border-[#2c3342]"
            >
              <span class="text-amber-100 font-semibold">[超量 ☆{{ ov.star }}] {{ ov.result.name }} <span class="text-slate-400 font-normal">({{ itemKindLabel(ov.result.kind) }} 效{{ ov.result.effect }})</span></span>
              <span class="text-amber-300">{{ ov.materialCount }} 张 ★{{ ov.star }} 素材</span>
            </div>
          </div>
        </div>
      </template>

      <!-- 3. 区域传送 (3s+1s) -->
      <template v-else-if="activeTab === 'teleport'">
        <div
          v-if="mode === 'docked'"
          class="flex items-center justify-between gap-2 px-2 py-1 border text-[11px]"
          :class="snap.self.hacked ? 'border-cyan-500/60 bg-cyan-950/20 text-cyan-200' : 'border-slate-800 bg-[#0a0f18] text-slate-300'"
        >
          <span class="truncate">{{ snap.self.hacked ? '已黑入 · 全图可传 (3s+1s)' : '点击区域传送 (3s+1s)' }}</span>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              class="px-1.5 py-0.2 text-[10px] border border-emerald-500/55 bg-emerald-950/40 text-emerald-300 hover:border-emerald-300 cursor-pointer font-mono"
              title="打开居中大棋盘 [M]"
              @click="$emit('open-teleport-modal', $event)"
            >[M] 大图</button>
            <button
              type="button"
              class="px-1.5 py-0.2 text-[10px] border cursor-pointer"
              :class="teleportViewMode === 'board' ? 'border-[#98fb98] bg-[#13291d] text-[#98fb98] font-bold' : 'border-[#2c3342] bg-[#0e1118] text-slate-300'"
              @click="teleportViewMode = 'board'"
            >棋盘</button>
            <button
              type="button"
              class="px-1.5 py-0.2 text-[10px] border cursor-pointer"
              :class="teleportViewMode === 'list' ? 'border-[#98fb98] bg-[#13291d] text-[#98fb98] font-bold' : 'border-[#2c3342] bg-[#0e1118] text-slate-300'"
              @click="teleportViewMode = 'list'"
            >列表</button>
          </div>
        </div>
        <div v-else class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342] flex items-start justify-between gap-2" :class="snap.self.hacked ? 'border-cyan-500/60 bg-cyan-950/20 text-cyan-200' : ''">
          <div class="min-w-0 flex-1 leading-relaxed">
            <template v-if="snap.self.hacked">
              <b>【移动PC 已黑入解除禁区】</b>全部禁区限制（含无月之影商店区等原禁区）已解除，可自由传送进入！
            </template>
            <template v-else>
              {{ (snap.maps?.length ?? 0) > 15 ? '公共大房间开放全量 35 张地图（30 分钟一禁，3 禁连斗）。' : '小房间已从全图池随机抽取 11 张地图（10 分钟一禁）。' }}传送耗时 <b>3s + 1s</b>（前 1s 移动或受击打断；使用「移动PC」可黑入解除禁区）。
            </template>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              class="px-2 py-0.5 text-[11px] border cursor-pointer"
              :class="teleportViewMode === 'board' ? 'border-[#98fb98] bg-[#13291d] text-[#98fb98] font-bold' : 'border-[#2c3342] bg-[#0e1118] text-slate-300'"
              @click="teleportViewMode = 'board'"
            >
              棋盘视图
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[11px] border cursor-pointer"
              :class="teleportViewMode === 'list' ? 'border-[#98fb98] bg-[#13291d] text-[#98fb98] font-bold' : 'border-[#2c3342] bg-[#0e1118] text-slate-300'"
              @click="teleportViewMode = 'list'"
            >
              列表视图
            </button>
          </div>
        </div>

        <ChessboardMap
          v-if="teleportViewMode === 'board'"
          :maps="snap.maps ?? []"
          :current-map-id="snap.mapId"
          :hacked="Boolean(snap.self.hacked)"
          :interactive="true"
          :compact="true"
          :dense="mode === 'docked'"
          :teleport-target-name="snap.self.teleportPhase ? snap.self.teleportTarget : ''"
          @select="onTeleportMapSelect"
        />

        <template v-else>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="ft in mapFilterTabs"
              :key="ft.id"
              type="button"
              class="px-2 py-0.5 text-[11px] border cursor-pointer"
              :class="mapFilter === ft.id ? 'border-[#98fb98] bg-[#13291d] text-[#98fb98] font-bold' : 'border-[#2c3342] bg-[#0e1118] text-slate-300'"
              @click="mapFilter = ft.id"
            >
              {{ ft.label }}
            </button>
          </div>
          <div class="space-y-2 max-h-[540px] overflow-y-auto pr-1">
            <div
              v-for="m in filteredTeleportMaps"
              :key="m.id"
              class="flex items-center gap-3 p-2.5 border"
              :class="m.id === snap.mapId ? 'bg-[#13221c] border-[#98fb98]/70' : 'bg-[#0e1118] border-[#2c3342]'"
            >
              <img :src="`/img/location/${m.id}.jpg`" alt="loc" class="w-18 h-12 object-cover border border-[#495264] shrink-0" />
              <div class="flex-1 min-w-0">
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span class="font-bold text-[#cceafa]">[{{ m.id }}] {{ m.name }}</span>
                  <span v-if="m.gridCoord" class="font-mono text-[11px] text-slate-400">({{ m.gridCoord }})</span>
                  <span v-if="m.isShop" class="px-1 py-0.2 text-[11px] bg-amber-950 text-amber-300 border border-amber-700">商店</span>
                  <span v-if="m.restricted && !snap.self.hacked" class="px-1 py-0.2 text-[11px] bg-rose-950 text-rose-300 border border-rose-700">已禁区</span>
                  <span v-else-if="m.restricted && snap.self.hacked" class="px-1 py-0.2 text-[11px] bg-cyan-950 text-cyan-300 border border-cyan-600">已黑入解禁</span>
                  <span v-else-if="m.nextRestricted" class="px-1 py-0.2 text-[11px] bg-amber-950/90 text-amber-300 border border-amber-500/70">即将禁区</span>
                  <span v-else-if="m.isDeepZone" class="px-1 py-0.2 text-[11px] bg-slate-900 text-slate-400 border border-slate-700">深区</span>
                </div>
                <div class="text-xs text-slate-400 truncate">{{ m.description }}</div>
                <div class="text-xs text-slate-400 mt-0.5">NPC: {{ m.npcCount }}</div>
              </div>
              <button
                v-if="m.id !== snap.mapId && (!m.restricted || snap.self.hacked)"
                class="dts-btn shrink-0"
                @click="$emit('cmd', 'teleport', { mapId: m.id })"
              >传送</button>
              <span v-else-if="m.id === snap.mapId" class="text-[#98fb98] text-xs shrink-0 font-bold">当前所在</span>
            </div>
          </div>
        </template>

        <!-- Isolated Sub-Panel: Battlefield Control Module (placed under Map Teleport only, locked initially until Poem of Ruin) -->
        <ConsoleSubPanel :snap="snap" @cmd="(t, p) => $emit('cmd', t, p)" />
      </template>

      <!-- 4. 技能树 -->
      <template v-else-if="activeTab === 'skills'">
        <!-- Detailed player metrics & Song Soul panel (not shown in compact HUD) -->
        <div
          class="p-2.5 space-y-2 text-xs"
          :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0e1118] border border-[#2c3342]'"
        >
          <div class="flex items-center justify-between flex-wrap gap-2">
            <span class="text-slate-300">
              等级 <b class="text-amber-300 font-mono">Lv.{{ snap.self.level }}</b>
              <span class="text-slate-400 font-mono ml-1">(EXP {{ snap.self.exp ?? 0 }}/{{ snap.self.expNext ?? 0 }})</span>
              · 怒气 <b class="text-rose-300 font-mono">{{ snap.self.rage ?? 0 }}/255</b>
            </span>
            <span class="text-slate-300">可用技能点 <b class="text-[#98fb98] font-mono text-sm">{{ snap.self.skillPoints ?? 0 }}</b></span>
          </div>
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-x-3 gap-y-1 text-[11px] text-slate-300 border-t border-[#202736] pt-1.5">
            <div>总攻: <b class="text-rose-300 font-mono">{{ snap.self.att ?? 0 }}</b> <span class="text-slate-500">(基{{ snap.self.baseAtt ?? 0 }}+武{{ snap.self.weaponEffect ?? 0 }})</span></div>
            <div>总防: <b class="text-sky-300 font-mono">{{ snap.self.def ?? 0 }}</b> <span class="text-slate-500">(基{{ snap.self.baseDef ?? 0 }})</span></div>
            <div>击杀: <b class="text-amber-200 font-mono">{{ snap.self.kills }}</b> · RP: <b class="text-slate-200 font-mono">{{ snap.self.rp ?? 0 }}</b></div>
          </div>
          <!-- Six weapon proficiencies -->
          <div class="grid grid-cols-3 sm:grid-cols-6 gap-1 pt-1 border-t border-[#202736]" v-if="snap.self.proficiencies">
            <div
              v-for="pm in profDisplayList"
              :key="pm.key"
              class="px-1.5 py-1 bg-[#131823] border text-center font-mono"
              :class="pm.key === snap.self.clubWeaponKey ? 'border-amber-400/80 text-amber-200' : 'border-[#273042] text-slate-300'"
            >
              <div class="text-[10px] text-slate-400">{{ pm.label }}</div>
              <div class="font-bold text-xs">{{ snap.self.proficiencies[pm.key] ?? 0 }}</div>
            </div>
          </div>
          <!-- Song Soul (歌魂) & Lyric Card Singing -->
          <div class="flex items-center justify-between gap-2 pt-1.5 border-t border-[#202736]">
            <div class="flex items-center gap-2 min-w-0">
              <span class="text-fuchsia-300 font-bold shrink-0">歌魂 SS</span>
              <span class="font-mono text-slate-100">{{ snap.self.ss ?? 0 }}/{{ snap.self.maxSs ?? 0 }}</span>
              <span v-if="equippedSongCard" class="text-[11px] text-cyan-200 truncate">
                已装备: {{ equippedSongCard.name }} (耗{{ equippedSongCard.effect }}点)
              </span>
              <span v-else class="text-[11px] text-slate-500">未装备歌词卡片</span>
            </div>
            <button
              class="dts-btn !py-0.5 !px-2 text-xs text-fuchsia-200 shrink-0"
              :disabled="!equippedSongCard || (snap.self.singCd ?? 0) > 0 || (snap.self.ss ?? 0) < (equippedSongCard?.effect ?? 0)"
              @click="$emit('cmd', 'sing')"
            >
              {{ (snap.self.singCd ?? 0) > 0 ? `冷却 ${(snap.self.singCd ?? 0).toFixed(1)}s` : '歌唱' }}
            </button>
          </div>
        </div>

        <div class="font-bold text-[#cceafa]">通用基础技能（无上限，消耗 1 技能点）</div>
        <div class="space-y-2">
          <div v-for="u in universalSkills" :key="u.id" class="flex items-center justify-between p-2.5 bg-[#0e1118] border border-[#2c3342]">
            <div>
              <div class="font-bold text-slate-100">
                {{ u.name }}
                <span class="text-[#98fb98] font-mono">
                  Lv.{{ snap.self.skillLevels?.[u.id] ?? 0 }}<template v-if="u.maxLevel > 0">/{{ u.maxLevel }}</template>
                </span>
              </div>
              <div class="text-xs text-slate-400">{{ u.description }}</div>
            </div>
            <button
              class="dts-btn shrink-0"
              :disabled="(snap.self.skillPoints ?? 0) < 1"
              @click="$emit('cmd', 'upgrade_skill', { skillId: u.id })"
            >{{ u.id === 'f_heal' ? '1点 治疗' : '1点 升级' }}</button>
          </div>
        </div>

        <template v-if="currentClub">
          <div class="flex items-center justify-between gap-2 pt-1">
            <div class="font-bold text-[#cceafa]">
              社团技能树 ({{ currentClub.name }} · {{ weaponShortLabel(currentClub.primaryWeaponKey) }})
            </div>
            <span class="px-1.5 py-0.2 text-[10px] border border-emerald-500/60 bg-emerald-950/50 text-emerald-300">
              {{ clubTierLabel(currentClub.tier) }}
            </span>
          </div>
          <div
            v-if="!snap.self.weaponMatched"
            class="p-2.5 bg-rose-950/60 border border-amber-500/60 text-xs text-amber-200 leading-relaxed"
          >
            当前装备「{{ snap.self.weaponName }}」（{{ weaponKeyLabel(snap.self.weaponKey) }}）与社团「{{ currentClub.name }}」（需{{ weaponKeyLabel(currentClub.primaryWeaponKey) }}）不匹配：社团专属效果与战斗技已禁用，切换回匹配武器后恢复。
          </div>

          <div v-if="currentClub.skillTree?.length" class="space-y-2">
            <div
              v-for="sk in currentClub.skillTree"
              :key="sk.id"
              class="p-2.5 bg-[#0e1118] border space-y-1.5"
              :class="treeSkillCardClass(sk)"
            >
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <div class="font-bold flex items-center gap-1.5 flex-wrap text-amber-200">
                    <span
                      v-if="sk.slotKey"
                      class="px-1.5 py-0.2 text-[11px] font-mono bg-[#1b2436] border border-cyan-500/70 text-cyan-200"
                    >{{ sk.slotKey }}</span>
                    <span v-else class="px-1.5 py-0.2 text-[11px] bg-[#161c28] border border-[#3b4252] text-slate-300">
                      {{ sk.kind === 'switch' ? '切换' : '被动' }}
                    </span>
                    <span>{{ sk.name }}</span>
                    <span v-if="sk.maxLevel && sk.maxLevel > 0" class="text-[#98fb98] font-mono text-xs">
                      Lv.{{ snap.self.skillLevels?.[sk.id] ?? 0 }}/{{ sk.maxLevel }}
                    </span>
                    <span v-if="sk.id === 'wd_multi_mine'" class="text-xs text-lime-300 font-mono">上限 {{ snap.self.maxMines }} 枚</span>
                    <span v-if="sk.rageCost && sk.rageCost > 0" class="text-[11px] text-rose-300 font-mono">{{ sk.rageCost }} 怒</span>
                    <span v-if="sk.maxUses && sk.maxUses > 0" class="text-[11px] text-amber-300 font-mono">
                      已用 {{ snap.self.skillUses?.[sk.id] ?? 0 }}/{{ sk.maxUses }}
                    </span>
                    <span v-if="sk.id === 'c9_charge'" class="text-[11px] text-cyan-300 font-mono">
                      已充 {{ snap.self.skillUses?.[sk.id] ?? 0 }} (前2次无CD)
                    </span>
                    <span v-if="snap.self.armedSkillId === sk.id" class="px-1 py-0.2 text-[11px] bg-amber-900/90 border border-amber-400 text-amber-100">
                      已预备就绪
                    </span>
                    <span v-if="(sk.unlockLevel ?? 0) > snap.self.level" class="px-1 py-0.2 text-[11px] bg-slate-900 border border-slate-600 text-slate-400">
                      需 Lv.{{ sk.unlockLevel }}
                    </span>
                    <span v-if="isMutexLockedOut(sk)" class="px-1 py-0.2 text-[11px] bg-rose-950 border border-rose-700 text-rose-300">
                      互斥已禁用
                    </span>
                  </div>
                  <div class="text-xs text-slate-300 mt-1 leading-relaxed">{{ sk.description }}</div>
                  <div v-if="sk.prereqDesc" class="text-[11px] text-cyan-300 mt-0.5">{{ sk.prereqDesc }}</div>

                  <!-- c3_enchant elemental breakdown -->
                  <div v-if="sk.id === 'c3_enchant'" class="flex flex-wrap gap-1.5 mt-1.5 text-[11px]">
                    <span
                      v-for="ek in [{k:'u',n:'火'},{k:'i',n:'冻'},{k:'p',n:'毒'},{k:'e',n:'电'},{k:'w',n:'音'},{k:'d',n:'爆'}]"
                      :key="ek.k"
                      class="px-1.5 py-0.5 bg-[#121824] border border-[#334155] font-mono"
                      :class="(snap.self.enchantStacks?.[ek.k] ?? 0) >= 60 ? 'border-amber-400 text-amber-300' : 'text-slate-300'"
                    >{{ ek.n }}+{{ snap.self.enchantStacks?.[ek.k] ?? 0 }}%</span>
                  </div>
                </div>

                <!-- Right action button(s) -->
                <div class="flex flex-col gap-1 shrink-0 items-end">
                  <template v-if="sk.maxLevel && sk.maxLevel > 0">
                    <span v-if="(snap.self.skillLevels?.[sk.id] ?? 0) >= sk.maxLevel" class="text-xs text-[#98fb98] font-bold px-2 py-1">已满级</span>
                    <button
                      v-else
                      class="dts-btn text-xs"
                      :disabled="(snap.self.skillPoints ?? 0) < nextSkillCost(sk)"
                      @click="$emit('cmd', 'upgrade_skill', { skillId: sk.id })"
                    >{{ nextSkillCost(sk) }}点 升级</button>
                  </template>
                  <template v-else-if="sk.mutexWith">
                    <span v-if="snap.self.skillChoices?.[`lock_${sk.id}`] === '1'" class="text-xs text-[#98fb98] font-bold px-2 py-1">已选择</span>
                    <span v-else-if="isMutexLockedOut(sk)" class="text-xs text-rose-400 px-2 py-1">已禁用</span>
                    <button
                      v-else
                      class="dts-btn active text-xs"
                      @click="$emit('cmd', 'upgrade_skill', { skillId: sk.id })"
                    >选择路线</button>
                  </template>
                  <template v-else-if="sk.kind === 'battle' || sk.kind === 'active'">
                    <button
                      class="dts-btn text-xs"
                      :class="{ active: snap.self.armedSkillId === sk.id }"
                      :disabled="(sk.unlockLevel ?? 0) > snap.self.level || !snap.self.weaponMatched"
                      @click="$emit('cmd', 'use_skill', { skillId: sk.id })"
                    >
                      {{ (snap.self.skillCds?.[sk.id] ?? 0) > 0 ? `${(snap.self.skillCds?.[sk.id] ?? 0).toFixed(0)}s` : (sk.kind === 'active' ? '发动' : '预备') }}
                    </button>
                  </template>
                </div>
              </div>

              <!-- Switch controls for c1_veteran / c3_offset / c5_focus -->
              <div v-if="sk.kind === 'switch' && sk.switchChoices?.length" class="flex flex-wrap gap-1.5 pt-1 border-t border-[#222836]">
                <button
                  v-for="ch in sk.switchChoices"
                  :key="ch"
                  class="dts-btn !py-0.5 !px-2 text-xs"
                  :class="{ active: (snap.self.skillChoices?.[sk.id] || sk.switchChoices[0]) === ch }"
                  :disabled="(sk.unlockLevel ?? 0) > snap.self.level"
                  @click="$emit('cmd', 'use_skill', { skillId: sk.id, choice: ch })"
                >{{ switchChoiceLabel(sk.id, ch) }}</button>
              </div>
            </div>
          </div>

          <div class="font-bold text-slate-400 text-xs pt-2">2D 基础动作模块 (Shift 位移 / E 战术技)</div>
          <div class="space-y-1.5">
            <div
              v-for="s in [currentClub.mobility, currentClub.active].filter((x): x is NonNullable<typeof x> => Boolean(x?.id))"
              :key="s.id"
              class="flex items-center justify-between p-2 bg-[#0b0e14] border border-[#232936] text-xs"
            >
              <div class="pr-2">
                <div class="font-bold text-slate-200">{{ s.name }} <span class="text-[#98fb98] font-mono">Lv.{{ snap.self.skillLevels?.[s.id] ?? 0 }}/5</span></div>
                <div class="text-[11px] text-slate-400">{{ (s as any).description || '强化位移距离/速度与基础攻击 (+4 BaseAtt)' }}</div>
              </div>
              <button
                class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
                :disabled="(snap.self.skillPoints ?? 0) < 1 || (snap.self.skillLevels?.[s.id] ?? 0) >= 5"
                @click="$emit('cmd', 'upgrade_skill', { skillId: s.id })"
              >1点</button>
            </div>
          </div>
        </template>

        <!-- Club Selection Dropdown when ClubID == 0 (Legacy No-Club Entry) -->
        <template v-else>
          <div class="p-3 bg-[#0e141f] border border-cyan-500/50 space-y-2.5 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="font-bold text-cyan-200 text-[13px]">社团挂载选择（当前：无社团）</span>
              <span class="px-1.5 py-0.2 text-[10px] bg-slate-900 border border-slate-600 text-slate-300">
                可依据当前武器或战局需求挂载
              </span>
            </div>
            <div class="text-slate-300 leading-relaxed">
              进场默认不锁定社团；请从下方下拉菜单中选择要挂载的社团并确认。基础社团挂载后即可获得对应系别熟练度加成并解锁专属技能树与动作模块（留有上级/特殊社团扩展位）。
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <select
                v-model.number="pendingClubId"
                class="flex-1 min-w-[220px] bg-[#090d14] border border-cyan-600/70 px-2.5 py-1.5 text-xs text-slate-100 outline-none focus:border-[#98fb98]"
              >
                <option :value="0">-- 请选择要挂载的社团（无社团）--</option>
                <optgroup label="基础社团（六系武器专精）">
                  <option v-for="c in selectableBaseClubs" :key="'base-club-' + c.id" :value="c.id">
                    [{{ weaponShortLabel(c.primaryWeaponKey) }}] {{ c.name }}{{ isSuggestedClub(c) ? ' ★契合当前主手' : '' }}
                  </option>
                </optgroup>
                <optgroup label="上级 / 特殊社团">
                  <option
                    v-for="c in selectableSpecialClubs"
                    :key="'sp-club-' + c.id"
                    :value="c.id"
                  >
                    [{{ clubTierLabel(c.tier) }}] {{ c.name }}
                  </option>
                  <option v-if="selectableSpecialClubs.length === 0" disabled value="-1">
                    上级 / 特殊社团（预留扩展槽 · 局内特定条件或道具解锁）
                  </option>
                </optgroup>
              </select>

              <button
                type="button"
                class="dts-btn active shrink-0 px-3 py-1.5"
                :disabled="pendingClubId <= 0 || !pendingPreviewClub"
                @click="confirmSelectClub"
              >
                确认挂载社团
              </button>
            </div>

            <!-- Selected Dropdown Club Preview -->
            <div v-if="pendingPreviewClub" class="p-2.5 bg-[#0b0e15] border border-[#2c364a] space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <div class="font-bold text-[#98fb98]">
                  {{ pendingPreviewClub.name }}
                  <span class="text-amber-300 font-normal ml-1">({{ weaponShortLabel(pendingPreviewClub.primaryWeaponKey) }}系 · 克制 {{ pendingPreviewClub.countersTarget }})</span>
                </div>
                <span v-if="isSuggestedClub(pendingPreviewClub)" class="px-1.5 py-0.2 text-[10px] bg-emerald-950 border border-emerald-400 text-emerald-200">
                  与主手「{{ snap.self.weaponName }}」契合
                </span>
              </div>
              <div v-if="pendingPreviewClub.summary" class="text-slate-200">
                {{ pendingPreviewClub.summary }}
              </div>
              <div class="text-[11px] text-slate-300">
                动作模块：Shift {{ pendingPreviewClub.mobility.name }}
                <template v-if="pendingPreviewClub.active?.id"> / E {{ pendingPreviewClub.active.name }}</template>
                <template v-if="pendingPreviewClub.primaryWeaponKey === 'WD'"> / 右键 起爆</template>
                ｜ 被动：{{ pendingPreviewClub.passive.name }}
              </div>
              <div v-if="pendingPreviewClub.skillTree?.length" class="flex flex-wrap gap-1 pt-1 border-t border-[#1e2636]">
                <span
                  v-for="psk in pendingPreviewClub.skillTree"
                  :key="'prev-' + psk.id"
                  class="px-1.5 py-0.5 text-[10px] bg-[#131926] border border-[#2c3548] text-slate-300"
                  :title="psk.description"
                >
                  <b v-if="psk.slotKey" class="text-cyan-300 mr-0.5">[{{ psk.slotKey }}]</b>{{ psk.name }}<template v-if="psk.unlockLevel">(Lv{{ psk.unlockLevel }})</template>
                </span>
              </div>
            </div>
          </div>
        </template>
      </template>

      <!-- 5. 商店 (0.6s 读条购买) -->
      <template v-else-if="activeTab === 'shop'">
        <div class="p-2.5 border text-xs rounded-xs" :class="snap.self.inShopMap ? 'bg-[#12221a] border-[#98fb98]/50 text-[#98fb98]' : 'bg-rose-950/40 border-rose-700/60 text-rose-300'">
          {{ snap.self.inShopMap ? `当前区域已接入常磐补给商店｜持有金钱 ￥${snap.self.money ?? 0}（每次交易耗时 0.6s 短读条）` : '当前地图无商店！请先通过「区域传送」前往无月之影或带有商店标记的区域。' }}
        </div>
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="cat in shop?.categories ?? []"
            :key="cat.kind"
            class="dts-btn !py-1 !px-2 text-xs"
            :class="{ active: shopCat === cat.kind }"
            @click="shopCat = cat.kind"
          >{{ cat.name }}</button>
        </div>
        <div class="space-y-1.5">
          <div
            v-for="entry in filteredShopItems"
            :key="entry.origIdx"
            class="flex items-center justify-between p-2.5 bg-[#0e1118] border border-[#2c3342]"
          >
            <div class="min-w-0">
              <div class="font-bold text-slate-100 flex items-center gap-1.5 flex-wrap">
                <span class="text-xs px-1 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98] font-normal">{{ itemKindLabel(entry.it.item.kind) }}</span>
                <span>{{ entry.it.item.name }}</span>
                <span class="text-slate-300 font-normal text-xs font-mono">效{{ entry.it.item.effect }}/耐{{ formatDurability(entry.it.item.stack, entry.it.item.kind) }}</span>
                <span
                  v-for="fl in formatItemFlags(entry.it.item.flags)"
                  :key="'sf-' + fl.code"
                  class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200 font-normal"
                >{{ fl.label }}</span>
              </div>
              <div class="text-xs text-amber-300 font-mono">
                单价: ￥{{ entry.it.price }}
                <template v-if="shopQtyFor(entry.origIdx, entry.it.item) > 1">
                  ｜合计: <b class="text-amber-200">￥{{ entry.it.price * shopQtyFor(entry.origIdx, entry.it.item) }}</b>
                </template>
              </div>
            </div>
            <div class="flex items-center gap-1.5 shrink-0">
              <input
                type="number"
                min="1"
                :max="maxShopQtyFor(entry.it.item)"
                step="1"
                inputmode="numeric"
                class="w-14 bg-[#0b0e14] border border-[#3b4252] focus:border-[#98fb98] px-1.5 py-1 text-xs font-mono text-center text-slate-100 outline-none"
                :value="shopQtyInput[entry.origIdx] ?? '1'"
                title="购买数量（默认 1，可自定义输入）"
                @click.stop
                @input="onShopQtyInput(entry.origIdx, ($event.target as HTMLInputElement).value, entry.it.item)"
                @blur="normalizeShopQty(entry.origIdx, entry.it.item)"
                @keydown.enter.prevent="submitShopBuy(entry.origIdx, entry.it.item)"
              />
              <button
                class="dts-btn shrink-0"
                :disabled="!snap.self.inShopMap || (snap.self.money ?? 0) < entry.it.price * shopQtyFor(entry.origIdx, entry.it.item)"
                @click="submitShopBuy(entry.origIdx, entry.it.item)"
              >购买</button>
            </div>
          </div>
        </div>
      </template>

      <!-- 6. 附近 (PUBG 风格：同时列出 2.6m 内所有宝箱、已开启箱内物资、地面物品与尸体) -->
      <template v-else-if="activeTab === 'nearby'">
        <div class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342]">
          已列出周围 <b>2.6m</b> 内的全部补给箱、地面物品与尸体。打开宝箱后物资保留在箱内不落地，点击即可收入空槽，或按住每行最左侧 <b>⋮⋮</b> 拖至左侧 [2~7] 背包槽替换（武器可拖入 [1]）。
        </div>

        <!-- Nearby Unopened Chests -->
        <div v-if="nearbyUnopenedChests.length" class="space-y-1.5">
          <div class="font-bold text-amber-300 text-xs">附近未开启宝箱 ({{ nearbyUnopenedChests.length }})</div>
          <div
            v-for="nc in nearbyUnopenedChests"
            :key="'nch-' + nc.chest.id"
            class="flex items-center justify-between p-2.5 border"
            :class="(nc.chest.tier || 'large') === 'large' ? 'bg-[#1b170c] border-amber-400/75' : 'bg-[#0e1b1f] border-cyan-400/65'"
          >
            <div>
              <div class="font-bold" :class="(nc.chest.tier || 'large') === 'large' ? 'text-amber-200' : 'text-cyan-200'">
                {{ (nc.chest.tier || 'large') === 'large' ? '稀有补给宝箱' : '小型补给箱' }} #{{ nc.chest.id }}
                <span class="text-xs font-mono ml-1 text-slate-300">({{ nc.chest.itemCount ?? 0 }}件)</span>
              </div>
              <div class="text-[11px] text-slate-400 font-mono">距离 {{ nc.dist.toFixed(1) }}m</div>
            </div>
            <button class="dts-btn active" @click="$emit('cmd', 'interact')">
              {{ (nc.chest.tier || 'large') === 'large' ? '开启宝箱 (-10体力)' : '开启补给箱 (免费)' }}
            </button>
          </div>
        </div>

        <!-- Nearby Opened Non-Empty Chests (Direct Container Loot) -->
        <div v-if="nearbyOpenedChests.length" class="space-y-2">
          <div class="font-bold text-[#98fb98] text-xs">正在搜索的宝箱 ({{ nearbyOpenedChests.length }})</div>
          <div
            v-for="oc in nearbyOpenedChests"
            :key="'och-' + oc.chest.id"
            class="p-2.5 bg-[#0e1518] border border-[#3d6356] space-y-1.5"
          >
            <div class="flex items-center justify-between text-xs border-b border-[#25353a] pb-1.5">
              <span class="font-bold" :class="(oc.chest.tier || 'large') === 'large' ? 'text-amber-200' : 'text-cyan-200'">
                {{ (oc.chest.tier || 'large') === 'large' ? '稀有补给宝箱' : '小型补给箱' }} #{{ oc.chest.id }} · 剩余 {{ oc.chest.items?.length ?? oc.chest.itemCount ?? 0 }} 格
              </span>
              <span class="text-[11px] text-slate-400 font-mono">距离 {{ oc.dist.toFixed(1) }}m</span>
            </div>
            <div class="space-y-1">
              <div
                v-for="ci in oc.chest.items ?? []"
                :key="'ochi-' + oc.chest.id + '-' + ci.slot"
                class="flex items-stretch bg-[#111720] border border-[#2c3846]"
              >
                <div
                  class="w-7 flex items-center justify-center border-r border-[#2c3846] bg-[#16202a] text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 hover:bg-[#22313f]"
                  title="按住拖至左侧 [2~7] 背包槽或 [1] 主武器"
                  @pointerdown="onDragChestItem($event, oc.chest.id, ci)"
                >⋮⋮</div>
                <div class="flex-1 flex items-center justify-between gap-2 px-2.5 py-1.5 min-w-0 text-xs">
                  <div class="min-w-0 flex items-center gap-1.5 flex-wrap">
                    <span class="px-1 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98]">{{ itemKindLabel(ci.kind) }}</span>
                    <span class="font-bold text-slate-100">{{ ci.name }}</span>
                    <span class="text-slate-300 font-mono">效{{ ci.effect }}/耐{{ formatDurability(ci.stack, ci.kind) }}</span>
                    <span
                      v-for="fl in formatItemFlags(ci.flags)"
                      :key="'chf-' + fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                    >{{ fl.label }}</span>
                  </div>
                  <button
                    class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
                    @click="$emit('cmd', 'loot_chest', { chestId: oc.chest.id, itemIdx: ci.slot, targetSlot: 0 })"
                  >拿取</button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Nearby Ground Items -->
        <div class="space-y-1.5">
          <div class="font-bold text-[#98fb98] text-xs flex items-center justify-between">
            <span>附近地面物品 ({{ nearbyGroundItems.length }})</span>
            <span v-if="nearbyGroundItems.length" class="text-[11px] text-slate-400 font-normal">拖动 ⋮⋮ 可精准替换槽位</span>
          </div>
          <table v-if="nearbyGroundItems.length" class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 w-7 py-1">拖</th>
                <th class="b1 w-16 py-1">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-11 py-1">效/耐</th>
                <th class="b1 w-12 py-1">距离</th>
                <th class="b1 w-16 py-1">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="ng in nearbyGroundItems" :key="'ngi-' + ng.item.id">
                <td
                  class="b2 p-0 w-7 text-center select-none cursor-grab active:cursor-grabbing text-amber-300 hover:bg-[#2a2210]"
                  title="按住拖至左侧快捷栏 [2~7] 或背包槽位"
                  @pointerdown="onDragGround($event, ng.item)"
                >⋮⋮</td>
                <td class="b2 py-1 px-1 whitespace-nowrap">{{ itemKindLabel(ng.item.kind) }}</td>
                <td class="b3 py-1 px-2 text-left">
                  <div class="flex items-center gap-1 flex-wrap">
                    <span class="font-bold text-slate-100">{{ ng.item.name }}</span>
                    <span
                      v-for="fl in formatItemFlags(ng.item.flags)"
                      :key="'ngf-' + fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                    >{{ fl.label }}</span>
                  </div>
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-amber-200 whitespace-nowrap">
                  {{ ng.item.effect }}/{{ formatDurability(ng.item.stack, ng.item.kind) }}
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-slate-300">{{ ng.dist.toFixed(1) }}m</td>
                <td class="b3 py-1 px-1 text-center">
                  <button
                    class="dts-btn !py-0.5 !px-2 text-xs"
                    @click="$emit('cmd', 'pickup_item', { itemId: ng.item.id, targetSlot: 0 })"
                  >拾取</button>
                </td>
              </tr>
            </tbody>
          </table>
          <div v-else class="text-slate-500 p-2.5 text-center border border-[#2c3342] bg-[#0c0f15] text-xs">
            周围 2.5m 内暂无地面散落物品
          </div>
        </div>

        <!-- ALL Nearby Corpses (overlapping corpses all visible simultaneously) -->
        <div class="space-y-2.5">
          <div class="font-bold text-rose-300 text-xs">附近全部尸体 ({{ nearbyCorpses.length }})</div>
          <div
            v-for="nc in nearbyCorpses"
            :key="'ncp-' + nc.corpse.id"
            class="p-3 bg-[#0e121a] border border-amber-400/55 space-y-2.5"
          >
            <div class="flex items-center gap-3 border-b border-[#2c3342] pb-2">
              <img
                :src="`/img/${nc.corpse.avatar}`"
                alt="corpse"
                class="w-12 h-12 object-cover border border-[#606c82] grayscale shrink-0"
              />
              <div class="flex-1 min-w-0">
                <div class="font-bold text-sm text-rose-300 truncate">{{ nc.corpse.name }} 的尸体</div>
                <div class="text-xs text-slate-400 font-mono">
                  距离 {{ nc.dist.toFixed(1) }}m · 保留 {{ nc.corpse.ttl.toFixed(0) }}s
                </div>
              </div>
              <button
                v-if="nc.corpse.money > 0"
                class="dts-btn active !py-1 !px-2.5 text-xs shrink-0"
                @click="$emit('cmd', 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: -1, targetSlot: 0 })"
              >
                搜刮 ￥{{ nc.corpse.money }} (0.8s)
              </button>
            </div>

            <div class="space-y-1">
              <div
                v-for="ci in nc.corpse.items"
                :key="'nci-' + nc.corpse.id + '-' + ci.slot"
                class="flex items-stretch bg-[#11151f] border border-[#2c3342]"
              >
                <div
                  class="w-7 flex items-center justify-center border-r border-[#2c3342] bg-[#161b27] text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 hover:bg-[#232b3d]"
                  title="按住拖至 [2~7] 指定槽位（0.8s 摸取并替换）"
                  @pointerdown="onDragCorpseItem($event, nc.corpse.id, ci)"
                >⋮⋮</div>
                <div class="flex-1 flex items-center justify-between gap-2 px-2.5 py-1.5 min-w-0">
                  <div class="min-w-0 flex items-center gap-1.5 flex-wrap">
                    <span class="text-xs px-1 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98]">{{ itemKindLabel(ci.kind) }}</span>
                    <span class="font-bold text-slate-100">{{ ci.name }}</span>
                    <span class="text-xs text-slate-300 font-mono">效{{ ci.effect }}/耐{{ formatDurability(ci.stack, ci.kind) }}</span>
                    <span
                      v-for="fl in formatItemFlags(ci.flags)"
                      :key="'cf-' + fl.code"
                      class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                    >{{ fl.label }}</span>
                  </div>
                  <button
                    class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
                    @click="$emit('cmd', 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: ci.slot, targetSlot: 0 })"
                  >
                    摸取 (0.8s)
                  </button>
                </div>
              </div>
              <div v-if="!nc.corpse.items?.length" class="text-slate-500 text-xs">遗物已全部搜空</div>
            </div>
          </div>
          <div v-if="!nearbyCorpses.length" class="text-slate-500 p-3 text-center border border-[#2c3342] bg-[#0c0f15] text-xs">
            当前 2.5m 范围内没有尸体
          </div>
        </div>
      </template>
      <!-- 7. 队伍 -->
      <template v-else-if="activeTab === 'team'">
        <div class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342]">
          组队后同队成员免疫彼此伤害（含近战/弹道/爆破），可在同图无视战争迷雾互见并在雷达标注位置。<b>2禁+（连斗）</b>后禁止新建或加入队伍。
        </div>

        <template v-if="snap.self.teamId">
          <div class="flex items-center justify-between p-3 bg-[#102029] border border-cyan-500/60">
            <div>
              <div class="text-xs text-cyan-300">当前所属队伍</div>
              <div class="text-base font-bold text-white">「{{ snap.self.teamId }}」</div>
            </div>
            <button class="dts-btn text-rose-300" @click="$emit('cmd', 'team_leave')">退出队伍</button>
          </div>

          <div class="space-y-2">
            <div class="font-bold text-[#cceafa]">队友状态 ({{ snap.teammates?.length ?? 0 }} 名队友在线)</div>
            <div
              v-for="tm in snap.teammates ?? []"
              :key="tm.id"
              class="flex items-center gap-3 p-2.5 bg-[#0e121a] border border-[#2c3342]"
            >
              <img :src="`/img/${tm.avatar}`" alt="mate" class="w-12 h-12 object-cover border border-cyan-500/50 shrink-0" />
              <div class="flex-1 min-w-0">
                <div class="flex justify-between items-center text-sm">
                  <span class="font-bold text-cyan-200 truncate">{{ tm.name }} <span class="text-xs text-slate-400">[{{ weaponShortLabel(tm.weaponKey) }}]</span></span>
                  <span class="text-xs text-amber-300 shrink-0">{{ tm.mapName }}</span>
                </div>
                <div class="w-full h-2 bg-[#080a0f] border border-[#3b4252] mt-1.5">
                  <div class="h-full bg-cyan-400" :style="{ width: `${Math.max(0, Math.min(100, (tm.hp / Math.max(1, tm.maxHp)) * 100))}%` }"></div>
                </div>
                <div class="text-xs text-slate-400 mt-1 font-mono">HP {{ tm.hp }}/{{ tm.maxHp }} · ({{ tm.x.toFixed(1) }}, {{ tm.y.toFixed(1) }})</div>
              </div>
            </div>
            <div v-if="!snap.teammates?.length" class="text-slate-500 p-3 text-center border border-[#2c3342] bg-[#0c0f15]">
              暂无其他队友在场，可在公频告知队伍名与密码邀请加入。
            </div>
          </div>
        </template>

        <template v-else>
          <div v-if="snap.matchPhase === 'combo' || snap.matchPhase === 'ended'" class="p-2.5 bg-rose-950/60 border border-rose-500/60 text-xs text-rose-200">
            当前已进入连斗/终局阶段，禁止创建或加入队伍。
          </div>
          <div class="grid grid-cols-1 gap-3">
            <div class="p-3 bg-[#0e121a] border border-[#2c3342] space-y-2">
              <div class="font-bold text-[#98fb98]">创建队伍（消耗 50 体力）</div>
              <div class="grid grid-cols-2 gap-2">
                <input v-model="teamCreateName" type="text" maxlength="20" placeholder="队伍名称" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-[#98fb98]" />
                <input v-model="teamCreatePass" type="text" maxlength="20" placeholder="队伍密码" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-[#98fb98]" />
              </div>
              <button
                class="dts-btn active w-full"
                :disabled="snap.matchPhase === 'combo' || snap.matchPhase === 'ended'"
                @click="submitCreateTeam"
              >创建队伍</button>
            </div>

            <div class="p-3 bg-[#0e121a] border border-[#2c3342] space-y-2">
              <div class="font-bold text-cyan-300">加入队伍（消耗 20 体力）</div>
              <div class="grid grid-cols-2 gap-2">
                <input v-model="teamJoinName" type="text" maxlength="20" placeholder="目标队伍名" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-cyan-400" />
                <input v-model="teamJoinPass" type="text" maxlength="20" placeholder="验证密码" class="bg-[#080a0f] border border-[#3b4252] px-2.5 py-1.5 text-sm text-slate-100 outline-none focus:border-cyan-400" />
              </div>
              <button
                class="dts-btn w-full"
                :disabled="snap.matchPhase === 'combo' || snap.matchPhase === 'ended'"
                @click="submitJoinTeam"
              >加入队伍</button>
            </div>
          </div>
        </template>
      </template>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import {
  getClubsCatalog,
  getRecipesCatalog,
  getShopsCatalog,
  getSpecialCraftCatalog,
} from '../game/configCache';
import {
  evaluateBagSelection,
  extractStar,
  getWepChangeInfo,
  processMixName,
  scanReadySpecialMixGroups,
  type MixCandidateView,
} from '../game/crafting';
import { canMergeItemsPreview, dragState, startDragImmediate, torusDist, type DragSource, type DropTarget } from '../game/dragDrop';
import { itemIconUrl } from '../game/assets';
import { formatDurability, formatItemFlags, itemKindLabel, weaponKeyLabel, weaponShortLabel } from '../game/itemMeta';
import { isNeoUi } from '../game/uiTheme';
import ChessboardMap from './ChessboardMap.vue';
import ConsoleSubPanel from './ConsoleSubPanel.vue';
import TacticalBodySilhouette from './neo/TacticalBodySilhouette.vue';
import UiIcon from './neo/UiIcon.vue';
import type { BagItemView, ChestView, ClubInfoSummary, CorpseView, EquipSlotView, GroundItemView, MapListEntry, RecipeDef, ShopCatalog, SpecialCraftCatalog, WorldSnapshot } from '../game/types';

export type MenuTabId = 'equip' | 'craft' | 'teleport' | 'skills' | 'shop' | 'nearby' | 'team';

const props = withDefaults(
  defineProps<{
    open: boolean;
    activeTab: MenuTabId;
    snap: WorldSnapshot;
    clubs: ClubInfoSummary[];
    onDragCommit: (src: DragSource, target: DropTarget) => void;
    mode?: 'drawer' | 'docked';
  }>(),
  {
    mode: 'drawer',
  },
);

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'cycle-tab'): void;
  (e: 'open-teleport-modal', ev?: Event): void;
  (e: 'collapse-dock'): void;
  (e: 'update:activeTab', tab: MenuTabId): void;
  (e: 'cmd', type: string, payload?: unknown): void;
  (e: 'use-slot', slot: number): void;
}>();

const tabs: Array<{ id: MenuTabId; label: string }> = [
  { id: 'equip', label: '装备状态' },
  { id: 'craft', label: '自动合成' },
  { id: 'teleport', label: '区域传送' },
  { id: 'skills', label: '技能树' },
  { id: 'shop', label: '商店' },
  { id: 'nearby', label: '附近' },
  { id: 'team', label: '队伍' },
];

const dockedTabs: Array<{ id: MenuTabId; label: string }> = [
  { id: 'equip', label: '装备' },
  { id: 'craft', label: '合成' },
  { id: 'teleport', label: '传送' },
  { id: 'skills', label: '技能' },
  { id: 'shop', label: '商店' },
  { id: 'team', label: '队伍' },
];

const visibleTabs = computed(() => (props.mode === 'docked' ? dockedTabs : tabs));
const currentMapIsShop = computed(() => Boolean(props.snap.maps?.find((m) => m.id === props.snap.mapId)?.isShop));

const teleportViewMode = ref<'board' | 'list'>('board');
const mapFilter = ref<'all' | 'open' | 'shop' | 'next' | 'restricted'>('all');
const mapFilterTabs: Array<{ id: 'all' | 'open' | 'shop' | 'next' | 'restricted'; label: string }> = [
  { id: 'all', label: '全部' },
  { id: 'open', label: '开放中' },
  { id: 'shop', label: '商店' },
  { id: 'next', label: '即将禁区' },
  { id: 'restricted', label: '已禁区' },
];
const filteredTeleportMaps = computed(() => {
  const list = props.snap.maps ?? [];
  switch (mapFilter.value) {
    case 'open': return list.filter((m) => !m.restricted);
    case 'shop': return list.filter((m) => m.isShop);
    case 'next': return list.filter((m) => m.nextRestricted);
    case 'restricted': return list.filter((m) => m.restricted);
    default: return list;
  }
});

function onTeleportMapSelect(m: MapListEntry): void {
  if (m.id === props.snap.mapId) return;
  if (m.restricted && !props.snap.self.hacked) return;
  emit('cmd', 'teleport', { mapId: m.id });
}

const recipes = ref<RecipeDef[]>([]);
const specialCraft = ref<SpecialCraftCatalog | null>(null);
const selectedMixSlots = ref<number[]>([]);
const shop = ref<ShopCatalog | null>(null);
const universalSkills = ref<Array<{ id: string; name: string; description: string; maxLevel: number }>>([]);
const craftQuery = ref('');
const shopCat = ref(1);
const teamCreateName = ref('');
const teamCreatePass = ref('');
const teamJoinName = ref('');
const teamJoinPass = ref('');
const pendingClubId = ref<number>(0);

function submitCreateTeam(): void {
  if (!teamCreateName.value.trim() || !teamCreatePass.value.trim()) return;
  emit('cmd', 'team_create', { name: teamCreateName.value.trim(), password: teamCreatePass.value.trim() });
}

function submitJoinTeam(): void {
  if (!teamJoinName.value.trim() || !teamJoinPass.value.trim()) return;
  emit('cmd', 'team_join', { name: teamJoinName.value.trim(), password: teamJoinPass.value.trim() });
}

onMounted(async () => {
  try {
    const [rJson, scRes, sJson, cJson] = await Promise.all([
      getRecipesCatalog(),
      getSpecialCraftCatalog(),
      getShopsCatalog(),
      getClubsCatalog(),
    ]);
    recipes.value = rJson?.recipes ?? [];
    if (scRes) {
      specialCraft.value = scRes;
    }
    if (sJson) {
      shop.value = sJson;
      if (shop.value?.categories?.length) {
        shopCat.value = shop.value.categories[0].kind;
      }
    }
    universalSkills.value = cJson?.universalSkills ?? [];
  } catch {
    // Graceful silent fallback if offline
  }
});

const nearbyUnopenedChests = computed<Array<{ chest: ChestView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ chest: ChestView; dist: number }> = [];
  for (const c of props.snap.chests ?? []) {
    if (c.opened) continue;
    const d = torusDist(sx, sy, c.x, c.y);
    if (d <= 2.65) out.push({ chest: c, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.chest.id - b.chest.id);
  return out;
});

const nearbyOpenedChests = computed<Array<{ chest: ChestView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ chest: ChestView; dist: number }> = [];
  for (const c of props.snap.chests ?? []) {
    if (!c.opened || !(c.items && c.items.length > 0)) continue;
    const d = torusDist(sx, sy, c.x, c.y);
    if (d <= 2.65) out.push({ chest: c, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.chest.id - b.chest.id);
  return out;
});

const nearbyGroundItems = computed<Array<{ item: GroundItemView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ item: GroundItemView; dist: number }> = [];
  for (const gi of props.snap.items ?? []) {
    const d = torusDist(sx, sy, gi.x, gi.y);
    if (d <= 2.55) out.push({ item: gi, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.item.id - b.item.id);
  return out;
});

const nearbyCorpses = computed<Array<{ corpse: CorpseView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ corpse: CorpseView; dist: number }> = [];
  for (const cp of props.snap.corpses ?? []) {
    const d = torusDist(sx, sy, cp.x, cp.y);
    if (d <= 2.55) out.push({ corpse: cp, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.corpse.id - b.corpse.id);
  return out;
});

const nearbyCount = computed(() =>
  nearbyUnopenedChests.value.length +
  nearbyOpenedChests.value.reduce((acc, c) => acc + (c.chest.items?.length ?? 0), 0) +
  nearbyGroundItems.value.length +
  nearbyCorpses.value.length,
);

const equippedWeaponSlot = computed(() => props.snap.self.equipment?.find((e) => e.slot === 'weapon') ?? null);

const weaponRowHighlightClass = computed(() => {
  if (dragState.active && dragState.target.kind === 'weapon' && dragState.source) {
    if (dragState.source.sourceKind === 'weapon') return 'bg-[#091414]/65';
    const k = dragState.source.item.kind;
    if (k.startsWith('W') || k.startsWith('GB')) {
      return 'outline-2 outline-[#98fb98] bg-emerald-950/35';
    }
    return 'outline-2 outline-rose-500 bg-rose-950/35';
  }
  return 'bg-[#091414]/65';
});

function bagRowHighlightClass(slotNum: number): string {
  if (!dragState.active || dragState.target.kind !== 'bag' || dragState.target.slot !== slotNum) {
    return '';
  }
  const dst = bagItemAt(slotNum);
  if (!dst) {
    return 'outline-2 outline-[#98fb98] bg-emerald-950/30';
  }
  if (dragState.source?.sourceKind === 'weapon') {
    if (dst.kind.startsWith('W')) {
      return canMergeItemsPreview(dst, dragState.source.item, false).canMerge
        ? 'outline-2 outline-[#98fb98] bg-emerald-950/35'
        : 'outline-2 outline-cyan-400 bg-cyan-950/35';
    }
    return 'outline-2 outline-rose-500 bg-rose-950/35';
  }
  if (dragState.source) {
    const m = canMergeItemsPreview(dst, dragState.source.item, true);
    if (m.canMerge) {
      return m.willTurnPoison
        ? 'outline-2 outline-rose-400 bg-rose-950/35'
        : 'outline-2 outline-[#98fb98] bg-emerald-950/35';
    }
  }
  return 'outline-2 outline-amber-400 bg-amber-950/30';
}

function onDragWeaponRow(ev: PointerEvent): void {
  const s = props.snap.self;
  if (!s.weaponKey || s.weaponKey === 'WN') return;
  const eq = equippedWeaponSlot.value;
  const preview = eq && eq.name
    ? {
        templateId: eq.templateId,
        itemId: eq.itemId,
        originName: eq.originName,
        enhanceLv: eq.enhanceLv,
        behaviorId: eq.behaviorId,
        name: eq.name,
        kind: eq.kind,
        effect: eq.effect,
        stack: eq.stack,
        flags: eq.flags,
        isEquipment: true,
      }
    : {
        name: s.weaponName,
        kind: s.weaponKey,
        effect: s.weaponEffect ?? 0,
        stack: s.weaponStack ?? -1,
        flags: s.weaponFlags,
        isEquipment: true,
      };
  startDragImmediate(ev, { sourceKind: 'weapon', fromSlot: 1, item: preview }, props.onDragCommit);
}

function onDragBagRow(ev: PointerEvent, slotNum: number, item: BagItemView): void {
  startDragImmediate(ev, { sourceKind: 'bag', fromSlot: slotNum, item: { ...item } }, props.onDragCommit);
}

function onDragGround(ev: PointerEvent, gi: GroundItemView): void {
  startDragImmediate(
    ev,
    {
      sourceKind: 'ground',
      itemId: gi.id,
      item: {
        templateId: gi.templateId,
        itemId: gi.itemId,
        originName: gi.originName,
        enhanceLv: gi.enhanceLv,
        behaviorId: gi.behaviorId,
        name: gi.name,
        kind: gi.kind,
        effect: gi.effect,
        stack: gi.stack,
        flags: gi.flags,
        isEquipment: gi.kind.startsWith('W') || gi.kind.startsWith('D') || gi.kind.startsWith('A') || gi.kind.startsWith('ss'),
        isAmmo: gi.kind.startsWith('GB') || gi.kind === 'GA',
      },
    },
    props.onDragCommit,
  );
}

function onDragCorpseItem(ev: PointerEvent, corpseId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    {
      sourceKind: 'corpse',
      corpseId,
      corpseItemIdx: ci.slot,
      item: { ...ci },
    },
    props.onDragCommit,
  );
}

function onDragChestItem(ev: PointerEvent, chestId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    {
      sourceKind: 'chest',
      chestId,
      chestItemIdx: ci.slot,
      item: { ...ci },
    },
    props.onDragCommit,
  );
}

const bagProcNames = computed(() => new Set((props.snap.inventory ?? []).map((x) => processMixName(x.name))));

const bagMixItems = computed(() => (props.snap.inventory ?? []).filter((x) => x.name.trim() !== '' && x.stack !== 0));

const effectiveMixSlots = computed(() =>
  selectedMixSlots.value.filter((slotNum) => bagMixItems.value.some((it) => it.slot === slotNum)),
);

const selectedMixItems = computed(() =>
  effectiveMixSlots.value
    .map((slotNum) => bagItemAt(slotNum))
    .filter((it): it is BagItemView => Boolean(it)),
);

const selectedMixCandidates = computed(() =>
  evaluateBagSelection(selectedMixItems.value, recipes.value, specialCraft.value),
);

const readySpecialGroups = computed(() => {
  const groups = scanReadySpecialMixGroups(props.snap.inventory ?? [], recipes.value, specialCraft.value);
  const q = craftQuery.value.trim().toLowerCase();
  if (!q) return groups;
  return groups.filter(
    (g) =>
      g.materialNames.some((nm) => nm.toLowerCase().includes(q)) ||
      g.candidates.some((c) => c.result.name.toLowerCase().includes(q)),
  );
});

const filteredSynchroList = computed(() => {
  const list = specialCraft.value?.synchro ?? [];
  const q = craftQuery.value.trim().toLowerCase();
  if (!q) return list;
  return list.filter((s) => s.result.name.toLowerCase().includes(q) || (s.reqTuner ?? '').toLowerCase().includes(q));
});

const filteredOverlayList = computed(() => {
  const list = specialCraft.value?.overlay ?? [];
  const q = craftQuery.value.trim().toLowerCase();
  if (!q) return list;
  return list.filter((o) => o.result.name.toLowerCase().includes(q));
});

function toggleMixSlot(slotNum: number): void {
  const cur = new Set(effectiveMixSlots.value);
  if (cur.has(slotNum)) cur.delete(slotNum);
  else cur.add(slotNum);
  selectedMixSlots.value = [...cur].sort((a, b) => a - b);
}

function executeSelectedMix(cand: MixCandidateView): void {
  emit('cmd', 'craft_mix', {
    bagSlots: [...effectiveMixSlots.value],
    mixType: cand.type,
    resultTemplateId: cand.result.templateId || '',
  });
  selectedMixSlots.value = [];
}

function executeGroupMix(bagSlots: number[], cand: MixCandidateView): void {
  emit('cmd', 'craft_mix', {
    bagSlots,
    mixType: cand.type,
    resultTemplateId: cand.result.templateId || '',
  });
}

function isIrreversibleSwap(item: Pick<BagItemView | EquipSlotView, 'templateId' | 'name' | 'originName'> | undefined): boolean {
  const wc = getWepChangeInfo(item, specialCraft.value);
  return Boolean(wc && !wc.reversible);
}

function wepSwapTitle(item: Pick<BagItemView | EquipSlotView, 'templateId' | 'name' | 'originName'> | undefined): string {
  const wc = getWepChangeInfo(item, specialCraft.value);
  if (!wc) return '切换多重武器形态';
  return wc.reversible
    ? `切换为「${wc.result.name}」（可循环切换）`
    : `不可逆素材化：转为「${wc.result.name}」（不可逆转回原卡）`;
}

const categorizedRecipes = computed(() => {
  const counts = new Map<string, number>();
  for (const it of props.snap.inventory ?? []) {
    const nm = processMixName(it.name);
    if (!nm) continue;
    counts.set(nm, (counts.get(nm) ?? 0) + 1);
  }
  const q = craftQuery.value.trim().toLowerCase();
  const ready: Array<{ idx: number; rec: RecipeDef }> = [];
  const partial: Array<{ idx: number; rec: RecipeDef }> = [];

  for (let i = 0; i < recipes.value.length; i++) {
    const rec = recipes.value[i];
    if (q && !rec.result.name.toLowerCase().includes(q) && !rec.stuff.some((s) => s.toLowerCase().includes(q))) {
      continue;
    }
    const rem = new Map(counts);
    let matched = 0;
    for (const rawS of rec.stuff) {
      const s = processMixName(rawS);
      const cur = rem.get(s) ?? 0;
      if (cur > 0) {
        rem.set(s, cur - 1);
        matched++;
      }
    }
    if (matched === rec.stuff.length) {
      ready.push({ idx: i, rec });
    } else if (matched > 0) {
      partial.push({ idx: i, rec });
    }
  }
  return { ready, partial };
});

const readyRecipes = computed(() => categorizedRecipes.value.ready);
const partialRecipes = computed(() => categorizedRecipes.value.partial);

const currentClub = computed(() => props.clubs.find((c) => c.id === props.snap.self.clubId) ?? null);

const selectableBaseClubs = computed(() =>
  props.clubs.filter((c) => (c.tier === undefined || c.tier === '' || c.tier === 'base') && c.selectable !== false),
);

const selectableSpecialClubs = computed(() =>
  props.clubs.filter((c) => (c.tier === 'advanced' || c.tier === 'special') && c.selectable === true),
);

const pendingPreviewClub = computed(() =>
  props.clubs.find((c) => c.id === pendingClubId.value) ?? null,
);

function isSuggestedClub(c: ClubInfoSummary): boolean {
  const wk = props.snap.self.weaponKey || '';
  if (!wk || !c.primaryWeaponKey) return false;
  if (wk === c.primaryWeaponKey) return true;
  if (c.primaryWeaponKey === 'WP' && wk === 'WN') return true;
  if (c.primaryWeaponKey === 'WC' && wk === 'WB') return true;
  if (c.primaryWeaponKey === 'WG' && wk === 'WJ') return true;
  return false;
}

function clubTierLabel(tier?: string): string {
  switch (tier) {
    case 'advanced':
      return '上级社团';
    case 'special':
      return '特殊社团';
    default:
      return '基础社团';
  }
}

function confirmSelectClub(): void {
  if (pendingClubId.value <= 0 || !pendingPreviewClub.value) return;
  emit('cmd', 'select_club', { clubId: pendingClubId.value });
}

watch(
  () => [props.open, props.activeTab, props.snap.self.clubId, props.snap.self.weaponKey, props.clubs.length],
  () => {
    if (props.snap.self.clubId > 0) {
      pendingClubId.value = 0;
      return;
    }
    if (pendingClubId.value === 0 && props.clubs.length > 0) {
      const sug = selectableBaseClubs.value.find((c) => isSuggestedClub(c));
      if (sug) {
        pendingClubId.value = sug.id;
      }
    }
  },
  { immediate: true },
);

const profDisplayList = [
  { key: 'WP', label: '殴熟' },
  { key: 'WK', label: '斩熟' },
  { key: 'WC', label: '投熟' },
  { key: 'WG', label: '射熟' },
  { key: 'WD', label: '爆熟' },
  { key: 'WF', label: '灵熟' },
];

const equippedSongCard = computed(() =>
  (props.snap.self.equipment ?? []).find((e) => e.slot === 'accessory' && e.name && e.kind?.startsWith('ss')) ?? null,
);

function nextSkillCost(sk: { id: string; maxLevel?: number; costs?: number[] }): number {
  const lv = props.snap.self.skillLevels?.[sk.id] ?? 0;
  if (sk.costs && lv < sk.costs.length) return sk.costs[lv];
  return 1;
}

function isMutexLockedOut(sk: { mutexWith?: string }): boolean {
  if (!sk.mutexWith) return false;
  return props.snap.self.skillChoices?.[`lock_${sk.mutexWith}`] === '1';
}

function treeSkillCardClass(sk: { id: string; unlockLevel?: number; mutexWith?: string }): string {
  if (!props.snap.self.weaponMatched || isMutexLockedOut(sk)) return 'opacity-55 border-rose-900/50';
  if (props.snap.self.armedSkillId === sk.id) return 'border-amber-400 bg-amber-950/35';
  if ((sk.unlockLevel ?? 0) > props.snap.self.level) return 'opacity-70 border-[#262d3d]';
  return 'border-[#2c3342]';
}

function switchChoiceLabel(skillId: string, choice: string): string {
  if (skillId === 'c3_offset') return choice === 'off' ? '关闭自动格挡' : '开启自动格挡';
  if (skillId === 'c5_focus') {
    if (choice === '1') return '索敌模式(+视野)';
    if (choice === '2') return '探物模式(+寻宝/降仇)';
    return '中立模式';
  }
  const mapNames: Record<string, string> = { WP: '殴系（钝器）', WK: '斩系（锐器）', WC: '投系（投掷）', WG: '射系（远程）', WD: '爆系（爆炸）', WF: '灵系（灵力）' };
  return mapNames[choice] || choice;
}

const filteredShopItems = computed(() => {
  const list = shop.value?.items ?? [];
  const out: Array<{ origIdx: number; it: ShopCatalog['items'][number] }> = [];
  for (let i = 0; i < list.length; i++) {
    if (list[i].kind === shopCat.value) {
      out.push({ origIdx: i, it: list[i] });
    }
  }
  return out;
});

const shopQtyInput = reactive<Record<number, string>>({});

function isShopItemStackable(it: ShopCatalog['items'][number]['item']): boolean {
  if (!it || (it.stack ?? 0) <= 0) return false;
  const k = it.kind || '';
  if (/^(HH|HS|HB|HR|HM|HT|PH|PS|PB|PR|PM)/.test(k) || k === 'P') return true;
  if (/^(WC|WD|WF|GA|GB|TN)/.test(k)) return true;
  return ['C', 'M', 'V', 'B', 'Y'].includes(k.charAt(0));
}

function maxShopQtyFor(it: ShopCatalog['items'][number]['item']): number {
  return isShopItemStackable(it) ? 99 : 20;
}

function shopQtyFor(idx: number, it: ShopCatalog['items'][number]['item']): number {
  const maxQty = maxShopQtyFor(it);
  const raw = shopQtyInput[idx];
  if (raw === undefined || raw === '') return 1;
  const parsed = Number.parseInt(raw, 10);
  if (!Number.isFinite(parsed) || parsed < 1) return 1;
  return Math.min(maxQty, parsed);
}

function onShopQtyInput(idx: number, raw: string, it: ShopCatalog['items'][number]['item']): void {
  const digits = raw.replace(/\D+/g, '');
  if (!digits) {
    shopQtyInput[idx] = '';
    return;
  }
  const parsed = Number.parseInt(digits, 10);
  const maxQty = maxShopQtyFor(it);
  shopQtyInput[idx] = String(Math.min(maxQty, Math.max(1, parsed)));
}

function normalizeShopQty(idx: number, it: ShopCatalog['items'][number]['item']): void {
  shopQtyInput[idx] = String(shopQtyFor(idx, it));
}

function submitShopBuy(idx: number, it: ShopCatalog['items'][number]['item']): void {
  const qty = shopQtyFor(idx, it);
  shopQtyInput[idx] = String(qty);
  emit('cmd', 'buy_item', { itemIdx: idx, quantity: qty });
}

function bagItemAt(slotNum: number): BagItemView | undefined {
  return props.snap.inventory?.find((x) => x.slot === slotNum);
}

function formatInjuries(s: string): string {
  const m: Record<string, string> = { h: '头', b: '胸', a: '腕', f: '足' };
  return (s || '').split('').map((c) => m[c] || c).join(' · ');
}

function formatAilments(s: string): string {
  const m: Record<string, string> = { p: '中毒', u: '烧伤', i: '冻结', e: '麻痹', w: '混乱' };
  return (s || '').split('').map((c) => m[c] || c).join(' · ');
}
</script>
