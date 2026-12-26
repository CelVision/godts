<template>
  <div class="space-y-4">
    <div class="subtitle2 border-b border-[#2e5946] pb-1">ACFUN 大逃杀 2D · 调查员基础玩法指南</div>

    <!-- Anchor Quick Jump -->
    <div class="flex flex-wrap gap-1.5 text-xs">
      <a href="#help-intro-flow" class="dts-classic-btn">1. 基础流程</a>
      <a href="#help-intro-keys" class="dts-classic-btn">2. 实时键位</a>
      <a href="#help-intro-clubs" class="dts-classic-btn">3. 六系社团</a>
      <a href="#help-intro-rooms" class="dts-classic-btn">4. 大小房与结局</a>
      <a href="#help-intro-stances" class="dts-classic-btn">5. 姿态与状态</a>
      <a href="#help-intro-weathers" class="dts-classic-btn">6. 天气修正表</a>
      <a href="#help-intro-flags" class="dts-classic-btn">7. 属性代码速查</a>
    </div>

    <!-- 1. Basic Flow -->
    <section id="help-intro-flow" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">一、基础流程与世界机制</div>
      <p class="text-[13px] leading-relaxed">
        ACFUN大逃杀 2D 将原版多区探索、补给合成、禁区推进、社团专精与 NPC 首领对抗重构为 <b>30Hz 实时 90m×90m 环形拓扑 2D 动作战场</b>。
        玩家作为时空特使降临虚拟幻境，在不断收窄的安全区之间传送搜刮、打造武器、提升等级并迎战红暮、三女主等核心首领，或与场上其他参战者展开 PvPvE 博弈。
      </p>
      <div class="text-xs leading-relaxed space-y-1 text-slate-300">
        <div>• <b>环形边界与视野遮蔽</b>：每张地图东西、南北边界互通；室内建筑墙体、草丛与烟雾会真实遮蔽双方射线视野。</div>
        <div>• <b>生命体征与负伤</b>：受击可能造成头/胸/腕/足永久部位伤（降低命中/攻防/移动），元素属性武器可能附加中毒、烧伤、冻结、麻痹、混乱异常，需用解毒剂/绷带或特定道具解除。</div>
        <div>• <b>等级与技能点</b>：击杀 NPC 或玩家获得经验升级，每级自动提升基础属性并获赠技能点，用于升级社团主动技、被动与终极技能。</div>
      </div>
    </section>

    <!-- 2. Controls -->
    <section id="help-intro-keys" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">二、实时操作键位与战术终端</div>
      <div class="overflow-x-auto">
        <table class="dts-table w-full text-center">
          <tbody>
            <tr><td class="b1" colspan="4">默认按键与交互总览（Neo 可按 Esc 在「按键绑定」中改键）</td></tr>
            <tr>
              <td class="b2 whitespace-nowrap">移动与姿态</td>
              <td class="b3 text-left">WASD / 方向键移动，Ctrl 切换姿态，Space / Shift 位移。疾跑和潜行需按住。</td>
              <td class="b2 whitespace-nowrap">普攻与连段</td>
              <td class="b3 text-left">鼠标左键 / J 普攻（殴蓄力 / 投长按抛物 / 射狙开镜瞄准 / 灵符幕切换）</td>
            </tr>
            <tr>
              <td class="b2 whitespace-nowrap">社团技能</td>
              <td class="b3 text-left">E 使用战术技，如偏折、烟雾弹。Z / X / C 使用社团技能，未选分支时会打开对应路线。</td>
              <td class="b2 whitespace-nowrap">换弹与起爆</td>
              <td class="b3 text-left">Q 切换主副武器，R 换弹，滚轮切换复合武器模组。战场内右键引爆已部署的爆炸物。</td>
            </tr>
            <tr>
              <td class="b2 whitespace-nowrap">搜刮与终端</td>
              <td class="b3 text-left">F 交互、开箱或拾取。Tab 开关战术终端，Neo 按 M 开关传送地图。2～7 使用背包物品。</td>
              <td class="b2 whitespace-nowrap">快捷操作</td>
              <td class="b3 text-left">单击使用背包物品，右键查看更多操作。战场单击拾取，整备页单击查看、双击拾取，也可拖动换位或合并。L 锁定或释放光标。Neo 按 Enter 聊天，Esc 收起当前面板。</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- 3. Clubs -->
    <section id="help-intro-clubs" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">三、社团体系与武器匹配（实时配置）</div>
      <div v-if="loadingClubs" class="text-xs grey py-2">正在同步社团配置...</div>
      <div v-else class="overflow-x-auto">
        <table class="dts-table w-full text-center">
          <thead>
            <tr>
              <td class="b1" colspan="5">社团一览（进场后在技能页预览并确认加入）</td>
            </tr>
            <tr>
              <td class="b2">社团名称</td>
              <td class="b2">定位层级</td>
              <td class="b2">主修系别</td>
              <td class="b2">身法 / 主动</td>
              <td class="b2">核心特性说明</td>
            </tr>
          </thead>
          <tbody>
            <tr v-for="club in clubs" :key="club.id">
              <td class="b3 yellow b whitespace-nowrap">{{ club.name }}</td>
              <td class="b3 whitespace-nowrap">{{ clubTierLabel(club.tier) }}</td>
              <td class="b3 clan whitespace-nowrap">{{ club.primaryWeaponKey || '全系' }}</td>
              <td class="b3 text-xs">{{ club.mobility?.name || '-' }} / {{ club.active?.name || '无' }}</td>
              <td class="b3 text-left text-xs">{{ club.summary || club.passive?.description || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- 4. Rooms & Endings -->
    <section id="help-intro-rooms" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">四、房间制式、禁区规则与七大结局</div>
      <div class="text-xs leading-relaxed space-y-1.5 text-slate-300">
        <div>• <b class="evergreen">常驻公共大房间（35 图全量）</b>：每 <b>30 分钟</b>新增 3 处禁区；第 3 禁起进入<b>停激活与连斗阶段</b>（强制散队、关闭自动躲避禁区并禁止新玩家进场）；终局后间隔 <b>5 分钟</b>自动重开下一回。</div>
        <div>• <b class="clan">玩家自建小房间（11 图快速）</b>：每 <b>10 分钟</b>推进禁区；第 3 禁全封闭触发强制结算，终局后自动解散。</div>
        <div>• <b class="yellow">七种终局路线</b>：
          <code>end1</code> 全灭 / 封禁超时 ·
          <code>end2</code> 最后幸存 ·
          <code>end3</code> 游戏解除钥匙（击杀幻影执行官/Dark Force） ·
          <code>end4</code> 无人参战 ·
          <code>end5</code> 奇怪的按钮（核爆终局） ·
          <code>end6</code> GM 中止 ·
          <code>end7</code> 幻境解离（大房间使用『C.H.A.O.S』与『G.A.M.E.O.V.E.R』）。
        </div>
      </div>
    </section>

    <!-- 5. Stances -->
    <section id="help-intro-stances" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">五、战术姿态倍率表（Ctrl 切换）</div>
      <div v-if="mathData" class="overflow-x-auto">
        <table class="dts-table w-full text-center">
          <thead>
            <tr>
              <td class="b2">姿态名称</td>
              <td class="b2">移动倍率</td>
              <td class="b2">攻击倍率</td>
              <td class="b2">防御倍率</td>
            </tr>
          </thead>
          <tbody>
            <tr v-for="st in stanceList" :key="st.id">
              <td class="b3 yellow b">{{ st.label }}</td>
              <td class="b3 font-mono">{{ (st.moveSpeedMult * 100).toFixed(0) }}%</td>
              <td class="b3 font-mono">{{ (st.attackMult * 100).toFixed(0) }}%</td>
              <td class="b3 font-mono">{{ (st.defenseMult * 100).toFixed(0) }}%</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- 6. Weathers -->
    <section id="help-intro-weathers" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">六、19 种战场天气修正表</div>
      <div v-if="mathData" class="overflow-x-auto">
        <table class="dts-table w-full text-center text-xs">
          <thead>
            <tr>
              <td class="b2">天气名称</td>
              <td class="b2">攻击修正</td>
              <td class="b2">防御修正</td>
              <td class="b2">视野倍率</td>
              <td class="b2">先制/隐蔽/发现修正</td>
            </tr>
          </thead>
          <tbody>
            <tr v-for="w in mathData.weathers" :key="w.id">
              <td class="b3 yellow b">{{ w.name }}</td>
              <td class="b3 font-mono">{{ w.attMod >= 0 ? `+${w.attMod}%` : `${w.attMod}%` }}</td>
              <td class="b3 font-mono">{{ w.defMod >= 0 ? `+${w.defMod}%` : `${w.defMod}%` }}</td>
              <td class="b3 font-mono">{{ (w.visionMult * 100).toFixed(0) }}%</td>
              <td class="b3 font-mono">{{ w.activeMod }} / {{ w.hideMod }} / {{ w.findMod }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- 7. Flag Labels -->
    <section id="help-intro-flags" class="space-y-2">
      <div class="subtitle2 border-b border-[#2e5946] pb-1">七、装备与武器属性代码速查</div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
        <div
          v-for="(desc, code) in flagLabels"
          :key="code"
          class="p-2 bg-[#101318] border border-[#2c3342] flex items-start gap-2"
        >
          <span class="font-mono font-bold yellow px-1.5 py-0.5 border border-[#3a4254] shrink-0">{{ code }}</span>
          <span class="leading-snug">{{ desc }}</span>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { getClubsCatalog, getConfigCombatMath, getConfigItems } from '../../game/configCache';
import type { ClubInfoSummary, ConfigCombatMathResponse } from '../../game/types';

const clubs = ref<ClubInfoSummary[]>([]);
const loadingClubs = ref(true);
const mathData = ref<ConfigCombatMathResponse | null>(null);
const flagLabels = ref<Record<string, string>>({});

const stanceList = computed(() => {
  const s = mathData.value?.combatMath.stances;
  return s ? Object.values(s) : [];
});

function clubTierLabel(tier?: string): string {
  switch (tier) {
    case 'base': return '基础六系';
    case 'advanced': return '上级社团';
    case 'special': return '特殊社团';
    default: return '基础';
  }
}

onMounted(async () => {
  try {
    const [clubsRes, mathRes, itemsRes] = await Promise.all([
      getClubsCatalog(),
      getConfigCombatMath(),
      getConfigItems(),
    ]);
    clubs.value = clubsRes.clubs ?? [];
    mathData.value = mathRes;
    flagLabels.value = itemsRes.flagLabels ?? {};
  } catch {
    // fallback handled by empty state
  } finally {
    loadingClubs.value = false;
  }
});
</script>
