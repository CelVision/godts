# 下一阶段设计文档：游戏胜利判定机（Victory Judge）与全结局剧情弹窗系统

> 本文档面向 **ACFUN 大逃杀 2D（dts2d）** 下一阶段的胜负判定机与结局演出系统，完整梳理旧版 `legacy/backend/` 的所有结局模式、触发道具链、双视角结局剧本与 CG 资源，并给出 30Hz 实时服务端胜利判定机、客户端通用 `StoryModal` 结局复用播放器与分阶段实施路线。

---

## 一、原版 ACFUN 大逃杀全结局考据总表

依据 `legacy/backend/gamedata/cache/resources_1.php`（`$gwin`）、`include/system.func.php`（`gameover` / `add_once_area` / `duel` / `get_credit_up`）、`include/game/item.func.php` 与 `templates/default/{ending_story,end,ending}.htm`，原版共有 **8 种正式 `winmode`（`0~7`）**，外加 **死斗模式（`gamestate=50`）** 与 **个人阵亡结算（`hp<=0`）**：

| `winmode` | 代号 / 名称 | 触发条件（原版逻辑） | 优胜记录与团队共享 | 原版战力/积分奖励 | 结局剧本结构 | 现 2D 数据/代码盘点状态 |
|---|---|---|---|---|---|---|
| `0` | **程序故障** (`end0`) | 异常兜底状态 | 不记优胜者（仅记最高杀敌与场次信息） | 0 | 错误提示页 | 预留给服务异常/强制停机兜底 |
| `1` | **全部死亡 / 全部禁死** (`end1`) | 全图禁区关闭后无人存活，或停止激活后全员阵亡（`validnum > 0 && alivenum == 0`） | 不记优胜者（记最高击杀者 `hkp`） | 0 | 个人死亡页 / 全灭播报 | `npcs.go` 第 3 禁已实现 `end1_all_restricted`；缺「场上存活归 0（如双杀同归/毒死/反噬死）」自动结算 |
| `2` | **最后幸存** (`end2`) | 停止激活后（`gamestate >= 30` 或进入连斗 `combo`）场上存活玩家仅剩 1 人（`alivenum == 1`），该玩家 `state=5` | 记录唯一幸存者为 `winner` | `+200` | 经典版长独白 + **新版 5 幕（`story_ne2.png`, `story_ne3.png` 红钥匙/蓝钥匙抉择）** | **未接入**：当前 `alivenum == 1` 不会自动触发胜利 |
| `3` | **锁定解除** (`end3`) | 玩家使用「**游戏解除钥匙**」（原版击败三大幻影执行官/合成获取，`state=6`） | **允许同队共享胜利与成就**（`teamID` 相同且非 NPC） | `+500` | **解禁者 6 幕**（红暮全息通话谈判 + 崩坏伏笔）+ **非解禁者 1 幕**（白光散去） | 物品与合成公式已在 `server/data/items/special_materials.json` 与 `recipes.json`（含✦钥匙碎片等），**尚缺 NPC 掉落验证与 `useItem` 触发 `gameover` 钩子** |
| `4` | **无人参加** (`end4`) | 开局无人激活并达到禁区上限（`validnum <= 0`） | 仅记录空局日志 | 0 | 无胜者结算页 | 2D 多房间模式下可对应「无人房超时自动休眠/结束」 |
| `5` | **核爆全灭** (`end5`) | 玩家使用「**奇怪的按钮**」触发 1~10 骰点：<br>• `1..4`（40%）：无效并消耗按钮<br>• `5..7`（30%）：引爆电子病毒核弹（`end5`）<br>• `8..10`（30%）：按钮爆炸自杀（`death('button')`） | 记录引爆者为 `winner` | `+100` | **引爆者 4 幕**（`story_ne4.gif` 天球仪/E.V.A. 核爆 + 红暮冰炎会议室）+ **非引爆者 1 幕** | 物品 `奇怪的按钮` 已在 `special_materials.json` 中，**尚缺 `useItem` 骰点判定与 `end5` 结束流程** |
| `6` | **GM 中止** (`end6`) | 管理员在后台（`gameinfomng.php`）手动中止本局 | 不记优胜者 | 0 | 管理员中止提示页 | `Room.ResetMatch` / Lobby 管理接口已存在，可统一归口为 `end6_gm_abort` 审计结局 |
| `7` | **幻境解离（真结局）** (`end7`) | 集齐道具链并合成「**`『G.A.M.E.O.V.E.R』`**」使用：`『C.H.A.O.S』` 清空背包并根据以下 3 条件生成对应光球，三合一后使用触发 `end7`（原版注：`gamecfg == 2` 快速模式关闭 `end7`，仅标准局可用）：<br>1. `『T.E.R.R.A』`：`ss(歌魂) >= 600 && killnum <= 15`<br>2. `『A.Q.U.A』`：`karma = rp * killnum - def + att <= 2000`<br>3. `『V.E.N.T.U.S』`：使用 `『C.H.A.O.S』` 时背包携带「`黑色发卡`」<br>*(注：元素大师 `club=20` 可在使用 `『C.H.A.O.S』` 满足三条件时直接跳过三卡合成直出 `『G.A.M.E.O.V.E.R』`，同时失去元素口袋)* | **允许同队共享胜利与成就** | `+10000` | **解离者 10 幕**（起源随机词云 -> 守护精灵 Daemon Sprite -> 17 条时间线残响 -> 病毒少女献祭 -> `story_ne1.jpg` Miracle Campfire 剑钥匙 -> Project:■ 后日谈）+ **非解离者 1 幕** | 物品 `『C.H.A.O.S』`、`『G.A.M.E.O.V.E.R』`、`黑色发卡` 及三光球合成公式已入库；**2D 缺 `rp`（人品）累积机制与 `C.H.A.O.V.E.R` 三条件生成逻辑** |

