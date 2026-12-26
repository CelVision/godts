# `#21` 交互减负与 `#23` 核心攻击模组框架立项及 UI 接入契约

> **文档状态**：立项实施中（2026-12-26）
> **关联工单**：`CelVision/godts#21`（Phase 1B）、`CelVision/godts#23`（Phase 2B 核心攻击模组）
> **并行开发约束**：本轮改动严格绕开另一会话正在进行的 `.vue` / `.css` / `renderer/*` / `audio.ts` / `actor_step.go` / `state.go` 等在途文件，所有前端能力以纯 TypeScript 独立模块交付，便于新 UI 分支无冲突接入。

---

## 一、已拍板范围与明确延期项

### 1. `#21` 实时交互减负
- **副武器槽（Slot 8 / `offhand`）**：严格定位为**名义上的 1 个备用武器背包格**（用于缓解合成 `贤者之石`、`biubiubiu` 等场景的背包压力）。副手武器不参与主手攻击、武器克制、社团匹配或格挡被动，**仅切换至主手后生效**。
- **摸尸交互**：保持即点即取（无读条 CD）。
- **批量使用与单次聚合播报**：除既有改造/修补类（`磨刀石`、`黑磨刀石`、`沉默磨刀石`、`钉`/`钢钉`、`针线包`、`纽扣`）外，新增纳入**瞬发可堆叠属性强化药（`M*`）与技能书（`V*`）**（`stat_att` / `stat_def` / `stat_mhp` / `stat_msp` / `stat_exp` / `stat_all_prof` / `book_prof`），批量使用完毕仅输出 **1 条聚合日志播报**。回复类（`HH`/`HS`/`HB`/`HR`/`HM`/`HT`）与毒药维持单次短读条，不纳入批量使用。
- **商店跨类搜索与可买筛选**：通过纯 TS 工具 [shopFilter.ts](../client/src/game/shopFilter.ts) 提供跨全类关键词检索与「仅看当前可买」过滤，待新 UI 完成后接入 `ShopPanel.vue`。

### 2. `#23` 核心攻击模组（本轮聚焦）
- **独立 `WB` 弓箭类与 `GA` 箭矢装填链**：将 `WB` 从 `WC` 拆出独立建档，接入 `"B"` 战斗数学表、`GA` 箭矢（火焰箭/蓄能箭/毒箭/爆裂箭）装填与属性词条继承（深拷贝防模板污染）；非无限箭弓（如 `复合弓`、`■落月弓■`）打空后停在 `Stack=0`（不自毁，可 `R` 装填或空弦近战挥弓）；无限箭弓（`英豪冠军 英弓王`，`Stack=-1`）免耗弹无限发射。
- **28 把复合武器（`WKP`/`WGK`/`WFK`/`WCP`/`WDG`/`WCF`）双模收口**：修复 `weaponAmmoCount` 对 `WDG` 等复合枪刃失灵问题；`normalizeCompoundSubKey` 保留 `B → WB` 独立映射；确保双模切换后均命中各自真实的 `weaponClass` 动作表而非 `w_compound` 占位。
- **核心战斗管线收敛**：
  - `weaponCycleNormForActor` 改按 `weaponClass` 实时动作周期归一化（下限收至 `0.30`），修复 `wk_claw` 等超快子类白嫖 `>2×` DPS；
  - 消音 `'S'` 旗标静音所有 `gunshot` `SoundPing`（不再上雷达或引怪）；
  - 真正消费 `weapon_actions.json` 中的 `comboSteps`、`comboWindowSec`（修复 `WN` 空手连击步数次帧清零）与 `vulnMult`（如 `WJ` 重武破绽 `1.3×` 易伤）。
- **打击感与 SFX 独立框架底座**：后端沉淀纯函数判定 `judge_hitfeel.go`（软推挤向量 + 武器分级击退冲量）；前端沉淀零依赖 `sfx.ts`、`hitFeedback.ts`、`shopFilter.ts`、`batchUsePolicy.ts`。

### 3. 明确延期 / 暂不实施
- **社团技能树重构与新增 `E` 主动技（原 `#23` 模块 B）**：后续统一重构技能树时再做，本轮不改 `clubs_base6.json`、`skills.json`、`skills.go`。
- **阵亡自由观战视角（`#11`）**：为避免联机窥屏报点，暂时不做。

---

## 二、后端交付文件清单

