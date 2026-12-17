<template>
  <div class="space-y-4 max-w-6xl">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-base font-bold text-slate-100">账号运维、奖励结算与系统信箱</h2>
      <div class="flex items-center gap-2">
        <input v-model="userSearch" type="text" class="adm-input w-48" placeholder="筛选用户名或昵称..." />
        <button type="button" class="adm-btn" @click="loadUsers">刷新列表</button>
      </div>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/50 px-3 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/50 px-3 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <!-- Users Table -->
    <section class="adm-card p-4 space-y-3">
      <div class="text-xs font-semibold text-slate-300">注册账号管理 ({{ filteredUsers.length }} / {{ users.length }})</div>
      <div class="overflow-x-auto max-h-80 overflow-y-auto">
        <table class="adm-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>用户名 / 昵称</th>
              <th>角色</th>
              <th>积分 / 切糕</th>
              <th>调账 &amp; 密码重置</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in filteredUsers" :key="u.id">
              <td class="font-mono text-slate-400">#{{ u.id }}</td>
              <td>
                <div class="font-semibold">{{ u.displayName }}</div>
                <div class="font-mono text-[11px] text-slate-400">{{ u.username }}</div>
              </td>
              <td>
                <span
                  class="px-1.5 py-0.5 rounded font-mono text-[11px]"
                  :class="u.role === 'admin' ? 'bg-amber-500/20 text-amber-300' : 'bg-slate-800 text-slate-300'"
                >
                  {{ u.role }}
                </span>
              </td>
              <td class="font-mono">{{ u.credits ?? 0 }} / {{ u.credits2 ?? 0 }}</td>
              <td>
                <div class="flex flex-wrap gap-1.5">
                  <button
                    type="button"
                    class="adm-btn"
                    :disabled="u.id === currentUser?.id && u.role === 'admin'"
                    @click="toggleRole(u.id, u.role === 'admin' ? 'player' : 'admin')"
                  >
                    {{ u.role === 'admin' ? '降为玩家' : '设为管理员' }}
                  </button>
                  <button type="button" class="adm-btn" @click="selectUserForOps(u)">选中操作</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <!-- Credits / Password / Reward Settle -->
      <section class="adm-card p-4 space-y-3">
        <div class="text-xs font-semibold text-slate-300">账号调账、重置密码与手动奖励结算</div>
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span class="text-slate-400">目标用户 ID:</span>
          <input v-model.number="targetUserId" type="number" min="1" class="adm-input w-24 font-mono" />
          <span class="text-slate-400">用户名:</span>
          <input v-model="targetUsername" type="text" class="adm-input w-36 font-mono" placeholder="username" />
        </div>

        <div class="border-t border-slate-800 pt-2.5 space-y-2">
          <div class="text-[11px] text-slate-400">1. 增减积分 / 切糕（自动写入 reward_logs 与审计日志）</div>
          <div class="flex flex-wrap gap-2">
            <input v-model.number="deltaCredits" type="number" class="adm-input w-24" placeholder="积分±" />
            <input v-model.number="deltaQiegao" type="number" class="adm-input w-24" placeholder="切糕±" />
            <input v-model="creditsNote" type="text" class="adm-input flex-1 min-w-[140px]" placeholder="备注" />
            <button type="button" class="adm-btn adm-btn-primary" @click="adjustCredits">执行调账</button>
          </div>
        </div>

        <div class="border-t border-slate-800 pt-2.5 space-y-2">
          <div class="text-[11px] text-slate-400">2. 重置账号登录密码（>= 6 位）</div>
          <div class="flex gap-2">
            <input v-model="resetPasswordVal" type="password" class="adm-input flex-1" placeholder="输入新密码" />
            <button type="button" class="adm-btn adm-btn-danger" @click="resetPassword">重置密码</button>
          </div>
        </div>

        <div class="border-t border-slate-800 pt-2.5 space-y-2">
          <div class="text-[11px] text-slate-400">3. 手动颁发头衔 / 结算成就进度 (/api/admin/rewards/settle)</div>
          <div class="flex flex-wrap gap-2">
            <input v-model.number="settleTitleId" type="number" min="0" class="adm-input w-28" placeholder="头衔 ID" />
            <input v-model.number="settleAchId" type="number" min="0" class="adm-input w-28" placeholder="成就 ID" />
            <input v-model.number="settleProgress" type="number" min="0" class="adm-input w-24" placeholder="进度" />
            <button type="button" class="adm-btn" @click="settleRewards">执行结算</button>
          </div>
        </div>
      </section>

      <!-- Admin System Mail / Broadcast -->
      <section class="adm-card p-4 space-y-3">
        <div class="text-xs font-semibold text-slate-300">系统邮件 / 全服广播 / 奖励附件发放</div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <input
            v-model="mailTo"
            type="text"
            class="adm-input"
            placeholder="收件人用户名"
            :disabled="mailBroadcast"
          />
          <input v-model="mailTitle" type="text" maxlength="80" class="adm-input" placeholder="信件标题" />
        </div>
        <textarea v-model="mailContent" rows="3" maxlength="2000" class="adm-input w-full" placeholder="正文内容..." />

        <div class="flex flex-wrap gap-4 text-xs">
          <label class="inline-flex items-center gap-1.5 cursor-pointer">
            <input v-model="mailAsSystem" type="checkbox" />
            <span>以「系统」名义发信</span>
          </label>
          <label class="inline-flex items-center gap-1.5 cursor-pointer">
            <input v-model="mailBroadcast" type="checkbox" />
            <span>全服群发给所有账号</span>
          </label>
        </div>

        <div class="flex flex-wrap items-center gap-2 text-xs">
          <span class="text-slate-400">奖励附件:</span>
          <input v-model.number="mailCredits" type="number" min="0" class="adm-input w-24" placeholder="积分" />
          <input v-model.number="mailQiegao" type="number" min="0" class="adm-input w-24" placeholder="切糕" />
          <input v-model="mailTitleIds" type="text" class="adm-input flex-1 min-w-[120px]" placeholder="头衔ID逗号分隔 如 1,5" />
          <button type="button" class="adm-btn adm-btn-primary" @click="sendAdminMail">发送系统信</button>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import type { AuthUser, MessagesSendRequest } from '../../game/types';
