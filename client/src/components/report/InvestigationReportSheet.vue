<template>
  <div data-ui-panel="true" class="dossier-sheet-backdrop" role="dialog" aria-modal="true">
    <div class="dossier-sheet-scroller">
      <div class="folder-wrap" :class="{ 'anim-settle': playEntrance && isDeath, 'anim-victory-settle': playEntrance && !isDeath }">
        <img class="desk-pencil" src="/assets/ui/dossier/crimsong_pencil.webp" alt="" aria-hidden="true" />
        <img class="desk-stamp-logo" src="/assets/ui/dossier/loonie_stylized.webp" alt="" aria-hidden="true" />

        <!-- Exact AppShell.vue Vintage Black Lacquer & 14K Gold Fountain Pen -->
        <svg class="desk-pen" viewBox="0 0 180 280" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
          <defs>
            <linearGradient id="dossier-rep-pen-barrel" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stop-color="#0f0f12" />
              <stop offset="28%" stop-color="#2e3138" />
              <stop offset="46%" stop-color="#6b7280" />
              <stop offset="62%" stop-color="#141418" />
              <stop offset="100%" stop-color="#08080a" />
            </linearGradient>
            <linearGradient id="dossier-rep-pen-gold" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stop-color="#855a14" />
              <stop offset="35%" stop-color="#fde68a" />
              <stop offset="65%" stop-color="#d49b28" />
              <stop offset="100%" stop-color="#6c450a" />
            </linearGradient>
          </defs>
          <g transform="translate(88, 12) rotate(3)">
            <path d="M0 0 L-11 28 L-8 36 L8 36 L11 28 Z" fill="url(#dossier-rep-pen-gold)" stroke="#5c3b07" stroke-width="1" />
            <path d="M-5 24 Q0 18 5 24 M-6 29 Q0 25 6 29" stroke="#78350f" stroke-width="0.8" opacity="0.65" />
            <line x1="0" y1="2" x2="0" y2="21" stroke="#451a03" stroke-width="1.2" />
            <circle cx="0" cy="21" r="2.2" fill="#451a03" />
            <path d="M-9.5 36 L-12.5 74 L12.5 74 L9.5 36 Z" fill="url(#dossier-rep-pen-barrel)" />
            <rect x="-13.5" y="72" width="27" height="5" rx="1.5" fill="url(#dossier-rep-pen-gold)" />
            <rect x="-13.5" y="79" width="27" height="3" rx="1" fill="url(#dossier-rep-pen-gold)" />
            <path d="M-13 82 L-14.5 224 C-14.5 242, -9 258, 0 262 C9 258, 14.5 242, 14.5 224 L13 82 Z" fill="url(#dossier-rep-pen-barrel)" />
            <rect x="-14" y="224" width="28" height="5" rx="1.5" fill="url(#dossier-rep-pen-gold)" />
            <path d="M12.5 112 L17 112 C18.5 112 19 114 19 117 L18.5 186 C18.5 190 16.5 193 15 193 C13.5 193 12.5 190 12.5 186 Z" fill="url(#dossier-rep-pen-gold)" stroke="#6c450a" stroke-width="0.7" />
            <circle cx="15.7" cy="188" r="2.6" fill="url(#dossier-rep-pen-gold)" />
            <line x1="-5" y1="88" x2="-6" y2="218" stroke="#ffffff" stroke-opacity="0.30" stroke-width="2.2" stroke-linecap="round" />
          </g>
        </svg>

        <article class="sheet">
          <div
            class="stamp-badge"
            :class="{ 'is-victory': report.kind === 'victory', 'is-dissolve': isDissolve, 'anim-slam': playEntrance }"
          >
            {{ stampText }}
          </div>

          <header class="sheet-hdr">
            <div class="eyebrow">
              TEMPORAL ENVOY ARCHIVE // MEMORY REWIND REPORT {{ report.matchId ? `#${report.matchId}` : '' }}
            </div>
            <h1>时空特使 · 记忆回溯调查报告</h1>
          </header>

          <div class="sheet-grid">
            <!-- LEFT COLUMN -->
            <div class="left-col">
              <div class="identity-card">
                <div class="photo-frame">
                  <img :src="`/img/${report.avatar || 'f_0.gif'}`" :alt="report.actorName" />
                </div>
                <div class="id-meta">
                  <div class="row">
                    <span class="k">代号</span>
                    <span class="v">{{ report.actorName }}</span>
                    <TitleBadge
                      :title-id="report.activeTitleId"
                      :name="report.activeTitle"
                      :css-class="report.activeTitleCss"
                      fallback="参展者"
                    />
                  </div>
                  <div class="row">
                    <span class="k">社团</span>
                    <span class="v">{{ report.clubName || '无社团' }}</span>
                  </div>
                  <div class="row">
                    <span class="k">局次</span>
                    <span class="v">
                      <template v-if="report.matchId">#{{ report.matchId }} · </template>{{ modeLabel }}
                    </span>
                  </div>
                </div>
              </div>

              <div class="cause-box" :class="{ 'is-victory': report.kind === 'victory' || isEscape, 'is-dissolve': isDissolve }">
                <div class="lbl">
                  <span>{{ isDeath ? '死因记录' : isEscape ? '逃脱记录' : '终局结局' }}</span>
                  <span class="state-code">{{ codeBadge }}</span>
                </div>
                <div class="txt">{{ report.headline }}</div>
                <div v-if="report.narrative" class="narrative">{{ report.narrative }}</div>
                <div class="sub">{{ causeSubLine }}</div>
              </div>

              <div>
                <div class="sec-hdr">
                  <span>核心调查统计</span>
                  <small>STATS</small>
                </div>
                <div class="metrics-grid">
                  <div class="metric-cell"><span class="mk">存活时长</span><span class="mv">{{ formatElapsedMMSS(report.survivalSec) }}</span></div>
                  <div class="metric-cell"><span class="mk">最终等级</span><span class="mv">Lv.{{ report.level || 1 }}</span></div>
                  <div class="metric-cell"><span class="mk">最高伤害</span><span class="mv is-red">{{ fmtNum(report.maxDamage) }}</span></div>
                  <div class="metric-cell"><span class="mk">推倒 NPC</span><span class="mv">{{ npcKills.total }}</span></div>
                  <div class="metric-cell"><span class="mk">击杀玩家</span><span class="mv">{{ report.playerKills || 0 }}</span></div>
                  <div class="metric-cell"><span class="mk">持有金钱</span><span class="mv">￥{{ report.money || 0 }}</span></div>
                  <div class="metric-cell"><span class="mk">总输出</span><span class="mv">{{ fmtNum(report.damageDealt) }}</span></div>
                  <div class="metric-cell"><span class="mk">总承伤</span><span class="mv">{{ fmtNum(report.damageTaken) }}</span></div>
                </div>
              </div>

              <div>
                <div class="sec-hdr">
                  <span>推倒 NPC 分类明细</span>
                  <small>合计 {{ npcKills.total }}</small>
                </div>
                <div class="npc-cat-grid">
                  <div><span>小兵</span><b>{{ npcKills.minion }}</b></div>
                  <div><span>全息</span><b>{{ npcKills.hologram }}</b></div>
                  <div><span>精英</span><b>{{ npcKills.artisan }}</b></div>
                  <div><span>首领</span><b class="is-boss">{{ npcKills.boss }}</b></div>
                  <div><span>特殊</span><b>{{ npcKills.special }}</b></div>
                </div>
              </div>
            </div>

            <!-- RIGHT COLUMN -->
            <div class="right-col">
              <div>
                <div class="sec-hdr">
                  <span>终局装备与随身包裹</span>
                  <small>EQUIP ×7 · BAG ×6</small>
                </div>
                <table class="dossier-tbl">
                  <thead>
                    <tr>
                      <th>槽位</th>
                      <th>类别</th>
                      <th class="left">名称</th>
                      <th>效</th>
                      <th>耐</th>
                      <th>词条</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="row in loadoutRows"
                      :key="row.key"
                      :class="{ 'is-empty': row.empty, 'is-divider': row.dividerBefore }"
                    >
                      <td class="slot-col">{{ row.slotCode }}</td>
                      <td class="kind-col">{{ row.kindLabel }}</td>
                      <td>{{ row.name }}</td>
                      <td class="num">{{ row.effectText }}</td>
                      <td class="num">{{ row.stackText }}</td>
                      <td class="center">
                        <template v-if="row.flags.length">
                          <span
                            v-for="fl in row.flags"
                            :key="fl.label"
                            class="tag"
                            :class="{ 'is-warn': fl.warn }"
                          >{{ fl.label }}</span>
                        </template>
                        <span v-else>—</span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div class="lower-split">
                <div class="timeline-wrap">
                  <div class="sec-hdr">
                    <span>记忆回溯时间轴</span>
                    <small>NEWS LOG</small>
                  </div>
                  <ul v-if="timelineItems.length" class="timeline">
                    <li
                      v-for="(item, idx) in timelineItems"
                      :key="`${item.elapsedSec}-${idx}`"
                      :class="{ 'is-fatal': item.isFatal }"
                    >
                      <span class="ts">{{ formatElapsedMMSS(item.elapsedSec) }}</span>{{ item.text }}
                    </li>
                  </ul>
                  <div v-else class="timeline-empty">暂无该角色的进行状况电文摘要。</div>
                </div>

                <!-- DEATH-ONLY: Compact square dynamic-height sticky note -->
                <aside
                  v-if="showStickyNote"
                  class="ep-sticky"
                  :class="{ 'anim-slap': playEntrance }"
                >
                  <div class="ep-sticky-bg" aria-hidden="true">
                    <img class="pair-img" src="/assets/ui/dossier/ep_pair_light.png" alt="" />
                  </div>
                  <div class="ep-sticky-scrim" aria-hidden="true"></div>
                  <div class="ep-sticky-head">
                    <span>MEMO // E &amp; P</span>
                    <span>D-{{ report.stateCode || 10 }}</span>
                  </div>
                  <div class="ep-sticky-body">
                    <p
                      v-for="(ln, idx) in report.comments"
                      :key="idx"
                      class="ep-line"
                      :class="ln.who === 'e' ? 'is-e' : 'is-p'"
                    >
                      <span class="code">{{ ln.who === 'e' ? '【Ｅ】' : '【Ｐ】' }}</span>{{ ln.text }}
                    </p>
                  </div>
                </aside>

                <!-- NON-DEATH: Escape Archive Card OR Victory / Dissolve Manifesto Box (NO E/P commentary) -->
                <div
                  v-else-if="isEscape"
                  class="manifesto-box"
                >
                  <div class="manifesto-hdr">
                    <span>独自逃脱 · 归档记录</span>
                    <span class="text-[10px] font-mono opacity-75">ESCAPE</span>
                  </div>
                  <div class="manifesto-readonly">
                    {{ report.narrative || '已通过【E.S.C.A.P.E】孤身脱离虚拟幻境，同一角色本局不可再次入场。' }}
                  </div>
                </div>

                <div
                  v-else
                  class="manifesto-box"
                  :class="{ 'is-dissolve': isDissolve, 'anim-manifesto-glow': playEntrance }"
                >
                  <div class="manifesto-hdr">
                    <span>胜者宣言 · 归档留名</span>
                    <span class="text-[10px] font-mono opacity-75">MAX 120</span>
                  </div>
                  <template v-if="canEdit">
                    <textarea
                      v-model="draftManifesto"
                      maxlength="120"
                      rows="4"
                      placeholder="写下你的胜利留言（将同步至历史优胜榜）…"
                    ></textarea>
                    <div class="manifesto-actions">
                      <span v-if="manifestoSavedMsg" class="manifesto-msg">{{ manifestoSavedMsg }}</span>
                      <span v-else-if="manifestoError" class="manifesto-err">{{ manifestoError }}</span>
                      <button
                        type="button"
                        class="dossier-btn seal"
                        :class="{ 'is-dissolve': isDissolve }"
                        :disabled="savingManifesto"
                        @click="onSaveManifesto"
                      >
                        {{ savingManifesto ? '封缄中…' : '封缄宣言' }}
                      </button>
                    </div>
                  </template>
                  <div v-else class="manifesto-readonly">
                    {{ draftManifesto || report.manifesto || '（该优胜者未留下宣言）' }}
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Action Bar (No meaningless footer footnote) -->
          <div class="sheet-actions">
            <button type="button" class="dossier-btn primary" :disabled="exporting" @click="onDownloadPng">
              {{ exporting ? '正在生成 PNG…' : '下载报告图片 (PNG)' }}
            </button>
            <slot name="actions"></slot>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { buildReportLoadoutRows, formatElapsedMMSS, roomModeShortLabel } from '../../game/reportBuilder';
