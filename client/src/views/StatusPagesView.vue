<template>
  <div class="mx-auto space-y-4 pb-6" :class="mode === 'winner' ? 'max-w-[1160px]' : 'max-w-[1040px]'">
    <!-- /map: 地图状态 -->
    <template v-if="mode === 'map'">
      <div v-if="isNeoUi" class="space-y-1 text-center">
        <div class="neo-eyebrow">TELEMETRY // MAP GRID</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">常磐市 · 实时地图封禁与分布状态</h1>
      </div>
      <div v-else class="subtitle">常磐市 · 实时地图封禁与分布状态</div>

      <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
        <span class="grey">选择观测房间:</span>
        <select v-model="selectedRoomId" class="max-w-full">
          <option v-for="rm in rooms" :key="rm.id" :value="rm.id">{{ rm.name }} ({{ rm.id }})</option>
        </select>
        <button type="button" class="dts-classic-btn" @click="loadOverview">刷新状态</button>
      </div>

      <div :class="isNeoUi ? 'neo-card overflow-x-auto' : 'overflow-x-auto'">
        <table class="dts-table w-full">
          <tbody>
            <tr>
              <td class="b1">
                房间概况: <span class="yellow">{{ selectedRoom?.name || selectedRoomId }}</span>
                <span class="clan ml-2">{{ selectedRoom ? `${selectedRoom.restrictStage}/${selectedRoom.maxRestrictStages}禁 · ${selectedRoom.weatherName}` : '' }}</span>
                <span class="grey ml-2">({{ selectedRoom ? `${selectedRoom.restrictedCount}/${selectedRoom.totalMaps} 区封闭` : '-' }})</span>
              </td>
            </tr>
            <tr>
              <td class="b3 p-3 text-left">
                <div v-if="loadingMaps" class="py-6 text-center yellow text-xs">正在读取实时棋盘地图分布...</div>
                <ChessboardMap v-else-if="roomMaps.length > 0" :maps="roomMaps" :interactive="false" :compact="false" />
                <div v-else class="py-6 text-center grey text-xs">暂无地图分布数据。</div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- /news: 进行状况（场外实时窥探，还原 legacy news.php / news.htm） -->
    <template v-else-if="mode === 'news'">
      <div v-if="isNeoUi" class="space-y-1 text-center">
        <div class="neo-eyebrow">LIVE FEED // OFF-FIELD MONITOR</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">进行状况 · 战局事件与禁区速报</h1>
      </div>
      <div v-else class="subtitle">进行状况</div>

      <!-- Room Picker + Refresh Controls -->
      <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
        <span class="grey">窥探房间:</span>
        <select v-model="selectedRoomId" class="max-w-full" @change="loadRoomNews">
          <option v-for="rm in rooms" :key="rm.id" :value="rm.id">
            {{ rm.name }} ({{ rm.id }} · {{ rm.restrictStage }}/{{ rm.maxRestrictStages }}禁)
          </option>
        </select>
        <button type="button" class="dts-classic-btn" :disabled="loadingNews" @click="loadRoomNews">
          {{ loadingNews ? '读取中...' : '立即刷新' }}
        </button>
        <label class="inline-flex items-center gap-1 cursor-pointer grey ml-1">
          <input v-model="autoRefreshNews" type="checkbox" />
          <span>5秒自动同步</span>
        </label>
      </div>

      <!-- Legacy Crimzonnews Header + Status Block -->
      <div :class="isNeoUi ? 'neo-card p-4 space-y-3 text-left' : 'dts-table w-full text-left'">
        <div :class="isNeoUi ? '' : 'b3 p-3.5 text-left space-y-2.5'">
          <div class="flex flex-wrap items-start gap-3">
            <img
              src="/img/Crimzonnews.gif"
              alt="进行状况播报"
              class="h-12 w-auto object-contain border border-[#3a4252] bg-[#0b0e14] shrink-0"
              @error="($event.target as HTMLImageElement).style.display = 'none'"
            />
            <div class="text-xs leading-relaxed flex-1 min-w-[220px] space-y-0.5">
              <div class="yellow b">红暮新闻速递 · 场外实时战场态势（已屏蔽队内私密聊天）</div>
              <div class="grey">可在此切换查看最新 50 条战况、全量历史战况或公屏聊天与阵亡遗言，把握各区禁区推进节奏。</div>
            </div>
          </div>

          <div
            v-if="newsData"
            class="p-2.5 border text-xs leading-relaxed space-y-1"
            :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0b0e14] border-[#2c3342]'"
          >
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
              <span class="evergreen">当前时间：<b class="font-mono">{{ nowClockLabel }}</b></span>
              <span class="evergreen">房间进行：<b class="font-mono">{{ formatHMSDuration(newsData.room.elapsedSec) }}</b></span>
              <span class="evergreen">当前天气：<b class="clan">{{ newsData.room.weatherName }}</b></span>
              <span class="evergreen">
                禁区倒计时：<b class="yellow font-mono">{{ newsData.room.phase === 'ended' ? '本局已结束' : formatHMSDuration(newsData.room.nextRestrictSec) }}</b>
              </span>
              <span class="grey">
                存活 <b class="lime">{{ newsData.room.alivePlayers }}</b> / 激活 <b class="clan">{{ newsData.room.validPlayers }}</b> / 死亡 <b class="red">{{ newsData.room.deadPlayers }}</b>
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <span v-if="newsData.duel" class="red b">游戏已经进入死斗模式！</span>
              <span v-else-if="newsData.combo" class="yellow b">游戏已经进入连斗阶段！</span>
              <span v-if="newsData.hacked" class="evergreen b">（禁区已解除）</span>
              <span v-if="newsData.room.phase === 'ended'" class="red b">本局已于 {{ newsData.room.restrictStage }} 禁结束</span>
            </div>

            <!-- {template areainfo} Parity -->
            <div>
              <span class="evergreen b">现在的禁区是：</span>
              <span v-if="newsData.restrictedNames?.length" class="red">
                {{ newsData.restrictedNames.join(' ') }}
              </span>
              <span v-else class="grey">暂无禁区</span>
            </div>
            <div>
              <span class="evergreen b">下回的禁区是：</span>
              <template v-if="newsData.room.upcomingRestrictNames?.length">
                <span class="yellow">{{ newsData.room.upcomingRestrictNames[0]?.join(' ') }}</span>
                <span v-if="newsData.room.upcomingRestrictNames.length > 1" class="grey ml-2">
                  （再下回：{{ newsData.room.upcomingRestrictNames[1]?.join(' ') }}）
                </span>
              </template>
              <span v-else class="grey">无更多待封禁区域</span>
            </div>
          </div>

          <!-- Legacy 3 Buttons + Category Sub-filter -->
          <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
            <div class="flex flex-wrap gap-1.5">
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ '!border-[#98fb98] !text-[#98fb98] b': newsQueryMode === 'last' }"
                @click="setNewsMode('last')"
              >
                显示最新的 50 条消息
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ '!border-[#98fb98] !text-[#98fb98] b': newsQueryMode === 'all' }"
                @click="setNewsMode('all')"
              >
                显示全部消息
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ '!border-[#98fb98] !text-[#98fb98] b': newsQueryMode === 'chat' }"
                @click="setNewsMode('chat')"
              >
                显示最新聊天记录
              </button>
            </div>

            <div class="flex flex-wrap gap-1 text-[11px]">
              <button
                v-for="tab in newsTabs"
                :key="tab.key"
                type="button"
                class="dts-classic-btn"
                :class="{ '!border-amber-300 !text-amber-200': newsKindFilter === tab.key }"
                @click="newsKindFilter = tab.key"
              >
                {{ tab.label }}
              </button>
            </div>
          </div>

          <!-- Date-Grouped News Feed -->
          <div
            class="p-3 border max-h-[560px] overflow-y-auto text-xs leading-relaxed text-left"
            :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#090c11] border-[#262c38]'"
          >
            <div v-if="newsError" class="red py-4 text-center">{{ newsError }}</div>
            <div v-else-if="!filteredLiveNews.length" class="grey py-6 text-center">
              当前分类下暂无战况记录。
            </div>
            <div v-else class="space-y-3">
              <div v-for="grp in groupedLiveNews" :key="grp.dayLabel" class="space-y-1">
                <div class="evergreen font-bold">{{ grp.dayLabel }}</div>
                <ul class="list-disc pl-5 space-y-0.5">
                  <li v-for="ev in grp.items" :key="ev.seq">
                    <span class="font-mono text-slate-400">{{ formatNewsTimeHMS(ev.timestamp, ev.elapsedSec) }}，</span>
                    <span v-if="newsQueryMode === 'chat' || ev.channel === 'chat_public'" class="grey mr-1">[{{ newsKindBadgeLabel(ev) }}]</span>
                    <span :class="newsKindColorClass(ev)">
                      <template v-if="ev.channel === 'chat_public' && ev.sender">
                        【全员】{{ ev.sender }}：{{ ev.text }}
                      </template>
                      <template v-else-if="ev.channel === 'chat_story' && ev.sender">
                        {{ ev.sender }}：「{{ ev.text }}」
                      </template>
                      <template v-else>
                        {{ ev.text }}
                      </template>
                    </span>
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <div class="flex flex-wrap justify-between items-center text-[11px] grey pt-0.5">
            <span>共 {{ newsData?.totalCount ?? 0 }} 条匹配记录（当前显示 {{ filteredLiveNews.length }} 条）</span>
            <div class="flex gap-2">
              <button type="button" class="dts-classic-btn" @click="go('/map')">查看棋盘地图</button>
              <button type="button" class="dts-classic-btn" @click="go('/winner')">查看历史优胜者</button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- /alive: 当前幸存 -->
    <template v-else-if="mode === 'alive'">
      <div v-if="isNeoUi" class="space-y-1 text-center">
        <div class="neo-eyebrow">ROSTER // ACTIVE SURVIVORS</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">当前幸存者名单</h1>
      </div>
      <div v-else class="subtitle">当前幸存者名单</div>
      <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
        <span class="grey">目标房间:</span>
        <select v-model="selectedRoomId" class="max-w-full">
          <option v-for="rm in rooms" :key="rm.id" :value="rm.id">{{ rm.name }} ({{ rm.alivePlayers }}/{{ rm.validPlayers }})</option>
        </select>
        <button type="button" class="dts-classic-btn" @click="loadOverview">刷新人数</button>
      </div>
      <div :class="isNeoUi ? 'neo-card overflow-x-auto' : 'overflow-x-auto'">
        <table class="dts-table w-full">
          <tbody>
            <tr>
              <td class="b1" colspan="6">
                房间 <span class="yellow">{{ selectedRoom?.name || selectedRoomId }}</span> · 当前存活
                <span class="lime mx-1">{{ selectedRoom?.alivePlayers ?? 0 }}</span> 人 / 已激活
                <span class="clan mx-1">{{ selectedRoom?.validPlayers ?? 0 }}</span> 人 / 死亡
                <span class="red mx-1">{{ selectedRoom?.deadPlayers ?? 0 }}</span> 人
              </td>
            </tr>
            <tr>
              <td class="b2" style="width: 60px;">头像</td>
              <td class="b2">参展者昵称</td>
              <td class="b2">所属社团 / 队伍</td>
              <td class="b2">所在状态</td>
              <td class="b2">击杀数</td>
              <td class="b2">简介留言</td>
            </tr>
            <tr>
              <td class="b3 grey py-6" colspan="6">
                幸存者公开情报卡片与排名表框架已就绪，可先前往「进行状况」查看当前存活与战况广播。
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- /winner: 历史优胜者（还原 winner.php 三态：列表 / 角色信息 / 该局状况） -->
    <template v-else-if="mode === 'winner'">
      <div v-if="isNeoUi" class="space-y-1 text-center flex flex-col items-center">
        <img
          src="/assets/ui/banners/trophy_win.png"
          alt=""
          class="w-12 h-12 object-contain drop-shadow-[0_0_12px_rgba(212,175,106,0.35)]"
        />
        <div class="neo-eyebrow">HALL OF FAME // WINNER ARCHIVE</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">历史优胜者与终局档案</h1>
      </div>
      <div v-else class="subtitle">历史优胜者</div>

      <!-- STATE A: 优胜者角色信息 (command = info) -->
      <template v-if="winnerCmd === 'info' && winnerGnum > 0">
        <div v-if="loadingDetail" class="dts-table w-full py-10 text-center yellow text-xs">
          正在读取第 #{{ winnerGnum }} 局优胜者角色资料...
        </div>
        <div v-else-if="detailError" class="dts-table w-full p-6 text-center space-y-3 text-xs">
          <div class="red">{{ detailError }}</div>
          <button type="button" class="dts-classic-btn" @click="openWinnerList">返回优胜列表</button>
        </div>
        <WinnerProfilePanel
          v-else-if="matchDetail"
          :match="matchDetail.match"
          :winners="matchDetail.winners"
          @back="openWinnerList"
          @view-news="openWinnerCmd('news', matchDetail.match.id)"
          @open-player="openPlayerProfile"
        />
      </template>

      <!-- STATE B: 该局进行状况与游戏记录 (command = news) -->
      <template v-else-if="winnerCmd === 'news' && winnerGnum > 0">
        <div :class="isNeoUi ? 'neo-card p-4 space-y-3 text-left' : 'dts-table w-full text-left'">
          <div :class="isNeoUi ? 'space-y-3' : 'b3 p-3.5 text-left space-y-3'">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2">
                <button type="button" class="dts-classic-btn" @click="openWinnerList">&lt;&lt; 返回优胜列表</button>
                <button
                  v-if="matchDetail?.match?.hasWinnerInfo"
                  type="button"
                  class="dts-classic-btn evergreen inline-flex items-center gap-1"
                  @click="openWinnerCmd('info', matchDetail.match.id)"
                >
                  <img v-if="isNeoUi" src="/assets/ui/banners/trophy_win.png" alt="" class="w-4 h-4 object-contain shrink-0" />
                  <span v-else>🥇</span>
                  <span>查看优胜者角色信息</span>
                </button>
              </div>
              <div v-if="matchDetail" class="text-xs grey font-mono">
                局号 #{{ matchDetail.match.id }}
                <span v-if="matchDetail.match.roundNum"> · 第 {{ matchDetail.match.roundNum }} 回</span>
                · {{ matchDetail.match.roomName }} ({{ roomModeChineseLabel(matchDetail.match.mode) }})
              </div>
            </div>

            <div v-if="loadingDetail" class="py-8 text-center yellow text-xs">正在读取该局进行状况归档...</div>
            <div v-else-if="detailError" class="py-6 text-center red text-xs">{{ detailError }}</div>
            <template v-else-if="matchDetail">
              <!-- Match Summary Header -->
              <div
                class="p-2.5 border text-xs leading-relaxed space-y-1"
                :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#0b0e14] border-[#2c3342]'"
              >
                <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
                  <span>结局类型：<b class="yellow">{{ endingModeLabel(matchDetail.match.endingType) }}</b></span>
                  <span v-if="matchDetail.match.winnerName">
                    优胜者：<b class="lime">{{ matchDetail.match.winnerName }}</b>
                  </span>
                  <span>耗时：<b class="font-mono">{{ formatHMSDuration(matchDetail.match.durationSec) }}</b></span>
                  <span>参战人数：<b class="font-mono clan">{{ matchDetail.match.participantCnt }}</b></span>
                  <span>结束时间：<b class="font-mono grey">{{ formatDateTimeReadable(matchDetail.match.endedAt) }}</b></span>
                </div>
                <div v-if="matchDetail.match.winnerMotto" class="text-amber-200">
                  胜利者留言：「{{ matchDetail.match.winnerMotto }}」
                </div>
                <div v-if="matchDetail.match.endingReason" class="linen">
                  {{ matchDetail.match.endingReason }}
                </div>
              </div>

              <!-- Filter + Chronological Order Controls -->
              <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                <div class="flex flex-wrap gap-1.5">
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :class="{ '!border-[#98fb98] !text-[#98fb98] b': archiveNewsFilter === 'news' }"
                    @click="archiveNewsFilter = 'news'"
                  >
                    战况事件 ({{ archiveNewsCounts.news }})
                  </button>
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :class="{ '!border-[#98fb98] !text-[#98fb98] b': archiveNewsFilter === 'all' }"
                    @click="archiveNewsFilter = 'all'"
                  >
                    全部记录 ({{ archiveNewsCounts.all }})
                  </button>
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :class="{ '!border-[#98fb98] !text-[#98fb98] b': archiveNewsFilter === 'chat' }"
                    @click="archiveNewsFilter = 'chat'"
                  >
                    聊天与遗言 ({{ archiveNewsCounts.chat }})
                  </button>
                </div>

                <button
                  type="button"
                  class="dts-classic-btn"
                  @click="archiveReverseOrder = !archiveReverseOrder"
                >
                  {{ archiveReverseOrder ? '排序：最新在前（原版默认）' : '排序：开局正序回放' }}
                </button>
              </div>

              <!-- Legacy Day-grouped HTML-parity list rendered cleanly via Vue -->
              <div
                class="p-3 border max-h-[580px] overflow-y-auto text-xs leading-relaxed"
                :class="isNeoUi ? 'neo-panel-soft' : 'bg-[#090c11] border-[#262c38]'"
              >
                <div v-if="!filteredArchivedNews.length" class="grey py-6 text-center">
                  该局暂无详细战况流水记录（早期版本对局或无事件对局仅保留终局摘要）。
                </div>
                <div v-else class="space-y-3">
                  <div v-for="grp in groupedArchivedNews" :key="grp.dayLabel" class="space-y-1">
                    <div class="evergreen font-bold">{{ grp.dayLabel }}</div>
                    <ul class="list-disc pl-5 space-y-0.5">
                      <li v-for="ev in grp.items" :key="ev.seq">
                        <span class="font-mono text-slate-400">{{ formatNewsTimeHMS(ev.timestamp, ev.elapsedSec) }}，</span>
                        <span v-if="archiveNewsFilter === 'chat' || ev.channel === 'chat_public'" class="grey mr-1">[{{ newsKindBadgeLabel(ev) }}]</span>
                        <span :class="newsKindColorClass(ev)">
                          <template v-if="ev.channel === 'chat_public' && ev.sender">
                            【全员】{{ ev.sender }}：{{ ev.text }}
                          </template>
                          <template v-else-if="ev.channel === 'chat_story' && ev.sender">
                            {{ ev.sender }}：「{{ ev.text }}」
                          </template>
                          <template v-else>
                            {{ ev.text }}
                          </template>
                        </span>
                      </li>
                    </ul>
                  </div>
                </div>
              </div>

              <div class="flex flex-wrap gap-2">
                <button type="button" class="dts-classic-btn" @click="openWinnerList">&lt;&lt; 返回优胜列表</button>
              </div>
            </template>
          </div>
        </div>
      </template>

      <!-- STATE C: 历史优胜者列表 (还原 winnerlist.htm) -->
      <template v-else>
        <div :class="isNeoUi ? 'neo-card p-3 md:p-4 space-y-3' : 'space-y-3'">
          <div v-if="isNeoUi" class="neo-section-hdr">
            <div class="flex items-center gap-2">
              <img src="/assets/ui/icons/lobby_archive.svg" alt="" class="w-4 h-4 shrink-0" />
              <span class="text-sm font-bold text-slate-100">历届生存游戏优胜档案（共 {{ archiveTotal }} 局）</span>
            </div>
            <button type="button" class="dts-classic-btn font-normal text-xs" @click="loadWinnersPage(archiveOffset)">
              ↻ 刷新记录
            </button>
          </div>
          <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs" :class="{ 'neo-compact-table': isNeoUi }">
            <thead>
              <tr v-if="!isNeoUi">
                <td class="b1" colspan="11">
                  <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                    <span>历届生存游戏优胜档案（共 {{ archiveTotal }} 局）</span>
                    <button type="button" class="dts-classic-btn font-normal" @click="loadWinnersPage(archiveOffset)">
                      刷新记录
                    </button>
                  </div>
                </td>
              </tr>
              <tr>
                <td class="b1 whitespace-nowrap">回</td>
                <td class="b1 whitespace-nowrap">胜利方式</td>
                <td class="b1 whitespace-nowrap">头衔</td>
                <td class="b1 whitespace-nowrap">优胜者名</td>
                <td class="b1 whitespace-nowrap">头像</td>
                <td class="b1 whitespace-nowrap">游戏结束时间</td>
                <td class="b1 min-w-[100px]">胜利者留言</td>
                <td class="b1 min-w-[84px]">使用武器</td>
                <td class="b1 whitespace-nowrap">最高伤害</td>
                <td class="b1 whitespace-nowrap">杀人最多</td>
                <td class="b1 whitespace-nowrap">查看信息</td>
              </tr>
            </thead>
            <tbody>
              <tr v-if="loadingWinners">
                <td class="b3 py-6 yellow" colspan="11">正在加载历史优胜列表...</td>
              </tr>
              <tr v-else-if="!archiveMatches.length">
                <td class="b3 grey py-6" colspan="11">
                  暂无历史终局结算记录（当房间分出胜负或达到 3 禁强制结束时将自动存档）。
                </td>
              </tr>
              <tr v-for="m in archiveMatches" :key="m.id">
                <td class="b2 font-mono whitespace-nowrap" :title="`局号 #${m.id} · ${m.roomName}`">
                  <div>#{{ m.id }}</div>
                  <div class="text-[10px] grey font-normal">{{ roomModeChineseLabel(m.mode) }}</div>
                </td>
                <td class="b3 yellow whitespace-nowrap">
                  <div>{{ endingModeLabel(m.endingType) }}</div>
                  <div class="text-[10px] grey truncate max-w-[110px]" :title="m.roomName">{{ m.roomName }}</div>
                </td>
                <td class="b3 whitespace-nowrap">
                  <span v-if="m.winnerTitle" :class="titleRarityCssClass(m.winnerTitleCss)">{{ m.winnerTitle }}</span>
                  <span v-else class="grey">-</span>
                </td>
                <td class="b3 whitespace-nowrap">
                  <template v-if="m.winnerNames?.length">
                    <div v-for="wname in m.winnerNames" :key="wname">
                      <button
                        type="button"
                        class="evergreen underline hover:text-[#cceafa] cursor-pointer"
                        @click="openPlayerProfile(wname)"
                      >{{ wname }}</button>
                    </div>
                  </template>
                  <template v-else-if="m.winnerName">
                    <button
                      type="button"
                      class="evergreen underline hover:text-[#cceafa] cursor-pointer"
                      @click="openPlayerProfile(m.winnerName)"
                    >{{ m.winnerName }}</button>
                  </template>
                  <span v-else class="grey">无</span>
                </td>
                <td class="b3 text-center">
                  <img
                    v-if="m.winnerAvatar"
                    :src="`/img/${m.winnerAvatar}`"
                    :alt="m.winnerName || 'winner'"
                    class="w-[64px] min-w-[64px] h-[38px] object-cover mx-auto border border-[#495264] bg-[#090c11]"
                  />
                  <span v-else class="grey">-</span>
                </td>
                <td class="b3 font-mono text-[11px] whitespace-nowrap">
                  {{ formatDateTimeReadable(m.endedAt || m.startedAt) }}
                </td>
                <td class="b3 text-left max-w-[220px]">
                  <span v-if="m.winnerMotto" class="text-slate-100 break-words">{{ m.winnerMotto }}</span>
                  <span v-else class="grey">无</span>
                </td>
                <td class="b3">
                  <span v-if="m.winnerWeapon" class="text-amber-200">{{ m.winnerWeapon }}</span>
                  <span v-else class="grey">无</span>
                </td>
                <td class="b3 whitespace-nowrap">
                  <template v-if="m.highPlayer">
                    <button
                      type="button"
                      class="text-slate-100 underline hover:text-[#98fb98] cursor-pointer"
                      @click="openPlayerProfile(m.highPlayer)"
                    >{{ m.highPlayer }}</button>
                    <div class="text-[10px] grey font-mono">({{ m.highDamage }})</div>
                  </template>
                  <span v-else class="grey">无</span>
                </td>
                <td class="b3 whitespace-nowrap">
                  <template v-if="m.highKillPlayer">
                    <button
                      type="button"
                      class="text-slate-100 underline hover:text-[#98fb98] cursor-pointer"
                      @click="openPlayerProfile(m.highKillPlayer)"
                    >{{ m.highKillPlayer }}</button>
                    <div class="text-[10px] grey font-mono">({{ m.highKills }})</div>
                  </template>
                  <span v-else class="grey">无</span>
                </td>
                <td class="b3 whitespace-nowrap">
                  <div class="flex flex-col sm:flex-row items-center justify-center gap-1">
                    <button
                      type="button"
                      class="dts-classic-btn"
                      :disabled="!canShowWinnerInfo(m)"
                      :title="canShowWinnerInfo(m) ? '查看优胜者终局角色资料与装备' : '本局无优胜者角色快照'"
                      @click="openWinnerCmd('info', m.id)"
                    >
                      🥇 角色信息
                    </button>
                    <button
                      type="button"
                      class="dts-classic-btn"
                      :disabled="!canShowMatchNews(m)"
                      :title="canShowMatchNews(m) ? '查看该局保存的进行状况与游戏记录' : '该局暂无详细战况存档'"
                      @click="openWinnerCmd('news', m.id)"
                    >
                      📼 该局状况
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          </div>

          <!-- Legacy-style Winner Pagination Strip -->
          <div v-if="archiveTotal > archiveLimit" class="flex flex-wrap items-center justify-center gap-1.5 text-xs pt-1">
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="archiveOffset <= 0"
              @click="loadWinnersPage(0)"
            >
              最近 {{ archiveLimit }} 回
            </button>
            <button
              v-for="pg in winnerPageButtons"
              :key="pg.offset"
              type="button"
              class="dts-classic-btn"
              :class="{ '!border-[#98fb98] !text-[#98fb98] b': archiveOffset === pg.offset }"
              @click="loadWinnersPage(pg.offset)"
            >
              第 {{ pg.label }} 条
            </button>
          </div>
        </div>
      </template>
    </template>

    <!-- /rank: 排行榜 -->
    <template v-else-if="mode === 'rank'">
      <div v-if="isNeoUi" class="space-y-1 text-center">
        <div class="neo-eyebrow">LEADERBOARD // RANKINGS</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">全服参展者排行榜</h1>
      </div>
      <div v-else class="subtitle">全服参展者排行榜</div>
      <div class="flex flex-wrap justify-center gap-2">
        <button
          v-for="tab in rankTabs"
          :key="tab"
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': rankTab === tab }"
          @click="rankTab = tab"
        >
          {{ tab }}
        </button>
      </div>
      <div :class="isNeoUi ? 'neo-card overflow-x-auto' : 'overflow-x-auto'">
        <table class="dts-table w-full">
          <tbody>
            <tr>
              <td class="b1" colspan="6">{{ rankTab }} · 榜单架构预留</td>
            </tr>
            <tr>
              <td class="b2" style="width: 65px;">名次</td>
              <td class="b2">参展者</td>
              <td class="b2">常用社团</td>
              <td class="b2">胜率 / 胜场</td>
              <td class="b2">总击杀</td>
              <td class="b2">最高单局伤害</td>
            </tr>
            <tr>
              <td class="b3 grey py-6" colspan="6">排行榜视图框架已就绪，后续版本将接入战绩统计榜单。</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- /messages: 站内信 -->
    <template v-else-if="mode === 'messages'">
      <div v-if="isNeoUi" class="space-y-1 text-center">
        <div class="neo-eyebrow">COMMS // MAILBOX</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">站内信箱 · 系统邮件与私信</h1>
      </div>
      <div v-else class="subtitle">站内信箱 · 系统邮件与私信</div>
      <div class="flex flex-wrap justify-center gap-2 mb-3">
        <button
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': mailTab === 'inbox' }"
          @click="mailTab = 'inbox'"
        >收件箱 (0)</button>
        <button
          type="button"
          class="dts-classic-btn"
          :class="{ '!border-[#98fb98] !text-[#98fb98]': mailTab === 'compose' }"
          @click="mailTab = 'compose'"
        >撰写新信件</button>
      </div>

      <div v-if="mailTab === 'inbox'" class="message_line">
        <div class="message_box">
          <div class="flex justify-between items-center font-bold">
            <span class="yellow">系统欢迎信</span>
            <span class="grey text-[11px]">系统</span>
          </div>
          <hr class="message_hr" />
          <div class="text-xs leading-relaxed">
            欢迎使用 ACFUN大逃杀2D 站内信模块。当前为框架占位，后续将对接用户私信与结算奖励附件领取功能。
          </div>
        </div>
      </div>

      <div v-else class="overflow-x-auto max-w-[600px] mx-auto">
        <table class="dts-table w-full">
          <tbody>
            <tr><td class="b1" colspan="2">发送站内信（框架预留）</td></tr>
            <tr>
              <td class="b2" style="width: 110px;">收件人用户名</td>
              <td class="b3 text-left"><input type="text" class="w-full sm:w-56" placeholder="target_user" disabled /></td>
            </tr>
            <tr>
              <td class="b2">信件标题</td>
              <td class="b3 text-left"><input type="text" class="w-full sm:w-80" placeholder="标题" disabled /></td>
            </tr>
            <tr>
              <td class="b2">信件正文</td>
              <td class="b3 text-left"><textarea rows="4" class="w-full" placeholder="正文内容..." disabled></textarea></td>
            </tr>
            <tr>
              <td class="b3" colspan="2"><button type="button" class="dts-classic-btn" disabled>发送信件（敬请期待）</button></td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import ChessboardMap from '../components/ChessboardMap.vue';
