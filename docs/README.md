# 常磐大逃杀 2D（DTS-2D）文档中心索引

> 本目录只保留**现行权威规范、活跃路线图与在建专项规划**；已完成阶段的历史设计稿、清单与复盘文档统一归档于 [`archive/`](./archive/)。

---

## 一、活跃权威规范（`docs/`）

| 分类 | 文档 | 定位与职责 |
|---|---|---|
| **开发治理** | [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) | 架构分层、判定/执行分离、唯一协议源、热路径红线、文件体量棘轮与提交门禁 |
| **路线看板** | [ROADMAP_AND_BACKLOG.md](./ROADMAP_AND_BACKLOG.md) | 长期 Milestone、Issues 进度追踪与阶段归档索引 |
| **接口契约** | [dts2d_api_catalog.md](./dts2d_api_catalog.md) | HTTP / WebSocket 全量接口索引、缓存策略与前后端协作约定 |
| **核心引擎** | [dts2d_gameplay_and_engine_design.md](./dts2d_gameplay_and_engine_design.md) | 2D 俯视角核心玩法、30Hz 权威物理/战斗/AI 引擎总体设计 |
| **NPC 设计** | [npc_behavior_design_spec.md](./npc_behavior_design_spec.md) | 23 个 `typeId`、126 条 NPC 行为模板、Boss 招式编排与未落地 Issue 依赖清单 |
| **技能架构** | [modular_skill_architecture.md](./modular_skill_architecture.md) | 原版全量技能与功能二次对齐、统一 `skills.json` 模组、玩家/NPC 双驱动器、头衔独占技与 DIY NPC 组装规范 |
| **引擎台账** | [engine_audit_and_remediation_ledger.md](./engine_audit_and_remediation_ledger.md) | 现有 Go+PixiJS 引擎全链路审计评分、20 项底层 Bug 台账（`E-01`~`E-20`）与症结诊断 |
| **玩法转型** | [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md) | `/grill-me` 收口：ARC Raiders 式 PvPvE、幸存者刷怪、五维局外、`B/b` 过热结界、35 图职能与 2.5D 管线策划案 |
| **多端与 3D 评估** | [standalone_client_and_3d_architecture_evaluation.md](./standalone_client_and_3d_architecture_evaluation.md) | 独立客户端拆分架构、Go 后端性能上限、俯视角 3D 迁移评估（Unity/Godot/UE）及去浏览器/换协议隐患清单 |
| **胜利与结局** | [victory_judge_and_endings_design.md](./victory_judge_and_endings_design.md) | Victory Judge 全结局条件（`end1~end7`/死斗）与多幕 `StoryModal` 规则 |
| **房间生态** | [standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md) | 35 图常驻公共大房间 + 11 图自建小房间规则与演进缺口盘点 |
| **门户接入** | [portal_pages_integration_plan.md](./portal_pages_integration_plan.md) | 门户子页面接入、大厅情报合集与卷宗迁移动向 |
| **视觉规范** | [neo_dossier_ui_design_system.md](./neo_dossier_ui_design_system.md) | Neo 默认界面、调查卷宗大厅与战场配色 |
| **战斗布局** | [neo_battle_arena_docked_layout_design.md](./neo_battle_arena_docked_layout_design.md) | 悬浮布局、旧版角色属性对照、整备拾取与 Esc 设置 |
| **战场渲染** | [battlefield_rendering_architecture.md](./battlefield_rendering_architecture.md) | PixiJS v8 26 层战场渲染栈、地图装置/NPC/弹幕/迷雾管线与天气系统一~三期工作记录 |
| **渲染重构** | [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md) | 方案 B 战场渲染管线性能优化与迁移施工案：声明式 Prefab 注册表、Split-Layer 合批、零 GC 对象池与 B1~B4 拆解路线 |
| **地图预制体** | [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) | 整图 Prefab 模板化（35 主图 + 7 命名双分支独立建档）、轮换直载与前后端群系/天气解耦方案（MP1~MP4） |
| **容器与掉落** | [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) | 容器模板 Prefab、有限库存多池、禁区广播休眠解锁/补货与 4 种交互脚本重构规范（`#35` 前置底座，L1~L4） |
| **42图设计台账** | [map_42_design_and_art_manifest.md](./map_42_design_and_art_manifest.md) | 全量 42 套独立地图（`00 → 34`）逐图空间布局、容器/多池设计稿与去重美术素材生产总清单 |
| **实体与资产治理** | [map_entity_and_asset_governance.md](./map_entity_and_asset_governance.md) | 四级嵌套 Prefab（L1 原子件 → L2 房屋单元 → L3 建筑整体 → L4 地图）、先组装后生 L3 外观贴图 IoU 验收、9 项语义区域属性与三级工坊长期规范 |
| **道具贴图治理** | [item_and_projectile_art_governance.md](./item_and_projectile_art_governance.md) | 道具/武器/防具/饰品/射弹 1 对 N 解耦绑定、Neta 考据与 NPC 头像双参考套装锁风、上下 2×1 双视图、角度校对校准与灵系 A/B/C 分级规范 |
| **重构工作日志** | [map_logic_refactor_worklog.md](./map_logic_refactor_worklog.md) | 地图逻辑重构阶段进度、改动锚点、验证命令结果与实机抽检记录（省去跨轮重复验证） |
| **美术资产** | [dts2d_asset_manifest.md](./dts2d_asset_manifest.md) | 道具/武器/地形/UI 贴图清单、复用路径与 `assets.ts` 对应关系 |

