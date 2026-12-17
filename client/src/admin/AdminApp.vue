<template>
  <div class="min-h-screen bg-slate-950 text-slate-100">
    <!-- Login Screen -->
    <div v-if="!token || !user" class="min-h-screen flex items-center justify-center p-4">
      <div class="adm-card w-full max-w-md p-6 space-y-5">
        <div class="space-y-1 border-b border-slate-800 pb-4">
          <div class="text-xs font-mono uppercase tracking-wider text-sky-400">
            ACFUN大逃杀 2D · 独立管理端口
          </div>
          <h1 class="text-xl font-bold text-slate-50">运维与数据管理后台</h1>
          <p class="text-xs text-slate-400">
            仅限管理员账号登录。会话令牌有效期 4 小时，且与玩家端完全隔离。
          </p>
        </div>

        <form class="space-y-3" @submit.prevent="submitLogin">
          <div class="space-y-1">
            <label class="block text-xs text-slate-300">管理员账号</label>
            <input
              v-model="loginUsername"
              type="text"
              autocomplete="username"
              required
              class="adm-input w-full"
              placeholder="输入管理员用户名"
            />
          </div>

          <div class="space-y-1">
            <label class="block text-xs text-slate-300">登录密码</label>
            <input
              v-model="loginPassword"
              type="password"
              autocomplete="current-password"
              required
              class="adm-input w-full"
              placeholder="输入管理员密码"
            />
          </div>

          <div v-if="authStatus?.accessKeyRequired" class="space-y-1">
            <label class="block text-xs text-amber-300">二次访问口令 (DTS2D_ADMIN_ACCESS_KEY)</label>
            <input
              v-model="loginAccessKey"
              type="password"
              autocomplete="off"
              required
              class="adm-input w-full border-amber-500/50"
              placeholder="服务端已启用二次口令保护"
            />
          </div>

          <div v-if="loginError" class="rounded border border-rose-500/40 bg-rose-950/60 px-3 py-2 text-xs text-rose-200">
            {{ loginError }}
          </div>

          <button type="submit" class="adm-btn adm-btn-primary w-full py-2" :disabled="loggingIn">
            {{ loggingIn ? '验证中...' : '登录管理后台' }}
          </button>
        </form>

        <div class="pt-2 border-t border-slate-800 flex items-center justify-between text-[11px] text-slate-500 font-mono">
          <span>监听模式: {{ authStatus?.adminAddrMode || 'loopback' }}</span>
          <span>5次失败锁定10分钟</span>
        </div>
      </div>
    </div>

    <!-- Authenticated Console Shell -->
    <div v-else class="min-h-screen flex flex-col">
      <header class="sticky top-0 z-20 border-b border-slate-800 bg-slate-900/95 backdrop-blur px-4 py-2.5 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <span class="font-bold text-sm text-slate-100">ACFUN大逃杀 2D · 管理台</span>
          <span class="px-2 py-0.5 rounded bg-slate-800 border border-slate-700 text-[11px] font-mono text-sky-300">
            {{ authStatus?.adminAddrMode || 'loopback' }}
          </span>
        </div>

        <div class="flex flex-wrap items-center gap-3 text-xs">
          <span class="text-slate-300">
            操作员: <strong class="text-slate-100">{{ user.displayName }}</strong>
            <span class="text-slate-400 font-mono">({{ user.username }})</span>
          </span>
          <span v-if="expiresAt" class="text-slate-400 font-mono">
            剩余有效: {{ remainingText }}
          </span>
          <button type="button" class="adm-btn" @click="doLogout">退出管理会话</button>
        </div>
      </header>

      <div class="flex-1 flex flex-col md:flex-row min-h-0">
        <aside class="w-full md:w-52 shrink-0 border-b md:border-b-0 md:border-r border-slate-800 bg-slate-900/50 p-2 flex md:flex-col gap-1 overflow-x-auto">
          <button
            v-for="tab in navTabs"
            :key="tab.id"
            type="button"
            class="px-3 py-2 rounded text-left text-xs font-medium whitespace-nowrap transition-colors cursor-pointer"
            :class="activeTab === tab.id
              ? 'bg-sky-600 text-white font-semibold'
              : 'text-slate-300 hover:bg-slate-800/80 hover:text-white'"
            @click="selectTab(tab.id)"
          >
            {{ tab.label }}
          </button>
        </aside>

        <main class="flex-1 p-4 md:p-5 overflow-y-auto min-w-0">
          <AdminOpsView v-if="activeTab === 'ops'" :token="token" />
          <AdminUsersMailView v-else-if="activeTab === 'users'" :token="token" :current-user="user" />
          <AdminDbExplorerView v-else-if="activeTab === 'db'" :token="token" />
          <AdminConfigCenterView v-else-if="activeTab === 'configs'" :token="token" />
          <AdminDevStudioView v-else-if="activeTab === 'dev'" :token="token" />
          <AdminAuditBackupView v-else-if="activeTab === 'audit'" :token="token" />
        </main>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import type { AuthUser } from '../game/types';