### 附：关键战局阶段与个人阵亡补充说明
1. **死斗模式（`gamestate=50`，道具「杏仁豆腐的ID卡」）**：
   - 使用条件：停止激活之后且尚未进入死斗。
   - 效果：全服通告「所有 NPC 离开战场」（清场/停刷主动攻击型 NPC），强制把存活玩家推入纯粹 PvP 终局淘汰，加快触发 `end2`（最后幸存）或 `end1`。
   - 现状：`杏仁豆腐的ID卡` 已存在于 `special_materials.json` 且 `npcs.json` 中杏仁豆腐描述标注掉落，2D 尚未接入 `duel` 状态阶段与 `ClearOrRetreatNpcsForDuel`。
2. **结局 CG / 成就图标清单（`legacy/backend/public/img/story/`）**：
   - 已需迁移至 `client/public/img/story/` 的结局图资源：
     - `story_ne1.jpg`（`end7` Miracle Campfire 剑钥匙）
     - `story_ne2.png`（`end2` 控制台来电）
     - `story_ne3.png`（`end2` 红蓝钥匙抉择）
     - `story_ne4.gif`（`end5` 电子病毒核弹天球仪蘑菇云）
   - 若沿用旧版个人阵亡特殊彩蛋图，还可评估补充 `gradius.jpg` / `end_D.png` / `end_N.png`。

---

## 二、2D 实时游戏胜利判定机（Victory Judge）架构设计

### 2.1 对局生命周期状态机（`MatchPhase`）

2D 端游采用 30Hz 权威仿真循环（`SimWorld.Step`），不能像 PHP 版那样等待下一次 HTTP 请求才触发结算。必须在引擎层维护严密、幂等的状态机：

```mermaid
stateDiagram-v2
    [*] --> active : 开局 (0禁，允许入场，2区初始禁区)
    active --> stop_entry : 达到停止激活条件(1禁或人数/时间阈值)
    active --> combo : 死亡人数/禁区阶段达2禁连斗阈值
    stop_entry --> combo : 进入2禁或存活人数<=连斗阈值
    stop_entry --> ended : 存活=1(end2) 或 道具触发(end3/end5/end7)
    combo --> duel : 玩家使用「杏仁豆腐的ID卡」清空NPC
    combo --> ended : 存活=1(end2) / 存活=0(end1) / 第3禁全封(end1) / 道具触发(end3/end5/end7)
    duel --> ended : 存活=1(end2) / 存活=0(end1) / 第3禁全封(end1) / 道具触发(end3/end5/end7)
    ended --> active : 结束展示倒计时完成或管理员重置 (Room Reset)
```