import { exportInvestigationReportPng } from '../../game/reportExport';
import type { InvestigationReportView } from '../../game/types';
import TitleBadge from '../TitleBadge.vue';

const props = withDefaults(defineProps<{
  report: InvestigationReportView;
  playEntrance?: boolean;
  allowManifestoEdit?: boolean;
  saveManifestoFn?: ((text: string) => Promise<string>) | null;
}>(), {
  playEntrance: false,
  allowManifestoEdit: false,
  saveManifestoFn: null,
});

const exporting = ref(false);
const savingManifesto = ref(false);
const draftManifesto = ref(props.report.manifesto || '');
const manifestoSavedMsg = ref('');
const manifestoError = ref('');

watch(
  () => props.report,
  (rep) => {
    draftManifesto.value = rep.manifesto || '';
    manifestoSavedMsg.value = '';
    manifestoError.value = '';
  },
);

const isDeath = computed(() => props.report.kind === 'death');
const isEscape = computed(() => props.report.kind === 'escape');
const isDissolve = computed(() => props.report.kind === 'dissolve');
const showStickyNote = computed(() => isDeath.value && (props.report.comments?.length ?? 0) > 0);
const canEdit = computed(() => Boolean(!isDeath.value && !isEscape.value && props.allowManifestoEdit && props.report.canEditManifesto && props.report.matchId && props.saveManifestoFn));

