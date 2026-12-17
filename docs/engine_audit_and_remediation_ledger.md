# 常磐大逃杀 2D（DTS-2D）引擎现状盘点与修复台账

> **文档定位**：针对现有 Go 30Hz 服务端引擎（`server/internal/engine/`）与 PixiJS + Vue 3 客户端运行时的全面源码审计基线，用于指导下一阶段玩法转型前的“引擎止血修复与底层重构”。  
> **配套策划文档**：[gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md)  
> **审计日期**：2026-12-17（当前阶段仅收口归档文档，暂不直接修改业务代码）

---

## 一、总体成熟度评分卡

| 评估维度 | 评级 | 核心定性 |
|---|---|---|
| **工程架构与数据规范** | ★★★★☆ | 30Hz 单房独立 Goroutine、强类型 DTO、`judge_*` 纯判定分离、服务端权威防透视与双端口管理后台已成形；但 `w.mu` 单粗锁与超大单体文件已开始拖累演进 |
| **物理、碰撞与同步手感** | ★★☆☆☆ | 具备预测/插值/延迟补偿框架，但存在**高速子弹穿墙穿人、草丛全员回弹、位移技能无预测、0 击退/顿帧/震屏**等动作底盘硬伤 |
| **武器与战斗管线** | ★★★☆☆ | 六系原型很有辨识度（殴蓄力子类、斩偏折、灵虚化、爆雷烟雾、投弹弓、重枪开镜、8 套东方弹幕）；但受原版**多层命中后概率骰子 + 数值膨胀 + 无动作技能**拖累 |
| **NPC / Boss 与 AI 生态** | ★★☆☆☆ | 潜行/草丛/墙体视野接入良好；但**零拐角寻路**、全库 126 个 NPC 仅 1 个定制招式（黑幕 5 连弹幕），且大量原版 Boss 直接加载**百万至三千万血**未缩放数值 |
| **世界拓扑与对局节奏** | ★★☆☆☆ | 35 图实际为 **7 套相似广场模板旋转 4 次**；快局 2 禁在最后 3 图塞入怪海且缺 1 图决赛圈；低人数局与单人死亡房存在死锁与僵尸房问题 |
| **客户端渲染与性能健康** | ★★☆☆☆ | 分层世界与攻击提示扎实，但存在 **5 处 PixiJS GPU 纹理泄漏**、30Hz 深度 Vue `ref(snap)` 代理开销与 60fps 全屏 CPU 重绘上传战争迷雾 |

---

## 二、值得继承的扎实底座

以下资产与架构可直接作为新玩法重构基石，无需推倒重来：

1. **服务端权威防透视裁剪**：[judge_visibility.go](../server/internal/engine/judge_visibility.go) 与 [snapshot_builder.go](../server/internal/engine/snapshot_builder.go) 已实现基于墙体 LOS、草丛、烟雾、射系扇形视野与重枪开镜的服务端视野裁剪，并对敌方血量/攻防状态进行定性脱敏（`FormatHPState`）。
2. **高辨识度 2D 武器原型雏形**：殴系蓄力子类（铁鞭盲区、拳套突进回扫、板砖追击窗，见 [weapon_pipeline.go](../server/internal/engine/weapon_pipeline.go)）、斩系弹幕偏折、爆系多雷与烟雾掩护、投系反拉抛物线越墙、以及 60 张灵系符卡的 8 种弹幕预设。
3. **完备的外围房间与配置管线**：标准大房/小房/沙盒生命周期、断线重连宽限、SQLite 战绩与历史优胜存档、双端口管理员隔离台与可视化 JSON 配置中心。

---

## 三、引擎问题总汇台账（`E-01` ~ `E-20`）

### A. P0 物理、同步与手感底盘（✅ 已收口基础 P0 修复）

