# 常磐大逃杀 2D（GODTS / PHPDTS-2D）长期任务看板与路线图（Roadmap & Backlog）

> **定位**：项目唯一的长期研发任务总索引，与 GitHub 仓库 [`CelVision/godts` Issues](https://github.com/CelVision/godts/issues) **双轨联动维护**。  
> **最后核对日期**：2026-12-25

---

## 一、双轨任务管理规范（Docs ↔ GitHub Issues）

1. **GitHub 远端看板**：使用 `CelVision/godts` 的 Labels / Milestones / Issues 作为权威工单系统：
   - **优先级标签**：`P0-core`（核心闭环）、`P1-high`（高优玩法与页面）、`P2-medium`（中优视听与工具）、`P3-longterm`（长期拓展与压测）。
   - **领域标签**：`area:engine`、`area:frontend`、`area:content`、`area:art-audio`、`area:infra`、`epic`。
   - **里程碑**：
     - [`M1 · 胜负结局与成就闭环`](https://github.com/CelVision/godts/milestone/1)
     - [`M2 · 大厅页面与社团深度`](https://github.com/CelVision/godts/milestone/2)
     - [`M3 · 视听体验与内容完善`](https://github.com/CelVision/godts/milestone/3)
     - [`M4 · 长期拓展与高并发压测`](https://github.com/CelVision/godts/milestone/4)
     - [`M5 · 玩法转型与 2D 实时动作重构`](https://github.com/CelVision/godts/milestone/5)
2. **提交与更新约定**：
   - 新增大型需求先在 GitHub 创建 Epic 或子 Issue，并在本文档对应里程碑表格登记编号与链接。
   - Commit / PR 建议附带 `Refs #<编号>` 或 `Closes #<编号>`；阶段交付后同步勾选 Issue 内的 Checklist，并更新本文档状态列与「已完成阶段归档」。
   - 日常 CLI 常用查看命令：
     ```powershell
     gh issue list -R CelVision/godts --state open --limit 30
     gh issue view 1 -R CelVision/godts
     ```

---

## 二、待办里程碑与 Epic 总览

### Milestone 1：胜负结局与成就闭环（P0 核心主循环）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 |
|---|---|---|---|---|
| [#1](https://github.com/CelVision/godts/issues/1) | 游戏胜利判定机与全结局系统（`end1`~`end7` & 死斗模式） | `P0-core`, `area:engine` | 已完成（已闭环关单） | [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |
| [#2](https://github.com/CelVision/godts/issues/2) | 通用剧情弹窗（`StoryModal`）与全结局双视角演出 | `P0-core`, `area:frontend`, `area:content` | 已完成（已闭环关单） | [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |
| [#3](https://github.com/CelVision/godts/issues/3) | 成就局内自动判定引擎（`AchievementEvaluator`）与头衔全链路展示 | `P0-core`, `area:engine`, `area:frontend` | 进行中（82/89 自动判定已接通，余 7 项特殊成就与 `entryBonus` 开关） | [player_profile_achievements_titles_plan.md](./archive/player_profile_achievements_titles_plan.md) |

### Milestone 2：大厅页面与社团深度（P1 高优补全）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 / 位置 |
|---|---|---|---|---|
| [#14](https://github.com/CelVision/godts/issues/14) | 死亡笔记（`■DeathNote■` / 四面假笔记）2D 交互弹窗与 `#64 DeathNoter` 成就 | `P2-medium`, `area:engine`, `area:frontend` | 已完成（已闭环关单） | [items_deathnote_chaos.go](../server/internal/engine/items_deathnote_chaos.go) |
| [#15](https://github.com/CelVision/godts/issues/15) | 幻境解离（`end7`）道具链（`『C.H.A.O.S』`/`『G.A.M.E.O.V.E.R』`）与完整 RP 业力机制 | `P1-high`, `area:engine`, `area:content` | 已完成（已闭环关单） | [items_deathnote_chaos.go](../server/internal/engine/items_deathnote_chaos.go) |
| [#4](https://github.com/CelVision/godts/issues/4) | 上级社团、特殊社团与称号卡（含 `ZB`）转职体系 | `P1-high`, `area:engine`, `area:content` | 待开工 | [clubs_base6.json](../server/data/clubs_base6.json) |
| [#5](https://github.com/CelVision/godts/issues/5) | 大厅实时状态页与站内信接通（`/map` `/news` `/alive` `/rank` `/messages`） | `P1-high`, `area:frontend`, `area:infra` | 已完成（已核验全页接通并关单） | [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) |
| [#6](https://github.com/CelVision/godts/issues/6) | 游戏帮助百科与伤害预估计算器（`/help/*` 全 6 页数据化） | `P1-high`, `area:frontend`, `area:content` | 已完成（全 6 页数据化与计算器已关单） | [HelpView.vue](../client/src/views/HelpView.vue) |
| [#16](https://github.com/CelVision/godts/issues/16) | Neo 写实调查卷宗风格全站子页面渐进迁移（`/news` `/map` `/alive` `/winner` `/rank` `/entry` `/profile` `/help` `/messages`） | `P1-high`, `area:frontend`, `epic` | 已完成（全站门户子页卷宗化已关单） | [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md) |
| [#17](https://github.com/CelVision/godts/issues/17) | `/alive` 场外互动彩蛋评估：原版「切糕刚不灵（冠军竞猜）」与「切糕点外卖（快递员 NPC 赞助）」 | `P2-medium`, `area:engine`, `area:frontend`, `area:content`, `question` | 已关单 | [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) |
| [#7](https://github.com/CelVision/godts/issues/7) | 武器子分类占位补齐与原版特殊剧情道具实装 | `P1-high`, `area:engine`, `area:content` | 进行中（55 项特殊道具 + 破灭之诗子面板已上线，余武器子分类） | [phase6_weapon_subclass_design.md](./archive/phase6_weapon_subclass_design.md) |
| [#12](https://github.com/CelVision/godts/issues/12) | 常驻 35 图公共大房间 + 玩家自建小房间体系（全量地图与道具长局目标） | `P1-high`, `area:engine`, `area:frontend`, `area:content` | 进行中（Phase A 及商店阶段锁/库存/地图事件/end7 已落地，余休眠降频与种火/跨局仓库） | [standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md) |

### Milestone 3：视听体验与内容完善（P1~P2）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 / 位置 |
|---|---|---|---|---|
| [#8](https://github.com/CelVision/godts/issues/8) | 终局 Boss 多阶段动作战与预警演出增强 | `P1-high`, `area:engine`, `area:art-audio` | 待开工 | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) |
| [#9](https://github.com/CelVision/godts/issues/9) | 完整战斗音效（SFX）与战场美术贴图补全 | `P2-medium`, `area:art-audio`, `area:frontend` | 待开工 | [dts2d_asset_manifest.md](./dts2d_asset_manifest.md) |
| [#10](https://github.com/CelVision/godts/issues/10) | 新版 Neo 战术终端 UI 适配与开发者工坊体验优化 | `P2-medium`, `area:frontend` | 进行中（仅余进出室内屋顶/门窗过渡润色） | [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md) |
| [#11](https://github.com/CelVision/godts/issues/11) | 阵亡观战视角、30Hz 战局录像回放与空想梦境大厅（`/record` & `/vnworld`） | `P2-medium`, `area:engine`, `area:frontend` | 待开工 | [ExtraView.vue](../client/src/views/ExtraView.vue) |
| [#27](https://github.com/CelVision/godts/issues/27) | **[Epic]** 战场渲染管线性能优化与 Prefab 化重构（方案 B · B1~B4 追踪） | `epic`, `enhancement`, `P1-high`, `area:frontend` | 已完成（已关单） | [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) |
| [#28](https://github.com/CelVision/godts/issues/28) | **Render B1** · 渲染底座建设：`RenderLayerSlots`、零销毁 `ObjectPool`/`PrefabRegistry`、圆形头像烘焙与性能探针 | `enhancement`, `P1-high`, `area:frontend` | 已完成（已关单） | [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) |
| [#29](https://github.com/CelVision/godts/issues/29) | **Render B2** · 战斗特效零 GC 拆解：`CombatFxPass`、`ProjectilePass` 与 `FloatSpeechPass`（`BitmapFont` 跳字） | `enhancement`, `P1-high`, `area:frontend` | 已完成（已关单） | [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) |
| [#30](https://github.com/CelVision/godts/issues/30) | **Render B3** · 角色与装置 Split-Layer 合批重构：`ActorPass`、`PropDevicePass` 与 `ReticlePass`（去 Stencil 蒙版降 Draw Call） | `enhancement`, `P1-high`, `area:frontend` | 已完成（已关单） | [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) |
| [#31](https://github.com/CelVision/godts/issues/31) | **Render B4** · `StaticWorldPass` 地形 Prefab 表驱动化、`ScreenFxPass` 屏幕干扰槽位与性能对比验收 | `enhancement`, `P2-medium`, `area:frontend`, `area:art-audio` | 已完成（已关单） | [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) |

### Milestone 4：长期拓展与高并发压测（P3 远期规划）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 |
|---|---|---|---|---|
| [#13](https://github.com/CelVision/godts/issues/13) | 联机二进制协议、反作弊加固、100 CCU 压测与新手训练靶场 | `P3-longterm`, `area:engine`, `area:infra`, `area:frontend` | 待开工 | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) |

### Milestone 5：玩法转型与 2D 实时动作重构（Phase 1~3）

| Issue | 主题 | 标签 | 状态 | 关联设计文档 / 台账 |
|---|---|---|---|---|
| [#19](https://github.com/CelVision/godts/issues/19) | **[Epic]** DTS-2D 玩法转型与 2D 实时动作重构总纲（Phase 1~3 拆分追踪） | `epic`, `P0-core`, `area:engine`, `area:frontend`, `area:content` | 进行中（P0 `E-01`~`E-08`、近战对齐、`'r'` 连击衰减与商店批量购买已基线完成） | [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md) |
| [#20](https://github.com/CelVision/godts/issues/20) | **Phase 1A** · 引擎 P1 规则修复、快局密度缩放与对局节奏阀门（180 死自动连斗 / 死斗加速 / 1 图决赛圈） | `P0-core`, `area:engine`, `bug`, `enhancement` | 已完成（已闭环关单） | [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md)（`E-12`, `E-16`, `E-17`） |
| [#21](https://github.com/CelVision/godts/issues/21) | **Phase 1B** · 实时交互减负：独立副武器槽、摸尸去 CD、耗材批量使用与商店分类检索 | `P1-high`, `area:engine`, `area:frontend`, `enhancement` | 待开工（含前置拍板项 #5） | [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md)（`§4`, `§6`） |
| [#22](https://github.com/CelVision/godts/issues/22) | **Phase 2A** · 战斗对策 2D 重构：`B/b` 可视过热结界、`n/y` 25% 递进贯穿、`h` 限伤刻度与近身三抽力场 | `P1-high`, `area:engine`, `area:frontend`, `enhancement` | 已完成（已闭环关单） | [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md)（`E-19`） |
| [#23](https://github.com/CelVision/godts/issues/23) | **Phase 2B** · 武器原型修复（复合武/`WB` 弓箭）、6 系社团技能动作化与 2D 打击感/音效升级 | `P1-high`, `area:engine`, `area:frontend`, `area:art-audio`, `enhancement` | 待开工 | [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md)（`E-09`~`E-11`, `E-18`） |
| [#24](https://github.com/CelVision/godts/issues/24) | **Phase 2C** · 幸存者刷怪割草波次（磁吸经验/声纹引战）、轻量寻路与动作化 Boss 攻坚框架 | `P1-high`, `area:engine`, `area:frontend`, `area:content`, `enhancement` | 已完成（已闭环关单） | [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md)（`E-13`, `E-14`） |
| [#25](https://github.com/CelVision/godts/issues/25) | **Phase 3A** · 五维局外成长体系：2D 档案身份卡册（`C/M/B/A/S` + 蓄能冷却）与头衔/社团/黑市联动 | `P2-medium`, `area:engine`, `area:frontend`, `area:content`, `enhancement` | 待开工（含前置拍板项 #3） | [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md)（`§2`, `§6`） |
| [#26](https://github.com/CelVision/godts/issues/26) | **Phase 3B** · 35 图职能分工、差异化地形布局、可交互门禁（`DoorDevice` 内外封闭与中控联控）、专属地标装置与 2.5D 资产管线 | `P2-medium`, `area:engine`, `area:content`, `area:art-audio`, `area:frontend`, `enhancement` | 待开工（含前置拍板项 #1） | [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md)（`E-15`） |
| [#32](https://github.com/CelVision/godts/issues/32) | **[Epic]** 整图 Prefab 模板化与双分支独立轮换重构（Map Prefab · MP1~MP4 追踪） | `epic`, `enhancement`, `P1-high`, `area:engine`, `area:frontend`, `area:content` | 进行中（35/35 主图已完工，仅余 7 套 b1 双分支（`_needsAuthoring`）及退役 `BuildDefaultMapSpatial` 兜底） | [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) |
| [#33](https://github.com/CelVision/godts/issues/33) | **MapPrefab MP1** · 独立模板库 `map_templates/` Schema、42 套导出固化、轮换直载与启动硬校验 | `enhancement`, `P1-high`, `area:engine`, `area:content` | 已完成（已关单） | [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) |
| [#34](https://github.com/CelVision/godts/issues/34) | **MapPrefab MP2** · 协议下发（`templateId`/`biomeId`/`weatherExposure`）与前后端群系/天气硬编码解耦 | `enhancement`, `P1-high`, `area:engine`, `area:frontend` | 已完成（已关单） | [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) |
| [#35](https://github.com/CelVision/godts/issues/35) | **MapPrefab MP3** · `Setpiece` 子预制体、`DevMapEditor` 升级与 7 组双分支（14 套）+ 核心图样板精修 | `enhancement`, `P1-high`, `area:engine`, `area:frontend`, `area:content` | 进行中（35/35 主图已完工，仅余 7 套 b1 双分支 `_needsAuthoring`） | [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) |
| [#36](https://github.com/CelVision/godts/issues/36) | **MapPrefab MP4** · 剩余 25 主图去同质化、`#12` Phase B/C 对接并退役 `ID%4` 在线兜底 | `enhancement`, `P2-medium`, `area:engine`, `area:content`, `area:frontend` | 进行中（35/35 主图去同质化已完工，余休眠降频签收、退役 `BuildDefaultMapSpatial` 兜底与 42 模板压测） | [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) |
| [#37](https://github.com/CelVision/godts/issues/37) | **[Epic]** 容器 Prefab 化与有限库存多池掉落重构（Loot Prefab · L1~L4 追踪） | `epic`, `enhancement`, `P1-high`, `area:engine`, `area:frontend`, `area:content` | 已完成（L1~L4 全量闭环关单） | [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) |
| [#38](https://github.com/CelVision/godts/issues/38) | **LootPrefab L1** · `ContainerPrefab` 字典、有限库存多池 Schema、纯函数 `judge_loot.go` 与启动硬校验 | `enhancement`, `P1-high`, `area:engine`, `area:content` | 已完成（已闭环关单） | [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) |
| [#39](https://github.com/CelVision/godts/issues/39) | **LootPrefab L2** · 4 种 `interactScript`、可选碰撞体与禁区广播休眠解锁/补货 | `enhancement`, `P1-high`, `area:engine` | 已完成（已闭环关单） | [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) |
| [#40](https://github.com/CelVision/godts/issues/40) | **LootPrefab L3** · 协议 `ChestView` 泛化、`PropDevicePass` 贴图/进度环与动态交互文案 + 占位资产 | `enhancement`, `P1-high`, `area:engine`, `area:frontend`, `area:art-audio` | 已完成（已闭环关单） | [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) |
| [#41](https://github.com/CelVision/godts/issues/41) | **LootPrefab L4** · 42 套模板无损迁移、核心样板池拆分与衔接 `#35` | `enhancement`, `P1-high`, `area:engine`, `area:content` | 已完成（已闭环关单） | [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) |
| [#42](https://github.com/CelVision/godts/issues/42) | **Physics** · 掩体、水体与斜墙/旋转建筑碰撞体积退化为 AABB 长方形 | `bug`, `P1-high`, `area:engine`, `area:content` | 已完成（贴图凸包烘焙与遮光闭环关单） | [room_shells.go](../server/internal/config/room_shells.go#L404-L442) |

---

## 三、各 Epic 核心任务摘要（与 GitHub Issue 同步）

### M1 · 胜负结局与成就闭环
- **#1 游戏胜利判定机与全结局系统**（全链闭环）：已落地 `tryConcludeMatchLocked` 幂等终局、`checkSurvivalEndingLocked`（`PeakPlayers >= 2` 防单人房误判；`end2` 最后幸存 / `end1` 全灭与三禁全封 / `end4` 空局 / `end6` GM 中止）、道具触发 `end3`（`游戏解除钥匙` + 同队胜利共享 + `+500` 积分结算）、`end5`（`奇怪的按钮` 40%/30%/30% 骰点）、`MatchPhaseDuel`（`杏仁豆腐的ID卡` 停刷+清场死斗模式），以及完整 `RP` 业力 + `『C.H.A.O.S』` → 三卡 → `『G.A.M.E.O.V.E.R』` → `end7`（幻境解离）。
- **#2 通用剧情弹窗与全结局双视角 & `end3` 剧情链**（core 已上线）：已迁移 `story_ne1~4` CG 至 `client/public/img/story/`，在 `dialogues.json` 补全 `endingStories`（12 套 `end1~end7` 胜者/非胜者多幕脚本），上线通用 `StoryModal.vue` 并接入 `GameArena.vue` 自动弹出与回看入口；同步实装完整原版 `end3` 任务链（`红暮-自动托管` 掉落 `挑战者之印` → 召唤 3 名 `typeId=7` 幻影执行官掉落 3 张 `社员专用的ID卡` → 3 合 1 合成 `游戏解除钥匙`）、平级线 `【我想要领略真正的红杀之力】` / `黑色碎片` / `破灭之诗`（替换真红暮+`■`+离子暴）及 `useItemRenameLocked` 关键剧情道具防伪拦截。
- **#3 成就局内判定与头衔展示**（82/89 已上线）：已落地 30Hz 异步 `AchievementEvaluator` + `PlayerRuntime` 局内标记 + SQLite 切糕/积分/重复头衔转 50 切糕闭环，`achievements.json` 已开启 `82/89` `judgeReady: true`（含 `#64/#67/#100/#101/#102` 及每日挑战 `#600` 联动），接入局内右上角成就 Toast 与 `activeTitle` 头衔微章；待后续拍板重设：`7/89` 项特殊成就（`#31/#32/#33/#69/#103/#204/#208`）与房间平衡向 `entryBonus` 开关。

### M2 · 大厅页面与社团深度
- **#4 上级与特殊社团体系**：基于 `ClubSpec.tier` 与 `AttachClubLocked`，实装特殊/上级社团、`ZB` 称号卡（`「元素大师」称号卡` / `神秘的「🥚」`）局内转职及 `RightMenu.vue` 解锁条件展示。
- **#5 大厅状态页与站内信（已闭环）**：`/map` 实时 2D 棋盘、`/news` 场外进行状况实时窥探（含首页 `详报 →` `?room=` 透传）、三态 `/winner`、`/alive`（防窥裁剪）、5 榜 `/rank` 与双表 `/messages`（含未读角标/批量领奖/100 切糕恢复/私信）已全部上线并验收。
- **#6 帮助百科与伤害计算器（已闭环）**：`/help/{intro,mix,map,npc,items,calculator}` 全 6 页已拆分组件化并接入 `/api/config/{recipes,special-craft,shops,clubs,maps,npcs,items,combat-math}` 与精确 `ResolveCombatHit` 同源计算公式（双主题兼容）。
- **#16 全站子页面卷宗视觉渐进迁移**：基于 [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md)，作为自底向上第 4 层（Layer 4）在全部功能底座完工后统一换装；保留经典版（`!isNeoUi`）、`GameArena.vue` 战斗 HUD 与 `/dev` 暗色工作台不动。
- **#17 `/alive` 场外互动彩蛋评估**：记录原版 `alive.php` 中开局 10 分钟内「切糕刚不灵」冠军竞猜与停激活前「切糕外卖快递员 NPC」机制，待确认是否纳入 2D 版及开放范围。
- **#7 武器占位与剧情道具**：已迁移 55 项原版特殊道具及 `破灭之诗` 全链 + `调制解调器` + 隔离式控制台子面板；待清理 `WB` 弓弩、复合武器（`WKP`/`WCP`/`WGK`）与素材刃占位，以及确认 4 个未收录搞笑按钮（`【我太帅/棒/强/牛啦！】`）与 23 项纯合成/纪念 `Y/Z` 道具方案；同步勾选 [item_catalog_refactor_plan.md](./archive/item_catalog_refactor_plan.md) Phase 6。
- **#14 死亡笔记交互弹窗（已闭环）**：`DeathNoteModal.vue` + `use_deathnote` WS 指令 + 无状态 `JudgeDeathNote`（名字/性别/头像精准校验 & 四面假笔记必反杀 & 防自杀/误伤队友）+ `#64 DeathNoter` 自动解锁已上线。
- **#15 幻境解离与完整 RP 业力（已闭环）**：已接入击杀/下毒/扫尸/合成 RP 业力规则、`『T.E.R.R.A』`/`『A.Q.U.A』`/`『V.E.N.T.U.S』`/`『S.C.R.A.P』` 图鉴与 `『C.H.A.O.S』` → 三卡（元素大师直通） → `『G.A.M.E.O.V.E.R』` → `end7_chaos_dissolve`（小房拒绝）。
- **#12 常驻 35 图大房间 + 自建小房间体系**（Phase A 已上线，[standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md)）：已落地 35 图常驻 `standard` 公共大房间（30 分钟禁区 / 3 禁停激活+连斗+散队+关逃避+存活判胜 / 终局 5 分钟自动重开 `RoundNum++`）、玩家自建 11 图 `quick` 小房间（终局后自动解散销毁）以及对照 `index.php` 重构的 [LobbyView.vue](../client/src/components/LobbyView.vue)；下一阶段 Phase B~E 推进 Stage 3~5 刷物、商店阶段锁、NPC 补齐、`story_deferred` 剧情道具及地图 `events`。

### M3 · 视听体验与内容完善
- **#8 终局 Boss 多阶段动作战**：红圈/扇形地面预警、阶段切换演出、仇恨切换优化与 Boss 俯视大贴图。
- **#9 战斗音效与美术贴图**：扩展 `audio.ts` 挥砍/命中/受击/开箱/摸尸/合成/解锁音效，补全 `chest_open.png`、`mine_wd.png`、符札/飞刀/斩弧贴图及角色俯视帧评估。
- **#10 Neo UI 与开发者工坊优化**：`neo` 宽屏重排、`DevMapEditor.vue` 门洞与碰撞叠层预览、室内屋顶/门窗半透明过渡、工坊调优地图配置审定入库。
- **#11 观战、录像回放与空想梦境**：阵亡自由观战、30Hz 录像录制与 `/record` 回放器；已考据 `legacy/backend/vnworld.php` 原版实为玩家原创合成提交工坊（`vnmix`），开工前需确认 `/vnworld` 采用原创合成工坊、剧情大厅或双标签共存。
- **#27 战场渲染管线性能优化与 Prefab 化重构（#28 ~ #31）**：保留 PixiJS v8 既有 26 层夹心管线（`StaticWorldPass` / `FogPass` / `WeatherPass`），分 B1~B4 落地声明式 `PrefabRegistry`、零销毁 `ObjectPool`、圆形头像离屏烘焙去 Stencil 蒙版、Split-Layer 合批与 `ScreenFxPass`，将 `renderer.ts` 压降至 `≤ 450` 行、`staticWorldPass.ts` 压降至 `≤ 500` 行；详见 [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md)。

### M4 · 长期拓展与高并发压测
- **#13 协议性能、反作弊与训练靶场**：Protobuf/二进制快照、速率与位移反作弊、100 CCU 自动化压测、单人训练靶场与自定义键位/HUD 缩放。

### M5 · 玩法转型与 2D 实时动作重构
- **#19 玩法转型与 2D 实时动作重构总纲**（#20 ~ #26）：在完成 P0 引擎底盘（`E-01`~`E-08`）、近战贴图对齐、`'r'` 连击实中衰减与商店批量购买的基础上，按 Phase 1A/1B（止血修复、180 死自动连斗、死斗加速、1 图决赛圈、独立副武器槽与摸尸/耗材减负）→ Phase 2A/2B/2C（`B/b` 过热结界、`n/y` 递进贯穿、三抽力场、武器与 6 系动作技能、幸存者刷怪割草、轻量寻路与预警 Boss）→ Phase 3A/3B（五维局外身份卡册与 35 图职能装置、全图可交互门禁（`DoorDevice` 内外封闭与联控按钮，含 SCP 四舱主控红按钮） + Meshy/Blender 2.5D 预渲染管线）稳步推进；详见 [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md)。
- **#32 整图 Prefab 模板化与双分支独立轮换重构**（#33 ~ #36）：将 35 张主图 + 7 张命名双分支全部独立为 42 套自包含 `MapPrefab`（`server/data/map_templates/*.json`），结合 `Setpiece` 子预制体、协议下发 `biomeId`/`weatherExposure` 与 `DevMapEditor` 按 `templateId` 升级，彻底清除 `Branches[0]` 静默回退与前端硬编码 `mapId` 表；详见 [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md)。
- **#37 容器 Prefab 化与有限库存多池掉落重构**（#38 ~ #41，**`#35` 前置底座**）：设立统一 `ContainerPrefab` 字典（含可选碰撞体与 4 种 `interactScript`）、有限库存多池（无放回抽走扣减 + 容量比例分配 + 分布溢出）、普通容器与地面溢出分流及禁区广播双轨刷新（补货 + 休眠容器解锁）；详见 [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md)。

---

## 四、已完成阶段归档（基准盘点）

| 阶段 / 专项 | 核心交付摘要 | 对应记录文档 |
|---|---|---|
| **M0 ~ M2 核心引擎与 11 图快局** | 30Hz 环面仿真、11 图随机抽取与 `3s+1s` 传送、NPC 演化与阶段刷怪、禁区推进与 SQLite WAL 持久化 | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) |
| **Phase 0 ~ 5 中央物品图鉴化** | `items/*.json` 中央图鉴、`TemplateID` 引用解析、`catalog-ctl` 校验与管理员图鉴台 | [item_catalog_refactor_plan.md](./archive/item_catalog_refactor_plan.md) |
| **Phase 6 ~ 7 武器子类与去泄密** | 21 武器子类分化、斩/殴/空手/枪托挥舞动画、地面像素图标、恢复经典默认 UI、全端英文代号清理 | [phase6_weapon_subclass_design.md](./archive/phase6_weapon_subclass_design.md), [phase7_cleanup_swing_icons_plan.md](./archive/phase7_cleanup_swing_icons_plan.md) |
| **Phase 8 建筑遮挡、雷达与工坊** | 7 生态室内墙体、服务端 LOS 与 2D 实时墙影、13 张建筑贴图、掉落平摊、AI 防抽搐、圆形战术雷达、`/dev` 四大编辑器 | [phase8_buildings_los_ai_radar_devstudio_retrospective.md](./archive/phase8_buildings_los_ai_radar_devstudio_retrospective.md) |
| **近期专项（2026-12）** | NPC 台词与遗言播报、`OpeningStoryModal` → 通用多幕 `StoryModal`、六系技能重整与去突兀右键、移除入场 3 补给包、还原旧版资料/129 头衔/89 成就/切糕兑奖系统、**去除预选社团改为局内技能页下拉挂载**、**M1 胜利判定机核心（`end1~end6` & 死斗）**、**完整原版 `end3` 解锁钥匙任务链（`挑战者之印`→三执行官→3 碎片→`游戏解除钥匙`+四条红暮分支）**、**74/89 成就局内自动判定与 Toast/头衔联动** | [player_profile_achievements_titles_plan.md](./archive/player_profile_achievements_titles_plan.md), [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |
| **`v0.2.0-beta.8` 地图四级 Prefab、贴图碰撞烘焙与掉落池迁入收口（2026-12-24 ~ 12-25）** | 35/35 主图四级 Prefab v2 重装与 10 项语义区域安全加固（`no_player_tp` 等）；`#42` `bake-colliders` 离线烘焙（1,415 实例 / 5,690 凸块 / 576 遮光段 / 275 草丛位图）；`#37~#41` 42 套模板 `lootPools[]` 全量迁移与关键 NPC 固定点刷新（`m00` 红暮、`m32` 四舱 SCP+浮云、`m34` 英灵殿 21 守卫）；休眠容器 `unlockStage` 守卫与 `deploy/build-release.ps1` `legacy/` 隔离门禁 | [map_entity_and_asset_governance.md](./map_entity_and_asset_governance.md), [map_logic_refactor_worklog.md](./map_logic_refactor_worklog.md) |

---

## 五、活跃文档目录总览（`docs/`）

| 文档名 | 定位 |
|---|---|
| [README.md](./README.md) | **文档总索引**：活跃规范与 `archive/` 历史归档导航 |
| [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) | **强约束开发规范**：判定/执行分离、协议唯一源、热路径红线与验证门禁 |
| [dts2d_api_catalog.md](./dts2d_api_catalog.md) | 前后端协作接口全表、缓存规则与调用规范 |
| [ROADMAP_AND_BACKLOG.md](./ROADMAP_AND_BACKLOG.md) | **本文档**：长期任务看板、Milestone & GitHub Issues 映射 |
| [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) | **门户全站子页面接入与卷宗视觉迁移任务规划（`#5`、`#6`、`#11`、`#16`、`#17`）** |
| [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md) | Neo 写实调查卷宗前端设计规范与资产档案 |
| [neo_battle_arena_docked_layout_design.md](./neo_battle_arena_docked_layout_design.md) | Neo 战斗页面四边外置边框与方案 B 瘦身布局规范 |
| [standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md) | **34/35 图常驻公共大房间 + 玩家小房间体系规划与全量现状缺口盘点（`#12`）** |
| [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) | 游戏规则与 30Hz 权威仿真引擎总体架构设计 |
| [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md) | **玩法拆解与 2D 实时适配策划总纲（`#19`~`#26`）** |
| [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md) | **引擎现状审计与修复台账（`E-01`~`E-20`）** |
| [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) | M1 胜利判定机（`end1~7`/死斗）与通用 `StoryModal` 详设 |
| [dts2d_asset_manifest.md](./dts2d_asset_manifest.md) | 美术贴图资源清单与热替换规范（待补项归入 `#8`/`#9`） |
| [battlefield_rendering_architecture.md](./battlefield_rendering_architecture.md) | PixiJS v8 26 层战场渲染栈与天气系统一~三期工作记录 |
| [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) | **方案 B 战场渲染管线性能优化与 Prefab 化迁移施工案（`#27`~`#31`，已完成关单）** |
| [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) | **整图 Prefab 模板化与双分支独立轮换重构施工案（`#32`~`#36`）** |
| [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) | **容器 Prefab 化与有限库存多池掉落重构规范（`#37`~`#41`，`#35` 前置底座）** |
| [map_42_design_and_art_manifest.md](./map_42_design_and_art_manifest.md) | **全量 42 套独立地图空间布局、容器/多池设计稿与去重美术素材总清单** |
| [map_entity_and_asset_governance.md](./map_entity_and_asset_governance.md) | **四级嵌套 Prefab、实体对象化与资产治理长期规范** |
| [map_logic_refactor_worklog.md](./map_logic_refactor_worklog.md) | **地图逻辑重构阶段工作日志与实机/离线验收记录** |

> 历史已完成阶段文档已归档至 [`docs/archive/`](./archive/)（详见 [docs/README.md](./README.md)）。