const stampText = computed(() => {
  if (isEscape.value) return '独自逃脱 · 归还';
  if (isDissolve.value) return '幻境解离 · 归档';
  if (props.report.kind === 'victory') return '任务达成 · 归还';
  return '已阵亡 · 记忆复原';
});

const codeBadge = computed(() => {
  if (isEscape.value) return 'ESCAPE';
  if (isDeath.value) return `STATE #${props.report.stateCode || 10}`;
  const m = String(props.report.endingType || '').match(/^end(\d+)/i);
  return m ? `END #${m[1]}` : 'ENDED';
});

const modeLabel = computed(() => roomModeShortLabel(props.report.roomMode));

const causeSubLine = computed(() => {
  const parts = [`地点：${props.report.finalMapName || '未知'}`];
  if (props.report.weatherName) parts.push(`天气：${props.report.weatherName}`);
  if (isDeath.value && props.report.killerName) parts.push(`元凶：${props.report.killerName}`);
  if (isDeath.value && props.report.lastWord) parts.push(`遗言：「${props.report.lastWord}」`);
  return parts.join(' · ');
});

const npcKills = computed(() => props.report.npcKills ?? { minion: 0, hologram: 0, artisan: 0, boss: 0, special: 0, total: 0 });
const loadoutRows = computed(() => buildReportLoadoutRows(props.report));
const timelineItems = computed(() => (props.report.timeline ?? []).slice(0, 8));

