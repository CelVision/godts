<template>
  <!-- ====================================================================
       NEO MODE: Investigator Dossier × 金龙通讯社号外 + 智能战况种子字符画
       ==================================================================== -->
  <div v-if="isNeoUi" class="space-y-4">
    <!-- Active AFK Session Strip -->
    <div
      v-if="activeSession"
      class="p-3 border-[1.5px] border-[#b91c1c] bg-[#fef2f2] flex flex-wrap items-center justify-between gap-3 text-[13px]"
    >
      <div class="space-y-0.5">
        <div class="font-bold text-[#991b1b]">
          正在进行的调查任务 · {{ activeSession.roomName }}
        </div>
        <div class="text-[12px] text-[#4c463d] flex flex-wrap gap-x-4 gap-y-0.5">
          <span>调查员：<strong class="text-[#1d1b18]">{{ activeSession.playerName }}</strong></span>
          <span>当前区域：<strong class="text-[#1d1b18]">{{ activeSession.mapName || '虚拟幻境' }}</strong></span>
          <span>挂机处死倒计时：<strong class="font-mono text-[#b91c1c]">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</strong></span>
        </div>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <button type="button" class="neo-dossier-seal-btn !h-9 !px-4 !text-[13px]" @click="$emit('resume-game', activeSession.roomId)">
          返回游戏
        </button>
      </div>
    </div>

    <!-- Main Two-Column Dossier Grid -->
    <div class="neo-dossier-grid">
      <!-- LEFT COLUMN: Investigator ID (clipped top-left) -> Broadcast -> Friend Links -> Room Feed -->
      <aside>
        <!-- 1. Clipped Investigator ID Card / Typewriter Auth -->
        <section class="neo-dossier-idcard">
          <!-- Two-layer Metallic Paperclip -->
          <svg class="neo-dossier-clip-behind" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
            <path d="M8 14 V40 C8 46 20 46 20 40 V10 C20 3 6 3 6 10 V28" stroke="#52525b" stroke-width="2.8" stroke-linecap="round" />
          </svg>
          <svg class="neo-dossier-clip-on" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
            <defs>
              <linearGradient id="neo-dossier-card-clip-chrome" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stop-color="#f8fafc" />
                <stop offset="35%" stop-color="#9ca3af" />
                <stop offset="68%" stop-color="#f1f5f9" />
                <stop offset="100%" stop-color="#3f3f46" />
              </linearGradient>
            </defs>
            <path d="M6 17 V36 C6 41 18 41 18 36 V13 C18 9 11 9 11 13 V32" stroke="url(#neo-dossier-card-clip-chrome)" stroke-width="2.8" stroke-linecap="round" />
          </svg>

          <div class="neo-dossier-idcard-tag">{{ user ? `ID // ${user.username.toUpperCase()}` : 'ACCESS // AUTH' }}</div>

          <template v-if="!user">
            <div class="font-bold text-[15px] mb-2 mt-2" style="font-family: var(--dossier-font-head); padding-left: 44px;">
              调查员身份核验
            </div>
            <form class="space-y-2" @submit.prevent="submitLogin">
              <input
                id="dossier-login-username"
                v-model="usernameInput"
                name="username"
                type="text"
                autocomplete="username"
                maxlength="24"
                placeholder="账号 / 调查员代号"
                class="w-full"
              />
              <input
                id="dossier-login-password"
                v-model="passwordInput"
                name="password"
                type="password"
                autocomplete="current-password"
                maxlength="32"
                placeholder="通行口令"
                class="w-full"
              />
              <div v-if="authError" class="text-[12px] text-[#b91c1c] bg-[#fef2f2] border border-[#b91c1c]/50 px-2 py-1">
                {{ authError }}
              </div>
              <div class="flex items-center gap-2">
                <button
                  type="submit"
                  class="neo-dossier-btn flex-1 !bg-[#23201c] !text-[#f6f1e6]"
                  :disabled="authBusy"
                >
                  {{ authBusy ? '核验中…' : '登录档案' }}
                </button>
                <button type="button" class="neo-dossier-btn" @click="go('/register')">
                  账号注册
                </button>
              </div>
            </form>
            <div class="mt-2.5 pt-2 border-t border-dashed border-[#c6beae] text-[12px] flex items-center justify-between gap-2 text-[#766d60]">
              <span>未登记访客</span>
              <a href="/entry" @click.prevent="handleGuestEnter">游客快捷通道 →</a>
            </div>
          </template>

          <template v-else>
            <div class="flex items-start gap-3 mt-2">
              <div class="shrink-0 w-[64px] h-[74px] border border-[#23201c] bg-[#ece5d6] p-0.5">
                <img :src="`/img/${user.avatar}`" alt="调查员头像" class="w-full h-full object-cover" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span
                    class="neo-dossier-title-badge"
                    :class="activeUserTitleClass"
                  >
                    【{{ activeUserTitle.name }}】
                  </span>
                </div>
                <div class="text-[19px] font-black leading-tight mt-1 truncate" style="font-family: var(--dossier-font-head);">
                  {{ user.displayName }}
                </div>
                <div class="text-[12px] font-mono text-[#4d463c] mt-1">
                  积分 {{ user.credits ?? 0 }} · 切糕 {{ user.credits2 ?? 0 }}
                </div>
                <div v-if="activeSession" class="text-[12px] font-bold text-[#b45309] mt-0.5">
                  状态：正在战局行动中
                </div>
              </div>
            </div>

            <div class="mt-2.5 pt-2 border-t border-dashed border-[#c6beae] flex flex-wrap items-center justify-between gap-2 text-[12px]">
              <div class="flex flex-wrap gap-x-3 gap-y-1">
                <span class="font-mono text-[11px] text-[#766d60]">编号 #{{ user.id }}</span>
              </div>
              <a href="#logout" @click.prevent="$emit('logout')">退出</a>
            </div>
          </template>
        </section>

        <!-- 2. Inserted Game Big Title + Small Version Tag -->
        <section class="neo-dossier-game-banner" aria-label="游戏版本与大标题">
          <div class="neo-dossier-game-ver">
            游戏版本：{{ overview?.version || 'ACFUN大逃杀2D v0.2.0-beta.8' }}
          </div>
          <h2 class="neo-dossier-game-title">ACFUN 大 逃 杀 2D</h2>
        </section>

        <!-- 3. Broadcast Notice (站长留言 / 广播公告) -->
        <section class="neo-dossier-sec">
          <h2 class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">广播公告</span>
            <span class="font-mono text-[11px] text-[#766d60]">ADMINMSG</span>
          </h2>
          <div class="p-2.5 text-[13px] leading-relaxed border border-[#c6beae] bg-[#ece5d6] text-[#1e1b18] whitespace-pre-line">
            {{ dossierAdminNotice }}
          </div>
          <div class="mt-1.5 text-[12px] text-[#766d60]">
            适度游戏益脑，合理安排时间，享受健康生活。
          </div>
        </section>

        <!-- 4. 时空帧 (TS-Frames: Sister Servers Only, Nostalgic Legacy Styles) -->
        <section class="neo-dossier-sec">
          <h2 class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">时空帧</span>
            <span class="font-mono text-[11px] text-[#766d60]">TS-FRAMES</span>
          </h2>
          <ul class="list-none m-0 p-0 space-y-1.5 text-[13px]">
            <li>
              <span class="text-[#4d463c]">桃箱主服：</span>
              <a class="ts-evergreen" href="https://dts.momobako.com/" target="_blank" rel="noopener">MOMOBAKO ↗</a>
            </li>
            <li>
              <span class="text-[#4d463c]">先锋服：</span>
              <a class="ts-minirainbow" href="https://dts.23333.online/" target="_blank" rel="noopener">体验最新更新！ ↗</a>
            </li>
            <li>
              <span class="text-[#4d463c]">先锋 2 服：</span>
              <a class="ts-minirainbow" href="https://002.dianbo.me/index.php" target="_blank" rel="noopener">体验最新更新！ ↗</a>
            </li>
            <li>
              <span class="text-[#4d463c]">1 服：</span>
              <a class="ts-classic" href="http://dts.76573.org/" target="_blank" rel="noopener">GE经典版本 ↗</a>
            </li>
            <li>
              <span class="text-[#4d463c]">春原服：</span>
              <a class="ts-sienna" href="http://sonohara.76573.org/" target="_blank" rel="noopener">沙包之地 ↗</a>
            </li>
            <li>
              <span class="text-[#4d463c]">璃梦服：</span>
              <a class="ts-violet" href="http://dts.nmforce.net/" target="_blank" rel="noopener">据说国内速度很快？ ↗</a>
            </li>
            <li>
              <span class="text-[#4d463c]">新电波：</span>
              <a class="ts-minirainbow" href="http://000.thiswill.win/index.php" target="_blank" rel="noopener">→「新电波·堂堂复活！」← ↗</a>
            </li>
          </ul>
        </section>

        <!-- 5. Current Room Live Battle Log (当前房间的战况播报) -->
        <section class="neo-dossier-sec mb-0">
          <h2 class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">{{ activeMode === 'quick' && selectedQuickRoom ? '快速模式战况播报' : '大房间战况播报' }}</span>
            <a :href="activeDisplayRoom?.id ? `/news?room=${encodeURIComponent(activeDisplayRoom.id)}` : '/news'" class="text-[12px] font-normal" @click.prevent="go('/news', activeDisplayRoom?.id ? { room: activeDisplayRoom.id } : undefined)">详报 →</a>
          </h2>
          <ul v-if="latestFeedEvents.length > 0" class="neo-dossier-feed m-0 p-0 list-none">
            <li v-for="ev in latestFeedEvents" :key="ev.seq">
              <span class="font-mono text-[11px] text-[#766d60] shrink-0">{{ formatElapsedClock(ev.elapsedSec) }}</span>
              <span class="neo-dossier-badge" :class="feedTagClass(ev.kind)">{{ feedTagText(ev.kind) }}</span>
              <span class="min-w-0 break-words">{{ ev.text }}</span>
            </li>
          </ul>
          <div v-else class="p-2.5 text-[12px] text-[#766d60] border border-dashed border-[#c6beae]">
            本回战局暂未记录新的战场电讯。
          </div>
        </section>
      </aside>

      <!-- RIGHT COLUMN: 金龙通讯社号外 + 种子字符画 -> 游戏模式 -> 调查表格 -> 进入游戏 -->
      <section class="min-w-0">
        <!-- Newspaper Extra Masthead + Match-Seeded Character Art -->
        <div class="neo-dossier-masthead">
          <div class="flex flex-wrap items-center justify-between gap-2 pb-1.5 mb-2.5 border-b border-[#c8c0b0] text-[12px] text-[#4c463d]" style="font-family: var(--dossier-font-ui);">
            <span>
              <strong>金龙通讯社 · 特派号外</strong>&emsp;第 <span class="font-mono">{{ activeDisplayRoom?.roundNum ?? 1 }}</span> 号调查档案 · {{ overview?.version || 'DTS-2D' }}
            </span>
            <span class="font-mono">
              天气：{{ activeDisplayRoom?.weatherName || '晴' }} · {{ dossierPhaseLabel(activeDisplayRoom) }}
            </span>
          </div>

          <div class="neo-dossier-extra-split">
            <div class="flex flex-col justify-between">
              <div>
                <span class="neo-dossier-stamp" :class="'is-' + extraReport.stampTone">{{ extraReport.stamp }}</span>
                <h1 class="neo-dossier-h1 whitespace-pre-line">{{ extraReport.headline }}</h1>
                <p class="text-[14px] leading-relaxed text-[#4c463d] m-0">{{ extraReport.lead }}</p>
              </div>
              <div class="mt-3 pt-2 border-t border-dashed border-[#c8c0b0] text-[12px] text-[#787063] flex flex-wrap items-center justify-between gap-2">
                <span class="min-w-0">
                  上局结果：<strong class="text-[#1d1b18]">{{ lastBigResultText || '暂无记录' }}</strong>
                  <template v-if="lastBigWinnerText">
                    · 优胜者 <a href="/winner" class="font-bold" @click.prevent="go('/winner')">{{ lastBigWinnerText }}</a>
                  </template>
                  <template v-if="lastWinnerMotto"> ——「{{ lastWinnerMotto }}」</template>
                </span>
                <a href="/winner" class="shrink-0" @click.prevent="go('/winner')">优胜卷宗 →</a>
              </div>
            </div>

            <!-- Deterministic Match-Seeded Character Art -->
            <div class="neo-dossier-ascii">
              <pre aria-label="战况种子字符画"><template v-for="(row, rIdx) in extraReport.rows" :key="rIdx"><template v-for="(cell, cIdx) in row" :key="cIdx"><template v-if="!cell.skip"><span v-if="cell.tone" :class="'tone-' + cell.tone">{{ cell.ch }}</span><template v-else>{{ cell.ch }}</template></template></template>{{ '\n' }}</template></pre>
              <div class="mt-1.5 pt-1.5 border-t border-[#c8c0b0] flex items-center justify-between gap-2 text-[11px] text-[#4c463d]" style="font-family: var(--dossier-font-ui);">
                <span class="truncate">{{ extraReport.caption }}</span>
                <span class="font-mono shrink-0">{{ extraReport.seedCode }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Game Mode Selector + Live Match Timers -->
        <div class="flex flex-wrap items-center justify-between gap-3 mb-2.5">
          <div class="flex items-center gap-3 flex-wrap">
            <span class="font-bold text-[14px]" style="font-family: var(--dossier-font-head);">游戏模式：</span>
            <div class="neo-dossier-modebar" role="tablist" aria-label="游戏模式切换">
              <button
                type="button"
                role="tab"
                :aria-selected="activeMode === 'big'"
                :class="{ 'is-on': activeMode === 'big' }"
                @click="switchMode('big')"
              >
                大房间
              </button>
              <button
                type="button"
                role="tab"
                :aria-selected="activeMode === 'quick'"
                :class="{ 'is-on': activeMode === 'quick' }"
                @click="switchMode('quick')"
              >
                快速模式
              </button>
            </div>
          </div>
          <div class="text-[12px] font-mono tabular-nums text-[#4c463d]">
            <template v-if="activeDisplayRoom && activeDisplayRoom.phase !== 'ended'">
              已进行 {{ formatHMS(liveDisplayElapsedSec) }} · 距下批禁区 {{ formatMS(liveDisplayNextRestrictSec) }}
            </template>
            <template v-else-if="activeDisplayRoom">
              下回开启倒计时：{{ formatMS(liveBigNextStartSec) }}
            </template>
          </div>
        </div>

        <!-- Quick Mode Single-Row Room Dropdown Selector -->
        <div
          v-if="activeMode === 'quick'"
          ref="quickDropdownRef"
          class="neo-dossier-quick-bar"
        >
          <button
            type="button"
            class="neo-dossier-quick-trigger"
            :aria-expanded="quickDropdownOpen"
            @click="quickDropdownOpen = !quickDropdownOpen"
          >
            <div class="flex items-center gap-2 min-w-0">
              <template v-if="selectedQuickRoom">
                <span
                  class="px-1.5 py-0.5 text-[11px] font-bold shrink-0"
                  :class="activeSession && activeSession.roomId === selectedQuickRoom.id
                    ? 'bg-[#b91c1c] text-[#fffdf9]'
                    : 'bg-[#23201c] text-[#f6f1e6]'"
                >
                  {{ activeSession && activeSession.roomId === selectedQuickRoom.id ? '参战中' : '当前房间' }}
                </span>
                <span class="font-mono font-bold shrink-0">{{ selectedQuickRoom.id }}</span>
                <span class="font-bold truncate">{{ selectedQuickRoom.name }}</span>
                <span class="hidden sm:inline text-[#766d60] shrink-0">房主 {{ selectedQuickRoom.createdBy }}</span>
              </template>
              <template v-else>
                <span class="px-1.5 py-0.5 text-[11px] font-bold bg-[#ece5d6] border border-[#c6beae] text-[#4d463c] shrink-0">
                  快速房间
                </span>
                <span class="truncate text-[#4d463c]">
                  {{ smallRooms.length > 0 ? `当前共有 ${smallRooms.length} 间开放 · 点击展开选择房间` : '当前暂无开放房间 · 点击展开或新建' }}
                </span>
              </template>
            </div>

            <div class="flex items-center gap-2 shrink-0 font-mono text-[11px] text-[#4d463c]">
              <template v-if="selectedQuickRoom">
                <span v-if="selectedQuickRoom.phase === 'ended' && (selectedQuickRoom.autoCloseSec ?? 0) > 0" class="text-[#b91c1c] font-bold">
                  {{ Math.max(1, liveDriftDown(selectedQuickRoom.autoCloseSec)) }}s后解散
                </span>
                <span v-else class="hidden sm:inline">{{ dossierPhaseLabel(selectedQuickRoom) }}</span>
                <span>{{ selectedQuickRoom.alivePlayers }}/{{ selectedQuickRoom.validPlayers }}</span>
              </template>
              <span class="text-[#766d60]">({{ smallRooms.length }}间)</span>
              <span>{{ quickDropdownOpen ? '▲' : '▾' }}</span>
            </div>
          </button>

          <div class="flex items-center gap-1.5 shrink-0">
            <button
              v-if="selectedQuickRoom && !(getRoomSessionFor(selectedQuickRoom.id)?.status === 'alive')"
              type="button"
              class="neo-dossier-btn !h-[30px] !px-2.5"
              @click="exitQuickRoomSelection"
            >
              切换
            </button>
            <button
              v-if="selectedQuickRoom && canCloseSmallRoom(selectedQuickRoom)"
              type="button"
              class="neo-dossier-btn !h-[30px] !px-2.5 !text-[#b91c1c]"
              @click="closeSmallRoom(selectedQuickRoom.id)"
            >
              解散
            </button>
            <button
              v-if="user"
              type="button"
              class="neo-dossier-btn !h-[30px] !px-2.5 !bg-[#23201c] !text-[#f6f1e6]"
              @click="openQuickCreateMenu"
            >
              + 新建
            </button>
            <button type="button" class="neo-dossier-btn !h-[30px] !px-2.5" @click="refreshLobby(true)">刷新</button>
          </div>

          <!-- Scrollable Quick Room Dropdown Popover -->
          <div v-if="quickDropdownOpen" class="neo-dossier-quick-menu">
            <div v-if="selectedQuickRoom" class="neo-dossier-quick-current">
              <div class="min-w-0 truncate">
                <strong class="text-[#991b1b]">当前选定：</strong>
                <span class="font-mono font-bold">{{ selectedQuickRoom.id }}</span>
                <span> · {{ selectedQuickRoom.name }}</span>
                <span class="text-[#766d60] ml-1">（房主：{{ selectedQuickRoom.createdBy }}）</span>
              </div>
              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  v-if="getRoomSessionFor(selectedQuickRoom.id)?.status === 'alive'"
                  type="button"
                  class="neo-dossier-btn !h-6 !px-2 !text-[11px] !bg-[#b91c1c] !text-[#fffdf9] !border-[#991b1b]"
                  @click="quickDropdownOpen = false; $emit('resume-game', selectedQuickRoom.id)"
                >
                  返回游戏
                </button>
                <button
                  v-else-if="getRoomSessionFor(selectedQuickRoom.id)?.canViewReport"
                  type="button"
                  class="neo-dossier-btn !h-6 !px-2 !text-[11px] !bg-[#ece5d6] !text-[#1e1b18] !border-[#23201c]"
                  @click="quickDropdownOpen = false; $emit('view-report', selectedQuickRoom.id)"
                >
                  查看报告
                </button>
                <button
                  v-else
                  type="button"
                  class="neo-dossier-btn !h-6 !px-2 !text-[11px] !bg-[#23201c] !text-[#f6f1e6]"
                  :disabled="selectedQuickRoom.entryOpen === false"
                  @click="quickDropdownOpen = false; selectEntryRoom(selectedQuickRoom)"
                >
                  {{ selectedQuickRoom.entryOpen === false ? '已停入' : '进入' }}
                </button>
                <button
                  v-if="!(getRoomSessionFor(selectedQuickRoom.id)?.status === 'alive')"
                  type="button"
                  class="neo-dossier-btn !h-6 !px-2 !text-[11px]"
                  @click="exitQuickRoomSelection()"
                >
                  收起
                </button>
              </div>
            </div>

            <div class="neo-dossier-quick-list">
              <div v-if="smallRooms.length === 0" class="px-3 py-4 text-center text-[12px] text-[#766d60]">
                当前暂无运行中的快速模式房间，对局结束后房间会自动解散消失。
              </div>
              <button
                v-for="rm in smallRooms"
                :key="rm.id"
                type="button"
                class="neo-dossier-quick-item"
                :class="{ 'is-selected': selectedQuickRoom?.id === rm.id }"
                @click="chooseQuickRoomFromDropdown(rm.id)"
              >
                <span class="min-w-0 flex items-center gap-2 truncate">
                  <span class="font-mono font-bold shrink-0">{{ rm.id }}</span>
                  <span class="font-bold truncate">{{ rm.name }}</span>
                  <span class="text-[#766d60] text-[11px] shrink-0">房主 {{ rm.createdBy }}</span>
                </span>
                <span class="flex items-center gap-2.5 shrink-0 font-mono text-[11px] text-[#4d463c]">
                  <span v-if="rm.phase === 'ended' && (rm.autoCloseSec ?? 0) > 0" class="text-[#b91c1c] font-bold">
                    已结束 · {{ Math.max(1, liveDriftDown(rm.autoCloseSec)) }}s后销毁
                  </span>
                  <span v-else>{{ dossierPhaseLabel(rm) }} · {{ rm.weatherName }}</span>
                  <span>存活 {{ rm.alivePlayers }}/{{ rm.validPlayers }}</span>
                </span>
              </button>
            </div>

            <div class="neo-dossier-quick-create">
              <template v-if="user">
                <input
                  ref="quickRoomNameInputRef"
                  v-model="newRoomName"
                  name="room_note"
                  type="text"
                  maxlength="32"
                  placeholder="输入新快速房间名称（可选，结束自动解散）"
                  class="flex-1 min-w-[180px]"
                  @keyup.enter="createNewRoom"
                />
                <label class="inline-flex items-center gap-1 text-[11px] text-[#554e45] whitespace-nowrap cursor-pointer select-none px-1">
                  <input v-model="newRoomTitlePerks" type="checkbox" class="accent-[#23201c]" />
                  <span>头衔加成</span>
                </label>
                <button
                  type="button"
                  class="neo-dossier-btn !bg-[#23201c] !text-[#f6f1e6]"
                  :disabled="createBusy"
                  @click="createNewRoom"
                >
                  {{ createBusy ? '建房中…' : '+ 新建快速房间' }}
                </button>
              </template>
              <div v-else class="text-[12px] text-[#766d60]">
                已登录调查员可在此新建快速模式房间（对局结束后自动解散消失）
              </div>
            </div>
          </div>
        </div>

        <div v-if="activeMode === 'quick' && (roomError || quickDissolveNotice)" class="mb-2 text-[12px]">
          <span v-if="roomError" class="text-[#b91c1c]">{{ roomError }}</span>
          <span v-else class="text-[#766d60]">{{ quickDissolveNotice }}</span>
        </div>

        <!-- Investigative Report Table (Big Room OR Selected Quick Room Independent Table) -->
        <table v-if="reportRoom" class="neo-dossier-table">
          <tbody>
            <tr>
              <th style="width: 100px;">当前状态</th>
              <td>
                <strong v-if="activeMode === 'big'">第 {{ reportRoom.roundNum ?? 1 }} 回 · 大房间</strong>
                <strong v-else>
                  第 {{ reportRoom.roundNum ?? 1 }} 回 · {{ reportRoom.name }}
                  <span class="font-normal text-[12px] text-[#766d60]">（房主：{{ reportRoom.createdBy }}）</span>
                </strong>
                <span class="ml-2 px-1.5 py-0.5 text-[11px] border border-[#23201c] bg-[#ece5d6]">
                  {{ dossierPhaseLabel(reportRoom) }}
                </span>
                <span class="ml-1 px-1.5 py-0.5 text-[11px] border border-[#c6beae]">
                  天气：{{ reportRoom.weatherName || '晴' }}
                </span>
                <span
                  v-if="activeMode === 'quick' && reportRoom.phase === 'ended' && (reportRoom.autoCloseSec ?? 0) > 0"
                  class="ml-1.5 px-1.5 py-0.5 text-[11px] border border-[#b91c1c] bg-[#fef2f2] text-[#991b1b] font-mono"
                >
                  约 {{ Math.max(1, liveDriftDown(reportRoom.autoCloseSec)) }}s 后自动解散
                </span>
              </td>
              <th style="width: 90px;">参战概况</th>
              <td class="font-mono text-[12px] whitespace-nowrap">
                激活 {{ reportRoom.validPlayers ?? 0 }} · 存活 {{ reportRoom.alivePlayers ?? 0 }} · 死亡 {{ reportRoom.deadPlayers ?? 0 }}
              </td>
            </tr>
            <tr>
              <th>{{ reportRoom.phase === 'ended' ? '上局最高伤害' : '当前最高伤害' }}</th>
              <td class="font-mono font-bold text-[#b91c1c]">
                <template v-if="reportRoom.phase === 'ended' && reportRoom.lastHighPlayer">
                  {{ reportRoom.lastHighPlayer }}（{{ reportRoom.lastHighDamage ?? 0 }}）
                </template>
                <template v-else-if="reportRoom.highPlayer">
                  {{ reportRoom.highPlayer }}（{{ reportRoom.highDamage ?? 0 }}）
                </template>
                <template v-else>暂无伤害记录</template>
              </td>
              <th style="width: 102px;" class="whitespace-nowrap">自动逃避禁区</th>
              <td>
                <span :class="reportRoom.autoEscape !== false ? 'text-[#1e1b18] font-bold' : 'text-[#b91c1c] font-bold'">
                  {{ reportRoom.autoEscape !== false ? '开放' : '已关闭' }}
                </span>
                <span class="text-[11px] text-[#b91c1c] ml-1.5">连斗后自动关闭</span>
              </td>
            </tr>
            <tr>
              <th>禁区规则</th>
              <td class="whitespace-nowrap">
                {{ Math.max(1, Math.round((reportRoom.restrictIntervalSec ?? 1800) / 60)) }} 分钟一禁 · 每次 +{{ reportRoom.areaAdd ?? 3 }} 区 · {{ reportRoom.stopEntryStage ?? 3 }} 禁停激活
              </td>
              <template v-if="activeMode === 'big'">
                <th>全服在线</th>
                <td class="font-mono whitespace-nowrap">{{ overview?.onlinePlayers ?? 0 }} 人</td>
              </template>
              <template v-else>
                <th>房间状态</th>
                <td class="text-[12px] text-[#4d463c] whitespace-nowrap">
                  {{ reportRoom.entryOpen === false ? '已停止接入 · 结束自动解散' : '开放加入 · 结束自动解散' }}
                </td>
              </template>
            </tr>
            <tr>
              <th>已封锁禁区</th>
              <td colspan="3">
                <template v-if="dossierRestrictedList.length > 0">
                  <span v-for="z in dossierRestrictedList" :key="z" class="neo-dossier-zone-red">{{ z }}</span>
                </template>
                <span v-else class="text-[#766d60]">本回暂未新增封锁街区</span>
              </td>
            </tr>
            <tr>
              <th>下批禁区预告</th>
              <td colspan="3">
                <template v-if="(reportRoom.upcomingRestrictNames?.length ?? 0) > 0">
                  <span v-for="z in reportRoom.upcomingRestrictNames![0]" :key="z" class="neo-dossier-zone-amb">{{ z }}</span>
                  <button
                    v-if="(reportRoom.upcomingRestrictNames?.length ?? 0) > 1"
                    type="button"
                    class="ml-2 text-[12px] text-[#991b1b] underline cursor-pointer bg-transparent border-0 p-0"
                    @click="showExtraWaves = !showExtraWaves"
                  >
                    {{ showExtraWaves ? '收起后续禁区 ▲' : '查看后续禁区 ▼' }}
                  </button>
                  <div
                    v-if="showExtraWaves && (reportRoom.upcomingRestrictNames?.length ?? 0) > 1"
                    class="mt-2 pt-2 border-t border-dashed border-[#c6beae] text-[12px] space-y-1 text-[#4d463c]"
                  >
                    <div v-for="(wave, wi) in reportRoom.upcomingRestrictNames!.slice(1)" :key="wi">
                      <strong>第 {{ (reportRoom.restrictStage ?? 0) + wi + 2 }} 禁：</strong>{{ wave.join('、') }}
                    </div>
                  </div>
                </template>
                <span v-else class="text-[#766d60]">暂无后续封锁预告</span>
              </td>
            </tr>
          </tbody>
        </table>

        <div
          v-else
          class="p-5 border-[1.5px] border-dashed border-[#c6beae] bg-[#fbf8f1] text-center text-[13px] text-[#4d463c] space-y-1"
        >
          <div class="font-bold text-[#1e1b18]">
            {{ smallRooms.length > 0 ? '未选定快速模式房间' : '当前暂无开放中的快速模式房间' }}
          </div>
          <div class="text-[12px] text-[#766d60]">
            {{ smallRooms.length > 0
              ? `上方下拉表共收录 ${smallRooms.length} 间快速房间，点击展开切换房间或新建战局；对局结束后将自动解散消失。`
              : (user
                ? '可点击上方「+ 新建」开启快速房间；房间在对局结束后会自动解散销毁。'
                : '请先在左侧「调查员身份核验」登录后新建快速房间；房间在对局结束后会自动解散销毁。') }}
          </div>
        </div>

        <!-- Recent Final Match Archive Strip (Compact Hairline List) -->
        <div v-if="(overview?.recentMatches?.length ?? 0) > 0" class="mt-4 pt-3 border-t border-[#c8c0b0]">
          <div class="flex items-center justify-between mb-1.5">
            <strong class="text-[13px]" style="font-family: var(--dossier-font-head);">近期归档卷宗</strong>
            <a href="/winner" class="text-[12px]" @click.prevent="go('/winner')">全部历史优胜 →</a>
          </div>
          <table class="neo-dossier-table">
            <tbody>
              <tr v-for="m in (overview?.recentMatches ?? []).slice(0, 3)" :key="m.id">
                <td class="font-mono w-16">#{{ m.id }}</td>
                <td>{{ parseMatchSummary(m.summaryJson).roomName || m.roomId }}</td>
                <td>{{ endingLabel(m.endingType) }}</td>
                <td>
                  <template v-if="parseMatchSummary(m.summaryJson).winnerName">
                    优胜者：<a href="/winner" @click.prevent="navigateTo('/winner', { cmd: 'info', gnum: m.id })">{{ parseMatchSummary(m.summaryJson).winnerName }}</a>
                  </template>
                  <span v-else class="text-[#787063]">无人优胜</span>
                </td>
                <td style="text-align: right;" class="w-24">
                  <a href="/winner" class="text-[12px]" @click.prevent="navigateTo('/winner', { cmd: 'news', gnum: m.id })">战况存档</a>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Primary Entry Action Bar (Pure In-World Copy, Zero Dev Hints) -->
        <div class="mt-4 pt-3 border-t-[1.5px] border-[#23201c] flex flex-wrap items-center justify-between gap-3">
          <div class="text-[13px] text-[#4c463d]">
            <span>{{ dossierStatusCopy }}</span>
            <span class="mx-2 text-[#c8c0b0]">|</span>
            <a href="/help/intro" @click.prevent="go('/help/intro')">初次参与请先阅览《游戏帮助》</a>
          </div>
          <div class="flex flex-wrap items-center gap-2 shrink-0">
            <button
              v-if="activeMode === 'quick' && selectedQuickRoom && getRoomSessionFor(selectedQuickRoom.id)?.status === 'alive'"
              type="button"
              class="neo-dossier-seal-btn"
              @click="$emit('resume-game', selectedQuickRoom.id)"
            >
              返回游戏
            </button>
            <button
              v-else-if="activeMode === 'quick' && selectedQuickRoom && getRoomSessionFor(selectedQuickRoom.id)?.canViewReport"
              type="button"
              class="neo-dossier-btn !h-10 !px-5 !text-[14px] !font-bold !border-[#23201c] !bg-[#ece5d6] !text-[#1e1b18]"
              @click="$emit('view-report', selectedQuickRoom.id)"
            >
              查看报告
            </button>
            <button
              v-else-if="activeMode === 'quick'"
              type="button"
              class="neo-dossier-seal-btn"
              :disabled="!selectedQuickRoom || selectedQuickRoom.entryOpen === false"
              @click="selectedQuickRoom ? selectEntryRoom(selectedQuickRoom) : openQuickCreateMenu()"
            >
              {{ selectedQuickRoom
                ? (selectedQuickRoom.entryOpen === false ? '本房停激活' : '进入快速房间')
                : (smallRooms.length > 0 ? '请先选定房间' : '暂无开放房间') }}
            </button>
            <button
              v-else-if="bigRoom && getRoomSessionFor(bigRoom.id)?.status === 'alive'"
              type="button"
              class="neo-dossier-seal-btn"
              @click="$emit('resume-game', bigRoom.id)"
            >
              返回游戏
            </button>
            <button
              v-else-if="bigRoom && getRoomSessionFor(bigRoom.id)?.canViewReport"
              type="button"
              class="neo-dossier-btn !h-10 !px-5 !text-[14px] !font-bold !border-[#23201c] !bg-[#ece5d6] !text-[#1e1b18]"
              @click="$emit('view-report', bigRoom.id)"
            >
              查看报告
            </button>
            <button
              v-else
              type="button"
              class="neo-dossier-seal-btn"
              :disabled="bigRoom?.entryOpen === false && !firstOpenSmallRoom"
              @click="handlePrimaryBigEnter"
            >
              {{ dossierEntryLabel }}
            </button>
          </div>
        </div>
      </section>
    </div>
  </div>

  <!-- ====================================================================
       CLASSIC MODE: Legacy index.php + roomlist.htm Redesigned Start Page
       ==================================================================== -->
  <div v-else class="mx-auto max-w-[1000px] space-y-4">
    <!-- Active Battle Resume Card (when AFK in lobby) -->
    <table v-if="activeSession" class="dts-table w-full text-left">
      <tbody>
        <tr>
          <td class="b1 text-left">
            <span class="lime b">正在进行的战局（大厅挂机中）</span>
            <span class="yellow ml-2">连续超过 20 分钟无输入将被系统处死</span>
          </td>
        </tr>
        <tr>
          <td class="b3 text-left" style="padding: 8px 12px;">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="text-xs leading-relaxed">
                房间：<b class="evergreen">{{ activeSession.roomName }}</b>
                <span class="mx-2 text-slate-500">|</span>
                角色：<b class="clan">{{ activeSession.playerName }}</b>
                <span class="mx-2 text-slate-500">|</span>
                位置：<b class="text-slate-200">{{ activeSession.mapName || '战场中' }}</b>
                <span class="mx-2 text-slate-500">|</span>
                挂机剩余：<b class="yellow font-mono">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b>
              </div>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
                  @click="$emit('resume-game', activeSession.roomId)"
                >
                  &gt;&gt; 返回游戏
                </button>
              </div>
            </div>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Legacy index.htm Two-Column Start Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
      <!-- Left Column (7 cols): Permanent Big Room Core Information & Entry (mirroring index.htm left side) -->
      <table class="dts-table text-left lg:col-span-7 w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="2">
              <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                <span>
                  <span class="yellow b">游戏版本：</span>
                  <span class="evergreen">{{ overview?.version || 'ACFUN大逃杀2D' }}</span>
                </span>
                <span class="clan font-mono">公共大房间 [{{ bigRoom?.id || 'room-1' }} · 35图]</span>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2" style="width: 120px;">当前时间</td>
            <td class="b3 evergreen font-mono">{{ serverClockStr }}</td>
          </tr>
          <tr>
            <td class="b2">战局状态</td>
            <td class="b3">
              <span class="evergreen2 b">
                第 {{ bigRoom?.roundNum ?? 1 }} 回 · {{ bigRoom ? phaseLabel(bigRoom) : '读取中...' }}
              </span>
              <span v-if="bigRoom" class="grey ml-2">({{ bigRoom.weatherName }})</span>
            </td>
          </tr>
          <tr>
            <td class="b2">计时与战况</td>
            <td class="b3 leading-relaxed">
              <template v-if="bigRoom && bigRoom.phase !== 'ended'">
                本局游戏已经进行 <span class="yellow b font-mono">{{ formatHMS(liveBigElapsedSec) }}</span><br />
                <span v-if="bigRoom.highPlayer">
                  当前最高伤害：<span class="lime b">{{ bigRoom.highPlayer }}</span> ({{ bigRoom.highDamage ?? 0 }})
                </span>
                <span v-else class="grey">当前暂无最高伤害记录</span>
              </template>
              <template v-else-if="bigRoom">
                下局游戏开始于 <span class="yellow b font-mono">{{ formatMS(liveBigNextStartSec) }}</span> 后<br />
                <span v-if="bigRoom.lastHighPlayer">
                  上局最高伤害：<span class="lime b">{{ bigRoom.lastHighPlayer }}</span> ({{ bigRoom.lastHighDamage ?? 0 }})
                </span>
              </template>
            </td>
          </tr>
          <tr>
            <td class="b2">上局结果</td>
            <td class="b3">
              <span class="linen">{{ lastBigResultText || '尚无上局结算' }}</span>
              <template v-if="lastBigWinnerText">
                ，优胜者：<span class="yellow b">{{ lastBigWinnerText }}</span>
              </template>
              <a
                :href="bigRoom?.id ? `/news?room=${encodeURIComponent(bigRoom.id)}` : '/news'"
                class="clan underline ml-2 text-[11px]"
                @click.prevent="go('/news', bigRoom?.id ? { room: bigRoom.id } : undefined)"
              >[查看本局进行状况]</a>
              <a
                href="/winner"
                class="evergreen underline ml-1.5 text-[11px]"
                @click.prevent="go('/winner')"
              >[历届优胜档案]</a>
            </td>
          </tr>
          <tr>
            <td class="b2">禁区设置</td>
            <td class="b3 leading-relaxed">
              禁区间隔时间：<span class="yellow b">30 分钟</span> ， <span class="yellow b">3 禁</span>后停止激活并进入连斗<br />
              每次增加禁区：<span class="yellow b">{{ bigRoom?.areaAdd ?? 3 }}</span> 个 ，
              当前禁区数：<span class="red b">{{ bigRoom?.restrictedCount ?? 1 }}</span> / {{ bigRoom?.totalMaps ?? 35 }}
              <span v-if="bigRoom && bigRoom.phase !== 'ended'" class="clan ml-2 font-mono">
                (距下禁 {{ formatMS(liveBigNextRestrictSec) }})
              </span>
              <div v-if="bigRoom?.upcomingRestrictNames?.length" class="mt-1 text-[11px] grey space-y-0.5">
                <div v-for="(wave, wi) in bigRoom.upcomingRestrictNames" :key="wi">
                  <b class="evergreen">下{{ wi === 0 ? '一' : wi === 1 ? '二' : '三' }}禁预告：</b>{{ wave.join('、') }}
                </div>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">自动躲避禁区</td>
            <td class="b3 leading-relaxed">
              自动逃避禁区功能：
              <span v-if="bigRoom?.autoEscape !== false" class="yellow b">开放</span>
              <span v-else class="red b">关闭</span><br />
              <span class="red">注意：进入连斗（3 禁）后，自动逃避功能自动关闭，所有队伍强制解散且停止新玩家进场。</span>
            </td>
          </tr>
          <tr>
            <td class="b2">参战统计</td>
            <td class="b3 font-mono">
              激活人数：<span class="yellow b">{{ bigRoom?.validPlayers ?? 0 }}</span>
              <span class="mx-2 text-slate-600">|</span>
              生存人数：<span class="lime b">{{ bigRoom?.alivePlayers ?? 0 }}</span>
              <span class="mx-2 text-slate-600">|</span>
              死亡总数：<span class="red b">{{ bigRoom?.deadPlayers ?? 0 }}</span>
              <span class="mx-2 text-slate-600">|</span>
              全服在线：<span class="clan">{{ overview?.onlinePlayers ?? 0 }}</span>
            </td>
          </tr>

          <!-- Classic Login OR Player Action Area -->
          <template v-if="!user">
            <tr>
              <td class="b1" colspan="2">参展者账号登录</td>
            </tr>
            <tr>
              <td class="b2">用户名 / 密码</td>
              <td class="b3">
                <div class="flex flex-wrap items-center gap-2">
                  <input
                    v-model="usernameInput"
                    type="text"
                    size="14"
                    maxlength="24"
                    placeholder="用户名"
                    @keyup.enter="submitLogin"
                  />
                  <input
                    v-model="passwordInput"
                    type="password"
                    size="14"
                    maxlength="32"
                    placeholder="密码"
                    @keyup.enter="submitLogin"
                  />
                  <button type="button" class="dts-classic-btn evergreen b" :disabled="authBusy" @click="submitLogin">
                    {{ authBusy ? '登录中…' : '登录' }}
                  </button>
                  <button type="button" class="dts-classic-btn" @click="go('/register')">注册</button>
                  <button
                    type="button"
                    class="dts-classic-btn yellow"
                    :disabled="bigRoom?.entryOpen === false"
                    @click="bigRoom ? selectEntryRoom(bigRoom) : go('/entry')"
                  >
                    {{ bigRoom?.entryOpen === false ? '大房间停激活' : '游客进大房间' }}
                  </button>
                </div>
                <div v-if="authError" class="red text-xs mt-1">{{ authError }}</div>
              </td>
            </tr>
          </template>

          <template v-else>
            <tr>
              <td class="b2">当前登录账号</td>
              <td class="b3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-center gap-2">
                    <img :src="`/img/${user.avatar}`" alt="avatar" class="w-7 h-7 object-cover border border-[#555]" />
                    <span class="clan b">{{ user.displayName }}</span>
                    <span class="grey text-xs">({{ user.username }})</span>
                    <TitleBadge
                      :title-id="user.activeTitleId"
                      :name="activeUserTitle.name"
                      :css-class="activeUserTitle.rarity"
                      bracketed
                    />
                  </div>
                  <div class="flex items-center gap-1.5">
                    <button type="button" class="dts-classic-btn red" @click="$emit('logout')">退出登录</button>
                  </div>
                </div>
              </td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 10px;">
                <div class="flex flex-wrap justify-center items-center gap-3">
                  <button
                    v-if="bigRoom && getRoomSessionFor(bigRoom.id)?.status === 'alive'"
                    type="button"
                    class="b_button bc_black lime b"
                    @click="$emit('resume-game', bigRoom.id)"
                  >
                    &gt;&gt; 返回游戏
                  </button>
                  <button
                    v-else-if="bigRoom && getRoomSessionFor(bigRoom.id)?.canViewReport"
                    type="button"
                    class="b_button bc_black yellow b"
                    @click="$emit('view-report', bigRoom.id)"
                  >
                    &gt;&gt; 查看报告
                  </button>
                  <button
                    v-else
                    type="button"
                    class="b_button bc_black lime b disabled:opacity-45 disabled:cursor-not-allowed"
                    :disabled="bigRoom?.entryOpen === false"
                    @click="bigRoom ? selectEntryRoom(bigRoom) : go('/entry')"
                  >
                    {{ bigRoomEnterLabel }}
                  </button>
                  <span v-if="bigRoom?.entryOpen === false" class="red text-xs">
                    (大房间当前已停止新玩家进场，请等待下局或加入右侧小房间)
                  </span>
                </div>
              </td>
            </tr>
          </template>

          <tr>
            <td class="b3 text-center" colspan="2" style="padding: 6px;">
              <span class="evergreen2 b">
                新手玩家或初次游玩玩家，务必先阅读
                <a href="/help/intro" class="clit underline yellow" @click.prevent="go('/help/intro')">游戏帮助与2D操作指南</a> ！！！！
              </span>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Right Column (5 cols): Admin Notice + Small Rooms (mirroring index.htm right side + roomlist.htm) -->
      <div class="lg:col-span-5 space-y-4">
        <table class="dts-table text-left w-full">
          <tbody>
            <tr>
              <td class="b1"><span class="yellow">站长留言 &amp; 系统公告</span></td>
            </tr>
            <tr>
              <td class="b3 leading-relaxed" style="padding: 8px 10px;">
                <span class="evergreen">{{ overview?.adminNotice || '加载公告中...' }}</span>
              </td>
            </tr>
          </tbody>
        </table>

        <table class="dts-table w-full text-left">
          <thead>
            <tr>
              <td class="b1" colspan="4">
                <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                  <span class="yellow b">当前小房间列表（{{ smallRooms.length }}/{{ maxSmallRooms }}）</span>
                  <button type="button" class="dts-classic-btn text-[11px]" @click="refreshLobby(true)">刷新列表</button>
                </div>
              </td>
            </tr>
            <tr>
              <td class="b3 text-[11px] leading-snug" colspan="4" style="padding: 6px 8px;">
                <span class="clan">玩家额外新建的房间统一为 11 图快速小房间（10 分钟一禁，游戏结束后自动解散并销毁）。</span>
                <div v-if="user" class="flex flex-wrap items-center gap-1.5 mt-2">
                  <input
                    v-model="newRoomName"
                    type="text"
                    maxlength="32"
                    placeholder="输入小房间名称（可留空）"
                    class="flex-1 min-w-[140px]"
                  />
                  <label class="inline-flex items-center gap-1 text-[11px] whitespace-nowrap cursor-pointer select-none">
                    <input v-model="newRoomTitlePerks" type="checkbox" />
                    <span>头衔加成</span>
                  </label>
                  <button
                    type="button"
                    class="dts-classic-btn evergreen b"
                    :disabled="createBusy"
                    @click="createNewRoom"
                  >
                    {{ createBusy ? '创建中…' : '+ 创建小房间' }}
                  </button>
                </div>
                <div v-if="roomError" class="red text-xs mt-1">{{ roomError }}</div>
              </td>
            </tr>
            <tr>
              <td class="b2">编号 / 房间</td>
              <td class="b2">状态</td>
              <td class="b2 text-center">人数</td>
              <td class="b2 text-right">操作</td>
            </tr>
          </thead>
          <tbody>
            <tr v-if="smallRooms.length === 0">
              <td class="b3 grey text-center py-4" colspan="4">当前暂无开放的玩家小房间</td>
            </tr>
            <tr v-for="rm in smallRooms" :key="rm.id">
              <td class="b3">
                <div class="yellow b font-mono text-xs">{{ rm.id }} · {{ rm.name }}</div>
                <div class="grey text-[11px]">
                  {{ rm.mode === 'demo' ? '练习房' : '11图快速' }} · 房主: {{ rm.createdBy }}
                </div>
              </td>
              <td class="b3 text-[11px]">
                <span :class="rm.phase === 'ended' ? 'red b' : rm.phase === 'combo' ? 'yellow b' : 'clan b'">
                  {{ phaseLabel(rm) }}
                </span>
                <div class="grey font-mono">
                  <template v-if="rm.phase === 'ended' && (rm.autoCloseSec ?? 0) > 0">
                    {{ Math.max(1, Math.ceil(rm.autoCloseSec ?? 0)) }}s后销毁
                  </template>
                  <template v-else>
                    {{ rm.restrictedCount }}/{{ rm.totalMaps }}区 · {{ formatMS(rm.nextRestrictSec) }}
                  </template>
                </div>
              </td>
              <td class="b3 text-center font-mono text-xs">
                <span class="lime">{{ rm.alivePlayers }}</span>/{{ rm.validPlayers }}
                <div class="grey text-[10px]">({{ rm.onlineSubscribers }}在线)</div>
              </td>
              <td class="b3 text-right space-x-1">
                <button
                  v-if="getRoomSessionFor(rm.id)?.status === 'alive'"
                  type="button"
                  class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
                  @click="$emit('resume-game', rm.id)"
                >
                  返回游戏
                </button>
                <button
                  v-else-if="getRoomSessionFor(rm.id)?.canViewReport"
                  type="button"
                  class="dts-classic-btn !border-[#fde047] !text-[#fde047] b"
                  @click="$emit('view-report', rm.id)"
                >
                  查看报告
                </button>
                <button
                  v-else
                  type="button"
                  class="dts-classic-btn evergreen b disabled:opacity-45"
                  :disabled="rm.entryOpen === false"
                  @click="selectEntryRoom(rm)"
                >
                  {{ rm.entryOpen === false ? '停入' : '加入' }}
                </button>
                <button
                  v-if="canCloseSmallRoom(rm)"
                  type="button"
                  class="dts-classic-btn red"
                  @click="closeSmallRoom(rm.id)"
                >
                  解散
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { apiCloseRoom, apiCreateRoom, apiLobbyOverview, apiLogin, apiRoomNews } from '../game/api';
import { getTitlesCatalog } from '../game/configCache';
import { buildFallbackExtraFromRoom, renderDossierExtraFromNews } from '../game/dossierAsciiArt';
import {
  clearLobbyQuickRoom,
  ensureLobbyRooms,
  lobbyQuickRoomExited,
  lobbyQuickRoomId,
  lobbyRoomMode,
  selectLobbyQuickRoom,
  updateCachedRooms,
} from '../game/lobbyRoom';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import { isNeoUi } from '../game/uiTheme';
import TitleBadge from './TitleBadge.vue';
import type { AuthUser, LobbyOverview, MatchNewsEntry, RoomNewsSnapshot, RoomSummary, TitleSpec } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
  playerName: string;
  avatar: string;
  clubId: number;
  activeSession?: ActiveBattleSession | null;
  roomSessions?: Record<string, ActiveBattleSession>;
}>();

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser, unreadMessages?: number): void;
  (e: 'logout'): void;
  (e: 'select-entry-room', roomId: string): void;
  (e: 'resume-game', roomId?: string): void;
  (e: 'view-report', roomId: string): void;
}>();

