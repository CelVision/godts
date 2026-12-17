<template>
  <div :class="isNeoUi ? 'mx-auto max-w-[580px] space-y-4 neo-card p-4 sm:p-5' : 'mx-auto max-w-[540px] space-y-4'">
    <div v-if="!isNeoUi" class="subtitle">新参展者账号注册</div>

    <form class="relative" @submit.prevent="submitRegister">
      <div
        aria-hidden="true"
        style="position: absolute; left: -9999px; width: 1px; height: 1px; overflow: hidden; opacity: 0; pointer-events: none;"
      >
        <label for="reg-website">Website</label>
        <input id="reg-website" v-model="honeypot" type="text" name="website" tabindex="-1" autocomplete="off" />
      </div>

      <div class="overflow-x-auto">
        <table class="dts-table w-full">
          <tbody>
            <tr>
              <td class="b1" colspan="2">注册常磐通行证</td>
            </tr>
            <tr>
              <td class="b2" style="width: 130px;">用户名 (3~24位)</td>
              <td class="b3 text-left">
                <input v-model="username" type="text" required placeholder="字母/数字/下划线" class="w-full sm:w-56" />
              </td>
            </tr>
            <tr>
              <td class="b2">密码 (至少 4 位)</td>
              <td class="b3 text-left">
                <input v-model="password" type="password" required class="w-full sm:w-56" />
              </td>
            </tr>
            <tr>
              <td class="b2">确认密码</td>
              <td class="b3 text-left">
                <input v-model="confirmPassword" type="password" required class="w-full sm:w-56" />
              </td>
            </tr>
            <tr>
              <td class="b2">参战昵称</td>
              <td class="b3 text-left">
                <input v-model="displayName" type="text" maxlength="20" placeholder="可选，默认同用户名" class="w-full sm:w-56" />
              </td>
            </tr>
            <tr>
              <td class="b2">默认头像</td>
              <td class="b3 text-left space-y-1.5">
                <div class="flex flex-wrap items-center gap-2">
                  <img :src="`/img/${avatar}`" alt="avatar" class="w-10 h-10 object-cover border border-[#98fb98] shrink-0" />
                  <select v-model="avatar" class="w-full sm:w-auto">
                    <option v-for="av in avatarPool" :key="av" :value="av">{{ av }}</option>
                  </select>
                </div>
                <div class="text-[11px] yellow">提示：全服首个注册的账号将自动获得管理员权限。</div>
              </td>
            </tr>
            <tr v-if="challengeLoading">
              <td class="b2">安全验证</td>
              <td class="b3 text-left text-[12px] opacity-80">正在加载注册人机验证…</td>
            </tr>
            <tr v-else-if="challenge?.enabled && challenge.mode === 'captcha'">
              <td class="b2">安全验证</td>
              <td class="b3 text-left space-y-2">
                <div class="flex flex-wrap items-center gap-2.5">
                  <img
                    v-if="challenge.imageDataUri"
                    :src="challenge.imageDataUri"
                    alt="注册验证码"
                    title="点击刷新验证码"
                    class="h-[54px] w-[168px] cursor-pointer rounded border border-[#98fb98]/60 bg-[#f1ecdf] object-contain"
                    @click="loadChallenge"
                  />
                  <button
                    type="button"
                    :class="isNeoUi ? 'neo-pill-btn text-[11px]' : 'dts-classic-btn text-[11px]'"
                    :disabled="challengeLoading"
                    @click="loadChallenge"
                  >
                    换一张
                  </button>
                </div>
                <div>
                  <input
                    v-model="challengeAnswer"
                    type="text"
                    maxlength="8"
                    autocomplete="off"
                    spellcheck="false"
                    required
                    placeholder="输入图中 4 位字符（不区分大小写）"
                    class="w-full sm:w-56 uppercase"
                  />
                </div>
                <div v-if="challenge.prompt" class="text-[11px] opacity-80">{{ challenge.prompt }}</div>
              </td>
            </tr>
            <tr v-else-if="challenge?.enabled && challenge.mode === 'turnstile'">
              <td class="b2">安全验证</td>
              <td class="b3 text-left space-y-1.5">
                <div ref="turnstileEl" class="min-h-[65px]" />
                <div v-if="challenge.prompt" class="text-[11px] opacity-80">{{ challenge.prompt }}</div>
              </td>
            </tr>
            <tr v-if="errorMsg">
              <td class="b3 red b" colspan="2">{{ errorMsg }}</td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 10px;">
                <div class="flex flex-wrap justify-center gap-3">
                  <button
                    type="submit"
                    :class="isNeoUi ? 'neo-cta-primary text-xs' : 'dts-classic-btn evergreen b'"
                    :disabled="busy || challengeLoading"
                  >
                    {{ busy ? '提交中…' : '提交注册并登录' }}
                  </button>
                  <button
                    type="button"
                    :class="isNeoUi ? 'neo-pill-btn text-xs' : 'dts-classic-btn'"
                    @click="go('/')"
                  >
                    返回首页
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue';
import { apiRegister, apiRegisterChallenge } from '../game/api';
import { isNeoUi } from '../game/uiTheme';
import type { AuthUser, RegisterChallengeResponse } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