import WinnerProfilePanel from '../components/WinnerProfilePanel.vue';
import {
  apiLobbyOverview,
  apiMatchDetail,
  apiMatchesArchive,
  apiRoomMaps,
  apiRoomNews,
} from '../game/api';
import {
  endingModeLabel,
  formatDateTimeReadable,
  formatHMSDuration,
  formatNewsTimeHMS,
  groupNewsEventsByDay,
  newsKindBadgeLabel,
  newsKindColorClass,
  roomModeChineseLabel,
  titleRarityCssClass,
} from '../game/archiveMeta';
import type {
  MapListEntry,
  MatchArchiveSummary,
  MatchDetailResponse,
  MatchNewsEntry,
  RoomNewsSnapshot,
  RoomSummary,
} from '../game/types';
import { isNeoUi } from '../game/uiTheme';
import { navigateTo, routeSearch, type AppRoutePath } from '../router';

const props = defineProps<{
  mode: 'map' | 'news' | 'alive' | 'winner' | 'rank' | 'messages';
}>();

const rooms = ref<RoomSummary[]>([]);
const selectedRoomId = ref('room-1');
const roomMaps = ref<MapListEntry[]>([]);
const loadingMaps = ref(false);

// --- /news (Off-field Progress Spy) ---
const newsQueryMode = ref<'last' | 'all' | 'chat'>('last');
const newsKindFilter = ref<string>('all');
const autoRefreshNews = ref<boolean>(true);
const newsData = ref<RoomNewsSnapshot | null>(null);
const loadingNews = ref(false);
const newsError = ref('');
const nowClockMs = ref(Date.now());
let newsPollTimer: number | null = null;
let clockTimer: number | null = null;

