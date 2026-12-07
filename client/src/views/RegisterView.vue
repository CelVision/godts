<template>
  <div :class="isNeoUi ? 'mx-auto max-w-[580px] space-y-4 neo-card p-4 sm:p-5' : 'mx-auto max-w-[540px] space-y-4'">
    <div v-if="isNeoUi" class="space-y-1">
      <div class="neo-eyebrow">ACCESS // REGISTER</div>
      <h1 class="text-xl font-bold tracking-tight text-slate-100">新参展者账号注册</h1>
      <p class="text-xs text-slate-400">注册常磐通行证并选择默认头像后即可进入大逃杀战局。</p>
    </div>
    <div v-else class="subtitle">新参展者账号注册</div>

    <form @submit.prevent="submitRegister">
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
            <tr v-if="errorMsg">
              <td class="b3 red b" colspan="2">{{ errorMsg }}</td>
            </tr>
            <tr>
              <td class="b3 text-center" colspan="2" style="padding: 10px;">
                <div class="flex flex-wrap justify-center gap-3">
                  <button
                    type="submit"
                    :class="isNeoUi ? 'neo-cta-primary text-xs' : 'dts-classic-btn evergreen b'"
                    :disabled="busy"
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
import { ref } from 'vue';
import { apiRegister } from '../game/api';
import { isNeoUi } from '../game/uiTheme';
import type { AuthUser } from '../game/types';
import { navigateTo, type AppRoutePath } from '../router';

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
const busy = ref(false);
const errorMsg = ref('');

function go(path: AppRoutePath): void {
  navigateTo(path);
}

async function submitRegister(): Promise<void> {
  errorMsg.value = '';
  if (password.value !== confirmPassword.value) {
    errorMsg.value = '两次输入的密码不一致';
    return;
  }
  busy.value = true;
  try {
    const res = await apiRegister({
      username: username.value.trim(),
      password: password.value,
      displayName: displayName.value.trim() || undefined,
      avatar: avatar.value,
    });
    emit('auth-success', res.token, res.user);
    navigateTo('/');
  } catch (e: any) {
    errorMsg.value = e?.message || '注册失败';
  } finally {
    busy.value = false;
  }
}
</script>