function getRoomSessionFor(roomId?: string): ActiveBattleSession | null {
  if (!roomId) return null;
  return props.roomSessions?.[roomId] ?? (props.activeSession?.roomId === roomId ? props.activeSession : null);
}

const overview = ref<LobbyOverview | null>(null);
const roomNews = ref<RoomNewsSnapshot | null>(null);
const titlesCatalog = ref<TitleSpec[]>([]);
const lastOverviewFetchedMs = ref(Date.now());
const usernameInput = ref('');
const passwordInput = ref('');
const authBusy = ref(false);
const authError = ref('');

const activeMode = lobbyRoomMode;
const selectedQuickRoomId = lobbyQuickRoomId;
const quickDropdownOpen = ref(false);
const quickRoomExited = lobbyQuickRoomExited;
const quickDissolveNotice = ref('');
const quickDropdownRef = ref<HTMLElement | null>(null);
const quickRoomNameInputRef = ref<HTMLInputElement | null>(null);
const showExtraWaves = ref(false);

const newRoomName = ref('');
const newRoomTitlePerks = ref(true);
const createBusy = ref(false);
const roomError = ref('');

const nowTs = ref(Date.now());
let pollTimer: number | null = null;
let clockTimer: number | null = null;

const activeUserTitle = computed<{ name: string; rarity: string }>(() => {
  const id = props.user?.activeTitleId ?? 0;
  const hit = titlesCatalog.value.find((t) => t.id === id);
  if (hit) return { name: hit.name, rarity: hit.rarity || 'grey' };
  return { name: '参展者', rarity: 'grey' };
});

