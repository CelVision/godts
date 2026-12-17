<template>
  <div class="space-y-4">
    <div class="subtitle2 border-b border-[#2e5946] pb-1">ACFUN大逃杀 2D 战斗伤害预估计算器（对齐 Go 服务端公式）</div>

    <div v-if="loading" class="text-xs grey py-6 text-center">正在加载战斗数学常数与武器动作配置...</div>

    <template v-else-if="mathData">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 text-xs">
        <!-- Attacker Panel -->
        <table class="dts-table w-full">
          <tbody>
            <tr><td class="b1" colspan="2">进攻方参数</td></tr>
            <tr>
              <td class="b2 w-36">基础攻击力</td>
              <td class="b3"><input v-model.number="form.baseAtt" type="number" min="1" class="w-28 px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]" /></td>
            </tr>
            <tr>
              <td class="b2">武器档案与子类</td>
              <td class="b3">
                <select v-model="form.weaponProfileKey" class="w-full px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]">
                  <option v-for="p in mathData.weaponProfiles" :key="p.key" :value="p.key">
                    [{{ p.kind }}] {{ p.name }} (攻速系数 {{ p.cycleNorm.toFixed(2) }}x / 射程 {{ p.rangeM }}m)
                  </option>
                </select>
              </td>
            </tr>
            <tr>
              <td class="b2">武器效果值 (效)</td>
              <td class="b3 flex items-center gap-2 flex-wrap">
                <input v-model.number="form.weaponEffect" type="number" min="0" class="w-24 px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]" :disabled="form.isUnarmed || form.isGunButt" />
                <label class="inline-flex items-center gap-1 cursor-pointer"><input v-model="form.isUnarmed" type="checkbox" /> 空手殴打(WN)</label>
                <label class="inline-flex items-center gap-1 cursor-pointer"><input v-model="form.isGunButt" type="checkbox" /> 枪托近战</label>
                <label class="inline-flex items-center gap-1 cursor-pointer"><input v-model="form.isInfiniteMelee" type="checkbox" /> 无限耐久近战(×0.75)</label>
              </td>
            </tr>
            <tr v-if="effectiveWeaponKey === 'WF'">
              <td class="b2">灵系 SP 释放比例</td>
              <td class="b3 flex items-center gap-2">
                <input v-model.number="form.wfSpFactor" type="range" min="0.5" max="1" step="0.05" />
                <span class="font-mono yellow">{{ (form.wfSpFactor * 100).toFixed(0) }}%</span>
              </td>
            </tr>
            <tr>
              <td class="b2">对应武器熟练度</td>
              <td class="b3"><input v-model.number="form.weaponSkill" type="number" min="0" class="w-28 px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]" /></td>
            </tr>
            <tr>
              <td class="b2">进攻方姿态 / 地图 / 天气</td>
              <td class="b3 space-y-1.5">
                <div class="flex flex-wrap gap-1.5">
                  <select v-model="form.attStance" class="px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]">
                    <option v-for="st in stanceList" :key="st.id" :value="st.id">{{ st.label }}</option>
                  </select>
                  <select v-model.number="form.weatherId" class="px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]">
                    <option v-for="w in mathData.weathers" :key="w.id" :value="w.id">{{ w.name }} (攻{{ fmtSigned(w.attMod) }}/防{{ fmtSigned(w.defMod) }})</option>
                  </select>
                </div>
                <select v-model.number="form.mapId" class="w-full px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]">
                  <option v-for="m in mapOptions" :key="m.id" :value="m.id">[{{ m.id }}] {{ m.name }} (攻{{ fmtSigned(m.attackMod) }}/防{{ fmtSigned(m.defendMod) }})</option>
                </select>
              </td>
            </tr>
            <tr>
              <td class="b2">武器词条</td>
              <td class="b3 flex flex-wrap gap-x-2.5 gap-y-1">
                <label v-for="fl in weaponFlagChoices" :key="fl.code" class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.weaponFlags" type="checkbox" :value="fl.code" /> {{ fl.label }}
                </label>
              </td>
            </tr>
            <tr>
              <td class="b2">进攻方伤病/异常</td>
              <td class="b3 flex flex-wrap gap-x-2.5 gap-y-1">
                <label v-for="inj in INJURY_LABELS" :key="inj.code" class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.attInjuries" type="checkbox" :value="inj.code" /> {{ inj.name }}
                </label>
                <label v-for="ail in AILMENT_LABELS" :key="ail.code" class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.attAilments" type="checkbox" :value="ail.code" /> {{ ail.name }}
                </label>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Defender Panel -->
        <table class="dts-table w-full">
          <tbody>
            <tr><td class="b1" colspan="2">受击方参数</td></tr>
            <tr>
              <td class="b2 w-36">基础防御力</td>
              <td class="b3"><input v-model.number="form.baseDef" type="number" min="0" class="w-28 px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]" /></td>
            </tr>
            <tr>
              <td class="b2">防具总防御 (体/头/腕/足)</td>
              <td class="b3"><input v-model.number="form.armorDef" type="number" min="0" class="w-28 px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]" /></td>
            </tr>
            <tr>
              <td class="b2">受击方最大生命 (影响重枪)</td>
              <td class="b3"><input v-model.number="form.targetMaxHp" type="number" min="1" class="w-28 px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]" /></td>
            </tr>
            <tr>
              <td class="b2">受击方姿态</td>
              <td class="b3">
                <select v-model="form.defStance" class="px-2 py-0.5 border border-[#3a4254] bg-[#0d1017]">
                  <option v-for="st in stanceList" :key="st.id" :value="st.id">{{ st.label }}</option>
                </select>
              </td>
            </tr>
            <tr>
              <td class="b2">防具减伤词条</td>
              <td class="b3 flex flex-wrap gap-x-2.5 gap-y-1">
                <label v-for="fl in armorFlagChoices" :key="fl.code" class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.armorFlags" type="checkbox" :value="fl.code" /> {{ fl.label }}
                </label>
                <label class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.damageControlActive" type="checkbox" /> 伤害控制 (h)
                </label>
              </td>
            </tr>
            <tr>
              <td class="b2">受击方伤病/异常</td>
              <td class="b3 flex flex-wrap gap-x-2.5 gap-y-1">
                <label v-for="inj in INJURY_LABELS" :key="inj.code" class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.defInjuries" type="checkbox" :value="inj.code" /> {{ inj.name }}
                </label>
                <label v-for="ail in AILMENT_LABELS" :key="ail.code" class="inline-flex items-center gap-1 cursor-pointer">
                  <input v-model="form.defAilments" type="checkbox" :value="ail.code" /> {{ ail.name }}
                </label>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Result Banner -->
      <table class="dts-table w-full text-xs">
        <tbody>
          <tr><td class="b1" colspan="4">单次命中伤害预估结果（不含额外社团主动技倍率）</td></tr>
          <tr>
            <td class="b2">有效攻防比</td>
            <td class="b3 font-mono">{{ result.baseAttEff }} / {{ result.baseDefEff }}</td>
            <td class="b2">命中系数 / 攻速系数</td>
            <td class="b3 font-mono">{{ (result.hitRatio * 100).toFixed(1) }}% · {{ result.cycleNorm.toFixed(2) }}×</td>
          </tr>
          <tr>
            <td class="b2">物理伤害区间</td>
            <td class="b3 font-mono yellow">{{ result.physMin }} ~ {{ result.physMax }}（期望 {{ result.physAvg }}）</td>
            <td class="b2">属性伤害区间</td>
            <td class="b3 font-mono evergreen">{{ result.elemMin }} ~ {{ result.elemMax }}（期望 {{ result.elemAvg }}）</td>
          </tr>
          <tr>
            <td class="b1" colspan="4">
              预期单次总伤害：
              <span class="yellow text-base font-mono mx-1">{{ result.totalMin }} ~ {{ result.totalMax }}</span>
              点（期望均值 <span class="evergreen font-mono">{{ result.totalAvg }}</span> 点）
            </td>
          </tr>
        </tbody>
      </table>

      <div v-if="result.notes.length" class="p-2.5 bg-[#101318] border border-[#2c3342] text-xs space-y-1">
        <div class="clan b">触发机制与折算说明：</div>
        <div v-for="(note, ni) in result.notes" :key="ni" class="grey">• {{ note }}</div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { getConfigCombatMath, getConfigMaps } from '../../game/configCache';
