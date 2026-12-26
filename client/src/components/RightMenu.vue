<template>
  <aside
    v-if="mode === 'docked' || open"
    data-ui-panel="true"
    :class="[
      mode === 'docked'
        ? 'field-menu relative w-full h-full min-h-0 flex flex-col'
        : 'dts-panel fixed top-0 right-0 bottom-0 z-30 flex flex-col border-l text-[13px] ' +
          (isNeoUi ? 'neo-drawer border-teal-400/35' : 'border-[#5b657d] bg-[#10131a]/95 w-[640px] max-w-[56vw]'),
    ]"
  >
    <div
      v-if="mode !== 'docked'"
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
      v-if="mode !== 'docked'"
      class="grid border-b text-xs shrink-0"
      :class="['grid-cols-7', isNeoUi ? 'border-teal-400/20 bg-[#070b14]' : 'border-[#3b4252] bg-[#131720]']"
    >
      <button
        v-for="t in tabs"
        :key="t.id"
        :aria-pressed="t.id === activeTab"
        class="text-center border-r last:border-r-0 hover:text-slate-100 cursor-pointer relative transition-colors whitespace-nowrap"
        :class="[
          'py-2.5',
          isNeoUi ? 'border-slate-800/70' : 'border-[#2c3342]',
          activeTab === t.id
            ? (isNeoUi ? 'bg-teal-950/45 text-teal-200 font-bold border-b-2 border-b-teal-300' : 'bg-[#1f2937] text-[#98fb98] font-bold border-b-2 border-b-[#98fb98]')
            : 'text-slate-400',
        ]"
        @click="$emit('update:activeTab', t.id)"
      >
        {{ t.label }}
        <span
          v-if="t.id === 'nearby' && nearbyCount > 0"
          class="inline-block px-1 min-w-4 text-[10px] rounded-xs bg-amber-400 text-black font-bold ml-0.5 align-middle"
        >{{ nearbyCount }}</span>
      </button>
    </div>

    <!-- Tab Body -->
    <div
      ref="menuBody"
      class="flex-1 overflow-y-auto"
      :class="mode === 'docked' ? ['field-menu-body', { 'gear-page': activeTab === 'equip' }] : 'p-3.5 space-y-3.5 text-[13px]'"
    >
      <!-- 1. 装备 / 状态 -->
      <FieldLoadout v-if="activeTab === 'equip' && mode === 'docked'" :snap="snap" :on-drag-commit="onDragCommit"
        :irreversible="isIrreversibleSwap" :swap-title="wepSwapTitle" @cmd="(type, data) => $emit('cmd', type, data)" />
      <template v-else-if="activeTab === 'equip'">
        <div
          class="p-3 space-y-2"
          :class="mode === 'docked' ? 'field-attributes' : isNeoUi ? 'neo-panel-soft' : 'bg-[#0c0f15] border border-[#2c3342]'"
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
          <div class="font-bold text-[#cceafa] mb-1.5">已穿戴装备 (含副手武器)</div>
          <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs">
            <thead>
              <tr>
                <th class="b1 py-1 w-20">类别</th>
                <th class="b1 py-1 text-left">名称</th>
                <th class="b1 w-10 py-1">效</th>
                <th class="b1 w-10 py-1">耐</th>
                <th class="b1 w-28 py-1">词条</th>
                <th class="b1 py-1 w-20">操作</th>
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
                      v-if="isNeoUi"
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
                      v-if="eq.slot === 'weapon' && snap.self.clubId === 0"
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
                  </div>
                  <span v-else class="text-slate-500">无</span>
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-[#98fb98]">
                  {{ eq.name ? eq.effect : '-' }}
                </td>
                <td class="b3 py-1 px-1 text-center font-mono text-amber-200">
                  {{ eq.name ? formatDurability(eq.stack, eq.kind) : '-' }}
                </td>
                <td class="b3 py-1.5 px-1 text-center">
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
                      v-if="eq.slot === 'offhand' && eq.name"
                      class="dts-btn !py-0.5 !px-1.5 text-xs text-cyan-200"
                      title="切换主副武器 [Q]"
                      @click="$emit('cmd', 'swap_offhand')"
                    >主副切</button>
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
                @contextmenu.prevent="openBagContextMenu($event, slotNum)"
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
          :class="mode === 'docked' ? ['field-treatment', { 'needs-care': snap.self.injuries || snap.self.ailments }] :
            isNeoUi ? 'neo-panel-soft' : 'bg-[#0c0f15] border border-[#2c3342]'"
        >
          <div class="font-bold text-[#cceafa]">{{ mode === 'docked' ? '伤病处理' : '部位包扎与异常状态' }}</div>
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
                <button class="dts-btn !py-0.5 !px-2 text-xs" title="每次包扎第一处负伤"
                  :disabled="!snap.self.injuries || snap.self.sp < 50"
                  @click="$emit('cmd', 'heal_injury')">包扎 · 50 体力</button>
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
                <small v-if="snap.self.ailments" class="text-slate-300">可使用对应药物</small>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 2. 自动合成 / 同调 / 超量 -->
      <CraftPanel v-else-if="activeTab === 'craft'" ref="workbench" :docked="mode === 'docked'"
        :inventory="snap.inventory ?? []" :recipes="recipes" :special-craft="specialCraft"
        @cmd="(t, data) => emit('cmd', t, data)" @reveal="revealWorkbench" />

      <!-- 区域传送使用二维坐标棋盘，悬停时显示区域说明。 -->
      <template v-else-if="activeTab === 'teleport'">
        <div class="field-map-intro">
          <span>{{ snap.self.hacked ? '已解除禁区限制' : '点击地图格传送 · 悬停查看区域简介' }}</span>
          <button class="dts-btn" @click="$emit('open-teleport-modal')">M · 地图大图</button>
        </div>
        <ChessboardMap
          :maps="snap.maps ?? []"
          :current-map-id="snap.mapId"
          :hacked="Boolean(snap.self.hacked)"
          :interactive="true"
          :compact="true"
          :dense="true"
          :teleport-target-name="snap.self.teleportPhase ? snap.self.teleportTarget : ''"
          @select="onTeleportMapSelect"
        />
        <ConsoleSubPanel :snap="snap" @cmd="(t, p) => $emit('cmd', t, p)" />
      </template>

      <!-- 4. 技能树 -->
      <template v-else-if="activeTab === 'skills'">
        <ClubPicker v-if="!snap.self.clubId" :clubs="clubs" :self="snap.self" :docked="mode === 'docked'"
          @select="$emit('cmd', 'select_club', { clubId: $event })" />

        <!-- Detailed player metrics & Song Soul panel (not shown in compact HUD) -->
        <div
          class="p-2.5 space-y-2 text-xs"
          :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0e1118] border border-[#2c3342]'"
        >
          <div class="skill-resource-strip">
            <div><small>等级</small><b>Lv.{{ snap.self.level }}</b><span>EXP {{ snap.self.exp ?? 0 }}/{{ snap.self.expNext ?? 0 }}</span></div>
            <div class="skill-rage"><small>怒气</small><b>{{ snap.self.rage ?? 0 }}<i>/255</i></b>
              <span class="skill-rage-track"><i :style="{ width: `${Math.max(0, Math.min(100, ((snap.self.rage ?? 0) / 255) * 100))}%` }"></i></span>
            </div>
            <div class="skill-points"><small>可用技能点</small><b>{{ snap.self.skillPoints ?? 0 }}</b></div>
          </div>
          <div class="skill-attributes grid grid-cols-2 sm:grid-cols-3 gap-x-3 gap-y-1 text-[11px] text-slate-300 border-t border-[#202736] pt-1.5">
            <div>总攻 <b class="text-rose-300 font-mono">{{ snap.self.att ?? 0 }}</b> <span class="text-slate-500">(基 {{ snap.self.baseAtt ?? 0 }} · 武 {{ snap.self.weaponEffect ?? 0 }})</span></div>
            <div>总防 <b class="text-sky-300 font-mono">{{ snap.self.def ?? 0 }}</b> <span class="text-slate-500">(基 {{ snap.self.baseDef ?? 0 }})</span></div>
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

        <nav class="skill-section-nav" aria-label="技能分类">
          <button type="button" @click="scrollSkillSection('universal')"><b>通用技能</b><small>{{ universalSkills.length }} 项</small></button>
          <button type="button" :disabled="!currentClub" @click="scrollSkillSection('club')"><b>社团路线</b><small>{{ currentClub?.skillTree?.length ?? 0 }} 项</small></button>
          <button type="button" :disabled="!currentClub" @click="scrollSkillSection('actions')"><b>战斗动作</b><small>位移与战术技</small></button>
        </nav>

        <section class="skill-section" data-skill-section="universal">
        <div class="skill-section-heading"><span>通用基础技能</span><small>每次升级消耗 1 技能点</small></div>
        <div class="space-y-2">
          <div v-for="u in universalSkills" :key="u.id" class="field-skill-card flex items-center justify-between p-2.5 bg-[#0e1118] border border-[#2c3342]">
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
        </section>

        <template v-if="currentClub">
          <section class="skill-section" data-skill-section="club">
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
              :data-skill-id="sk.id"
              class="field-skill-card p-2.5 bg-[#0e1118] border space-y-1.5"
              :class="treeSkillCardClass(sk)"
            >
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <div class="font-bold flex items-center gap-1.5 flex-wrap text-amber-200">
                    <span
                      v-if="sk.slotKey"
                      class="px-1.5 py-0.2 text-[11px] font-mono bg-[#1b2436] border border-cyan-500/70 text-cyan-200"
                    >{{ fieldKeyLabel(sk.slotKey) }}</span>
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
                      :disabled="(sk.unlockLevel ?? 0) > snap.self.level"
                      @click="$emit('cmd', 'upgrade_skill', { skillId: sk.id })"
                    >选择路线</button>
                  </template>
                  <template v-else-if="sk.kind === 'battle' || sk.kind === 'active'">
                    <button
                      class="dts-btn text-xs"
                      :class="{ active: snap.self.armedSkillId === sk.id }"
                      :disabled="(sk.unlockLevel ?? 0) > snap.self.level || (!snap.self.weaponMatched && sk.id !== 'c9_charge')"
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

          </section>

          <section class="skill-section" data-skill-section="actions">
          <div class="skill-section-heading"><span>战斗动作</span><small>Shift 位移{{ currentClub.active?.id ? ' · ' + fieldKeys.E + ' 战术技' : '' }}</small></div>
          <div class="space-y-1.5">
            <div
              v-for="s in [currentClub.mobility, currentClub.active].filter((x): x is NonNullable<typeof x> => Boolean(x?.id))"
              :key="s.id"
              class="flex items-center justify-between p-2 bg-[#0b0e14] border border-[#232936] text-xs"
            >
              <div class="pr-2">
                <div class="font-bold text-slate-200">{{ s.name }} <span class="text-[#98fb98] font-mono">Lv.{{ snap.self.skillLevels?.[s.id] ?? 0 }}/5</span></div>
                <div class="text-[11px] text-slate-400">
                  <template v-if="'description' in s && s.description">{{ s.description }} · </template>
                  <template v-if="'holdToSustain' in s && s.holdToSustain">按住持续 · </template>
                  冷却 {{ s.cooldownSec ?? 0 }} 秒 · 体力 {{ s.staminaCost ?? 0 }}
                </div>
              </div>
              <button
                class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
                :disabled="(snap.self.skillPoints ?? 0) < 1 || (snap.self.skillLevels?.[s.id] ?? 0) >= 5"
                @click="$emit('cmd', 'upgrade_skill', { skillId: s.id })"
              >1点</button>
            </div>
          </div>
          </section>
        </template>

      </template>

      <!-- 5. 商店 (0.6s 读条购买，分类与实时库存) -->
      <template v-else-if="activeTab === 'shop'">
        <ShopPanel
          :snap="snap"
          :shop="shop"
          @buy="(itemIdx, quantity) => $emit('cmd', 'buy_item', { itemIdx, quantity })"
        />
      </template>

      <!-- 6. 附近 (PUBG 风格：同时列出 2.6m 内所有宝箱、已开启箱内物资、地面物品与尸体) -->
      <template v-else-if="activeTab === 'nearby'">
        <div class="text-xs text-slate-300 bg-[#0c0f15] p-2.5 border border-[#2c3342]">
          已列出周围 <b>2.6m</b> 内的全部补给箱、地面物品与尸体。打开宝箱后物资保留在箱内不落地，点击即可收入空槽，或按住每行最左侧 <b>⋮⋮</b> 拖至左侧 [2~7] 背包槽替换（武器可拖入 [1]）。
        </div>

        <!-- Nearby Unopened Containers -->
        <div v-if="nearbyUnopenedChests.length" class="space-y-1.5">
          <div class="font-bold text-amber-300 text-xs">附近未开启容器 ({{ nearbyUnopenedChests.length }})</div>
          <div
            v-for="nc in nearbyUnopenedChests"
            :key="'nch-' + nc.chest.id"
            class="flex items-center justify-between p-2.5 border"
            :class="nc.chest.dormant ? 'bg-slate-900/70 border-slate-500/65' : (nc.chest.tier || 'large') === 'large' ? 'bg-[#1b170c] border-amber-400/75' : 'bg-[#0e1b1f] border-cyan-400/65'"
          >
            <div>
              <div class="font-bold" :class="nc.chest.dormant ? 'text-slate-300' : (nc.chest.tier || 'large') === 'large' ? 'text-amber-200' : 'text-cyan-200'">
                {{ containerLabel(nc.chest) }} #{{ nc.chest.id }}
                <span v-if="!nc.chest.dormant" class="text-xs font-mono ml-1 text-slate-300">({{ nc.chest.itemCount ?? 0 }}件)</span>
                <span v-else class="text-xs font-mono ml-1 text-slate-400">(禁区{{ nc.chest.unlockStage ?? 1 }}阶段解锁)</span>
              </div>
              <div v-if="nc.dist != null" class="text-[11px] text-slate-400 font-mono">距离 {{ nc.dist.toFixed(1) }}m</div>
            </div>
            <button
              class="dts-btn"
              :class="{ active: !nc.chest.dormant && chestTargetId(snap) === nc.chest.id }"
              :disabled="nc.chest.dormant || chestTargetId(snap) !== nc.chest.id"
              @click="$emit('cmd', 'interact')"
            >
              {{ containerActionLabel(nc.chest) }}
            </button>
          </div>
        </div>

        <!-- Nearby Opened Non-Empty Containers (Direct Container Loot) -->
        <div v-if="nearbyOpenedChests.length" class="space-y-2">
          <div class="font-bold text-[#98fb98] text-xs">正在搜索的容器 ({{ nearbyOpenedChests.length }})</div>
          <div
            v-for="oc in nearbyOpenedChests"
            :key="'och-' + oc.chest.id"
            class="p-2.5 bg-[#0e1518] border border-[#3d6356] space-y-1.5"
          >
            <div class="flex items-center justify-between text-xs border-b border-[#25353a] pb-1.5">
              <span class="font-bold" :class="(oc.chest.tier || 'large') === 'large' ? 'text-amber-200' : 'text-cyan-200'">
                {{ containerLabel(oc.chest) }} #{{ oc.chest.id }} · 剩余 {{ oc.chest.items?.length ?? oc.chest.itemCount ?? 0 }} 格
              </span>
              <span v-if="oc.dist != null" class="text-[11px] text-slate-400 font-mono">距离 {{ oc.dist.toFixed(1) }}m</span>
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
                搜刮 ￥{{ nc.corpse.money }}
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
                  title="按住拖至 [2~7] 指定槽位（立即摸取并替换）"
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
                    摸取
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

    <BagItemContextMenu
      :open="ctxMenu.open"
      :x="ctxMenu.x"
      :y="ctxMenu.y"
      :item="ctxMenu.slot ? bagItemAt(ctxMenu.slot) ?? null : null"
      @close="ctxMenu.open = false"
      @use-batch="(slot, quantity) => quantity === 1 ? $emit('use-slot', slot) : $emit('cmd', 'use_slot', { slot, quantity })"
      @drop="(slot) => $emit('cmd', 'drop_slot', { slot })"
    />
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
import { getWepChangeInfo } from '../game/crafting';
import { itemIconUrl } from '../game/assets';
import CraftPanel from './CraftPanel.vue';
import { canMergeItemsPreview, dragState, startDragImmediate, torusDist, type DragSource, type DropTarget } from '../game/dragDrop';
import { chestTargetId, nearbyChests } from '../game/nearbyChests';
import { formatDurability, formatItemFlags, itemKindLabel, weaponKeyLabel, weaponShortLabel } from '../game/itemMeta';
import { fieldKeyLabel, fieldKeys } from '../game/fieldKeys';
import { isNeoUi } from '../game/uiTheme';
import ChessboardMap from './ChessboardMap.vue';
import BagItemContextMenu from './BagItemContextMenu.vue';
import ConsoleSubPanel from './ConsoleSubPanel.vue';
import ShopPanel from './ShopPanel.vue';
import ClubPicker from './ClubPicker.vue';
import FieldLoadout from './neo/FieldLoadout.vue';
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

const menuBody = ref<HTMLElement | null>(null);
watch(() => props.activeTab, () => {
  if (menuBody.value) menuBody.value.scrollTop = 0;
}, { flush: 'post' });

function revealSkill(id: string): void {
  const card = menuBody.value?.querySelector<HTMLElement>('[data-skill-id="' + CSS.escape(id) + '"]');
  card?.scrollIntoView({ block: 'start' });
}
function scrollSkillSection(id: 'universal' | 'club' | 'actions'): void {
  menuBody.value?.querySelector<HTMLElement>(`[data-skill-section="${id}"]`)
    ?.scrollIntoView({ block: 'start', behavior: 'smooth' });
}
const workbench = ref<InstanceType<typeof CraftPanel>>();
function revealWorkbench() { if (menuBody.value) menuBody.value.scrollTop = 0; }
defineExpose({
  revealSkill, isIrreversibleSwap, wepSwapTitle,
  addMaterial: (slot: number) => workbench.value?.add(slot),
  mixSlots: computed(() => workbench.value?.slots),
});


function onTeleportMapSelect(m: MapListEntry): void {
  if (m.id === props.snap.mapId) return;
  if (m.restricted && !props.snap.self.hacked) return;
  emit('cmd', 'teleport', { mapId: m.id });
}

const recipes = ref<RecipeDef[]>([]);
const specialCraft = ref<SpecialCraftCatalog | null>(null);
const shop = ref<ShopCatalog | null>(null);
const universalSkills = ref<Array<{ id: string; name: string; description: string; maxLevel: number }>>([]);
const ctxMenu = reactive({ open: false, x: 0, y: 0, slot: 0 });
function openBagContextMenu(ev: MouseEvent, slotNum: number): void {
  if (!bagItemAt(slotNum)) return;
  ctxMenu.slot = slotNum;
  ctxMenu.x = ev.clientX;
  ctxMenu.y = ev.clientY;
  ctxMenu.open = true;
}
const teamCreateName = ref('');
const teamCreatePass = ref('');
const teamJoinName = ref('');
const teamJoinPass = ref('');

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
    }
    universalSkills.value = cJson?.universalSkills ?? [];
  } catch {
    // Graceful silent fallback if offline
  }
});

function containerLabel(c: ChestView): string {
  return c.label || ((c.tier || 'large') === 'large' ? '稀有补给宝箱' : '小型补给箱');
}

function containerActionLabel(c: ChestView): string {
  const verb = c.verb || '开启';
  if (c.dormant) return `封锁中 (${c.unlockStage ?? 1}禁解锁)`;
  if ((c.searchProgress ?? 0) > 0) return `${verb}中 ${Math.round((c.searchProgress ?? 0) * 100)}%`;
  if (c.locked) return `需「${c.unlockKey || '钥匙'}」${verb}`;
  if (c.interactScript === 'channel_noisy' && (c.searchSec ?? 0) > 0) {
    return `${verb} (${(c.searchSec ?? 0).toFixed(1)}s·发声)`;
  }
  const sp = c.spCost ?? ((c.tier || 'large') === 'large' ? 10 : 0);
  if (sp > 0) return `${verb} (-${sp}体力)`;
  return `${verb} (免费)`;
}

const nearbyUnopenedChests = computed(() => nearbyChests(props.snap, false));
const nearbyOpenedChests = computed(() => nearbyChests(props.snap, true));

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

const currentClub = computed(() => props.clubs.find((c) => c.id === props.snap.self.clubId) ?? null);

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