const activeUserTitleClass = computed(() => {
  const r = activeUserTitle.value.rarity;
  if (['grey', 'lime', 'clan', 'magenta', 'orange', 'rainbow'].includes(r)) {
    return `is-rarity-${r}`;
  }
  return 'is-rarity-grey';
});

const maxSmallRooms = computed(() => overview.value?.maxSmallRooms ?? 15);
const bigRoom = computed<RoomSummary | null>(() => {
  const list = overview.value?.rooms ?? [];
  return list.find((r) => r.permanent || r.mode === 'standard') ?? list[0] ?? null;
});
const smallRooms = computed<RoomSummary[]>(() => {
  const list = overview.value?.rooms ?? [];
  const mainId = bigRoom.value?.id;
  return list.filter((r) => r.id !== mainId);
});
const firstOpenSmallRoom = computed<RoomSummary | null>(() =>
  smallRooms.value.find((r) => r.entryOpen !== false && r.phase !== 'ended') ?? null,
);
const selectedQuickRoom = computed<RoomSummary | null>(() => {
  const list = smallRooms.value;
  if (list.length === 0) return null;
  if (selectedQuickRoomId.value) {
    const found = list.find((r) => r.id === selectedQuickRoomId.value);
    if (found) return found;
  }
  if (props.activeSession && !quickRoomExited.value) {
    const activeMatch = list.find((r) => r.id === props.activeSession?.roomId);
    if (activeMatch) return activeMatch;
  }
  if (quickRoomExited.value) return null;
  return firstOpenSmallRoom.value ?? list[0];
});
const reportRoom = computed<RoomSummary | null>(() =>
  activeMode.value === 'big' ? bigRoom.value : selectedQuickRoom.value,
);
const activeDisplayRoom = computed<RoomSummary | null>(() =>
  activeMode.value === 'quick' && selectedQuickRoom.value ? selectedQuickRoom.value : bigRoom.value,
);