| 编号 | 模块 | 问题现象与真实成因 | 主要源码位置 | 状态 / 修复落点 |
|---|---|---|---|---|
| **E-01** | 弹道碰撞 | `stepProjectiles` 仅在帧末做 `pointInsideObstacle` 与 `TorusDistSq` 离散点检，未调用现成线段碰撞；30Hz 下 `WG`/`WJ`/`c4_sniper` 高速弹道易穿墙穿人 | [projectile_sim.go](../server/internal/engine/projectile_sim.go)<br>[lagcomp.go](../server/internal/engine/lagcomp.go)<br>[los.go](../server/internal/engine/los.go) | ✅ 已修复并验收：`stepProjectiles` 改为全路径扫掠线段-障碍（`segmentObstacleHitDist`）与线段-圆命中排序，统一高抛越盾与 `deflect` 更新 `BaseYaw`/`OrigSpeedMps` |
| **E-02** | 客户端预测 | 服务端把“站在草丛内”写入 `ActorView.Stealth`，客户端预测看到 `stealth` 即锁成爆系潜行移速 `0.8 m/s`，与服务端冲突导致进草回弹；缺少 `AttackWindup` 减速与位移同步重放 | [predictor.ts](../client/src/game/predictor.ts)<br>[snapshot_views.go](../server/internal/engine/snapshot_views.go)<br>[messages.go](../server/internal/protocol/messages.go) | ✅ 已修复并验收：新增 `camoStealth` 与 `attackWindup` 协议字段，仅 `camoStealth` 锁定爆系潜行移速；预测步补齐 5 步二分贴墙钳制与状态标记同步重放 |
| **E-03** | 延迟补偿 | 仅 `WG`/`WJ` 直弹首帧启用且命中无弹迹；客户端 `clientTick` 未扣减插值缓冲；`WF` 光束与近战/灵波墙体遮挡未对齐回溯坐标 | [lagcomp.go](../server/internal/engine/lagcomp.go)<br>[net.ts](../client/src/game/net.ts)<br>[weapon_pipeline.go](../server/internal/engine/weapon_pipeline.go) | ✅ 已修复并验收：客户端 `clientTick` 对齐插值缓冲偏移；`tryLagCompBulletHit` 补短程 `tracer`；光束与近战/灵波墙体遮挡统一核对命中/回溯坐标 |
| **E-04** | 移动与打击感 | `moveActorWithSlide` 仅二元拒步无贴墙钳制与推出解嵌；补帧位移漏判地面陷阱；客户端弹道无帧间插值在 60+Hz 下跳帧（空 `InputQueue` 按现有协议契约保持零移动防重放倍速） | [world_geo_spawn.go](../server/internal/engine/world_geo_spawn.go)<br>[actor_step.go](../server/internal/engine/actor_step.go)<br>[renderer.ts](../client/src/game/renderer.ts) | ✅ 已修复并验收：实现 `resolveObstacleOverlap` 脱困 + 5 步二分贴墙滑行；补帧路径接入 `stepTrapsLocked`；客户端增加 `projInterp` 弹道平滑外推 |
| **E-05** | 视野与遮挡 | `CombatFloats`/`Slashes`/`Smokes` 无距离与 LOS 剔除；烟雾仅隐藏云内目标而不阻断隔烟视线 | [snapshot_builder.go](../server/internal/engine/snapshot_builder.go)<br>[judge_visibility.go](../server/internal/engine/judge_visibility.go) | ✅ 已修复并验收：`Slashes`/`Smokes`/`CombatFloats` 接入视野距离与墙体 LOS 过滤；`isHiddenFrom` 增加射线与烟雾圆交点遮蔽 |

### B. P0 性能、并发与显存健康（✅ 已收口基础 P0 修复）

| 编号 | 模块 | 问题现象与真实成因 | 主要源码位置 | 状态 / 修复落点 |
|---|---|---|---|---|
| **E-06** | 客户端显存 | `chestNodes`/`corpseNodes`/`actorNodes`/`itemNodes`/`floatNodes` 5 个对象池清理时漏调 `.destroy({ children: true })`，持续泄漏 `Pixi.Text` GPU 纹理 | [renderer.ts](../client/src/game/renderer.ts) | ✅ 已修复并验收：封装 `destroyPooledRoot` / `clearPooledNodes`，回收和销毁阶段统一释放全部子树与文本纹理 |
| **E-07** | 客户端 CPU/GPU | `GameArena.vue` 深度 `ref(snap)` 递归代理快照；`fogPass.ts` 每帧高分辨率 CPU 重绘并上传战争迷雾 | [GameArena.vue](../client/src/components/GameArena.vue)<br>[fogPass.ts](../client/src/game/renderer/fogPass.ts) | ✅ 已修复并验收：`snap` 改为 `shallowRef` + `markRaw`；`fogPass` 降低迷雾纹理尺寸并收紧移动/转向阈值与邻近墙体裁剪 |
| **E-08** | 服务端热路径 | 单 tick 重复重建空间网格；`z.visionWalls()` 每帧全量哈希障碍物；快照重复 `ItemSpec.Compile()`；阵亡 NPC 滞留 `w.actors`；`Room.Step` 同步阻塞检查结算 | [sim.go](../server/internal/engine/sim.go)<br>[los.go](../server/internal/engine/los.go)<br>[room.go](../server/internal/engine/room.go)<br>[combat.go](../server/internal/engine/combat.go) | ✅ 已修复并验收：按 `tick` + `zoneIndexDirty` 去重网格重建；`visionWalls` 改 O(1) 版本缓存；增加 `ensureItemCompiled`、战斗死亡 NPC 清理与 `IsEndedFast`/`TriggerSettleAsync` |

