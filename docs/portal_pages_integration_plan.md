# 常磐大逃杀 2D · 门户全站页面接入与卷宗视觉迁移任务规划

> **制定日期**：2026-12-14（基于 `v0.2.0-beta.6` 基线）  
> **施工原则**：**自底向上（Bottom-Up）分层施工** — 先盘清对局引擎 → 持久化存储 → HTTP 接口与前端 SDK 契约，夯实全部数据底座后，再一次性贯通全站功能页与调查卷宗视觉壳。  
> **关联 GitHub Issues**：[#5](https://github.com/CelVision/godts/issues/5)、[#6](https://github.com/CelVision/godts/issues/6)、[#11](https://github.com/CelVision/godts/issues/11)、[#16](https://github.com/CelVision/godts/issues/16)、[#17](https://github.com/CelVision/godts/issues/17)  
> **前置视觉规范**：[`docs/neo_dossier_ui_design_system.md`](./neo_dossier_ui_design_system.md)

---

## 一、对局 → 局外接口与数据管道全景审计（In-Match → Out-of-Match）

将所有对局内部模拟状态、静态权威配置及 SQLite 跨局持久化，梳理为 4 条清晰边界，自底向上对齐：

### Boundary A · 实时对局投影（`engine.SimWorld` / `Room` → 只读 HTTP）
| 能力 | 引擎出口 | Lobby 接口 | 前端使用方 | 状态 & 防窥/安全约束 |
| :--- | :--- | :--- | :--- | :--- |
| 房间概况与天气/禁区 | `Room.Summary()` | `GET /api/lobby/overview`, `GET /api/rooms` | `LobbyView.vue`, `/news`, `/map` | **已有** |
| 35 图 / 11 图禁区网格 | `Sim.MapsStatusSnapshot()` | `GET /api/rooms/{id}/maps` | `/map`, `GameArena.vue` | **已有** |
| 公开战况日志与闲聊 | `Sim.ExportRoomNews(...)` | `GET /api/rooms/{id}/news` | `/news` (`StatusPagesView.vue`) | **已有**（`chat_team` 与私密搜刮绝不导出）；需修 `LobbyView.vue` `详报 →` 透传 `?room=` |
| **当前幸存名单** | **`Sim.ExportRoomAlive(...)`** | **`GET /api/rooms/{id}/alive`** | `/alive` (`StatusPagesView.vue`) | **待补**：按 `money DESC, kills DESC, level DESC`；**严禁下发 `mapId`/`mapName`/`x`/`y`/`hp`/`sp`/`equipment`**；`combo`/`duel` 时置空队伍 |
| 入场准备与会话恢复 | `Room.PrepareEntry`, `SessionStatus` | `POST /api/rooms/{id}/entry-prepare`, `GET /api/session/status` | `/entry`, `AppShell.vue` | **已有** |

### Boundary B · 局终结算与跨局持久化（`engine.RoomManager` / `GameEvent` → `store.Repository` → 局外 API）
| 能力 | 存储表 / 仓储方法 | Lobby 接口 | 状态 & 说明 |
| :--- | :--- | :--- | :--- |
| 历史优胜归档 | `matches` + `match_participants` (`FinishMatchWithArchive`) | `GET /api/matches`, `GET /api/matches/{id}` | **已有**（含 `WinnerActorSnapshot` 与 `newsJson`） |
| 成就 / 头衔 / 赏金流水 | `user_achievements`, `user_titles`, `user_reward_logs` | `GET /api/profile/*`, `POST /api/profile/credits/exchange` | **已有**（含 `GrantTitleWithLegacyFallback` 重复头衔转 50 切糕） |
| **批量生涯摘要（连表加速）** | **`GetUsersCareerSummaryByIDs(userIDs)`** | 供 `GET /api/rooms/{id}/alive` 批量水合 | **待补**：避免 N+1 查询，一次查出 `username`, `activeTitleId`, `validGames`, `winGames`, `winRatePct` |
| **全服多维排行榜** | **`ListLeaderboard(tab, q, minGames, limit, offset)`** | **`GET /api/rank`** | **待补**：`credits` / `credits2` / `winrate`（最低有效局数门槛）/ `kills` / `damage`，检索用户名时保留真实全服排名 |
| **双表站内信与附件核销** | **`messages` + `del_messages` 全套事务方法** | **`GET/POST /api/messages*` + `/api/auth/me` `unreadMessages`** | **待补**：收件箱/垃圾箱分离、事务防重领取 `credits`/`qiegao`/`titleIds`（复用重复头衔转 50 切糕）、软删与 **100 切糕**付费恢复 |

### Boundary C · 权威静态配置百科投影（`config.GameData` → 公开只读 HTTP）
| 能力 | 配置数据源 | Lobby 公开接口 | 状态 & 脱敏边界 |
| :--- | :--- | :--- | :--- |
| 配方 / 特召 / 商店 / 社团 / 音频 / 头衔 / 成就 | `Recipes`, `SpecialCraft`, `Shops`, `Clubs`, `Audio`, `Titles`, `Achievements` | `/api/config/{recipes,special-craft,shops,clubs,audio,titles,achievements}` | **已有** |
| **地图百科（35 图 + 99 随机池）** | `gd.Maps`, `gd.SpawnRules`, `gd.CombatMath.Pls*` | **`GET /api/config/maps`** | **待补**：剔除 `/api/dev/*` 的 `Spatial` 碰撞墙/箱点/坐标，仅返回科普概览、实景图 URL、天气/地形修正、分禁聚合刷物与刷新 NPC |
| **NPC 图鉴** | `gd.NPCs`, `gd.SpawnRules`, `gd.Dialogues` | **`GET /api/config/npcs`** | **待补**：剔除内部 AI 权重细节，暴露阵营层级、血攻防钱、装备与掉落、演化路径、刷新规则摘要及经典台词 |
| **物品全图鉴 + 跨表出处反查** | `gd.Templates` + 反向索引 Maps / Shops / NPCs / Recipes | **`GET /api/config/items`** | **待补**：过滤 `deprecated`，按类目/种类标签梳理并提供 `sourcesByName`（同步服务 `/help/mix` 悬浮材料出处提示）与属性代码表 `flagLabels` |
| **2D 实时战斗数学常量与公式系数** | `gd.CombatMath`, `gd.Weapons.Profiles`, `Weather*` | **`GET /api/config/combat-math`** | **待补**：精确对齐 Go `ResolveCombatHit` 公式（物理基准、19 天气与 35 地形修正、武器动作 `cycleNorm`、熟练/伤病/异常系数） |

### Boundary D · 前端强类型契约层（`client/src/game/types.ts` & `api.ts`）
- 所有上述接口 DTO 统一沉淀至 `client/src/game/types.ts`，并在 `client/src/game/api.ts` 暴露强类型 `apiRoomAlive`、`apiLeaderboard`、`apiConfigMaps`、`apiConfigNpcs`、`apiConfigItems`、`apiConfigCombatMath`、`apiMessages*`，视图组件严禁裸写 `fetch`。

---

## 二、全站 20 路由现状盘点与目标归位

对照 [`client/src/router.ts`](../client/src/router.ts) 与 `legacy/` 原版页面：

| 路由 | 页面名称 | 视图组件 | 当前功能状态 | Legacy 原版参照 | 目标层（Layer） | Neo 卷宗壳归位 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `/` | 大厅首页 | `LobbyView.vue` | 已完成（需补 `详报 →` `?room=` 透传与未读角标） | `index.php` | Layer 3 微调 | **已接入**（`v0.2.0-beta.6`） |
| `/game` | 实时战场 | `GameArena.vue` | 已完成 | `game.php` | 保持不动 | 独立四边 HUD（保持不动） |
| `/news` | 进行状况 | `StatusPagesView.vue` | 已完成 | `news.php` / `news.htm` | — | Layer 4 迁入 |
| `/map` | 战场地图 | `StatusPagesView.vue` | 已完成 | `map.php` / `map.htm` | — | Layer 4 迁入 |
| `/winner` | 历史优胜 | `StatusPagesView.vue` + `WinnerProfilePanel.vue` | 已完成 | `winner.php` / `winnerlist.htm` / `winnerinfo.htm` | — | Layer 4 迁入 |
| `/entry` | 进入战场 | `EntryView.vue` | 已完成 | `valid.php` | — | Layer 4 迁入 |
| `/profile` | 个人主页 | `ProfileView.vue` | 已完成 | `user_profile.php` / `user.php` | — | Layer 4 迁入 |
| `/register` | 账号注册 | `RegisterView.vue` | 已完成 | `register.php` | — | Layer 4 迁入 |
| `/admin` | 游戏管理 | `AdminConsole.vue` | 已完成 | `admin.php` | — | Layer 4 轻量适配 |
| `/dev` | 开发工坊 | `DevStudioView.vue` | 已完成 | — | — | **保持暗色工坊** |
| `/alive` | 当前幸存 | `StatusPagesView.vue` | 占位框架 | `alive.php` / `alivelist.htm` | **Layer 1+2+3** | Layer 4 迁入 |
| `/rank` | 排行榜 | `StatusPagesView.vue` | 占位框架 | `rank.php` / `rankinfo.htm` | **Layer 1+2+3** | Layer 4 迁入 |
| `/messages` | 站内信箱 | `StatusPagesView.vue` | 写死欢迎信 | `messages.php` / `messages.htm` / `messages.func.php` | **Layer 1+2+3** | Layer 4 迁入 |
| `/help/intro` | 玩法介绍 | `HelpView.vue` | 基础框架已有 | `help.php` / `help.htm` | **Layer 3** | Layer 4 迁入 |
| `/help/mix` | 合成表一览 | `HelpView.vue` | 占位框架 | `help.php` / `mixhelp.htm` | **Layer 2+3** | Layer 4 迁入 |
| `/help/map` | 地图百科 | `HelpView.vue` | 占位框架 | `maphelp.php` / `maphelp.htm` | **Layer 2+3** | Layer 4 迁入 |
| `/help/npc` | NPC 图鉴 | `HelpView.vue` | 占位框架 | `help.php` / `npchelp.htm` | **Layer 2+3** | Layer 4 迁入 |
| `/help/items` | 道具商店图鉴 | `HelpView.vue` | 占位框架 | `itemhelp.php` / `itemhelpmain.htm` | **Layer 2+3** | Layer 4 迁入 |
| `/help/calculator` | 伤害计算器 | `HelpView.vue` | 禁用占位 | — | **Layer 2+3** | Layer 4 迁入 |
| `/vnworld` | 幻想世界 | `ExtraView.vue` | 占位框架 | `vnworld.php` / `vn_records.htm`（原创合成审核） | 独立立项（#11） | 待确认后单列 |
| `/record` | 录像回放 | `ExtraView.vue` | 占位框架 | `record.php` / `record_backend.php` | 独立立项（#11） | 待确认后单列 |

---

## 三、Legacy 原版设计考据要点

为保证新 2D 门户既还原老玩家肌肉记忆、又不引入作弊或过时限制，对照 `legacy/backend/` 提炼以下关键考据：

### 3.1 `/alive`（`legacy/backend/alive.php` & `alivelist.htm`）
1. **排序与查询**：原版按「持有金钱降序、击杀数降序」排序活人玩家（`type=0 AND hp>0`），支持 `last`（默认限定 50 人）与 `all`（全部幸存者）。
2. **字段结构**：`名字 & 编号（点击跳转 /profile?u=）`、`佩戴头衔`、`头像`、`等级`、`击杀玩家数`、`当前金钱数`、`在场状态 / 生存时长`、`队伍名`、`口头禅 motto`、`历史胜率`。
3. **防作弊关键规则**：
   - **连斗/死斗后自动隐藏队伍**：原版 `alivelist.htm` 规定进入连斗/死斗后强行散队，页面列自动隐去；
   - **禁止泄露实时所在地图与坐标**：场外幸存榜绝不下发实时 `mapId` 与 `(x, y)`，避免场外窥屏。
4. **互动彩蛋（已单列 [#17](https://github.com/CelVision/godts/issues/17) 评估）**：原版「切糕刚不灵（冠军竞猜）」与「切糕点外卖（快递员 NPC 送商店货）」待确认后再决定是否启动。

### 3.2 `/rank`（`legacy/backend/rank.php` & `rankinfo.htm`）
1. **原版 3 榜 + 2D 扩展 2 榜**：积分榜（`credits`）、切糕榜（`credits2`）、胜率榜（`wingames / validgames`，要求最低有效场次 `>= 3` 防止 1 局 100% 胜率屠榜），加上 2D `match_participants` 新增的「总击杀榜 `kills`」与「最高单局伤害榜 `damage`」。
2. **视觉排榜习惯**：第 1 名标注红字「榜首」，第 2~10 名标黄；展示 `UID`、头衔（按稀有度着色）、用户名（点击跳转 `/profile?u=`）、性别、头像、口头禅、积分、切糕、有效场次、优胜数、胜率与最后参与局号；另提供用户名精确/模糊定位检索（过滤时保持全服真实排名 `Rank`）。

### 3.3 `/messages`（`legacy/backend/messages.php`、`messages.htm` & `include/messages.func.php`）
1. **核心机制**：不仅是玩家私信，原版更承担**系统/活动/奖励附件下发与核销**。
2. **双表结构**：收件箱 `messages` + 已删垃圾箱 `del_messages`。
3. **关键交互**：
   - 未读标记（`is_read=0` 显示 `NEW!`，打开/点读标为已读，`/api/auth/me` 与顶栏/首页显示未读角标）；
   - **批量查收附件（`claim`）**：支持 `credits`、`qiegao`（切糕）、`titleIds`（头衔）；若已拥有头衔按 `title2qiegao = 50` 自动转为切糕并写入 `user_reward_logs`；
   - **删除与付费恢复**：软删移入 `del_messages`；垃圾箱支持消耗 `100` 切糕/封 恢复误删信件或彻底清除；
   - 支持玩家互发私信（禁用系统身份与附件）及管理员向单人/全服群发带附件系统邮件。

### 3.4 `/help/*` 百科全家桶（`help.php`、`help.htm`、`maphelp.php`、`itemhelp.php`、`npchelp.htm`）
1. **`/help/intro`（`help.htm`）**：锚点目录覆盖游戏流程、35 图大房 / 11 图快房与 `end1~end7`、禁区连斗、操作指令、熟练度与社团、伤病异常与天气。
2. **`/help/mix`（`help.php`）**：保留 16 类分页，过滤 `hidden` 隐藏配方；点击或悬浮任意合成材料弹出其地图掉落/商店/NPC 来源 tooltip（由 `/api/config/items` `sourcesByName` 驱动）。
3. **`/help/map`（`maphelp.php` & `maphelp.htm`）**：每张地图卡片展示 `/img/location/{mid}.jpg` 缩略图、坐标、室内外/商店属性、地形修正、简介、分禁刷物与刷新 NPC，末尾单列 `map_id=99` 全图随机池。
4. **`/help/npc`（`help.php` & `npchelp.htm`）**：按 Boss / 真职人 / 特殊 / 小兵 / 全息 分组，展示属性、武装、掉落与台词。
5. **`/help/items`（`itemhelp.php` + `shops.json`）**：三标签切换（商店货架目录、区域刷物索引、全量物品检索+属性代码表）。
6. **`/help/calculator`**：直接接入 `/api/config/combat-math`，使用 Go 服务端同款 `ResolveCombatHit` 公式做期望/最小/最大伤害、命中率与武器循环系数估算。

### 3.5 `/vnworld` 与 `/record`（`vnworld.php`、`vn_records.htm`、`record.php`、`record_backend.php`）
- **考据纠偏**：原版 `vnworld.php` 实际是**「玩家原创合成（`vnmix`）提交、审核与采纳工坊」**；现占位页面却写成了三女主剧情大厅。二者取舍在独立立项（`#11`）前由用户确认。

---

## 四、自底向上四层施工路线（Bottom-Up Execution Roadmap）

彻底摒弃「每个模块单独前后端竖切」的碎片施工，按技术层级自下而上依次压实交付：

```
Layer 1 · 最底层（引擎实时导出 + SQLite 表与仓储）
  ├─ engine/alive.go（ExportRoomAlive + 防窥排序 + 单测） & news.go 导出复用标签函数
  ├─ store/schema.sql（messages / del_messages 双表与索引）
  └─ store/rank.go + store/messages.go（批量生涯摘要、5 榜排行、双表信件与 100 切糕恢复事务 + 单测）

Layer 2 · 中间层（权威 HTTP API + Go 集成测试 + Client TS SDK）
  ├─ lobby/rank.go（GET /api/rooms/{id}/alive、GET /api/rank）
  ├─ lobby/encyclopedia.go（GET /api/config/{maps,npcs,items,combat-math}）
  ├─ lobby/messages.go + auth.go（/api/messages/* 7 个端点 + /api/auth/me unreadMessages）
  ├─ lobby/portal_api_test.go（全接口集成与防作弊/事务单测）
  └─ client/src/game/{types.ts,api.ts}（补全全部强类型 DTO 与请求函数）

Layer 3 · 功能页面层（全门户未接通页面一次联调贯通）
  ├─ LobbyView.vue「详报 →」透传 ?room= + 顶栏/名片未读站内信角标
  ├─ StatusPagesView.vue：补全 /alive、/rank、/messages 真实交互
  └─ HelpView.vue：一次接通 /help/{intro,mix,map,npc,items,calculator} 全部 6 页

Layer 4 · 最顶层（Neo 写实调查卷宗全站子页面渐进迁移 · #16）
  ├─ 抽取/沉淀复用卷宗壳（牛皮纸底板 + 卷宗档案页 + 曲别针/报头样式）
  ├─ 第一批：/news, /map, /alive, /winner, /rank（战况档案组）
  ├─ 第二批：/help/* 全套（调查员手册装帧）
  └─ 第三批：/entry, /register, /profile, /messages（+ /admin 轻量适配）
  （保留经典 UI !isNeoUi、GameArena.vue 四边战场 HUD 与 /dev 暗色工坊不变）
```

---

## 五、待用户拍板事项（独立立项阶段确认）

1. **`/alive` 切糕竞猜 & 外卖（[#17](https://github.com/CelVision/godts/issues/17)）**：Layer 1~3 先交付权威幸存榜主体，这两项互动彩蛋保留在后续确认后按需叠加。
2. **`/vnworld` 定位（[#11](https://github.com/CelVision/godts/issues/11)）**：确认 `/vnworld` 是采用原版「原创合成工坊」、保留剧情大厅，或二者双标签共存。
