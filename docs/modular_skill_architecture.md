# 统一模块化技能架构与原版对齐设计（Phase 1 & Phase 2）

> 本文档记录常磐大逃杀 2D（DTS-2D）与原版 PHPDTS（`legacy/backend/`）二次对齐结论，以及“一套技能模组定义 + 双独立触发驱动器（玩家操作 / NPC AI）+ 头衔独占技能 + DIY NPC 组装”的一期实现与二期演进路线。

---

## 一、架构核心原则

1. **统一目录**：所有技能模组定义集中在 `server/data/skills.json`，经 `server/internal/config/skills.go` 加载、索引并校验。
2. **显式归属（消除隐式 `ClubID` 泄漏）**：
   - 运行态每个 `Actor` 持有显式 `ActorSkillSet`（`server/internal/engine/skill_runtime.go`），记录来源 `club` / `npc_kit` / `title` / `book` / `buff` / `equip`。
   - **NPC 永远不按武器回退 `ClubID`**，杜绝手持 `WP/WK/WC/WF` 的小兵意外继承玩家社团被动；NPC 装配时保留真实的 `def.Club`，叠加 `config.ResolveNpcSkills(def)`（自动兼容旧版 `clubSkills` 并归一化 `"active-t" -> "active_t"`、`"svars" -> "svar"`）与 AI 蓝图 `defaultSkills`。
   - 进化（`tryEvolveNpcWithKiller`）时重新调用 `AssembleNpcSkillsLocked` 挂载新形态技能。
3. **五类作用域 (`scope`)**：
   - `shared`：玩家与 NPC 共用效果体，但使用不同驱动器（如 `c4_roar`/`c4_sniper`/`c7_shield`/`c8_expert`/`c8_infilt`/`c10_insight`/`c13_quick`/`c13_wingchun`/`c13_duel`）。
   - `player_only`：仅限玩家（通用 `s_hp/s_ad/f_heal`、玩家位移与切换技等）。
   - `npc_only`：NPC 独占模组（DIY NPC 可自由拼装）。
   - `title_only`：账号头衔独占轻量功能型技能（如 `title_dice_sight`、`title_sense_boost`、`title_shop_haggle`、`title_corpse_speed`、`title_aura_banner`）。
   - `status`：运行态 Buff / 初始光环（如 `buff_shield`、`buff_annihil`、`buff_duel`），允许 Boss 开局预置。
4. **双触发驱动器**：
   - **玩家侧**：通过 `Shift`/`E`/`Z`/`X`/`C`、技能面板与头衔入场加载手动触发与消耗资源。
   - **NPC 侧**：由 `stepNpcSkillDriverLocked`（`server/internal/engine/npc_skill_driver.go`）按技能级 `aiTrigger` 自主评估；默认采用**独立冷却 CD + 2D 预警前摇**（复用现有 `z.Slashes` 通道绘制 `telegraph_*` 与 `warn_kanji`），也可在单个技能或 DIY `aiOverride` 中显式开启 `useRage: true` 消耗怒气。

---

## 二、一期已落地模组清单（73 个）

| 分类 | 数量 | 说明 |
|---|---|---|
| 通用 (`player_only`) | 3 | `s_hp`、`s_ad`、`f_heal` |
| 基础 6 系社团技 | 45 | 殴(`1`)/斩(`2`)/投(`3`)/射(`4`)/爆(`5`)/灵(`9`)；修复 `E-10`（`wp_brawler_guard` 霸体免眩晕、`wg_roll` 闪避无敌帧、`wc_homing` 补齐 `homingDegPerS: 75`、`c1_stalk` 蓄力殴突进、`c9_heartfire` 消除 3x 双重乘算） |
| NPC 历史 `clubSkills` 补齐 | 7 | `c7_shield`、`c8_expert`、`c8_infilt`、`c10_insight`、`c13_quick`、`c13_wingchun`、`c13_duel` |
| 状态 Buff | 3 | `buff_shield`（电属性双倍削减）、`buff_annihil`、`buff_duel` |
| NPC 独占 (`npc_only`) | 10 | `npc_wep_swap`（原 98 换装迷宫）、`npc_phase_evolve`（原 99 进化）、`npc_bento_overheat_cap`、`npc_courier_smoke_drop`、`npc_red_match_shield`（非同系减伤 80%）、`npc_blue_minewall`（3 雷+冰焰）、`npc_stealth_mine_trail`（遗留暗雷+受击烟雾 10s CD）、`npc_direct_death_shot`（危字直死狙击）、`npc_valkyrie_charge`（15m 突进斩）、`npc_mina_disarm_steal`（受击缴械 12s CD） |
| 头衔独占 (`title_only`) | 5 | `title_dice_sight`（ID `69` 原始骰点）、`title_sense_boost`（ID `11/63` +2m 物品感知）、`title_shop_haggle`（ID `14/19` 商店 95 折）、`title_corpse_speed`（ID `5/8` 摸尸 -25%）、`title_aura_banner`（ID `0/6` 开局档案提示） |