function parseMatchSummary(raw: string): any {
  try {
    return JSON.parse(raw || '{}');
  } catch {
    return {};
  }
}

function endingLabel(endingType?: string): string {
  switch (endingType) {
    case 'end1_all_restricted': return '全部禁死';
    case 'end1_all_dead': return '全部阵亡';
    case 'end2_last_survivor': return '最后幸存';
    case 'end3_key_unlock': return '锁定解除';
    case 'end4_no_participants': return '无人参战';
    case 'end5_nuke_detonate': return '核爆全灭';
    case 'end6_gm_abort': return 'GM 中止';
    case 'end7_chaos_dissolve': return '幻境解离';
    default: return endingType || '已结束';
  }
}

const latestMatch = computed(() => {
  const mainId = bigRoom.value?.id;
  const list = overview.value?.recentMatches ?? [];
  return list.find((m) => !mainId || m.roomId === mainId) ?? list[0] ?? null;
});
const latestMatchSummary = computed(() => {
  if (!latestMatch.value?.summaryJson) return {};
  return parseMatchSummary(latestMatch.value.summaryJson);
});
const lastWinnerMotto = computed(() => {
  const summaryMotto = latestMatchSummary.value?.winnerMotto;
  if (summaryMotto) return String(summaryMotto);
  const wJson = latestMatch.value?.winnerJson;
  if (!wJson) return '';
  const parsed = parseMatchSummary(wJson);
  if (Array.isArray(parsed) && parsed[0]?.motto) return String(parsed[0].motto);
  if (parsed?.motto) return String(parsed.motto);
  return '';
});

