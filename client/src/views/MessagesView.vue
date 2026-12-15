<template>
  <div class="mx-auto space-y-4 pb-6" :class="isNeoUi ? '' : 'max-w-[1040px]'">
    <div v-if="!isNeoUi" class="subtitle">站内信箱 · 系统邮件与私信</div>

    <!-- Unauthenticated State -->
    <template v-if="!token || !user">
      <div :class="isNeoUi ? 'neo-dossier-ledger-wrap p-8 text-center space-y-3' : 'dts-table max-w-[560px] mx-auto w-full'">
        <div :class="isNeoUi ? 'space-y-2' : 'b3 py-6 px-4 space-y-3'">
          <div class="font-bold text-sm yellow">未登录通行证</div>
          <div class="text-xs grey">
            请先在首页登录通行证后查阅站内信箱、领取系统结算奖励或收发调查员私信。
          </div>
          <div class="flex justify-center gap-2 pt-1">
            <button type="button" :class="isNeoUi ? 'neo-dossier-btn' : 'dts-classic-btn'" @click="navigateTo('/')">
              返回首页登录
            </button>
            <button type="button" :class="isNeoUi ? 'neo-dossier-btn' : 'dts-classic-btn evergreen'" @click="navigateTo('/register')">
              注册账号
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- Authenticated Mailbox -->
    <template v-else>
      <!-- Top Box Tabs + Action Status -->
      <div :class="isNeoUi ? 'neo-dossier-toolbar' : 'flex flex-wrap items-center justify-between gap-2 text-xs'">
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            class="dts-classic-btn"
            :class="{ 'dts-tab-active': activeBox === 'inbox' }"
            @click="switchBox('inbox')"
          >
            收件箱
            <span v-if="unreadCount > 0" class="font-mono ml-1">(未读 {{ unreadCount }})</span>
          </button>
          <button
            type="button"
            class="dts-classic-btn"
            :class="{ 'dts-tab-active': activeBox === 'trash' }"
            @click="switchBox('trash')"
          >
            回收站
          </button>
          <button
            type="button"
            class="dts-classic-btn"
            :class="{ 'dts-tab-active': activeBox === 'compose' }"
            @click="switchBox('compose')"
          >
            撰写信件
          </button>
        </div>

        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span class="grey font-mono">
            积分 <b class="yellow">{{ user.credits ?? 0 }}</b> · 切糕 <b class="gold">{{ user.credits2 ?? 0 }}</b>
          </span>
          <button
            v-if="activeBox !== 'compose'"
            type="button"
            :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-3' : 'dts-classic-btn'"
            :disabled="loadingList"
            @click="loadBox(activeBox, boxOffset)"
          >
            {{ loadingList ? '同步中...' : '刷新信箱' }}
          </button>
        </div>
      </div>

      <!-- Transient Operation Feedback Banner -->
      <div
        v-if="feedbackMsg"
        class="px-3 py-2 border text-xs flex items-center justify-between gap-2"
        :class="feedbackKind === 'error'
          ? (isNeoUi ? 'bg-[#fef2f2] border-[#b91c1c] text-[#991b1b]' : 'bg-rose-950/70 border-rose-500 text-rose-200')
          : (isNeoUi ? 'bg-[#ecfdf5] border-[#15803d] text-[#166534]' : 'bg-emerald-950/70 border-emerald-500 text-emerald-200')"
      >
        <span>{{ feedbackMsg }}</span>
        <button type="button" class="underline cursor-pointer shrink-0" @click="feedbackMsg = ''">关闭</button>
      </div>

      <!-- ================================================================ -->
      <!-- 1. INBOX VIEW                                                    -->
      <!-- ================================================================ -->
      <template v-if="activeBox === 'inbox'">
        <div
          class="flex flex-wrap items-center justify-between gap-2 px-3 py-2 border text-xs"
          :class="isNeoUi ? 'bg-[#f6f1e6] border-[#23201c]' : 'bg-[#0b0e14] border-[#2c3342]'"
        >
          <div class="flex flex-wrap items-center gap-2">
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input
                type="checkbox"
                :checked="allVisibleSelected"
                :disabled="items.length === 0"
                @change="toggleSelectAll"
              />
              <span>全选本页 ({{ selectedIds.length }}/{{ items.length }})</span>
            </label>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || selectedIds.length === 0"
              @click="markSelectedRead"
            >
              标为已读
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || unreadCount === 0"
              @click="markAllRead"
            >
              全部已读
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || items.length === 0"
              @click="claimAllInbox"
            >
              一键领取全部附件
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || selectedIds.length === 0"
              @click="deleteSelected('inbox')"
            >
              移入回收站
            </button>
          </div>
          <span class="grey font-mono">共 {{ boxTotal }} 封信件</span>
        </div>

        <div :class="isNeoUi ? 'neo-dossier-ledger-wrap' : 'border border-[#2c3342] bg-[#0b0e14]'">
          <div v-if="listError" class="p-6 text-center red text-xs">{{ listError }}</div>
          <div v-else-if="loadingList && items.length === 0" class="p-8 text-center yellow text-xs">正在读取收件箱...</div>
          <div v-else-if="items.length === 0" class="p-10 text-center grey text-xs">
            收件箱暂无信件。
          </div>

          <div v-else>
            <div
              v-for="m in items"
              :key="m.id"
              :class="[
                isNeoUi ? 'neo-dossier-mail-item' : 'border-b border-[#252b38] last:border-b-0',
                !m.isRead ? (isNeoUi ? 'is-unread' : 'bg-[#121923]') : '',
              ]"
            >
              <div class="px-3 py-2.5 flex flex-wrap items-center gap-2.5 text-xs">
                <input
                  type="checkbox"
                  :checked="selectedIds.includes(m.id)"
                  @change="toggleOne(m.id)"
                />
                <span
                  v-if="!m.isRead"
                  class="px-1 py-0 text-[10px] font-mono font-bold border"
                  :class="isNeoUi ? 'border-[#991b1b] bg-[#fee2e2] text-[#991b1b]' : 'border-rose-500 bg-rose-950 text-rose-200'"
                >未读</span>
                <span
                  v-else
                  class="px-1 py-0 text-[10px] font-mono border"
                  :class="isNeoUi ? 'border-[#a89f8d] bg-[#efeae0] text-[#6b6255]' : 'border-slate-700 bg-slate-900 text-slate-400'"
                >已读</span>

                <span
                  class="px-1.5 py-0 text-[10px] font-mono border"
                  :class="m.senderUid === 0
                    ? (isNeoUi ? 'border-[#9a3412] bg-[#fef3c7] text-[#9a3412]' : 'border-amber-500/60 bg-amber-950 text-amber-200')
                    : (isNeoUi ? 'border-[#0369a1] bg-[#e0f2fe] text-[#075985]' : 'border-sky-600/60 bg-sky-950 text-sky-200')"
                >
                  {{ m.senderUid === 0 ? '系统' : m.senderName }}
                </span>

                <button
                  type="button"
                  class="flex-1 min-w-[180px] text-left font-bold cursor-pointer hover:underline truncate"
                  :class="!m.isRead ? (isNeoUi ? 'text-[#881337]' : 'text-amber-200') : (isNeoUi ? 'text-[#1e1b18]' : 'text-slate-100')"
                  @click="toggleExpand(m)"
                >
                  {{ m.title }}
                </button>

                <span
                  v-if="m.enclosureData?.hasEnclosure"
                  class="px-1.5 py-0 text-[10px] font-mono border shrink-0"
                  :class="m.isClaimed
                    ? (isNeoUi ? 'border-[#94a3b8] bg-[#f1f5f9] text-[#64748b]' : 'border-slate-700 bg-slate-900 text-slate-400')
                    : (isNeoUi ? 'border-[#15803d] bg-[#dcfce7] text-[#166534] font-bold' : 'border-emerald-500 bg-emerald-950 text-emerald-200 font-bold')"
                >
                  {{ m.isClaimed ? '附件已领' : '含奖励附件' }}
                </span>

                <span class="font-mono text-[11px] grey shrink-0">{{ formatDateTimeReadable(m.createdAt) }}</span>
                <button type="button" class="dts-classic-btn !py-0.5 !px-2 text-[11px] shrink-0" @click="toggleExpand(m)">
                  {{ expandedId === m.id ? '收起' : '阅览' }}
                </button>
              </div>

              <!-- Expanded Letter Sheet -->
              <div
                v-if="expandedId === m.id"
                :class="isNeoUi ? 'neo-dossier-mail-body' : 'p-3 bg-[#090c11] border-t border-[#252b38] text-xs space-y-2.5'"
              >
                <div class="whitespace-pre-wrap break-words leading-relaxed">
                  {{ m.content || '（无正文内容）' }}
                </div>

                <!-- Enclosure Reward Card -->
                <div
                  v-if="m.enclosureData?.hasEnclosure"
                  :class="isNeoUi ? 'neo-dossier-enclosure-box' : 'mt-2 p-2.5 border border-amber-600/60 bg-[#0e141d] flex flex-wrap items-center justify-between gap-2'"
                >
                  <div class="flex flex-wrap items-center gap-2 text-xs">
                    <span class="b yellow">随信附件：</span>
                    <span v-if="(m.enclosureData.credits ?? 0) > 0" class="font-mono yellow">积分 +{{ m.enclosureData.credits }}</span>
                    <span v-if="(m.enclosureData.qiegao ?? 0) > 0" class="font-mono gold">切糕 +{{ m.enclosureData.qiegao }}</span>
                    <span
                      v-for="t in m.enclosureData.titles ?? []"
                      :key="t.id"
                      class="px-1.5 py-0.5 border border-[#b5ab98] text-[11px]"
                      :class="titleRarityCssClass(t.cssClass)"
                    >
                      头衔「{{ t.name }}」
                    </span>
                  </div>

                  <button
                    v-if="!m.isClaimed"
                    type="button"
                    :class="isNeoUi ? 'neo-dossier-seal-btn !h-7 !px-3 !text-xs' : 'dts-classic-btn evergreen'"
                    :disabled="busyAction"
                    @click="claimSingle(m.id)"
                  >
                    领取附件
                  </button>
                  <span v-else class="grey font-mono text-[11px]">已领取入账</span>
                </div>

                <div class="flex flex-wrap items-center justify-end gap-2 pt-2">
                  <button
                    v-if="m.senderUid > 0 && m.senderName && m.senderName !== user.username"
                    type="button"
                    class="dts-classic-btn"
                    @click="replyTo(m)"
                  >
                    回复发信人
                  </button>
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :disabled="busyAction"
                    @click="deleteSingle('inbox', m.id)"
                  >
                    移入回收站
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- ================================================================ -->
      <!-- 2. TRASH VIEW                                                    -->
      <!-- ================================================================ -->
      <template v-else-if="activeBox === 'trash'">
        <div
          class="flex flex-wrap items-center justify-between gap-2 px-3 py-2 border text-xs"
          :class="isNeoUi ? 'bg-[#f6f1e6] border-[#23201c]' : 'bg-[#0b0e14] border-[#2c3342]'"
        >
          <div class="flex flex-wrap items-center gap-2">
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input
                type="checkbox"
                :checked="allVisibleSelected"
                :disabled="items.length === 0"
                @change="toggleSelectAll"
              />
              <span>全选本页 ({{ selectedIds.length }}/{{ items.length }})</span>
            </label>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || selectedIds.length === 0"
              @click="recoverSelected"
            >
              恢复选中 ({{ recoverCostQiegao }} 切糕/封)
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || selectedIds.length === 0"
              @click="deleteSelected('trash')"
            >
              彻底删除
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :disabled="busyAction || items.length === 0"
              @click="clearTrash"
            >
              清空回收站
            </button>
          </div>
          <span class="grey font-mono">回收站共 {{ boxTotal }} 封</span>
        </div>

        <div :class="isNeoUi ? 'neo-dossier-ledger-wrap' : 'border border-[#2c3342] bg-[#0b0e14]'">
          <div v-if="listError" class="p-6 text-center red text-xs">{{ listError }}</div>
          <div v-else-if="loadingList && items.length === 0" class="p-8 text-center yellow text-xs">正在读取回收站...</div>
          <div v-else-if="items.length === 0" class="p-10 text-center grey text-xs">
            回收站为空。
          </div>

          <div v-else>
            <div
              v-for="m in items"
              :key="m.id"
              :class="isNeoUi ? 'neo-dossier-mail-item' : 'border-b border-[#252b38] last:border-b-0'"
            >
              <div class="px-3 py-2.5 flex flex-wrap items-center gap-2.5 text-xs">
                <input
                  type="checkbox"
                  :checked="selectedIds.includes(m.id)"
                  @change="toggleOne(m.id)"
                />
                <span class="grey font-mono text-[11px]">[{{ m.senderUid === 0 ? '系统' : m.senderName }}]</span>
                <button
                  type="button"
                  class="flex-1 min-w-[180px] text-left font-bold cursor-pointer hover:underline truncate"
                  @click="expandedId = expandedId === m.id ? null : m.id"
                >
                  {{ m.title }}
                </button>
                <span class="font-mono text-[11px] grey shrink-0">删除于 {{ formatDateTimeReadable(m.deletedAt || m.createdAt) }}</span>
                <button
                  type="button"
                  class="dts-classic-btn !py-0.5 !px-2 text-[11px]"
                  :disabled="busyAction"
                  @click="recoverIds([m.id])"
                >
                  恢复
                </button>
                <button
                  type="button"
                  class="dts-classic-btn !py-0.5 !px-2 text-[11px]"
                  :disabled="busyAction"
                  @click="deleteSingle('trash', m.id)"
                >
                  彻底删除
                </button>
              </div>
              <div
                v-if="expandedId === m.id"
                :class="isNeoUi ? 'neo-dossier-mail-body' : 'p-3 bg-[#090c11] border-t border-[#252b38] text-xs'"
              >
                <div class="whitespace-pre-wrap break-words">{{ m.content || '（无正文内容）' }}</div>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- Pagination for Inbox / Trash -->
      <div
        v-if="activeBox !== 'compose' && boxTotal > boxLimit"
        class="flex flex-wrap items-center justify-center gap-2 text-xs"
      >
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="boxOffset <= 0 || loadingList"
          @click="loadBox(activeBox, Math.max(0, boxOffset - boxLimit))"
        >
          上一页
        </button>
        <span class="grey font-mono">第 {{ Math.floor(boxOffset / boxLimit) + 1 }} / {{ Math.ceil(boxTotal / boxLimit) }} 页</span>
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="boxOffset + boxLimit >= boxTotal || loadingList"
          @click="loadBox(activeBox, boxOffset + boxLimit)"
        >
          下一页
        </button>
      </div>

      <!-- ================================================================ -->
      <!-- 3. COMPOSE VIEW                                                  -->
      <!-- ================================================================ -->
      <template v-else-if="activeBox === 'compose'">
        <form
          class="space-y-3"
          :class="isNeoUi ? 'neo-dossier-ledger-wrap p-4 max-w-[740px] mx-auto' : 'dts-table w-full max-w-[740px] mx-auto'"
          @submit.prevent="submitCompose"
        >
          <table class="dts-table w-full text-xs">
            <tbody>
              <tr>
                <td class="b1 text-left" colspan="2">撰写并投递站内信</td>
              </tr>
              <tr>
                <td class="b2" style="width: 130px;">收件人账号</td>
                <td class="b3 text-left">
                  <input
                    v-model="composeTo"
                    type="text"
                    maxlength="24"
                    class="w-full sm:w-64"
                    placeholder="输入收件人用户名或昵称..."
                    :disabled="composeBroadcastAll"
                  />
                </td>
              </tr>
              <tr>
                <td class="b2">信件标题</td>
                <td class="b3 text-left">
                  <input
                    v-model="composeTitle"
                    type="text"
                    maxlength="80"
                    class="w-full"
                    placeholder="请输入标题（1~80字）"
                  />
                </td>
              </tr>
              <tr>
                <td class="b2 align-top">信件正文</td>
                <td class="b3 text-left">
                  <textarea
                    v-model="composeContent"
                    rows="6"
                    maxlength="2000"
                    class="w-full"
                    placeholder="请输入信件正文（最多2000字）..."
                  ></textarea>
                </td>
              </tr>

              <!-- Admin Only System / Broadcast / Reward Attachments -->
              <template v-if="user.role === 'admin'">
                <tr>
                  <td class="b2">管理员权限</td>
                  <td class="b3 text-left space-y-1.5">
                    <div class="flex flex-wrap gap-4">
                      <label class="inline-flex items-center gap-1.5 cursor-pointer">
                        <input v-model="composeAsSystem" type="checkbox" />
                        <span>以「系统」身份发信</span>
                      </label>
                      <label class="inline-flex items-center gap-1.5 cursor-pointer">
                        <input v-model="composeBroadcastAll" type="checkbox" />
                        <span>全服群发给所有注册账号</span>
                      </label>
                    </div>
                  </td>
                </tr>
                <tr>
                  <td class="b2">随信奖励附件</td>
                  <td class="b3 text-left">
                    <div class="flex flex-wrap items-center gap-3">
                      <label class="inline-flex items-center gap-1">
                        <span>积分</span>
                        <input v-model.number="composeCredits" type="number" min="0" class="w-20" />
                      </label>
                      <label class="inline-flex items-center gap-1">
                        <span>切糕</span>
                        <input v-model.number="composeQiegao" type="number" min="0" class="w-20" />
                      </label>
                      <label class="inline-flex items-center gap-1">
                        <span>头衔 ID</span>
                        <input v-model="composeTitleIdsRaw" type="text" placeholder="如 1,5" class="w-28" />
                      </label>
                    </div>
                  </td>
                </tr>
              </template>

              <tr>
                <td class="b3 text-right" colspan="2">
                  <button
                    type="submit"
                    :class="isNeoUi ? 'neo-dossier-seal-btn !h-8 !px-5 !text-xs' : 'dts-classic-btn evergreen'"
                    :disabled="sendingMail"
                  >
                    {{ sendingMail ? '投递中...' : '发送站内信' }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </form>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import {
  apiClaimMessages,
  apiDeleteMessages,
  apiMarkMessagesRead,
  apiMessagesList,
  apiRecoverMessages,
  apiSendMessage,
} from '../game/api';
import { formatDateTimeReadable, titleRarityCssClass } from '../game/archiveMeta';
import type { AuthUser, MailMessageItem, MessagesSendRequest } from '../game/types';
import { isNeoUi } from '../game/uiTheme';
import { navigateTo } from '../router';

const props = defineProps<{
  token: string;
  user: AuthUser | null;
}>();

const emit = defineEmits<{
  (e: 'unread-change', count: number): void;
  (e: 'balance-change', payload: { credits: number; credits2: number }): void;
}>();

const activeBox = ref<'inbox' | 'trash' | 'compose'>('inbox');
const items = ref<MailMessageItem[]>([]);
const boxTotal = ref(0);
const boxLimit = 25;
const boxOffset = ref(0);
const unreadCount = ref(0);
const recoverCostQiegao = ref(100);
const loadingList = ref(false);
const listError = ref('');
const selectedIds = ref<number[]>([]);
const expandedId = ref<number | null>(null);
const busyAction = ref(false);
const feedbackMsg = ref('');
const feedbackKind = ref<'ok' | 'error'>('ok');

// Compose state
const composeTo = ref('');
const composeTitle = ref('');
const composeContent = ref('');
const composeAsSystem = ref(false);
const composeBroadcastAll = ref(false);
const composeCredits = ref(0);
const composeQiegao = ref(0);
const composeTitleIdsRaw = ref('');
const sendingMail = ref(false);

const allVisibleSelected = computed(
  () => items.value.length > 0 && items.value.every((m) => selectedIds.value.includes(m.id)),
);

function showFeedback(msg: string, kind: 'ok' | 'error' = 'ok'): void {
  feedbackMsg.value = msg;
  feedbackKind.value = kind;
}

function updateUnread(cnt: number): void {
  unreadCount.value = cnt;
  emit('unread-change', cnt);
}

async function loadBox(box: 'inbox' | 'trash', offset = 0): Promise<void> {
  if (!props.token) return;
  loadingList.value = true;
  listError.value = '';
  try {
    const res = await apiMessagesList(props.token, box, boxLimit, offset);
    items.value = res.items ?? [];
    boxTotal.value = res.total ?? 0;
    boxOffset.value = offset;
    recoverCostQiegao.value = res.recoverCostQiegao ?? 100;
    updateUnread(res.unreadCount ?? 0);
    selectedIds.value = [];
  } catch (e: any) {
    listError.value = e?.message || '读取站内信失败';
  } finally {
    loadingList.value = false;
  }
}

function switchBox(next: 'inbox' | 'trash' | 'compose'): void {
  activeBox.value = next;
  expandedId.value = null;
  selectedIds.value = [];
  feedbackMsg.value = '';
  if (next === 'inbox' || next === 'trash') {
    void loadBox(next, 0);
  }
}

function toggleOne(id: number): void {
  if (selectedIds.value.includes(id)) {
    selectedIds.value = selectedIds.value.filter((x) => x !== id);
  } else {
    selectedIds.value = [...selectedIds.value, id];
  }
}

function toggleSelectAll(): void {
  if (allVisibleSelected.value) {
    selectedIds.value = [];
  } else {
    selectedIds.value = items.value.map((m) => m.id);
  }
}

async function toggleExpand(m: MailMessageItem): Promise<void> {
  if (expandedId.value === m.id) {
    expandedId.value = null;
    return;
  }
  expandedId.value = m.id;
  if (!m.isRead && props.token) {
    try {
      const res = await apiMarkMessagesRead(props.token, { ids: [m.id] });
      m.isRead = true;
      updateUnread(res.unreadCount ?? Math.max(0, unreadCount.value - 1));
    } catch {
      // ignore non-blocking read mark error
    }
  }
}

async function markSelectedRead(): Promise<void> {
  if (!props.token || selectedIds.value.length === 0) return;
  busyAction.value = true;
  try {
    const res = await apiMarkMessagesRead(props.token, { ids: selectedIds.value });
    for (const m of items.value) {
      if (selectedIds.value.includes(m.id)) m.isRead = true;
    }
    updateUnread(res.unreadCount ?? 0);
    showFeedback(`已将 ${res.updatedCount} 封信件标为已读。`);
  } catch (e: any) {
    showFeedback(e?.message || '标记已读失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

async function markAllRead(): Promise<void> {
  if (!props.token) return;
  busyAction.value = true;
  try {
    const res = await apiMarkMessagesRead(props.token, { all: true });
    for (const m of items.value) m.isRead = true;
    updateUnread(res.unreadCount ?? 0);
    showFeedback(`已将全部 ${res.updatedCount} 封未读信件标为已读。`);
  } catch (e: any) {
    showFeedback(e?.message || '全部已读操作失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

function applyClaimSummary(res: Awaited<ReturnType<typeof apiClaimMessages>>): void {
  updateUnread(res.unreadCount ?? unreadCount.value);
  emit('balance-change', { credits: res.userCredits, credits2: res.userCredits2 });
  if (res.claimedCount <= 0) {
    showFeedback('没有可领取的未领附件。');
    return;
  }
  const parts: string[] = [`成功领取 ${res.claimedCount} 封信件附件`];
  if (res.totalCredits > 0) parts.push(`积分 +${res.totalCredits}`);
  if (res.totalQiegao > 0) parts.push(`切糕 +${res.totalQiegao}`);
  if (res.grantedTitles?.length) {
    parts.push(`头衔 ${res.grantedTitles.map((t) => t.titleName).join('、')}`);
  }
  showFeedback(parts.join('｜'));
}

async function claimSingle(id: number): Promise<void> {
  if (!props.token) return;
  busyAction.value = true;
  try {
    const res = await apiClaimMessages(props.token, { ids: [id] });
    const target = items.value.find((m) => m.id === id);
    if (target) {
      target.isClaimed = true;
      target.isRead = true;
    }
    applyClaimSummary(res);
  } catch (e: any) {
    showFeedback(e?.message || '领取附件失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

async function claimAllInbox(): Promise<void> {
  if (!props.token) return;
  busyAction.value = true;
  try {
    const res = await apiClaimMessages(props.token, { all: true });
    for (const m of items.value) {
      if (m.enclosureData?.hasEnclosure) {
        m.isClaimed = true;
        m.isRead = true;
      }
    }
    applyClaimSummary(res);
  } catch (e: any) {
    showFeedback(e?.message || '一键领取失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

async function deleteSelected(box: 'inbox' | 'trash'): Promise<void> {
  if (!props.token || selectedIds.value.length === 0) return;
  busyAction.value = true;
  try {
    const res = await apiDeleteMessages(props.token, { box, ids: selectedIds.value });
    updateUnread(res.unreadCount ?? unreadCount.value);
    showFeedback(box === 'inbox' ? `已将 ${res.deletedCount} 封信件移入回收站。` : `已彻底删除 ${res.deletedCount} 封信件。`);
    await loadBox(box, 0);
  } catch (e: any) {
    showFeedback(e?.message || '删除信件失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

async function deleteSingle(box: 'inbox' | 'trash', id: number): Promise<void> {
  if (!props.token) return;
  busyAction.value = true;
  try {
    const res = await apiDeleteMessages(props.token, { box, ids: [id] });
    updateUnread(res.unreadCount ?? unreadCount.value);
    if (expandedId.value === id) expandedId.value = null;
    showFeedback(box === 'inbox' ? '信件已移入回收站。' : '信件已彻底删除。');
    await loadBox(box, boxOffset.value);
  } catch (e: any) {
    showFeedback(e?.message || '删除信件失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

async function clearTrash(): Promise<void> {
  if (!props.token) return;
  busyAction.value = true;
  try {
    const res = await apiDeleteMessages(props.token, { box: 'trash', clearAll: true });
    updateUnread(res.unreadCount ?? unreadCount.value);
    showFeedback(`已清空回收站（共清除 ${res.deletedCount} 封）。`);
    await loadBox('trash', 0);
  } catch (e: any) {
    showFeedback(e?.message || '清空回收站失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

async function recoverIds(ids: number[]): Promise<void> {
  if (!props.token || ids.length === 0) return;
  busyAction.value = true;
  try {
    const res = await apiRecoverMessages(props.token, ids);
    updateUnread(res.unreadCount ?? unreadCount.value);
    if (props.user) {
      emit('balance-change', { credits: props.user.credits ?? 0, credits2: res.userCredits2 });
    }
    showFeedback(`成功恢复 ${res.recoveredCount} 封信件（消耗 ${res.costQiegao} 切糕）。`);
    await loadBox('trash', 0);
  } catch (e: any) {
    showFeedback(e?.message || '恢复信件失败', 'error');
  } finally {
    busyAction.value = false;
  }
}

function recoverSelected(): void {
  void recoverIds(selectedIds.value);
}

function replyTo(m: MailMessageItem): void {
  composeTo.value = m.senderName;
  composeTitle.value = m.title.startsWith('Re:') ? m.title : `Re: ${m.title}`;
  composeContent.value = '';
  composeAsSystem.value = false;
  composeBroadcastAll.value = false;
  activeBox.value = 'compose';
}

async function submitCompose(): Promise<void> {
  if (!props.token) return;
  const title = composeTitle.value.trim();
  if (!title) {
    showFeedback('请输入信件标题。', 'error');
    return;
  }
  if (!composeBroadcastAll.value && !composeTo.value.trim()) {
    showFeedback('请输入收件人账号或昵称。', 'error');
    return;
  }
  const body: MessagesSendRequest = {
    title,
    content: composeContent.value.trim(),
  };
  if (!composeBroadcastAll.value) {
    body.toUsername = composeTo.value.trim();
  }
  if (props.user?.role === 'admin') {
    if (composeAsSystem.value) body.asSystem = true;
    if (composeBroadcastAll.value) body.broadcastAll = true;
    const titleIds = composeTitleIdsRaw.value
      .split(/[,，\s]+/)
      .map((s) => Number(s.trim()))
      .filter((n) => Number.isInteger(n) && n > 0);
    if (composeCredits.value > 0 || composeQiegao.value > 0 || titleIds.length > 0) {
      body.enclosure = {
        credits: composeCredits.value > 0 ? composeCredits.value : undefined,
        qiegao: composeQiegao.value > 0 ? composeQiegao.value : undefined,
        titleIds: titleIds.length > 0 ? titleIds : undefined,
      };
    }
  }

  sendingMail.value = true;
  try {
    const res = await apiSendMessage(props.token, body);
    showFeedback(res.broadcastAll ? `全服系统信投递完成（共 ${res.sentCount} 名收件人）。` : '站内信发送成功！');
    composeTo.value = '';
    composeTitle.value = '';
    composeContent.value = '';
    composeCredits.value = 0;
    composeQiegao.value = 0;
    composeTitleIdsRaw.value = '';
  } catch (e: any) {
    showFeedback(e?.message || '发送站内信失败', 'error');
  } finally {
    sendingMail.value = false;
  }
}

watch(
  () => [props.token, props.user?.id],
  () => {
    if (props.token && props.user && (activeBox.value === 'inbox' || activeBox.value === 'trash')) {
      void loadBox(activeBox.value, 0);
    }
  },
);

onMounted(() => {
  if (props.token && props.user) {
    void loadBox('inbox', 0);
  }
});
</script>