function fmtNum(v?: number): string {
  return String(v || 0).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
}

async function onDownloadPng(): Promise<void> {
  if (exporting.value) return;
  exporting.value = true;
  try {
    await exportInvestigationReportPng(props.report, { manifestoText: draftManifesto.value });
  } finally {
    exporting.value = false;
  }
}

async function onSaveManifesto(): Promise<void> {
  if (!props.saveManifestoFn || savingManifesto.value) return;
  savingManifesto.value = true;
  manifestoSavedMsg.value = '';
  manifestoError.value = '';
  try {
    const saved = await props.saveManifestoFn(draftManifesto.value.trim());
    draftManifesto.value = saved;
    manifestoSavedMsg.value = '已封缄并同步';
  } catch (e: any) {
    manifestoError.value = e?.message || '保存失败';
  } finally {
    savingManifesto.value = false;
  }
}
</script>

<style scoped>
.dossier-sheet-backdrop {
  position: fixed;
  inset: 0;
  z-index: 55;
  overflow-y: auto;
  background:
    radial-gradient(circle at 50% 42%, rgba(28, 30, 36, 0.38), rgba(8, 10, 14, 0.88) 74%),
    url('/img/PB.gif') repeat,
    #111419;
  color: #1e1b18;
}
.dossier-sheet-scroller {
  min-height: 100%;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 28px 18px 44px;
}
.folder-wrap {
  position: relative;
  width: 100%;
  max-width: 1060px;
  padding: 22px 26px 26px;
  background: url('/assets/ui/dossier/kraft_tile.webp') repeat, #c9b28a;
  border: 1.5px solid #6f5b3a;
  box-shadow: 0 26px 60px rgba(0, 0, 0, 0.65), inset 0 1px 0 rgba(255, 248, 226, 0.45);
}
.desk-pencil {
  position: absolute;
  left: -34px;
  bottom: 24px;
  width: 132px;
  transform: rotate(-18deg);
  pointer-events: none;
  filter: drop-shadow(3px 5px 6px rgba(0, 0, 0, 0.35));
  z-index: 8;
}
.desk-stamp-logo {
  position: absolute;
  right: 36px;
  top: -12px;
  width: 68px;
  opacity: 0.72;
  transform: rotate(9deg);
  pointer-events: none;
  z-index: 8;
}
.desk-pen {
  position: absolute;
  right: -28px;
  bottom: -14px;
  width: 112px;
  transform: rotate(22deg);
  pointer-events: none;
  filter: drop-shadow(4px 8px 10px rgba(0, 0, 0, 0.45));
  z-index: 9;
}
.sheet {
  position: relative;
  background: url('/assets/ui/dossier/paper_tile.webp') repeat, #f6f1e6;
  border: 3px double #23201c;
  padding: 22px 26px 20px;
  box-shadow: 0 6px 18px rgba(35, 32, 28, 0.22);
}
.stamp-badge {
  position: absolute;
  right: 26px;
  top: 18px;
  padding: 5px 14px;
  border: 3px double #b91c1c;
  color: #b91c1c;
  background: rgba(246, 241, 230, 0.85);
  font-family: var(--dossier-font-head, 'Songti SC', serif);
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.08em;
  transform: rotate(-7deg);
  z-index: 5;
}
.stamp-badge.is-victory { border-color: #166534; color: #166534; }
.stamp-badge.is-dissolve { border-color: #0369a1; color: #0369a1; }
.sheet-hdr {
  text-align: center;
  border-bottom: 2px solid #23201c;
  padding-bottom: 10px;
  margin-bottom: 16px;
}
.eyebrow {
  font-family: ui-monospace, Menlo, Consolas, monospace;
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: #766d60;
}
.sheet-hdr h1 {
  margin: 4px 0 0;
  font-family: var(--dossier-font-head, 'Songti SC', serif);
  font-size: 25px;
  letter-spacing: 0.08em;
  color: #1e1b18;
}
.sheet-grid {
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 18px;
  align-items: start;
}
@media (max-width: 860px) {
  .sheet-grid { grid-template-columns: 1fr; }
  .desk-pencil, .desk-pen, .desk-stamp-logo { display: none; }
}
.left-col, .right-col { display: flex; flex-direction: column; gap: 12px; }
.identity-card { display: flex; gap: 12px; align-items: flex-start; }
.photo-frame {
  width: 96px;
  height: 96px;
  flex-shrink: 0;
  background: #fffdf8;
  border: 1px solid rgba(35, 32, 28, 0.35);
  padding: 4px;
}
.photo-frame img { width: 100%; height: 100%; object-fit: cover; display: block; }
.id-meta { display: flex; flex-direction: column; gap: 4px; font-family: 'FangSong', 'Songti SC', serif; font-size: 13.5px; }
.id-meta .row { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 6px; }
.id-meta .k { color: #766d60; font-family: sans-serif; font-size: 11px; }
.id-meta .v { font-weight: 700; color: #1e1b18; }
.cause-box {
  padding: 8px 11px;
  border: 1px solid rgba(185, 28, 28, 0.5);
  border-left: 4px solid #b91c1c;
  background: rgba(185, 28, 28, 0.06);
  font-family: 'FangSong', 'Songti SC', serif;
}
.cause-box.is-victory { border-color: rgba(22, 101, 52, 0.5); border-left-color: #166534; background: rgba(22, 101, 52, 0.06); }
.cause-box.is-dissolve { border-color: rgba(3, 105, 161, 0.5); border-left-color: #0369a1; background: rgba(3, 105, 161, 0.06); }
.cause-box .lbl {
  display: flex;
  justify-content: space-between;
  font-family: sans-serif;
  font-size: 11px;
  font-weight: 700;
  color: #991b1b;
}
.cause-box.is-victory .lbl { color: #166534; }
.cause-box.is-dissolve .lbl { color: #0369a1; }
.cause-box .txt { font-family: var(--dossier-font-head, 'Songti SC', serif); font-size: 15.5px; color: #991b1b; margin: 2px 0; }
.cause-box.is-victory .txt { color: #166534; }
.cause-box.is-dissolve .txt { color: #0369a1; }
.cause-box .narrative { font-size: 12.5px; line-height: 1.5; white-space: pre-line; margin: 4px 0; }
.cause-box .sub { font-size: 11px; color: #4d463c; border-top: 1px dashed rgba(35, 32, 28, 0.25); padding-top: 4px; margin-top: 4px; }
.sec-hdr {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 8px;
  background: #ece5d6;
  border: 1px solid #23201c;
  font-family: var(--dossier-font-head, 'Songti SC', serif);
  font-size: 12.5px;
}
.sec-hdr small { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 10px; color: #766d60; }
.metrics-grid { display: grid; grid-template-columns: 1fr 1fr; border: 1px solid #23201c; border-top: none; background: rgba(255, 253, 248, 0.6); }
.metric-cell {
  display: flex;
  justify-content: space-between;
  padding: 6px 9px;
  border-right: 1px dashed #c6beae;
  border-bottom: 1px dashed #c6beae;
  font-size: 12px;
}
.metric-cell:nth-child(2n) { border-right: none; }
.metric-cell:nth-last-child(-n + 2) { border-bottom: none; }
.metric-cell .mk { color: #4d463c; }
.metric-cell .mv { font-family: ui-monospace, Menlo, Consolas, monospace; font-weight: 700; }
.metric-cell .mv.is-red { color: #991b1b; }
.npc-cat-grid { display: grid; grid-template-columns: repeat(5, 1fr); border: 1px solid #23201c; border-top: none; background: rgba(255, 253, 248, 0.6); text-align: center; }
.npc-cat-grid div { padding: 5px 2px; border-right: 1px dashed #c6beae; font-size: 10.5px; }
.npc-cat-grid div:last-child { border-right: none; }
.npc-cat-grid span { display: block; color: #766d60; }
.npc-cat-grid b { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 13px; }
.npc-cat-grid b.is-boss { color: #991b1b; }
table.dossier-tbl { width: 100%; border-collapse: collapse; border: 1px solid #23201c; border-top: none; background: rgba(255, 253, 248, 0.62); font-size: 12px; }
table.dossier-tbl th { background: rgba(236, 229, 214, 0.78); font-size: 11px; padding: 4px 6px; border-bottom: 1.5px solid #23201c; border-right: 1px dashed #c6beae; }
table.dossier-tbl th.left { text-align: left; }
table.dossier-tbl td { padding: 3.5px 6px; border-bottom: 1px dashed #c6beae; border-right: 1px dashed #c6beae; }
table.dossier-tbl tr.is-divider td { border-top: 1.5px solid rgba(35, 32, 28, 0.45); }
table.dossier-tbl tr.is-empty td { color: #766d60; font-style: italic; }
table.dossier-tbl td.slot-col { width: 42px; text-align: center; font-family: ui-monospace, Menlo, Consolas, monospace; font-weight: 700; background: rgba(236, 229, 214, 0.34); }
table.dossier-tbl td.kind-col { width: 54px; text-align: center; font-size: 11px; color: #4d463c; }
table.dossier-tbl td.num { text-align: center; font-family: ui-monospace, Menlo, Consolas, monospace; }
table.dossier-tbl td.center { text-align: center; white-space: nowrap; }
.tag { display: inline-block; padding: 0 4px; margin: 0 1px; font-size: 10px; border: 1px solid #c6beae; background: #ece5d6; color: #4d463c; }
.tag.is-warn { border-color: rgba(180, 83, 9, 0.45); color: #b45309; background: #fef3c7; }
.lower-split { display: flex; gap: 16px; align-items: flex-start; }
@media (max-width: 680px) { .lower-split { flex-direction: column; } }
.timeline-wrap { flex: 1; min-width: 0; }
.timeline { list-style: none; margin: 0; padding: 8px 10px 6px 20px; border: 1px solid #23201c; border-top: none; background: rgba(255, 253, 248, 0.5); font-family: 'FangSong', 'Songti SC', serif; font-size: 12.5px; line-height: 1.5; }
.timeline li { position: relative; padding: 2.5px 0 2.5px 8px; }
.timeline li::before { content: ''; position: absolute; left: -10px; top: 9px; width: 6px; height: 6px; border-radius: 50%; background: #4d463c; }
.timeline li.is-fatal { color: #991b1b; font-weight: 700; }
.timeline li.is-fatal::before { background: #b91c1c; }
.timeline .ts { font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 11px; color: #766d60; margin-right: 6px; }
.timeline-empty { border: 1px solid #23201c; border-top: none; background: rgba(255, 253, 248, 0.5); padding: 14px 12px; font-size: 12px; color: #766d60; }
.ep-sticky {
  position: relative;
  width: 242px;
  min-height: 242px;
  height: auto;
  flex-shrink: 0;
  transform: rotate(-2.4deg);
  background: repeating-linear-gradient(180deg, transparent 0 21px, rgba(160, 140, 100, 0.22) 22px), linear-gradient(160deg, #fffbe2 0%, #fbf1bd 58%, #f2e29c 100%);
  border: 1px solid rgba(154, 128, 56, 0.45);
  box-shadow: 0 8px 18px rgba(32, 24, 10, 0.28);
  padding: 18px 12px 14px;
  overflow: hidden;
}
.ep-sticky::before {
  content: '';
  position: absolute;
  top: -8px;
  left: 50%;
  transform: translateX(-50%) rotate(1.5deg);
  width: 68px;
  height: 18px;
  background: rgba(232, 224, 200, 0.72);
  border-left: 1px solid rgba(120, 110, 90, 0.25);
  border-right: 1px solid rgba(120, 110, 90, 0.25);
  z-index: 4;
}
.ep-sticky-bg { position: absolute; inset: 0; overflow: hidden; pointer-events: none; z-index: 1; }
.ep-sticky-bg img.pair-img {
  position: absolute;
  width: 156%;
  height: auto;
  left: -57%;
  top: -75px;
  max-width: none;
  opacity: 0.5;
  filter: saturate(0.84) contrast(0.95);
  mix-blend-mode: multiply;
}
.ep-sticky-scrim { position: absolute; inset: 0; background: rgba(255, 251, 226, 0.34); z-index: 2; pointer-events: none; }
.ep-sticky-head { position: relative; z-index: 3; display: flex; justify-content: space-between; font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 10px; font-weight: 700; color: rgba(88, 69, 32, 0.78); margin-bottom: 6px; }
.ep-sticky-body { position: relative; z-index: 3; display: flex; flex-direction: column; gap: 6px; }
.ep-line { margin: 0; line-height: 1.38; text-shadow: 0 0 3px rgba(255, 251, 226, 0.9); }
.ep-line.is-e { color: #9e0e0e; font-family: 'STXingkai', 'FZShuti', 'KaiTi', serif; font-size: 15.5px; font-weight: 600; }
.ep-line.is-p { color: #0f3287; font-family: 'DFKai-SB', 'STKaiti', 'KaiTi', serif; font-size: 13.5px; font-weight: 700; }
.ep-line .code { font-weight: 800; margin-right: 2px; }
.manifesto-box {
  width: 242px;
  min-height: 190px;
  flex-shrink: 0;
  border: 1.5px dashed rgba(22, 101, 52, 0.55);
  background: rgba(220, 252, 231, 0.32);
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.manifesto-box.is-dissolve { border-color: rgba(3, 105, 161, 0.55); background: rgba(224, 242, 254, 0.36); }
.manifesto-hdr { display: flex; justify-content: space-between; align-items: center; color: #166534; font-family: var(--dossier-font-head, 'Songti SC', serif); font-size: 12.5px; font-weight: 700; }
.manifesto-box.is-dissolve .manifesto-hdr { color: #0369a1; }
.manifesto-box textarea { width: 100%; border: 1px solid rgba(35, 32, 28, 0.3); background: rgba(255, 253, 248, 0.85); padding: 6px; font-size: 12.5px; font-family: 'STKaiti', 'KaiTi', serif; resize: vertical; color: #1e1b18; }
.manifesto-actions { display: flex; justify-content: flex-end; align-items: center; gap: 8px; }
.manifesto-msg { font-size: 11px; color: #166534; font-weight: 700; }
.manifesto-err { font-size: 11px; color: #b91c1c; font-weight: 700; }
.manifesto-readonly { font-family: 'STKaiti', 'KaiTi', serif; font-size: 13.5px; line-height: 1.6; color: #1e1b18; white-space: pre-wrap; }
.sheet-actions { margin-top: 16px; padding-top: 12px; border-top: 1.5px solid #23201c; display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 8px; }
.dossier-btn,
.sheet-actions :deep(.dossier-btn) { padding: 6px 14px; border: 1px solid #23201c; background: #ece5d6; color: #1e1b18; font-size: 12px; font-weight: 700; cursor: pointer; }
.dossier-btn:hover:not(:disabled),
.sheet-actions :deep(.dossier-btn:hover:not(:disabled)) { background: #e0d6c2; }
.dossier-btn:disabled,
.sheet-actions :deep(.dossier-btn:disabled) { opacity: 0.55; cursor: not-allowed; }
.dossier-btn.primary { background: #23201c; color: #f6f1e6; }
.dossier-btn.seal { background: #166534; border-color: #14532d; color: #f0fdf4; padding: 4px 10px; }
.dossier-btn.seal.is-dissolve { background: #0369a1; border-color: #075985; color: #f0f9ff; }
.anim-settle { animation: sheetRise 0.42s cubic-bezier(0.22, 1, 0.36, 1) both; }
.anim-victory-settle { animation: sheetRise 0.46s cubic-bezier(0.22, 1, 0.36, 1) both; }
.anim-slam { animation: stampSlam 0.34s 0.24s cubic-bezier(0.2, 1.5, 0.4, 1) both; }
.anim-slap { animation: stickySlap 0.3s 0.42s ease-out both; }
@keyframes sheetRise { from { opacity: 0; transform: translateY(20px) scale(0.985); } to { opacity: 1; transform: translateY(0) scale(1); } }
@keyframes stampSlam { from { opacity: 0; transform: rotate(-18deg) scale(1.6); } to { opacity: 1; transform: rotate(-7deg) scale(1); } }
@keyframes stickySlap { from { opacity: 0; transform: rotate(4deg) scale(1.1); } to { opacity: 1; transform: rotate(-2.4deg) scale(1); } }
</style>