const driftSec = computed(() => Math.max(0, (nowTs.value - lastOverviewFetchedMs.value) / 1000));
function liveDriftDown(sec?: number): number {
  return Math.max(0, Math.ceil((sec ?? 0) - driftSec.value));
}
const liveBigElapsedSec = computed(() => {
  const base = bigRoom.value?.elapsedSec ?? 0;
  return Math.max(0, Math.floor(base + driftSec.value));
});
const liveBigNextRestrictSec = computed(() => liveDriftDown(bigRoom.value?.nextRestrictSec));
const liveBigNextStartSec = computed(() => liveDriftDown(bigRoom.value?.nextStartSec));
const liveDisplayElapsedSec = computed(() => {
  const base = activeDisplayRoom.value?.elapsedSec ?? 0;
  return Math.max(0, Math.floor(base + driftSec.value));
});
const liveDisplayNextRestrictSec = computed(() => liveDriftDown(activeDisplayRoom.value?.nextRestrictSec));

const lastBigResultText = computed(() => {
  if (bigRoom.value?.lastEndingTitle) return bigRoom.value.lastEndingTitle;
  const tp = latestMatch.value?.endingType;
  if (!tp) return '';
  return endingLabel(tp);
});

const lastBigWinnerText = computed(() => {
  if (bigRoom.value?.lastWinnerName) return bigRoom.value.lastWinnerName;
  return latestMatchSummary.value?.winnerName || '';
});