---

## 三、账号头衔与 `ZB` 称号卡接线

- `PlayerRuntime` 保存 `ActiveTitleID`、`TitleEntryApplied`、`TitleCheater`；`MatchRules.TitlePerksEnabled` 提供房间级开关（默认 `true`）。
- WebSocket 建连时无论 `ActiveTitleID` 是否为 `0`（`参展者`），都会调用 `ApplyPlayerTitle(actorID, activeTitleID, !resumed)`，挂载 `title_only` 技能并一次性解析应用 `titles.json` 的 `entryBonus`（含 `[:+=:]` 熟练度增量、金钱、装备替换、背包物品与 `cheater` 标记）。
- `ZB` 称号卡现已支持在 `ClubID == 0` 时直接使用挂载对应的已开放社团。

---

## 四、管理后台 DIY NPC 技能组装器

- `GET /api/admin/configs/refs` 新增 `skills` 字典（`AdminConfigRefSkill`），供前端编辑器获取可选技能模组与默认 `aiTrigger`。
- `DevNpcEditor.vue` 集成 `NpcSkillAssembler.vue`，支持按分类（全部 / 共享 / NPC 独占 / 初始 Buff）搜索挂载、调整等级/启用状态、覆盖 `aiOverride`（冷却/距离/血量上限/是否耗怒），以及一键迁移旧版 `clubSkills`。
- `POST / PUT /api/dev/npcs` 与 `config.LoadAll` 统一通过 `ValidateNpcSkillGrants` 拒绝未知技能、重复挂载、`player_only` 或 `title_only` 技能装配到 NPC。

---

## 五、原版玩法对齐现状与二期路线图

| 方向 | 状态 | 说明 / 后续规划 |
|---|---|---|
| 基础 6 系 + `npcs.json` 15 项历史技能 + 10 项 NPC 独占 | **一期完成** | 已纳入 `skills.json` 与双驱动器 |
| 账号头衔 `entryBonus` + 5 项轻量头衔独占技能 + `ZB` 基础卡 | **一期完成** | 预留扩展更多头衔技能与房间开关 UI |
| 剩余 13 个原版社团（`6, 7, 8, 10, 11, 12, 13, 15, 17, 19, 20, 21, 37`）与 `VS` 技能书（`tl_cstick/tl_pickpocket/tl_cursetouch`） | 二期 | 基于 `ActorSkillSet` 逐批补齐并开放玩家转职/进阶 |
| 武器与词条补齐 | 二期 | `w_compound` 复合武切态、`WB` 弓箭 + `GA` 箭矢装填、`v/X/x/R/l/g/S/^/AA/AB` 词条与 `setitems.json` 套装效果 |
| 天气/事件/安全箱/歌曲/单挑 | 二期 | `11` 龙卷风/`13` 冰雹/`18` 光玉雨、安全箱（地图 5/28）、11 地图事件、歌曲完整效果、`oneonone` 与 `horizon` |
| `randomFSW` 恶搞礼盒池内容 | 待确认 | 旧版 `legacy/backend/gamedata/config/loot_pools_1.json` 与现行 `server/data/loot_pools.json` 均为默认空数组 |