### 2.2 判定时机、优先级与并发安全规则

为避免 30Hz tick 内出现「同一 tick 两人同时死亡」「刚引爆核弹同时又有人死亡」「单人测试房一进来就秒赢」的并发错乱，设立唯一权威归口函数 **`w.tryConcludeMatchLocked(req MatchEndRequest)`**：

1. **幂等互斥锁**：
   - `if w.Match.IsEnded() { return false }` —— 一旦某个结局在某 tick 先落锤，同一 tick 后续事件（例如双杀中的第二死、炸死他人同时自己被反伤死）不再覆盖结局类型与优胜者。
2. **优先级顺序（同一 tick 内按事件处理先后）**：
   - **P0（主动胜利/终局道具）**：`end6_gm_abort` > `end3_key_unlock` / `end7_illusion_dissolve` / `end5_nuke_detonate`（道具使用即刻锁盘）。
   - **P1（全图全禁强制结束）**：第 3 禁全部区域封闭触发 `end1_all_restricted`。
   - **P2（存活人数终局检查）**—— 仅在 **`checkSurvivalEndingLocked()`** 内运行，触发点为：玩家死亡、AFK 处决、毒死/踩雷死、离房弃权：
     - 前置条件：`w.Match.PeakPlayers >= 2`（防止单人练习房一进图或退图就误判 `end2` 胜利；单人模式下可通过测试开关或仅开放 `end3`/`end5`/`end7` 路线通关）。
     - 且对局已过「停止激活」门限（`RestrictStage >= 1 || Phase == stop_entry / combo / duel`）。
     - 若人类存活数 `aliveHumans == 0`：
       - 若本局累计激活人数 `TotalJoined == 0` -> `end4_no_participants`；
       - 否则 -> `end1_all_dead`。
     - 若人类存活数 `aliveHumans == 1` 且曾有对手（`TotalJoined >= 2`）：
       - 判定唯一存活玩家胜利 -> **`end2_last_survivor`**。
3. **团队共享胜利归属**：
   - 对于 `end3`（锁定解除）和 `end7`（幻境解离），`Winners []WinnerEntry` 包含触发者与所有 `TeamID != ""` 且未背叛/仍在同一局的玩家，个人状态设为 `state=6` 并在 `match_participants` 中均标记 `is_winner=true`。
   - 对于 `end2`（最后幸存），仅当同队仅剩 1 人或将来扩展「团队最后幸存」开关时再决定是否放开多人吃鸡；首期与原版对齐为个人幸存（先退队或组队互殴后最后一人胜出）。
   - 对于 `end5`（核爆全灭），全图所有人类玩家强制结算 `HP=0`，`WinnerName = 引爆者`。

### 2.3 房间模式策略矩阵

在房间配置 `RoomModeRules` 中显式区分规则开关，防止快速模式规则与经典长局混杂：

| 房间模式 | `stopEntryStage`（停激活） | 允许 `end2` 最后幸存 | 允许 `end3` 解除 | 允许 `end5` 核爆 | 允许 `end7` 幻境解离 | 说明 |
|---|---|---|---|---|---|---|
| `quick`（当前默认 11 区快节奏） | 第 1 禁或开局 3 分钟 | 是（`PeakPlayers >= 2`） | 是 | 是 | **配置开关（默认仅标准局，或快局开放轻量版可选）** | 原版 `gamecfg==2` 禁用 `end7`；建议先保留开关 `AllowEnd7`，默认标准局启用、快速模式默认禁用或经房间选项勾选开启 |
| `standard`（标准 36 区长局，预留） | 满人数或第 2 禁 | 是 | 是 | 是 | 是 | 完整复刻三女主/数据碎片 + 三光球条件 |
| `demo` / 单人靶场 | 永不自动禁死/停激活 | 否（仅人为触发道具结局） | 是（调试可用） | 是 | 是 | 方便单人体验地图、合成与打 Boss |