const newsTabs = [
  { key: 'all', label: '全部分类' },
  { key: 'area', label: '禁区推进' },
  { key: 'kill', label: '击杀/阵亡' },
  { key: 'item', label: '道具/事件' },
  { key: 'entry', label: '入场/组队' },
];

// --- /winner (History Archive) ---
const archiveMatches = ref<MatchArchiveSummary[]>([]);
const archiveTotal = ref(0);
const archiveLimit = 15;
const archiveOffset = ref(0);
const loadingWinners = ref(false);
const matchDetail = ref<MatchDetailResponse | null>(null);
const loadingDetail = ref(false);
const detailError = ref('');
const archiveNewsFilter = ref<'news' | 'all' | 'chat'>('news');
const archiveReverseOrder = ref(true);

const rankTabs = ['综合积分榜', '历史胜率榜', '击杀狂人榜', '最高伤害榜'];
const rankTab = ref(rankTabs[0]);
const mailTab = ref<'inbox' | 'compose'>('inbox');

const selectedRoom = computed(() => rooms.value.find((r) => r.id === selectedRoomId.value) ?? rooms.value[0] ?? null);

const nowClockLabel = computed(() => {
  const d = new Date(nowClockMs.value);
  return `${d.getMonth() + 1}月${d.getDate()}日 ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`;
});

