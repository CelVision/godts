<template>
  <!-- ====================================================================
       NEO MODE: Public Big Room Hero + Small Rooms Command Deck
       ==================================================================== -->
  <div v-if="isNeoUi" class="mx-auto max-w-[1160px] space-y-5 text-left">
    <!-- Active Battle Resume Alert Banner -->
    <div
      v-if="activeSession"
      class="neo-card p-4 border-emerald-400/60 bg-emerald-950/35 flex flex-wrap items-center justify-between gap-4"
    >
      <div class="space-y-1">
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full bg-[#98fb98] animate-pulse"></span>
          <span class="font-bold text-sm text-[#98fb98]">正在进行的战局（大厅挂机中）</span>
          <span class="px-2 py-0.5 text-[11px] rounded-xs bg-amber-950/80 border border-amber-400/50 text-amber-200">
            15 分钟未返回将触发挂机离线斩杀
          </span>
        </div>
        <div class="text-xs text-slate-300 flex flex-wrap items-center gap-x-4 gap-y-1">
          <span>房间：<b class="text-teal-200">{{ activeSession.roomName }}</b></span>
          <span>角色：<b class="text-sky-300">{{ activeSession.playerName }}</b></span>
          <span>位置：<b class="text-slate-100">{{ activeSession.mapName || '战场中' }}</b></span>
          <span>挂机剩余：<b class="text-amber-300 font-mono neo-tabular">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b></span>
        </div>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <button type="button" class="neo-cta-primary text-xs" @click="$emit('resume-game')">
          <span>▶ 回到游戏</span>
        </button>
        <button
          type="button"
          class="neo-btn-danger text-[12px]"
          @click="$emit('forfeit-game')"
        >
          放弃本局
        </button>
      </div>
    </div>

    <!-- Neo Hero Command Banner (Moonlit Tokiwa Tactical Panorama + Emblem) -->
    <section class="neo-lobby-hero rounded-xs">
      <img
        src="/assets/ui/banners/lobby_hero_banner.jpg"
        alt=""
        aria-hidden="true"
        class="absolute inset-0 w-full h-full object-cover object-right select-none pointer-events-none"
      />
      <div
        class="absolute inset-0 pointer-events-none"
        style="background: linear-gradient(90deg, rgba(6, 10, 17, 0.94) 0%, rgba(6, 10, 17, 0.80) 44%, rgba(6, 10, 17, 0.28) 74%, rgba(6, 10, 17, 0.14) 100%);"
      ></div>
      <div class="relative z-10 px-4 py-4 md:px-6 md:py-5 flex flex-col md:flex-row md:items-center justify-between gap-4 min-h-[144px]">
        <div class="flex items-center gap-3.5 md:gap-4 max-w-[620px]">
          <img
            src="/assets/ui/banners/logo_dts2d.png"
            alt="常磐大逃杀 2D"
            class="w-14 h-14 md:w-16 md:h-16 object-contain shrink-0 drop-shadow-[0_4px_16px_rgba(0,0,0,0.9)]"
          />
          <div class="space-y-1 min-w-0">
            <div class="neo-eyebrow text-amber-300/85">TOKIWA TACTICAL COMMAND // 常磐战术终端</div>
            <div class="flex flex-wrap items-center gap-2">
              <h1 class="text-xl md:text-2xl font-black tracking-wide text-slate-100 drop-shadow-[0_2px_8px_rgba(0,0,0,0.85)]">
                ACFUN 大逃杀 <span class="text-teal-300 font-mono">2D</span>
              </h1>
              <span class="px-2 py-0.5 text-[11px] font-mono rounded-xs bg-[#09121e]/85 border border-amber-400/45 text-amber-200">
                第 {{ bigRoom?.roundNum ?? 1 }} 回
              </span>
              <span
                v-if="bigRoom"
                class="px-2 py-0.5 text-[11px] font-bold rounded-xs border"
                :class="phaseBadgeClass(bigRoom)"
              >
                {{ phaseLabel(bigRoom) }}
              </span>
            </div>
            <p class="text-xs text-slate-300/90 leading-relaxed">
              35 图全境实时生存对抗 · 2D 物理弹道与建筑遮挡 · 6 大社团专精与原版合成体系
            </p>
            <div class="flex flex-wrap items-center gap-2 pt-1">
              <button
                v-if="activeSession"
                type="button"
                class="neo-btn-primary text-xs px-3 py-1"
                @click="$emit('resume-game')"
              >
                ▶ 回到当前战局
              </button>
              <button
                v-else-if="bigRoom && bigRoom.entryOpen !== false"
                type="button"
                class="neo-btn-primary text-xs px-3 py-1"
                @click="selectEntryRoom(bigRoom)"
              >
                ▶ 整备入场 · 35图大房间
              </button>
              <button type="button" class="neo-btn-tactical text-xs px-2.5 py-1" @click="go('/map')">
                棋盘态势
              </button>
              <button type="button" class="neo-btn-tactical text-xs px-2.5 py-1" @click="go('/winner')">
                历史优胜
              </button>
            </div>
          </div>
        </div>

        <div class="hidden lg:flex flex-col items-end justify-end self-end text-right bg-[#060a12]/65 backdrop-blur-[2px] border border-amber-400/25 px-3 py-1.5 rounded-xs">
          <div class="neo-eyebrow text-teal-300/85">ACTIVE SECTOR TELEMETRY</div>
          <div class="text-xs font-mono neo-tabular text-slate-200 mt-0.5">
            在线 <b class="text-sky-300">{{ overview?.onlinePlayers ?? 0 }}</b> ·
            大房存活 <b class="text-[#98fb98]">{{ bigRoom?.alivePlayers ?? 0 }}</b> ·
            开放 <b class="text-amber-300">{{ Math.max(0, (bigRoom?.totalMaps ?? 35) - (bigRoom?.restrictedCount ?? 1)) }}</b>/{{ bigRoom?.totalMaps ?? 35 }} 区
          </div>
        </div>
      </div>
    </section>

    <!-- Hero 2-Column Command Grid (Big Room + Operator Terminal) -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-stretch">
      <!-- Left (7 cols): Permanent 35-Map Public Big Room Telemetry -->
      <section class="lg:col-span-7 neo-card p-4 md:p-5 flex flex-col justify-between gap-4">
        <div>
          <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-teal-400/20">
            <div>
              <div class="neo-eyebrow">PUBLIC MAIN ARENA // 35图常驻公共大房间</div>
              <div class="flex flex-wrap items-center gap-2 mt-1">
                <span class="text-base font-bold text-slate-100">
                  {{ bigRoom?.name || '公共大房间 · 常磐全图模式' }}
                </span>
                <span class="px-2 py-0.5 text-[11px] font-mono rounded-xs bg-teal-950/70 border border-teal-400/40 text-teal-200">
                  第 {{ bigRoom?.roundNum ?? 1 }} 回
                </span>
                <span
                  v-if="bigRoom"
                  class="px-2 py-0.5 text-[11px] font-bold rounded-xs border"
                  :class="phaseBadgeClass(bigRoom)"
                >
                  {{ phaseLabel(bigRoom) }}
                </span>
              </div>
            </div>
            <div class="text-left sm:text-right">
              <div class="neo-eyebrow text-slate-400">SERVER CLOCK</div>
              <div class="text-xs font-mono text-sky-300 neo-tabular mt-0.5">{{ serverClockStr }}</div>
            </div>
          </div>

          <!-- Elapsed / Next Round & Damage Telemetry -->
          <div class="mt-3 px-3 py-2.5 rounded-xs bg-[#070b13]/85 border border-slate-700/60 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div class="space-y-0.5">
              <div v-if="bigRoom && bigRoom.phase !== 'ended'">
                <span class="text-slate-400">本局已经进行 </span>
                <b class="font-mono neo-tabular text-sky-300">{{ formatHMS(liveBigElapsedSec) }}</b>
                <span v-if="bigRoom.highPlayer" class="ml-3 text-slate-300">
                  当前最高伤害：<b class="text-amber-300">{{ bigRoom.highPlayer }}</b> ({{ bigRoom.highDamage ?? 0 }})
                </span>
              </div>
              <div v-else-if="bigRoom">
                <span class="text-slate-400">下局开启倒计时 </span>
                <b class="font-mono neo-tabular text-amber-300">{{ formatMS(liveBigNextStartSec) }}</b>
                <span v-if="bigRoom.lastHighPlayer" class="ml-3 text-slate-300">
                  上局最高伤害：<b class="text-amber-300">{{ bigRoom.lastHighPlayer }}</b> ({{ bigRoom.lastHighDamage ?? 0 }})
                </span>
              </div>
              <div class="text-[11px] text-slate-400">
                <template v-if="lastBigResultText">
                  上局结果：<span class="text-teal-200">{{ lastBigResultText }}</span>
                  <span v-if="lastBigWinnerText" class="ml-2">· 优胜者：<b class="text-amber-300">{{ lastBigWinnerText }}</b></span>
                </template>
                <template v-else>常驻大房间每 30 分钟一禁，3 禁后停激活进入连斗、强制散队并关闭自动躲避</template>
              </div>
            </div>
            <div
              v-if="bigRoom"
              class="w-full sm:w-auto flex sm:block items-center justify-between pt-1.5 sm:pt-0 border-t sm:border-t-0 border-slate-700/40 sm:text-right font-mono neo-tabular"
            >
              <div class="text-cyan-200">{{ bigRoom.weatherName }}</div>
              <div class="text-sm font-bold text-amber-300">
                {{ bigRoom.phase === 'ended' ? `下局 ${formatMS(liveBigNextStartSec)}` : `下一禁 ${formatMS(liveBigNextRestrictSec)}` }}
              </div>
            </div>
          </div>

          <!-- Visual Prohibition Progress Bar -->
          <div v-if="bigRoom" class="mt-2.5 space-y-1">
            <div class="flex items-center justify-between text-[11px] text-slate-300 font-mono neo-tabular">
              <span>禁区封锁进度</span>
              <span>{{ bigRoom.restrictedCount }} / {{ bigRoom.totalMaps }} 区 ({{ Math.round((bigRoom.restrictedCount / Math.max(1, bigRoom.totalMaps)) * 100) }}%)</span>
            </div>
            <div class="w-full h-1.5 rounded-xs bg-[#060911] border border-slate-700/70 overflow-hidden">
              <div
                class="h-full bg-gradient-to-r from-amber-500 to-rose-500 transition-all duration-300"
                :style="{ width: `${Math.min(100, Math.round((bigRoom.restrictedCount / Math.max(1, bigRoom.totalMaps)) * 100))}%` }"
              ></div>
            </div>
          </div>

          <!-- 4 KPI Telemetry Tiles -->
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 mt-3">
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="flex items-center gap-1.5">
                <img src="/assets/ui/icons/lobby_zone.svg" alt="" class="w-4 h-4 shrink-0" />
                <div class="neo-eyebrow text-slate-400">RESTRICTED</div>
              </div>
              <div class="text-xl font-black font-mono neo-tabular text-rose-400 mt-1">
                {{ bigRoom?.restrictedCount ?? 1 }}<span class="text-xs text-slate-400">/{{ bigRoom?.totalMaps ?? 35 }}</span>
              </div>
              <div class="text-[11px] text-slate-400">30分/禁 · 每次+3区</div>
            </div>
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="flex items-center gap-1.5">
                <img src="/assets/ui/icons/lobby_shield.svg" alt="" class="w-4 h-4 shrink-0" />
                <div class="neo-eyebrow text-slate-400">AUTO ESCAPE</div>
              </div>
              <div
                class="text-base font-black mt-1.5"
                :class="bigRoom?.autoEscape !== false ? 'text-[#98fb98]' : 'text-rose-400'"
              >
                {{ bigRoom?.autoEscape !== false ? '开放' : '已关闭' }}
              </div>
              <div class="text-[11px] text-slate-400">3禁连斗后关闭</div>
            </div>
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="flex items-center gap-1.5">
                <img src="/assets/ui/icons/lobby_alive.svg" alt="" class="w-4 h-4 shrink-0" />
                <div class="neo-eyebrow text-slate-400">ALIVE / VALID</div>
              </div>
              <div class="text-xl font-black font-mono neo-tabular text-[#98fb98] mt-1">
                {{ bigRoom?.alivePlayers ?? 0 }}<span class="text-xs text-slate-400">/{{ bigRoom?.validPlayers ?? 0 }}</span>
              </div>
              <div class="text-[11px] text-slate-400">阵亡 {{ bigRoom?.deadPlayers ?? 0 }}</div>
            </div>
            <div class="p-2.5 rounded-xs bg-[#080d17]/90 border border-slate-700/60">
              <div class="flex items-center gap-1.5">
                <img src="/assets/ui/icons/lobby_online.svg" alt="" class="w-4 h-4 shrink-0" />
                <div class="neo-eyebrow text-slate-400">ONLINE / SMALL</div>
              </div>
              <div class="text-xl font-black font-mono neo-tabular text-sky-300 mt-1">
                {{ overview?.onlinePlayers ?? 0 }}<span class="text-xs text-slate-400"> / {{ smallRooms.length }}房</span>
              </div>
              <div class="text-[11px] text-slate-400">全服在线 / 小房间</div>
            </div>
          </div>

          <!-- Upcoming 3-wave restriction schedule & big room CTA -->
          <div class="mt-3 space-y-2 text-xs">
            <div
              v-if="bigRoom?.upcomingRestrictNames?.length"
              class="px-3 py-2 rounded-xs bg-[#09101b] border border-slate-700/60 text-[11px] text-slate-300 space-y-1"
            >
              <div class="text-amber-300 font-bold">未来禁区预告：</div>
              <div v-for="(wave, wi) in bigRoom.upcomingRestrictNames" :key="wi" class="truncate">
                <span class="text-slate-400 font-mono">第 {{ (bigRoom.restrictStage ?? 0) + wi + 1 }} 禁：</span>
                <span class="text-slate-200">{{ wave.join('、') }}</span>
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                v-if="activeSession && bigRoom && activeSession.roomId === bigRoom.id"
                type="button"
                class="neo-cta-primary text-xs"
                @click="$emit('resume-game')"
              >
                ▶ 回到大房间战局 [{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
              </button>
              <button
                v-else-if="bigRoom"
                type="button"
                class="neo-cta-primary text-xs disabled:opacity-45 disabled:cursor-not-allowed"
                :disabled="bigRoom.entryOpen === false"
                @click="selectEntryRoom(bigRoom)"
              >
                {{ bigRoomEnterLabel }}
              </button>
              <span v-if="bigRoom && bigRoom.entryOpen === false" class="text-[11px] text-rose-300">
                当前大房间已停止新玩家激活进场（可等待下回开局或前往右侧小房间）
              </span>
            </div>
          </div>
        </div>

        <!-- Admin Notice Footer -->
        <div class="pt-2 border-t border-slate-700/50 text-xs">
          <div class="px-3 py-2 rounded-xs bg-teal-950/35 border border-teal-400/25 flex items-start gap-2 leading-relaxed">
            <span class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs bg-amber-400/15 border border-amber-400/40 text-amber-300 shrink-0">站长公告</span>
            <span class="text-teal-100/90">{{ overview?.adminNotice || '加载公告中...' }}</span>
          </div>
        </div>
      </section>

      <!-- Right (5 cols): Operator Terminal / Login Card -->
      <section class="lg:col-span-5 neo-card p-4 md:p-5 flex flex-col justify-between gap-4">
        <div class="flex items-center justify-between pb-3 border-b border-teal-400/20">
          <div>
            <div class="neo-eyebrow">OPERATOR TERMINAL</div>
            <h2 class="text-base font-bold text-slate-100 mt-0.5">
              {{ user ? `参展者控制台 · ${user.displayName}` : '参展者身份认证' }}
            </h2>
          </div>
          <span
            class="px-2 py-0.5 text-[10px] font-mono rounded-xs border"
            :class="user ? 'border-emerald-400/50 bg-emerald-950/60 text-emerald-300' : 'border-slate-600 bg-slate-900/70 text-slate-400'"
          >
            {{ user ? 'ONLINE' : 'GUEST' }}
          </span>
        </div>

        <template v-if="!user">
          <div class="space-y-3 flex-1 flex flex-col justify-center">
            <div>
              <label class="block text-[11px] text-slate-400 mb-1">账号名</label>
              <input
                v-model="usernameInput"
                type="text"
                maxlength="24"
                placeholder="username"
                class="w-full"
                @keyup.enter="submitLogin"
              />
            </div>
            <div>
              <label class="block text-[11px] text-slate-400 mb-1">密码</label>
              <input
                v-model="passwordInput"
                type="password"
                maxlength="32"
                placeholder="••••••"
                class="w-full"
                @keyup.enter="submitLogin"
              />
            </div>
            <div v-if="authError" class="text-xs text-rose-400 bg-rose-950/40 border border-rose-500/40 px-2.5 py-1.5 rounded-xs">
              {{ authError }}
            </div>
          </div>

          <div class="space-y-2 pt-2">
            <div class="flex items-center gap-2">
              <button type="button" class="neo-cta-primary flex-1 text-sm" :disabled="authBusy" @click="submitLogin">
                {{ authBusy ? '认证中…' : '登录游戏' }}
              </button>
              <button type="button" class="dts-classic-btn py-2" @click="go('/register')">
                账号注册
              </button>
            </div>
            <button
              type="button"
              class="dts-classic-btn w-full py-2 !text-teal-200 !border-teal-400/40 hover:!border-teal-300 disabled:opacity-45"
              :disabled="bigRoom?.entryOpen === false && !firstOpenSmallRoom"
              @click="bigRoom && bigRoom.entryOpen !== false ? selectEntryRoom(bigRoom) : (firstOpenSmallRoom ? selectEntryRoom(firstOpenSmallRoom) : go('/entry'))"
            >
              {{
                bigRoom && bigRoom.entryOpen !== false
                  ? '免登录 · 游客快捷进入大房间'
                  : firstOpenSmallRoom
                    ? `免登录 · 游客进入小房间 (${firstOpenSmallRoom.name})`
                    : '暂无可进场房间'
              }}
            </button>
          </div>
        </template>

        <template v-else>
          <div class="flex items-center gap-3.5 p-3 rounded-xs bg-[#070b13]/85 border border-teal-400/20">
            <div class="relative w-16 h-16 shrink-0">
              <img
                :src="`/img/${user.avatar}`"
                alt="avatar"
                class="absolute inset-[10%] w-[80%] h-[80%] object-cover rounded-[2px] bg-[#0b0d12]"
              />
              <img
                src="/assets/ui/frames/avatar_frame.png"
                alt=""
                aria-hidden="true"
                class="absolute inset-0 w-full h-full object-contain pointer-events-none select-none"
              />
            </div>
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-bold text-base text-slate-100 truncate">{{ user.displayName }}</span>
                <span
                  class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs border"
                  :class="user.role === 'admin' ? 'border-amber-400/60 bg-amber-950/60 text-amber-300' : 'border-teal-400/50 bg-teal-950/60 text-teal-200'"
                >
                  {{ user.role === 'admin' ? '管理员' : '参展者' }}
                </span>
              </div>
              <div class="text-xs text-slate-300 font-mono truncate">
                ID: {{ user.username }} · 积分 {{ user.credits ?? 0 }} · 切糕 {{ user.credits2 ?? 0 }}
              </div>
            </div>
          </div>

          <div class="space-y-2">
            <button
              v-if="activeSession"
              type="button"
              class="neo-cta-primary w-full py-2.5 text-sm"
              @click="$emit('resume-game')"
            >
              ▶ 回到游戏 [{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}]
            </button>
            <button
              v-else-if="bigRoom && bigRoom.entryOpen !== false"
              type="button"
              class="neo-cta-primary w-full py-2.5 text-sm"
              @click="selectEntryRoom(bigRoom)"
            >
              ▶ 参加公共大房间 (35图) · 整备入场
            </button>
            <button
              v-else-if="firstOpenSmallRoom"
              type="button"
              class="neo-cta-primary w-full py-2.5 text-sm"
              @click="selectEntryRoom(firstOpenSmallRoom)"
            >
              ▶ 大房间停激活 · 进入小房间 ({{ firstOpenSmallRoom.name }})
            </button>
            <button
              v-else
              type="button"
              class="neo-cta-primary w-full py-2.5 text-sm"
              disabled
            >
              {{ bigRoomEnterLabel }}
            </button>

            <div class="flex flex-wrap gap-2">
              <button type="button" class="dts-classic-btn flex-1" @click="go('/profile')">账号资料</button>
              <button
                v-if="user.role === 'admin'"
                type="button"
                class="dts-classic-btn flex-1 !text-amber-300 !border-amber-500/50"
                @click="go('/admin')"
              >
                管理后台
              </button>
              <button
                type="button"
                class="dts-classic-btn !text-rose-300 !border-rose-600/50"
                @click="$emit('logout')"
              >
                退出登录
              </button>
            </div>
          </div>

          <div v-if="authError" class="text-xs text-rose-400">{{ authError }}</div>
        </template>
      </section>
    </div>

    <!-- Small Rooms Operations Deck -->
    <section class="neo-card p-4 md:p-5 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-3 pb-3 border-b border-teal-400/20">
        <div class="flex items-center gap-2.5">
          <img src="/assets/ui/icons/lobby_rooms.svg" alt="" class="w-5 h-5 shrink-0" />
          <div>
            <div class="neo-eyebrow">SMALL ROOMS // 11图快速模式（局末自动解散销毁）</div>
            <div class="flex items-center gap-2 mt-0.5">
              <h2 class="text-base font-bold text-slate-100">玩家自建小房间列表</h2>
              <span class="px-2 py-0.5 text-[11px] font-mono rounded-xs bg-slate-800/90 border border-slate-600 text-teal-200">
                {{ smallRooms.length }} / {{ maxSmallRooms }} 间运行中
              </span>
            </div>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <input
            v-if="user"
            v-model="newRoomName"
            type="text"
            maxlength="32"
            placeholder="输入小房间名称..."
            class="w-44"
          />
          <button
            v-if="user"
            type="button"
            class="dts-classic-btn !border-teal-400/55 !text-teal-200 font-bold"
            :disabled="createBusy"
            @click="createNewRoom"
          >
            {{ createBusy ? '创建中…' : '+ 创建小房间 (11图)' }}
          </button>
          <button type="button" class="dts-classic-btn" @click="refreshLobby">↻ 刷新</button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-xs border-collapse">
          <thead>
            <tr class="text-[11px] text-slate-400 border-b border-slate-700/60 bg-[#080d17]/75">
              <th class="py-2 px-3 text-left font-mono w-24">编号</th>
              <th class="py-2 px-3 text-left">小房间名称 / 房主</th>
              <th class="py-2 px-3 text-left w-44">阶段 / 天气</th>
              <th class="py-2 px-3 text-center w-28">禁区进度</th>
              <th class="py-2 px-3 text-center w-28">存活 / 在线</th>
              <th class="py-2 px-3 text-right w-44">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/80">
            <tr v-if="smallRooms.length === 0">
              <td class="py-6 text-center text-slate-400" colspan="6">
                暂无额外小房间，可直接进入上方「35图公共大房间」或由已登录玩家新建 11 图小房间。
              </td>
            </tr>
            <tr
              v-for="rm in smallRooms"
              :key="rm.id"
              class="hover:bg-teal-950/20 transition-colors"
            >
              <td class="py-2.5 px-3 font-mono font-bold text-amber-300">{{ rm.id }}</td>
              <td class="py-2.5 px-3">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-bold text-sm text-slate-100">{{ rm.name }}</span>
                  <span
                    class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs border"
                    :class="rm.mode === 'demo' ? 'border-amber-400/60 bg-amber-950/50 text-amber-300' : 'border-teal-400/50 bg-teal-950/50 text-teal-200'"
                  >{{ rm.mode === 'demo' ? '练习房' : '11图小房间' }}</span>
                </div>
                <div class="text-[11px] text-slate-400 mt-0.5">房主: {{ rm.createdBy }}</div>
              </td>
              <td class="py-2.5 px-3">
                <div class="flex items-center gap-1.5">
                  <span
                    class="w-1.5 h-1.5 rounded-full shrink-0"
                    :class="rm.phase === 'ended' ? 'bg-rose-400' : rm.phase === 'combo' ? 'bg-amber-400' : 'bg-[#98fb98]'"
                  ></span>
                  <span
                    class="font-bold"
                    :class="rm.phase === 'ended' ? 'text-rose-300' : rm.phase === 'combo' ? 'text-amber-300' : 'text-sky-300'"
                  >{{ phaseLabel(rm) }}</span>
                </div>
                <div class="text-[11px] text-slate-400 font-mono neo-tabular mt-0.5">
                  <template v-if="rm.phase === 'ended' && (rm.autoCloseSec ?? 0) > 0">
                    约 {{ Math.max(1, liveDriftDown(rm.autoCloseSec)) }}s 后自动销毁
                  </template>
                  <template v-else>
                    {{ rm.weatherName }} · 下一禁 {{ formatMS(liveDriftDown(rm.nextRestrictSec)) }}
                  </template>
                </div>
              </td>
              <td class="py-2.5 px-3 text-center font-mono neo-tabular">
                {{ rm.restrictedCount }}/{{ rm.totalMaps }}
              </td>
              <td class="py-2.5 px-3 text-center font-mono neo-tabular">
                <span class="text-[#98fb98] font-bold">{{ rm.alivePlayers }}</span>
                <span class="text-slate-400">/{{ rm.validPlayers }}</span>
                <div class="text-[11px] text-slate-400">{{ rm.onlineSubscribers }} 在线</div>
              </td>
              <td class="py-2.5 px-3 text-right space-x-1.5">
                <button
                  v-if="activeSession && activeSession.roomId === rm.id"
                  type="button"
                  class="neo-cta-primary !py-1.5 !px-3 text-xs"
                  @click="$emit('resume-game')"
                >
                  回到游戏
                </button>
                <button
                  v-else
                  type="button"
                  class="dts-classic-btn !border-teal-400/60 !text-teal-200 font-bold hover:!bg-teal-950/60 disabled:opacity-45"
                  :disabled="rm.entryOpen === false"
                  @click="selectEntryRoom(rm)"
                >
                  {{ rm.entryOpen === false ? '已停止进场' : '整备入场 →' }}
                </button>
                <button
                  v-if="canCloseSmallRoom(rm)"
                  type="button"
                  class="dts-classic-btn !border-rose-500/60 !text-rose-300"
                  @click="closeSmallRoom(rm.id)"
                >
                  解散
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="roomError" class="text-xs text-rose-400">{{ roomError }}</div>
    </section>

    <!-- Recent Matches Summary Bar (Neo) -->
    <section v-if="(overview?.recentMatches?.length ?? 0) > 0" class="neo-card p-4 space-y-2.5">
      <div class="neo-section-hdr">
        <div class="flex items-center gap-2.5">
          <img src="/assets/ui/banners/trophy_win.png" alt="" class="w-7 h-7 object-contain shrink-0" />
          <div>
            <div class="neo-eyebrow">ARCHIVE // 近期战局结算</div>
            <h3 class="text-sm font-bold text-slate-100 mt-0.5">最近终局记录</h3>
          </div>
        </div>
        <button type="button" class="dts-classic-btn text-xs" @click="go('/winner')">查看全部历史优胜 →</button>
      </div>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-2.5 text-xs">
        <div
          v-for="m in (overview?.recentMatches ?? []).slice(0, 3)"
          :key="m.id"
          class="neo-panel-soft p-2.5 space-y-1.5"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="font-bold text-teal-200 truncate">#{{ m.id }} · {{ parseMatchSummary(m.summaryJson).roomName || m.roomId }}</span>
            <span class="px-1.5 py-0.2 text-[10px] rounded-xs border border-amber-400/40 bg-amber-950/40 text-amber-300 shrink-0">{{ endingLabel(m.endingType) }}</span>
          </div>
          <div class="text-[11px] text-slate-300 truncate">
            <span v-if="parseMatchSummary(m.summaryJson).winnerName" class="text-[#98fb98] font-bold mr-1">胜者: {{ parseMatchSummary(m.summaryJson).winnerName }} ·</span>
            {{ parseMatchSummary(m.summaryJson).endingReason || m.endingType }}
          </div>
          <div class="flex items-center gap-2 pt-0.5 text-[11px]">
            <button
              v-if="parseMatchSummary(m.summaryJson).hasWinnerInfo"
              type="button"
              class="dts-classic-btn !py-0.5 !px-2 inline-flex items-center gap-1"
              @click="navigateTo('/winner', { cmd: 'info', gnum: m.id })"
            >
              <img src="/assets/ui/banners/trophy_win.png" alt="" class="w-3.5 h-3.5 object-contain shrink-0" />
              <span>优胜角色</span>
            </button>
            <button
              type="button"
              class="dts-classic-btn !py-0.5 !px-2 inline-flex items-center gap-1"
              @click="navigateTo('/winner', { cmd: 'news', gnum: m.id })"
            >
              <img src="/assets/ui/icons/lobby_archive.svg" alt="" class="w-3.5 h-3.5 shrink-0" />
              <span>战况存档</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Newcomer Quick Briefing Bar -->
    <div class="neo-card px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs">
      <div class="flex items-center gap-2 text-slate-200">
        <img src="/assets/ui/icons/lobby_guide.svg" alt="" class="w-5 h-5 shrink-0" />
        <span class="px-1.5 py-0.5 text-[10px] font-bold rounded-xs bg-teal-500/20 border border-teal-400/50 text-teal-200">GUIDE</span>
        <span>初次进入常磐市 2D 实时战场？建议先查阅操作说明、合成配方与社团机制。</span>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="dts-classic-btn !text-amber-300 !border-amber-400/50" @click="go('/help/intro')">
          玩法与操作指南
        </button>
        <button type="button" class="dts-classic-btn" @click="go('/help/mix')">合成表</button>
        <button type="button" class="dts-classic-btn" @click="go('/help/map')">地图刷新</button>
        <button type="button" class="dts-classic-btn" @click="go('/help/npc')">NPC图鉴</button>
      </div>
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
            <span class="yellow ml-2">15 分钟未返回将触发挂机离线斩杀</span>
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
                  @click="$emit('resume-game')"
                >
                  &gt;&gt; 回到游戏
                </button>
                <button type="button" class="dts-classic-btn red" @click="$emit('forfeit-game')">
                  放弃本局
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
                href="/news"
                class="clan underline ml-2 text-[11px]"
                @click.prevent="go('/news')"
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
                    <span :class="user.role === 'admin' ? 'yellow b' : 'evergreen'">
                      [{{ user.role === 'admin' ? '管理员' : '参展者' }}]
                    </span>
                  </div>
                  <div class="flex items-center gap-1.5">
                    <button type="button" class="dts-classic-btn" @click="go('/profile')">资料/成就</button>
                    <button v-if="user.role === 'admin'" type="button" class="dts-classic-btn yellow" @click="go('/admin')">管理后台</button>
                    <button type="button" class="dts-classic-btn red" @click="$emit('logout')">退出登录</button>
                  </div>
                </div>
              </td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 10px;">
                <div class="flex flex-wrap justify-center items-center gap-3">
                  <button
                    v-if="activeSession && bigRoom && activeSession.roomId === bigRoom.id"
                    type="button"
                    class="b_button bc_black lime b"
                    @click="$emit('resume-game')"
                  >
                    &gt;&gt; 回到公共大房间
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
                  <button type="button" class="dts-classic-btn text-[11px]" @click="refreshLobby">刷新列表</button>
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
                  v-if="activeSession && activeSession.roomId === rm.id"
                  type="button"
                  class="dts-classic-btn !border-[#98fb98] !text-[#98fb98] b"
                  @click="$emit('resume-game')"
                >
                  回到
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
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { apiCloseRoom, apiCreateRoom, apiLobbyOverview, apiLogin } from '../game/api';
import { formatAfkCountdown, type ActiveBattleSession } from '../game/session';
import { isNeoUi } from '../game/uiTheme';
import type { AuthUser, LobbyOverview, RoomSummary } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
  playerName: string;
  avatar: string;
  clubId: number;
  activeSession?: ActiveBattleSession | null;
}>();

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser): void;
  (e: 'logout'): void;
  (e: 'select-entry-room', roomId: string): void;
  (e: 'resume-game'): void;
  (e: 'forfeit-game'): void;
}>();