| 文件 | 职责 |
|---|---|
| `server/internal/engine/judge_items.go` | 扩展 `JudgeBatchUsePolicy` 纳入 `M*`/`V*` 瞬发药剂与技能书，排除 `H*` 回复物 |
| `server/internal/engine/batch_use.go` | 新增 `useStatOrBookBatchLocked`，复用渐减公式与升级判定，聚合播报一次 |
| `server/internal/engine/sim.go` | `equippedWeaponKey` 独立返回 `"WB"` |
| `server/internal/engine/weapon_mode.go` | `normalizeCompoundSubKey` 中 `'B' -> "WB"`，切换模式同步弹匣/箭袋 |
| `server/internal/engine/judge_combat.go` | `isAmmoKind`/`ammoKindLabel` 支持 `GA`；`GunAmmoRule` 增 `IsBow`/`InfiniteAmmo`；修复 `weaponAmmoCount` 支持复合枪与弓；新增 `JudgeBowArrowElement`、`JudgeWeaponSilenced` |
| `server/internal/engine/weapon_ammo.go` | `syncActorGunStateLocked`/`consumeGunAmmoLocked`/`startReloadLocked`/`completeReloadLocked` 全链支持 `WB`/`GA` 与箭矢属性克隆附魔 |
| `server/internal/engine/weapon_pipeline.go` | 新增 `triggerWBBowAttackLocked` 与 `emitGunshotPingLocked`（尊重 `'S'` 消音）；`triggerWPChargeAttackLocked` 消费 `ComboSteps`/`ComboWindowSec` |
| `server/internal/engine/combat_attacks.go` | 接入 `WB` 普攻与连击追击；`WK`/`WN` 消费 `ComboSteps`/`ComboWindowSec`；枪械开火改走 `emitGunshotPingLocked` |
| `server/internal/engine/combat.go` | 新增 `weaponCycleNormForActor`（按子类归一化）；受击结算消费 defender `prof.VulnMult` |
| `server/internal/engine/judge_hitfeel.go` | 纯函数 `JudgeSoftSeparation` 与 `JudgeKnockbackImpulse`（无锁无副作用） |
| `server/data/weapon_actions.json` | 新增 `"WB"` 规范档并更新 `"wb_default"` 为 `category: "bow"` / `delivery: "proj_bow_charge"` |

---

## 三、待新 UI 分支落地后的最小接入契约

### 1. 服务端 `state.go` + `actor_step.go` 击退与软推挤挂钩（约 10 行）
```go
// state.go -> Actor struct
KnockVX, KnockVY, KnockLeft float64

// combat.go 命中后（在 ResolveCombatHit 调用处）：
spd, dur := JudgeKnockbackImpulse(wepKey, prof.WeaponClass, float64(res.FinalDmg)/float64(maxInt(1, target.MaxHP)), isActorSuperArmored(target), target.Tier >= 3)
if spd > 0 && dur > 0 {
    ang := math.Atan2(WrapDelta(target.Y-att.Y, MapSize), WrapDelta(target.X-att.X, MapSize))
    target.KnockVX, target.KnockVY, target.KnockLeft = math.Cos(ang)*spd, math.Sin(ang)*spd, dur
}

// actor_step.go 移动前：
if a.KnockLeft > 0 {
    step := math.Min(a.KnockLeft, dt)
    w.moveActorWithSlide(z, a, a.KnockVX*step, a.KnockVY*step)
    a.KnockLeft = math.Max(0, a.KnockLeft-dt)
}
```
同图重叠软推挤可在 `stepActorWithDt` 查询 `z.Grid` 后调用 `JudgeSoftSeparation(a.X, a.Y, other.X, other.Y, ActorRadius*1.8, MapSize)`，并通过 `moveActorWithSlide` 轻推防穿墙。

### 2. 前端 4 个独立纯 TS 模块接入方式

#### (a) `client/src/game/batchUsePolicy.ts`
在背包右键菜单中直接替换本地重复的 `getBatchUsePolicy`：
```ts
import { getClientBatchUsePolicy } from '../game/batchUsePolicy';
const policy = getClientBatchUsePolicy(item);
```

#### (b) `client/src/game/shopFilter.ts`
在商店组件中替换分类过滤循环：
```ts
import { filterShopItems } from '../game/shopFilter';
const rows = filterShopItems(props.shop?.items ?? [], {
  categoryKind: shopCat.value, // 传 null 可跨全类搜索
  keyword: searchQuery.value,
  onlyBuyable: onlyBuyable.value,
  shopStock: props.snap.shopStock,
  restrictStage: props.snap.restrictStage ?? 0,
  isDemo: props.snap.roomMode === 'demo',
});
```

#### (c) `client/src/game/sfx.ts`
在 `audio.ts` 或战斗事件监听处转接（支持程序化合成零延迟起播 + `/assets/audio/sfx/*.ogg` 热覆盖）：
```ts
import { sfxEngine } from './sfx';
sfxEngine.setVolume(volumePct);
sfxEngine.setMuted(muted);
sfxEngine.play('bow_release', { distM });
sfxEngine.play('gun_silenced', { distM });
```

#### (d) `client/src/game/hitFeedback.ts`
在 `renderer.ts` 与 `actorPass.ts` 中挂载（遵循 `prefersReducedMotion`，不阻塞网络与移动预测）：
```ts
import { HitFeedbackController } from './hitFeedback';
const hitFx = new HitFeedbackController();
hitFx.setReducedMotion(prefersReducedMotion.value);
// 受击时：
hitFx.triggerActorFlash(targetId, 0.08);
hitFx.triggerShake(isCrit ? 5 : 2.5, 0.14);
// 渲染帧内：
const { x: shakeX, y: shakeY } = hitFx.getShakeOffset();
const flashAlpha = hitFx.getActorFlashAlpha(actor.id);
```