const winnerSearchParams = computed(() => {
  const p = new URLSearchParams(routeSearch.value || '');
  const cmdRaw = (p.get('cmd') || '').trim();
  const cmd = cmdRaw === 'info' || cmdRaw === 'news' ? cmdRaw : 'list';
  const gnum = Number(p.get('gnum') || '0') || 0;
  return { cmd, gnum };
});

const winnerCmd = computed(() => winnerSearchParams.value.cmd);
const winnerGnum = computed(() => winnerSearchParams.value.gnum);

const filteredLiveNews = computed<MatchNewsEntry[]>(() => {
  const evs = newsData.value?.events ?? [];
  if (newsQueryMode.value === 'chat' || newsKindFilter.value === 'all') {
    return evs;
  }
  return evs.filter((e) => {
    if (newsKindFilter.value === 'entry') return e.kind === 'entry' || e.kind === 'team';
    if (newsKindFilter.value === 'item') return e.kind === 'item' || e.kind === 'story' || e.kind === 'notice';
    if (newsKindFilter.value === 'kill') return e.kind === 'kill' || e.kind === 'combat' || e.kind === 'ending';
    return e.kind === newsKindFilter.value;
  });
});

const groupedLiveNews = computed(() => groupNewsEventsByDay(filteredLiveNews.value));