### 2.4 特殊道具与数值前置条件梳理

为了在下一阶段平滑接通 `end3 / end5 / end7 / duel`，服务端需在 `engine` 补齐 4 个最小模块：
1. **`end3` 游戏解除钥匙**：确认三大幻影/真职人及 `✦钥匙碎片` 合成路径产出完整；在 `useItem` 中识别「游戏解除钥匙」，校验是否处于可结束阶段，触发 `end3_key_unlock`。
2. **`end5` 奇怪的按钮**：在 `useItem` 中执行 `1..10` 骰点（40% 无事消耗，30% `end5_nuke_detonate`，30% 自爆阵亡），并补充宝箱/商店低概率获取途径。
3. **`end7` 幻境解离与 `RP`（人品值）**：
   - `Actor.RP` 字段在 `ActorView` 中已有占位（`rp?: number`），需补全「击杀 NPC/玩家、拆盒/作恶（+RP）与祈祷/特殊道具（-RP）」的简单增减公式，确保 `karma = rp * killnum - def + att <= 2000` 可被精准判定。
   - 在 `useItem` 中实现 `『C.H.A.O.S』` 清包判卡生成（支持歌魂 `SS >= 600 && Kills <= 15`、业力 `karma <= 2000`、背包「黑色发卡」）及 `『G.A.M.E.O.V.E.R』` 触发 `end7_illusion_dissolve`。
4. **死斗模式（`MatchPhaseDuel`）**：使用 `杏仁豆腐的ID卡`（要求 `RestrictStage >= 1`）将全场非必要/普通 NPC 撤离并关闭刷新，保留玩家间死斗判定。

---

## 三、通用剧情弹窗（StoryModal）与结局文本演出设计

目前客户端已建成 `OpeningStoryModal.vue` 与结构化 `StoryPage[]` / `StoryLine[]` 数据模型（支持图片、居中红字横幅、说话人高亮色、逐字打字机、翻页按钮、自动播放与遮罩跳过）。下一阶段可将其泛化重构为统一弹窗基础设施 **`StoryModal.vue`**，避免为结局重写一套轮播器。

### 3.1 协议结构扩展（`WorldSnapshot` + `dialogues.json`）

1. **`server/data/dialogues.json` 新增 `endingStories`**：
   - Key 按 `endingType + role` 组织：
     - `end2_winner`、`end2_other`
     - `end3_winner`、`end3_other`
     - `end5_winner`、`end5_other`
     - `end7_winner`、`end7_other`
     - `end1_all_restricted`、`end1_all_dead`、`end6_gm_abort`
     - `dead_local`（个人中途阵亡结算页，展示死因、凶手、遗言与彩蛋图）
   - 每页 `StoryPage` 新增可选演出字段：
     - `effect?: 'word_cloud_origin' | 'timeline_resonance' | 'crimson_flash' | 'confetti'`（供 `end7` 第 0 页「欢迎来到起源……」随机词云、第 3–4 页 17 条时间线残响动态排版与渐显使用）
     - `subtitle?: string`（末尾加 `■ GAME CLEAR - END #3 ■` 等经典落款印章）
2. **`WorldSnapshot` 新增轻量一次性结构 `ending?: MatchEndingPayload`**（仅 `MatchPhase === 'ended'` 时附带）：
   ```ts
   export interface MatchEndingPayload {
     endingType: string;     // 'end1_all_dead' | 'end2_last_survivor' | 'end3_key_unlock' | 'end5_nuke_detonate' | 'end7_illusion_dissolve' | ...
     title: string;          // e.g. '锁定解除'
     winMode: number;        // 0..7 对齐旧版
     isWinner: boolean;      // 当前视角玩家是否为本局胜者（或同队共赢）
     winnerNames: string[];  // 胜者名单（含队友）
     winnerSerial?: number;  // 挑战者编号 sNo
     killCount: number;
     reason: string;
     durationSec: number;
     autoResetSec: number;   // 本局展示倒计时后房间何时重开
     pages: StoryPage[];     // 已完成 {winner}/{sNo}/{killnum} 插值的结构化分幕剧本
   }
   ```
   *(若某玩家是在战局中早逝且尚未离场观战，战局结束广播时仍可收到 `isWinner=false` 的全局结局剧本，保证「非引爆者 / 非解禁者 / 非解离者」视角能正常弹出！)*