import type { ConfigCombatMathResponse, EncyclopediaMapEntry } from '../../game/types';
import { AILMENT_LABELS, INJURY_LABELS, estimateCombatDamage } from './combatCalc';

const loading = ref(true);
const mathData = ref<ConfigCombatMathResponse | null>(null);
const maps = ref<EncyclopediaMapEntry[]>([]);

const form = reactive({
  baseAtt: 120,
  weaponProfileKey: 'WK',
  weaponEffect: 80,
  weaponSkill: 60,
  isUnarmed: false,
  isGunButt: false,
  isInfiniteMelee: false,
  wfSpFactor: 1.0,
  attStance: 'combat',
  weatherId: 0,
  mapId: 0,
  attInjuries: [] as string[],
  attAilments: [] as string[],
  weaponFlags: [] as string[],
  baseDef: 80,
  armorDef: 60,
  targetMaxHp: 400,
  defStance: 'combat',
  defInjuries: [] as string[],
  defAilments: [] as string[],
  armorFlags: [] as string[],
  damageControlActive: false,
});

const weaponFlagChoices = [
  { code: 'u', label: '火焰(u)' },
  { code: 'i', label: '冻气(i)' },
  { code: 'p', label: '带毒(p)' },
  { code: 'e', label: '电击(e)' },
  { code: 'w', label: '音波(w)' },
  { code: 'd', label: '爆炸(d)' },
  { code: 'n', label: '物穿(n)' },
  { code: 'y', label: '属穿(y)' },
  { code: 'N', label: '冲击(N)' },
  { code: '+', label: '技抽(+)' },
  { code: '*', label: '魂抽(*)' },
  { code: '-', label: '心抽(-)' },
];