---

## 二、历史归档文档（`docs/archive/`）

| 文档 | 原属阶段 / 说明 |
|---|---|
| [realtime_2d3d_architecture_brainstorm.md](./archive/realtime_2d3d_architecture_brainstorm.md) | 早期即时制与技术选型头脑风暴记录 |
| [frontend_layout_ui_review.md](./archive/frontend_layout_ui_review.md) | `v0.2.0-beta.4` 前端布局评审（已被方案 B 瘦身与卷宗规范继承） |
| [item_catalog_refactor_plan.md](./archive/item_catalog_refactor_plan.md) | Phase 0~5 物品中央图鉴重构记录（Phase 6 尾项归入 Roadmap `#7`） |
| [phase6_weapon_subclass_design.md](./archive/phase6_weapon_subclass_design.md) | Phase 6 武器 21 子类分化与攻击模块设计书 |
| [weapon_subclass_inventory.md](./archive/weapon_subclass_inventory.md) | Phase 6 全武器模板子类清点清单 |
| [phase7_cleanup_swing_icons_plan.md](./archive/phase7_cleanup_swing_icons_plan.md) | Phase 7 默认 UI、挥舞动画、像素图标与代号去泄密实施记录 |
| [phase8_buildings_los_ai_radar_devstudio_retrospective.md](./archive/phase8_buildings_los_ai_radar_devstudio_retrospective.md) | Phase 8 建筑遮挡、LOS、战术雷达与 `/dev` 工坊复盘 |
| [player_profile_achievements_titles_plan.md](./archive/player_profile_achievements_titles_plan.md) | 个人档案、129 头衔与 89 成就系统实施规划（核心已落地） |

---

## 三、文档维护规则
1. 修改任何接口路由或 DTO 结构，必须同步更新 [dts2d_api_catalog.md](./dts2d_api_catalog.md)。
2. 禁止在活跃文档中使用机器本机绝对路径（例如使用项目根相对路径 `./xxx.md` 或 `../server/...`，避免本机盘符 URI）。
3. 已封板的专题规划文档经确认后统一移入 `./archive/` 并同步更新本索引与 [ROADMAP_AND_BACKLOG.md](./ROADMAP_AND_BACKLOG.md)。
