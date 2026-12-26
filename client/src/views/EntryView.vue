<template>
  <!-- ====================================================================
       NEO MODE: Investigator Intake & Deployment Dossier
       ==================================================================== -->
  <div v-if="isNeoUi" class="space-y-4">
    <!-- Dossier 2-Step Bar -->
    <div class="neo-dossier-stepbar">
      <button
        type="button"
        class="neo-dossier-step-btn"
        :class="{ 'is-active': step === 1 }"
        @click="step = 1"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="font-bold text-[13px]" style="font-family: var(--dossier-font-head);">
            01 · 身份登记与宣言
          </span>
          <span v-if="step === 1" class="neo-dossier-step-badge is-active">当前步骤</span>
          <span v-else class="neo-dossier-step-badge is-done">已登记 ✓</span>
        </div>
        <div class="text-[12px] text-[#4d463c] mt-0.5 truncate font-mono">
          {{ playerNameInput || '未命名' }} · {{ selectedAvatar }} · {{ currentGender === 'm' ? '男性' : '女性' }}
        </div>
      </button>

      <button
        type="button"
        class="neo-dossier-step-btn"
        :class="{ 'is-active': step === 2 }"
        :disabled="!preview?.ticket?.ticketId"
        @click="goStep2FromHeader"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="font-bold text-[13px]" style="font-family: var(--dossier-font-head);">
            02 · 配给核验与签发
          </span>
          <span v-if="step === 2" class="neo-dossier-step-badge is-active">当前步骤</span>
        </div>
        <div class="text-[12px] text-[#4d463c] mt-0.5 truncate font-mono">
          {{ preview?.ticket?.weapon?.name ? `配给武器：${preview.ticket.weapon.name}` : '提交登记后核验初期配给' }}
        </div>
      </button>
    </div>

    <!-- Active AFK Session Notice -->
    <div
      v-if="activeSession"
      class="p-3 border-[1.5px] border-[#b91c1c] bg-[#fef2f2] flex flex-wrap items-center justify-between gap-3 text-[13px]"
    >
      <div class="space-y-0.5">
        <div class="font-bold text-[#991b1b]">
          正在进行的调查任务 · {{ activeSession.roomName }}
        </div>
        <div class="text-[12px] text-[#4d463c] flex flex-wrap gap-x-4 gap-y-0.5">
          <span>代号：<strong class="text-[#1e1b18]">{{ activeSession.playerName }}</strong></span>
          <span>区域：<strong class="text-[#1e1b18]">{{ activeSession.mapName || '虚拟幻境' }}</strong></span>
          <span>挂机处死倒计时：<strong class="font-mono text-[#b91c1c]">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</strong></span>
        </div>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <button type="button" class="neo-dossier-seal-btn !h-9 !px-4 !text-[13px]" @click="$emit('resume-game', activeSession.roomId)">
          返回游戏
        </button>
      </div>
    </div>

    <!-- Already Participated / Eliminated / Escaped Block Notice -->
    <div
      v-else-if="selectedRoomReportSession"
      class="p-3 border-[1.5px] border-[#23201c] bg-[#ece5d6] flex flex-wrap items-center justify-between gap-3 text-[13px]"
    >
      <div class="space-y-0.5">
        <div class="font-bold text-[#1e1b18]">
          {{ selectedRoomReportLabel }}
        </div>
        <div class="text-[12px] text-[#4d463c]">
          同一角色在本局不可重复入场，可查阅本局调查报告或切换其他未参战房间。
        </div>
      </div>
      <button type="button" class="neo-dossier-seal-btn !h-9 !px-4 !text-[13px]" @click="$emit('view-report', selectedRoomReportSession.roomId)">
        查看本局报告
      </button>
    </div>

    <!-- STEP 1: Clipped Portrait Card + Reception Memo | Room & Declarations Form -->
    <template v-if="step === 1">
      <div class="neo-dossier-grid">
        <!-- LEFT COLUMN: Portrait Archive Card & Reception Memo -->
        <aside class="space-y-4">
          <section class="neo-dossier-idcard">
            <svg class="neo-dossier-clip-behind" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
              <path d="M8 14 V40 C8 46 20 46 20 40 V10 C20 3 6 3 6 10 V28" stroke="#52525b" stroke-width="2.8" stroke-linecap="round" />
            </svg>
            <svg class="neo-dossier-clip-on" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
              <defs>
                <linearGradient id="neo-dossier-entry-clip-chrome" x1="0" y1="0" x2="1" y2="1">
                  <stop offset="0%" stop-color="#f8fafc" />
                  <stop offset="35%" stop-color="#9ca3af" />
                  <stop offset="68%" stop-color="#f1f5f9" />
                  <stop offset="100%" stop-color="#3f3f46" />
                </linearGradient>
              </defs>
              <path d="M6 17 V36 C6 41 18 41 18 36 V13 C18 9 11 9 11 13 V32" stroke="url(#neo-dossier-entry-clip-chrome)" stroke-width="2.8" stroke-linecap="round" />
            </svg>

            <div class="neo-dossier-idcard-tag">VALID // PORTRAIT</div>

            <div class="flex items-start gap-3 mt-2.5">
              <div class="shrink-0 w-[76px] h-[76px] border-[1.5px] border-[#23201c] bg-[#ece5d6] p-0.5">
                <img :src="`/img/${selectedAvatar}`" :alt="selectedAvatar" class="w-full h-full object-cover" />
              </div>
              <div class="min-w-0 flex-1 space-y-1.5">
                <div class="font-mono text-[12px] font-bold text-[#1e1b18]">{{ selectedAvatar }}</div>
                <div class="neo-dossier-modebar">
                  <button
                    type="button"
                    class="!h-7 !px-3 !text-[12px]"
                    :class="{ 'is-on': currentGender === 'f' }"
                    @click="switchGender('f')"
                  >
                    女性
                  </button>
                  <button
                    type="button"
                    class="!h-7 !px-3 !text-[12px]"
                    :class="{ 'is-on': currentGender === 'm' }"
                    @click="switchGender('m')"
                  >
                    男性
                  </button>
                </div>
                <div class="text-[11px] text-[#4d463c]">
                  配发制式：{{ currentGender === 'm' ? '男生校服' : '女生校服' }}
                </div>
              </div>
            </div>

            <div class="mt-3 pt-2 border-t border-dashed border-[#c6beae] space-y-1.5">
              <div class="flex items-center justify-between text-[11px] text-[#766d60]">
                <span>立绘印样选取</span>
                <span class="font-mono">{{ filteredAvatarPool.length }} 档</span>
              </div>
              <div class="neo-dossier-contact-sheet">
                <button
                  v-for="av in filteredAvatarPool"
                  :key="av"
                  type="button"
                  class="neo-dossier-avatar-cell"
                  :class="{ 'is-selected': selectedAvatar === av }"
                  :title="av"
                  @click="selectAvatar(av)"
                >
                  <img :src="`/img/${av}`" :alt="av" class="w-full aspect-square object-cover block" />
                </button>
              </div>
            </div>
          </section>

          <section class="neo-dossier-sec">
            <div class="neo-dossier-sec-title">
              <span class="neo-dossier-sec-mark">现场引导通信</span>
              <div class="flex items-center gap-2 text-[12px] font-normal" style="font-family: var(--dossier-font-ui);">
                <a href="#" @click.prevent="openStoryModal('preview')">开幕剧情</a>
                <a href="#" class="!text-[#4d463c]" @click.prevent="showStory = !showStory">{{ showStory ? '收起' : '展开' }}</a>
              </div>
            </div>
            <div v-if="showStory" class="neo-dossier-memo space-y-2">
              <div class="flex items-start gap-2.5">
                <img
                  :src="storyImageUrl"
                  alt="亮亮"
                  class="w-16 h-12 object-cover border border-[#23201c] bg-[#ece5d6] shrink-0"
                />
                <div class="space-y-1 min-w-0">
                  <div class="neo-dossier-chip">执行官 · 亮亮</div>
                  <div class="text-[11px] text-[#766d60] font-mono">ON-SITE BRIEFING</div>
                </div>
              </div>
              <div class="text-[12px] leading-relaxed text-[#1e1b18] space-y-1">
                <p
                  v-for="(ln, idx) in liangliangWelcomeLines"
                  :key="idx"
                  class="m-0"
                  :class="idx === liangliangWelcomeLines.length - 1 ? 'font-bold' : ''"
                >
                  {{ ln }}
                </p>
              </div>
            </div>
          </section>
        </aside>

        <!-- RIGHT COLUMN: Deployment Form & Declarations Ledger -->
        <section class="space-y-4">
          <div class="neo-dossier-sec">
            <div class="neo-dossier-sec-title">
              <span class="neo-dossier-sec-mark">一、目标战区与参战代号</span>
              <span class="font-mono text-[11px] font-normal text-[#766d60]">REQUIRED</span>
            </div>
            <table class="neo-dossier-table">
              <tbody>
                <tr>
                  <th style="width: 120px;">目标战区</th>
                  <td>
                    <div class="flex flex-wrap items-center gap-2">
                      <select v-model="selectedRoomId" class="min-w-0 flex-1" @change="onRoomChanged">
                        <option v-for="rm in rooms" :key="rm.id" :value="rm.id">
                          [{{ roomModeBadge(rm.mode) }}] {{ rm.name }}（{{ rm.restrictStage }}禁 · {{ rm.alivePlayers }} 存活）
                        </option>
                      </select>
                      <button type="button" class="neo-dossier-btn" @click="refreshRoomsOnly">刷新</button>
                    </div>
                    <div v-if="selectedRoom?.phase === 'ended'" class="mt-1.5 text-[12px] font-bold text-[#b91c1c]">
                      当前房间已终局，请等待下局开启或切换至其他战区。
                    </div>
                    <div v-else-if="selectedRoom?.entryOpen === false" class="mt-1.5 text-[12px] font-bold text-[#b91c1c]">
                      当前房间已停止接受新参战者。
                    </div>
                  </td>
                </tr>
                <tr>
                  <th>参战代号</th>
                  <td>
                    <input
                      v-model="playerNameInput"
                      type="text"
                      maxlength="20"
                      class="w-full"
                      placeholder="输入战场中显示的代号（最多 20 字）"
                    />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="neo-dossier-sec">
            <div class="neo-dossier-sec-title">
              <span class="neo-dossier-sec-mark">二、战地宣言录</span>
              <span class="font-mono text-[11px] font-normal text-[#766d60]">选填 · 播报于战况与结算</span>
            </div>
            <table class="neo-dossier-table">
              <tbody>
                <tr>
                  <th style="width: 120px;">口头禅</th>
                  <td>
                    <input
                      v-model="mottoInput"
                      type="text"
                      maxlength="80"
                      class="w-full"
                      placeholder="例如：这一局就当出门散步好了。"
                    />
                  </td>
                </tr>
                <tr>
                  <th>击杀宣言</th>
                  <td>
                    <input
                      v-model="killMsgInput"
                      type="text"
                      maxlength="80"
                      class="w-full"
                      placeholder="例如：抱歉，背包我先收下了！"
                    />
                  </td>
                </tr>
                <tr>
                  <th>临终遗言</th>
                  <td>
                    <input
                      v-model="lastWordInput"
                      type="text"
                      maxlength="80"
                      class="w-full"
                      placeholder="例如：怎么会……在这里停下……"
                    />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div
            v-if="previewError"
            class="p-2.5 border border-[#b91c1c] bg-[#fef2f2] text-[#b91c1c] text-[12px] font-bold"
          >
            {{ previewError }}
          </div>

          <div class="pt-2 border-t-2 border-[#23201c] flex flex-wrap items-center justify-between gap-3">
            <button type="button" class="neo-dossier-btn" @click="go('/')">
              ← 返回档案主页
            </button>
            <button
              type="button"
              class="neo-dossier-seal-btn"
              :disabled="loadingPreview || !selectedRoomId || Boolean(selectedRoomReportSession)"
              @click="proceedToStep2"
            >
              {{ loadingPreview ? '正在核验配给清单…' : '领取配给并查验装备 →' }}
            </button>
          </div>
        </section>
      </div>
    </template>

    <!-- STEP 2: Supply Manifest & Deployment Clearance -->
    <template v-else>
      <!-- Top Personnel Clearance Card + Liangliang Dispatch Confirmation -->
      <div class="grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_340px] gap-4 items-stretch">
        <section class="neo-dossier-idcard !mb-0 flex flex-wrap items-center justify-between gap-3">
          <svg class="neo-dossier-clip-behind" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
            <path d="M8 14 V40 C8 46 20 46 20 40 V10 C20 3 6 3 6 10 V28" stroke="#52525b" stroke-width="2.8" stroke-linecap="round" />
          </svg>
          <svg class="neo-dossier-clip-on" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
            <defs>
              <linearGradient id="neo-dossier-entry-clip-step2" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stop-color="#f8fafc" />
                <stop offset="35%" stop-color="#9ca3af" />
                <stop offset="68%" stop-color="#f1f5f9" />
                <stop offset="100%" stop-color="#3f3f46" />
              </linearGradient>
            </defs>
            <path d="M6 17 V36 C6 41 18 41 18 36 V13 C18 9 11 9 11 13 V32" stroke="url(#neo-dossier-entry-clip-step2)" stroke-width="2.8" stroke-linecap="round" />
          </svg>
          <div class="neo-dossier-idcard-tag">VALID // CLEARED</div>

          <div class="flex items-center gap-3 min-w-0 flex-1 mt-2">
            <div class="shrink-0 w-[64px] h-[64px] border-[1.5px] border-[#23201c] bg-[#ece5d6] p-0.5">
              <img :src="`/img/${selectedAvatar}`" :alt="selectedAvatar" class="w-full h-full object-cover" />
            </div>
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-[17px] font-black text-[#1e1b18]" style="font-family: var(--dossier-font-head);">
                  {{ displayPlayerName }}
                </span>
                <span class="neo-dossier-chip">{{ currentGender === 'm' ? '男性' : '女性' }}</span>
                <span class="text-[12px] text-[#4d463c]">
                  目标战区：<strong class="text-[#1e1b18]">{{ selectedRoom?.name || preview?.room.name || selectedRoomId }}</strong>
                </span>
              </div>
              <div class="text-[12px] text-[#4d463c] flex flex-wrap gap-x-4 gap-y-0.5">
                <span v-if="mottoInput.trim()">口头禅：「{{ mottoInput.trim() }}」</span>
                <span v-if="killMsgInput.trim()">击杀：「{{ killMsgInput.trim() }}」</span>
                <span v-if="lastWordInput.trim()">遗言：「{{ lastWordInput.trim() }}」</span>
                <span v-if="!mottoInput.trim() && !killMsgInput.trim() && !lastWordInput.trim()" class="text-[#766d60]">
                  未附加个性宣言
                </span>
              </div>
            </div>
          </div>

          <button type="button" class="neo-dossier-btn shrink-0 mt-2" @click="step = 1">
            ← 修改资料
          </button>
        </section>

        <section class="neo-dossier-memo flex flex-col justify-between gap-2">
          <div class="flex items-start gap-2.5">
            <img
              :src="storyImageUrl"
              alt="亮亮"
              class="w-14 h-12 object-cover border border-[#23201c] bg-[#ece5d6] shrink-0"
            />
            <div class="text-[12px] leading-relaxed text-[#1e1b18] space-y-0.5 min-w-0 flex-1">
              <div class="font-bold text-[#991b1b]">执行官 · 亮亮：</div>
              <p
                v-for="(ln, idx) in liangliangConfirmLines"
                :key="idx"
                class="m-0"
                :class="idx === liangliangConfirmLines.length - 1 ? 'font-bold' : ''"
              >
                {{ ln }}
              </p>
            </div>
          </div>
          <div class="flex justify-end">
            <button type="button" class="neo-dossier-btn !h-7 !text-[11px]" @click="openStoryModal('preview')">
              重温开幕剧情
            </button>
          </div>
        </section>
      </div>

      <div v-if="loadingPreview" class="neo-dossier-table p-6 text-center text-[#766d60]">
        正在调阅初始配给与装备核验单…
      </div>
      <div
        v-else-if="previewError"
        class="p-3 border border-[#b91c1c] bg-[#fef2f2] text-[#b91c1c] text-center text-[13px] font-bold"
      >
        {{ previewError }}
      </div>
      <template v-else-if="preview">
        <!-- Section 1: Rolled Baseline Stats -->
        <section class="neo-dossier-sec">
          <div class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">一、初期基础数值核定</span>
            <span class="font-mono text-[11px] font-normal text-[#766d60]">INITIAL VITALS</span>
          </div>
          <div class="neo-dossier-stat-strip">
            <div class="neo-dossier-stat-cell">
              <div class="text-[11px] text-[#766d60]">生命 / 体力</div>
              <div class="font-mono text-[15px] font-bold text-[#15803d]">
                {{ preview.ticket.maxHp }} / {{ preview.ticket.maxSp }}
              </div>
            </div>
            <div class="neo-dossier-stat-cell">
              <div class="text-[11px] text-[#766d60]">基础攻击</div>
              <div class="font-mono text-[15px] font-bold text-[#9a3412]">{{ preview.ticket.baseAtt }}</div>
            </div>
            <div class="neo-dossier-stat-cell">
              <div class="text-[11px] text-[#766d60]">基础防御</div>
              <div class="font-mono text-[15px] font-bold text-[#0369a1]">{{ preview.ticket.baseDef }}</div>
            </div>
            <div class="neo-dossier-stat-cell">
              <div class="text-[11px] text-[#766d60]">初期资金</div>
              <div class="font-mono text-[15px] font-bold text-[#1e1b18]">￥{{ preview.ticket.money }}</div>
            </div>
            <div class="neo-dossier-stat-cell">
              <div class="text-[11px] text-[#766d60]">追赶经验</div>
              <div class="font-mono text-[15px] font-bold text-[#166534]">{{ preview.ticket.exp }} (Lv.0)</div>
            </div>
          </div>
        </section>

        <!-- Section 2: 6-Slot Equipment Inspection Table -->
        <section class="neo-dossier-sec">
          <div class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">二、全身装备清点表</span>
            <span class="font-mono text-[11px] font-normal text-[#766d60]">EQUIPMENT MANIFEST</span>
          </div>
          <div class="overflow-x-auto">
            <table class="neo-dossier-table min-w-[580px]">
              <thead>
                <tr>
                  <th style="width: 96px;">装备部位</th>
                  <th style="width: 96px;">类别</th>
                  <th>名称</th>
                  <th style="width: 72px;">效果</th>
                  <th style="width: 72px;">耐久</th>
                  <th style="width: 180px;">属性词条</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="slotRow in fullEquipSlots" :key="slotRow.slotKey">
                  <td class="font-bold" :class="slotRow.item ? 'text-[#1e1b18]' : 'text-[#766d60]'">
                    {{ slotRow.slotLabel }}
                  </td>
                  <td>
                    <span v-if="slotRow.item" class="neo-dossier-chip">
                      {{ itemKindLabel(slotRow.item.kind) }}
                    </span>
                    <span v-else class="text-[#766d60]">—</span>
                  </td>
                  <td>
                    <span v-if="slotRow.item" class="font-bold text-[#1e1b18]">{{ slotRow.item.name }}</span>
                    <span v-else class="text-[#766d60]">无</span>
                  </td>
                  <td class="font-mono font-bold text-[#9a3412]">
                    {{ slotRow.item ? slotRow.item.effect : '—' }}
                  </td>
                  <td class="font-mono text-[#1e1b18]">
                    {{ slotRow.item ? formatDurability(slotRow.item.stack, slotRow.item.kind) : '—' }}
                  </td>
                  <td>
                    <div v-if="slotRow.item && slotRow.item.flags?.length" class="flex flex-wrap items-center gap-1">
                      <span
                        v-for="fl in formatItemFlags(slotRow.item.flags)"
                        :key="fl.code"
                        class="neo-dossier-chip !text-[10px]"
                      >{{ fl.label }}</span>
                    </div>
                    <span v-else class="text-[#766d60]">—</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- Section 3: Starter Pack Slots -->
        <section class="neo-dossier-sec">
          <div class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">三、随身包裹清点 (2~7)</span>
            <span class="font-mono text-[11px] font-normal text-[#766d60]">STARTER PACK</span>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
            <div
              v-for="idx in 6"
              :key="idx"
              class="neo-dossier-pack-slot"
              :class="{ 'is-empty': !preview.ticket.bag[idx - 1] }"
            >
              <template v-if="preview.ticket.bag[idx - 1]">
                <div class="min-w-0 truncate">
                  <span class="font-mono text-[11px] text-[#766d60]">[{{ idx + 1 }}]</span>
                  <span class="font-bold text-[#1e1b18] ml-1.5">{{ preview.ticket.bag[idx - 1].name }}</span>
                </div>
                <span class="font-mono text-[11px] text-[#9a3412] shrink-0">
                  {{ itemKindLabel(preview.ticket.bag[idx - 1].kind) }} · 效{{ preview.ticket.bag[idx - 1].effect }} ×{{ formatDurability(preview.ticket.bag[idx - 1].stack, preview.ticket.bag[idx - 1].kind) }}
                </span>
              </template>
              <template v-else>
                <div class="min-w-0 truncate">
                  <span class="font-mono text-[11px] text-[#766d60]">[{{ idx + 1 }}]</span>
                  <span class="text-[12px] text-[#766d60] ml-1.5">空位</span>
                </div>
                <span class="font-mono text-[10px] text-[#766d60] shrink-0">EMPTY</span>
              </template>
            </div>
          </div>
        </section>

        <!-- Dispatch Confirmation Strip -->
        <div class="pt-3 border-t-2 border-b-2 border-[#23201c] py-3 bg-[#f3ede0] px-3 flex flex-wrap items-center justify-between gap-3">
          <div class="text-[12px] text-[#4d463c] flex flex-wrap items-center gap-x-4 gap-y-1">
            <span>战区：<strong class="text-[#1e1b18]">{{ selectedRoom?.name || preview?.room.name || selectedRoomId }}</strong></span>
            <span>阶段：<strong class="font-mono text-[#9a3412]">{{ (preview?.room.restrictStage ?? selectedRoom?.restrictStage ?? 0) }}/{{ (preview?.room.maxRestrictStages ?? selectedRoom?.maxRestrictStages ?? 12) }}禁</strong></span>
            <span>开放区域：<strong class="font-mono text-[#166534]">{{ openMaps.length }}/{{ preview?.maps?.length ?? 0 }}</strong></span>
            <span v-if="nextRestrictCount > 0">下轮预告禁区：<strong class="font-mono text-[#b45309]">{{ nextRestrictCount }} 区</strong></span>
          </div>

          <div class="flex flex-wrap items-center gap-2.5 shrink-0">
            <button type="button" class="neo-dossier-btn" @click="step = 1">
              ← 返回修改资料
            </button>
            <button
              type="button"
              class="neo-dossier-seal-btn"
              :disabled="!canEnter"
              @click="confirmEnter"
            >
              确认配给 · 进入战场 →
            </button>
          </div>
        </div>
      </template>
    </template>
  </div>

  <!-- ====================================================================
       CLASSIC MODE: Original PHPDTS VALID Layout (Preserved)
       ==================================================================== -->
  <div v-else class="mx-auto max-w-[960px] space-y-4">
    <div class="subtitle">入场登记仪式（VALID · 身份宣言登记 → 全身装备查验与入场）</div>

    <!-- Step Progress Indicator -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
      <button
        type="button"
        @click="step = 1"
        class="p-2.5 border text-left transition-colors cursor-pointer rounded-xs"
        :class="step === 1
          ? 'border-[#98fb98] bg-[#102418] text-[#98fb98] font-bold'
          : 'border-[#333] bg-[#0e1118] text-slate-300 hover:border-slate-500'"
      >
        <div class="flex items-center justify-between">
          <span>第一步 · 参战资料与个人宣言</span>
          <span v-if="step === 1" class="text-[10px] px-1.5 py-0.2 rounded-xs bg-emerald-950 border border-emerald-400">当前步骤</span>
          <span v-else class="text-[10px] text-emerald-300">已完成 ✓</span>
        </div>
        <div class="text-[11px] font-normal text-slate-400 mt-0.5 truncate">
          {{ playerNameInput || '未命名' }} · {{ selectedAvatar }} · {{ currentGender === 'm' ? '男生' : '女生' }}
        </div>
      </button>

      <button
        type="button"
        :disabled="!preview?.ticket?.ticketId"
        @click="goStep2FromHeader"
        class="p-2.5 border text-left transition-colors rounded-xs"
        :class="step === 2
          ? 'border-[#98fb98] bg-[#102418] text-[#98fb98] font-bold cursor-pointer'
          : preview?.ticket?.ticketId
            ? 'border-[#333] bg-[#0e1118] text-slate-300 hover:border-slate-500 cursor-pointer'
            : 'border-[#252525] bg-[#0a0c10] text-slate-500 cursor-not-allowed'"
      >
        <div class="flex items-center justify-between">
          <span>第二步 · 全身装备查验与入场确认</span>
          <span v-if="step === 2" class="text-[10px] px-1.5 py-0.2 bg-emerald-950 border border-emerald-400">当前步骤</span>
        </div>
        <div class="text-[11px] font-normal text-slate-400 mt-0.5 truncate">
          {{ preview?.ticket?.weapon?.name ? `武器：${preview.ticket.weapon.name}` : '提交第一步后领取初期配给并查验全身装备' }}
        </div>
      </button>
    </div>

    <!-- Active AFK Session Notice -->
    <div
      v-if="activeSession"
      class="p-3 bg-[#102219] border border-[#98fb98]/80 flex flex-wrap items-center justify-between gap-3 text-left"
    >
      <div class="text-xs leading-relaxed">
        <span class="lime font-bold">当前你在「{{ activeSession.roomName }}」仍有活跃挂机角色</span>
        <span class="slate-300 ml-2">
          ({{ activeSession.playerName }} · {{ activeSession.mapName || '战场内' }} · 挂机斩杀倒计时
          <b class="text-amber-300 font-mono">{{ formatAfkCountdown(activeSession.disconnectLeftSec) }}</b>)
        </span>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="dts-classic-btn dts-tab-active" @click="$emit('resume-game', activeSession.roomId)">
          &gt;&gt; 返回游戏
        </button>
      </div>
    </div>

    <div
      v-else-if="selectedRoomReportSession"
      class="p-3 bg-[#1d190e] border border-[#fde047]/80 flex flex-wrap items-center justify-between gap-3 text-left"
    >
      <div class="text-xs leading-relaxed">
        <span class="yellow font-bold">{{ selectedRoomReportLabel }}</span>
        <span class="slate-300 ml-2">同一角色在本局不可重复入场，可点击查看报告。</span>
      </div>
      <button type="button" class="dts-classic-btn !border-[#fde047] !text-[#fde047] b" @click="$emit('view-report', selectedRoomReportSession.roomId)">
        &gt;&gt; 查看报告
      </button>
    </div>

    <!-- STEP 1: Identity, Avatar, Declarations & Room -->
    <template v-if="step === 1">
      <table class="dts-table w-full text-left">
        <tbody>
          <tr>
            <td class="b1 flex items-center justify-between px-3">
              <span>战前剧情提要 · ACFUN大逃杀2D</span>
              <div class="flex items-center gap-3">
                <button
                  type="button"
                  class="text-xs text-[#fde047] underline cursor-pointer"
                  @click="openStoryModal('preview')"
                >
                  观看开幕剧情
                </button>
                <button
                  type="button"
                  class="text-xs text-[#98fb98] underline cursor-pointer"
                  @click="showStory = !showStory"
                >
                  {{ showStory ? '收起剧情 ▲' : '展开剧情 ▼' }}
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="showStory">
            <td class="b3 p-3">
              <div class="flex flex-col sm:flex-row gap-3 items-start">
                <img
                  :src="storyImageUrl"
                  alt="亮亮"
                  class="w-32 h-24 object-cover border border-[#3c4558] bg-[#0b0d12] shrink-0"
                />
                <div class="text-xs leading-relaxed text-[#e5e7eb] space-y-1.5 min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="px-1.5 py-0.2 bg-[#16271d] border border-[#4a6354] text-[#98fb98] font-bold">
                      执行官 · 亮亮
                    </span>
                    <span class="text-[11px] text-slate-400">现场引导通信</span>
                  </div>
                  <p
                    v-for="(ln, idx) in liangliangWelcomeLines"
                    :key="idx"
                    :class="idx === liangliangWelcomeLines.length - 1 ? 'text-[#98fb98] b' : ''"
                  >
                    {{ ln }}
                  </p>
                </div>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1" colspan="2">一、参战房间与角色身份设定</td>
          </tr>
          <tr>
            <td class="b2" style="width: 155px;">目标战场房间</td>
            <td class="b3 text-left">
              <div class="flex flex-wrap items-center gap-2">
                <select v-model="selectedRoomId" class="min-w-0 w-full sm:w-auto sm:min-w-[300px]" @change="onRoomChanged">
                  <option v-for="rm in rooms" :key="rm.id" :value="rm.id">
                    [{{ rm.id }}] {{ rm.name }} [{{ roomModeBadge(rm.mode) }}] ({{ rm.restrictStage }}/{{ rm.maxRestrictStages }}禁 · {{ rm.alivePlayers }}存活)
                  </option>
                </select>
                <button type="button" class="dts-classic-btn" @click="refreshRoomsOnly">刷新房间</button>
                <span v-if="selectedRoom?.phase === 'ended'" class="red b text-xs">当前房间已终局，请等待下局倒计时或更换房间</span>
                <span v-else-if="selectedRoom?.entryOpen === false" class="red b text-xs">当前房间已停止新玩家进场</span>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">玩家参战昵称</td>
            <td class="b3 text-left">
              <div class="flex flex-wrap items-center gap-2">
                <input
                  v-model="playerNameInput"
                  type="text"
                  maxlength="20"
                  class="w-full sm:w-64"
                  placeholder="请输入战场中显示的昵称"
                />
                <span class="text-xs grey">最多 20 字</span>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b2">性别与头像立绘</td>
            <td class="b3 text-left space-y-2.5">
              <div class="flex flex-wrap items-center gap-3">
                <img :src="`/img/${selectedAvatar}`" alt="selected" class="w-14 h-14 object-cover border border-[#98fb98] bg-[#0b0d12]" />
                <div class="space-y-1">
                  <div class="flex items-center gap-2">
                    <span class="evergreen b text-sm">{{ selectedAvatar }}</span>
                    <span class="text-xs text-amber-200">
                      ({{ currentGender === 'm' ? '男性 → 配发【男生校服】' : '女性 → 配发【女生校服】' }})
                    </span>
                  </div>
                  <div class="flex items-center gap-2">
                    <button
                      type="button"
                      class="dts-classic-btn text-xs"
                      :class="currentGender === 'f' ? 'dts-tab-active' : ''"
                      @click="switchGender('f')"
                    >
                      女生立绘 (f_*)
                    </button>
                    <button
                      type="button"
                      class="dts-classic-btn text-xs"
                      :class="currentGender === 'm' ? 'dts-tab-active' : ''"
                      @click="switchGender('m')"
                    >
                      男生立绘 (m_*)
                    </button>
                  </div>
                </div>
              </div>
              <div class="grid grid-cols-8 sm:grid-cols-16 gap-1 max-h-40 overflow-y-auto p-1.5 bg-[#0e0e0e] border border-[#333]">
                <button
                  v-for="av in filteredAvatarPool"
                  :key="av"
                  type="button"
                  @click="selectAvatar(av)"
                  class="p-0.5 border cursor-pointer bg-[#111]"
                  :class="selectedAvatar === av ? 'border-[#98fb98] ring-1 ring-[#98fb98]' : 'border-[#333] opacity-75 hover:opacity-100'"
                >
                  <img :src="`/img/${av}`" :alt="av" class="w-full aspect-square object-cover" />
                </button>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b1" colspan="2">二、个人参战宣言设定（在战斗广播或阵亡时展示，可留空）</td>
          </tr>
          <tr>
            <td class="b2">个人口头禅 (Motto)</td>
            <td class="b3 text-left">
              <input
                v-model="mottoInput"
                type="text"
                maxlength="80"
                class="w-full max-w-[560px]"
                placeholder="例如：这一局就当出门散步好了。"
              />
            </td>
          </tr>
          <tr>
            <td class="b2">击杀宣言 (Kill Msg)</td>
            <td class="b3 text-left">
              <input
                v-model="killMsgInput"
                type="text"
                maxlength="80"
                class="w-full max-w-[560px]"
                placeholder="击败对手时向全战场播报的话语，例如：抱歉，背包我先收下了！"
              />
            </td>
          </tr>
          <tr>
            <td class="b2">临终遗言 (Last Word)</td>
            <td class="b3 text-left">
              <input
                v-model="lastWordInput"
                type="text"
                maxlength="80"
                class="w-full max-w-[560px]"
                placeholder="不幸倒下时留在战场的最后一句话，例如：怎么会……在这里停下……"
              />
            </td>
          </tr>
          <tr v-if="previewError">
            <td class="b3 text-center red py-2" colspan="2">{{ previewError }}</td>
          </tr>
          <tr>
            <td class="b3 text-center" colspan="2" style="padding: 12px;">
              <div class="flex flex-wrap justify-center gap-3">
                <button
                  type="button"
                  class="b_button bc_black lime b"
                  :disabled="loadingPreview || !selectedRoomId || Boolean(selectedRoomReportSession)"
                  @click="proceedToStep2"
                >
                  {{ loadingPreview ? '正在核验身份与抽取初始装备...' : '下一步：领取配给并查验全身装备 →' }}
                </button>
                <button type="button" class="dts-classic-btn" @click="go('/')">返回大厅首页</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- STEP 2: Full Equipment Inspection -->
    <template v-else>
      <div class="p-3 bg-[#10151d] border border-[#3d4759] flex flex-wrap items-center justify-between gap-3 text-left">
        <div class="flex items-center gap-3 min-w-0">
          <img :src="`/img/${selectedAvatar}`" alt="avatar" class="w-14 h-14 object-cover border border-[#98fb98] bg-[#0b0d12] shrink-0" />
          <div class="text-xs space-y-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm b text-[#cceafa]">{{ displayPlayerName }}</span>
              <span class="px-1.5 py-0.2 bg-[#16271d] border border-[#4a6354] text-[#98fb98]">
                {{ currentGender === 'm' ? '男性' : '女性' }}
              </span>
              <span class="grey">目标房间：{{ selectedRoom?.name || preview?.room.name || selectedRoomId }}</span>
            </div>
            <div class="text-[11px] text-slate-300 flex flex-wrap gap-x-4 gap-y-0.5">
              <span v-if="mottoInput.trim()">口头禅：「{{ mottoInput.trim() }}」</span>
              <span v-if="killMsgInput.trim()">杀人宣言：「{{ killMsgInput.trim() }}」</span>
              <span v-if="lastWordInput.trim()">遗言：「{{ lastWordInput.trim() }}」</span>
              <span v-if="!mottoInput.trim() && !killMsgInput.trim() && !lastWordInput.trim()" class="grey">尚未填写个性宣言</span>
            </div>
          </div>
        </div>
        <button type="button" class="dts-classic-btn shrink-0" @click="step = 1">
          &lt;&lt; 返回修改昵称 / 头像 / 宣言
        </button>
      </div>

      <div class="b3 border border-[#3c4558] p-3 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
        <div class="flex items-start gap-3 min-w-0">
          <img
            :src="storyImageUrl"
            alt="亮亮"
            class="w-14 h-12 object-cover border border-[#3c4558] bg-[#0b0d12] shrink-0"
          />
          <div class="text-xs leading-relaxed text-[#e5e7eb] space-y-1 min-w-0">
            <div class="text-[#98fb98] font-bold">执行官 · 亮亮：</div>
            <p v-for="(ln, idx) in liangliangConfirmLines" :key="idx" :class="idx === liangliangConfirmLines.length - 1 ? 'text-[#fde047]' : ''">
              {{ ln }}
            </p>
          </div>
        </div>
        <button type="button" class="dts-classic-btn shrink-0" @click="openStoryModal('preview')">
          重温开幕剧情
        </button>
      </div>

      <table class="dts-table w-full text-left">
        <tbody>
          <tr>
            <td class="b1" colspan="6">三、初期能力值与全身装备清单核验</td>
          </tr>
          <tr v-if="loadingPreview">
            <td class="b3 py-4 text-center grey" colspan="6">正在读取并核验初期装备清单...</td>
          </tr>
          <tr v-else-if="previewError">
            <td class="b3 py-3 text-center red" colspan="6">{{ previewError }}</td>
          </tr>
          <template v-else-if="preview">
            <tr>
              <td class="b2" style="width: 110px;">初始基础面板</td>
              <td class="b3 text-xs space-x-4" colspan="5">
                <span>生命 / 体力：<b class="lime">{{ preview.ticket.maxHp }} / {{ preview.ticket.maxSp }}</b></span>
                <span>基础攻击：<b class="yellow">{{ preview.ticket.baseAtt }}</b></span>
                <span>基础防御：<b class="clan">{{ preview.ticket.baseDef }}</b></span>
                <span>初期资金：<b class="text-amber-300">￥{{ preview.ticket.money }}</b></span>
                <span>追赶经验：<b class="evergreen">{{ preview.ticket.exp }} (Lv.0)</b></span>
              </td>
            </tr>
            <tr class="text-xs text-slate-300">
              <td class="b2" style="width: 110px;">装备部位</td>
              <td class="b2" style="width: 110px;">类别</td>
              <td class="b2">名称</td>
              <td class="b2" style="width: 75px;">效果</td>
              <td class="b2" style="width: 75px;">耐久</td>
              <td class="b2">属性词条</td>
            </tr>
            <tr v-for="slotRow in fullEquipSlots" :key="slotRow.slotKey" class="text-xs">
              <td class="b2 font-bold" :class="slotRow.item ? 'text-[#98fb98]' : 'text-slate-400'">
                {{ slotRow.slotLabel }}
              </td>
              <td class="b3">
                <span
                  v-if="slotRow.item"
                  class="px-1.5 py-0.2 bg-[#16271d] border border-[#4a6354] text-[#98fb98]"
                >
                  {{ itemKindLabel(slotRow.item.kind) }}
                </span>
                <span v-else class="grey">—</span>
              </td>
              <td class="b3">
                <span v-if="slotRow.item" class="b text-white">{{ slotRow.item.name }}</span>
                <span v-else class="grey">无</span>
              </td>
              <td class="b3 font-mono text-amber-200">
                {{ slotRow.item ? slotRow.item.effect : '-' }}
              </td>
              <td class="b3 font-mono text-amber-200">
                {{ slotRow.item ? formatDurability(slotRow.item.stack, slotRow.item.kind) : '-' }}
              </td>
              <td class="b3">
                <div v-if="slotRow.item && slotRow.item.flags?.length" class="flex flex-wrap items-center gap-1">
                  <span
                    v-for="fl in formatItemFlags(slotRow.item.flags)"
                    :key="fl.code"
                    class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200"
                  >{{ fl.label }}</span>
                </div>
                <span v-else class="grey">—</span>
              </td>
            </tr>
            <tr>
              <td class="b2">随身包裹 (2~7)</td>
              <td class="b3" colspan="5">
                <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-1.5 text-xs py-1">
                  <div
                    v-for="idx in 6"
                    :key="idx"
                    class="px-2 py-1.5 bg-[#0e1118] border border-[#333] flex items-center justify-between gap-2"
                    :class="!preview.ticket.bag[idx - 1] ? 'opacity-65 border-dashed' : ''"
                  >
                    <template v-if="preview.ticket.bag[idx - 1]">
                      <div class="truncate">
                        <span class="grey font-mono">[{{ idx + 1 }}]</span>
                        <span class="b text-slate-100 ml-1">{{ preview.ticket.bag[idx - 1].name }}</span>
                      </div>
                      <span class="text-[11px] font-mono text-amber-200 shrink-0">
                        {{ itemKindLabel(preview.ticket.bag[idx - 1].kind) }} · 效{{ preview.ticket.bag[idx - 1].effect }} ×{{ formatDurability(preview.ticket.bag[idx - 1].stack, preview.ticket.bag[idx - 1].kind) }}
                      </span>
                    </template>
                    <template v-else>
                      <div class="truncate">
                        <span class="grey font-mono">[{{ idx + 1 }}]</span>
                        <span class="grey ml-1">空位</span>
                      </div>
                      <span class="text-[10px] font-mono text-slate-500 shrink-0">EMPTY</span>
                    </template>
                  </div>
                </div>
              </td>
            </tr>
          </template>
        </tbody>
      </table>

      <table class="dts-table w-full text-left">
        <tbody>
          <tr>
            <td class="b1 px-3">四、入场核准</td>
          </tr>
          <tr>
            <td class="b3 p-3 text-xs leading-relaxed">
              <div class="flex flex-wrap items-center gap-3 text-slate-200">
                <span>目标房间：<b class="text-[#cceafa]">{{ selectedRoom?.name || preview?.room.name || selectedRoomId }}</b></span>
                <span>当前禁区：<b class="font-mono text-amber-300">{{ (preview?.room.restrictStage ?? selectedRoom?.restrictStage ?? 0) }}/{{ (preview?.room.maxRestrictStages ?? selectedRoom?.maxRestrictStages ?? 12) }}禁</b></span>
                <span>开放安全区：<b class="font-mono text-[#98fb98]">{{ openMaps.length }}/{{ preview?.maps?.length ?? 0 }}</b></span>
                <span v-if="nextRestrictCount > 0">下轮将禁：<b class="font-mono text-amber-300">{{ nextRestrictCount }} 区</b></span>
              </div>
            </td>
          </tr>
          <tr>
            <td class="b3 text-center" style="padding: 12px;">
              <div class="flex flex-wrap justify-center gap-3">
                <button type="button" class="dts-classic-btn" @click="step = 1">
                  &lt;&lt; 返回上一步修改资料
                </button>
                <button
                  type="button"
                  class="b_button bc_black lime b"
                  :disabled="!canEnter"
                  @click="confirmEnter"
                >
                  确认全身装备并进入战场 →
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </template>
  </div>

  <StoryModal
    :open="openingModalOpen"
    mode="opening"
    badge-text="开幕剧情"
    :pages="openingClassicPages"
    :alt-pages="preview?.entryStories?.openingModern ?? []"
    allow-dont-show
    :skip-storage-key="SKIP_OPENING_STORAGE_KEY"
    @finish="onOpeningModalDone"
    @close="onOpeningModalDone"
  />
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import StoryModal, { SKIP_OPENING_STORAGE_KEY } from '../components/StoryModal.vue';
import { apiPrepareEntry } from '../game/api';
import { ensureLobbyRooms } from '../game/lobbyRoom';
import { formatDurability, formatItemFlags, itemKindLabel } from '../game/itemMeta';
import { formatAfkCountdown, getStoredRoomToken, type ActiveBattleSession } from '../game/session';
import { isNeoUi } from '../game/uiTheme';
import type { AuthUser, EntryRoomPreviewResponse, ItemSpec, RoomSummary } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

const openingClassicPages = computed(() => {
  if (preview.value?.entryStories?.openingClassic?.length) {
    return preview.value.entryStories.openingClassic;
  }
  return [
    {
      id: 'fallback_1',
      title: 'ACFUN 动漫祭开幕',
      image: '/img/story_0.gif',
      bannerTitle: '■ ACFUN LIFE GAME ■',
      bannerSubtitle: 'ACFUN 大 逃 杀',
      lines: [
        { text: '会场的灯光熄灭，执行官三人组在主席台上宣告「ACFUN 大逃杀」强行启动。', color: 'yellow' },
        { speaker: '红暮', color: 'crimson', text: '“我的名字是红暮，红杀将军 红暮。祝你们好运，参战者。”' },
      ],
    },
  ];
});

const DRAFT_STORAGE_KEY = 'dts2d_entry_profile_draft_v1';

const props = defineProps<{
  token?: string;
  user: AuthUser | null;
  initialRoomId: string;
  initialName: string;
  initialAvatar: string;
  initialClubId: number;
  activeSession?: ActiveBattleSession | null;
  roomSessions?: Record<string, ActiveBattleSession>;
}>();

const emit = defineEmits<{
  (e: 'enter-room', payload: {
    roomId: string;
    roomName: string;
    playerName: string;
    avatar: string;
    clubId: number;
    ticketId: string;
    spawnMapId: number;
    motto: string;
    killMsg: string;
    lastWord: string;
  }): void;
  (e: 'resume-game', roomId?: string): void;
  (e: 'view-report', roomId: string): void;
}>();

const femaleAvatars = Array.from({ length: 16 }, (_, i) => `f_${i}.gif`);
const maleAvatars = Array.from({ length: 16 }, (_, i) => `m_${i}.gif`);

function loadDraft(): {
  playerName?: string;
  avatar?: string;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
} {
  try {
    const raw = localStorage.getItem(DRAFT_STORAGE_KEY);
    if (!raw) return {};
    return JSON.parse(raw) || {};
  } catch {
    return {};
  }
}

function saveDraft(): void {
  try {
    localStorage.setItem(DRAFT_STORAGE_KEY, JSON.stringify({
      playerName: playerNameInput.value,
      avatar: selectedAvatar.value,
      motto: mottoInput.value,
      killMsg: killMsgInput.value,
      lastWord: lastWordInput.value,
    }));
  } catch {
    // ignore
  }
}

const draft = loadDraft();

const step = ref<1 | 2>(1);
const rooms = ref<RoomSummary[]>([]);
const preview = ref<EntryRoomPreviewResponse | null>(null);
const loadingPreview = ref(false);
const previewError = ref('');
const showStory = ref(true);
const openingModalOpen = ref(false);
const openingModalMode = ref<'preview' | 'enter'>('preview');

const selectedRoomId = ref(props.initialRoomId || 'room-1');
const playerNameInput = ref(draft.playerName || props.user?.displayName || props.initialName || '常磐参战者');
const selectedAvatar = ref(draft.avatar || props.user?.avatar || props.initialAvatar || 'f_0.gif');
const mottoInput = ref(draft.motto || props.user?.motto || '');
const killMsgInput = ref(draft.killMsg || props.user?.killMsg || '');
const lastWordInput = ref(draft.lastWord || props.user?.lastWord || '');

watch(
  () => props.user,
  (u) => {
    if (!u) return;
    if (!mottoInput.value && u.motto) mottoInput.value = u.motto;
    if (!killMsgInput.value && u.killMsg) killMsgInput.value = u.killMsg;
    if (!lastWordInput.value && u.lastWord) lastWordInput.value = u.lastWord;
  },
);

const storyImageUrl = '/img/story_0.gif';

const currentGender = computed<'m' | 'f'>(() => (selectedAvatar.value.startsWith('m_') ? 'm' : 'f'));

const filteredAvatarPool = computed(() =>
  currentGender.value === 'm' ? [...maleAvatars, ...femaleAvatars] : [...femaleAvatars, ...maleAvatars],
);

const selectedRoom = computed(() =>
  rooms.value.find((r) => r.id === selectedRoomId.value) ?? preview.value?.room ?? null,
);

const displayPlayerName = computed(() =>
  playerNameInput.value.trim() || props.user?.displayName || '常磐参战者',
);

const DEFAULT_LIANGLIANG_WELCOME = [
  '“欢迎参加本次ACFUN动漫祭。”',
  '“我是本次ACFUN动漫祭的工作人员，你可以叫我「亮亮」。”',
  '“本次动漫祭不同于以往，各项活动将采用虚拟现实系统进行。”',
  '“请参加者如实填写身份资料，以便领取神经接入装置。身份资料请填写在下面。”',
];

const DEFAULT_LIANGLIANG_CONFIRM = [
  '“{name}，对吧？正在为您创建虚拟身份……”',
  '“创建完成！您可以凭这个身份参加我们的特别活动了。”',
  '“会场入口就在前面。动漫祭的开幕仪式就要开始了，请您尽快入场。”',
];

const liangliangWelcomeLines = computed(() => {
  const rich = preview.value?.entryStories?.liangliangWelcome;
  const raw = rich?.length ? rich : (preview.value?.storyLines?.length ? preview.value.storyLines : DEFAULT_LIANGLIANG_WELCOME);
  return raw.map((ln) => ln.replace(/\{name\}/g, displayPlayerName.value));
});

const liangliangConfirmLines = computed(() => {
  const lines = preview.value?.entryStories?.liangliangConfirm;
  const raw = lines?.length ? lines : DEFAULT_LIANGLIANG_CONFIRM;
  return raw.map((ln) => ln.replace(/\{name\}/g, displayPlayerName.value));
});

const fullEquipSlots = computed(() => {
  const tkt = preview.value?.ticket;
  const rows: Array<{ slotKey: string; slotLabel: string; item: ItemSpec | null }> = [
    { slotKey: 'weapon', slotLabel: '主手武器', item: tkt?.weapon ?? null },
    { slotKey: 'body', slotLabel: '身体防具', item: tkt?.body ?? null },
    { slotKey: 'head', slotLabel: '头部防具', item: null },
    { slotKey: 'arm', slotLabel: '手臂防具', item: null },
    { slotKey: 'foot', slotLabel: '腿部防具', item: null },
    { slotKey: 'accessory', slotLabel: '饰品装备', item: null },
  ];
  return rows;
});

const openMaps = computed(() =>
  (preview.value?.maps ?? []).filter((m) => !m.restricted && m.id !== 0 && m.id !== 34),
);

const nextRestrictCount = computed(() =>
  (preview.value?.maps ?? []).filter((m) => !m.restricted && m.nextRestricted).length,
);

const selectedRoomSession = computed<ActiveBattleSession | null>(() => {
  const rid = selectedRoomId.value;
  if (!rid) return null;
  return props.roomSessions?.[rid] ?? (props.activeSession?.roomId === rid ? props.activeSession : null);
});

const selectedRoomReportSession = computed<ActiveBattleSession | null>(() => {
  const s = selectedRoomSession.value;
  if (!s) return null;
  if (s.canViewReport || s.status === 'eliminated' || s.status === 'escaped' || s.status === 'ended') {
    return s;
  }
  return null;
});

const selectedRoomReportLabel = computed(() => {
  const s = selectedRoomReportSession.value;
  if (!s) return '';
  if (s.status === 'escaped') return `你在「${s.roomName}」已独自逃脱`;
  if (s.status === 'ended') return `你在「${s.roomName}」本局已结束`;
  return `你在「${s.roomName}」本局已出局`;
});

watch(
  [selectedRoomId, () => props.roomSessions],
  () => {
    const s = selectedRoomSession.value;
    if (s && s.status === 'alive' && s.alive) {
      emit('resume-game', s.roomId);
    }
  },
  { immediate: true },
);

const canEnter = computed(() => {
  if (selectedRoomReportSession.value) return false;
  if (selectedRoomSession.value?.status === 'alive') return false;
  if (!preview.value?.ticket?.ticketId) return false;
  if (preview.value.room.phase === 'ended' || preview.value.room.entryOpen === false) return false;
  return openMaps.value.length > 0;
});

function roomModeBadge(mode: string): string {
  if (mode === 'standard') return '大房间';
  if (mode === 'demo') return '练习房';
  return '快速模式';
}

function ticketCacheKey(roomId: string): string {
  return `dts2d_entry_ticket_${roomId}`;
}

function go(path: AppRoutePath): void {
  navigateTo(path);
}

async function fetchEntryPreview(allowRoomFallback = true): Promise<boolean> {
  if (!selectedRoomId.value) return false;
  loadingPreview.value = true;
  previewError.value = '';
  try {
    const savedTicket = sessionStorage.getItem(ticketCacheKey(selectedRoomId.value)) || '';
    const savedSessTok = selectedRoomSession.value?.sessionToken || getStoredRoomToken(selectedRoomId.value);
    const res = await apiPrepareEntry(
      selectedRoomId.value,
      {
        ticketId: savedTicket,
        sessionToken: savedSessTok || undefined,
        gender: currentGender.value,
        motto: mottoInput.value.trim(),
        killMsg: killMsgInput.value.trim(),
        lastWord: lastWordInput.value.trim(),
      },
      props.token,
    );
    preview.value = res;
    if (res.ticket?.ticketId) {
      sessionStorage.setItem(ticketCacheKey(selectedRoomId.value), res.ticket.ticketId);
    }
    return true;
  } catch (e: any) {
    const msg = String(e?.message || '');
    if (allowRoomFallback && (msg.includes('404') || msg.includes('房间不存在'))) {
      await loadRooms();
      if (rooms.value.length && rooms.value[0].id !== selectedRoomId.value) {
        selectedRoomId.value = rooms.value[0].id;
        return fetchEntryPreview(false);
      }
    }
    previewError.value = msg || '读取房间入场配置失败';
    return false;
  } finally {
    loadingPreview.value = false;
  }
}

async function loadRooms(): Promise<void> {
  try {
    const list = await ensureLobbyRooms(true);
    if (list.length) {
      rooms.value = list;
      if (!rooms.value.some((r) => r.id === selectedRoomId.value)) {
        selectedRoomId.value = rooms.value[0].id;
      }
    }
  } catch {
    // ignore
  }
}

async function refreshRoomsOnly(): Promise<void> {
  await loadRooms();
}

async function onRoomChanged(): Promise<void> {
  preview.value = null;
}

function switchGender(g: 'm' | 'f'): void {
  const numMatch = selectedAvatar.value.match(/^[fm]_(\d+\.gif)$/);
  const suffix = numMatch ? numMatch[1] : '0.gif';
  selectedAvatar.value = `${g}_${suffix}`;
  saveDraft();
}

function selectAvatar(av: string): void {
  selectedAvatar.value = av;
  saveDraft();
}

async function proceedToStep2(): Promise<void> {
  saveDraft();
  const ok = await fetchEntryPreview(true);
  if (ok && preview.value?.ticket?.ticketId) {
    step.value = 2;
  }
}

async function goStep2FromHeader(): Promise<void> {
  if (!preview.value?.ticket?.ticketId) return;
  saveDraft();
  await fetchEntryPreview(true);
  step.value = 2;
}

function openStoryModal(mode: 'preview' | 'enter' = 'preview'): void {
  openingModalMode.value = mode;
  openingModalOpen.value = true;
}

function doEnterRoom(): void {
  if (!preview.value || !canEnter.value) return;
  saveDraft();
  const rm = rooms.value.find((r) => r.id === selectedRoomId.value) ?? preview.value.room;
  const ticketId = preview.value.ticket.ticketId;
  sessionStorage.removeItem(ticketCacheKey(rm.id));
  emit('enter-room', {
    roomId: rm.id,
    roomName: rm.name,
    playerName: displayPlayerName.value,
    avatar: selectedAvatar.value,
    clubId: 0,
    ticketId,
    spawnMapId: 0,
    motto: mottoInput.value.trim(),
    killMsg: killMsgInput.value.trim(),
    lastWord: lastWordInput.value.trim(),
  });
}

function onOpeningModalDone(): void {
  openingModalOpen.value = false;
  if (openingModalMode.value === 'enter') {
    openingModalMode.value = 'preview';
    doEnterRoom();
  }
}

function confirmEnter(): void {
  if (!preview.value || !canEnter.value) return;
  saveDraft();
  if (localStorage.getItem(SKIP_OPENING_STORAGE_KEY) === '1') {
    doEnterRoom();
    return;
  }
  openStoryModal('enter');
}

onMounted(async () => {
  await loadRooms();
});
</script>
