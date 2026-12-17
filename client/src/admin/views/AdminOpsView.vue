<template>
  <div class="space-y-4 max-w-6xl">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-base font-bold text-slate-100">实时房间、公告与图鉴健康总控</h2>
      <button type="button" class="adm-btn" @click="refreshAll">刷新数据</button>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/50 px-3 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/50 px-3 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <!-- Global Notice -->
    <section class="adm-card p-4 space-y-2">
      <div class="text-xs font-semibold text-slate-300">全服站长公告</div>
      <div class="flex flex-wrap gap-2">
        <input v-model="noticeText" type="text" maxlength="200" class="adm-input flex-1 min-w-[260px]" />
        <button type="button" class="adm-btn adm-btn-primary" @click="saveNotice">保存并广播</button>
      </div>
    </section>

    <!-- Rooms Control -->
    <section class="adm-card p-4 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="text-xs font-semibold text-slate-300">运行中房间调度</div>
        <div class="flex flex-wrap items-center gap-2">
          <input v-model="newRoomName" type="text" maxlength="32" placeholder="新房间名称" class="adm-input w-44" />
          <select v-model="newRoomMode" class="adm-input">
            <option value="quick">正式快速 (quick)</option>
            <option value="demo">练习训练房 (demo)</option>
          </select>
          <button type="button" class="adm-btn adm-btn-primary" @click="createRoom">+ 创建房间</button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="adm-table">
          <thead>
            <tr>
              <th>房间 ID / 名称</th>
              <th>模式</th>
              <th>阶段 / 禁区</th>
              <th>存活 / 在线</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="rm in overview?.rooms ?? []" :key="rm.id">
              <td>
                <div class="font-semibold text-slate-100">{{ rm.name }}</div>
                <div class="font-mono text-[11px] text-slate-400">{{ rm.id }} · 第 {{ rm.roundNum ?? 1 }} 回</div>
              </td>
              <td class="font-mono">{{ rm.mode }}</td>
              <td>{{ rm.phase }} ({{ rm.restrictStage }}/{{ rm.maxRestrictStages }}) · 禁区 {{ rm.restrictedCount }}</td>
              <td class="font-mono">{{ rm.alivePlayers }} / {{ rm.onlineSubscribers }}</td>
              <td>
                <div class="flex flex-wrap gap-1.5">
                  <button type="button" class="adm-btn" @click="advanceRoom(rm.id)">推进禁区</button>
                  <button type="button" class="adm-btn" @click="resetRoom(rm.id)">重置</button>
                  <button type="button" class="adm-btn" @click="abortRoom(rm.id)">中止</button>
                  <button v-if="!rm.permanent" type="button" class="adm-btn adm-btn-danger" @click="deleteRoom(rm.id)">删除</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- Grant Item -->
    <section class="adm-card p-4 space-y-3">
      <div class="text-xs font-semibold text-slate-300">向战局在线角色发放测试/补偿道具</div>
      <div class="grid grid-cols-1 md:grid-cols-4 gap-2">
        <select v-model="grantRoomId" class="adm-input" @change="loadActors">
          <option v-for="rm in overview?.rooms ?? []" :key="rm.id" :value="rm.id">{{ rm.name }} ({{ rm.mode }})</option>
        </select>
        <select v-model="grantActorId" class="adm-input">
          <option :value="0">自动目标 (首个存活玩家)</option>
          <option v-for="a in roomActors" :key="a.actorId" :value="a.actorId">
            #{{ a.actorId }} {{ a.name }} ({{ a.alive ? a.mapName : '阵亡' }})
          </option>
        </select>
        <input v-model="grantTemplateId" type="text" class="adm-input font-mono" placeholder="templateId" />
        <div class="flex items-center gap-2">
          <input v-model.number="grantEffect" type="number" class="adm-input w-20" placeholder="效" />
          <input v-model.number="grantStack" type="number" class="adm-input w-20" placeholder="耐" />
          <button type="button" class="adm-btn adm-btn-primary" @click="grantItem">发放</button>
        </div>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-400">
        <label class="inline-flex items-center gap-1.5 cursor-pointer">
          <input v-model="grantAllowQuick" type="checkbox" />
          <span>确认允许向非 Demo 正式房间发物 (allowQuick)</span>
        </label>
        <button type="button" class="adm-btn" @click="loadActors">刷新当前房间角色</button>
      </div>
    </section>

    <!-- Catalog Health & Inspector -->
    <section class="adm-card p-4 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="text-xs font-semibold text-slate-300">
          物品图鉴健康度 · 模板总数: {{ catHealth?.templateCount ?? '--' }} · 未解析引用: {{ catHealth ? (catHealth.unresolvedRefs?.length ?? 0) : '--' }}
        </div>
        <div class="flex gap-2">
          <button type="button" class="adm-btn" @click="validateCatalog">仅校验配置</button>
          <button type="button" class="adm-btn adm-btn-primary" @click="reloadCatalog">热重载生效</button>
        </div>
      </div>

      <div class="flex flex-wrap gap-2">
        <input v-model="catQuery" type="text" class="adm-input w-56" placeholder="搜索模板名称/ID/Kind..." @keyup.enter="searchCatalog" />
        <select v-model="catCategory" class="adm-input" @change="searchCatalog">
          <option value="">全部分类</option>
          <option value="weapons">武器</option>
          <option value="armor">防具</option>
          <option value="accessories">饰品</option>
          <option value="consumables">补给</option>
          <option value="ammo_traps">弹药与陷阱</option>
          <option value="special_materials">特殊与材料</option>
        </select>
        <button type="button" class="adm-btn" @click="searchCatalog">查询图鉴 ({{ catTotal }})</button>
      </div>

      <div class="overflow-x-auto max-h-72 overflow-y-auto">
        <table class="adm-table">
          <thead>
            <tr>
              <th>模板 ID</th>
              <th>名称</th>
              <th>Kind</th>
              <th>效 / 耐</th>
              <th>引用数</th>
              <th>快捷填入</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="entry in catItems" :key="entry.template.templateId">
              <td class="font-mono text-sky-300">{{ entry.template.templateId }}</td>
              <td>{{ entry.template.name }}</td>
              <td class="font-mono">{{ entry.template.kind }}</td>
              <td class="font-mono">{{ entry.template.effect }} / {{ entry.template.stack }}</td>
              <td class="font-mono">{{ entry.whereUsedCount }}</td>
              <td>
                <button type="button" class="adm-btn" @click="pickForGrant(entry.template)">设为发物模板</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import type { AdminCatalogItemEntry, AdminOverview, CatalogHealthReport, ItemTemplate } from '../../game/types';