const armorFlagChoices = [
  { code: 'A', label: '全物理减半(A)' },
  { code: 'a', label: '全属性减半(a)' },
  { code: 'B', label: '物抹消(B)' },
  { code: 'b', label: '属抹消(b)' },
  { code: 'P', label: '防殴(P)' },
  { code: 'K', label: '防斩(K)' },
  { code: 'G', label: '防弹(G)' },
  { code: 'C', label: '防投(C)' },
  { code: 'D', label: '防爆(D)' },
  { code: 'F', label: '防灵(F)' },
  { code: 'q', label: '防毒(q)' },
  { code: 'U', label: '防火(U)' },
  { code: 'I', label: '防冰(I)' },
  { code: 'E', label: '防电(E)' },
  { code: 'W', label: '防音(W)' },
];

const stanceList = computed(() => Object.values(mathData.value?.combatMath.stances ?? {}));
const mapOptions = computed(() => maps.value.filter((m) => m.id !== 99).sort((a, b) => a.id - b.id));

const effectiveWeaponKey = computed(() => {
  if (form.isUnarmed) return 'WN';
  if (form.isGunButt) return 'WP';
  const prof = mathData.value?.weaponProfiles.find((p) => p.key === form.weaponProfileKey);
  return prof?.kind || form.weaponProfileKey;
});

const result = computed(() => {
  if (!mathData.value) {
    return {
      baseAttEff: 0,
      baseDefEff: 0,
      hitRatio: 1,
      cycleNorm: 1,
      physMin: 0,
      physAvg: 0,
      physMax: 0,
      elemMin: 0,
      elemAvg: 0,
      elemMax: 0,
      totalMin: 0,
      totalAvg: 0,
      totalMax: 0,
      notes: [] as string[],
    };
  }
  return estimateCombatDamage(mathData.value, {
    ...form,
    weaponKey: effectiveWeaponKey.value,
  });
});

function fmtSigned(v: number): string {
  return v >= 0 ? `+${v}%` : `${v}%`;
}

onMounted(async () => {
  try {
    const [mMath, mMaps] = await Promise.all([getConfigCombatMath(), getConfigMaps()]);
    mathData.value = mMath;
    maps.value = mMaps.maps ?? [];
    if (mMath.weaponProfiles.length > 0 && !mMath.weaponProfiles.some((p) => p.key === form.weaponProfileKey)) {
      form.weaponProfileKey = mMath.weaponProfiles[0].key;
    }
    const stanceIds = Object.keys(mMath.combatMath.stances ?? {});
    if (stanceIds.length > 0) {
      if (!stanceIds.includes(form.attStance)) form.attStance = stanceIds[0];
      if (!stanceIds.includes(form.defStance)) form.defStance = stanceIds[0];
    }
  } finally {
    loading.value = false;
  }
});
</script>