### 3.2 `StoryModal.vue` 双形态切换与交互闭环

1. **复用同一套核心组件**：
   - `OpeningStoryModal.vue` 拆为底层通用组件 **`StoryModal.vue`**，接收：
     - `mode: 'opening' | 'ending' | 'death'`
     - `pages: StoryPage[]`
     - `badgeText: string`（如「开幕剧情」「结局 · 锁定解除」「战败结算」）
     - `allowBackdropClose: boolean`（开幕与结局均允许点击弹窗外半透明遮罩快速跳过；末尾页主按钮变为「查看战绩榜 / 返回大厅」）
   - **开幕场景**：由 `EntryView.vue` 调用（点击外侧跳过直接入场）。
   - **结局场景**：`GameArena.vue` 监听到 `snap.ending` 且 `ending.endingType` 首次到达时（加本地 `endingModalDismissed` 守卫防止 30Hz 快照重复弹出），自动打开 `StoryModal` 播放对应胜利者/非胜利者/死因剧本；弹窗关闭或播毕后展示轻量「本局已结束：第 X 局将在 NN 秒后开新局」悬浮卡，提供「回到大厅 / 查看优胜榜（`/winner`）」快捷按钮。
2. **模板动态变量替换**：
   - 在 Go 服务端或前端工具函数中统一替换：`{winner}`、`{sNo}`、`{killnum}`、`{teamMates}`、`{playerName}`、`{killerName}`，使原版结局台词（「挑战者 N 号，某某……」）自然嵌入 2D 角色档案。
3. **性能优化与静默开关**：
   - 结局文字与图片仅按页懒加载；弹窗右上角保留「加速翻页 / 跳过动画」与「自动播放」按钮，既兼顾老玩家情怀阅读完整长剧情（如 `end7` 10 幕与 `end3` 红暮谈判），又不妨碍快节奏连续开局。

---

## 四、下一阶段实施路线图（建议拆分 3 个 Milestone）

| 里程碑 | 核心目标 | 主要涉及文件 | 验收标准 |
|---|---|---|---|
| **M1 · 胜利判定机与数据库闭环** | 实现 `tryConcludeMatchLocked` 幂等总控、`checkSurvivalEndingLocked`（含 `end2` 最后幸存、`end1` 全灭、`end4` 空局）、同队共赢与 `matches` / `/winner` 榜持久化 | `server/internal/engine/{state,sim,combat,npcs,room,manager}.go`, `store/` | Go 单测覆盖：2 人局淘汰剩 1 人立即触发 `end2`；1 人练习房不误触；同 tick 双杀不会多次结算；`/winner` 正确展示胜者与 `endingType` |
| **M2 · 结局道具链与 CG 资源就绪** | 接入「游戏解除钥匙 -> `end3`」「奇怪的按钮 -> `end5`」「`C.H.A.O.S` / `G.A.M.E.O.V.E.R` + `RP` -> `end7`」「`杏仁豆腐ID卡` -> 死斗」，并迁移 `story_ne{1..4}` CG 到 `client/public/img/story/` | `server/internal/engine/{items_special,dialogue,npcs}.go`, `client/public/img/story/`, `server/data/` | 各道具触发相应 `winmode`、广播全服、推进 `MatchPhaseEnded`；单测断言 `end3/end5/end7/duel` 及队伍共赢 |
| **M3 · `StoryModal` 通用结局弹窗接入** | 扩充 `dialogues.json` 纳入全部结局分幕文本，升级 `StoryModal.vue` 复用并挂接 `GameArena.vue` 结算流与特效排版 | `server/data/dialogues.json`, `server/internal/protocol/messages.go`, `client/src/components/{StoryModal,OpeningStoryModal,GameArena}.vue` | 胜利者与非胜利者均能在结局触发时看到对应多幕弹窗，支持点击外部跳过并顺畅返回大厅/查看优胜榜 |