function isNewsArchChannel(ch: string): boolean {
  return ch === 'broadcast' || ch === 'entry' || ch === 'system';
}

function isChatArchChannel(ch: string): boolean {
  return ch === 'chat_public' || ch === 'chat_lastword' || ch === 'chat_story' || ch === 'chat_system' || ch === 'chat_notice';
}

const deduplicatedAllArchiveNews = computed<MatchNewsEntry[]>(() => {
  const raw = matchDetail.value?.news ?? [];
  const out: MatchNewsEntry[] = [];
  for (const ev of raw) {
    // Avoid double-printing identical broadcast + chat_system echo emitted in the same second.
    if (
      ev.channel === 'chat_system' &&
      out.length > 0 &&
      out[out.length - 1].channel === 'broadcast' &&
      out[out.length - 1].text === ev.text &&
      Math.abs((out[out.length - 1].timestamp || 0) - (ev.timestamp || 0)) <= 1
    ) {
      continue;
    }
    out.push(ev);
  }
  return out;
});

const archiveNewsCounts = computed(() => {
  const raw = matchDetail.value?.news ?? [];
  return {
    news: raw.filter((e) => isNewsArchChannel(e.channel)).length,
    all: deduplicatedAllArchiveNews.value.length,
    chat: raw.filter((e) => isChatArchChannel(e.channel)).length,
  };
});

