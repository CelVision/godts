import type { ConfigCombatMathResponse } from '../../game/types';

export interface DamageCalcInput {
  baseAtt: number;
  weaponKey: string;
  weaponProfileKey: string;
  weaponEffect: number;
  weaponSkill: number;
  isUnarmed: boolean;
  isGunButt: boolean;
  isInfiniteMelee: boolean;
  wfSpFactor: number;
  attStance: string;
  weatherId: number;
  mapId: number;
  attInjuries: string[];
  attAilments: string[];
  weaponFlags: string[];
  baseDef: number;
  armorDef: number;
  targetMaxHp: number;
  defStance: string;
  defInjuries: string[];
  defAilments: string[];
  armorFlags: string[];
  damageControlActive: boolean;
}

export interface DamageCalcResult {
  baseAttEff: number;
  baseDefEff: number;
  hitRatio: number;
  cycleNorm: number;
  physMin: number;
  physAvg: number;
  physMax: number;
  elemMin: number;
  elemAvg: number;
  elemMax: number;
  totalMin: number;
  totalAvg: number;
  totalMax: number;
  notes: string[];
}

export function mathKeyForWeapon(wepKey: string): string {
  if (wepKey.startsWith('WK')) return 'K';
  if (wepKey.startsWith('WP')) return 'P';
  if (wepKey.startsWith('WN')) return 'N';
  if (wepKey.startsWith('WC')) return 'C';
  if (wepKey.startsWith('WB')) return 'B';
  if (wepKey.startsWith('WG')) return 'G';
  if (wepKey.startsWith('WJ')) return 'J';
  if (wepKey.startsWith('WD')) return 'D';
  if (wepKey.startsWith('WF')) return 'F';
  return 'N';
}

export function profKeyForWeapon(wepKey: string): string {
  if (wepKey.startsWith('WK')) return 'WK';
  if (wepKey.startsWith('WP') || wepKey.startsWith('WN')) return 'WP';
  if (wepKey.startsWith('WC') || wepKey.startsWith('WB')) return 'WC';
  if (wepKey.startsWith('WG') || wepKey.startsWith('WJ')) return 'WG';
  if (wepKey.startsWith('WD')) return 'WD';
  if (wepKey.startsWith('WF')) return 'WF';
  return 'WP';
}

function applyWeatherPls(base: number, mapId: number, weatherMod: number, plsMods: number[]): number {
  const plsMod = mapId >= 0 && mapId < plsMods.length ? plsMods[mapId] ?? 0 : 0;
  const mult = Math.max(0.1, 1.0 + (weatherMod + plsMod) / 100.0);
  return base * mult;
}