const overview = ref<LobbyOverview | null>(null);
const lastOverviewFetchedMs = ref(Date.now());
const usernameInput = ref('');
const passwordInput = ref('');
const authBusy = ref(false);
const authError = ref('');

const newRoomName = ref('');
const createBusy = ref(false);
const roomError = ref('');

const nowTs = ref(Date.now());
let pollTimer: number | null = null;
let clockTimer: number | null = null;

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
  try {
    return JSON.parse(latestMatch.value.summaryJson);
  } catch {
    return {};
  }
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

const lastBigResultText = computed(() => {
  if (bigRoom.value?.lastEndingTitle) return bigRoom.value.lastEndingTitle;
  const tp = latestMatch.value?.endingType;
  if (!tp) return '';
  switch (tp) {
    case 'end1_all_restricted': return '全部禁死';
    case 'end1_all_dead': return '全部阵亡';
    case 'end2_last_survivor': return '最后幸存';
    case 'end3_key_unlock': return '锁定解除';
    case 'end4_no_participants': return '无人参战';
    case 'end5_nuke_detonate': return '核爆全灭';
    case 'end6_gm_abort': return 'GM 中止';
    case 'end7_chaos_dissolve': return '幻境解离';
    default: return tp;
  }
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

function go(target: AppRoutePath): void {
  navigateTo(target);
}

function phaseLabel(rm: RoomSummary): string {
  if (rm.phase === 'ended') return '已结束';
  if (rm.phase === 'duel') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 死斗`;
  if (rm.phase === 'combo') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 连斗`;
  if (rm.phase === 'stop_entry') return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 停激活`;
  return `${rm.restrictStage}/${rm.maxRestrictStages}禁 · 开放`;
}

function phaseBadgeClass(rm: RoomSummary): string {
  if (rm.phase === 'ended') return 'border-rose-500/60 bg-rose-950/60 text-rose-300';
  if (rm.phase === 'duel') return 'border-rose-400/70 bg-rose-950/70 text-rose-200';
  if (rm.phase === 'combo' || rm.phase === 'stop_entry') return 'border-amber-400/60 bg-amber-950/60 text-amber-200';
  return 'border-emerald-400/50 bg-emerald-950/50 text-[#98fb98]';
}

function canCloseSmallRoom(rm: RoomSummary): boolean {
  if (!props.user || rm.permanent) return false;
  if (props.user.role === 'admin') return true;
  return rm.ownerUserId !== undefined && rm.ownerUserId === props.user.id;
}

async function refreshLobby(): Promise<void> {
  try {
    overview.value = await apiLobbyOverview();
    lastOverviewFetchedMs.value = Date.now();
  } catch {
    // Keep existing overview snapshot if temporary fetch fails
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
    emit('auth-success', res.token, res.user);
  } catch (e: any) {
    authError.value = e?.message || '登录失败';
  } finally {
    authBusy.value = false;
  }
}

async function createNewRoom(): Promise<void> {
  if (!props.token) return;
  roomError.value = '';
  createBusy.value = true;
  try {
    await apiCreateRoom(props.token, { name: newRoomName.value.trim(), mode: 'quick' });
    newRoomName.value = '';
    await refreshLobby();
  } catch (e: any) {
    roomError.value = e?.message || '新建小房间失败';
  } finally {
    createBusy.value = false;
  }
}

async function closeSmallRoom(roomId: string): Promise<void> {
  if (!props.token) return;
  roomError.value = '';
  try {
    await apiCloseRoom(props.token, roomId);
    await refreshLobby();
  } catch (e: any) {
    roomError.value = e?.message || '解散小房间失败';
  }
}

function selectEntryRoom(rm: RoomSummary): void {
  if (rm.entryOpen === false) {
    roomError.value = `房间 ${rm.name} 当前已停止激活进场`;
    return;
  }
  emit('select-entry-room', rm.id);
}

onMounted(() => {
  void refreshLobby();
  pollTimer = window.setInterval(refreshLobby, 5000);
  clockTimer = window.setInterval(() => {
    nowTs.value = Date.now();
  }, 1000);
});

onBeforeUnmount(() => {
  if (pollTimer !== null) clearInterval(pollTimer);
  if (clockTimer !== null) clearInterval(clockTimer);
});
</script>