import {
  apiAdminAuthLogin,
  apiAdminAuthLogout,
  apiAdminAuthMe,
  apiAdminAuthStatus,
  setAdminUnauthorizedHandler,
} from './api';
import type { AdminAuthStatusResponse } from './types';
import AdminAuditBackupView from './views/AdminAuditBackupView.vue';
import AdminConfigCenterView from './views/AdminConfigCenterView.vue';
import AdminDbExplorerView from './views/AdminDbExplorerView.vue';
import AdminDevStudioView from './views/AdminDevStudioView.vue';
import AdminOpsView from './views/AdminOpsView.vue';
import AdminUsersMailView from './views/AdminUsersMailView.vue';

type AdminTab = 'ops' | 'users' | 'db' | 'configs' | 'dev' | 'audit';

const ADMIN_TOKEN_KEY = 'dts2d_admin_token';
const ADMIN_TAB_KEY = 'dts2d_admin_tab';

const navTabs: Array<{ id: AdminTab; label: string }> = [
  { id: 'ops', label: '房间与图鉴总控' },
  { id: 'users', label: '账号与系统信箱' },
  { id: 'db', label: '数据库浏览器' },
  { id: 'configs', label: '配置文件中心' },
  { id: 'dev', label: '开发者工坊' },
  { id: 'audit', label: '审计日志与备份' },
];

const token = ref<string>(sessionStorage.getItem(ADMIN_TOKEN_KEY) || '');
const user = ref<AuthUser | null>(null);
const expiresAt = ref<string>('');
const authStatus = ref<AdminAuthStatusResponse | null>(null);

const loginUsername = ref('');
const loginPassword = ref('');
const loginAccessKey = ref('');
const loginError = ref('');
const loggingIn = ref(false);
const activeTab = ref<AdminTab>('ops');
const nowMs = ref(Date.now());
let timer: number | null = null;

const remainingText = computed(() => {
  if (!expiresAt.value) return '--';
  const diffSec = Math.max(0, Math.floor((new Date(expiresAt.value).getTime() - nowMs.value) / 1000));
  const h = Math.floor(diffSec / 3600);
  const m = Math.floor((diffSec % 3600) / 60);
  const s = diffSec % 60;
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
});

function clearSession(msg = ''): void {
  token.value = '';
  user.value = null;
  expiresAt.value = '';
  sessionStorage.removeItem(ADMIN_TOKEN_KEY);
  if (msg) loginError.value = msg;
}

function selectTab(id: AdminTab): void {
  activeTab.value = id;
  try {
    sessionStorage.setItem(ADMIN_TAB_KEY, id);
  } catch {
    // ignore storage errors
  }
}

async function submitLogin(): Promise<void> {
  loginError.value = '';
  loggingIn.value = true;
  try {
    const res = await apiAdminAuthLogin({
      username: loginUsername.value.trim(),
      password: loginPassword.value,
      accessKey: loginAccessKey.value || undefined,
    });
    token.value = res.token;
    user.value = res.user;
    expiresAt.value = res.expiresAt;
    sessionStorage.setItem(ADMIN_TOKEN_KEY, res.token);
    loginPassword.value = '';
    loginAccessKey.value = '';
  } catch (e: any) {
    loginError.value = e?.message || '登录失败';
  } finally {
    loggingIn.value = false;
  }
}

async function doLogout(): Promise<void> {
  const cur = token.value;
  clearSession();
  if (cur) {
    await apiAdminAuthLogout(cur).catch(() => {});
  }
}

onMounted(async () => {
  setAdminUnauthorizedHandler(() => {
    clearSession('管理会话已过期，请重新登录。');
  });

  const savedTab = sessionStorage.getItem(ADMIN_TAB_KEY) as AdminTab | null;
  if (savedTab && navTabs.some((t) => t.id === savedTab)) {
    activeTab.value = savedTab;
  }

  timer = window.setInterval(() => {
    nowMs.value = Date.now();
  }, 1000);

  try {
    authStatus.value = await apiAdminAuthStatus();
  } catch {
    // keep null
  }

  if (token.value) {
    try {
      const me = await apiAdminAuthMe(token.value);
      user.value = me.user;
      expiresAt.value = me.expiresAt;
    } catch {
      clearSession();
    }
  }
});

onBeforeUnmount(() => {
  setAdminUnauthorizedHandler(null);
  if (timer !== null) clearInterval(timer);
});
</script>
