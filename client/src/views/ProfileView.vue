<template>
  <div class="mx-auto max-w-[990px] space-y-4 pb-6">
    <!-- Top Subtle Player Lookup Strip -->
    <div
      class="flex flex-wrap items-center justify-between gap-2 px-1"
      :class="isNeoUi ? 'neo-card px-4 py-2.5' : ''"
    >
      <div class="text-xs grey">
        ACFUN大逃杀 2D ·
        <span class="evergreen b">{{ mode === 'edit' ? '编辑账户资料' : '玩家资料与成就' }}</span>
      </div>
      <form class="flex flex-wrap items-center gap-1.5 text-xs" @submit.prevent="searchPlayerProfile">
        <span class="grey">查询玩家资料：</span>
        <input
          v-model="searchUsername"
          type="text"
          maxlength="24"
          placeholder="输入用户名..."
          class="w-36 sm:w-40"
        />
        <button type="submit" class="b_button">查询</button>
        <button
          v-if="viewingOther"
          type="button"
          class="b_button evergreen"
          @click="backToMyProfile"
        >
          返回我的资料
        </button>
      </form>
    </div>

    <div v-if="loadingProfile" class="b3 border border-[#333] py-8 text-center text-xs grey">
      正在读取玩家档案与成就图鉴...
    </div>

    <div v-else-if="loadError" class="b3 border border-rose-700/60 py-6 text-center space-y-3 text-xs">
      <div class="red">{{ loadError }}</div>
      <div class="flex justify-center gap-2">
        <button v-if="viewingOther" type="button" class="b_button" @click="backToMyProfile">返回</button>
        <button v-if="!user" type="button" class="b_button" @click="go('/')">前往登录</button>
      </div>
    </div>

    <!-- Unauthenticated Prompt + Client Interface Switch -->
    <template v-else-if="!profile">
      <table class="dts-table w-full max-w-[560px] mx-auto">
        <tbody>
          <tr><td class="b1">未登录通行证</td></tr>
          <tr>
            <td class="b3 py-6 space-y-3">
              <div class="grey">请先在首页登录或注册账号查看个人档案，或在右上方输入玩家用户名公开查询。</div>
              <div class="flex justify-center gap-2">
                <button type="button" class="b_button" @click="go('/')">返回登录</button>
                <button type="button" class="b_button evergreen" @click="go('/register')">注册账号</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <table class="dts-table w-full max-w-[560px] mx-auto">
        <tbody>
          <tr><td class="b1">界面风格设置（本地偏好）</td></tr>
          <tr>
            <td class="b3 py-3 text-center space-x-3">
              <label class="inline-flex items-center gap-1 cursor-pointer">
                <input type="radio" :checked="uiTheme === 'classic'" @change="setUiTheme('classic')" />
                <span :class="{ 'evergreen b': uiTheme === 'classic' }">经典旧版界面（默认）</span>
              </label>
              <label class="inline-flex items-center gap-1 cursor-pointer">
                <input type="radio" :checked="uiTheme === 'neo'" @change="setUiTheme('neo')" />
                <span :class="{ 'text-[#5eead4] b': uiTheme === 'neo' }">新版战术终端 (Neo)</span>
              </label>
            </td>
          </tr>
        </tbody>
      </table>
    </template>

    <!-- ================================================================ -->
    <!-- MODE 2: EDIT ACCOUNT PROFILE (Legacy user.htm / userbasicdata)    -->
    <!-- ================================================================ -->
    <template v-else-if="mode === 'edit' && profile.isSelf">
      <div class="flex items-center justify-center gap-4">
        <div class="subtitle !my-1">编辑我的账户资料</div>
        <button type="button" class="b_button evergreen" @click="mode = 'profile'">
          返回玩家资料页面
        </button>
      </div>

      <form class="space-y-3" @submit.prevent="saveProfile">
        <div :class="isNeoUi ? 'neo-card p-3 overflow-x-auto' : 'overflow-x-auto'">
          <table class="dts-table w-full min-w-[640px]">
          <tbody>
            <tr>
              <td class="b1 w-1/2">基本资料</td>
              <td class="b1 w-1/2">高级资料</td>
            </tr>
            <tr>
              <!-- Left Column: userbasicdata.htm + 积分切糕兑换 -->
              <td class="b3 p-3 align-top text-left">
                <table class="dts-table w-full text-xs">
                  <tbody>
                    <tr>
                      <td class="b2 w-28">用户名</td>
                      <td class="b3 font-mono text-white">
                        {{ profile.user.username }}
                        <span class="grey ml-1">(#{{ profile.user.id }})</span>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">显示昵称</td>
                      <td class="b3">
                        <input v-model="displayName" type="text" maxlength="20" class="w-full sm:w-48" />
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">原密码</td>
                      <td class="b3">
                        <input
                          v-model="oldPassword"
                          type="password"
                          maxlength="72"
                          autocomplete="current-password"
                          placeholder="不修改密码请留空"
                          class="w-full sm:w-48"
                        />
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">新密码</td>
                      <td class="b3">
                        <input
                          v-model="newPassword"
                          type="password"
                          maxlength="72"
                          autocomplete="new-password"
                          class="w-full sm:w-48"
                        />
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">重复新密码</td>
                      <td class="b3">
                        <input
                          v-model="confirmPassword"
                          type="password"
                          maxlength="72"
                          autocomplete="new-password"
                          class="w-full sm:w-48"
                        />
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">当前积分 / 切糕</td>
                      <td class="b3">
                        积分：<span class="yellow b font-mono">{{ profile.user.credits ?? 0 }}</span>
                        <span class="mx-2 grey">|</span>
                        切糕：<span class="gold b font-mono">{{ profile.user.credits2 ?? 0 }}</span>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">积分 → 切糕</td>
                      <td class="b3 space-y-1">
                        <div class="flex items-center gap-1.5">
                          <input
                            v-model.number="exchg12Amount"
                            type="number"
                            min="100"
                            step="100"
                            class="w-24 font-mono"
                          />
                          <button
                            type="button"
                            class="b_button"
                            :disabled="exchangeBusy"
                            @click="doExchange('credits_to_qiegao')"
                          >
                            兑换切糕
                          </button>
                        </div>
                        <div class="text-[11px] grey">
                          100 积分 = 1 切糕（须为 100 整数倍，单次不超过当前积分的 20%，即最多 {{ maxExchg12 }}）
                        </div>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">切糕 → 积分</td>
                      <td class="b3 space-y-1">
                        <div class="flex items-center gap-1.5">
                          <input
                            v-model.number="exchg21Amount"
                            type="number"
                            min="1"
                            step="1"
                            class="w-24 font-mono"
                          />
                          <button
                            type="button"
                            class="b_button"
                            :disabled="exchangeBusy"
                            @click="doExchange('qiegao_to_credits')"
                          >
                            兑换积分
                          </button>
                        </div>
                        <div class="text-[11px] grey">
                          1 切糕 = 75 积分；重复获得已有头衔将自动转化为 {{ profile.title2qiegao ?? 50 }} 切糕
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>

                <div v-if="exchangeMsg" class="mt-2 lime text-xs text-center">{{ exchangeMsg }}</div>
                <div v-if="exchangeErr" class="mt-2 red text-xs text-center">{{ exchangeErr }}</div>
              </td>

              <!-- Right Column: useradvdata.htm + usergdicon.htm + userwords.htm -->
              <td class="b3 p-3 align-top text-left space-y-3">
                <table class="dts-table w-full text-xs">
                  <tbody>
                    <tr>
                      <td class="b2 w-24">性别</td>
                      <td class="b3">
                        <label class="inline-flex items-center gap-1 mr-4 cursor-pointer">
                          <input v-model="gender" type="radio" value="m" @change="onGenderChange" />
                          <span>男性 (m)</span>
                        </label>
                        <label class="inline-flex items-center gap-1 cursor-pointer">
                          <input v-model="gender" type="radio" value="f" @change="onGenderChange" />
                          <span>女性 (f)</span>
                        </label>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">头像选择</td>
                      <td class="b3">
                        <div class="flex flex-wrap items-center gap-3">
                          <div>
                            <select v-model.number="avatarIdx" class="w-24" @change="onAvatarIdxChange">
                              <option v-for="idx in 16" :key="idx - 1" :value="idx - 1">
                                {{ idx - 1 === 0 ? '0 (默认)' : `头像 #${idx - 1}` }}
                              </option>
                            </select>
                            <div class="text-[11px] grey mt-1">（0为默认/随机）</div>
                          </div>
                          <div class="iconImg">
                            <img :src="`/img/${avatar}`" :alt="avatar" />
                          </div>
                        </div>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">当前界面</td>
                      <td class="b3">
                        <label class="inline-flex items-center gap-1 mr-4 cursor-pointer">
                          <input type="radio" :checked="uiTheme === 'classic'" @change="setUiTheme('classic')" />
                          <span :class="{ 'evergreen b': uiTheme === 'classic' }">经典界面</span>
                        </label>
                        <label class="inline-flex items-center gap-1 cursor-pointer">
                          <input type="radio" :checked="uiTheme === 'neo'" @change="setUiTheme('neo')" />
                          <span :class="{ 'text-[#5eead4] b': uiTheme === 'neo' }">新版战术终端 (Neo)</span>
                        </label>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">内定头衔</td>
                      <td class="b3 space-y-2">
                        <select v-model.number="activeTitleId" class="w-full sm:w-56">
                          <option v-for="t in unlockedTitleSpecs" :key="t.id" :value="t.id">
                            {{ t.name }}
                          </option>
                        </select>
                        <div id="nickcmt" class="p-2 border border-[#3a3f4b] bg-[#14171c] text-xs space-y-1">
                          <div>
                            头衔预览：
                            <img
                              v-if="selectedTitleSpec?.img"
                              :src="selectedTitleSpec.img"
                              :alt="selectedTitleSpec.name"
                              class="inline-block align-middle max-h-6"
                            />
                            <span v-else :class="titleCssClass(selectedTitleSpec)">
                              {{ selectedTitleSpec?.name || '参展者' }}
                            </span>
                          </div>
                          <div class="linen whitespace-pre-line leading-relaxed">
                            {{
                              selectedTitleSpec?.tooltip ||
                              '暂无头衔附加说明。'
                            }}
                          </div>
                        </div>
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">口头禅</td>
                      <td class="b3">
                        <input
                          v-model="motto"
                          type="text"
                          maxlength="60"
                          placeholder="入场及档案展示（60字以内）"
                          class="w-full"
                        />
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">杀人宣言</td>
                      <td class="b3">
                        <input
                          v-model="killMsg"
                          type="text"
                          maxlength="60"
                          placeholder="击杀对手时播报（60字以内）"
                          class="w-full"
                        />
                      </td>
                    </tr>
                    <tr>
                      <td class="b2">遗言</td>
                      <td class="b3">
                        <input
                          v-model="lastWord"
                          type="text"
                          maxlength="60"
                          placeholder="阵亡时自动在遗言与聊天频道播报（60字以内）"
                          class="w-full"
                        />
                      </td>
                    </tr>
                  </tbody>
                </table>
              </td>
            </tr>
          </tbody>
        </table>
        </div>

        <div class="text-center space-x-3 pt-1">
          <button type="submit" class="b_button px-5 py-1" :disabled="busy">
            {{ busy ? '提交中...' : '提交' }}
          </button>
          <button type="button" class="b_button px-5 py-1" :disabled="busy" @click="resetEditForm">
            重置
          </button>
        </div>

        <div v-if="msg" class="lime text-xs text-center">{{ msg }}</div>
        <div v-if="err" class="red text-xs text-center">{{ err }}</div>
      </form>
    </template>

    <!-- ================================================================ -->
    <!-- MODE 1: MAIN PROFILE & ACHIEVEMENTS (Legacy user_profile.htm)     -->
    <!-- ================================================================ -->
    <template v-else>
      <div v-if="isNeoUi" class="space-y-1 text-center">
        <div class="neo-eyebrow">PROFILE // OPERATIVE RECORD</div>
        <h1 class="text-xl font-bold tracking-tight text-slate-100">玩家档案 · {{ profile.user.displayName }}</h1>
      </div>
      <div v-else class="subtitle !my-1">玩家档案 · {{ profile.user.displayName }}</div>

      <!-- Legacy user_profile.htm Centered Top Summary Row -->
      <div
        class="flex flex-wrap items-center justify-center gap-6 py-2"
        :class="isNeoUi ? 'neo-card px-4 py-4' : ''"
      >
        <!-- Left: user_profile_basicdata.htm table -->
        <div class="overflow-x-auto max-w-full">
          <table class="dts-table text-xs" style="width: 310px;">
            <tbody>
              <tr>
                <td class="b2" style="width: 85px;">用户名</td>
                <td class="b3 text-left" style="width: 225px;">
                  <b class="text-white">{{ profile.user.displayName }}</b>
                  <span class="grey font-mono text-[11px] ml-1">(@{{ profile.user.username }})</span>
                </td>
              </tr>
              <tr>
                <td class="b2">头衔</td>
                <td class="b3 text-left">
                  <span class="dts-title-wrap" tabindex="0">
                    <img
                      v-if="profile.activeTitle?.img"
                      :src="profile.activeTitle.img"
                      :alt="profile.activeTitle.name"
                      class="max-h-5 inline-block align-middle"
                    />
                    <span v-else :class="titleCssClass(profile.activeTitle)">
                      {{ profile.activeTitle?.name || '参展者' }}
                    </span>
                    <span v-if="formatTitleTooltip(profile.activeTitle)" class="dts-title-popover">
                      {{ formatTitleTooltip(profile.activeTitle) }}
                    </span>
                  </span>
                </td>
              </tr>
              <tr>
                <td class="b2">参战数</td>
                <td class="b3 text-left font-mono">{{ profile.stats.totalMatches }}</td>
              </tr>
              <tr>
                <td class="b2">获胜数</td>
                <td class="b3 text-left font-mono evergreen">{{ profile.stats.wins }}</td>
              </tr>
              <tr>
                <td class="b2">胜率</td>
                <td class="b3 text-left font-mono">{{ profile.stats.winRate.toFixed(1) }}%</td>
              </tr>
              <tr>
                <td class="b2">积分</td>
                <td class="b3 text-left font-mono yellow b">{{ profile.user.credits ?? 0 }}</td>
              </tr>
              <tr>
                <td class="b2">切糕</td>
                <td class="b3 text-left font-mono gold b">{{ profile.user.credits2 ?? 0 }}</td>
              </tr>
              <tr>
                <td class="b2">界面风格</td>
                <td class="b3 text-left space-x-2">
                  <label class="inline-flex items-center gap-1 cursor-pointer">
                    <input type="radio" :checked="uiTheme === 'classic'" @change="setUiTheme('classic')" />
                    <span :class="{ 'evergreen b': uiTheme === 'classic' }">经典</span>
                  </label>
                  <label class="inline-flex items-center gap-1 cursor-pointer">
                    <input type="radio" :checked="uiTheme === 'neo'" @change="setUiTheme('neo')" />
                    <span :class="{ 'text-[#5eead4] b': uiTheme === 'neo' }">✦ 新版 Neo</span>
                  </label>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Right: Legacy Avatar Frame (140x80) + Stacked Mode Buttons -->
        <div class="flex flex-col items-center gap-2 min-w-[210px]">
          <div class="iconImg">
            <img :src="`/img/${profile.user.avatar}`" :alt="profile.user.displayName" />
          </div>
          <div class="text-[11px] grey">
            {{ profile.user.gender === 'm' ? '男性' : '女性' }}
            <span v-if="profile.user.motto" class="linen ml-1">· “{{ profile.user.motto }}”</span>
          </div>
          <div class="flex flex-col items-center gap-1.5 w-full mt-1">
            <button
              v-if="profile.isSelf"
              type="button"
              class="b_button w-[176px]"
              @click="openEditMode"
            >
              编辑我的账户资料
            </button>
            <button
              v-if="lowerView !== 'achievements'"
              type="button"
              class="b_button w-[176px] evergreen"
              @click="lowerView = 'achievements'"
            >
              查看成就完成情况
            </button>
            <button
              v-else
              type="button"
              class="b_button w-[176px]"
              @click="lowerView = 'career'"
            >
              查看累计游戏记录
            </button>
            <div class="flex items-center gap-1.5">
              <button
                type="button"
                class="b_button"
                :class="{ '!border-[#98fb98] !text-[#98fb98]': lowerView === 'titles' }"
                @click="lowerView = lowerView === 'titles' ? 'achievements' : 'titles'"
              >
                头衔一览 ({{ unlockedTitleIds.size }}/{{ titlesCatalog.length }})
              </button>
                <button
                  v-if="lowerView !== 'career'"
                  type="button"
                  class="b_button"
                  @click="lowerView = 'career'"
                >
                  近期战绩
                </button>
              </div>
              <button
                type="button"
                class="b_button w-[176px]"
                :class="uiTheme === 'classic' ? '!border-[#5eead4]/75 !text-[#5eead4]' : '!border-amber-400/60 !text-amber-200'"
                @click="toggleUiTheme"
              >
                {{ uiTheme === 'neo' ? '切换为经典旧版界面' : '✦ 切换新版战术终端' }}
              </button>
            </div>
          </div>
      </div>

      <div class="w-full border-t border-[#2d3340] my-1"></div>

      <!-- ============================================================== -->
      <!-- LOWER VIEW A: ACHIEVEMENTS (achievement_temp.htm 3-Column Grid) -->
      <!-- ============================================================== -->
      <div v-if="lowerView === 'achievements'" class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs px-1">
          <div class="linen">
            总成就完成进度：<b class="evergreen font-mono">{{ completedCount }}</b> /
            <span class="font-mono">{{ totalCompletionCount }}</span>
            <span class="grey ml-2">（合成日记不计入总成就完成度；已支持 74 项局内实时成就自动判定与奖励发放）</span>
          </div>
          <div class="flex flex-wrap gap-1">
            <button
              type="button"
              class="b_button text-[11px]"
              :class="{ '!border-[#98fb98] !text-[#98fb98] b': achCategoryFilter === 'all' }"
              @click="achCategoryFilter = 'all'"
            >
              全部显示
            </button>
            <button
              v-for="cat in allCategoryList"
              :key="cat.key"
              type="button"
              class="b_button text-[11px]"
              :class="{ '!border-[#98fb98] !text-[#98fb98] b': achCategoryFilter === cat.key }"
              @click="achCategoryFilter = cat.key"
            >
              {{ cat.name }}
            </button>
          </div>
        </div>

        <div v-for="cat in visibleCategoryList" :key="cat.key" class="pt-2 space-y-2 text-center">
          <div class="subtitle !my-0">{{ cat.name }}</div>
          <div class="olive text-xs whitespace-pre-line leading-relaxed">{{ cat.desc }}</div>

          <!-- Daily 6-Hour Cooldown Bar -->
          <div
            v-if="cat.key === 'daily'"
            class="max-w-[956px] mx-auto b3 border border-[#3a404d] px-3 py-2 flex flex-wrap items-center justify-between gap-2 text-xs text-left"
          >
            <div class="space-y-0.5">
              <div>
                当前激活日常（{{ activeDailyAchievements.length }}/3）：
                <span v-if="!activeDailyAchievements.length" class="grey">尚未抽取，点击右侧按钮刷新</span>
              </div>
              <div class="text-[11px] grey font-mono">
                <span v-if="profile.daily.canRefresh" class="evergreen">冷却已就绪，可立即抽取 3 项每日挑战</span>
                <span v-else>下次可刷新时间：{{ formatTimestamp(profile.daily.nextRefreshAt) }}</span>
              </div>
              <div v-if="dailyError" class="red">{{ dailyError }}</div>
            </div>
            <button
              v-if="profile.isSelf"
              type="button"
              class="b_button evergreen"
              :disabled="!profile.daily.canRefresh || refreshingDaily"
              @click="refreshDaily"
            >
              {{ refreshingDaily ? '刷新中...' : '刷新每日挑战' }}
            </button>
          </div>

          <div
            v-if="cat.key === 'daily' && !displayedCategoryAchievements(cat.key).length"
            class="grey text-xs py-3"
          >
            暂未抽取日常任务；下方为可抽取题池（共 {{ achievementsByCategory('daily').length }} 项）或请点击刷新按钮。
          </div>

          <!-- 3-Column Responsive Achievements Grid -->
          <div :class="isNeoUi ? 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2.5 text-left' : 'max-w-[972px] mx-auto flex flex-wrap justify-center'">
            <div
              v-for="ach in displayedCategoryAchievements(cat.key)"
              :key="ach.id"
              class="ach_box"
              :class="{
                'is-completed': isAchCompleted(ach),
                'is-inprogress': !isAchCompleted(ach) && (achRecord(ach.id)?.stage ?? 0) > 0,
              }"
            >
              <table>
                <tbody>
                  <tr>
                    <td style="width: 70px;">
                      <img :src="resolveAchIcon(ach)" :alt="ach.name" class="ach_icon" />
                    </td>
                    <td class="ach_cont">
                      <div>
                        <span class="ach_title">{{ displayAchTitle(ach) }}</span>
                        <span :class="stageStatusClass(ach)" class="ml-1.5">{{ stageStatusLabel(ach) }}</span>
                        <span v-if="ach.hidden" class="purple text-[11px] ml-1">[隐藏]</span>
                      </div>
                      <div class="yellow text-xs">{{ formatAchRequest(ach) }}</div>
                      <div class="olive text-xs">
                        奖励：
                        <template v-if="hasAnyStageReward(displayStageSpec(ach))">
                          <span v-if="displayStageSpec(ach)?.rewardCredits" class="mr-1.5">
                            积分{{ displayStageSpec(ach)?.rewardCredits }}
                          </span>
                          <span v-if="displayStageSpec(ach)?.rewardCredits2" class="mr-1.5">
                            切糕{{ displayStageSpec(ach)?.rewardCredits2 }}
                          </span>
                          <span
                            v-if="displayRewardTitle(displayStageSpec(ach))"
                            class="evergreen dts-title-wrap"
                            tabindex="0"
                          >
                            称号
                            <span class="ml-1" :class="titleCssClass(displayRewardTitle(displayStageSpec(ach)))">
                              {{ displayRewardTitle(displayStageSpec(ach))?.name }}
                            </span>
                            <span
                              v-if="displayRewardTitle(displayStageSpec(ach)) && isTitleUnlocked(displayRewardTitle(displayStageSpec(ach))!.id) && !isAchCompleted(ach)"
                              class="gold text-[11px] ml-1"
                            >
                              (已有→+{{ profile.title2qiegao ?? 50 }}切糕)
                            </span>
                            <span
                              v-if="formatTitleTooltip(displayRewardTitle(displayStageSpec(ach)))"
                              class="dts-title-popover"
                            >
                              {{ formatTitleTooltip(displayRewardTitle(displayStageSpec(ach))) }}
                            </span>
                          </span>
                        </template>
                        <span v-else>荣誉记录</span>
                      </div>
                      <div class="text-xs text-[#e5e7eb] whitespace-pre-line">
                        {{ displayStageSpec(ach)?.desc || ach.name }}
                      </div>
                      <div
                        v-if="(ach.maxStage ?? ach.stages.length) > 1"
                        class="text-[11px] grey mt-0.5 font-mono"
                      >
                        阶段 {{ achRecord(ach.id)?.stage ?? 0 }}/{{ ach.maxStage ?? ach.stages.length }}
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Daily Pool Preview when user already has 3 active daily challenges -->
          <div v-if="cat.key === 'daily' && activeDailyAchievements.length > 0" class="pt-1">
            <button
              type="button"
              class="b_button text-[11px] grey"
              @click="showDailyPool = !showDailyPool"
            >
              {{ showDailyPool ? '收起全部每日挑战题池 ▲' : `展开全部每日挑战题池（${achievementsByCategory('daily').length} 项）▼` }}
            </button>
            <div
              v-if="showDailyPool"
              :class="isNeoUi ? 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2.5 mt-2 text-left' : 'max-w-[972px] mx-auto flex flex-wrap justify-center mt-2'"
            >
              <div
                v-for="ach in achievementsByCategory('daily')"
                :key="'pool-' + ach.id"
                class="ach_box opacity-80"
              >
                <table>
                  <tbody>
                    <tr>
                      <td style="width: 70px;">
                        <img :src="resolveAchIcon(ach)" :alt="ach.name" class="ach_icon" />
                      </td>
                      <td class="ach_cont">
                        <div>
                          <span class="ach_title">{{ ach.name }}</span>
                          <span v-if="profile.daily.activeIds.includes(ach.id)" class="evergreen ml-1">[当前选中]</span>
                        </div>
                        <div class="olive text-xs">
                          奖励：
                          <span v-if="ach.stages[0]?.rewardCredits" class="mr-1.5">积分{{ ach.stages[0].rewardCredits }}</span>
                          <span v-if="ach.stages[0]?.rewardCredits2">切糕{{ ach.stages[0].rewardCredits2 }}</span>
                        </div>
                        <div class="text-xs text-[#e5e7eb]">{{ ach.stages[0]?.desc }}</div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ============================================================== -->
      <!-- LOWER VIEW B: CAREER STATS, RECENT MATCHES & REWARD LEDGER     -->
      <!-- ============================================================== -->
      <div v-else-if="lowerView === 'career'" class="space-y-4">
        <div v-if="isNeoUi" class="space-y-1 text-center">
          <div class="neo-eyebrow">CAREER // MATCH LOGS</div>
          <h2 class="text-lg font-bold text-slate-100">累计游戏记录与奖惩流水</h2>
        </div>
        <div v-else class="subtitle !my-0">累计游戏记录与奖惩流水</div>

        <div :class="isNeoUi ? 'neo-card p-2 sm:p-3 overflow-x-auto' : 'overflow-x-auto'">
          <table class="dts-table w-full min-w-[540px] text-xs">
            <tbody>
              <tr>
                <td class="b1" colspan="6">累计战绩统计</td>
              </tr>
              <tr>
                <td class="b2">参战总数</td>
                <td class="b3 font-mono">{{ profile.stats.totalMatches }}</td>
                <td class="b2">历史优胜</td>
                <td class="b3 font-mono evergreen">{{ profile.stats.wins }}</td>
                <td class="b2">总胜率</td>
                <td class="b3 font-mono">{{ profile.stats.winRate.toFixed(1) }}%</td>
              </tr>
              <tr>
                <td class="b2">总击杀数</td>
                <td class="b3 font-mono text-rose-300">{{ profile.stats.totalKills }}</td>
                <td class="b2">累计输出伤害</td>
                <td class="b3 font-mono">{{ profile.stats.totalDamage }}</td>
                <td class="b2">单局最高伤害</td>
                <td class="b3 font-mono yellow">{{ profile.stats.maxDamage }}</td>
              </tr>
              <tr>
                <td class="b2">累计生存时长</td>
                <td class="b3 font-mono">{{ formatDuration(profile.stats.totalSurvivalSec) }}</td>
                <td class="b2">最常用社团</td>
                <td class="b3">{{ clubName(profile.stats.favoriteClubId) }}</td>
                <td class="b2">账户注册时间</td>
                <td class="b3 font-mono">{{ formatDateTime(profile.user.createdAt) }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div :class="isNeoUi ? 'neo-card p-2 sm:p-3 overflow-x-auto' : 'overflow-x-auto'">
          <table class="dts-table w-full min-w-[640px] text-xs">
            <thead>
              <tr>
                <th class="b1" colspan="8">近期参战记录（最近 15 场）</th>
              </tr>
              <tr class="b2">
                <th>局号</th>
                <th>模式</th>
                <th>社团</th>
                <th>击杀</th>
                <th>输出伤害</th>
                <th>存活时长</th>
                <th>结算结局</th>
                <th>时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!profile.recentMatches.length">
                <td class="b3 py-5 grey" colspan="8">暂无已记录的对战历史</td>
              </tr>
              <tr v-for="m in profile.recentMatches" :key="m.matchId" class="b3">
                <td class="font-mono">
                  <button
                    type="button"
                    class="clan underline hover:text-[#98fb98] cursor-pointer"
                    title="点击查看该局进行状况存档"
                    @click="navigateTo('/winner', { cmd: 'news', gnum: m.matchId })"
                  >#{{ m.matchId }}</button>
                </td>
                <td>{{ roomModeLabel(m.mode) }}</td>
                <td>{{ clubName(m.clubId) }}</td>
                <td class="font-mono text-rose-300">{{ m.kills }}</td>
                <td class="font-mono">{{ m.damageDealt }}</td>
                <td class="font-mono">{{ formatDuration(m.survivalSec) }}</td>
                <td>
                  <span :class="m.isWinner ? 'evergreen b' : 'grey'">
                    {{ endingLabel(m.endingType) }}
                  </span>
                </td>
                <td class="font-mono text-[11px] grey">{{ formatDateTime(m.endedAt || m.startedAt) }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="profile.isSelf" :class="isNeoUi ? 'neo-card p-2 sm:p-3 overflow-x-auto' : 'overflow-x-auto'">
          <table class="dts-table w-full min-w-[540px] text-xs">
            <thead>
              <tr>
                <th class="b1" colspan="5">积分、切糕与头衔获取明细（最近 20 条）</th>
              </tr>
              <tr class="b2">
                <th>类型</th>
                <th>积分变动</th>
                <th>切糕变动</th>
                <th>说明</th>
                <th>时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!profile.rewardLogs?.length">
                <td class="b3 py-5 grey" colspan="5">暂无积分/切糕/头衔变动流水</td>
              </tr>
              <tr v-for="lg in profile.rewardLogs" :key="lg.id" class="b3">
                <td>{{ rewardLogKindLabel(lg.kind) }}</td>
                <td class="font-mono" :class="lg.deltaCredits > 0 ? 'yellow' : lg.deltaCredits < 0 ? 'red' : 'grey'">
                  {{ lg.deltaCredits > 0 ? `+${lg.deltaCredits}` : lg.deltaCredits }}
                </td>
                <td class="font-mono" :class="lg.deltaCredits2 > 0 ? 'gold' : lg.deltaCredits2 < 0 ? 'red' : 'grey'">
                  {{ lg.deltaCredits2 > 0 ? `+${lg.deltaCredits2}` : lg.deltaCredits2 }}
                </td>
                <td class="text-left">{{ lg.note }}</td>
                <td class="font-mono text-[11px] grey">{{ formatDateTime(lg.createdAt) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================== -->
      <!-- LOWER VIEW C: ALL TITLES CODEX (129 Legacy Titles)             -->
      <!-- ============================================================== -->
      <div v-else-if="lowerView === 'titles'" class="space-y-3">
        <div v-if="isNeoUi" class="space-y-1 text-center">
          <div class="neo-eyebrow">CODEX // TITLES</div>
          <h2 class="text-lg font-bold text-slate-100">头衔系统与切糕转化图鉴</h2>
        </div>
        <div v-else class="subtitle !my-0">头衔系统与切糕转化图鉴</div>
        <div class="olive text-xs">
          头衔稀有度继承原版配色（灰 / 绿 / 蓝 / 紫 / 橙 / 彩），部分头衔标注了入场奖励与获取方式；重复获得已有头衔时将自动转化为
          <span class="gold b">{{ profile.title2qiegao ?? 50 }} 切糕</span>。
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2 text-xs px-1">
          <div class="flex flex-wrap gap-1.5">
            <button
              type="button"
              class="b_button text-[11px]"
              :class="{ '!border-[#98fb98] !text-[#98fb98] b': titleFilter === 'all' }"
              @click="titleFilter = 'all'"
            >
              全部头衔 ({{ titlesCatalog.length }})
            </button>
            <button
              type="button"
              class="b_button text-[11px]"
              :class="{ '!border-[#98fb98] !text-[#98fb98] b': titleFilter === 'unlocked' }"
              @click="titleFilter = 'unlocked'"
            >
              已解锁 ({{ unlockedTitleIds.size }})
            </button>
            <button
              type="button"
              class="b_button text-[11px]"
              :class="{ '!border-[#98fb98] !text-[#98fb98] b': titleFilter === 'bonus' }"
              @click="titleFilter = 'bonus'"
            >
              含入场奖励
            </button>
          </div>
          <input
            v-model="titleQuery"
            type="text"
            placeholder="搜索头衔名称/获取方式..."
            class="w-full sm:w-48 text-xs"
          />
        </div>

        <div v-if="titleMsg" class="lime text-xs text-center">{{ titleMsg }}</div>
        <div v-if="titleErr" class="red text-xs text-center">{{ titleErr }}</div>

        <div :class="isNeoUi ? 'neo-card p-2 sm:p-3 overflow-x-auto' : 'overflow-x-auto'">
          <table class="dts-table w-full min-w-[540px] text-xs">
          <thead>
            <tr class="b1">
              <th style="width: 55px;">ID</th>
              <th style="width: 170px;">头衔样式</th>
              <th>描述、入场奖励与获取方式</th>
              <th style="width: 120px;">状态 / 操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in filteredTitlesCatalog" :key="t.id" class="b3">
              <td class="font-mono grey">#{{ t.id }}</td>
              <td class="text-center">
                <img v-if="t.img" :src="t.img" :alt="t.name" class="inline-block max-h-6" />
                <span v-else :class="titleCssClass(t)" class="text-sm">{{ t.name }}</span>
              </td>
              <td class="text-left leading-relaxed">
                <div v-if="t.flavor" class="linen">{{ t.flavor }}</div>
                <div v-if="t.entryRewardDesc" class="evergreen">入场奖励：{{ t.entryRewardDesc }}</div>
                <div v-if="t.unlockDesc" class="olive">获取方式：{{ t.unlockDesc }}</div>
                <div v-if="!t.flavor && !t.entryRewardDesc && !t.unlockDesc" class="grey">暂无详细说明</div>
              </td>
              <td>
                <template v-if="isTitleUnlocked(t.id)">
                  <span v-if="profile.user.activeTitleId === t.id" class="lime b">✓ 佩戴中</span>
                  <button
                    v-else-if="profile.isSelf"
                    type="button"
                    class="b_button"
                    :disabled="busy"
                    @click="equipTitle(t.id)"
                  >
                    佩戴此头衔
                  </button>
                  <span v-else class="evergreen">已解锁</span>
                </template>
                <span v-else class="grey">未解锁</span>
              </td>
            </tr>
          </tbody>
        </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import {
  apiAchievementsCatalog,
  apiExchangeCredits,
  apiProfileByUsername,
  apiProfileMe,
  apiRefreshDailyChallenges,
  apiSaveProfile,
  apiTitlesCatalog,
} from '../game/api';
import type {
  AchievementCategorySpec,
  AchievementSpec,
  AchievementStageSpec,
  AuthUser,
  PlayerProfileResponse,
  TitleSpec,
  UserAchievementRecord,
} from '../game/types';
import { isNeoUi, setUiTheme, toggleUiTheme, uiTheme } from '../game/uiTheme';
import { navigateTo, type AppRoutePath } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
}>();

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser): void;
}>();

const CLUB_NAMES: Record<number, string> = {
  1: '街头霸王 (WP)',
  2: '见敌必斩 (WK)',
  3: '灌篮高手 (WC)',
  4: '狙击鹰眼 (WG)',
  5: '拆弹专家 (WD)',
  9: '超能力者 (WF)',
};

const mode = ref<'profile' | 'edit'>('profile');
const lowerView = ref<'achievements' | 'career' | 'titles'>('achievements');
const achCategoryFilter = ref<string>('all');
const showDailyPool = ref(false);
const titleFilter = ref<'all' | 'unlocked' | 'bonus'>('all');
const titleQuery = ref('');

const searchUsername = ref('');
const viewingUsername = ref('');
const viewingOther = computed(() => viewingUsername.value !== '' && viewingUsername.value !== props.user?.username);

const loadingProfile = ref(false);
const loadError = ref('');
const profile = ref<PlayerProfileResponse | null>(null);
const titlesCatalog = ref<TitleSpec[]>([]);
const achievementsList = ref<AchievementSpec[]>([]);
const normalCategories = ref<AchievementCategorySpec[]>([]);
const diaryCategories = ref<AchievementCategorySpec[]>([]);

// Edit form state (legacy user.htm)
const displayName = ref('');
const avatar = ref('f_0.gif');
const gender = ref<'f' | 'm'>('f');
const avatarIdx = ref(0);
const activeTitleId = ref(0);
const motto = ref('');
const killMsg = ref('');
const lastWord = ref('');
const oldPassword = ref('');
const newPassword = ref('');
const confirmPassword = ref('');

const exchg12Amount = ref(100);
const exchg21Amount = ref(1);
const exchangeBusy = ref(false);
const exchangeMsg = ref('');
const exchangeErr = ref('');

const busy = ref(false);
const msg = ref('');
const err = ref('');
const titleMsg = ref('');
const titleErr = ref('');
const refreshingDaily = ref(false);
const dailyError = ref('');

const titleById = computed(() => {
  const m = new Map<number, TitleSpec>();
  for (const t of titlesCatalog.value) {
    m.set(t.id, t);
  }
  return m;
});

const titleByName = computed(() => {
  const m = new Map<string, TitleSpec>();
  for (const t of titlesCatalog.value) {
    m.set(t.name, t);
  }
  return m;
});

const achProgressById = computed(() => {
  const m = new Map<number, UserAchievementRecord>();
  for (const r of profile.value?.achievements ?? []) {
    m.set(r.achId, r);
  }
  return m;
});

const unlockedTitleIds = computed(() => {
  const set = new Set<number>([0]);
  for (const t of profile.value?.unlockedTitles ?? []) {
    set.add(t.titleId);
  }
  return set;
});

const unlockedTitleSpecs = computed(() => {
  const list = titlesCatalog.value.filter((t) => unlockedTitleIds.value.has(t.id));
  if (list.length === 0) {
    return [{ id: 0, name: '参展者', rarity: 'grey', cssClass: 'tgrey' } as TitleSpec];
  }
  return list;
});

const selectedTitleSpec = computed(() => titleById.value.get(activeTitleId.value) ?? null);

const allCategoryList = computed(() => [...normalCategories.value, ...diaryCategories.value]);

const visibleCategoryList = computed(() => {
  if (achCategoryFilter.value === 'all') return allCategoryList.value;
  return allCategoryList.value.filter((c) => c.key === achCategoryFilter.value);
});

const activeDailyAchievements = computed(() => {
  const ids = profile.value?.daily.activeIds ?? [];
  const map = new Map<number, AchievementSpec>();
  for (const a of achievementsList.value) {
    map.set(a.id, a);
  }
  return ids.map((id) => map.get(id)).filter((a): a is AchievementSpec => Boolean(a));
});

const totalCompletionCount = computed(() =>
  achievementsList.value.filter((a) => a.countInCompletion).length,
);

const completedCount = computed(() =>
  achievementsList.value.filter((a) => a.countInCompletion && isAchCompleted(a)).length,
);

const maxExchg12 = computed(() => {
  const cr = profile.value?.user.credits ?? 0;
  return Math.floor(cr / 500) * 100;
});

const filteredTitlesCatalog = computed(() => {
  const q = titleQuery.value.trim().toLowerCase();
  return titlesCatalog.value.filter((t) => {
    if (titleFilter.value === 'unlocked' && !isTitleUnlocked(t.id)) return false;
    if (titleFilter.value === 'bonus' && !t.entryBonus && (!t.entryRewardDesc || t.entryRewardDesc === '暂无')) {
      return false;
    }
    if (!q) return true;
    return (
      t.name.toLowerCase().includes(q) ||
      (t.flavor && t.flavor.toLowerCase().includes(q)) ||
      (t.unlockDesc && t.unlockDesc.toLowerCase().includes(q)) ||
      (t.entryRewardDesc && t.entryRewardDesc.toLowerCase().includes(q))
    );
  });
});

function achievementsByCategory(catKey: string): AchievementSpec[] {
  return achievementsList.value.filter((a) => a.category === catKey);
}

function displayedCategoryAchievements(catKey: string): AchievementSpec[] {
  if (catKey === 'daily' && activeDailyAchievements.value.length > 0) {
    return activeDailyAchievements.value;
  }
  return achievementsByCategory(catKey);
}

function achRecord(achId: number): UserAchievementRecord | undefined {
  return achProgressById.value.get(achId);
}

function achMaxStage(ach: AchievementSpec): number {
  return ach.maxStage || ach.stages.length || 1;
}

function isAchCompleted(ach: AchievementSpec): boolean {
  const rec = achRecord(ach.id);
  return Boolean(rec && rec.stage >= achMaxStage(ach));
}

function displayStageSpec(ach: AchievementSpec): AchievementStageSpec | undefined {
  if (!ach.stages.length) return undefined;
  const st = achRecord(ach.id)?.stage ?? 0;
  const idx = st >= achMaxStage(ach) ? ach.stages.length - 1 : Math.min(st, ach.stages.length - 1);
  return ach.stages[idx];
}

function displayAchTitle(ach: AchievementSpec): string {
  const st = achRecord(ach.id)?.stage ?? 0;
  if (st >= achMaxStage(ach) && ach.completedName) {
    return ach.completedName;
  }
  return displayStageSpec(ach)?.name || ach.name;
}

function stageStatusLabel(ach: AchievementSpec): string {
  const st = achRecord(ach.id)?.stage ?? 0;
  if (ach.lvlNames && ach.lvlNames.length > 0) {
    if (st >= achMaxStage(ach) && ach.lvlNames[achMaxStage(ach)]) {
      return ach.lvlNames[achMaxStage(ach)];
    }
    if (ach.lvlNames[st]) {
      return ach.lvlNames[st];
    }
  }
  if (st >= achMaxStage(ach)) return '[完成]';
  if (st > 0) return '[进行中]';
  return '[未完成]';
}

function stageStatusClass(ach: AchievementSpec): string {
  const st = achRecord(ach.id)?.stage ?? 0;
  if (st >= achMaxStage(ach)) return 'lime';
  if (st > 0) return 'clan';
  return 'red';
}

function formatAchRequest(ach: AchievementSpec): string {
  const st = achRecord(ach.id)?.stage ?? 0;
  const maxSt = achMaxStage(ach);
  const progress = achRecord(ach.id)?.progressNum ?? 0;
  if (ach.requestTemplates && ach.requestTemplates.length > 0) {
    const idx = st >= ach.requestTemplates.length ? ach.requestTemplates.length - 1 : st;
    const tpl = ach.requestTemplates[idx] || ach.requestTemplates[0];
    return tpl.replace(/\[:request:\]/g, String(progress));
  }
  if (st >= maxSt) {
    return `达成次数：${progress}次`;
  }
  return `目前进度：${progress}次`;
}

function resolveAchIcon(ach: AchievementSpec): string {
  const st = Math.max(0, Math.min(achRecord(ach.id)?.stage ?? 0, achMaxStage(ach)));
  if (ach.icons && ach.icons.length > 0) {
    return ach.icons[Math.min(st, ach.icons.length - 1)];
  }
  return st > 0 ? `/img/ach/${ach.category}_D.png` : `/img/ach/${ach.category}_N.png`;
}

function displayRewardTitle(st?: AchievementStageSpec): TitleSpec | null {
  if (!st) return null;
  if (st.rewardTitleId) {
    return titleById.value.get(st.rewardTitleId) ?? null;
  }
  if (st.rewardTitleName) {
    return titleByName.value.get(st.rewardTitleName) ?? null;
  }
  return null;
}

function hasAnyStageReward(st?: AchievementStageSpec): boolean {
  if (!st) return false;
  return Boolean(st.rewardCredits || st.rewardCredits2 || st.rewardTitleId || st.rewardTitleName);
}

function isTitleUnlocked(id: number): boolean {
  return unlockedTitleIds.value.has(id);
}

function titleCssClass(t: TitleSpec | null | undefined): string {
  if (!t) return 'tgrey';
  if (t.cssClass) return t.cssClass;
  switch (t.rarity) {
    case 'lime':
      return 'tlime';
    case 'clan':
      return 'tclan';
    case 'magenta':
      return 'tmagenta';
    case 'orange':
      return 'torange';
    case 'rainbow':
      return 'minirainbow';
    default:
      return 'tgrey';
  }
}

function formatTitleTooltip(t: TitleSpec | null | undefined): string {
  if (!t) return '';
  if (t.tooltip) return t.tooltip;
  return [
    t.flavor,
    t.entryRewardDesc ? `- 入场奖励：${t.entryRewardDesc}` : '',
    t.unlockDesc ? `- 获取方式：${t.unlockDesc}` : '',
  ]
    .filter(Boolean)
    .join('\n');
}

function rewardLogKindLabel(kind: string): string {
  switch (kind) {
    case 'achievement':
      return '成就奖励';
    case 'title_grant':
      return '获得头衔';
    case 'title_dup_qiegao':
      return '重复头衔转化';
    case 'exchange':
      return '积分切糕兑换';
    default:
      return kind;
  }
}

function clubName(clubId: number): string {
  return CLUB_NAMES[clubId] || (clubId > 0 ? `社团 #${clubId}` : '暂无');
}

function endingLabel(ending: string): string {
  switch (ending) {
    case 'end1_all_restricted':
      return '全部禁死';
    case 'end2_last_survivor':
      return '最后幸存';
    case 'end3_key_unlock':
      return '锁定解除';
    case 'end5_nuke_detonate':
      return '核爆全灭';
    case 'end7_illusion_dissolve':
      return '幻境解离';
    case 'end8_poem_destruction':
      return '破灭之诗';
    default:
      return ending || '常规结束';
  }
}

function roomModeLabel(rmMode: string): string {
  switch (rmMode) {
    case 'standard':
      return '35图常驻大房间';
    case 'quick':
      return '11图快速小房间';
    case 'demo':
      return '训练房';
    default:
      return rmMode || '标准房';
  }
}

function formatDuration(sec: number): string {
  const s = Math.max(0, Math.floor(sec));
  const m = Math.floor(s / 60);
  const rem = s % 60;
  return m > 0 ? `${m}分${rem}秒` : `${rem}秒`;
}

function formatTimestamp(unixSec: number): string {
  if (!unixSec) return '-';
  return new Date(unixSec * 1000).toLocaleString('zh-CN', { hour12: false });
}

function formatDateTime(iso: string): string {
  if (!iso) return '-';
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString('zh-CN', { hour12: false });
}

function parseAvatarParts(av: string): { g: 'm' | 'f'; idx: number } {
  const m = /^([mf])_(\d+)\.gif$/i.exec(av.trim());
  if (m) {
    const g = m[1].toLowerCase() === 'm' ? 'm' : 'f';
    const idx = Math.max(0, Math.min(15, Number(m[2]) || 0));
    return { g, idx };
  }
  return { g: 'f', idx: 0 };
}

function onGenderChange(): void {
  avatar.value = `${gender.value}_${avatarIdx.value}.gif`;
}

function onAvatarIdxChange(): void {
  avatar.value = `${gender.value}_${avatarIdx.value}.gif`;
}

function hydrateEditForm(p: PlayerProfileResponse): void {
  displayName.value = p.user.displayName || '';
  const av = p.user.avatar || 'f_0.gif';
  avatar.value = av;
  const parts = parseAvatarParts(av);
  gender.value = p.user.gender === 'm' || p.user.gender === 'f' ? p.user.gender : parts.g;
  avatarIdx.value = parts.idx;
  avatar.value = `${gender.value}_${avatarIdx.value}.gif`;
  activeTitleId.value = p.user.activeTitleId ?? 0;
  motto.value = p.user.motto || '';
  killMsg.value = p.user.killMsg || '';
  lastWord.value = p.user.lastWord || '';
  oldPassword.value = '';
  newPassword.value = '';
  confirmPassword.value = '';
}

function openEditMode(): void {
  if (!profile.value?.isSelf) return;
  hydrateEditForm(profile.value);
  msg.value = '';
  err.value = '';
  exchangeMsg.value = '';
  exchangeErr.value = '';
  mode.value = 'edit';
}

function resetEditForm(): void {
  if (!profile.value) return;
  hydrateEditForm(profile.value);
  msg.value = '';
  err.value = '';
}

async function loadCatalogs(): Promise<void> {
  try {
    const [tRes, aRes] = await Promise.all([
      apiTitlesCatalog(),
      apiAchievementsCatalog(props.token || undefined),
    ]);
    titlesCatalog.value = tRes.titles || [];
    achievementsList.value = aRes.achievements || [];
    normalCategories.value = aRes.categories || [];
    diaryCategories.value = aRes.diaryCategories || [];
  } catch {
    // ignore catalog fetch failures gracefully
  }
}

async function loadProfile(): Promise<void> {
  loadError.value = '';
  const target = viewingUsername.value.trim();
  if (!target && !props.token) {
    profile.value = null;
    mode.value = 'profile';
    return;
  }
  loadingProfile.value = true;
  try {
    const res = target
      ? await apiProfileByUsername(target, props.token || undefined)
      : await apiProfileMe(props.token);
    profile.value = res;
    if (res.isSelf) {
      hydrateEditForm(res);
    } else {
      mode.value = 'profile';
    }
  } catch (e: any) {
    loadError.value = e?.message || '读取玩家档案失败';
    profile.value = null;
  } finally {
    loadingProfile.value = false;
  }
}

async function searchPlayerProfile(): Promise<void> {
  const q = searchUsername.value.trim();
  if (!q) return;
  viewingUsername.value = q;
  mode.value = 'profile';
  const u = new URL(window.location.href);
  u.searchParams.set('u', q);
  window.history.replaceState({}, '', u.pathname + u.search);
  await loadProfile();
}

async function backToMyProfile(): Promise<void> {
  viewingUsername.value = '';
  searchUsername.value = '';
  mode.value = 'profile';
  const u = new URL(window.location.href);
  u.searchParams.delete('u');
  window.history.replaceState({}, '', u.pathname + u.search);
  await loadProfile();
}

async function saveProfile(): Promise<void> {
  if (!props.token) return;
  msg.value = '';
  err.value = '';
  if (newPassword.value && newPassword.value !== confirmPassword.value) {
    err.value = '两次输入的新密码不一致';
    return;
  }
  busy.value = true;
  try {
    const res = await apiSaveProfile(props.token, {
      displayName: displayName.value.trim(),
      avatar: avatar.value,
      gender: gender.value,
      motto: motto.value.trim(),
      killMsg: killMsg.value.trim(),
      lastWord: lastWord.value.trim(),
      activeTitleId: activeTitleId.value,
      oldPassword: oldPassword.value,
      newPassword: newPassword.value,
    });
    emit('auth-success', props.token, res.user);
    if (profile.value) {
      profile.value.user = res.user;
      profile.value.activeTitle = res.activeTitle;
      hydrateEditForm(profile.value);
    }
    msg.value = '账户资料保存成功！';
  } catch (e: any) {
    err.value = e?.message || '更新资料失败';
  } finally {
    busy.value = false;
  }
}

async function doExchange(direction: 'credits_to_qiegao' | 'qiegao_to_credits'): Promise<void> {
  if (!props.token || !profile.value?.isSelf) return;
  exchangeMsg.value = '';
  exchangeErr.value = '';
  const amount =
    direction === 'credits_to_qiegao'
      ? Math.floor(Number(exchg12Amount.value) || 0)
      : Math.floor(Number(exchg21Amount.value) || 0);
  if (amount <= 0) {
    exchangeErr.value = '请输入有效的兑换数量';
    return;
  }
  exchangeBusy.value = true;
  try {
    const res = await apiExchangeCredits(props.token, direction, amount);
    emit('auth-success', props.token, res.user);
    profile.value.user = res.user;
    profile.value.rewardLogs = res.rewardLogs;
    exchangeMsg.value = res.message;
  } catch (e: any) {
    exchangeErr.value = e?.message || '货币兑换失败';
  } finally {
    exchangeBusy.value = false;
  }
}

async function equipTitle(titleId: number): Promise<void> {
  if (!props.token || !profile.value?.isSelf) return;
  titleMsg.value = '';
  titleErr.value = '';
  busy.value = true;
  try {
    const res = await apiSaveProfile(props.token, { activeTitleId: titleId });
    emit('auth-success', props.token, res.user);
    profile.value.user = res.user;
    profile.value.activeTitle = res.activeTitle;
    activeTitleId.value = res.user.activeTitleId ?? 0;
    titleMsg.value = `已切换佩戴头衔：【${res.activeTitle?.name || '参展者'}】`;
  } catch (e: any) {
    titleErr.value = e?.message || '切换头衔失败';
  } finally {
    busy.value = false;
  }
}

async function refreshDaily(): Promise<void> {
  if (!props.token) return;
  dailyError.value = '';
  refreshingDaily.value = true;
  try {
    const res = await apiRefreshDailyChallenges(props.token);
    if (profile.value) {
      profile.value.daily = res.daily;
    }
  } catch (e: any) {
    dailyError.value = e?.message || '刷新每日挑战失败';
  } finally {
    refreshingDaily.value = false;
  }
}

function go(path: AppRoutePath): void {
  navigateTo(path);
}

watch(
  () => props.token,
  async () => {
    await loadCatalogs();
    await loadProfile();
  },
);

onMounted(async () => {
  const params = new URLSearchParams(window.location.search);
  const qUser = params.get('u')?.trim();
  if (qUser) {
    viewingUsername.value = qUser;
    searchUsername.value = qUser;
  }
  await loadCatalogs();
  await loadProfile();
});
</script>