const bigRoomEnterLabel = computed(() => {
  const rm = bigRoom.value;
  if (!rm) return '>> 进入公共大房间';
  if (rm.phase === 'ended') {
    return `本回已结束 (下局 ${formatMS(liveBigNextStartSec.value)})`;
  }
  if (rm.entryOpen === false) {
    return `>> 停止激活进场 (${rm.restrictStage}禁连斗)`;
  }
  return '>> 进入公共大房间 (35图)';
});

const dossierEntryLabel = computed(() => {
  const rm = bigRoom.value;
  if (!rm) return '进入大房间';
  if (rm.phase === 'ended') return `下回倒数 ${formatMS(liveBigNextStartSec.value)}`;
  if (rm.entryOpen === false) {
    return firstOpenSmallRoom.value ? `前往快速模式 (${firstOpenSmallRoom.value.name})` : '本回已停止接入';
  }
  return props.user ? '进入大房间' : '游客进入大房间';
});

const dossierAdminNotice = computed(() => {
  const raw = overview.value?.adminNotice || '滋滋……滋滋……欢迎来到废弃的幻境游戏厅。在下一次任务开始之前随便逛逛吧。';
  return raw
    .replace(/公共大房间常驻\s*35\s*图/g, '常驻大房间')
    .replace(/35\s*图/g, '全境')
    .replace(/11\s*图快速小房间/g, '快速模式房间')
    .replace(/11\s*图/g, '快速模式');
});