const filteredArchivedNews = computed<MatchNewsEntry[]>(() => {
  const raw = matchDetail.value?.news ?? [];
  let list: MatchNewsEntry[];
  if (archiveNewsFilter.value === 'news') {
    list = raw.filter((e) => isNewsArchChannel(e.channel));
  } else if (archiveNewsFilter.value === 'chat') {
    list = raw.filter((e) => isChatArchChannel(e.channel));
  } else {
    list = deduplicatedAllArchiveNews.value;
  }
  return archiveReverseOrder.value ? [...list].reverse() : list;
});

const groupedArchivedNews = computed(() => groupNewsEventsByDay(filteredArchivedNews.value));

const winnerPageButtons = computed(() => {
  const total = archiveTotal.value;
  const pages = Math.ceil(total / archiveLimit);
  const out: Array<{ offset: number; label: string }> = [];
  for (let i = 0; i < Math.min(pages, 12); i++) {
    const off = i * archiveLimit;
    const from = off + 1;
    const to = Math.min(total, off + archiveLimit);
    out.push({ offset: off, label: `${from}~${to}` });
  }
  return out;
});

function go(path: AppRoutePath): void {
  navigateTo(path);
}

function openPlayerProfile(username: string): void {
  const clean = username.trim();
  if (!clean) return;
  navigateTo('/profile', { u: clean });
}

