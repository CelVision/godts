<template>
  <div
    :class="
      isNeoUi
        ? ['neo-arena-shell', { 'terminal-open': terminalOpen }]
        : 'relative w-full h-full overflow-hidden bg-[#05060a] text-[14px]'
    "
  >
    <!-- PERSISTENT CENTER STAGE: Single canvasHost across Classic <-> Neo (no disconnect / no WebGL reset) -->
    <div :class="isNeoUi ? 'neo-area-center flex flex-col min-w-0 min-h-0 overflow-hidden' : 'contents'">
      <div
        class="relative overflow-hidden"
        :class="
          isNeoUi
            ? [
                'flex-1 min-h-0 neo-viewport-frame',
                { 'neo-viewport-drop-active': dragState.active && (dragState.source?.sourceKind === 'bag' || dragState.source?.sourceKind === 'weapon') && dragState.target.kind === 'map' },
              ]
            : 'absolute inset-0'
        "
      >
        <!-- PixiJS 2D Torus Battlefield Canvas -->
        <div ref="canvasHost" class="w-full h-full" :class="hideSystemCursorForReticle ? 'cursor-none' : ''"></div>

        <!-- M2.4 Recoil Screen-Edge Vignette VFX -->
        <div
          v-if="snap?.self.recoilFxKind && (snap.self.recoilFxLeft ?? 0) > 0"
          class="absolute inset-0 pointer-events-none z-20 transition-opacity duration-75"
          :class="snap.self.recoilFxKind === 'recoil_heavy' ? 'dts-recoil-heavy' : 'dts-recoil-light'"
          :style="{ opacity: Math.min(1, (snap.self.recoilFxLeft ?? 0) * 2.2) }"
        ></div>

        <!-- NEO MODE: Strictly Transient Center Overlays Only (Reconnect / Teleport-Channel Bar / Achievement Toast) -->
        <div
          v-if="isNeoUi"
          class="field-transient absolute left-1/2 -translate-x-1/2 z-30 flex flex-col items-center gap-1.5 pointer-events-none max-w-[92%]"
        >
          <div
            v-if="reconnecting || (!connected && snap)"
            data-ui-panel="true"
            class="pointer-events-auto px-3 py-1 border border-amber-400/80 bg-amber-950/92 text-amber-200 text-xs font-bold rounded-xs"
          >
            {{ reconnecting ? `断线重连中（第 ${reconnectAttempt} 次）` : '连接已断开' }}
          </div>

          <div
            v-if="snap?.self.teleportPhase"
            data-ui-panel="true"
            class="pointer-events-auto px-4 py-1.5 border border-emerald-400/75 bg-[#071112]/92 text-center min-w-[230px] rounded-xs"
          >
            <div class="font-bold text-xs text-[#98fb98]">
              {{ teleportPhaseLabel(snap.self.teleportPhase) }} → {{ snap.self.teleportTarget }}
            </div>
            <div class="text-[11px] text-slate-300 font-mono neo-tabular">
              {{ (snap.self.teleportLeft ?? 0).toFixed(1) }}s
            </div>
          </div>

          <div
            v-else-if="snap?.self.channelKind"
            data-ui-panel="true"
            class="pointer-events-auto px-4 py-1.5 border border-emerald-400/75 bg-[#071112]/92 text-center min-w-[250px] rounded-xs"
          >
            <div class="flex justify-between items-center gap-3 text-xs font-bold text-emerald-300">
              <span>{{ snap.self.channelLabel }}</span>
              <div class="flex items-center gap-1.5 shrink-0">
                <span class="font-mono neo-tabular">{{ (snap.self.channelLeft ?? 0).toFixed(1) }}s</span>
                <button
                  type="button"
                  class="dts-btn !py-0 !px-1.5 text-[10px] text-rose-200 border-rose-500/50"
                  @click="sendCmd($event, 'cancel_channel')"
                >[Esc]</button>
              </div>
            </div>
            <div class="w-full h-1.5 bg-[#04070d] border border-teal-400/35 rounded-xs mt-1 overflow-hidden">
              <div
                class="h-full bg-gradient-to-r from-emerald-500 to-teal-300 transition-all duration-75"
                :style="{ width: `${Math.round((snap.self.channelPct ?? 0) * 100)}%` }"
              ></div>
            </div>
          </div>

          <div
            v-for="toast in achievementToasts"
            :key="toast.id"
            class="px-3 py-1.5 border border-amber-400/85 bg-[#1a1408]/95 text-left max-w-xs rounded-xs shadow-lg"
          >
            <div class="text-[10px] font-bold text-amber-300">★ 成就达成</div>
            <div class="text-xs text-slate-100 leading-snug">{{ toast.text }}</div>
          </div>
        </div>

      </div>

    </div>

    <template v-if="isNeoUi && snap">
      <div class="field-panels" v-show="!terminalOpen" :inert="overlayOpen || layoutEditing">
        <FieldClock :snap="snap" class="battle-clock" :style="{ '--scale': metrics.scale }" />
        <FieldPanel panel="pack">
          <NeoLeftBag :snap="snap" :on-drag-commit="handleDragCommit" :inactive="overlayOpen || terminalOpen"
            @cmd="sendCmd" @open="openEquipTab" @slot-click="onBagSlotClick" />
        </FieldPanel>
        <NeoLeftNearby v-if="!layoutEditing && !terminalOpen" :snap="snap" :on-drag-commit="handleDragCommit" @cmd="sendCmd" />
        <FieldPanel panel="life">
          <NeoLeftVitals :snap="snap" :ailment-border-class="ailmentBorderClass"
            @cmd="sendCmd" @open-skills="openSkillsTab" @open-equip="openEquipTab" @open-profile="openEquipTab($event); profileOpen = true" />
        </FieldPanel>
        <FieldPanel panel="radar">
          <NeoRightDock ref="neoRightDockRef" :snap="snap" :hovered-enemy="hoveredEnemy"
            :cursor-locked="cursorLocked" @cursor-lock="onCursorLockBtnClick"
            @open-teleport-modal="openTeleportTab" @open-system-menu="openSystemMenu" />
        </FieldPanel>
        <FieldPanel panel="arms">
          <NeoWeapons :snap="snap" :on-drag-commit="handleDragCommit" @cmd="sendCmd" />
        </FieldPanel>
        <FieldPanel panel="actions">
          <NeoActionBar
            :snap="snap"
            :active-club="activeClub"
            :hotbar-tree-slots="hotbarTreeSlots"
            :quick-switch-skill="quickSwitchSkill"
            :equipped-song-card="equippedSongCardHud"
            :wep-change-info="equippedWepChangeHud"
            @mobility="onHudMobility"
            @click-active="clickClubActive"
            @trigger-skill="handleHotbarClick"
            @quick-switch="clickQuickSwitch"
            @open-skills="openSkillsTab"
            @sing="clickSingHud"
            @weapon-swap="clickWeaponSwapHud"
            @compound-switch="clickCompoundSwitchHud"
            @detonate="sendCmd($event, 'detonate')"
          />
        </FieldPanel>
      </div>

      <FieldTerminal v-if="terminalOpen" ref="terminalRef" :snap="snap" :clubs="clubs"
        :inert="overlayOpen" v-model:active-tab="menuTab" :on-drag-commit="handleDragCommit"
        @close="terminalOpen = false" @map="openTeleportTab"
        @cmd="sendMenuCmd" @use-slot="triggerBagSlotUse" />
    </template>

    <!-- NEO MODE: Centered Large 10x10 Chessboard Teleport Modal ([M] or Rail Teleport) -->
    <NeoTeleportModal
      v-if="isNeoUi && snap"
      :open="neoTeleportModalOpen"
      :snap="snap"
      @close="neoTeleportModalOpen = false"
      @cmd="sendMenuCmd"
    />

    <!-- NEO MODE: Bottom Bar (Speech + Merged Status/News | Chat) -->
    <NeoBottomComms
      v-if="isNeoUi"
      v-show="!layoutEditing && !terminalOpen"
      :inert="overlayOpen"
      ref="neoBottomCommsRef"
      :network="connected ? (rttMs ? rttMs + ' ms' : '在线') : '重连'"
      :room="(activeRoomName || roomId) + ' · 回滚 ' + rollbackCount"
      :zoom-pct="zoomPct" @zoom="doZoom" @zoom-reset="doZoomReset"
      :status-logs="statusLogs"
      :news-logs="newsLogs"
      :chat-logs="chatLogs"
      :team-id="snap?.self.teamId"
      @send-chat="sendChatMessage"
    />

    <!-- Auto-Reconnect Banner (Classic; Neo renders cleanly inside top-center HUD stack) -->
    <div
      v-if="!isNeoUi && (reconnecting || (!connected && snap))"
      class="dts-panel fixed top-16 left-1/2 -translate-x-1/2 px-5 py-2 rounded-sm z-40 border-amber-400 bg-amber-950/90 text-amber-200 text-sm font-bold"
    >
      {{ reconnecting
        ? `连接已断开，正在自动重连（第 ${reconnectAttempt} 次，连续 20 分钟无输入将被处死）...`
        : '网络连接已中断（若需返回可点击返回大厅）' }}
    </div>

    <!-- Achievement Unlock Toast Stack (Classic; Neo renders cleanly inside top-center HUD stack) -->
    <div
      v-if="!isNeoUi && achievementToasts.length > 0"
      class="fixed top-16 z-40 flex flex-col gap-2 max-w-sm pointer-events-none transition-all duration-150"
      :class="menuOpen ? 'right-[656px]' : 'right-4'"
    >
      <div
        v-for="toast in achievementToasts"
        :key="toast.id"
        class="dts-panel px-4 py-2.5 border-amber-400/90 bg-[#1a1408]/95 shadow-lg shadow-black/60 text-left space-y-0.5"
      >
        <div class="text-[11px] font-bold tracking-wider uppercase text-amber-300 flex items-center gap-1.5">
          <span>★ 成就进度达成</span>
        </div>
        <div class="text-xs text-slate-100 leading-snug">{{ toast.text }}</div>
      </div>
    </div>

    <!-- Multi-Act Event Story Modal (e.g. Poem of Ruin) -->
    <StoryModal
      :open="!endingStoryOpen && eventStoryOpen && (activeEventStory?.pages?.length ?? 0) > 0"
      mode="event"
      :pages="activeEventStory?.pages ?? []"
      :badge-text="activeEventStory?.badgeText || '世界异变'"
      :finish-label="activeEventStory?.finishLabel || '继续战斗 [Space]'"
      @close="eventStoryOpen = false"
    />

    <!-- Multi-Act Ending Story Modal -->
    <StoryModal
      :open="endingStoryOpen && (snap?.ending?.pages?.length ?? 0) > 0"
      :pages="snap?.ending?.pages ?? []"
      :badge-text="endingTitleLabel(snap?.endingType)"
      :is-winner="didSelfWin"
      :winner-names="snap?.winnerNames ?? []"
      @close="onEndingStoryClose"
    />

    <!-- Transition Animation Overlay (Death Time-Rewind / Victory Dawn / END #7 Dissolve) -->
    <ReportTransitionOverlay
      :active="reportTransitionActive"
      :mode="reportTransitionMode"
      :report="reportTransitionTarget"
      @done="onReportTransitionDone"
    />

    <!-- Battlefield-first Death Moment Modal (NO DB persistence for death reports) -->
    <DeathMomentModal
      :open="Boolean(snap && !snap.self.alive && snap.matchPhase !== 'ended' && deathStage === 'modal')"
      :state-code="snap?.death?.stateCode"
      :headline="snap?.death?.deathCause"
      :killer-name="snap?.death?.killerName"
      :last-word="snap?.death?.lastWord"
      :map-name="snap?.mapName"
      :report="snap?.death?.report ?? null"
      @spectate="deathStage = 'spectate'"
      @start-rewind="startDeathRewind"
    />

    <!-- Spectating Floating Pill after dismissing DeathMomentModal -->
    <div
      v-if="snap && !snap.self.alive && snap.matchPhase !== 'ended' && deathStage === 'spectate'"
      data-ui-panel="true"
      class="fixed bottom-4 right-4 z-40 flex items-center gap-2"
    >
      <button
        type="button"
        class="px-3.5 py-2 text-xs font-bold border border-amber-300/80 bg-[#7f1d1d]/95 hover:bg-[#991b1b] text-[#fff7e6] shadow-lg cursor-pointer"
        @click="startDeathRewind"
      >
        撰写调查报告
      </button>
      <button type="button" class="dts-btn py-2 px-3 text-xs font-bold" @click="onLeaveRoom">返回大厅</button>
    </div>

    <!-- Full Archival Investigation Report Sheet (Death / Victory / END #7 Dissolve) -->
    <InvestigationReportSheet
      v-if="activeReportSheetView"
      :report="activeReportSheetView"
      :play-entrance="reportPlayEntrance"
      :allow-manifesto-edit="Boolean(snap?.matchPhase === 'ended' && token && activeReportSheetView.matchId)"
      :save-manifesto-fn="submitEndingManifesto"
    >
      <template #actions>
        <button
          v-if="snap?.matchPhase !== 'ended'"
          type="button"
          class="dossier-btn"
          @click="deathStage = 'spectate'"
        >
          留场观战
        </button>
        <button
          v-if="snap?.matchPhase === 'ended' && (snap?.ending?.pages?.length ?? 0) > 0"
          type="button"
          class="dossier-btn"
          @click="replayEndingStory"
        >
          重看结局剧情
        </button>
        <button v-if="snap?.matchPhase === 'ended'" type="button" class="dossier-btn" @click="onReEntry">
          前往整备登记
        </button>
        <button type="button" class="dossier-btn" @click="onViewWinners">查看优胜榜</button>
        <button type="button" class="dossier-btn" @click="onLeaveRoom">返回大厅</button>
      </template>
    </InvestigationReportSheet>

    <!-- Match Ended Settlement Overlay (shown for non-winners or when report sheet dismissed) -->
    <div
      v-if="snap?.matchPhase === 'ended' && !endingStoryOpen && endingStage === 'summary'"
      data-ui-panel="true"
      class="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4"
    >
      <div
        class="max-w-md w-full p-6 text-center space-y-4"
        :class="[
          isNeoUi ? 'neo-frame-9slice' : 'dts-panel',
          !isNeoUi && (didSelfWin ? 'border-emerald-400/90' : 'border-rose-400/80'),
        ]"
      >
        <div
          class="inline-block px-2.5 py-0.5 text-xs font-bold border rounded-xs"
          :class="didSelfWin ? 'bg-emerald-950/80 border-emerald-400 text-[#98fb98]' : 'bg-rose-950/80 border-rose-500/70 text-rose-200'"
        >
          {{ endingTitleLabel(snap.endingType) }}
        </div>
        <div class="text-2xl font-bold" :class="didSelfWin ? 'text-[#98fb98]' : 'text-rose-300'">
          {{ didSelfWin ? '恭喜获胜！' : endingHeadlineLabel(snap.endingType) }}
        </div>
        <div v-if="(snap.winnerNames?.length ?? 0) > 0" class="text-sm text-amber-200 bg-amber-950/35 border border-amber-500/40 px-3 py-1.5 rounded-xs">
          优胜者：<b class="text-amber-300">{{ snap.winnerNames!.join('、') }}</b>
        </div>
        <div class="text-sm text-slate-200 leading-relaxed">{{ snap.endingReason || '全图均已封闭。' }}</div>
        <div
          class="grid grid-cols-2 gap-3 p-3 text-sm font-mono neo-tabular"
          :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0c0f15] border border-[#2c3342]'"
        >
          <div>总击杀: <b class="text-[#98fb98]">{{ snap.self.kills }}</b></div>
          <div>持有金钱: <b class="text-amber-300">￥{{ snap.self.money ?? 0 }}</b></div>
        </div>
        <div class="flex flex-wrap gap-2">
          <button
            v-if="snap.ending?.report"
            class="dts-btn py-2 px-3 text-sm font-bold text-emerald-200 border-emerald-500/60"
            @click="startEndingReportTransition"
          >
            查看本局报告
          </button>
          <button
            v-if="(snap.ending?.pages?.length ?? 0) > 0"
            class="dts-btn py-2 px-3 text-sm font-bold text-amber-300 border-amber-500/60"
            @click="endingStoryOpen = true"
          >
            重看结局剧情
          </button>
          <button
            class="flex-1 py-2 text-base font-bold"
            :class="isNeoUi ? 'neo-cta-primary' : 'dts-btn active'"
            @click="onReEntry"
          >
            前往整备登记
          </button>
          <button class="dts-btn py-2 px-3 text-sm font-bold text-cyan-200 border-cyan-500/50" @click="onViewWinners">
            查看优胜榜
          </button>
          <button class="dts-btn flex-1 py-2 text-base font-bold" @click="onLeaveRoom">
            返回大厅
          </button>
        </div>
      </div>
    </div>

    <!-- ==================================================================
         CLASSIC MODE: Preserved Original Battlefield HUD
         ================================================================== -->
    <template v-if="!isNeoUi">
    <!-- Center-Top: 3s+1s Teleport Progress OR Unified Supply/Loot/Shop Channel Bar -->
    <div
      v-if="snap?.self.teleportPhase"
      data-ui-panel="true"
      class="dts-panel fixed top-4 left-1/2 -translate-x-1/2 px-6 py-3 rounded-sm z-30 border-[#98fb98] text-center min-w-[300px]"
    >
      <div class="font-bold text-base text-[#98fb98]">
        {{ teleportPhaseLabel(snap.self.teleportPhase) }} -> {{ snap.self.teleportTarget }}
      </div>
      <div class="text-sm text-slate-300 font-mono mt-1">
        剩余 {{ (snap.self.teleportLeft ?? 0).toFixed(1) }}s {{ snap.self.teleportPhase === 'casting' ? '（移动或受击打断）' : '' }}
      </div>
    </div>

    <div
      v-else-if="snap?.self.channelKind"
      data-ui-panel="true"
      class="dts-panel fixed top-4 left-1/2 -translate-x-1/2 px-6 py-3 rounded-sm z-30 border-emerald-400 text-center min-w-[320px]"
    >
      <div class="flex justify-between items-center gap-4 text-sm font-bold text-emerald-300">
        <span>{{ snap.self.channelLabel }}</span>
        <span class="font-mono">{{ (snap.self.channelLeft ?? 0).toFixed(1) }}s</span>
      </div>
      <div class="w-full h-2.5 bg-[#0b0d12] border border-[#3b4252] mt-1.5">
        <div
          class="h-full bg-emerald-400 transition-all duration-75"
          :style="{ width: `${Math.round((snap.self.channelPct ?? 0) * 100)}%` }"
        ></div>
      </div>
      <div class="text-xs text-slate-400 mt-1">
        {{ snap.self.channelCanMove ? '可边移动边读条｜攻击 / 受击 将打断（或按 Esc 取消）' : '移动 / 攻击 / 受击 将打断读条（或按 Esc 取消）' }}
      </div>
    </div>

    <!-- Top-Left: Enlarged Legacy Portrait + Status Bars + Docked Target Intel Card -->
    <div v-if="snap" class="absolute top-3.5 left-3.5 z-20 flex items-start gap-3 pointer-events-none">
      <div data-ui-panel="true" class="dts-panel pointer-events-auto p-3.5 flex gap-4 items-center rounded-sm min-w-[440px]">
      <div class="relative shrink-0 p-0.5 border border-[#606c82] bg-[#0b0d12] transition-all" :class="ailmentBorderClass">
        <img
          :src="`/img/${snap.self.avatar}`"
          alt="avatar"
          class="w-24 h-24 object-cover block bg-[#0b0d12]"
        />
        <span
          class="absolute bottom-0 right-0 px-2 py-0.5 text-xs bg-black/85 border-t border-l font-bold"
          :class="snap.self.weaponMatched ? 'text-[#98fb98] border-[#495264]' : 'text-amber-300 border-amber-500/80'"
        >
          {{ weaponShortLabel(snap.self.weaponKey) }}
        </span>
        <span class="absolute top-0 left-0 px-1.5 py-0.5 text-[11px] bg-black/80 text-sky-200 font-mono font-bold">
          Lv.{{ snap.self.level }}
        </span>
      </div>
      <div class="flex-1 min-w-0 space-y-1.5">
        <div class="flex items-center justify-between gap-2 text-[15px]">
          <div class="flex items-center gap-1.5 min-w-0">
            <span
              v-if="snap.self.activeTitle"
              class="px-1.5 py-0.5 text-[10px] bg-slate-950/90 border border-slate-600/75 shrink-0 font-bold"
            ><TitleBadge :title-id="snap.self.activeTitleId" :name="snap.self.activeTitle" :css-class="snap.self.activeTitleCss" bracketed /></span>
            <span class="font-bold text-[#cceafa] truncate">{{ snap.self.name }} · {{ snap.self.clubName }}</span>
            <button
              v-if="snap.self.clubId === 0"
              type="button"
              class="px-1.5 py-0.5 text-[11px] bg-cyan-950/90 text-cyan-200 border border-cyan-500/60 hover:border-[#98fb98] cursor-pointer shrink-0 font-bold"
              @click="openSkillsTab($event)"
            >
              未选社团 · 点此选择
            </button>
            <span
              v-if="snap.self.teamId"
              class="px-1.5 py-0.5 text-[11px] bg-cyan-950/90 text-cyan-300 border border-cyan-500/60 shrink-0 font-bold"
            >
              队:{{ snap.self.teamId }}
            </span>
            <span
              v-if="snap.self.clubId > 0 && !snap.self.weaponMatched"
              class="px-1.5 py-0.5 text-[11px] bg-rose-950/90 text-amber-300 border border-amber-500/60 shrink-0 font-bold"
            >
              武器不匹配(需{{ weaponKeyLabel(snap.self.clubWeaponKey) }})·社团技禁用
            </span>
          </div>
          <span class="text-xs text-[#98fb98] shrink-0 font-bold">击杀 {{ snap.self.kills }} | ￥{{ snap.self.money ?? 0 }}</span>
        </div>
        <div class="text-[13px] flex justify-between">
          <span>
            生命 {{ snap.self.hp }}/{{ snap.self.maxHp }}
            <span class="text-xs text-slate-400 ml-1">怒气 {{ snap.self.rage ?? 0 }} · EXP {{ snap.self.exp ?? 0 }}/{{ snap.self.expNext ?? 9 }}</span>
          </span>
          <span class="text-slate-300 font-mono">({{ snap.self.x.toFixed(1) }}, {{ snap.self.y.toFixed(1) }}) · {{ snap.self.speedMps.toFixed(1) }} m/s</span>
        </div>
        <div class="flex items-center flex-wrap gap-1.5 text-xs text-slate-300">
          <span class="px-1.5 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98]">{{ itemKindLabel(snap.self.weaponKey) }}</span>
          <span class="font-bold text-slate-100">{{ snap.self.weaponName }}</span>
          <span class="font-mono text-[#98fb98]">效 {{ snap.self.weaponEffect ?? 0 }}</span>
          <span class="font-mono text-amber-200">耐 {{ formatDurability(snap.self.weaponStack ?? -1, snap.self.weaponKey) }}</span>
          <span
            v-for="fl in formatItemFlags(snap.self.weaponFlags)"
            :key="'wf-' + fl.code"
            class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
          >{{ fl.label }}</span>
        </div>
        <div class="w-full h-3 bg-[#0b0d12] border border-[#3b4252] transition-all" :class="ailmentBorderClass">
          <div class="h-full bg-emerald-400 transition-all duration-75" :style="{ width: `${pct(snap.self.hp, snap.self.maxHp)}%` }"></div>
        </div>
        <div
          class="flex items-center gap-3 text-[11px] font-mono text-slate-400 -mt-0.5"
          :title="`基础攻 ${snap.self.baseAtt ?? 0} / 基础防 ${snap.self.baseDef ?? 0}｜含装备、姿态、天气、地形、伤病实时修正`"
        >
          <span>攻 <b class="text-amber-300">{{ snap.self.att ?? snap.self.baseAtt ?? 0 }}</b></span>
          <span>防 <b class="text-cyan-300">{{ snap.self.def ?? snap.self.baseDef ?? 0 }}</b></span>
        </div>
        <div class="text-[13px] flex justify-between items-center gap-2">
          <span>体力 {{ snap.self.sp }}/{{ snap.self.maxSp }}</span>
          <div v-if="snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ'" class="flex items-center gap-1.5">
            <span class="font-bold" :class="snap.self.gunButtReady ? 'text-orange-300' : 'text-amber-300'">
              <template v-if="snap.self.reloadLeft > 0">换弹 {{ snap.self.reloadLeft.toFixed(1) }}s (-30%速)</template>
              <template v-else-if="snap.self.unreloadable">
                <template v-if="snap.self.magAmmo > 0">残弹 {{ snap.self.magAmmo }} 发 [一发·不可装填]</template>
                <template v-else>空仓 · 枪托近战 [不可装填]</template>
              </template>
              <template v-else-if="snap.self.gunButtReady">
                空仓 0/{{ snap.self.magMax }} · 枪托近战 [需{{ snap.self.requiredAmmoLabel || ammoKindLabel(snap.self.requiredAmmoKind) }}]
              </template>
              <template v-else-if="snap.self.magAmmo <= 0">
                空仓 0/{{ snap.self.magMax }} [可装填 {{ snap.self.requiredAmmoLabel || ammoKindLabel(snap.self.requiredAmmoKind) }}]
              </template>
              <template v-else-if="snap.self.magAmmo > snap.self.magMax">
                残弹 {{ snap.self.magAmmo }} (装填上限 {{ snap.self.magMax }} · {{ snap.self.requiredAmmoLabel || ammoKindLabel(snap.self.requiredAmmoKind) }})
              </template>
              <template v-else>弹药 {{ snap.self.magAmmo }}/{{ snap.self.magMax }} [{{ snap.self.requiredAmmoLabel || ammoKindLabel(snap.self.requiredAmmoKind) }}]</template>
            </span>
            <button
              v-if="snap.self.reloadLeft === 0 && !snap.self.unreloadable && snap.self.magAmmo < snap.self.magMax"
              class="dts-btn !py-0.5 !px-1.5 text-xs"
              @click="sendCmd($event, 'reload')"
            >[R]装弹</button>
          </div>
          <span class="text-orange-300 font-bold" v-else-if="snap.self.aimingThrow">
            🎯 {{ snap.self.weaponClass === 'wc_lob' ? `抛投 2:1 落点 ${Math.max(1.8, Math.min(12.0, (snap.self.aimDistM ?? 0) * 2)).toFixed(1)}m` : `平投引导 ${(snap.self.aimDistM ?? 0).toFixed(1)}m` }}（松手投掷）
          </span>
          <span class="text-amber-300 font-bold" v-else-if="snap.self.attackCharging">
            ⚡ 蓄力 {{ Math.round((snap.self.attackChargePct ?? 0) * 100) }}%（松手出击）
          </span>
          <span class="text-yellow-300 font-bold" v-else-if="(snap.self.brickChaseLeft ?? 0) > 0">
            🧱 追击 100% {{ (snap.self.brickChaseLeft ?? 0).toFixed(1) }}s
          </span>
          <span class="text-lime-300 font-bold" v-else-if="snap.self.weaponKey === 'WD'">
            雷 {{ snap.self.armedMines + snap.self.pendingMines }}/{{ snap.self.maxMines }} ({{ snap.self.armedMines }}就绪 · 右键/E引爆)
          </span>
          <span class="text-sky-300 font-bold" v-else-if="(snap.self.scopeFogRadiusM ?? 0) > 0.1">
            🔭 窥视镜 1.0m（移速-30%·受击+30%）
          </span>
          <span class="text-orange-300 font-bold" v-else-if="snap.self.sprinting">
            ⚡ 疾跑加速中
          </span>
          <span class="text-lime-300 font-bold" v-if="snap.self.stealth">
            👁 潜行隐身中
          </span>
          <span class="text-yellow-300 font-bold" v-else-if="snap.self.superArmor">
            🛡 霸体中
          </span>
        </div>
        <div class="w-full h-2.5 bg-[#0b0d12] border border-[#3b4252]">
          <div class="h-full bg-sky-400 transition-all duration-75" :style="{ width: `${pct(snap.self.sp, snap.self.maxSp)}%` }"></div>
        </div>
        <div v-if="snap.self.injuries || snap.self.ailments" class="flex flex-wrap gap-1.5 text-[11px]">
          <span v-for="inj in (snap.self.injuries || '').split('')" :key="'i-'+inj" class="px-1.5 py-0.5 bg-amber-950/90 border border-amber-500/70 text-amber-200 font-bold">
            {{ injuryTagLabel(inj) }}
          </span>
          <span v-for="ail in (snap.self.ailments || '').split('')" :key="'a-'+ail" class="px-1.5 py-0.5 bg-purple-950/90 border border-fuchsia-500/70 text-fuchsia-200 font-bold">
            {{ ailmentTagLabel(ail) }}
          </span>
        </div>
        <div class="flex flex-wrap gap-2 pt-0.5 text-xs items-center">
          <button class="dts-btn !py-1 !px-2.5 text-xs" @click="sendCmd($event, 'stance_cycle')">
            [Ctrl] 姿态: <b class="text-[#98fb98]">{{ stanceLabel(snap.self.stance) }}</b>
          </button>
          <button class="dts-btn !py-1 !px-2.5 text-xs" :class="{ active: menuOpen }" @click="toggleMenu($event)">
            [Tab] 战术背包
          </button>
          <button
            v-if="(snap.self.skillPoints ?? 0) > 0"
            class="dts-btn active !py-1 !px-2 text-xs text-[#98fb98]"
            @click="openSkillsTab($event)"
          >
            ✦ 技能点 {{ snap.self.skillPoints }}
          </button>
          <button v-if="nearbyCount > 0" class="dts-btn active !py-1 !px-2.5 text-xs" @click="openNearbyTab($event)">
            [F] 附近 ({{ nearbyCount }})
          </button>
          <button class="dts-btn !py-1 !px-2.5 text-xs text-slate-200" @click="openSystemMenu($event)">
            ☰ 菜单 [Esc]
          </button>
          <span v-if="(snap.self.buffTimers?.c2_annihil ?? 0) > 0" class="px-2 py-0.5 bg-rose-950/90 border border-rose-500 text-rose-200 font-mono">
            歼灭 {{ snap.self.buffTimers?.c2_annihil?.toFixed(0) }}s
          </span>
          <span v-if="(snap.self.buffTimers?.c4_steady ?? 0) > 0" class="px-2 py-0.5 bg-emerald-950/90 border border-emerald-500 text-emerald-200 font-mono">
            静息 +{{ ((snap.self.buffTimers?.c4_steady ?? 0) * 100).toFixed(0) }}%
          </span>
          <span v-if="snap.self.clubId > 0 && !snap.self.weaponMatched" class="px-2 py-1 bg-rose-950/70 border border-amber-500/50 text-amber-300">
            社团技禁用
          </span>
        </div>
      </div>
      </div>

      <EnemyIntelCard v-if="hoveredEnemy" :enemy="hoveredEnemy" docked />
    </div>

    <!-- Left-Middle Vertical Hotbar (1: Equipped Weapon, 2~7: 6 Bag Slots + Yellow Ground Extension Slots) -->
    <div v-if="snap" data-ui-panel="true" class="dts-panel absolute left-3.5 top-1/2 -translate-y-1/2 p-2.5 flex flex-col gap-1.5 rounded-sm w-72">
      <div
        data-drop-zone="weapon"
        @pointerdown="onWeaponHotbarPointerDown($event)"
        class="border flex items-stretch gap-1 text-[13px] transition-colors"
        :class="weaponSlotDropClass"
      >
        <div
          v-if="snap.self.weaponKey && snap.self.weaponKey !== 'WN'"
          class="w-5 flex items-center justify-center border-r border-[#2d4a3a] bg-[#0b1812] text-[#98fb98]/80 hover:text-[#98fb98] cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
          title="按住拖动到空槽卸下 / 拖到武器槽互换 / 拖到地图丢弃"
          @pointerdown="onWeaponHandlePointerDown($event)"
        >⋮⋮</div>
        <div
          v-else
          class="w-5 flex items-center justify-center border-r border-[#232836] bg-[#090b10] text-slate-600 select-none shrink-0 text-[11px]"
        >·</div>
        <div class="flex-1 min-w-0 px-2 py-1.5 flex justify-between items-center gap-2">
          <span class="text-[#98fb98] font-bold truncate">[1] {{ snap.self.weaponName }}</span>
          <span class="text-xs font-mono shrink-0 text-amber-200">
            效{{ snap.self.weaponEffect ?? 0 }}/耐{{ formatDurability(snap.self.weaponStack ?? -1, snap.self.weaponKey) }}
          </span>
        </div>
      </div>

      <div
        v-for="slotNum in [2, 3, 4, 5, 6, 7]"
        :key="slotNum"
        data-drop-zone="bag"
        :data-slot="slotNum"
        @pointerdown="onHotbarSlotPointerDown($event, slotNum)"
        class="border flex items-stretch gap-1 text-[13px] transition-colors"
        :class="hotbarSlotClass(slotNum)"
      >
        <div
          v-if="bagItemAt(slotNum)"
          class="w-5 flex items-center justify-center border-r border-[#2c3342] bg-[#0b0e16] text-slate-400 hover:text-[#98fb98] cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
          title="按住拖动到其它槽位、地图(丢弃)或右侧背包"
          @pointerdown="onHotbarHandlePointerDown($event, slotNum)"
        >⋮⋮</div>
        <div
          v-else
          class="w-5 flex items-center justify-center border-r border-[#232836] bg-[#090b10] text-slate-700 select-none shrink-0 text-[11px]"
        >·</div>

        <div class="flex-1 min-w-0 px-2 py-1.5 flex justify-between items-center gap-2 cursor-pointer">
          <template v-if="bagItemAt(slotNum)">
            <span class="truncate">[{{ slotNum }}] {{ bagItemAt(slotNum)!.name }}</span>
            <span v-if="bagItemAt(slotNum)!.isEquipment" class="text-xs text-amber-300 shrink-0 font-mono">
              效{{ bagItemAt(slotNum)!.effect }}/耐{{ formatDurability(bagItemAt(slotNum)!.stack, bagItemAt(slotNum)!.kind) }}
            </span>
            <span v-else-if="bagItemAt(slotNum)!.isAmmo" class="text-xs text-amber-300 shrink-0 font-mono">
              {{ ammoKindLabel(bagItemAt(slotNum)!.kind) }} ×{{ formatDurability(bagItemAt(slotNum)!.stack) }}
            </span>
            <span v-else class="text-xs text-emerald-300 shrink-0 font-mono">
              效{{ bagItemAt(slotNum)!.effect }} ×{{ formatDurability(bagItemAt(slotNum)!.stack) }}
            </span>
          </template>
          <template v-else>
            <span class="text-slate-500">[{{ slotNum }}] 空位</span>
          </template>
        </div>
      </div>

      <!-- Yellow-Bordered Temp Container & Ground Item Extension Slots -->
      <div v-if="nearbyQuickCount > 0" class="pt-1.5 mt-0.5 border-t border-amber-500/50 space-y-1">
        <div class="flex items-center justify-between px-0.5 text-[11px] text-amber-300 font-bold">
          <span>附近战利品 ({{ nearbyQuickCount }}) · 可拖入 2~7</span>
          <button
            class="text-[11px] text-[#cceafa] hover:text-[#98fb98] underline cursor-pointer"
            @click="openNearbyTab($event)"
          >附近全览</button>
        </div>

        <button
          v-if="nearbyUnopenedChest"
          class="w-full py-1 px-2 text-left text-[12px] border font-bold flex items-center justify-between cursor-pointer"
          :class="nearbyUnopenedChest.dormant
            ? 'border-slate-500/70 bg-slate-900/70 text-slate-300'
            : nearbyUnopenedChest.locked
              ? 'border-rose-400/75 bg-[#241117] text-rose-200'
              : 'border-[#98fb98]/75 bg-[#11241a] hover:border-[#98fb98] text-[#98fb98]'"
          :disabled="nearbyUnopenedChest.dormant"
          :title="chestDetails(nearbyUnopenedChest)"
          @click="onQuickOpenChest($event)"
        >
          {{ chestPrompt(nearbyUnopenedChest) }}
        </button>

        <div
          v-for="ci in nearbyOpenedChestItems.slice(0, 4)"
          :key="'ct-' + ci.chestId + '-' + ci.item.slot"
          class="border border-cyan-400/80 bg-[#0d1c22]/95 hover:border-cyan-200 text-cyan-100 flex items-stretch gap-1 text-[12px]"
        >
          <div
            class="w-5 flex items-center justify-center border-r border-cyan-500/40 bg-cyan-950/60 text-amber-300 hover:text-yellow-200 cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
            title="按住拖到上方 [2~7] 槽位精准放入或替换"
            @pointerdown="onChestHandlePointerDown($event, ci.chestId, ci.item)"
          >⋮⋮</div>
          <div
            class="flex-1 min-w-0 px-2 py-1 flex justify-between items-center gap-1.5 cursor-pointer"
            :title="bagHasEmptySlot ? '点击拿取放入空槽，或按住左侧 ⋮⋮ 拖入指定槽位' : '包裹已满：请按住左侧 ⋮⋮ 拖入 [2~7] 替换'"
            @click="onChestTempClick($event, ci.chestId, ci.item)"
          >
            <span class="truncate"><b class="text-cyan-300">[箱]</b> {{ ci.item.name }}</span>
            <span class="text-[11px] text-amber-200 font-mono shrink-0">
              效{{ ci.item.effect }}/{{ formatDurability(ci.item.stack, ci.item.kind) }}
            </span>
          </div>
        </div>

        <div
          v-for="ng in nearbyGroundItems.slice(0, Math.max(1, 5 - Math.min(4, nearbyOpenedChestItems.length)))"
          :key="'gt-' + ng.item.id"
          class="border border-amber-400/85 bg-[#231b0b]/95 hover:border-yellow-300 text-amber-100 flex items-stretch gap-1 text-[12px]"
        >
          <div
            class="w-5 flex items-center justify-center border-r border-amber-500/40 bg-amber-950/60 text-amber-300 hover:text-yellow-200 cursor-grab active:cursor-grabbing select-none shrink-0 text-[11px]"
            title="按住拖到上方 [2~7] 槽位精准放入或替换"
            @pointerdown="onGroundHandlePointerDown($event, ng.item)"
          >⋮⋮</div>
          <div
            class="flex-1 min-w-0 px-2 py-1 flex justify-between items-center gap-1.5 cursor-pointer"
            :title="bagHasEmptySlot ? '点击拾取放入空槽，或按住左侧 ⋮⋮ 拖入指定槽位' : '包裹已满：请按住左侧 ⋮⋮ 拖入 [2~7] 替换'"
            @click="onGroundTempClick($event, ng.item)"
          >
            <span class="truncate"><b class="text-amber-300">[地]</b> {{ ng.item.name }}</span>
            <span class="text-[11px] text-amber-200 font-mono shrink-0">
              效{{ ng.item.effect }}/{{ formatDurability(ng.item.stack, ng.item.kind) }}
            </span>
          </div>
        </div>
        <button
          v-if="nearbyOpenedChestItems.length + nearbyGroundItems.length > 5"
          class="w-full py-1 text-[11px] text-amber-200 bg-amber-950/40 border border-amber-500/50 hover:border-amber-300 cursor-pointer"
          @click="openNearbyTab($event)"
        >
          + 打开「附近」栏查看全部 ({{ nearbyOpenedChestItems.length + nearbyGroundItems.length }} 件)
        </button>
      </div>
    </div>

    <!-- Top-Right: Reused Location Thumbnail + 60m x 60m Radar + Key Zoom Controls -->
    <div
      v-if="snap"
      data-ui-panel="true"
      class="dts-panel absolute top-3.5 p-3.5 rounded-sm w-72 space-y-2.5 transition-all duration-150"
      :class="menuOpen ? 'right-[656px]' : 'right-3.5'"
    >
      <div class="flex items-center gap-3">
        <img :src="`/img/location/${snap.mapId}.jpg`" alt="map" class="w-16 h-11 object-cover border border-[#495264]" />
        <div class="min-w-0">
          <div class="text-[11px] text-slate-400 truncate">{{ activeRoomName || roomId }}</div>
          <div class="text-[#cceafa] font-bold text-[15px] truncate">{{ snap.mapName }}</div>
          <div class="text-xs text-amber-300 font-mono flex items-center gap-1.5 flex-wrap">
            <span>{{ snap.restrictStage }}/{{ snap.maxRestrictStages }}禁</span>
            <span v-if="snap.matchPhase === 'duel'" class="px-1 py-0.2 text-[10px] font-bold bg-rose-950 border border-rose-400 text-rose-200">死斗</span>
            <span v-else-if="snap.matchPhase === 'combo'" class="px-1 py-0.2 text-[10px] font-bold bg-amber-950 border border-amber-500/70 text-amber-200">连斗</span>
            <span v-else-if="snap.matchPhase === 'stop_entry'" class="px-1 py-0.2 text-[10px] font-bold bg-amber-950 border border-amber-500/70 text-amber-200">停激活</span>
            <span>· {{ snap.weatherName }} · {{ snap.matchPhase === 'ended' ? '已结束' : formatRestrictTime(snap.nextRestrictSec) }}</span>
          </div>
        </div>
      </div>
      <TacticalRadar ref="classicRadarRef" :neo="false" :size="244" />
      <div class="text-xs text-slate-300 flex justify-between items-center">
        <span>画面缩放 [ - / + ]</span>
        <div class="flex items-center gap-1">
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="doZoom($event, -4)">-</button>
          <button class="dts-btn !py-0.5 !px-2 text-xs font-mono" @click="doZoomReset($event)">{{ zoomPct }}%</button>
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="doZoom($event, 4)">+</button>
        </div>
      </div>
      <div class="text-xs text-slate-300 flex justify-between items-center">
        <span>光标绑定 [ L ]</span>
        <button
          type="button"
          class="dts-btn !py-0.5 !px-2 text-xs font-mono"
          :class="cursorLocked ? '!border-emerald-400/80 text-emerald-200' : ''"
          @click="onCursorLockBtnClick($event)"
        >
          {{ cursorLocked ? '已锁定 · Esc' : '锁定光标' }}
        </button>
      </div>
      <div class="text-xs text-slate-400 flex justify-between gap-2">
        <span>RTT {{ rttMs > 0 ? `${rttMs}ms` : '--' }} · 回滚 {{ rollbackCount }}</span>
        <span :class="connected ? 'text-emerald-300' : 'text-amber-300'">{{ connected ? 'WS 在线' : '重连中' }}</span>
      </div>
    </div>

    <!-- Bottom-Center: Compact Club Skill Hotbar or No-Club Prompt -->
    <div
      v-if="snap && !activeClub"
      data-ui-panel="true"
      class="dts-panel absolute bottom-3.5 left-1/2 -translate-x-1/2 z-20 px-3 py-1.5 rounded-sm flex items-center gap-2 text-xs"
    >
      <span class="text-slate-300">尚未挂载社团</span>
      <button type="button" class="dts-btn active !py-0.5 !px-2 text-xs" @click="openSkillsTab($event)">
        打开技能页选择社团
      </button>
    </div>
    <div
      v-else-if="snap && activeClub"
      data-ui-panel="true"
      class="dts-panel absolute bottom-3.5 left-1/2 -translate-x-1/2 z-20 px-2.5 py-2 rounded-sm flex items-center gap-1.5"
    >
      <!-- Shift Mobility Slot -->
      <div
        class="px-2 py-1 border text-center min-w-[68px]"
        :class="!snap.self.weaponMatched ? 'border-slate-700 bg-[#0b0e14] opacity-55' : snap.self.mobilityCd > 0 ? 'border-slate-600 bg-[#0d111a]' : 'border-[#3b5244] bg-[#101a15]'"
      >
        <div class="text-[10px] font-mono text-slate-400">Shift</div>
        <div class="text-xs font-bold text-slate-100 truncate max-w-[74px]">{{ activeClub.mobility.name }}</div>
        <div class="text-[10px] font-mono" :class="snap.self.mobilityCd > 0 ? 'text-amber-300' : 'text-[#98fb98]'">
          {{ snap.self.mobilityCd > 0 ? `${snap.self.mobilityCd.toFixed(1)}s` : '就绪' }}
        </div>
      </div>

      <!-- E Active Slot (WK deflect / WD smoke) -->
      <button
        v-if="activeClub.active?.id"
        type="button"
        class="px-2 py-1 border text-center min-w-[68px] cursor-pointer transition-colors"
        :class="!snap.self.weaponMatched ? 'border-slate-700 bg-[#0b0e14] opacity-55' : snap.self.activeCd > 0 ? 'border-slate-600 bg-[#0d111a]' : 'border-[#3b5244] bg-[#101a15] hover:border-[#98fb98]'"
        @click="clickClubActive($event)"
      >
        <div class="text-[10px] font-mono text-slate-400">E</div>
        <div class="text-xs font-bold text-slate-100 truncate max-w-[74px]">{{ activeClub.active.name }}</div>
        <div class="text-[10px] font-mono" :class="snap.self.activeCd > 0 ? 'text-amber-300' : 'text-[#98fb98]'">
          {{ snap.self.activeCd > 0 ? `${snap.self.activeCd.toFixed(1)}s` : '就绪' }}
        </div>
      </button>

      <div class="h-8 w-px bg-[#2c3342] mx-0.5"></div>

      <!-- Z / X / C Club Rage & Active Skill Slots -->
      <button
        v-for="item in hotbarTreeSlots"
        :key="item.key"
        class="px-2 py-1 border text-center min-w-[74px] cursor-pointer transition-colors"
        :class="skillBarSlotClass(item)"
        @click="handleHotbarClick($event, item)"
      >
        <div class="text-[10px] font-mono flex justify-between gap-1 text-slate-300">
          <span class="font-bold text-cyan-300">[{{ item.key }}]</span>
          <span v-if="item.skill?.rageCost" :class="(snap.self.rage ?? 0) >= item.skill.rageCost ? 'text-rose-300' : 'text-slate-500'">{{ item.skill.rageCost }}怒</span>
          <span v-else-if="item.skill?.maxUses" class="text-amber-300">{{ Math.max(0, item.skill.maxUses - (snap.self.skillUses?.[item.skill.id] ?? 0)) }}次</span>
        </div>
        <div class="text-xs font-bold truncate max-w-[82px]" :class="item.needsBranchChoice ? 'text-amber-300' : 'text-slate-100'">
          {{ item.needsBranchChoice ? '抉择路线' : (item.skill?.name ?? '--') }}
        </div>
        <div class="text-[10px] font-mono" :class="hotbarSubTextClass(item)">
          {{ hotbarSubText(item) }}
        </div>
      </button>

      <!-- Quick switch badge for c1_veteran / c3_offset / c5_focus when unlocked -->
      <button
        v-if="quickSwitchSkill"
        class="px-2 py-1 border border-cyan-700/70 bg-[#0e1726] hover:border-cyan-400 text-center cursor-pointer"
        @click="clickQuickSwitch($event, quickSwitchSkill.id)"
      >
        <div class="text-[10px] text-cyan-300 font-bold">{{ quickSwitchSkill.name }}</div>
        <div class="text-[11px] font-mono text-amber-200">{{ quickSwitchLabel(quickSwitchSkill.id) }}</div>
      </button>

      <!-- Equipped Song Card quick Sing button & Multi-mode weapon quick toggle -->
      <button
        v-if="equippedSongCardHud"
        class="px-2 py-1 border border-fuchsia-500/70 bg-[#1a1026] hover:border-fuchsia-300 text-center cursor-pointer"
        :disabled="(snap?.self.singCd ?? 0) > 0 || (snap?.self.ss ?? 0) < (equippedSongCardHud.effect || 1)"
        @click="clickSingHud($event)"
      >
        <div class="text-[10px] text-fuchsia-300 font-bold truncate max-w-[84px]">♪ {{ equippedSongCardHud.name }}</div>
        <div class="text-[11px] font-mono" :class="(snap?.self.singCd ?? 0) > 0 ? 'text-amber-300' : 'text-fuchsia-200'">
          {{ (snap?.self.singCd ?? 0) > 0 ? `${(snap?.self.singCd ?? 0).toFixed(1)}s` : `歌唱 -${equippedSongCardHud.effect}` }}
        </div>
      </button>
      <button
        v-if="snap?.self.weaponAltKey"
        class="px-2 py-1 border border-teal-500/70 bg-teal-950/35 hover:border-teal-300 text-center cursor-pointer"
        title="鼠标滚轮或点击切换复合武器主/副攻击模组（后台保留装填进度）"
        @click="clickCompoundSwitchHud($event)"
      >
        <div class="text-[10px] text-teal-300 font-bold">[滚轮] 切模组</div>
        <div class="text-[11px] font-mono text-amber-200">{{ weaponShortLabel(snap.self.weaponKey) }} ⇄ {{ weaponShortLabel(snap.self.weaponAltKey) }}</div>
      </button>
      <button
        v-if="snap?.self.weaponFlags?.includes('j')"
        class="px-2 py-1 border bg-[#0d1924] text-center cursor-pointer"
        :class="equippedWepChangeHud && !equippedWepChangeHud.reversible ? 'border-amber-500/70 hover:border-amber-300' : 'border-cyan-500/70 hover:border-cyan-300'"
        :title="equippedWepChangeHud ? (equippedWepChangeHud.reversible ? `切换为「${equippedWepChangeHud.result.name}」（可循环切换）` : `不可逆素材化：转为「${equippedWepChangeHud.result.name}」（不可逆转回原卡）`) : '切换当前多重武器形态'"
        @click="clickWeaponSwapHud($event)"
      >
        <div class="text-[10px] font-bold" :class="equippedWepChangeHud && !equippedWepChangeHud.reversible ? 'text-amber-300' : 'text-cyan-300'">
          {{ equippedWepChangeHud && !equippedWepChangeHud.reversible ? '不可逆素材化' : '多重形态' }}
        </div>
        <div class="text-[11px] font-mono text-amber-200">
          {{ equippedWepChangeHud && !equippedWepChangeHud.reversible ? '转为素材' : '点击切换' }}
        </div>
      </button>
      <button
        v-if="snap?.self.weaponKey === 'WD' || ((snap?.self.armedMines ?? 0) + (snap?.self.pendingMines ?? 0)) > 0"
        class="px-2 py-1 border border-orange-500/70 bg-[#1f130a] hover:border-orange-300 text-center cursor-pointer"
        title="鼠标右键或点击起爆已部署爆炸物"
        @click="sendCmd($event, 'detonate')"
      >
        <div class="text-[10px] text-orange-300 font-bold">[右键] 起爆</div>
        <div class="text-[11px] font-mono text-amber-200">{{ snap?.self.armedMines ?? 0 }} 枚就绪</div>
      </button>
    </div>

    <!-- Bottom-Right: Personal Status Log ($log) + Global Battle Broadcasts + Public/Team Chat -->
    <div
      data-ui-panel="true"
      class="dts-panel absolute bottom-3.5 px-3.5 py-2.5 rounded-sm flex flex-col transition-all duration-150 w-[430px] 2xl:w-[520px]"
      :class="[logMinimized ? '' : 'h-80', menuOpen ? 'right-[656px]' : 'right-3.5']"
    >
      <div class="flex items-center justify-between gap-2 text-xs" :class="logMinimized ? '' : 'border-b border-[#3b4252] pb-2 mb-2'">
        <div class="flex items-center gap-1.5 min-w-0 flex-1">
          <button
            class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
            :class="{ active: logTab === 'status' }"
            @click="switchLogTab($event, 'status')"
          >
            战场状况
            <span v-if="unreadStatus > 0" class="ml-1 px-1 bg-rose-600 text-white rounded-xs">{{ unreadStatus }}</span>
          </button>
          <button
            class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
            :class="{ active: logTab === 'news' }"
            @click="switchLogTab($event, 'news')"
          >
            进行状况
            <span v-if="unreadNews > 0" class="ml-1 px-1 bg-amber-500 text-black font-bold rounded-xs">{{ unreadNews }}</span>
          </button>
          <button
            class="dts-btn !py-0.5 !px-2 text-xs shrink-0"
            :class="{ active: logTab === 'chat' }"
            @click="switchLogTab($event, 'chat')"
          >
            聊天频道
            <span v-if="unreadChat > 0" class="ml-1 px-1 bg-cyan-500 text-black font-bold rounded-xs">{{ unreadChat }}</span>
          </button>
          <span v-if="logMinimized" class="truncate text-[13px] ml-1" :class="visibleLogs.length ? logClass(visibleLogs[visibleLogs.length - 1].channel) : 'text-slate-400'">
            <template v-if="visibleLogs.length">
              [{{ visibleLogs[visibleLogs.length - 1].ts }}] {{ formatLogText(visibleLogs[visibleLogs.length - 1]) }}
            </template>
            <template v-else>暂无消息</template>
          </span>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <span class="text-slate-400 font-mono">Tick {{ snap?.tick ?? 0 }}</span>
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="toggleLogCollapse($event)">
            {{ logMinimized ? '展开' : '最小化' }}
          </button>
        </div>
      </div>

      <div v-if="!logMinimized" ref="logListRef" class="flex-1 overflow-y-auto space-y-1.5 text-[14px] leading-snug pr-1">
        <div v-for="(lg, idx) in visibleLogs" :key="idx" :class="logClass(lg.channel)">
          <span class="text-slate-500 mr-1.5 font-mono text-xs">[{{ lg.ts }}]</span>
          <template v-if="lg.channel === 'chat_public'">
            <span class="text-slate-400 mr-1">【全员】</span>
            <b class="text-white mr-1">{{ lg.sender }}：</b>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else-if="lg.channel === 'chat_team'">
            <span class="text-cyan-400 mr-1">【队伍·{{ lg.teamId }}】</span>
            <b class="text-cyan-200 mr-1">{{ lg.sender }}：</b>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else-if="lg.channel === 'chat_story'">
            <span class="text-[#86efac] mr-1">【剧情】</span>
            <b v-if="lg.sender" class="text-[#98fb98] mr-1">{{ lg.sender }}：</b>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else-if="lg.channel === 'chat_lastword'">
            <span class="text-rose-300 font-semibold mr-1">【遗言】</span>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else-if="lg.channel === 'chat_notice'">
            <span class="text-amber-300 font-bold mr-1">【公告】</span>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else-if="lg.channel === 'chat_system'">
            <span class="text-amber-300 mr-1">【系统】</span>
            <span>{{ lg.text }}</span>
          </template>
          <template v-else>
            <span>{{ lg.text }}</span>
          </template>
        </div>
        <div v-if="!visibleLogs.length" class="text-slate-500 text-xs py-2">
          {{ emptyLogHint }}
        </div>
      </div>

      <div v-if="!logMinimized && logTab === 'chat'" class="flex items-center gap-1.5 pt-2 mt-1.5 border-t border-[#3b4252]">
        <select
          v-model="chatScope"
          class="bg-[#0b0e14] border border-[#3b4252] px-1.5 py-1 text-xs text-slate-200 outline-none focus:border-[#98fb98]"
        >
          <option value="public">公频</option>
          <option value="team" :disabled="!snap?.self.teamId">队内</option>
        </select>
        <input
          v-model="chatInput"
          type="text"
          maxlength="120"
          :placeholder="chatScope === 'team' ? '发送队内消息 (Enter)...' : '发送全服公频消息 (Enter)...'"
          class="flex-1 min-w-0 bg-[#0b0e14] border border-[#3b4252] px-2.5 py-1 text-xs text-slate-100 outline-none focus:border-[#98fb98]"
          @keydown.enter.prevent="submitChat"
        />
        <button class="dts-btn active !py-1 !px-2.5 text-xs shrink-0" @click="submitChat">发送</button>
      </div>

      <BattleSpeechBar ref="classicSpeechBarRef" class="mt-1.5 -mx-2 -mb-2" />
    </div>
    </template>

    <!-- Right-Side Slide-Out Half-Screen Menu (Classic Only) -->
    <RightMenu
      v-if="!isNeoUi && snap"
      ref="classicMenuRef"
      mode="drawer"
      :open="menuOpen"
      v-model:active-tab="menuTab"
      :snap="snap"
      :clubs="clubs"
      :on-drag-commit="handleDragCommit"
      @close="menuOpen = false"
      @cmd="sendMenuCmd"
      @use-slot="triggerBagSlotUse"
    />

    <!-- Target Bag Selection Modal (Poison, Blessing/Soul Gem, Rename Tag) -->
    <div
      v-if="pendingTargetItem"
      data-ui-panel="true"
      class="fixed inset-0 z-[55] bg-black/65 flex items-center justify-center p-4"
      @click.self="pendingTargetItem = null"
    >
      <div
        class="max-w-md w-full p-4 space-y-3"
        :class="isNeoUi ? 'neo-frame-9slice' : 'dts-panel border-[#98fb98]/80'"
      >
        <div
          class="flex items-center justify-between border-b pb-2"
          :class="isNeoUi ? 'border-teal-400/20' : 'border-[#3b4252]'"
        >
          <div class="font-bold text-[#98fb98]">
            选择「{{ pendingTargetItem.source.name }}」的作用目标
          </div>
          <button class="dts-btn !py-0.5 !px-2 text-xs" @click="pendingTargetItem = null">取消</button>
        </div>

        <div v-if="pendingTargetItem.source.targetKind === 'rename_item'" class="space-y-1">
          <div class="text-xs text-slate-300">输入新的装备名称（最多 24 字）：</div>
          <input
            v-model="targetTextArg"
            type="text"
            maxlength="24"
            placeholder="例如：绝世好剑"
            class="w-full bg-[#090c12] border border-[#495264] px-2.5 py-1.5 text-sm text-white outline-none focus:border-[#98fb98]"
          />
        </div>

        <div class="space-y-1.5 max-h-60 overflow-y-auto">
          <div v-if="!eligibleTargetBagItems.length" class="text-xs text-rose-300 py-3 text-center">
            {{ pendingTargetItem.source.targetKind === 'gem_equip' ? '背包与已穿戴装备暂无带「菁英/可强化」词条的装备。' : '背包 2~7 号位暂无符合条件的物品。' }}
          </div>
          <button
            v-for="cand in eligibleTargetBagItems"
            :key="'cand-' + cand.slot"
            class="dts-btn w-full flex items-center justify-between text-left px-3 py-2"
            @click="confirmTargetItemUse(cand.slot)"
          >
            <div>
              <span class="font-mono mr-1.5" :class="cand.slot < 0 ? 'text-cyan-300' : 'text-slate-400'">{{ cand.slotLabel || `[${cand.slot}]` }}</span>
              <span class="font-bold text-slate-100">{{ cand.name }}</span>
              <span class="text-xs text-cyan-300 ml-1.5">({{ itemKindLabel(cand.kind) }})</span>
            </div>
            <span class="text-xs font-mono text-amber-200">
              效{{ cand.effect }} / 耐{{ formatDurability(cand.stack, cand.kind) }}
            </span>
          </button>
        </div>
      </div>
    </div>

    <!-- Wide-Area / Life Detector Detailed Species Distribution Modal -->
    <RadarScanModal
      :open="radarModalOpen"
      :report="activeRadarReport"
      :is-neo="isNeoUi"
      :can-teleport="Boolean(snap?.self.alive && snap?.matchPhase !== 'ended')"
      @close="radarModalOpen = false"
      @teleport="onRadarTeleport"
    />

    <ItemPromptModal
      :open="itemPromptOpen"
      :prompt="activeItemPrompt"
      @close="itemPromptOpen = false"
    />

    <!-- ■DeathNote■ Interactive Target Entry Modal -->
    <DeathNoteModal
      :open="Boolean(deathNoteModal)"
      :bag-slot="deathNoteModal?.slot ?? 2"
      :item-name="deathNoteModal?.itemName ?? '■DeathNote■'"
      :is-neo="isNeoUi"
      @close="deathNoteModal = null"
      @submit="onDeathNoteSubmit"
    />

    <!-- In-Game System Menu Overlay (Esc) -->
    <FieldSettings ref="settingsRef" v-if="systemMenuOpen && isNeoUi && snap" :snap="snap" :audio="audioMgr" :connected="connected"
      :zoom="zoomPct" :rings="showRings" @close="systemMenuOpen = false" @detach-lobby="onDetachToLobby"
      @toggle-rings="toggleRingsFromSystem" @reset-zoom="resetZoomFromSystem"
      @preview="requestPreview" />
    <SystemMenuModal v-else
      :open="systemMenuOpen"
      :room-name="activeRoomName || roomId"
      :player-name="snap?.self.name || playerName"
      :show-rings="showRings"
      :trap-detect-radius-m="snap?.self.trapDetectRadiusM"
      :zoom-pct="zoomPct"
      :audio-state="audioState"
      @close="systemMenuOpen = false"
      @detach-lobby="onDetachToLobby"
      @open-tactical="openTacticalFromSystem"
      @toggle-rings="toggleRingsFromSystem"
      @reset-zoom="resetZoomFromSystem"
      @audio-toggle-play="audioMgr.togglePlay()"
      @audio-prev="audioMgr.prevTrack()"
      @audio-next="audioMgr.nextTrack()"
      @audio-volume="(p) => audioMgr.setVolumePct(p)"
      @audio-mute="audioMgr.toggleMute()"
      @audio-toggle-auto="audioMgr.setAutoEvent(!audioState.autoEvent)"
      @audio-toggle-weather-amb="audioMgr.setWeatherAmbience(!audioState.weatherAmbience)"
    />

    <!-- Floating Drag Ghost Card (Pointer-based Cross-Panel Dragging) -->
    <div
      v-if="dragState.active && dragState.source"
      class="fixed pointer-events-none z-50 px-2.5 py-1.5 border shadow-lg text-xs min-w-[170px] max-w-[260px]"
      :class="dragGhostBorderClass"
      :style="{ left: `${dragState.x + 14}px`, top: `${dragState.y + 14}px` }"
    >
      <div class="font-bold text-slate-100 truncate">
        <span class="text-[#98fb98] mr-1">[{{ itemKindLabel(dragState.source.item.kind) }}]</span>
        {{ dragState.source.item.name }}
      </div>
      <div class="text-[11px] font-mono text-amber-200 mt-0.5">
        效{{ dragState.source.item.effect }} / 耐{{ formatDurability(dragState.source.item.stack, dragState.source.item.kind) }}
      </div>
      <div class="text-[11px] font-bold mt-1" :class="dragGhostHintClass">
        {{ dragGhostHintText }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, markRaw, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue';
import BattleSpeechBar from './BattleSpeechBar.vue';
import DeathNoteModal from './DeathNoteModal.vue';
import EnemyIntelCard from './EnemyIntelCard.vue';
import RadarScanModal from './RadarScanModal.vue';
import ItemPromptModal from './ItemPromptModal.vue';
import RightMenu, { type MenuTabId } from './RightMenu.vue';
import DeathMomentModal from './report/DeathMomentModal.vue';
import InvestigationReportSheet from './report/InvestigationReportSheet.vue';
import ReportTransitionOverlay, { type TransitionMode } from './report/ReportTransitionOverlay.vue';
import { apiUpdateMatchManifesto } from '../game/api';
import StoryModal from './StoryModal.vue';
import SystemMenuModal from './SystemMenuModal.vue';
import TacticalRadar from './TacticalRadar.vue';
import TitleBadge from './TitleBadge.vue';
import { provideFieldLayout } from '../game/fieldLayout';
import { provideFieldLoot } from '../game/fieldLoot';
import FieldPanel from './neo/FieldPanel.vue';
import FieldTerminal from './neo/FieldTerminal.vue';
import FieldSettings from './neo/FieldSettings.vue';
import FieldClock from './neo/FieldClock.vue';
import NeoWeapons from './neo/NeoWeapons.vue';
import NeoActionBar from './neo/NeoActionBar.vue';
import NeoBottomComms from './neo/NeoBottomComms.vue';
import NeoLeftBag from './neo/NeoLeftBag.vue';
import NeoLeftNearby from './neo/NeoLeftNearby.vue';
import NeoLeftVitals from './neo/NeoLeftVitals.vue';
import NeoRightDock from './neo/NeoRightDock.vue';
import NeoTeleportModal from './neo/NeoTeleportModal.vue';
import {
  canMergeItemsPreview,
  cancelFieldDrag,
  dragState,
  isDragOrRecent,
  startDragImmediate,
  startDragWithThreshold,
  torusDist,
  wearableSlot,
  type DragItemPreview,
  type DragSource,
  type DropTarget,
} from '../game/dragDrop';
import { actionCode, fieldKeys, normalizeFieldHint } from '../game/fieldKeys';
import { ArenaControls, isFieldEditor } from '../game/arenaControls';
import type { ActionHotbarSlot } from '../game/fieldActions';
import { GameNetClient } from '../game/net';
import { ClientPredictor } from '../game/predictor';
import { ArenaRenderer, MAP_SIZE } from '../game/renderer';
import { getMapWeatherExposure } from '../game/renderer/weatherProfiles';
import { weatherQuality } from '../game/weatherSettings';
import { GameAudioManager } from '../game/audio';
import { ammoKindLabel, formatDurability, formatItemFlags, itemKindLabel, weaponKeyLabel, weaponShortLabel } from '../game/itemMeta';
import { getWepChangeInfo, loadSpecialCraftCatalog } from '../game/crafting';
import { isNeoUi } from '../game/uiTheme';
import { chestDetails, chestPrompt, chestTargetId, nearbyChestItems, nearbyChests } from '../game/nearbyChests';
import type { ActorView, BagItemView, ClubInfoSummary, ClubTreeSkill, EventStoryView, GroundItemView, ItemPromptView, LogEntry, RadarReportView, SpecialCraftCatalog, WorldSnapshot } from '../game/types';

const LIVE_MENU_KEYS = new Set([
  'KeyW', 'KeyA', 'KeyS', 'KeyD', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight',
  'ShiftLeft', 'ShiftRight', 'Space', 'KeyJ', 'KeyE', 'KeyZ', 'KeyX', 'KeyC', 'KeyR', 'KeyL',
]);

const props = defineProps<{
  roomId: string;
  roomName: string;
  playerName: string;
  avatar: string;
  clubId: number;
  ticketId?: string;
  spawnMapId?: number;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
  token?: string;
  sessionToken?: string;
}>();

const emit = defineEmits<{
  (e: 'session-ready', payload: {
    roomId: string;
    roomName: string;
    sessionToken: string;
    playerName: string;
    avatar: string;
    clubId: number;
  }): void;
  (e: 'detach-lobby', payload: {
    roomId: string;
    roomName: string;
    sessionToken: string;
    playerName: string;
    avatar: string;
    clubId: number;
    mapName?: string;
  }): void;
  (e: 'exit-lobby'): void;
  (e: 'view-winners'): void;
  (e: 're-entry'): void;
}>();

const canvasHost = ref<HTMLElement | null>(null);
const classicMenuRef = ref<InstanceType<typeof RightMenu> | null>(null);
const neoRightDockRef = ref<InstanceType<typeof NeoRightDock> | null>(null);
const neoBottomCommsRef = ref<InstanceType<typeof NeoBottomComms> | null>(null);
const classicRadarRef = ref<InstanceType<typeof TacticalRadar> | null>(null);
const classicSpeechBarRef = ref<InstanceType<typeof BattleSpeechBar> | null>(null);
const logListRef = ref<HTMLElement | null>(null);
const connected = ref(false);
const reconnecting = ref(false);
const reconnectAttempt = ref(0);
const rttMs = ref(0);
const rollbackCount = ref(0);
const activeRoomName = ref(props.roomName);
const roomMode = ref<'standard' | 'quick' | 'demo' | string>('quick');
const snap = shallowRef<WorldSnapshot | null>(null);
const terminalOpen = ref(false);
const terminalRef = ref<InstanceType<typeof FieldTerminal>>();
const { prefs, save: saveField, metrics, profileOpen, editing: layoutEditing } = provideFieldLayout();
const loot = provideFieldLoot(snap, sendMenuCmd, isNeoUi, prefs);
const neoTeleportModalOpen = ref(false);
const clubs = ref<ClubInfoSummary[]>([]);
const pendingTargetItem = ref<{ source: BagItemView } | null>(null);
const targetTextArg = ref('');
const deathNoteModal = ref<{ slot: number; itemName: string } | null>(null);
const statusLogs = ref<LogEntry[]>([]);
const newsLogs = ref<LogEntry[]>([]);
const chatLogs = ref<LogEntry[]>([]);
const achievementToasts = ref<Array<{ id: number; text: string }>>([]);
let achievementToastSeq = 0;
const endingStoryOpen = ref(false);
const shownEndingKey = ref('');
const deathStage = ref<'none' | 'modal' | 'spectate' | 'transition' | 'report'>('none');
const endingStage = ref<'summary' | 'transition' | 'report'>('summary');
const shownDeathKey = ref('');
const reportPlayEntrance = ref(false);
const eventStoryOpen = ref(false);
const activeEventStory = ref<EventStoryView | null>(null);
const radarModalOpen = ref(false);
const activeRadarReport = ref<RadarReportView | null>(null);
let lastSeenRadarSeq = 0;
const itemPromptOpen = ref(false);
const activeItemPrompt = ref<ItemPromptView | null>(null);
let lastSeenItemPromptSeq = 0;

const reportTransitionActive = computed(() =>
  (snap.value?.matchPhase === 'ended' && endingStage.value === 'transition') ||
  (Boolean(snap.value && !snap.value.self.alive && snap.value.matchPhase !== 'ended') && deathStage.value === 'transition'),
);

const reportTransitionMode = computed<TransitionMode>(() => {
  if (snap.value?.matchPhase === 'ended') {
    return snap.value.endingType === 'end7_chaos_dissolve' ? 'dissolve' : 'victory';
  }
  return 'death';
});

const reportTransitionTarget = computed(() => {
  if (snap.value?.matchPhase === 'ended') return snap.value.ending?.report ?? null;
  return snap.value?.death?.report ?? null;
});

const activeReportSheetView = computed(() => {
  const s = snap.value;
  if (!s) return null;
  if (s.matchPhase === 'ended' && endingStage.value === 'report' && !endingStoryOpen.value) {
    return s.ending?.report ?? null;
  }
  if (!s.self.alive && s.matchPhase !== 'ended' && deathStage.value === 'report') {
    return s.death?.report ?? null;
  }
  return null;
});

function startDeathRewind(): void {
  reportPlayEntrance.value = true;
  deathStage.value = 'transition';
}

function startEndingReportTransition(): void {
  reportPlayEntrance.value = true;
  endingStage.value = 'transition';
}

function onEndingStoryClose(): void {
  endingStoryOpen.value = false;
  if (didSelfWin.value && snap.value?.ending?.report) {
    startEndingReportTransition();
  } else {
    endingStage.value = 'summary';
  }
}

function onReportTransitionDone(): void {
  if (snap.value?.matchPhase === 'ended') {
    endingStage.value = 'report';
  } else {
    deathStage.value = 'report';
  }
}

function replayEndingStory(): void {
  endingStage.value = 'summary';
  endingStoryOpen.value = true;
}

async function submitEndingManifesto(text: string): Promise<string> {
  const rep = snap.value?.ending?.report;
  if (!props.token || !rep?.matchId) {
    throw new Error('当前对局档案尚未就绪，请稍后在历史优胜榜填写。');
  }
  const res = await apiUpdateMatchManifesto(props.token, rep.matchId, text);
  return res.manifesto;
}

const didSelfWin = computed(() => {
  const s = snap.value;
  if (!s || s.matchPhase !== 'ended') return false;
  if (s.ending) return Boolean(s.ending.isWinner);
  const selfName = s.self?.name;
  return Boolean(selfName && s.winnerNames?.includes(selfName));
});

function endingTitleLabel(endingType?: string): string {
  switch (endingType) {
    case 'end2_last_survivor':
      return '胜利结局 · 最后幸存';
    case 'end3_key_unlock':
      return '胜利结局 · 锁定解除';
    case 'end5_nuke_detonate':
      return '特殊结局 · 核爆全灭';
    case 'end7_chaos_dissolve':
      return '真结局 · 幻境解离';
    case 'end1_all_restricted':
      return '全灭结局 · 全部禁死';
    case 'end1_all_dead':
      return '全灭结局 · 全员阵亡';
    case 'end4_no_participants':
      return '无人参战结局';
    case 'end6_gm_abort':
      return '管理员中止结局';
    default:
      return '对局结算';
  }
}

function endingHeadlineLabel(endingType?: string): string {
  switch (endingType) {
    case 'end2_last_survivor':
      return '幸存者胜出';
    case 'end3_key_unlock':
      return '虚拟幻境锁定已解除';
    case 'end5_nuke_detonate':
      return '电子病毒核爆全灭';
    case 'end7_chaos_dissolve':
      return '幻境已彻底解离';
    case 'end6_gm_abort':
      return '本局已被 GM 中止';
    default:
      return '本局游戏结束';
  }
}
const logTab = ref<'status' | 'news' | 'chat'>('status');
const unreadStatus = ref(0);
const unreadNews = ref(0);
const unreadChat = ref(0);
const chatScope = ref<'public' | 'team'>('public');
const chatInput = ref('');
const showRings = ref(prefs.value.rings);
const logMinimized = ref(false);
const zoomPct = ref(100);
const audioMgr = new GameAudioManager();
const audioState = audioMgr.state;
watch(weatherQuality, (q) => {
  if (snap.value) {
    audioMgr.syncWeatherAmbience(snap.value.weatherId, snap.value.weatherExposure ?? getMapWeatherExposure(snap.value.mapId), q);
  }
});

const systemMenuOpen = ref(false);
const settingsRef = ref<InstanceType<typeof FieldSettings>>();
const menuOpen = ref(false);
const menuTab = ref<MenuTabId>('equip');
const hoveredEnemy = ref<ActorView | null>(null);
const canvasHovered = ref(false);
const cursorLocked = ref(false);
let lockedMouseX = 0;
let lockedMouseY = 0;
let lastWheelSwitchMs = 0;
const editing = ref(false);
const presentationOpen = computed(() => endingStoryOpen.value || eventStoryOpen.value ||
  deathStage.value === 'modal' || reportTransitionActive.value || !!activeReportSheetView.value ||
  snap.value?.matchPhase === 'ended');
const overlayOpen = computed(() => presentationOpen.value || systemMenuOpen.value || neoTeleportModalOpen.value ||
  radarModalOpen.value || itemPromptOpen.value || !!pendingTargetItem.value || !!deathNoteModal.value);
const combatInputBlocked = computed(() => overlayOpen.value || editing.value || layoutEditing.value);
const hideSystemCursorForReticle = computed(() =>
  canvasHovered.value && snap.value?.self.alive !== false && !combatInputBlocked.value && !dragState.active,
);

const visibleLogs = computed(() => {
  if (logTab.value === 'news') return newsLogs.value;
  if (logTab.value === 'chat') return chatLogs.value;
  return statusLogs.value;
});
const emptyLogHint = computed(() => {
  if (logTab.value === 'news') return '暂无进行状况（击杀、高伤、禁区推进、组队与终局大事记将在此记录）';
  if (logTab.value === 'chat') return '暂无聊天消息（全员/队内发言、遗言、剧情喊话与系统公告将在此同步显示）';
  return '暂无个人行动日志（攻击、拾取、合成与受伤详情将在此显示）';
});
const sameMapTeammates = computed(() =>
  (snap.value?.teammates ?? []).filter((tm) => tm.mapId === snap.value?.mapId && tm.alive),
);
const currentMapRadarMarkers = computed(() =>
  (snap.value?.radarMarkers ?? []).filter((m) => m.mapId === snap.value?.mapId),
);
const EQUIP_SLOT_TARGET_MAP: Array<{ eqKey: string; targetSlot: number; label: string }> = [
  { eqKey: 'weapon', targetSlot: -1, label: '[已装备·武器]' },
  { eqKey: 'body', targetSlot: -2, label: '[已装备·身体]' },
  { eqKey: 'head', targetSlot: -3, label: '[已装备·头部]' },
  { eqKey: 'arm', targetSlot: -4, label: '[已装备·手臂]' },
  { eqKey: 'foot', targetSlot: -5, label: '[已装备·腿部]' },
  { eqKey: 'accessory', targetSlot: -6, label: '[已装备·饰物]' },
];

const eligibleTargetBagItems = computed(() => {
  const pend = pendingTargetItem.value;
  if (!pend) return [];
  const srcSlot = pend.source.slot;
  const kind = pend.source.targetKind;
  const out: Array<BagItemView & { slotLabel?: string }> = [];

  if (kind === 'gem_equip' || kind === 'rename_item') {
    for (const eqm of EQUIP_SLOT_TARGET_MAP) {
      const eq = snap.value?.self.equipment?.find((e) => e.slot === eqm.eqKey);
      if (!eq || !eq.name || (eqm.eqKey === 'weapon' && eq.kind === 'WN')) continue;
      if (kind === 'gem_equip' && (!eq.flags?.includes('Z') || eq.behaviorId?.startsWith('mod_gem') || eq.name.includes('宝石』'))) continue;
      out.push({
        slot: eqm.targetSlot,
        slotLabel: eqm.label,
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
        isAmmo: false,
      });
    }
  }

  for (const it of snap.value?.inventory ?? []) {
    if (it.slot === srcSlot) continue;
    if (kind === 'food' && (it.kind.startsWith('H') || it.kind.startsWith('P'))) {
      out.push(it);
    } else if (kind === 'gem_equip' && Boolean(it.flags?.includes('Z')) && !it.behaviorId?.startsWith('mod_gem') && !it.name.includes('宝石』')) {
      out.push(it);
    } else if (kind === 'rename_item' && it.isEquipment) {
      out.push(it);
    }
  }
  return out;
});
const ailmentBorderClass = computed(() => {
  const ail = snap.value?.self.ailments ?? '';
  for (const ch of ['u', 'e', 'i', 'p', 'w']) {
    if (ail.includes(ch)) return `ail-${ch}`;
  }
  return '';
});

const unopenedChests = computed(() => nearbyChests(snap.value, false));
const nearbyUnopenedChest = computed(() => {
  const id = snap.value && chestTargetId(snap.value);
  return unopenedChests.value.find(({ chest }) => chest.id === id)?.chest;
});
const nearbyUnopenedChestsCount = computed(() => unopenedChests.value.filter(({ chest }) => !chest.dormant).length);
const nearbyOpenedChestItems = computed(() => nearbyChestItems(snap.value));

const nearbyGroundItems = computed<Array<{ item: GroundItemView; dist: number }>>(() => {
  const s = snap.value;
  if (!s) return [];
  const out: Array<{ item: GroundItemView; dist: number }> = [];
  for (const gi of s.items ?? []) {
    const d = torusDist(s.self.x, s.self.y, gi.x, gi.y);
    if (d <= 2.55) out.push({ item: gi, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.item.id - b.item.id);
  return out;
});

const nearbyCorpsesCount = computed(() => {
  const s = snap.value;
  if (!s) return 0;
  let cnt = 0;
  for (const cp of s.corpses ?? []) {
    if (torusDist(s.self.x, s.self.y, cp.x, cp.y) <= 2.55) cnt++;
  }
  return cnt;
});

const nearbyQuickCount = computed(() =>
  (nearbyUnopenedChest.value ? 1 : 0) + nearbyOpenedChestItems.value.length + nearbyGroundItems.value.length,
);

const nearbyCount = computed(() =>
  nearbyUnopenedChestsCount.value +
  nearbyOpenedChestItems.value.length +
  nearbyGroundItems.value.length +
  nearbyCorpsesCount.value,
);

const bagHasEmptySlot = computed(() => {
  const occupied = new Set((snap.value?.inventory ?? []).map((x) => x.slot));
  return [2, 3, 4, 5, 6, 7].some((sl) => !occupied.has(sl));
});

const equippedWeaponView = computed<DragItemPreview | null>(() => {
  const eq = snap.value?.self.equipment?.find((e) => e.slot === 'weapon');
  if (eq && eq.name) {
    return {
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
    };
  }
  const s = snap.value?.self;
  if (!s?.weaponName) return null;
  return {
    name: s.weaponName,
    kind: s.weaponKey || 'WN',
    effect: s.weaponEffect ?? 0,
    stack: s.weaponStack ?? -1,
    flags: s.weaponFlags,
    isEquipment: true,
  };
});

function checkWeaponDropCapability(src: DragSource): { valid: boolean; hint: string; isWarn?: boolean } {
  if (src.item.kind.startsWith('W')) {
    const mergeInfo = canMergeItemsPreview(equippedWeaponView.value, src.item, false);
    if (mergeInfo.canMerge) {
      return { valid: true, hint: `松手合并至 [1] 主武器（数量 +${src.item.stack}）` };
    }
    return { valid: true, hint: '松手直接装备为 [1] 主武器' };
  }
  if (src.item.kind.startsWith('GB')) {
    const s = snap.value?.self;
    if (!s || (s.weaponKey !== 'WG' && s.weaponKey !== 'WJ')) {
      return { valid: false, hint: '当前未装备射系或重枪武器，无法装弹' };
    }
    if (s.unreloadable) {
      return { valid: false, hint: '当前武器带有【一发】属性，不可装弹' };
    }
    if (s.requiredAmmoKind && src.item.kind !== s.requiredAmmoKind) {
      return { valid: false, hint: `弹药不匹配（需 ${s.requiredAmmoLabel || ammoKindLabel(s.requiredAmmoKind)}）` };
    }
    if ((s.magMax ?? 0) > 0 && (s.magAmmo ?? 0) >= (s.magMax ?? 0)) {
      return { valid: false, hint: '当前弹匣已满，请放入 [2~7] 背包槽位' };
    }
    return {
      valid: true,
      hint: src.sourceKind === 'bag' ? '松手使用该弹药为 [1] 装弹' : '松手收入背包并为 [1] 装弹',
    };
  }
  return { valid: false, hint: '非武器或弹药无法放入 [1] 槽位' };
}

const weaponSlotDropClass = computed(() => {
  if (dragState.active && dragState.target.kind === 'weapon' && dragState.source) {
    if (dragState.source.sourceKind === 'weapon') {
      return 'border-[#98fb98]/75 bg-[#14231b]';
    }
    const cap = checkWeaponDropCapability(dragState.source);
    return cap.valid
      ? 'border-[#98fb98] bg-[#1a3525] ring-1 ring-[#98fb98]'
      : 'border-rose-500 bg-[#2a1216] ring-1 ring-rose-500';
  }
  return 'border-[#98fb98]/75 bg-[#14231b]';
});

const dragGhostHint = computed<{ text: string; textClass: string; borderClass: string }>(() => {
  const src = dragState.source;
  const tgt = dragState.target;
  if (!src) {
    return { text: '', textClass: 'text-slate-300', borderClass: 'border-slate-500 bg-[#10141c]/95' };
  }
  if (tgt.kind === 'gear' || tgt.kind === 'craft') {
    const craft = tgt.kind === 'craft';
    const valid = src.sourceKind === 'bag' && (craft ? src.item.stack !== 0 : tgt.gear === wearableSlot(src.item.kind));
    return valid
      ? { text: craft ? '松手放入材料池' : '松手穿戴装备', textClass: 'text-emerald-200', borderClass: 'border-emerald-400 bg-[#12261a]/95' }
      : { text: craft ? '请从背包选择有效材料' : '请拖入此部位的背包装备', textClass: 'text-rose-300', borderClass: 'border-rose-500 bg-[#251015]/95' };
  }
  if (tgt.kind === 'weapon') {
    if (src.sourceKind === 'weapon') {
      return { text: '原槽位（拖到空位卸下、拖到武器槽互换、拖到地图丢弃）', textClass: 'text-slate-300', borderClass: 'border-slate-400 bg-[#10141c]/95' };
    }
    const cap = checkWeaponDropCapability(src);
    return cap.valid
      ? { text: cap.hint, textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' }
      : { text: cap.hint, textClass: 'text-rose-300', borderClass: 'border-rose-500 bg-[#251015]/95' };
  }
  if (tgt.kind === 'offhand') {
    if (src.sourceKind === 'offhand') {
      return { text: '副手武器槽（按 Q 一键与主手切换）', textClass: 'text-slate-300', borderClass: 'border-slate-400 bg-[#10141c]/95' };
    }
    if (!src.item.kind.startsWith('W')) {
      return { text: '副手槽仅限武器放入', textClass: 'text-rose-300', borderClass: 'border-rose-500 bg-[#251015]/95' };
    }
    if (src.sourceKind === 'weapon') {
      return { text: '松手交换主手与副手武器 [' + fieldKeys.value.Q + ']', textClass: 'text-cyan-200', borderClass: 'border-cyan-400 bg-[#10212b]/95' };
    }
    return { text: '松手装备至 [Q/副] 副手武器槽', textClass: 'text-cyan-200', borderClass: 'border-cyan-400 bg-[#10212b]/95' };
  }
  if (tgt.kind === 'bag' && tgt.slot) {
    const dst = bagItemAt(tgt.slot);
    if (src.sourceKind === 'bag' && src.fromSlot === tgt.slot) {
      return { text: '原槽位（拖到其它槽位合并或互换，拖到地图丢弃）', textClass: 'text-slate-300', borderClass: 'border-slate-400 bg-[#10141c]/95' };
    }
    if (!dst) {
      if (src.sourceKind === 'weapon' || src.sourceKind === 'offhand') {
        const label = src.sourceKind === 'offhand' ? '副手武器' : '主武器';
        return { text: `松手卸下${label}并放入空槽 [${tgt.slot}]`, textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' };
      }
      return { text: `松手放入空槽 [${tgt.slot}]`, textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' };
    }
    if (src.sourceKind === 'weapon' || src.sourceKind === 'offhand') {
      const label = src.sourceKind === 'offhand' ? '副手武器' : '主武器';
      if (!dst.kind.startsWith('W')) {
        return { text: `非武器无法与${label}互换（请拖至空槽或武器槽）`, textClass: 'text-rose-300', borderClass: 'border-rose-500 bg-[#251015]/95' };
      }
      if (src.sourceKind === 'weapon') {
        const wMerge = canMergeItemsPreview(dst, src.item, false);
        if (wMerge.canMerge) {
          return { text: `松手与 [${tgt.slot}] 同类武器合并`, textClass: 'text-[#98fb98]', borderClass: 'border-[#98fb98] bg-[#12261a]/95' };
        }
      }
      return { text: `松手与 [${tgt.slot}] ${label}互换`, textClass: 'text-cyan-200', borderClass: 'border-cyan-400 bg-[#10212b]/95' };
    }
    const mergeInfo = canMergeItemsPreview(dst, src.item, true);
    if (mergeInfo.canMerge) {
      if (mergeInfo.willTurnPoison) {
        return {
          text: `松手合并到 [${tgt.slot}]（⚠️ 混入毒物，数量 +${src.item.stack}）`,
          textClass: 'text-rose-200',
          borderClass: 'border-rose-400 bg-[#2a1216]/95',
        };
      }
      if (mergeInfo.anyPoison) {
        return {
          text: `松手合并到 [${tgt.slot}]（毒食数量 +${src.item.stack}）`,
          textClass: 'text-amber-200',
          borderClass: 'border-amber-400 bg-[#261c0c]/95',
        };
      }
      return {
        text: `松手合并到 [${tgt.slot}]（数量 +${src.item.stack}）`,
        textClass: 'text-[#98fb98]',
        borderClass: 'border-[#98fb98] bg-[#12261a]/95',
      };
    }
    if (src.sourceKind === 'bag') {
      return { text: `松手与 [${tgt.slot}] 互换位置`, textClass: 'text-cyan-200', borderClass: 'border-cyan-400 bg-[#10212b]/95' };
    }
    if (src.sourceKind === 'chest') {
      return { text: `松手替换 [${tgt.slot}]（原物放回箱内）`, textClass: 'text-amber-300', borderClass: 'border-amber-400 bg-[#261c0c]/95' };
    }
    return { text: `松手替换 [${tgt.slot}]（原物掉在脚边）`, textClass: 'text-amber-300', borderClass: 'border-amber-400 bg-[#261c0c]/95' };
  }
  if (tgt.kind === 'map' && (src.sourceKind === 'bag' || src.sourceKind === 'weapon' || src.sourceKind === 'offhand')) {
    return {
      text: src.sourceKind === 'weapon'
        ? '松手将 [1] 主武器丢弃至角色脚边地面'
        : src.sourceKind === 'offhand'
          ? '松手将 [Q/副] 副手武器丢弃至角色脚边地面'
          : '松手丢弃至角色脚边地面',
      textClass: 'text-rose-300',
      borderClass: 'border-rose-400 bg-[#2b1015]/95',
    };
  }
  return {
    text: src.sourceKind === 'weapon'
      ? '拖到空槽卸下、拖到武器槽互换，或拖到地图丢弃'
      : src.sourceKind === 'bag'
        ? '拖到地图空白处丢弃，或拖至目标槽位合并/互换'
        : '拖至 [2~7] 背包槽位合并/放入，或拖至 [1] 装备/装弹',
    textClass: 'text-slate-300',
    borderClass: 'border-amber-400/75 bg-[#151310]/95',
  };
});

const dragGhostHintText = computed(() => dragGhostHint.value.text);
const dragGhostHintClass = computed(() => dragGhostHint.value.textClass);
const dragGhostBorderClass = computed(() => dragGhostHint.value.borderClass);

const renderer = new ArenaRenderer();
const net = new GameNetClient();
const predictor = new ClientPredictor();

watch(hideSystemCursorForReticle, (visible) => {
  renderer.setCursorReticleVisible(visible);
}, { immediate: true });

const controls = new ArenaControls();
watch(combatInputBlocked, (blocked) => {
  if (blocked) {
    controls.reset();
    cancelFieldDrag();
    exitCursorLock();
    hoveredEnemy.value = null;
  }
}, { flush: 'sync' });

watch(() => dragState.active, (active) => {
  if (active) controls.cancelAttack();
});

function onFocusChange(ev: FocusEvent): void {
  editing.value = isFieldEditor(ev.type === 'focusin' ? ev.target : ev.relatedTarget);
}

function onHudMobility(held: boolean): void {
  controls.setHudMobility(held && !combatInputBlocked.value && !dragState.active);
}

function openSkillsTab(ev?: Event): void {
  blurTarget(ev);
  menuTab.value = 'skills';
  if (isNeoUi.value) {
    neoTeleportModalOpen.value = false;
    terminalOpen.value = true;
  } else {
    menuOpen.value = true;
  }
}

function openTeleportTab(ev?: Event): void {
  blurTarget(ev);
  if (isNeoUi.value) {
    neoTeleportModalOpen.value = true;
  } else {
    menuTab.value = 'teleport';
    menuOpen.value = true;
  }
}

function openEquipTab(ev?: Event): void {
  blurTarget(ev);
  menuTab.value = 'equip';
  if (isNeoUi.value) {
    neoTeleportModalOpen.value = false;
    terminalOpen.value = true;
  } else {
    menuOpen.value = true;
  }
}

function toggleNeoTeleportModal(): void {
  neoTeleportModalOpen.value = !neoTeleportModalOpen.value;
}

function clickClubActive(ev: Event): void {
  blurTarget(ev);
  if (!activeClub.value?.active?.id) return;
  if ((snap.value?.self.activeCd ?? 0) <= 0) {
    controls.active();
  }
}

const activeClub = computed(() => {
  const s = snap.value;
  if (!s) return null;
  return clubs.value.find((c) => c.id === s.self.clubId) ?? null;
});

const hotbarTreeSlots = computed<ActionHotbarSlot[]>(() => {
  const s = snap.value;
  const club = activeClub.value;
  if (!s || !club?.skillTree?.length) return [];
  const out: ActionHotbarSlot[] = [];
  for (const key of ['Z', 'X', 'C'] as const) {
    const cands = club.skillTree.filter((sk) => sk.slotKey === key);
    if (cands.length === 0) continue;
    if (cands.length === 1) {
      out.push({ key, skill: cands[0] });
    } else {
      // Mutually exclusive slot (e.g. Club 4 c4_roar vs c4_sniper)
      const chosen = cands.find((c) => s.self.skillChoices?.[`lock_${c.id}`] === '1');
      if (chosen) {
        out.push({ key, skill: chosen });
      } else {
        out.push({ key, skill: cands[0], needsBranchChoice: s.self.level >= (cands[0].unlockLevel ?? 0) });
      }
    }
  }
  return out;
});

const quickSwitchSkill = computed<ClubTreeSkill | null>(() => {
  const s = snap.value;
  const club = activeClub.value;
  if (!s || !club?.skillTree?.length) return null;
  const sw = club.skillTree.find((sk) => sk.kind === 'switch');
  if (!sw || s.self.level < (sw.unlockLevel ?? 0)) return null;
  return sw;
});

function quickSwitchLabel(skillId: string): string {
  const val = snap.value?.self.skillChoices?.[skillId];
  if (skillId === 'c3_offset') return val === 'off' ? '已关闭' : '已开启';
  if (skillId === 'c5_focus') return val === '1' ? '索敌+视野' : val === '2' ? '探物+寻宝' : '中立';
  return `防:${weaponShortLabel(val || 'WD')}`;
}

const specialCraftHud = ref<SpecialCraftCatalog | null>(null);

const equippedSongCardHud = computed(() =>
  (snap.value?.self.equipment ?? []).find((e) => e.slot === 'accessory' && e.name && e.kind?.startsWith('ss')) ?? null,
);

const equippedWepChangeHud = computed(() => {
  const eq = (snap.value?.self.equipment ?? []).find((e) => e.slot === 'weapon' && e.name && e.kind !== 'WN');
  return getWepChangeInfo(eq, specialCraftHud.value);
});

function clickSingHud(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('sing');
}

function clickWeaponSwapHud(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('weapon_swap', { slot: 1 });
}

function clickCompoundSwitchHud(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('compound_mode_switch', { delta: 1 });
}

let previewCanvas: HTMLCanvasElement | undefined;
function requestPreview(canvas?: HTMLCanvasElement) { previewCanvas = canvas; }

// Copy only when the layout preview opens or resizes, before WebGL discards the frame.
function capturePreview(target: HTMLCanvasElement) {
  const source = getArenaCanvasEl();
  if (!source?.width || !source.height) return;
  previewCanvas = undefined;
  target.width = 680;
  target.height = Math.min(1024, Math.round(680 * source.height / source.width));
  target.getContext('2d')?.drawImage(source, 0, 0, target.width, target.height);
}

function getArenaCanvasEl(): HTMLCanvasElement | null {
  return canvasHost.value?.querySelector('canvas') ?? null;
}

function initLockedMouseCoords(): void {
  const host = canvasHost.value;
  if (!host) return;
  const rect = host.getBoundingClientRect();
  const minX = rect.left + 4;
  const maxX = Math.max(minX, rect.right - 4);
  const minY = rect.top + 4;
  const maxY = Math.max(minY, rect.bottom - 4);
  if (hasLastMouse) {
    lockedMouseX = Math.max(minX, Math.min(maxX, lastMouseX));
    lockedMouseY = Math.max(minY, Math.min(maxY, lastMouseY));
  } else {
    lockedMouseX = rect.left + rect.width * 0.5;
    lockedMouseY = rect.top + rect.height * 0.5;
  }
}

function exitCursorLock(): void {
  const canvas = getArenaCanvasEl();
  if (canvas && document.pointerLockElement === canvas) {
    document.exitPointerLock?.();
  }
}

function toggleCursorLock(): void {
  const canvas = getArenaCanvasEl();
  if (!canvas) return;
  if (document.pointerLockElement === canvas) {
    document.exitPointerLock?.();
    return;
  }
  if (combatInputBlocked.value || terminalOpen.value) return;
  initLockedMouseCoords();
  try {
    const res = canvas.requestPointerLock?.() as unknown as Promise<void> | undefined;
    if (res && typeof res.catch === 'function') {
      res.catch(() => { /* ignore user/browser pointer lock denial */ });
    }
  } catch {
    /* ignore unsupported/denied pointer lock */
  }
}

function onCursorLockBtnClick(ev: Event): void {
  blurTarget(ev);
  toggleCursorLock();
}

function onPointerLockChange(): void {
  const canvas = getArenaCanvasEl();
  const locked = Boolean(canvas && document.pointerLockElement === canvas);
  cursorLocked.value = locked;
  if (locked) {
    initLockedMouseCoords();
    canvasHovered.value = true;
    updateAimFromPointer(lockedMouseX, lockedMouseY);
  }
}

function clickQuickSwitch(ev: Event, skillId: string): void {
  blurTarget(ev);
  net.sendCommand('use_skill', { skillId });
}

function skillBarSlotClass(item: ActionHotbarSlot): string {
  const s = snap.value;
  if (!s || !item.skill) return 'border-slate-700 bg-[#0b0e14] opacity-55';
  if (!s.self.weaponMatched) return 'border-slate-700 bg-[#0b0e14] opacity-55';
  if (s.self.armedSkillId === item.skill.id) return 'border-amber-400 bg-amber-950/65 ring-1 ring-amber-400';
  if (item.needsBranchChoice) return 'border-amber-500/80 bg-[#1a150b]';
  if ((item.skill.unlockLevel ?? 0) > s.self.level) return 'border-slate-700 bg-[#0b0e14] opacity-60';
  if ((s.self.skillCds?.[item.skill.id] ?? 0) > 0) return 'border-slate-600 bg-[#0d111a]';
  if (item.skill.kind === 'active' && (s.self.buffTimers?.[item.skill.id] ?? 0) > 0) return 'border-rose-400 bg-rose-950/55';
  return 'border-[#334155] bg-[#0f1622] hover:border-cyan-400';
}

function hotbarSubText(item: ActionHotbarSlot): string {
  const s = snap.value;
  if (!s || !item.skill) return '--';
  if (item.needsBranchChoice) return '点此抉择';
  if ((item.skill.unlockLevel ?? 0) > s.self.level) return `Lv.${item.skill.unlockLevel}解锁`;
  if (s.self.armedSkillId === item.skill.id) return '下发触发!';
  const cd = s.self.skillCds?.[item.skill.id] ?? 0;
  if (cd > 0) return `${cd.toFixed(1)}s`;
  if (item.skill.maxUses && (s.self.skillUses?.[item.skill.id] ?? 0) >= item.skill.maxUses) return '已耗尽';
  if ((item.skill.rageCost ?? 0) > (s.self.rage ?? 0)) return '怒气不足';
  return '可释放';
}

function hotbarSubTextClass(item: ActionHotbarSlot): string {
  const s = snap.value;
  if (!s || !item.skill) return 'text-slate-500';
  if (s.self.armedSkillId === item.skill.id) return 'text-amber-300 font-bold';
  if (item.needsBranchChoice) return 'text-amber-300';
  if ((item.skill.unlockLevel ?? 0) > s.self.level || (item.skill.rageCost ?? 0) > (s.self.rage ?? 0)) return 'text-slate-500';
  if ((s.self.skillCds?.[item.skill.id] ?? 0) > 0) return 'text-amber-300';
  return 'text-[#98fb98]';
}

function triggerSkillSlot(key: 'Z' | 'X' | 'C'): void {
  const item = hotbarTreeSlots.value.find((it) => it.key === key);
  if (!item || !item.skill) return;
  if (item.needsBranchChoice) {
    const skillId = item.skill.id;
    openSkillsTab();
    nextTick(() => (isNeoUi.value ? terminalRef.value : classicMenuRef.value)?.revealSkill(skillId));
    return;
  }
  net.sendCommand('use_skill', { skillId: item.skill.id });
}

function handleHotbarClick(ev: Event, item: ActionHotbarSlot): void {
  blurTarget(ev);
  triggerSkillSlot(item.key);
}

function openSystemMenu(ev: Event): void {
  blurTarget(ev);
  systemMenuOpen.value = true;
  controls.reset();
}

function openTacticalFromSystem(): void {
  systemMenuOpen.value = false;
  if (isNeoUi.value) {
    terminalOpen.value = true;
  } else {
    menuOpen.value = true;
  }
}

function toggleRingsFromSystem(): void {
  showRings.value = !showRings.value;
  if (isNeoUi.value) saveField({ rings: showRings.value });
  renderer.showDebugRings = showRings.value;
}

function resetZoomFromSystem(): void {
  zoomPct.value = renderer.resetZoom();
}

function onDetachToLobby(): void {
  systemMenuOpen.value = false;
  if (snap.value && (!snap.value.self.alive || snap.value.matchPhase === 'ended')) {
    net.disconnectKeepSession();
    emit('exit-lobby');
    return;
  }
  const tok = net.getSessionToken();
  net.detachToLobby();
  emit('detach-lobby', {
    roomId: props.roomId,
    roomName: activeRoomName.value || props.roomName,
    sessionToken: tok,
    playerName: snap.value?.self.name || props.playerName,
    avatar: snap.value?.self.avatar || props.avatar,
    clubId: snap.value?.self.clubId ?? props.clubId,
    mapName: snap.value?.mapName,
  });
}

function onLeaveRoom(): void {
  onDetachToLobby();
}

function onViewWinners(): void {
  systemMenuOpen.value = false;
  net.disconnectKeepSession();
  emit('view-winners');
}

let rawAimYaw = 0;
let aimDistM = 6.5;
let lastMouseX = 0;
let lastMouseY = 0;
let hasLastMouse = false;
const seenSoundPingIds = new Set<number>();

function updateAimFromPointer(clientX: number, clientY: number): void {
  lastMouseX = clientX;
  lastMouseY = clientY;
  hasLastMouse = true;
  renderer.setCursorFromScreen(clientX, clientY);
  rawAimYaw = renderer.getAimYawFromScreen(clientX, clientY);
  aimDistM = renderer.getAimDistMetersFromScreen(clientX, clientY);
}

let rafId: number | null = null;

function pct(cur: number, max: number): number {
  return Math.max(0, Math.min(100, (cur / Math.max(1, max)) * 100));
}

function stanceLabel(id: string): string {
  switch (id) {
    case 'loot': return '探物';
    case 'combat': return '战斗';
    case 'stealth_defend': return '偷袭+防御';
    case 'heal': return '治疗';
    default: return id;
  }
}

function injuryTagLabel(ch: string): string {
  switch (ch) {
    case 'h': return '伤:头部(命中↓)';
    case 'b': return '伤:胸部(防御↓)';
    case 'a': return '伤:腕部(攻击↓)';
    case 'f': return '伤:足部(移速↓)';
    default: return ch;
  }
}

function ailmentTagLabel(ch: string): string {
  switch (ch) {
    case 'p': return '异常:中毒';
    case 'u': return '异常:烧伤(攻↓)';
    case 'i': return '异常:冻结(速↓/防↓)';
    case 'e': return '异常:麻痹(命中↓)';
    case 'w': return '异常:混乱(防↓)';
    default: return ch;
  }
}

function formatRestrictTime(sec: number): string {
  const s = Math.max(0, Math.ceil(sec));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  const r = s % 60;
  return `${m}:${String(r).padStart(2, '0')}`;
}

function teleportPhaseLabel(ph: string): string {
  switch (ph) {
    case 'casting': return '传送施法前摇 (0~1s)';
    case 'transition': return '跨图跃迁过渡 (1~2s)';
    case 'materializing': return '无敌实体化 (2~3s)';
    case 'ghost': return '落地虚化保护 (+1s)';
    default: return ph;
  }
}

function bagItemAt(slotNum: number): BagItemView | undefined {
  return snap.value?.inventory?.find((x) => x.slot === slotNum);
}

function hotbarSlotClass(slotNum: number): string {
  if (dragState.active && dragState.target.kind === 'bag' && dragState.target.slot === slotNum) {
    const dst = bagItemAt(slotNum);
    if (!dst) {
      return '!border-[#98fb98] !bg-[#163022] ring-1 ring-[#98fb98] text-[#98fb98]';
    }
    if (dragState.source?.sourceKind === 'weapon') {
      if (dst.kind.startsWith('W')) {
        return canMergeItemsPreview(dst, dragState.source.item, false).canMerge
          ? '!border-[#98fb98] !bg-[#153122] ring-1 ring-[#98fb98] text-[#98fb98]'
          : '!border-cyan-400 !bg-[#10232e] ring-1 ring-cyan-400 text-cyan-100';
      }
      return '!border-rose-500 !bg-[#2a1216] ring-1 ring-rose-500 text-rose-100';
    }
    if (dragState.source && canMergeItemsPreview(dst, dragState.source.item, true).canMerge) {
      const m = canMergeItemsPreview(dst, dragState.source.item, true);
      if (m.willTurnPoison) {
        return '!border-rose-400 !bg-[#2b1218] ring-1 ring-rose-400 text-rose-100';
      }
      return '!border-[#98fb98] !bg-[#153122] ring-1 ring-[#98fb98] text-[#98fb98]';
    }
    return '!border-amber-400 !bg-[#2b2010] ring-1 ring-amber-400 text-amber-100';
  }
  const it = bagItemAt(slotNum);
  if (it?.isEquipment) return 'border-[#334155] bg-[#14171f] text-slate-300 hover:border-amber-400';
  if (it?.isAmmo) return 'border-amber-600/70 bg-[#1a1811] text-amber-100 hover:border-amber-300';
  return 'border-[#3b4252] bg-[#11151f] text-slate-100 hover:border-[#98fb98]';
}

function handleDragCommit(src: DragSource, target: DropTarget): void {
  if (isNeoUi.value && (overlayOpen.value || loot.pending.value)) return;
  if (isNeoUi.value && ['ground', 'chest', 'corpse'].includes(src.sourceKind) &&
      target.slot && ['bag', 'weapon', 'offhand'].includes(target.kind)) {
    if (target.kind === 'offhand' && !src.item.kind.startsWith('W')) return;
    if (target.kind === 'weapon' && !/^(W|GB)/.test(src.item.kind)) return;
    loot.drop(src, target.slot);
    return;
  }
  if (target.kind === 'weapon') {
    if (src.sourceKind === 'weapon') return;
    if (src.sourceKind === 'offhand') {
      net.sendCommand('swap_offhand');
      return;
    }
    const isWeapon = src.item.kind.startsWith('W');
    const isAmmo = src.item.kind.startsWith('GB');
    if (!isWeapon && !isAmmo) return;
    if (src.sourceKind === 'bag' && src.fromSlot) {
      if (isAmmo) {
        net.sendCommand('use_slot', { slot: src.fromSlot });
      } else {
        net.sendCommand('equip_slot', { slot: src.fromSlot });
      }
    } else if (src.sourceKind === 'ground' && src.itemId) {
      net.sendCommand('pickup_item', { itemId: src.itemId, targetSlot: 1 });
    } else if (src.sourceKind === 'chest' && src.chestId != null && src.chestItemIdx != null) {
      net.sendCommand('loot_chest', { chestId: src.chestId, itemIdx: src.chestItemIdx, targetSlot: 1 });
    } else if (src.sourceKind === 'corpse' && src.corpseId != null && src.corpseItemIdx != null) {
      net.sendCommand('loot_corpse', { corpseId: src.corpseId, itemIdx: src.corpseItemIdx, targetSlot: 1 });
    }
    return;
  }

  if (target.kind === 'offhand') {
    if (src.sourceKind === 'offhand') return;
    if (src.sourceKind === 'weapon') {
      net.sendCommand('swap_offhand');
      return;
    }
    if (!src.item.kind.startsWith('W')) return;
    if (src.sourceKind === 'bag' && src.fromSlot) {
      net.sendCommand('swap_bag_slots', { fromSlot: src.fromSlot, toSlot: 8 });
    } else if (src.sourceKind === 'ground' && src.itemId) {
      net.sendCommand('pickup_item', { itemId: src.itemId, targetSlot: 8 });
    } else if (src.sourceKind === 'chest' && src.chestId != null && src.chestItemIdx != null) {
      net.sendCommand('loot_chest', { chestId: src.chestId, itemIdx: src.chestItemIdx, targetSlot: 8 });
    } else if (src.sourceKind === 'corpse' && src.corpseId != null && src.corpseItemIdx != null) {
      net.sendCommand('loot_corpse', { corpseId: src.corpseId, itemIdx: src.corpseItemIdx, targetSlot: 8 });
    }
    return;
  }

  if (target.kind === 'bag' && target.slot) {
    if (src.sourceKind === 'weapon') {
      const dst = bagItemAt(target.slot);
      if (dst && !dst.kind.startsWith('W')) return;
      net.sendCommand('swap_bag_slots', { fromSlot: 1, toSlot: target.slot });
      return;
    }
    if (src.sourceKind === 'offhand') {
      const dst = bagItemAt(target.slot);
      if (dst && !dst.kind.startsWith('W')) return;
      net.sendCommand('swap_bag_slots', { fromSlot: 8, toSlot: target.slot });
      return;
    }
    if (src.sourceKind === 'ground' && src.itemId) {
      net.sendCommand('pickup_item', { itemId: src.itemId, targetSlot: target.slot });
    } else if (src.sourceKind === 'chest' && src.chestId != null && src.chestItemIdx != null) {
      net.sendCommand('loot_chest', { chestId: src.chestId, itemIdx: src.chestItemIdx, targetSlot: target.slot });
    } else if (src.sourceKind === 'bag' && src.fromSlot && src.fromSlot !== target.slot) {
      net.sendCommand('swap_bag_slots', { fromSlot: src.fromSlot, toSlot: target.slot });
    } else if (src.sourceKind === 'corpse' && src.corpseId != null && src.corpseItemIdx != null) {
      net.sendCommand('loot_corpse', { corpseId: src.corpseId, itemIdx: src.corpseItemIdx, targetSlot: target.slot });
    }
    return;
  }

  if (target.kind === 'map') {
    if (src.sourceKind === 'weapon') {
      net.sendCommand('drop_slot', { slot: 1 });
    } else if (src.sourceKind === 'offhand') {
      net.sendCommand('drop_slot', { slot: 8 });
    } else if (src.sourceKind === 'bag' && src.fromSlot) {
      net.sendCommand('drop_slot', { slot: src.fromSlot });
    }
  }
}

function onWeaponHandlePointerDown(ev: PointerEvent): void {
  const s = snap.value?.self;
  if (!s?.weaponKey || s.weaponKey === 'WN' || !equippedWeaponView.value) return;
  controls.cancelAttack();
  startDragImmediate(ev, { sourceKind: 'weapon', fromSlot: 1, item: { ...equippedWeaponView.value } }, handleDragCommit);
}

function onWeaponHotbarPointerDown(ev: PointerEvent): void {
  const s = snap.value?.self;
  if (!s?.weaponKey || s.weaponKey === 'WN' || !equippedWeaponView.value) return;
  controls.cancelAttack();
  startDragWithThreshold(ev, { sourceKind: 'weapon', fromSlot: 1, item: { ...equippedWeaponView.value } }, handleDragCommit);
}

function onRadarTeleport(mapId: number): void {
  radarModalOpen.value = false;
  net.sendCommand('teleport', { mapId });
}

function onHotbarHandlePointerDown(ev: PointerEvent, slotNum: number): void {
  const it = bagItemAt(slotNum);
  if (!it) return;
  controls.cancelAttack();
  startDragImmediate(ev, { sourceKind: 'bag', fromSlot: slotNum, item: { ...it } }, handleDragCommit);
}

function onHotbarSlotPointerDown(ev: PointerEvent, slotNum: number): void {
  const it = bagItemAt(slotNum);
  if (!it) return;
  controls.cancelAttack();
  startDragWithThreshold(
    ev,
    { sourceKind: 'bag', fromSlot: slotNum, item: { ...it } },
    handleDragCommit,
    () => onBagSlotClick(ev, slotNum),
  );
}

function onGroundHandlePointerDown(ev: PointerEvent, gi: GroundItemView): void {
  controls.cancelAttack();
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
    handleDragCommit,
  );
}

function onGroundTempClick(ev: Event, gi: GroundItemView): void {
  blurTarget(ev);
  net.sendCommand('pickup_item', { itemId: gi.id, targetSlot: 0 });
}

function onChestHandlePointerDown(ev: PointerEvent, chestId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    { sourceKind: 'chest', chestId, chestItemIdx: ci.slot, item: { ...ci } },
    handleDragCommit,
  );
}

function onChestTempClick(ev: Event, chestId: number, ci: BagItemView): void {
  blurTarget(ev);
  net.sendCommand('loot_chest', { chestId, itemIdx: ci.slot, targetSlot: 0 });
}

function onQuickOpenChest(ev: Event): void {
  blurTarget(ev);
  net.sendCommand('interact');
  if (!isNeoUi.value) {
    menuTab.value = 'nearby';
    menuOpen.value = true;
  }
}

function logClass(ch: string): string {
  if (ch === 'combat') return 'text-rose-300';
  if (ch === 'loot') return 'text-emerald-300';
  if (ch === 'achievement') return 'text-amber-300 font-bold';
  if (ch === 'dialogue') return 'text-amber-100';
  if (ch === 'lastword') return 'text-amber-300 font-semibold';
  if (ch === 'broadcast') return 'text-amber-300 font-bold';
  if (ch === 'chat_team') return 'text-cyan-200';
  if (ch === 'chat_public') return 'text-slate-100';
  if (ch === 'chat_story') return 'text-[#98fb98]';
  if (ch === 'chat_lastword') return 'text-rose-400';
  if (ch === 'chat_notice') return 'text-amber-300 font-semibold';
  if (ch === 'chat_system') return 'text-amber-300';
  return 'text-sky-200';
}

function formatLogText(lg: LogEntry): string {
  if (lg.channel === 'chat_public' && lg.sender) return `【全员】${lg.sender}：${lg.text}`;
  if (lg.channel === 'chat_team' && lg.sender) return `【队伍】${lg.sender}：${lg.text}`;
  if (lg.channel === 'chat_story') return lg.sender ? `【剧情】${lg.sender}：${lg.text}` : `【剧情】${lg.text}`;
  if (lg.channel === 'chat_lastword') return `【遗言】${lg.text}`;
  if (lg.channel === 'chat_notice') return `【公告】${lg.text}`;
  if (lg.channel === 'chat_system') return `【系统】${lg.text}`;
  return lg.text;
}

function switchLogTab(ev: Event, tab: 'status' | 'news' | 'chat'): void {
  blurTarget(ev);
  logTab.value = tab;
  if (tab === 'status') unreadStatus.value = 0;
  else if (tab === 'news') unreadNews.value = 0;
  else unreadChat.value = 0;
  if (!logMinimized.value) {
    nextTick(() => {
      if (logListRef.value) {
        logListRef.value.scrollTop = logListRef.value.scrollHeight;
      }
    });
  }
}

function submitChat(): void {
  const txt = chatInput.value.trim();
  if (!txt) return;
  const scope = chatScope.value === 'team' && snap.value?.self.teamId ? 'team' : 'public';
  net.sendCommand('chat', { scope, text: txt });
  chatInput.value = '';
}

function sendChatMessage(scope: 'public' | 'team', txt: string): void {
  const clean = txt.trim();
  if (!clean) return;
  const finalScope = scope === 'team' && snap.value?.self.teamId ? 'team' : 'public';
  net.sendCommand('chat', { scope: finalScope, text: clean });
}

function blurTarget(ev?: Event): void {
  const el = ev?.currentTarget as HTMLElement | undefined;
  el?.blur();
}

function sendCmd(ev: Event, type: string, payload?: unknown): void {
  blurTarget(ev);
  net.sendCommand(type, payload);
}

function sendMenuCmd(type: string, payload?: unknown): void {
  net.sendCommand(type, payload);
}

function toggleMenu(ev: Event): void {
  blurTarget(ev);
  menuOpen.value = !menuOpen.value;
}

function openNearbyTab(ev: Event): void {
  blurTarget(ev);
  menuTab.value = 'nearby';
  menuOpen.value = true;
}

function doZoom(ev: Event, delta: number): void {
  blurTarget(ev);
  zoomPct.value = renderer.zoomBy(delta);
}

function doZoomReset(ev: Event): void {
  blurTarget(ev);
  zoomPct.value = renderer.resetZoom();
}

function onBagSlotClick(ev: Event, slotNum: number): void {
  blurTarget(ev);
  triggerBagSlotUse(slotNum);
}

function triggerBagSlotUse(slotNum: number): void {
  const item = bagItemAt(slotNum);
  if (!item) return;
  if (item.needsTarget && item.targetKind === 'deathnote') {
    controls.reset();
    deathNoteModal.value = { slot: item.slot, itemName: item.name };
    return;
  }
  if (item.needsTarget) {
    controls.reset();
    targetTextArg.value = '';
    pendingTargetItem.value = { source: item };
    return;
  }
  net.sendCommand('use_slot', { slot: slotNum });
}

function onDeathNoteSubmit(payload: import('../game/types').UseDeathNotePayload): void {
  net.sendCommand('use_deathnote', payload);
  deathNoteModal.value = null;
}

function confirmTargetItemUse(targetSlot: number): void {
  const pend = pendingTargetItem.value;
  if (!pend) return;
  if (pend.source.targetKind === 'rename_item' && !targetTextArg.value.trim()) {
    return;
  }
  net.sendCommand('use_slot', {
    slot: pend.source.slot,
    targetSlot,
    textArg: targetTextArg.value.trim(),
  });
  pendingTargetItem.value = null;
  targetTextArg.value = '';
}

function onReEntry(): void {
  controls.reset();
  net.disconnectKeepSession();
  emit('re-entry');
}

function handleInteractKey(): void {
  if (isNeoUi.value) {
    loot.interact();
    return;
  }
  if (snap.value?.nearDoorId || snap.value?.nearDeviceId) {
    net.sendCommand('interact');
    return;
  }
  if (nearbyUnopenedChest.value && !nearbyUnopenedChest.value.dormant) {
    net.sendCommand('interact');
    menuTab.value = 'nearby';
    menuOpen.value = true;
    return;
  }
  if (nearbyOpenedChestItems.value.length > 0 || nearbyCorpsesCount.value > 0 || nearbyGroundItems.value.length >= 2) {
    menuTab.value = 'nearby';
    menuOpen.value = true;
    return;
  }
  net.sendCommand('interact');
}

function toggleLogCollapse(ev: Event): void {
  blurTarget(ev);
  logMinimized.value = !logMinimized.value;
  if (!logMinimized.value) {
    nextTick(() => {
      if (logListRef.value) {
        logListRef.value.scrollTop = logListRef.value.scrollHeight;
      }
    });
  }
}

function closeTopPanel(): void {
  if (cancelFieldDrag()) return;
  if (settingsRef.value) settingsRef.value.back();
  else if (systemMenuOpen.value) systemMenuOpen.value = false;
  else if (radarModalOpen.value) radarModalOpen.value = false;
  else if (itemPromptOpen.value) itemPromptOpen.value = false;
  else if (deathNoteModal.value) deathNoteModal.value = null;
  else if (pendingTargetItem.value) pendingTargetItem.value = null;
  else if (neoTeleportModalOpen.value) neoTeleportModalOpen.value = false;
  else if (profileOpen.value) profileOpen.value = false;
  else if (loot.pending.value) loot.cancel();
  else if (cursorLocked.value) exitCursorLock();
  else if (isNeoUi.value && neoBottomCommsRef.value?.isHistoryOpen()) neoBottomCommsRef.value.closeHistory();
  else if (isNeoUi.value && terminalOpen.value) terminalOpen.value = false;
  else if (!isNeoUi.value && menuOpen.value) menuOpen.value = false;
  else if (snap.value?.self.channelKind) net.sendCommand('cancel_channel');
  else systemMenuOpen.value = true;
}

function onKeyDown(e: KeyboardEvent): void {
  if (e.isComposing || e.defaultPrevented || presentationOpen.value) return;
  const code = actionCode(e.code);
  if (isFieldEditor(e.target)) {
    if (code === 'Escape') e.target.blur();
    return;
  }
  if (code === 'Escape') {
    e.preventDefault();
    if (!e.repeat) closeTopPanel();
    return;
  }
  if (code === 'KeyM' && neoTeleportModalOpen.value && !systemMenuOpen.value && !radarModalOpen.value) {
    if (!e.repeat) neoTeleportModalOpen.value = false;
    return;
  }
  if (isNeoUi.value && !overlayOpen.value && !layoutEditing.value && !dragState.active &&
      !e.altKey && !e.ctrlKey && !e.metaKey) {
    if (code === 'Tab') {
      e.preventDefault();
      if (e.repeat) return;
      if (terminalOpen.value) terminalOpen.value = false;
      else openEquipTab();
      return;
    }
    if (profileOpen.value) return;
    if (loot.pending.value) {
      if (!e.repeat && /^(Digit|Numpad)[2-7]$/.test(code)) loot.replace(Number(code.slice(-1)));
      if (!e.repeat && code === 'KeyF') loot.confirm();
      if (/^(Digit|Numpad)[2-7]$/.test(code) || code === 'KeyF') return;
    }
    if (terminalOpen.value) {
      if (e.repeat) return;
      if (code === 'KeyM') openTeleportTab();
      if (!loot.pending.value && code === 'KeyQ') net.sendCommand('swap_offhand');
      if (!loot.pending.value && code === 'KeyF') loot.interact(true);
      if (!loot.pending.value && /^(Digit|Numpad)[2-7]$/.test(code)) triggerBagSlotUse(Number(code.slice(-1)));
      if (!LIVE_MENU_KEYS.has(code)) return;
    }
  }
  if (combatInputBlocked.value || dragState.active) return;
  if (code === 'ControlLeft' || code === 'ControlRight') {
    if (!e.repeat) controls.ctrlTapPending = true;
    return;
  }
  controls.ctrlTapPending = false;
  if (!code || e.ctrlKey || e.altKey || e.metaKey) return;
  if (['Space', 'ShiftLeft', 'ShiftRight', 'Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight'].includes(code)) {
    e.preventDefault();
  }
  if (code === 'Equal' || code === 'NumpadAdd' || code === 'Minus' || code === 'NumpadSubtract') {
    e.preventDefault();
    zoomPct.value = renderer.zoomBy(code === 'Equal' || code === 'NumpadAdd' ? 4 : -4);
    return;
  }
  // Repeats from a key held through chat, a modal or a window blur must not resume an action.
  if (e.repeat || controls.keys.has(code)) return;
  if (code === 'Enter' && isNeoUi.value) {
    e.preventDefault();
    neoBottomCommsRef.value?.focusChatInput();
    return;
  }
  if (code === 'KeyJ') {
    controls.pressAttack('keyboard', snap.value?.self);
    return;
  }
  controls.keys.add(code);
  switch (code) {
    case 'Digit0': case 'Numpad0': zoomPct.value = renderer.resetZoom(); break;
    case 'Tab':
      menuOpen.value = !menuOpen.value;
      break;
    case 'KeyM':
      if (isNeoUi.value) toggleNeoTeleportModal();
      else menuOpen.value = !menuOpen.value;
      break;
    case 'ShiftLeft': case 'ShiftRight': case 'Space': controls.mobilityTap(); break;
    case 'KeyZ': case 'KeyX': case 'KeyC': triggerSkillSlot(code === 'KeyZ' ? 'Z' : code === 'KeyX' ? 'X' : 'C'); break;
    case 'KeyL': e.preventDefault(); toggleCursorLock(); break;
    case 'KeyQ': net.sendCommand('swap_offhand'); break;
    case 'KeyR': net.sendCommand('reload'); break;
    case 'KeyF': handleInteractKey(); break;
    case 'KeyE': if (activeClub.value?.active?.id) controls.active(); break;
    default:
      if (/^(Digit|Numpad)[2-7]$/.test(code)) triggerBagSlotUse(Number(code.slice(-1)));
  }
}

function onKeyUp(e: KeyboardEvent): void {
  const code = actionCode(e.code);
  if (code === 'KeyJ') {
    controls.releaseAttack('keyboard', snap.value?.self);
    return;
  }
  if (code === 'ControlLeft' || code === 'ControlRight') {
    if (controls.ctrlTapPending && !combatInputBlocked.value && !dragState.active) net.sendCommand('stance_cycle');
    controls.ctrlTapPending = false;
  }
  controls.keys.delete(code);
}

function onWindowBlur(): void {
  controls.reset();
  hoveredEnemy.value = null;
  canvasHovered.value = false;
  if (connected.value && snap.value) {
    const seq = net.sendInput(0, 0, rawAimYaw, 0, aimDistM);
    predictor.predictStep(seq, 0, 0, snap.value);
  }
}

function isArenaCanvasTarget(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  return Boolean(el && el.tagName === 'CANVAS' && canvasHost.value?.contains(el));
}

function onPointerMove(e: PointerEvent): void {
  canvasHovered.value = cursorLocked.value || isArenaCanvasTarget(e.target);
  if (combatInputBlocked.value || dragState.active) {
    hoveredEnemy.value = null;
    return;
  }
  if (cursorLocked.value) {
    const host = canvasHost.value;
    if (host) {
      const rect = host.getBoundingClientRect();
      const minX = rect.left + 4;
      const maxX = Math.max(minX, rect.right - 4);
      const minY = rect.top + 4;
      const maxY = Math.max(minY, rect.bottom - 4);
      lockedMouseX = Math.max(minX, Math.min(maxX, lockedMouseX + e.movementX));
      lockedMouseY = Math.max(minY, Math.min(maxY, lockedMouseY + e.movementY));
    }
  }
  const px = cursorLocked.value ? lockedMouseX : e.clientX;
  const py = cursorLocked.value ? lockedMouseY : e.clientY;
  // A click on a HUD action must use the last aim on the battlefield.
  if (canvasHovered.value || controls.mouseDown) updateAimFromPointer(px, py);
  hoveredEnemy.value = canvasHovered.value ? renderer.hitTestEnemyAtScreen(px, py) : null;
}

function onViewportRectDirty(): void {
  renderer.refreshCanvasRect();
}

function isUiInteractionTarget(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  if (!el) return true;
  if (!isArenaCanvasTarget(el)) return true;
  return Boolean(el.closest('[data-ui-panel="true"], [data-drop-zone], .dts-panel, .neo-hud-frame, button, input, select, textarea, a'));
}

function onMouseDown(e: MouseEvent): void {
  if (combatInputBlocked.value || isDragOrRecent()) return;
  if (!cursorLocked.value && isUiInteractionTarget(e.target)) return;
  if (e.ctrlKey) controls.ctrlTapPending = false;
  updateAimFromPointer(cursorLocked.value ? lockedMouseX : e.clientX, cursorLocked.value ? lockedMouseY : e.clientY);
  const self = snap.value?.self;
  if (e.button === 0) controls.pressAttack('mouse', self);
  if (e.button === 2 && self && (self.weaponKey === 'WD' || (self.armedMines + self.pendingMines) > 0)) {
    net.sendCommand('detonate');
  }
}

function onMouseUp(e: MouseEvent): void {
  if (e.button !== 0 || !controls.mouseDown) return;
  if (combatInputBlocked.value || isDragOrRecent()) {
    controls.cancelAttack();
    return;
  }
  updateAimFromPointer(cursorLocked.value ? lockedMouseX : e.clientX, cursorLocked.value ? lockedMouseY : e.clientY);
  controls.releaseAttack('mouse', snap.value?.self);
}

function onWheel(e: WheelEvent): void {
  if (e.deltaY === 0 || !snap.value?.self.weaponAltKey || combatInputBlocked.value || dragState.active) return;
  if (!cursorLocked.value) {
    const el = e.target as HTMLElement | null;
    if (el?.closest('[data-ui-panel="true"], input, textarea, select, .dts-panel, .neo-hud-frame')) {
      return;
    }
  }
  e.preventDefault();
  const now = performance.now();
  if (now - lastWheelSwitchMs < 90) return;
  lastWheelSwitchMs = now;
  net.sendCommand('compound_mode_switch', { delta: e.deltaY > 0 ? 1 : -1 });
}

function onContextMenu(e: MouseEvent): void {
  const el = e.target as HTMLElement | null;
  if (el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.isContentEditable)) {
    return;
  }
  e.preventDefault();
}

function onWindowResize(): void {
  scheduleRendererResize();
}

let canvasResizeObserver: ResizeObserver | null = null;
let resizeRafId: number | null = null;

function syncRendererViewport(): void {
  renderer.resize();
  const h = canvasHost.value?.clientHeight ?? 0;
  zoomPct.value = renderer.setViewportBasePpm(isNeoUi.value && h > 0 ? h : null);
}

function scheduleRendererResize(): void {
  if (resizeRafId !== null) return;
  resizeRafId = requestAnimationFrame(() => {
    resizeRafId = null;
    syncRendererViewport();
  });
}

watch(isNeoUi, (neo) => {
  controls.reset();
  if (neo && menuTab.value === 'nearby') {
    menuTab.value = 'equip';
  }
  loot.cancel();
  cancelFieldDrag();
  terminalOpen.value = false;
  menuOpen.value = false;
  layoutEditing.value = false;
  if (!neo) {
    neoTeleportModalOpen.value = false;
  }
  nextTick(() => scheduleRendererResize());
});

watch(terminalOpen, (open) => {
  cancelFieldDrag();
  if (open) {
    controls.cancelAttack();
    exitCursorLock();
    neoBottomCommsRef.value?.closeHistory();
    if (menuTab.value !== 'equip') loot.cancel();
  }
});
watch(presentationOpen, (open) => {
  if (!open) return;
  terminalOpen.value = false;
  layoutEditing.value = false;
  systemMenuOpen.value = false;
  neoTeleportModalOpen.value = false;
  loot.cancel();
});

onMounted(async () => {
  onWindowResize();
  renderer.showDebugRings = showRings.value;
  audioMgr.init();
  void loadSpecialCraftCatalog().then((sc) => {
    specialCraftHud.value = sc;
  });
  if (canvasHost.value) {
    await renderer.init(canvasHost.value);
    syncRendererViewport();
    if (typeof ResizeObserver !== 'undefined') {
      canvasResizeObserver = new ResizeObserver(() => {
        scheduleRendererResize();
      });
      canvasResizeObserver.observe(canvasHost.value);
    }
  }

  window.addEventListener('resize', onWindowResize);
  window.addEventListener('scroll', onViewportRectDirty, { passive: true });
  window.addEventListener('keydown', onKeyDown);
  window.addEventListener('keyup', onKeyUp);
  window.addEventListener('blur', onWindowBlur);
  document.addEventListener('focusin', onFocusChange);
  document.addEventListener('focusout', onFocusChange);
  window.addEventListener('pointermove', onPointerMove, { passive: true });
  window.addEventListener('mousedown', onMouseDown);
  window.addEventListener('mouseup', onMouseUp);
  window.addEventListener('wheel', onWheel, { passive: false });
  window.addEventListener('contextmenu', onContextMenu, { capture: true });
  document.addEventListener('pointerlockchange', onPointerLockChange);

  net.connect(
    {
      roomId: props.roomId,
      token: props.token,
      sessionToken: props.sessionToken,
      name: props.playerName,
      club: props.clubId,
      avatar: props.avatar,
      ticketId: props.ticketId,
      spawnMapId: props.spawnMapId,
      motto: props.motto,
      killMsg: props.killMsg,
      lastWord: props.lastWord,
    },
    {
      onStatus: (ok) => { connected.value = ok; },
      onRtt: (ms) => { rttMs.value = ms; },
      onReconnectState: (active, attempt) => {
        reconnecting.value = active;
        reconnectAttempt.value = attempt;
      },
      onWelcome: (_id, list, info) => {
        clubs.value = list;
        lastSeenRadarSeq = 0;
        lastSeenItemPromptSeq = 0;
        activeRadarReport.value = null;
        activeItemPrompt.value = null;
        radarModalOpen.value = false;
        itemPromptOpen.value = false;
        deathNoteModal.value = null;
        if (info?.roomName) activeRoomName.value = info.roomName;
        if (info?.roomMode) roomMode.value = info.roomMode;
        if (info?.audio) {
          audioMgr.setCatalog(info.audio);
        }
        if (info?.sessionToken) {
          emit('session-ready', {
            roomId: info.roomId || props.roomId,
            roomName: info.roomName || activeRoomName.value || props.roomName,
            sessionToken: info.sessionToken,
            playerName: props.playerName,
            avatar: props.avatar,
            clubId: props.clubId,
          });
        }
        if (info?.resumed) {
          statusLogs.value.push({
            channel: 'system',
            text: '连接成功，已恢复当前战局角色状态。',
            ts: new Date().toTimeString().slice(0, 8),
          });
        }
      },
      onSnapshot: (s) => {
        snap.value = markRaw(s);
        if (s.eventStory?.pages?.length) {
          activeEventStory.value = s.eventStory;
          eventStoryOpen.value = true;
        }
        if (s.radarReport && s.radarReport.scanSeq > lastSeenRadarSeq) {
          lastSeenRadarSeq = s.radarReport.scanSeq;
          activeRadarReport.value = s.radarReport;
          radarModalOpen.value = true;
        }
        if (s.itemPrompt && s.itemPrompt.promptSeq > lastSeenItemPromptSeq) {
          lastSeenItemPromptSeq = s.itemPrompt.promptSeq;
          activeItemPrompt.value = s.itemPrompt;
          itemPromptOpen.value = true;
        }
        if (s.matchPhase === 'ended') {
          deathStage.value = 'none';
          const endKey = `${s.endingType || 'ended'}:${(s.winnerNames || []).join(',')}`;
          if (shownEndingKey.value !== endKey) {
            shownEndingKey.value = endKey;
            endingStage.value = 'summary';
            if ((s.ending?.pages?.length ?? 0) > 0) {
              endingStoryOpen.value = true;
            } else if (s.ending?.isWinner && s.ending?.report) {
              startEndingReportTransition();
            }
          }
        } else {
          if (shownEndingKey.value !== '') {
            shownEndingKey.value = '';
            endingStoryOpen.value = false;
            endingStage.value = 'summary';
          }
          if (!s.self.alive) {
            const deathKey = `${s.self.id}:${s.death?.stateCode || 0}:${s.death?.deathCause || ''}`;
            if (shownDeathKey.value !== deathKey) {
              shownDeathKey.value = deathKey;
              deathStage.value = 'modal';
            }
          } else if (s.self.alive && shownDeathKey.value !== '') {
            shownDeathKey.value = '';
            deathStage.value = 'none';
          }
        }
        predictor.reconcile(s);
        rollbackCount.value = predictor.rollbackCount;
        audioMgr.syncBooks(s.bgmBooks, s.bgmReason, s.mapId);
        audioMgr.syncWeatherAmbience(s.weatherId, s.weatherExposure ?? getMapWeatherExposure(s.mapId), weatherQuality.value);
        for (const sp of s.soundPings ?? []) {
          if (!seenSoundPingIds.has(sp.id)) {
            seenSoundPingIds.add(sp.id);
            audioMgr.playSoundPing(sp.kind, torusDist(sp.x, sp.y, s.self.x, s.self.y));
          }
        }
        if (seenSoundPingIds.size > 200) {
          const active = new Set((s.soundPings ?? []).map((p) => p.id));
          for (const id of seenSoundPingIds) {
            if (!active.has(id)) seenSoundPingIds.delete(id);
          }
        }
        for (const ev of s.speeches ?? []) {
          if (isNeoUi.value) {
            neoBottomCommsRef.value?.enqueueSpeech(ev);
          } else {
            classicSpeechBarRef.value?.enqueue(ev);
          }
          if (!ev.global && ev.mapId === s.mapId) {
            renderer.pushSpeechBubble(ev);
          }
        }
      },
      onLog: (entry) => {
        if (entry.channel === 'achievement') {
          const tid = ++achievementToastSeq;
          achievementToasts.value.push({ id: tid, text: entry.text });
          if (achievementToasts.value.length > 4) achievementToasts.value.shift();
          window.setTimeout(() => {
            achievementToasts.value = achievementToasts.value.filter((t) => t.id !== tid);
          }, 6000);
        }
        let destTab: 'status' | 'news' | 'chat' = 'status';
        let targetList = statusLogs.value;
        if (entry.channel === 'broadcast') {
          destTab = 'news';
          targetList = newsLogs.value;
        } else if (
          entry.channel === 'chat_public' ||
          entry.channel === 'chat_team' ||
          entry.channel === 'chat_story' ||
          entry.channel === 'chat_lastword' ||
          entry.channel === 'chat_notice' ||
          entry.channel === 'chat_system'
        ) {
          destTab = 'chat';
          targetList = chatLogs.value;
        }
        targetList.push(normalizeFieldHint(entry));
        if (targetList.length > 80) targetList.shift();
        if (logTab.value !== destTab) {
          if (destTab === 'status') unreadStatus.value += 1;
          else if (destTab === 'news') unreadNews.value += 1;
          else unreadChat.value += 1;
        } else if (!logMinimized.value) {
          nextTick(() => {
            if (logListRef.value) {
              logListRef.value.scrollTop = logListRef.value.scrollHeight;
            }
          });
        }
      },
    },
  );

  const FIXED_DT = 1 / 30;
  let simAccum = 0;

  const emitFixedInputStep = () => {
    const blocked = combatInputBlocked.value || dragState.active;
    const mx = blocked ? 0 : controls.moveX;
    const my = blocked ? 0 : controls.moveY;
    const yaw = controls.aimYaw(rawAimYaw, snap.value?.self);
    const bits = controls.consumeActions();
    const seq = net.sendInput(mx, my, yaw, blocked ? 0 : bits, aimDistM);
    predictor.predictStep(seq, mx, my, snap.value);
  };

  let lastFrameMs = performance.now();
  const frame = (now: number) => {
    const dtSec = Math.min(0.1, Math.max(0.001, (now - lastFrameMs) / 1000));
    lastFrameMs = now;
    simAccum += dtSec;
    let steps = 0;
    while (simAccum >= FIXED_DT && steps < 3) {
      emitFixedInputStep();
      simAccum -= FIXED_DT;
      steps += 1;
    }
    if (simAccum >= FIXED_DT) {
      simAccum = simAccum % FIXED_DT;
    }
    const alpha = simAccum / FIXED_DT;

    if (snap.value) {
      const predPos = predictor.sampleVisualPos(dtSec, alpha);
      renderer.render(
        snap.value,
        predPos,
        dtSec,
        hasLastMouse ? { yaw: controls.aimYaw(rawAimYaw, snap.value.self), distM: aimDistM } : undefined,
      );
      if (previewCanvas) capturePreview(previewCanvas);
      const selfX = predPos?.x ?? snap.value.self.x;
      const selfY = predPos?.y ?? snap.value.self.y;
      if (isNeoUi.value) {
        neoRightDockRef.value?.drawRadar(snap.value, selfX, selfY, now);
      } else {
        classicRadarRef.value?.draw(snap.value, selfX, selfY, now);
      }
    }
    rafId = requestAnimationFrame(frame);
  };
  rafId = requestAnimationFrame(frame);
});

onBeforeUnmount(() => {
  cancelFieldDrag();
  window.removeEventListener('resize', onWindowResize);
  window.removeEventListener('scroll', onViewportRectDirty);
  window.removeEventListener('keydown', onKeyDown);
  window.removeEventListener('keyup', onKeyUp);
  window.removeEventListener('blur', onWindowBlur);
  document.removeEventListener('focusin', onFocusChange);
  document.removeEventListener('focusout', onFocusChange);
  window.removeEventListener('pointermove', onPointerMove);
  window.removeEventListener('mousedown', onMouseDown);
  window.removeEventListener('mouseup', onMouseUp);
  window.removeEventListener('wheel', onWheel);
  window.removeEventListener('contextmenu', onContextMenu, { capture: true });
  document.removeEventListener('pointerlockchange', onPointerLockChange);
  exitCursorLock();
  canvasResizeObserver?.disconnect();
  canvasResizeObserver = null;
  if (resizeRafId !== null) cancelAnimationFrame(resizeRafId);
  if (rafId !== null) cancelAnimationFrame(rafId);
  neoBottomCommsRef.value?.clearSpeech();
  classicSpeechBarRef.value?.clear();
  net.disconnect();
  audioMgr.destroy();
  renderer.destroy();
});
</script>