### C. P1 武器、技能、陷阱与商店断裂

| 编号 | 模块 | 问题现象与真实成因 | 主要源码位置 | 建议修复方向 |
|---|---|---|---|---|
| **E-09** | 武器原型破损 | 28 把复合武器（`w_compound`）共吃近战占位，导致枪刃射程 `2.2m`、爆雷爆炸半径 `0m`；5 把 `WB` 弓箭被折叠进 `WC`，`复合弓`/`落月弓` 射 1 箭即碎、4 种 `GA` 箭矢无法装填、`"B"` 数学表死代码 | [weapon_actions.json](../server/data/weapon_actions.json)<br>[sim.go](../server/internal/engine/sim.go)<br>[judge_combat.go](../server/internal/engine/judge_combat.go) | 为 `WKP`/`WGK`/`WFK`/`WCP`/`WDG`/`WCF` 建立真正双模/主从动作参数；恢复 `WB` 弓独立类与 `GA` 装填链 |
| **E-10** | 社团技能失效 | `SuperArmor` 仅作展示不免疫眩晕；射系 `wg_roll` 无无敌帧；投系疾跑/爆系潜行点按扣体、长按 0 耗体；`wc_homing` 因 JSON 缺 `homingDegPerSec` 失效；`c1_stalk` 冲刺在 201/202 把蓄力殴武上跳过；`c9_heartfire` 叠乘变 `3×` 物理 + 40 真伤；60 张符卡漏掉灵系被动减速与冻结；4 个社团缺 `E` 主动技 | [actor_step.go](../server/internal/engine/actor_step.go)<br>[skills.go](../server/internal/engine/skills.go)<br>[weapon_pipeline.go](../server/internal/engine/weapon_pipeline.go) | 修复技能计时/无敌/霸体/倍率 Bug，并将 6 系社团从隐形数值开关升级为清晰动作套件 |
| **E-11** | 战斗管线细节 | `weaponCycleNorm` 查大类不查子类导致 `wk_claw` 白嫖 >2× DPS；`wk_deflect` 可半空弹反高抛物且反弹曲线弹幕不更新 `BaseYaw`；`S`（消音）旗标未静音雷达声纹，`v/X/x/R/l/g` 旗标无实现；`WN` 连击步数未设重置窗次帧即清零；SFX 仅有 4 个合成蜂鸣 | [combat.go](../server/internal/engine/combat.go)<br>[projectile_sim.go](../server/internal/engine/projectile_sim.go)<br>[audio.ts](../client/src/game/audio.ts) | 改按 `weaponClass` 查攻速归一化；修正弹反规则与消音检测；补齐近战挥砍/命中/受击/位移/换弹/开箱音效 |
| **E-12** | 陷阱/宝箱/商店 | `stepTrapsLocked` 陷阱击杀数据碎片后 `delete(w.actors, a.ID)` **直接删掉已演化二阶段女主**；排雷器条件 `tr.Effect >= sweeper.Effect \|\| sweeper.Effect >= tr.Effect` 永真；大箱高阶池 `"itemhigh"` 错拼为 `"itmhigh"` 恒空；`randomFSW` 为空壳；商店不校验 `num` 库存与 `area` 阶段锁且 194 件商品无分类 | [traps.go](../server/internal/engine/traps.go)<br>[spawns.go](../server/internal/engine/spawns.go)<br>[actions.go](../server/internal/engine/actions.go) | 立刻修复陷阱删 Boss、排雷器判定与拼写错误；补全商店分类、阶段解锁与库存扣减 |
| **E-18** | 配置死字段 | `weapon_actions.json` 中 `activeSec`/`comboSteps`/`comboWindowSec`/`vulnMult`/`noPierce` 在 Go 中被硬编码忽略；`combat_math.json` 仍堆放大量未读的文字版探索/隐蔽/反击旧表 | [weapon_actions.json](../server/data/weapon_actions.json)<br>[combat_math.json](../server/data/combat_math.json) | 收敛或激活 JSON 配置字段，删除死配置避免改表无效 |
| **E-19** | 结算内部矛盾 | 种火（Type 92）`B`/`b` 挂在武器位但 `defArmorFlags` 未采集武器位；`c5_higheg` `ignoreAllDef` 直接全穿 `B`/`b`/`h`；`n`/`y` 贯穿在代码中仅写死 `25%` 低于原版 `35%` | [combat.go](../server/internal/engine/combat.go) | 按新版「`B`/`b` 过热结界 + `h` 单次限伤 + 近身三抽力场」规则统一重写命中后结算管线 |

### D. P1 世界、AI、地图与终局规则