function canShowWinnerInfo(m: MatchArchiveSummary): boolean {
  return m.hasWinnerInfo && m.winMode !== 1 && m.winMode !== 4 && m.winMode !== 6;
}

function canShowMatchNews(m: MatchArchiveSummary): boolean {
  return m.winMode !== 4 && (m.hasNewsLog || m.winMode !== 0);
}

function openWinnerList(): void {
  navigateTo('/winner');
}

function openWinnerCmd(cmd: 'info' | 'news', gnum: number): void {
  navigateTo('/winner', { cmd, gnum });
}

async function loadRoomMaps(): Promise<void> {
  if (props.mode !== 'map' || !selectedRoomId.value) return;
  loadingMaps.value = true;
  try {
    const res = await apiRoomMaps(selectedRoomId.value);
    roomMaps.value = res.maps ?? [];
  } catch {
    roomMaps.value = [];
  } finally {
    loadingMaps.value = false;
  }
}

async function loadRoomNews(): Promise<void> {
  if (props.mode !== 'news' || !selectedRoomId.value) return;
  loadingNews.value = true;
  newsError.value = '';
  try {
    newsData.value = await apiRoomNews(selectedRoomId.value, newsQueryMode.value);
  } catch (e: any) {
    newsError.value = e?.message || '读取进行状况失败';
  } finally {
    loadingNews.value = false;
  }
}

