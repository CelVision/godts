# 常磐大逃杀 2D（GODTS / PHPDTS-2D）长期任务看板与路线图（Roadmap & Backlog）

> **定位**：项目唯一的长期研发任务总索引，与 GitHub 仓库 [`CelVision/godts` Issues](https://github.com/CelVision/godts/issues) **双轨联动维护**。  
> **最后核对日期**：2026-12-14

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
| [#1](https://github.com/CelVision/godts/issues/1) | 游戏胜利判定机与全结局系统（`end1`~`end7` & 死斗模式） | `P0-core`, `area:engine` | 进行中（核心全通，余 `end7`/2D调优） | [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |
| [#2](https://github.com/CelVision/godts/issues/2) | 通用剧情弹窗（`StoryModal`）与全结局双视角演出 | `P0-core`, `area:frontend`, `area:content` | 进行中（`StoryModal`+`end1~7`+`end3`全链已上线） | [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |
| [#3](https://github.com/CelVision/godts/issues/3) | 成就局内自动判定引擎（`AchievementEvaluator`）与头衔全链路展示 | `P0-core`, `area:engine`, `area:frontend` | 进行中（74/89 自动判定已接通，余 15 项重设） | [player_profile_achievements_titles_plan.md](./archive/player_profile_achievements_titles_plan.md) |

### Milestone 2：大厅页面与社团深度（P1 高优补全）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 / 位置 |
|---|---|---|---|---|
| [#14](https://github.com/CelVision/godts/issues/14) | 死亡笔记（`■DeathNote■` / 四面假笔记）2D 交互弹窗与 `#64 DeathNoter` 成就 | `P2-medium`, `area:engine`, `area:frontend` | 待确认 | [items_special.go](../server/internal/engine/items_special.go) |
| [#15](https://github.com/CelVision/godts/issues/15) | 幻境解离（`end7`）道具链（`『C.H.A.O.S』`/`『G.A.M.E.O.V.E.R』`）与完整 RP 业力机制 | `P1-high`, `area:engine`, `area:content` | 待确认 | [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |
| [#4](https://github.com/CelVision/godts/issues/4) | 上级社团、特殊社团与称号卡（含 `ZB`）转职体系 | `P1-high`, `area:engine`, `area:content` | 待开工 | [clubs_base6.json](../server/data/clubs_base6.json) |
| [#5](https://github.com/CelVision/godts/issues/5) | 大厅实时状态页与站内信接通（`/map` `/news` `/alive` `/rank` `/messages`） | `P1-high`, `area:frontend`, `area:infra` | 进行中（`/map` `/news` `/winner` 已接通，余 `/alive` `/rank` `/messages`） | [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) |
| [#6](https://github.com/CelVision/godts/issues/6) | 游戏帮助百科与伤害预估计算器（`/help/*` 全 6 页数据化） | `P1-high`, `area:frontend`, `area:content` | 待开工（已对标 `legacy/` 出详规） | [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) |
| [#16](https://github.com/CelVision/godts/issues/16) | Neo 写实调查卷宗风格全站子页面渐进迁移（`/news` `/map` `/alive` `/winner` `/rank` `/entry` `/profile` `/help` `/messages`） | `P1-high`, `area:frontend`, `epic` | 待开工（首页已于 `v0.2.0-beta.6` 上线，分三批迁入子页） | [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md) |
| [#17](https://github.com/CelVision/godts/issues/17) | `/alive` 场外互动彩蛋评估：原版「切糕刚不灵（冠军竞猜）」与「切糕点外卖（快递员 NPC 赞助）」 | `P2-medium`, `area:engine`, `area:frontend`, `area:content`, `question` | 待确认 | [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) |
| [#7](https://github.com/CelVision/godts/issues/7) | 武器子分类占位补齐与原版特殊剧情道具实装 | `P1-high`, `area:engine`, `area:content` | 进行中（55 项特殊道具 + 破灭之诗子面板已上线，余武器子分类） | [phase6_weapon_subclass_design.md](./archive/phase6_weapon_subclass_design.md) |
| [#12](https://github.com/CelVision/godts/issues/12) | 常驻 35 图公共大房间 + 玩家自建小房间体系（全量地图与道具长局目标） | `P1-high`, `area:engine`, `area:frontend`, `area:content` | 进行中（Phase A 已上线，待推进 Phase B） | [standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md) |

### Milestone 3：视听体验与内容完善（P1~P2）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 / 位置 |
|---|---|---|---|---|
| [#8](https://github.com/CelVision/godts/issues/8) | 终局 Boss 多阶段动作战与预警演出增强 | `P1-high`, `area:engine`, `area:art-audio` | 待开工 | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) |
| [#9](https://github.com/CelVision/godts/issues/9) | 完整战斗音效（SFX）与战场美术贴图补全 | `P2-medium`, `area:art-audio`, `area:frontend` | 待开工 | [dts2d_asset_manifest.md](./dts2d_asset_manifest.md) |
| [#10](https://github.com/CelVision/godts/issues/10) | 新版 Neo 战术终端 UI 适配与开发者工坊体验优化 | `P2-medium`, `area:frontend` | 进行中（战斗四边 HUD 与卷宗大厅首页已上线；子页迁移见 `#16`） | [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md) |
| [#11](https://github.com/CelVision/godts/issues/11) | 阵亡观战视角、30Hz 战局录像回放与空想梦境大厅（`/record` & `/vnworld`） | `P2-medium`, `area:engine`, `area:frontend` | 待开工 | [ExtraView.vue](../client/src/views/ExtraView.vue) |

### Milestone 4：长期拓展与高并发压测（P3 远期规划）

| Issue | Epic 主题 | 标签 | 状态 | 关联设计文档 |
|---|---|---|---|---|
| [#13](https://github.com/CelVision/godts/issues/13) | 联机二进制协议、反作弊加固、100 CCU 压测与新手训练靶场 | `P3-longterm`, `area:engine`, `area:infra`, `area:frontend` | 待开工 | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) |

---

## 三、各 Epic 核心任务摘要（与 GitHub Issue 同步）

### M1 · 胜负结局与成就闭环
- **#1 游戏胜利判定机与全结局系统**（core 已上线）：已落地 `tryConcludeMatchLocked` 幂等终局、`checkSurvivalEndingLocked`（`PeakPlayers >= 2` 防单人房误判；`end2` 最后幸存 / `end1` 全灭与三禁全封 / `end4` 空局 / `end6` GM 中止）、道具触发 `end3`（`游戏解除钥匙` + 同队胜利共享 + `+500` 积分结算）与 `end5`（`奇怪的按钮` 40%/30%/30% 骰点）、`MatchPhaseDuel`（`杏仁豆腐的ID卡` 停刷+清场死斗模式）；待后续确认/补全：`RP` 业力 + `『C.H.A.O.S』`/`『G.A.M.E.O.V.E.R』` → `end7` 2D 化触发流程。
- **#2 通用剧情弹窗与全结局双视角 & `end3` 剧情链**（core 已上线）：已迁移 `story_ne1~4` CG 至 `client/public/img/story/`，在 `dialogues.json` 补全 `endingStories`（12 套 `end1~end7` 胜者/非胜者多幕脚本），上线通用 `StoryModal.vue` 并接入 `GameArena.vue` 自动弹出与回看入口；同步实装完整原版 `end3` 任务链（`红暮-自动托管` 掉落 `挑战者之印` → 召唤 3 名 `typeId=7` 幻影执行官掉落 3 张 `社员专用的ID卡` → 3 合 1 合成 `游戏解除钥匙`）、平级线 `【我想要领略真正的红杀之力】` / `黑色碎片` / `破灭之诗`（替换真红暮+`■`+离子暴）及 `useItemRenameLocked` 关键剧情道具防伪拦截。
- **#3 成就局内判定与头衔展示**（74/89 已上线）：已落地 30Hz 异步 `AchievementEvaluator` + `PlayerRuntime` 局内标记 + SQLite 切糕/积分/重复头衔转 50 切糕闭环，`achievements.json` 已开启 `74/89` `judgeReady: true`（含 `#67/#100/#101/#102` 及每日挑战 `#600` 联动），接入局内右上角成就 Toast 与 `activeTitle` 头衔微章；待后续拍板重设：`15/89` 不适用或依赖后续 2D 系统的成就判定规则与房间平衡向 `entryBonus` 开关。

### M2 · 大厅页面与社团深度
- **#4 上级与特殊社团体系**：基于 `ClubSpec.tier` 与 `AttachClubLocked`，实装特殊/上级社团、`ZB` 称号卡（`「元素大师」称号卡` / `神秘的「🥚」`）局内转职及 `RightMenu.vue` 解锁条件展示。
- **#5 大厅状态页与站内信**：`/map` 实时 2D 棋盘、`/news` 场外进行状况实时窥探与三态 `/winner` 均已上线；正按「**自底向上 4 层架构（Layer 1 引擎/仓储 → Layer 2 HTTP API/TS SDK → Layer 3 全门户功能页 → Layer 4 卷宗视觉迁移）**」一次性打通 `/alive`、`/rank`、`/messages` 及首页 `详报 →` `?room=` 透传；详见 [portal_pages_integration_plan.md](./portal_pages_integration_plan.md)。
- **#6 帮助百科与伤害计算器**：纳入自底向上施工体系，Layer 2 提供公开只读 `/api/config/{maps,npcs,items,combat-math}`（含跨表材料出处反查与 Go 2D 战斗数学系数），Layer 3 一次接通 `/help/{intro,mix,map,npc,items,calculator}` 全 6 页。
- **#16 全站子页面卷宗视觉渐进迁移**：基于 [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md)，作为自底向上第 4 层（Layer 4）在全部功能底座完工后统一换装；保留经典版（`!isNeoUi`）、`GameArena.vue` 战斗 HUD 与 `/dev` 暗色工作台不动。
- **#17 `/alive` 场外互动彩蛋评估**：记录原版 `alive.php` 中开局 10 分钟内「切糕刚不灵」冠军竞猜与停激活前「切糕外卖快递员 NPC」机制，待确认是否纳入 2D 版及开放范围。
- **#7 武器占位与剧情道具**：已迁移 55 项原版特殊道具及 `破灭之诗` 全链 + `调制解调器` + 隔离式控制台子面板；待清理 `WB` 弓弩、复合武器（`WKP`/`WCP`/`WGK`）与素材刃占位，以及确认 4 个未收录搞笑按钮（`【我太帅/棒/强/牛啦！】`）与 23 项纯合成/纪念 `Y/Z` 道具方案；同步勾选 [item_catalog_refactor_plan.md](./archive/item_catalog_refactor_plan.md) Phase 6。
- **#14 死亡笔记交互弹窗**：`■DeathNote■` 与 `四面亲手制作的■DeathNote■` 的 2D 跨图/视野目标录入交互方案及 `#64 DeathNoter` 成就判定待确认。
- **#15 幻境解离与完整 RP 业力**：`『C.H.A.O.S』` → 三卡 → `『G.A.M.E.O.V.E.R』` 触发 `end7` 与完整 RP 业力增减规则待拍板。
- **#12 常驻 35 图大房间 + 自建小房间体系**（Phase A 已上线，[standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md)）：已落地 35 图常驻 `standard` 公共大房间（30 分钟禁区 / 3 禁停激活+连斗+散队+关逃避+存活判胜 / 终局 5 分钟自动重开 `RoundNum++`）、玩家自建 11 图 `quick` 小房间（终局后自动解散销毁）以及对照 `index.php` 重构的 [LobbyView.vue](../client/src/components/LobbyView.vue)；下一阶段 Phase B~E 推进 Stage 3~5 刷物、商店阶段锁、NPC 补齐、`story_deferred` 剧情道具及地图 `events`。

### M3 · 视听体验与内容完善
- **#8 终局 Boss 多阶段动作战**：红圈/扇形地面预警、阶段切换演出、仇恨切换优化与 Boss 俯视大贴图。
- **#9 战斗音效与美术贴图**：扩展 `audio.ts` 挥砍/命中/受击/开箱/摸尸/合成/解锁音效，补全 `chest_open.png`、`mine_wd.png`、符札/飞刀/斩弧贴图及角色俯视帧评估。
- **#10 Neo UI 与开发者工坊优化**：`neo` 宽屏重排、`DevMapEditor.vue` 门洞与碰撞叠层预览、室内屋顶/门窗半透明过渡、工坊调优地图配置审定入库。
- **#11 观战、录像回放与空想梦境**：阵亡自由观战、30Hz 录像录制与 `/record` 回放器；已考据 `legacy/backend/vnworld.php` 原版实为玩家原创合成提交工坊（`vnmix`），开工前需确认 `/vnworld` 采用原创合成工坊、剧情大厅或双标签共存。

### M4 · 长期拓展与高并发压测
- **#13 协议性能、反作弊与训练靶场**：Protobuf/二进制快照、速率与位移反作弊、100 CCU 自动化压测、单人训练靶场与自定义键位/HUD 缩放。

---

## 四、已完成阶段归档（基准盘点）

| 阶段 / 专项 | 核心交付摘要 | 对应记录文档 |
|---|---|---|
| **M0 ~ M2 核心引擎与 11 图快局** | 30Hz 环面仿真、11 图随机抽取与 `3s+1s` 传送、NPC 演化与阶段刷怪、禁区推进与 SQLite WAL 持久化 | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) |
| **Phase 0 ~ 5 中央物品图鉴化** | `items/*.json` 中央图鉴、`TemplateID` 引用解析、`catalog-ctl` 校验与管理员图鉴台 | [item_catalog_refactor_plan.md](./archive/item_catalog_refactor_plan.md) |
| **Phase 6 ~ 7 武器子类与去泄密** | 21 武器子类分化、斩/殴/空手/枪托挥舞动画、地面像素图标、恢复经典默认 UI、全端英文代号清理 | [phase6_weapon_subclass_design.md](./archive/phase6_weapon_subclass_design.md), [phase7_cleanup_swing_icons_plan.md](./archive/phase7_cleanup_swing_icons_plan.md) |
| **Phase 8 建筑遮挡、雷达与工坊** | 7 生态室内墙体、服务端 LOS 与 2D 实时墙影、13 张建筑贴图、掉落平摊、AI 防抽搐、圆形战术雷达、`/dev` 四大编辑器 | [phase8_buildings_los_ai_radar_devstudio_retrospective.md](./archive/phase8_buildings_los_ai_radar_devstudio_retrospective.md) |
| **近期专项（2026-12）** | NPC 台词与遗言播报、`OpeningStoryModal` → 通用多幕 `StoryModal`、六系技能重整与去突兀右键、移除入场 3 补给包、还原旧版资料/129 头衔/89 成就/切糕兑奖系统、**去除预选社团改为局内技能页下拉挂载**、**M1 胜利判定机核心（`end1~end6` & 死斗）**、**完整原版 `end3` 解锁钥匙任务链（`挑战者之印`→三执行官→3 碎片→`游戏解除钥匙`+四条红暮分支）**、**74/89 成就局内自动判定与 Toast/头衔联动** | [player_profile_achievements_titles_plan.md](./archive/player_profile_achievements_titles_plan.md), [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) |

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
| [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) | M1 胜利判定机（`end1~7`/死斗）与通用 `StoryModal` 详设 |
| [dts2d_asset_manifest.md](./dts2d_asset_manifest.md) | 美术贴图资源清单与热替换规范（待补项归入 `#8`/`#9`） |

> 历史已完成阶段文档已归档至 [`docs/archive/`](./archive/)（详见 [docs/README.md](./README.md)）。