interface TurnstileAPI {
  render: (
    container: HTMLElement,
    options: {
      sitekey: string;
      action?: string;
      callback?: (token: string) => void;
      'expired-callback'?: () => void;
      'error-callback'?: () => void;
    },
  ) => string;
  reset: (widgetId?: string) => void;
  remove: (widgetId?: string) => void;
}

type TurnstileWindow = Window & {
  turnstile?: TurnstileAPI;
};

const emit = defineEmits<{
  (e: 'auth-success', token: string, user: AuthUser): void;
}>();

const avatarPool: string[] = [
  ...Array.from({ length: 8 }, (_, i) => `f_${i}.gif`),
  ...Array.from({ length: 8 }, (_, i) => `m_${i}.gif`),
];

const username = ref('');
const password = ref('');
const confirmPassword = ref('');
const displayName = ref('');
const avatar = ref('f_0.gif');
const honeypot = ref('');
const busy = ref(false);
const errorMsg = ref('');

const challenge = ref<RegisterChallengeResponse | null>(null);
const challengeLoading = ref(false);
const challengeAnswer = ref('');
const turnstileToken = ref('');
const turnstileEl = ref<HTMLElement | null>(null);
let turnstileWidgetId: string | undefined;

function go(path: AppRoutePath): void {
  navigateTo(path);
}

function loadTurnstileScript(): Promise<TurnstileAPI | undefined> {
  const win = window as TurnstileWindow;
  if (win.turnstile) {
    return Promise.resolve(win.turnstile);
  }
  return new Promise((resolve) => {
    const existing = document.querySelector<HTMLScriptElement>('script[data-dts2d-turnstile="1"]');
    if (existing) {
      existing.addEventListener('load', () => resolve((window as TurnstileWindow).turnstile), { once: true });
      existing.addEventListener('error', () => resolve(undefined), { once: true });
      return;
    }
    const script = document.createElement('script');
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit';
    script.async = true;
    script.defer = true;
    script.dataset.dts2dTurnstile = '1';
    script.addEventListener('load', () => resolve((window as TurnstileWindow).turnstile), { once: true });
    script.addEventListener('error', () => resolve(undefined), { once: true });
    document.head.appendChild(script);
  });
}

async function mountTurnstileWidget(siteKey: string): Promise<void> {
  await nextTick();
  if (!turnstileEl.value || !siteKey) {
    return;
  }
  const api = await loadTurnstileScript();
  if (!api || !turnstileEl.value) {
    errorMsg.value = 'Turnstile 验证脚本加载失败，请检查网络或刷新重试';
    return;
  }
  if (turnstileWidgetId) {
    api.remove(turnstileWidgetId);
    turnstileWidgetId = undefined;
  }
  turnstileToken.value = '';
  turnstileWidgetId = api.render(turnstileEl.value, {
    sitekey: siteKey,
    action: 'signup',
    callback: (token: string) => {
      turnstileToken.value = token;
    },
    'expired-callback': () => {
      turnstileToken.value = '';
    },
    'error-callback': () => {
      turnstileToken.value = '';
    },
  });
}

async function loadChallenge(): Promise<void> {
  challengeLoading.value = true;
  challengeAnswer.value = '';
  try {
    const res = await apiRegisterChallenge();
    challenge.value = res;
    if (res.enabled && res.mode === 'turnstile' && res.turnstileSiteKey) {
      await mountTurnstileWidget(res.turnstileSiteKey);
    }
  } catch (e: unknown) {
    errorMsg.value = e instanceof Error ? e.message : '加载注册验证码失败';
  } finally {
    challengeLoading.value = false;
  }
}

function resetAfterAttempt(): void {
  if (!challenge.value?.enabled) {
    return;
  }
  if (challenge.value.mode === 'turnstile') {
    turnstileToken.value = '';
    const win = window as TurnstileWindow;
    if (win.turnstile && turnstileWidgetId) {
      win.turnstile.reset(turnstileWidgetId);
    }
    return;
  }
  if (challenge.value.mode === 'captcha') {
    void loadChallenge();
  }
}

async function submitRegister(): Promise<void> {
  errorMsg.value = '';
  if (password.value !== confirmPassword.value) {
    errorMsg.value = '两次输入的密码不一致';
    return;
  }
  if (challenge.value?.enabled && challenge.value.mode === 'turnstile' && !turnstileToken.value) {
    errorMsg.value = '请先完成 Turnstile 人机验证';
    return;
  }
  busy.value = true;
  try {
    const res = await apiRegister({
      username: username.value.trim(),
      password: password.value,
      displayName: displayName.value.trim() || undefined,
      avatar: avatar.value,
      challengeId: challenge.value?.challengeId,
      challengeToken: challenge.value?.challengeToken,
      challengeAnswer: challengeAnswer.value.trim() || undefined,
      turnstileToken: turnstileToken.value || undefined,
      website: honeypot.value || undefined,
    });
    emit('auth-success', res.token, res.user);
    navigateTo('/');
  } catch (e: unknown) {
    errorMsg.value = e instanceof Error ? e.message : '注册失败';
    resetAfterAttempt();
  } finally {
    busy.value = false;
  }
}

onMounted(() => {
  void loadChallenge();
});

onBeforeUnmount(() => {
  const win = window as TurnstileWindow;
  if (win.turnstile && turnstileWidgetId) {
    win.turnstile.remove(turnstileWidgetId);
    turnstileWidgetId = undefined;
  }
});
</script>