function setNewsMode(nextMode: 'last' | 'all' | 'chat'): void {
  newsQueryMode.value = nextMode;
  void loadRoomNews();
}

async function loadWinnersPage(offset = 0): Promise<void> {
  loadingWinners.value = true;
  try {
    const res = await apiMatchesArchive(archiveLimit, offset);
    archiveMatches.value = res.matches ?? [];
    archiveTotal.value = res.total ?? 0;
    archiveOffset.value = res.offset ?? offset;
  } catch {
    archiveMatches.value = [];
  } finally {
    loadingWinners.value = false;
  }
}

async function loadMatchDetailById(id: number): Promise<void> {
  if (!id || id <= 0) {
    matchDetail.value = null;
    return;
  }
  loadingDetail.value = true;
  detailError.value = '';
  try {
    matchDetail.value = await apiMatchDetail(id);
  } catch (e: any) {
    detailError.value = e?.message || '读取历史对局详情失败';
    matchDetail.value = null;
  } finally {
    loadingDetail.value = false;
  }
}

async function loadOverview(): Promise<void> {
  try {
    const ov = await apiLobbyOverview();
    rooms.value = ov.rooms ?? [];
    const params = new URLSearchParams(routeSearch.value || '');
    const roomParam = params.get('room');
    if (roomParam && rooms.value.some((r) => r.id === roomParam)) {
      selectedRoomId.value = roomParam;
    } else if (rooms.value.length && !rooms.value.some((r) => r.id === selectedRoomId.value)) {
      selectedRoomId.value = rooms.value[0].id;
    }
    if (props.mode === 'map') {
      await loadRoomMaps();
    } else if (props.mode === 'news') {
      await loadRoomNews();
    }
  } catch {
    // ignore transient error
  }
}

function syncWinnerView(): void {
  if (props.mode !== 'winner') return;
  if ((winnerCmd.value === 'info' || winnerCmd.value === 'news') && winnerGnum.value > 0) {
    void loadMatchDetailById(winnerGnum.value);
  } else {
    matchDetail.value = null;
    void loadWinnersPage(archiveOffset.value);
  }
}

watch(selectedRoomId, () => {
  if (props.mode === 'map') void loadRoomMaps();
  if (props.mode === 'news') void loadRoomNews();
});

watch(() => props.mode, (next) => {
  if (next === 'map') void loadOverview();
  else if (next === 'news') void loadOverview();
  else if (next === 'winner') syncWinnerView();
  else void loadOverview();
});

watch([winnerCmd, winnerGnum], () => {
  if (props.mode === 'winner') {
    syncWinnerView();
  }
});

onMounted(() => {
  clockTimer = window.setInterval(() => {
    nowClockMs.value = Date.now();
  }, 1000);

  newsPollTimer = window.setInterval(() => {
    if (props.mode === 'news' && autoRefreshNews.value) {
      void loadRoomNews();
    }
  }, 5000);

  if (props.mode === 'winner') {
    syncWinnerView();
  } else {
    void loadOverview();
  }
});

onBeforeUnmount(() => {
  if (newsPollTimer !== null) {
    window.clearInterval(newsPollTimer);
    newsPollTimer = null;
  }
  if (clockTimer !== null) {
    window.clearInterval(clockTimer);
    clockTimer = null;
  }
});
</script>