import {
  apiAdminAbortRoom,
  apiAdminAdvanceRoom,
  apiAdminCatalogHealth,
  apiAdminCatalogItems,
  apiAdminCatalogReload,
  apiAdminCatalogValidate,
  apiAdminCreateRoom,
  apiAdminDeleteRoom,
  apiAdminOverview,
  apiAdminResetRoom,
  apiAdminRoomActors,
  apiAdminRoomGrantItem,
  apiAdminSetNotice,
} from '../api';
import type { AdminRoomActorSummary } from '../types';

const props = defineProps<{ token: string }>();

const overview = ref<AdminOverview | null>(null);
const noticeText = ref('');
const newRoomName = ref('');
const newRoomMode = ref<'quick' | 'demo'>('quick');
const statusMsg = ref('');
const errorMsg = ref('');

const grantRoomId = ref('room-1');
const grantActorId = ref(0);
const grantTemplateId = ref('wp_ak47');
const grantEffect = ref<number | undefined>(undefined);
const grantStack = ref<number | undefined>(undefined);
const grantAllowQuick = ref(false);
const roomActors = ref<AdminRoomActorSummary[]>([]);

const catHealth = ref<CatalogHealthReport | null>(null);
const catQuery = ref('');
const catCategory = ref('');
const catTotal = ref(0);
const catItems = ref<AdminCatalogItemEntry[]>([]);

function clearMsgs(): void {
  statusMsg.value = '';
  errorMsg.value = '';
}