import {
  apiAdminAdjustUserCredits,
  apiAdminOverview,
  apiAdminResetUserPassword,
  apiAdminSendMessage,
  apiAdminSetUserRole,
  apiAdminSettleRewards,
} from '../api';

const props = defineProps<{ token: string; currentUser: AuthUser | null }>();

const users = ref<AuthUser[]>([]);
const userSearch = ref('');
const statusMsg = ref('');
const errorMsg = ref('');

const targetUserId = ref(1);
const targetUsername = ref('');
const deltaCredits = ref(0);
const deltaQiegao = ref(0);
const creditsNote = ref('');
const resetPasswordVal = ref('');
const settleTitleId = ref<number | undefined>(undefined);
const settleAchId = ref<number | undefined>(undefined);
const settleProgress = ref(1);

const mailTo = ref('');
const mailTitle = ref('');
const mailContent = ref('');
const mailAsSystem = ref(true);
const mailBroadcast = ref(false);
const mailCredits = ref(0);
const mailQiegao = ref(0);
const mailTitleIds = ref('');

const filteredUsers = computed(() => {
  const q = userSearch.value.trim().toLowerCase();
  if (!q) return users.value;
  return users.value.filter(
    (u) => u.username.toLowerCase().includes(q) || u.displayName.toLowerCase().includes(q) || String(u.id) === q,
  );
});

function clearMsgs(): void {
  statusMsg.value = '';
  errorMsg.value = '';
}

async function loadUsers(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminOverview(props.token);
    users.value = res.users ?? [];
  } catch (e: any) {
    errorMsg.value = e?.message || '读取账号列表失败';
  }
}

function selectUserForOps(u: AuthUser): void {
  targetUserId.value = u.id;
  targetUsername.value = u.username;
  mailTo.value = u.username;
}

async function toggleRole(uid: number, role: 'admin' | 'player'): Promise<void> {
  clearMsgs();
  try {
    await apiAdminSetUserRole(props.token, uid, role);
    statusMsg.value = `用户 #${uid} 角色已变更为 ${role}`;
    await loadUsers();
  } catch (e: any) {
    errorMsg.value = e?.message || '变更角色失败';
  }
}

async function adjustCredits(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminAdjustUserCredits(props.token, targetUserId.value, {
      deltaCredits: deltaCredits.value,
      deltaCredits2: deltaQiegao.value,
      note: creditsNote.value.trim() || undefined,
    });
    statusMsg.value = `账号 ${res.user.username} 余额更新：积分 ${res.user.credits ?? 0}，切糕 ${res.user.credits2 ?? 0}`;
    deltaCredits.value = 0;
    deltaQiegao.value = 0;
    await loadUsers();
  } catch (e: any) {
    errorMsg.value = e?.message || '调账失败';
  }
}

async function resetPassword(): Promise<void> {
  clearMsgs();
  try {
    await apiAdminResetUserPassword(props.token, targetUserId.value, resetPasswordVal.value);
    resetPasswordVal.value = '';
    statusMsg.value = `用户 #${targetUserId.value} 密码已重置`;
  } catch (e: any) {
    errorMsg.value = e?.message || '重置密码失败';
  }
}

async function settleRewards(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminSettleRewards(props.token, {
      username: targetUsername.value.trim() || undefined,
      titleId: settleTitleId.value && settleTitleId.value > 0 ? settleTitleId.value : undefined,
      achId: settleAchId.value && settleAchId.value > 0 ? settleAchId.value : undefined,
      progress: settleProgress.value,
    });
    statusMsg.value = `奖励结算完成：${res.user.username}（已解锁头衔 ${res.unlockedTitles?.length ?? 0} 个）`;
    await loadUsers();
  } catch (e: any) {
    errorMsg.value = e?.message || '结算失败';
  }
}

async function sendAdminMail(): Promise<void> {
  clearMsgs();
  const titleIds = mailTitleIds.value
    .split(/[,，\s]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0);
  const body: MessagesSendRequest = {
    title: mailTitle.value.trim(),
    content: mailContent.value.trim(),
    asSystem: mailAsSystem.value,
    broadcastAll: mailBroadcast.value,
  };
  if (!mailBroadcast.value) {
    body.toUsername = mailTo.value.trim();
  }
  if (mailCredits.value > 0 || mailQiegao.value > 0 || titleIds.length > 0) {
    body.enclosure = {
      credits: mailCredits.value > 0 ? mailCredits.value : undefined,
      qiegao: mailQiegao.value > 0 ? mailQiegao.value : undefined,
      titleIds: titleIds.length > 0 ? titleIds : undefined,
    };
  }
  try {
    const res = await apiAdminSendMessage(props.token, body);
    statusMsg.value = res.broadcastAll ? `全服系统信发送完成（共 ${res.sentCount} 人）` : '系统信已投递';
    mailTitle.value = '';
    mailContent.value = '';
    mailCredits.value = 0;
    mailQiegao.value = 0;
    mailTitleIds.value = '';
  } catch (e: any) {
    errorMsg.value = e?.message || '发送失败';
  }
}

onMounted(() => {
  void loadUsers();
});
</script>