const dossierStatusCopy = computed(() => {
  if (activeMode.value === 'quick') {
    if (selectedQuickRoom.value) {
      return `已选定快速模式房间「${selectedQuickRoom.value.name}」`;
    }
    return '当前暂无开放中的快速模式房间';
  }
  const rm = bigRoom.value;
  if (!rm) return '常磐观测站通道准备中';
  if (rm.phase === 'ended') return '本回已终结，可阅览近期归档或等待下回开启';
  if (rm.entryOpen === false) return '当前大房间已进入连斗阶段，停止新调查员接入';
  return `第 ${rm.roundNum ?? 1} 回大房间调查通道开放中`;
});

const dossierRestrictedList = computed<string[]>(() => {
  const names = roomNews.value?.restrictedNames ?? [];
  return names.filter((n) => Boolean(n && n.trim()));
});

const latestFeedEvents = computed(() => {
  const list = roomNews.value?.events ?? [];
  return list.slice(0, 6);
});

const extraReport = computed(() => {
  const rm = activeDisplayRoom.value;
  const newsExtra =
    roomNews.value && rm && roomNews.value.room?.id === rm.id ? roomNews.value.extra : undefined;
  return renderDossierExtraFromNews(newsExtra ?? buildFallbackExtraFromRoom(rm));
});

const serverClockStr = computed(() => {
  const d = new Date(nowTs.value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
});

function formatHMS(totalSec: number): string {
  const s = Math.max(0, Math.floor(totalSec));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(h)}:${pad(m)}:${pad(sec)}`;
}

function formatMS(totalSec: number): string {
  const s = Math.max(0, Math.ceil(totalSec));
  const m = Math.floor(s / 60);
  const sec = s % 60;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${m}分${pad(sec)}秒`;
}