export function estimateCombatDamage(data: ConfigCombatMathResponse, input: DamageCalcInput): DamageCalcResult {
  const cm = data.combatMath;
  const notes: string[] = [];

  const effectiveKey = input.isUnarmed ? 'WN' : input.isGunButt ? 'WP' : input.weaponKey;
  const mk = mathKeyForWeapon(effectiveKey);
  const pk = profKeyForWeapon(effectiveKey);
  const allFlags = new Set(input.weaponFlags);
  const defFlags = new Set(input.armorFlags);

  const hasSkillDrain = allFlags.has('+') || defFlags.has('+');
  const hasSoulDrain = allFlags.has('*') || defFlags.has('*');
  const hasMindDrain = allFlags.has('-') || defFlags.has('-');
  if (hasSkillDrain) notes.push('触发「技抽」：有效熟练度取平方根压制');
  if (hasSoulDrain) notes.push('触发「魂抽」：武器词条属性与附加属性伤害失效');
  if (hasMindDrain) notes.push('触发「心抽」：防具减伤与抹消词条失效');

  const wepFlags = hasSoulDrain ? new Set<string>() : allFlags;
  const armorFlags = hasMindDrain ? new Set<string>() : defFlags;

  const rawSkill = Math.max(1, input.weaponSkill);
  const effSkill = hasSkillDrain ? Math.max(1, Math.round(Math.sqrt(rawSkill))) : rawSkill;

  // Hit ratio aligned with SimWorld.ComputeHitRatio
  const baseObbs = cm.hitrateObbs[mk] ?? 75;
  const maxObbs = cm.hitrateMaxObbs[mk] ?? 100;
  const htrRate = cm.hitrateR[mk] ?? 0;
  let hitEff = baseObbs + effSkill * htrRate;
  if (input.weatherId === 12) hitEff += 20;
  hitEff = Math.min(maxObbs > 0 ? maxObbs : 100, hitEff);
  for (const r of [...input.attInjuries, ...input.attAilments]) {
    const m = cm.infHtrP[r];
    if (m && m > 0) hitEff *= m;
  }
  const hitRatio = maxObbs > 0 ? Math.min(1.0, Math.max(0.45, hitEff / maxObbs)) : 1.0;

  // Cycle norm aligned with weaponCycleNorm
  const prof = data.weaponProfiles.find((p) => p.key === input.weaponProfileKey);
  const cycleNorm = prof ? prof.cycleNorm : 1.0;

  // Weather & map modifiers
  const weather = data.weathers.find((w) => w.id === input.weatherId);
  const wAttMod = weather?.attMod ?? 0;
  const wDefMod = weather?.defMod ?? 0;

  // Base attack aligned with computeBaseAttackForCombat
  const wepe = input.isUnarmed || input.isGunButt ? 0 : Math.max(0, input.weaponEffect);
  let wepeT = wepe * 2;
  if (input.isGunButt) wepeT = 0;
  else if (effectiveKey === 'WN') wepeT = Math.round(rawSkill * (2 / 3));
  else if (effectiveKey === 'WG' || effectiveKey === 'WJ') wepeT = wepe;

  const rawAtt = Math.max(1, input.baseAtt) + wepeT;
  let attF = applyWeatherPls(rawAtt, input.mapId, wAttMod, cm.plsAttackModifier ?? []);
  const attStanceMult = cm.stances[input.attStance]?.attackMult ?? 1.0;
  if (attStanceMult > 0) attF *= attStanceMult;
  for (const r of [...input.attInjuries, ...input.attAilments]) {
    const m = cm.infAttP[r];
    if (m && m > 0) attF *= m;
  }
  attF = Math.max(1.0, attF);

  // Base defense aligned with computeBaseDefForCombat
  const rawDef = Math.max(0, input.baseDef) + Math.max(0, input.armorDef);
  let defF = applyWeatherPls(rawDef, input.mapId, wDefMod, cm.plsDefendModifier ?? []);
  const defStanceMult = cm.stances[input.defStance]?.defenseMult ?? 1.0;
  if (defStanceMult > 0) defF *= defStanceMult;
  for (const r of [...input.defInjuries, ...input.defAilments]) {
    const m = cm.infDefP[r];
    if (m && m > 0) defF *= m;
  }
  defF = Math.max(0.01, defF);

  // Core physical damage aligned with ResolveCombatHit
  const skillDmg = cm.skillDmg[mk] && cm.skillDmg[mk] > 0 ? cm.skillDmg[mk] : 0.6;
  const flucPct = cm.dmgFluc[mk] ?? 0;
  const flucMin = 1 - flucPct / 100;
  const flucMax = 1 + flucPct / 100;
  const rollMin = data.constants.rollVarianceMin || 0.85;
  const rollMax = data.constants.rollVarianceMax || 1.0;
  const rollAvg = (rollMin + rollMax) / 2;

  const coreBase = (attF / defF) * effSkill * skillDmg * cycleNorm;
  let physMinF = coreBase * flucMin * rollMin;
  let physAvgF = coreBase * rollAvg;
  let physMaxF = coreBase * flucMax * rollMax;

  if ((effectiveKey === 'WK' || effectiveKey === 'WP') && input.isInfiniteMelee && !input.isGunButt) {
    physMinF *= 0.75;
    physAvgF *= 0.75;
    physMaxF *= 0.75;
    notes.push('无限耐久近战（Stack=-1）：物理伤害 ×0.75');
  }
  if (effectiveKey === 'WJ' && !input.isGunButt) {
    const wjBonus = wepe * (2 / 3) + Math.min(10000, Math.max(0, input.targetMaxHp) / 3);
    physMinF += wjBonus;
    physAvgF += wjBonus;
    physMaxF += wjBonus;
    notes.push(`重枪附伤：+${Math.round(wjBonus)} 点（含目标最大生命 1/3 上限 10000）`);
  }
  if (effectiveKey === 'WF') {
    const wfSp = Math.min(1.0, Math.max(0.5, input.wfSpFactor));
    if (!hasSoulDrain) {
      const wfAdd = wepe * cycleNorm;
      physMinF += wfAdd;
      physAvgF += wfAdd;
      physMaxF += wfAdd;
    }
    physMinF *= wfSp;
    physAvgF *= wfSp;
    physMaxF *= wfSp;
    notes.push(`灵系灵力系数：×${wfSp.toFixed(2)}`);
  }

  // Physical mitigation estimates
  const defKey = cm.defKind[mk] ?? '';
  const hasPhysHalve = armorFlags.has('A') || (defKey !== '' && armorFlags.has(defKey));
  const hasPhysNull = armorFlags.has('B');
  const hasPhysPierce = wepFlags.has('n');

  let physMitMult = 1.0;
  if (hasPhysNull && !hasPhysPierce) {
    physMitMult *= 0.25;
    notes.push('目标装备物抹（B）：按 75% 抹消概率折算期望（未触发仍可打出全额）');
  } else if (hasPhysNull && hasPhysPierce) {
    physMitMult *= 0.25 + 0.75 * 0.25;
    notes.push('物穿（n）对抗物抹（B）：贯穿直接击穿抹消，期待值提升');
  } else if (hasPhysHalve && !hasPhysPierce) {
    physMitMult *= 0.55;
    notes.push(`目标物理减半（A / ${defKey || '对应单防'}）：按 90% 触发减半期望折算`);
  }

  if (wepFlags.has('N')) {
    notes.push('冲击（N）：20% 概率无视防具减半基础防御');
  }

  const physMin = Math.max(1, Math.round(physMinF * (hasPhysHalve && !hasPhysPierce ? 0.5 : 1)));
  const physAvg = Math.max(1, Math.round(physAvgF * physMitMult));
  const physMax = Math.max(1, Math.round(physMaxF));

  // Elemental damage
  const exOrder = cm.exAttack ?? ['u', 'i', 'p', 'e', 'w', 'd'];
  const activeEx = exOrder.filter((ex) => wepFlags.has(ex));
  let elemMin = 0;
  let elemAvg = 0;
  let elemMax = 0;

  if (activeEx.length > 0) {
    const hasAttrNull = armorFlags.has('b');
    const hasAttrPierce = wepFlags.has('y');
    for (const ex of activeEx) {
      let val = cm.exBaseDmg[ex] ?? 0;
      const wepDiv = cm.exWepDmg[ex] ?? 0;
      const skillDiv = cm.exSkillDmg[ex] ?? 0;
      if (wepDiv > 0) val += wepe / wepDiv;
      if (skillDiv > 0) val += effSkill / skillDiv;
      if (cm.exGoodWep && cm.exGoodWep[ex] === mk) {
        val *= 2.0;
      }
      const maxEx = cm.exMaxDmg[ex] ?? 0;
      if (maxEx > 0 && val > maxEx) val = maxEx;
      const infCode = cm.exInf?.[ex] ?? '';
      if (infCode && input.defAilments.includes(infCode)) {
        const pMult = cm.exInfPunish?.[ex] ?? 1.0;
        if (pMult > 0) val *= pMult;
      }
      const exFluc = cm.exDmgFluc?.[ex] ?? 0;
      let eMin = val * (1 - exFluc / 100);
      const eMax = val * (1 + exFluc / 100);
      let eAvg = val;

      const exDefKey = cm.exDefKind[ex] ?? '';
      const hasAttrHalve = armorFlags.has('a') || (exDefKey !== '' && armorFlags.has(exDefKey));
      if (hasAttrNull && !hasAttrPierce) {
        eMin = 1;
        eAvg = 1 * 0.75 + val * (hasAttrHalve ? 0.5 : 1) * 0.25;
      } else if (hasAttrHalve && !hasAttrPierce) {
        eMin *= 0.5;
        eAvg *= 0.55;
      }

      elemMin += Math.max(1, Math.round(eMin));
      elemAvg += Math.max(1, Math.round(eAvg));
      elemMax += Math.max(1, Math.round(eMax));
    }
    if (hasAttrNull) {
      notes.push(`目标属性抹消（b）${hasAttrPierce ? '：武器含属穿（y）可击穿' : '：未穿透时属性伤降为 1/词条'}`);
    }
  }

  const totalMin = physMin + elemMin;
  let totalAvg = physAvg + elemAvg;
  let totalMax = physMax + elemMax;

  if (input.damageControlActive && !hasMindDrain) {
    notes.push('伤害控制（h）：超过 2000 点的高额单次伤害存在封顶压制（具体由目标护甲阈值决定）');
    if (totalMax > 2000) {
      totalMax = Math.round(2000 + (totalMax - 2000) * 0.15);
      totalAvg = Math.min(totalAvg, totalMax);
    }
  }

  void pk;

  return {
    baseAttEff: Math.round(attF),
    baseDefEff: Math.round(defF),
    hitRatio,
    cycleNorm,
    physMin,
    physAvg,
    physMax,
    elemMin,
    elemAvg,
    elemMax,
    totalMin,
    totalAvg,
    totalMax,
    notes,
  };
}

export const AILMENT_LABELS: Array<{ code: string; name: string }> = [
  { code: 'p', name: '中毒 (p)' },
  { code: 'u', name: '烧伤 (u)' },
  { code: 'i', name: '冻结 (i)' },
  { code: 'e', name: '麻痹 (e)' },
  { code: 'w', name: '混乱 (w)' },
];

export const INJURY_LABELS: Array<{ code: string; name: string }> = [
  { code: 'h', name: '头部 (h)' },
  { code: 'b', name: '胸部 (b)' },
  { code: 'a', name: '腕部 (a)' },
  { code: 'f', name: '足部 (f)' },
];