async function loadOverview(): Promise<void> {
  const res = await apiAdminOverview(props.token);
  overview.value = res;
  noticeText.value = res.adminNotice;
  if (!grantRoomId.value && res.rooms.length > 0) {
    grantRoomId.value = res.rooms[0].id;
  }
}

async function loadActors(): Promise<void> {
  if (!grantRoomId.value) return;
  try {
    const res = await apiAdminRoomActors(props.token, grantRoomId.value);
    roomActors.value = res.actors ?? [];
  } catch {
    roomActors.value = [];
  }
}

async function searchCatalog(): Promise<void> {
  try {
    const res = await apiAdminCatalogItems(props.token, {
      q: catQuery.value.trim() || undefined,
      category: catCategory.value || undefined,
      limit: 30,
    });
    catTotal.value = res.total;
    catItems.value = res.items ?? [];
  } catch (e: any) {
    errorMsg.value = e?.message || '查询图鉴失败';
  }
}

async function refreshAll(): Promise<void> {
  clearMsgs();
  try {
    await loadOverview();
    const h = await apiAdminCatalogHealth(props.token);
    catHealth.value = h.health;
    await Promise.all([loadActors(), searchCatalog()]);
  } catch (e: any) {
    errorMsg.value = e?.message || '加载运维总控数据失败';
  }
}

async function saveNotice(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminSetNotice(props.token, noticeText.value);
    statusMsg.value = `公告已广播：${res.adminNotice}`;
  } catch (e: any) {
    errorMsg.value = e?.message || '保存公告失败';
  }
}

async function createRoom(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminCreateRoom(props.token, newRoomName.value.trim(), newRoomMode.value);
    newRoomName.value = '';
    statusMsg.value = `已创建房间：${res.room.name} (${res.room.mode})`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '创建房间失败';
  }
}

async function advanceRoom(id: string): Promise<void> {
  clearMsgs();
  try {
    await apiAdminAdvanceRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已推进禁区`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '推进失败';
  }
}

async function resetRoom(id: string): Promise<void> {
  clearMsgs();
  try {
    await apiAdminResetRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已重置`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '重置失败';
  }
}

async function abortRoom(id: string): Promise<void> {
  clearMsgs();
  try {
    await apiAdminAbortRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已中止本局`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '中止失败';
  }
}

async function deleteRoom(id: string): Promise<void> {
  clearMsgs();
  try {
    await apiAdminDeleteRoom(props.token, id);
    statusMsg.value = `房间 ${id} 已销毁`;
    await loadOverview();
  } catch (e: any) {
    errorMsg.value = e?.message || '销毁失败';
  }
}

async function grantItem(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminRoomGrantItem(props.token, grantRoomId.value, {
      actorId: grantActorId.value > 0 ? grantActorId.value : undefined,
      templateId: grantTemplateId.value.trim(),
      effect: grantEffect.value,
      stack: grantStack.value,
      allowQuick: grantAllowQuick.value,
    });
    statusMsg.value = `道具已发放 [${res.delivery}]：${res.granted.name} (eff=${res.granted.effect}, stack=${res.granted.stack})`;
    await loadActors();
  } catch (e: any) {
    errorMsg.value = e?.message || '发放失败';
  }
}

function pickForGrant(t: ItemTemplate): void {
  grantTemplateId.value = t.templateId;
  grantEffect.value = t.effect;
  grantStack.value = t.stack;
}

async function validateCatalog(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminCatalogValidate(props.token);
    if (res.health) catHealth.value = res.health;
    if (res.ok) statusMsg.value = '校验通过';
    else errorMsg.value = res.error || '校验未通过';
  } catch (e: any) {
    errorMsg.value = e?.message || '校验请求失败';
  }
}

async function reloadCatalog(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminCatalogReload(props.token);
    catHealth.value = res.health;
    statusMsg.value = `热重载成功，当前模板数 ${res.health.templateCount}`;
  } catch (e: any) {
    errorMsg.value = e?.message || '热重载失败';
  }
}

onMounted(() => {
  void refreshAll();
});
</script>