function formatElapsedClock(sec: number): string {
  const s = Math.max(0, Math.floor(sec));
  const m = Math.floor(s / 60);
  const rem = s % 60;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(m)}:${pad(rem)}`;
}

function feedTagText(kind: string): string {
  const k = (kind || '').toLowerCase();
  if (/kill|death/.test(k)) return '击倒';
  if (/area|zone|restrict/.test(k)) return '禁区';
  if (/mix|craft|item|shop/.test(k)) return '道具';
  if (/npc|boss/.test(k)) return '现身';
  return '电讯';
}

function feedTagClass(kind: string): string {
  const k = (kind || '').toLowerCase();
  if (/kill|death/.test(k)) return 'is-kill';
  if (/area|zone|restrict/.test(k)) return 'is-zone';
  return '';
}

function go(target: AppRoutePath, query?: Record<string, string | number | undefined | null>): void {
  navigateTo(target, query);
}

function phaseLabel(rm: RoomSummary): string {
  if (rm.phase === 'ended') return '已结束';
  if (rm.phase === 'duel') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 死斗`;
  if (rm.phase === 'combo') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 连斗`;
  if (rm.phase === 'stop_entry') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 停激活`;
  return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 开放`;
}

function dossierPhaseLabel(rm: RoomSummary | null): string {
  if (!rm) return '待命';
  if (rm.phase === 'ended') return '已结束';
  if (rm.phase === 'duel') return `第 ${rm.restrictStage} 禁 · 死斗`;
  if (rm.phase === 'combo') return `第 ${rm.restrictStage} 禁 · 连斗`;
  if (rm.phase === 'stop_entry') return `第 ${rm.restrictStage} 禁 · 停激活`;
  return `第 ${rm.restrictStage} 禁 · 开放`;
}

function canCloseSmallRoom(rm: RoomSummary): boolean {
  if (!props.user || rm.permanent) return false;
  return rm.ownerUserId !== undefined && rm.ownerUserId === props.user.id;
}

let lastFullOverviewMs = 0;

async function fetchActiveRoomNews(incremental = false): Promise<void> {
  const targetId = activeDisplayRoom.value?.id;
  if (!targetId) {
    roomNews.value = null;
    return;
  }
  try {
    const prev = roomNews.value;
    const prevSeq = prev?.latestSeq ?? 0;
    const useInc = incremental && prev?.room?.id === targetId && prevSeq > 0;
    const snap = await apiRoomNews(
      targetId,
      'last',
      useInc ? { limit: 8, afterSeq: prevSeq } : 8,
    );
    if (activeDisplayRoom.value?.id !== targetId) return;
    if (useInc) {
      if ((snap.latestSeq ?? 0) < prevSeq) {
        return fetchActiveRoomNews(false);
      }
      const seen = new Set<number>();
      const merged: MatchNewsEntry[] = [];
      for (const ev of [...(snap.events ?? []), ...(prev?.events ?? [])]) {
        if (seen.has(ev.seq)) continue;
        seen.add(ev.seq);
        merged.push(ev);
      }
      merged.sort((a, b) => b.seq - a.seq);
      roomNews.value = { ...snap, events: merged.slice(0, 8) };
    } else {
      roomNews.value = snap;
    }
  } catch {
    // Keep existing news snapshot if temporary fetch fails
  }
}

async function fetchTitlesCatalog(): Promise<void> {
  try {
    const res = await getTitlesCatalog();
    titlesCatalog.value = res.titles ?? [];
  } catch {
    // Non-fatal fallback to role/default title
  }
}

function hasSettlementTransition(prevRooms: RoomSummary[], nextRooms: RoomSummary[]): boolean {
  const prevById = new Map(prevRooms.map((r) => [r.id, r]));
  for (const next of nextRooms) {
    const prev = prevById.get(next.id);
    if (!prev) continue;
    if ((prev.phase !== 'ended' && next.phase === 'ended') || (prev.roundNum ?? 1) !== (next.roundNum ?? 1)) {
      return true;
    }
  }
  return false;
}

async function refreshLobby(forceFull = false): Promise<void> {
  try {
    const now = Date.now();
    const needFullOverview =
      forceFull ||
      !overview.value ||
      now - lastFullOverviewMs >= 30_000;

    if (needFullOverview) {
      overview.value = await apiLobbyOverview();
      lastFullOverviewMs = Date.now();
      lastOverviewFetchedMs.value = lastFullOverviewMs;
      updateCachedRooms(overview.value.rooms ?? []);
      await fetchActiveRoomNews(Boolean(roomNews.value && !forceFull));
      return;
    }

    const nextRooms = await ensureLobbyRooms(true);
    const prevRooms = overview.value?.rooms ?? [];
    if (hasSettlementTransition(prevRooms, nextRooms)) {
      overview.value = await apiLobbyOverview();
      lastFullOverviewMs = Date.now();
      lastOverviewFetchedMs.value = lastFullOverviewMs;
      updateCachedRooms(overview.value.rooms ?? []);
    } else if (overview.value) {
      overview.value = { ...overview.value, rooms: nextRooms };
      lastOverviewFetchedMs.value = Date.now();
    }
    await fetchActiveRoomNews(true);
  } catch {
    // Keep existing overview snapshot if temporary fetch fails
  }
}

function switchMode(mode: 'big' | 'quick'): void {
  activeMode.value = mode;
  quickDropdownOpen.value = false;
  quickDissolveNotice.value = '';
  void fetchActiveRoomNews();
}

function chooseQuickRoomFromDropdown(roomId: string): void {
  selectedQuickRoomId.value = roomId;
  quickRoomExited.value = false;
  quickDissolveNotice.value = '';
  quickDropdownOpen.value = false;
  void fetchActiveRoomNews();
}

function exitQuickRoomSelection(): void {
  selectedQuickRoomId.value = '';
  quickRoomExited.value = true;
  quickDropdownOpen.value = false;
  void fetchActiveRoomNews();
}

function openQuickCreateMenu(): void {
  quickDropdownOpen.value = true;
  void nextTick(() => {
    quickRoomNameInputRef.value?.focus();
  });
}

function onGlobalPointerDown(ev: MouseEvent): void {
  if (!quickDropdownOpen.value || !quickDropdownRef.value) return;
  if (!quickDropdownRef.value.contains(ev.target as Node)) {
    quickDropdownOpen.value = false;
  }
}

function onGlobalKeyDown(ev: KeyboardEvent): void {
  if (ev.key === 'Escape' && quickDropdownOpen.value) {
    quickDropdownOpen.value = false;
  }
}

watch(smallRooms, (nextList, prevList) => {
  if (selectedQuickRoomId.value && !nextList.some((r) => r.id === selectedQuickRoomId.value)) {
    selectedQuickRoomId.value = '';
    if ((prevList?.length ?? 0) > nextList.length) {
      quickDissolveNotice.value = '快速房间已结束并自动解散消失。';
    }
    void fetchActiveRoomNews();
  }
});

watch(
  [activeMode, selectedQuickRoom],
  ([mode, rm]) => {
    if (mode === 'quick' && rm && !quickRoomExited.value && selectedQuickRoomId.value !== rm.id) {
      selectedQuickRoomId.value = rm.id;
    }
  },
  { immediate: true },
);

watch(
  () => props.activeSession?.roomId,
  (nextRoomId) => {
    if (nextRoomId && smallRooms.value.some((r) => r.id === nextRoomId)) {
      selectedQuickRoomId.value = nextRoomId;
      quickRoomExited.value = false;
      quickDissolveNotice.value = '';
    }
  },
);

function handleGuestEnter(): void {
  if (bigRoom.value && bigRoom.value.entryOpen !== false) {
    selectEntryRoom(bigRoom.value);
  } else if (firstOpenSmallRoom.value) {
    selectEntryRoom(firstOpenSmallRoom.value);
  } else {
    go('/entry');
  }
}

function handlePrimaryBigEnter(): void {
  if (bigRoom.value && bigRoom.value.entryOpen !== false) {
    selectEntryRoom(bigRoom.value);
  } else if (firstOpenSmallRoom.value) {
    selectEntryRoom(firstOpenSmallRoom.value);
  } else {
    go('/entry');
  }
}

async function submitLogin(): Promise<void> {
  authError.value = '';
  if (!usernameInput.value.trim() || !passwordInput.value) {
    authError.value = '请输入用户名和密码';
    return;
  }
  authBusy.value = true;
  try {
    const res = await apiLogin({
      username: usernameInput.value.trim(),
      password: passwordInput.value,
    });
    passwordInput.value = '';
    emit('auth-success', res.token, res.user, res.unreadMessages);
  } catch (e: any) {
    authError.value = e?.message || '登录失败';
  } finally {
    authBusy.value = false;
  }
}

async function createNewRoom(): Promise<void> {
  if (!props.token) return;
  roomError.value = '';
  quickDissolveNotice.value = '';
  createBusy.value = true;
  try {
    const created = await apiCreateRoom(props.token, {
      name: newRoomName.value.trim(),
      mode: 'quick',
      titlePerksEnabled: newRoomTitlePerks.value,
    });
    newRoomName.value = '';
    if (created?.room?.id) {
      selectLobbyQuickRoom(created.room.id);
    }
    quickDropdownOpen.value = false;
    await refreshLobby(true);
  } catch (e: any) {
    roomError.value = e?.message || '新建快速房间失败';
  } finally {
    createBusy.value = false;
  }
}

async function closeSmallRoom(roomId: string): Promise<void> {
  if (!props.token) return;
  roomError.value = '';
  try {
    await apiCloseRoom(props.token, roomId);
    if (selectedQuickRoomId.value === roomId) {
      clearLobbyQuickRoom(true);
    }
    quickDropdownOpen.value = false;
    await refreshLobby(true);
  } catch (e: any) {
    roomError.value = e?.message || '解散快速房间失败';
  }
}

function selectEntryRoom(rm: RoomSummary): void {
  if (rm.entryOpen === false) {
    roomError.value = `房间 ${rm.name} 当前已停止激活进场`;
    return;
  }
  if (rm.permanent || rm.mode === 'standard') {
    activeMode.value = 'big';
  } else {
    selectLobbyQuickRoom(rm.id);
  }
  emit('select-entry-room', rm.id);
}

onMounted(() => {
  void fetchTitlesCatalog();
  void refreshLobby(true);
  document.addEventListener('mousedown', onGlobalPointerDown);
  document.addEventListener('keydown', onGlobalKeyDown);
  pollTimer = window.setInterval(() => {
    void refreshLobby(false);
  }, 5000);
  clockTimer = window.setInterval(() => {
    nowTs.value = Date.now();
  }, 1000);
});

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onGlobalPointerDown);
  document.removeEventListener('keydown', onGlobalKeyDown);
  if (pollTimer !== null) clearInterval(pollTimer);
  if (clockTimer !== null) clearInterval(clockTimer);
});
</script>