| 编号 | 模块 | 问题现象与真实成因 | 主要源码位置 | 建议修复方向 |
|---|---|---|---|---|
| **E-13** | NPC AI 生态 | `steerAroundObstaclesLocked` 仅做单步 8 方向探测，进房间/绕墙极易卡门框；126 个 NPC 仅黑幕 `Acg_Xilin` 有 1 个定制弹幕；`BossPhase` 等 7 个字段写入未读；多阶段演化硬编码仅限 `Type 14` | [npcs.go](../server/internal/engine/npcs.go)<br>[area_restriction.go](../server/internal/engine/area_restriction.go)<br>[state.go](../server/internal/engine/state.go) | 增加轻量流场/网格寻路；激活 `BossPhase` 与预警圈招式框架；数据化多阶段演化表 |
| **E-14** | Boss 数值断层 | `npc_spawn.go` 仅重调 10 个基础 `typeId`，红暮(`7.5k~75k HP`)、执行官(`25.5k HP`)、SCP(`8.89M HP`)、Dark Force(`30M HP`)、英灵殿(`10M HP`) 直接吃原版未缩放数值 | [npc_spawn.go](../server/internal/engine/npc_spawn.go) | 将主线中型 Boss（执行官/红暮常规态）调整至 2D 动作预算；为高难长线天神/SCP/武神设计机制化攻略线而非纯数值墙 |
| **E-15** | 地图同质化 | 34/35 张地图 JSON 无自定义障碍物，全部靠 7 套“广场+双角屋”模板按 `ID % 4` 旋转；水体、室内与 11 图 `events` 字段均为装饰或未消费 | [map_layouts.go](../server/internal/engine/map_layouts.go)<br>[map_07.json](../server/data/maps/map_07.json) | 建立 35 图明确职能分工与差异化地形+专属可交互装置，接入 `events` 环境机制 |
| **E-16** | 快局密度与收束 | 快局（11 图）未按图数缩放 `map_99`（每图塞 ~285 地物）与 `Type 90`（0 禁 35 怪/图，2 禁后最后 3 图塞 ~300 怪且不降频）；终局从 3 图直接跳 0 图全灭，缺 1 图决赛圈 | [spawns.go](../server/internal/engine/spawns.go)<br>[npc_spawn.go](../server/internal/engine/npc_spawn.go)<br>[area_restriction.go](../server/internal/engine/area_restriction.go) | 按开图比例缩放快局地物/小兵，且区分剧情高密刷怪图；补全 1 图决赛圈 |
| **E-17** | 终局与状态机 | `end7`（幻境解离）完全不可达；单人房阵亡后因 `PeakPlayers < 2` 与 `ValidPlayers` 仍计死人变成僵尸房；快局连斗不散队但禁退队禁友伤致最后 2 名队友死锁；`■DeathNote■`/`『C.H.A.O.S』` 等悬空 | [judge_victory.go](../server/internal/engine/judge_victory.go)<br>[social.go](../server/internal/engine/social.go)<br>[items_special.go](../server/internal/engine/items_special.go) | 接入 `end7` 流程；单人房全灭即时收束；快局连斗前明确散队或支持队伍共胜；补齐或清理半成品剧情道具 |
| **E-20** | 代码体量债务 | 全仓 16 个文件超过 800 行硬上限（`GameArena.vue` 2605L、`renderer.ts` 1864L、`RightMenu.vue` 1791L、`items_special.go` 1376L 等），后续改动耦合风险高 | [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) | 随重构窗口逐步拆分为“输入/预测/渲染通道/HUD/战斗/道具行为”独立模块 |

---

## 四、核心症结总结（为何必须从“还原”转向“玩法适配”）

当前引擎的根本矛盾不在于缺少内容，而在于**把异步网页点击游戏（PHPDTS）的底层契约原样照搬进了 30Hz 实时 2D 动作沙盒**：

1. **即时走位输入 × 赌场随机输出**：命中后还要过 11 层随机骰子，75% 概率抹消与高伤反噬让实时操作失去正向回报。
2. **孤立传送格与无职能肥瘦图**：固定刷物导致好图扎堆、垃圾图无人问津，而零散木桩小兵拖累跑图兴致。
3. **开局全解锁复杂墙 × 缺乏长线复玩驱动**：2,476 件物品一上来全暴露给新手，而局外缺少类似《以撒》/《000服》卡片册的解锁盼头。
4. **动作反馈与高频操作税倒挂**：6 格包+摸尸读条+手动药剂+4 个合成音效，尚不足以支撑“爽快的幸存者刷怪 + 紧张的 2D 潜行 PvPvE + 有机制的 Boss 攻坚”。

> 针对以上问题的新版玩法重塑与系统拆解方案，详见 [gameplay_redesign_and_2d_adaptation_spec.md](./gameplay_redesign_and_2d_adaptation_spec.md)。
