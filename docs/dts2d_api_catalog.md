# 常磐大逃杀 2D（DTS-2D）接口协调用全表与调用规范

> **维护目标**：作为前后端及 Agent 协作的唯一接口权威索引，防止重复建接口、杜绝跨页面拉重接口或无效轮询查库。任何新增、重构、弃用 HTTP / WebSocket 接口时，须同步更新本文档。

---

## 一、调用规范与性能优化红线

1. **禁止只为房间列表去调用 `/api/lobby/overview`**
   - 需要 `rooms` 列表（例如 `/map`、`/news`、`/alive`、`/entry`、`DevMapEditor`）时，统一使用共享模块 `client/src/game/lobbyRoom.ts` 的 `ensureLobbyRooms()`（内部走轻量纯内存接口 `GET /api/rooms` + 15 秒本地缓存）。
   - 仅首页 `LobbyView.vue` 首屏、终局状态跃迁以及低频（≥ 30s）刷新时调用 `GET /api/lobby/overview` 获取 `adminNotice` 与轻量 `recentMatches` 归档。
2. **只读配置目录统一走 `configCache.ts` + HTTP `ETag`**
   - 禁止在组件内裸写 `fetch('/api/config/...')`；所有配置/图鉴读取统一调用 `client/src/game/configCache.ts`，单会话内自动内存去重与复用。
   - 后端所有静态 `/api/config/*` 接口（以及未登录态 `/api/config/achievements`）均输出弱 `ETag`（随 `swapGameData` 热重载版本号递增）与 `Cache-Control: public, max-age=300, must-revalidate`，支持 `If-None-Match` 返回 `304 Not Modified`。
3. **进行状况轮询统一传 `afterSeq` 增量拉取**
   - 定时同步（首页与 `/news` 页 5 秒轮询）携带上次响应的 `afterSeq: latestSeq`；当且仅当切换房间/筛选条件/手动重拉或检测到重置（`delta.latestSeq < prevLatestSeq`）时才做全量拉取。
   - 首页号外头版与字符画统一直接消费 `/api/rooms/{id}/news` 内嵌的 `extra`（`RoomExtraHeadline`），不新增独立号外接口。
4. **认证与编码约定**
   - 鉴权请求头：`Authorization: Bearer <token>`（HMAC-SHA256 签发）。
   - 全部响应均由 `withGzip` 中间件按客户端 `Accept-Encoding` 透明压缩；服务端源码与 JSON/Markdown 文档一律 **UTF-8 无 BOM**。
5. **强类型唯一协议源与静态契约校验**
   - 全部 WS 帧与公开 HTTP 接口响应均以强类型 Go `struct` 定义于 `server/internal/protocol/`（`messages.go`、`http_common.go`、`http_portal.go`、`http_account.go`、`http_admin_dev.go`），`server/internal/lobby/` 保持 **0 处无类型 `map[string]any`**。
   - 前端镜像类型声明于 `client/src/game/types.ts`，由 `go test ./internal/protocol` 中的 `TestProtocolGoTSContract` 自动校验字段漂移，配合 `npm --prefix client run lint` 共同纳入 `scripts/verify.ps1` 门禁。

---

## 二、基础设施与实时战场通道

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | 公开 | 0 DB（纯内存） | 运维健康检查 | 返回 `tickRate`、`tick`、`mapSize`、`roomCount` |
| `GET` | `/ws` | 可选 Token + Query 参数 | Join 时按 `userID` 预载 1 次生涯胜率到 `PlayerRuntime` 内存，战斗过程 0 DB；`WorldSnapshot` 对静态地形（`obstacles`/`bushes`/`scenery`，由 `staticIncluded` 标识）与 `maps` 列表（由 `mapsIncluded` 标识）按连接游标差量复用，仅在首帧/切图/地图状态或区内 NPC 数变更时下发 | `net.ts`（`GameArena.vue`） | 30Hz 实时战场双向 WebSocket（移动/攻击/合成/商店/传送/聊天等） |

---

## 三、账号鉴权与在局暂离会话

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `POST` | `/api/auth/register` | 公开 | 写入 `users`（首用户自动为 `admin`） | `RegisterView.vue` | 新账号注册，签发 Token + `user` |
| `POST` | `/api/auth/login` | 公开 | 查 `users` + `CountUnreadMessages` | `LobbyView.vue`（经 `App.vue`） | 登录并**一并返回 `unreadMessages`**（不再额外打未读数接口） |
| `GET` | `/api/auth/me` | 登录 | 查 `users` + `CountUnreadMessages` | `App.vue`（启动鉴权） | 校验本地 Token，返回 `user` 与 `unreadMessages` |
| `GET` | `/api/session/status` | 公开（按 `roomId`+`sessionToken`） | 0 DB（纯内存） | `session.ts`（`App.vue` 暂离倒计时） | 查询挂机/暂离角色存活与 `disconnectLeftSec` |
| `POST` | `/api/session/leave` | 公开（按 `roomId`+`sessionToken`） | 0 DB（纯内存） | `session.ts`（放弃在局角色） | 大厅主动放弃暂离/掉线角色 |

---

## 四、大厅、房间与场外实时情报（零冗余架构）

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/lobby/overview` | 公开 | **内存版本缓存（30s TTL，终局写库时 `ArchiveVersion` 立刻失效）** + 轻量 `ListRecentMatches(12)`（不读 `winner_json`/`news_json`、不跑 `COUNT(*)`） | `LobbyView.vue`（首屏 / 终局跃迁 / ≥30s 低频同步） | 返回版本、管理员公告、房间列表、`recentMatches`、全服在线与小房上限 |
| `GET` | `/api/rooms` | 公开 | **0 DB（纯内存）** | `lobbyRoom.ts`（`LobbyView` 5s、`/map`、`/news`、`/alive`、`/entry`、`DevMapEditor`） | 获取实时房间摘要列表的唯一推荐轻量接口 |
| `POST` | `/api/rooms` | 登录 | 0 DB（纯内存；普通玩家最多 2 间快速房） | `LobbyView.vue` | 新建快速模式房间（管理员可建 `demo`） |
| `POST` | `/api/rooms/{id}/close` | 登录（房主/管理员） | 0 DB（纯内存；不可关闭 `room-1`） | `LobbyView.vue` | 解散快速模式小房间 |
| `GET` | `/api/rooms/{id}/maps` | 公开 | **0 DB（纯内存）**，严禁返回单图玩家数 | `StatusPagesView.vue`（`/map`） | 10×10 棋盘安全/预告/禁区态势与最新 `room` |
| `GET` | `/api/rooms/{id}/news` | 公开 | **0 DB（纯内存）**，支持 `mode=last/all/chat`、`kind`、`limit`、**`afterSeq`** | `LobbyView.vue`、`/news`（5s 增量轮询） | 进行状况电文、分类计数、旧版红暮公告，以及**统一号外头版与字符画种子 `extra`** |
| `GET` | `/api/rooms/{id}/alive` | 公开 | **正常 0 DB**（依赖 WS 入场预载；仅测试或未预载角色按缺失 `userID` 补查并回填内存），支持 `mode=last/all` | `StatusPagesView.vue`（`/alive` 5s 轮询） | 场外幸存者名单（隐去坐标/血量/装备；连斗/死斗隐队伍） |
| `POST/GET` | `/api/rooms/{id}/entry-prepare` | 可选登录 | 0 DB（纯内存校验/签发随机出身配给票据） | `EntryView.vue` | 校验宣言、派发/刷新入场装备包与 `EntryStories` |

---

## 五、历史优胜、排行榜、玩家档案与站内信（SQLite）

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/matches` | 公开 | `ListMatchesArchive` 分页查询 | `StatusPagesView.vue`（`/winner`） | 历届终局归档列表（含 `limit`/`offset` 与 `total`） |
| `GET` | `/api/matches/{id}` | 公开 | 按主键读单局 `summary_json`、`winner_json`、`news_json` | `StatusPagesView.vue`（`/winner?cmd=info/news`） | 查看单局优胜者完整快照或全量战局存档 |
| `GET` | `/api/rank` | 公开 | `ListLeaderboard` SQL 聚合分页（`tab=credits/credits2/winrate/kills/damage`，`q` 搜索） | `StatusPagesView.vue`（`/rank`） | 全服参展者排行榜 |
| `GET` | `/api/profile` / `/api/profile/me` | 登录 | 查当前登录玩家战绩、最近 15 场、头衔、成就、每日挑战、奖励流水 | `ProfileView.vue` | 读取本人完整账号档案 |
| `GET` | `/api/profile/{username}` | 公开（带 Token 可判断 `isSelf`） | 查指定账号公开档案（非本人屏蔽未解锁隐藏成就与奖励流水） | `ProfileView.vue` | 查阅任意玩家公开主页 |
| `PUT/POST` | `/api/profile` / `/api/profile/me` | 登录 | 更新用户资料/宣言/佩戴头衔/修改密码 | `ProfileView.vue` | 唯一推荐的账号资料保存接口 |
| `POST` | `/api/profile/daily/refresh` | 登录 | 冷却校验后刷新 3 个每日挑战 | `ProfileView.vue` | 手动刷新每日挑战 |
| `POST` | `/api/profile/credits/exchange` | 登录 | 原子事务兑换积分与切糕并写 `user_reward_logs` | `ProfileView.vue` | 积分 ↔ 切糕双向兑换 |
| `POST` | `/api/profile/rewards/settle` | 内部/管理员（本地密钥或管理员 Token） | 事务发放成就/头衔/切糕 | 内部结算 / 运维 | 手动或外部触发玩家奖励结算 |
| `GET` | `/api/messages` | 登录 | 分页读取收件箱（`box=inbox`）或回收站（`box=trash`）与 `unreadCount` | `MessagesView.vue` | 站内信列表 |
| `GET` | `/api/messages/unread-count` | 登录 | 仅按需查询未读数（登录已随 `/api/auth/login` 返回，普通用户登录后不再调用） | 保留按需刷新能力 | 查询未读邮件数量 |
| `POST` | `/api/messages/send` | 登录（系统信/附件需管理员） | 写 `messages`（支持管理员全服广播） | `MessagesView.vue` | 发送私信或管理员公告/附件信 |
| `POST` | `/api/messages/read` | 登录 | 批量/全部标记已读，返回最新 `unreadCount` | `MessagesView.vue` | 标为已读 |
| `POST` | `/api/messages/claim` | 登录 | 原子事务签收积分/切糕/头衔（重复头衔折算 50 切糕） | `MessagesView.vue` | 领取单封/一键全部邮件附件 |
| `POST` | `/api/messages/delete` | 登录 | `inbox` 移入 `del_messages`；`trash` 永久删除 | `MessagesView.vue` | 删信 / 清空回收站 |
| `POST` | `/api/messages/recover` | 登录 | 按每封 100 切糕扣费并还原回收件箱 | `MessagesView.vue` | 回收站找回已删信件 |

---

## 六、只读游戏配置与图鉴目录（统一 `ETag` + `configCache.ts`）

> 所有 `/api/config/*` 均为只读内存数据；未登录静态接口统一支持 `ETag` + `304 Not Modified`。

| Method | Path | 状态分层 | 前端缓存包装 | 主要消费页 / 模块 |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/config/titles` | **活跃** | `getTitlesCatalog()` | `LobbyView.vue`、`ProfileView.vue` |
| `GET` | `/api/config/achievements` | **活跃**（登录态返回 `private, no-cache` 含已解锁隐藏成就；游客走匿名 `ETag`） | `getAchievementsCatalog(token?)` | `ProfileView.vue` |
| `GET` | `/api/config/recipes` | **活跃（战局内）** | `getRecipesCatalog()` | `RightMenu.vue` |
| `GET` | `/api/config/special-craft` | **活跃（战局内）** | `getSpecialCraftCatalog()`（`crafting.ts` 委托） | `RightMenu.vue`、`crafting.ts` |
| `GET` | `/api/config/shops` | **活跃（战局内）** | `getShopsCatalog()` | `RightMenu.vue` |
| `GET` | `/api/config/clubs` | **活跃（战局内）** | `getClubsCatalog()` | `RightMenu.vue` |
| `GET` | `/api/config/maps` | **帮手预留（/help/map）** | `getConfigMaps()` | 计划接入 `HelpView.vue`（目前待接通） |
| `GET` | `/api/config/npcs` | **帮手预留（/help/npc）** | `getConfigNpcs()` | 计划接入 `HelpView.vue`（目前待接通） |
| `GET` | `/api/config/items` | **帮手预留（/help/items）** | `getConfigItems()` | 计划接入 `HelpView.vue`（目前待接通） |
| `GET` | `/api/config/combat-math` | **帮手预留（/help/calculator）** | `getConfigCombatMath()` | 计划接入 `HelpView.vue`（目前待接通） |
| `GET` | `/api/config/summary` | **运维诊断只读** | 暂无前端调用 | 数据集条目规模核查（与 `config/catalog` 健康检查同源） |
| `GET` | `/api/config/audio` | **扩展预留** | 暂无前端调用 | 服务端 `audio.json` 外部索引 |

---

## 七、管理员后台与开发工坊（均需 `role === 'admin'`）

| Method | Path | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/admin/overview` | `AdminConsole.vue` | 读取全服账号、近期 20 场归档与运行房间概况 |
| `POST` | `/api/admin/notice` | `AdminConsole.vue` | 更新大厅管理员广播公告 |
| `POST/DELETE` | `/api/admin/rooms/{id}` / `/{advance,reset,abort}` | `AdminConsole.vue`、`DevMapEditor.vue` | 管理员推进禁区、重置回 0 禁、中止对局或强制删房 |
| `GET` | `/api/admin/rooms/{id}/actors` | `AdminConsole.vue` | 查看指定房间活跃真人玩家列表 |
| `POST` | `/api/admin/rooms/{id}/grant-item` | `AdminConsole.vue` | 向指定房间/玩家定向刷发道具 |
| `POST` | `/api/admin/users/{id}/role` | `AdminConsole.vue` | 变更玩家/管理员权限 |
| `GET` | `/api/admin/catalog/health` | `AdminConsole.vue`、`DevItemEditor.vue` | 物品目录完整性与失效引用体检 |
| `GET` | `/api/admin/catalog/items` | `AdminConsole.vue`、`DevItemEditor.vue`、`DevLootEditor.vue`、`DevNpcEditor.vue` | 条件分页查询全量物品模板 |
| `POST` | `/api/admin/catalog/validate` / `/reload` | `AdminConsole.vue`、`DevItemEditor.vue` | 校验或热重载 `server/data`（会递增静态配置 `ETag` 版本） |
| `GET` | `/api/dev/maps` | `DevMapEditor.vue`、`DevLootEditor.vue`、`DevNpcEditor.vue` | 列出可编辑地图（`0..34`） |
| `GET/PUT` | `/api/dev/maps/{id}` / `/spatial` / `/spatial/apply-preset` / `/spawns` / `/rebalance-loot` | `DevMapEditor.vue`、`DevLootEditor.vue`、`DevNpcEditor.vue` | 读取、保存地图拓扑、刷物/NPC 池与一键平衡 |
| `GET/POST/PUT/DELETE` | `/api/dev/npcs` / `/api/dev/npcs/{id}` | `DevNpcEditor.vue` | NPC 配置增删改查 |
| `POST/PUT/DELETE` | `/api/dev/items` / `/api/dev/items/{templateId}` | `DevItemEditor.vue` | 物品目录模板增删改 |

---

## 八、兼容保留 / 已弃用对照

| 接口 / 函数 | 当前状态 | 说明与替代方案 |
| :--- | :--- | :--- |
| `POST /api/auth/profile` | **兼容保留（不推荐新接）** | 与 `PUT /api/profile` 指向同一实现，仅保留历史兼容；新代码统一用 `PUT /api/profile` |
| `api.ts` 中的 `apiUpdateProfile`、`apiClubs` | **已删除** | 原先 0 调用；社团配置已收口至 `configCache.ts` 的 `getClubsCatalog()` |
| `RightMenu.vue` 裸 `fetch('/api/config/*')` | **已迁移** | 全部迁移至 `configCache.ts`（`getRecipesCatalog`、`getShopsCatalog`、`getClubsCatalog`、`getSpecialCraftCatalog`） |

---

## 九、变更登记（协作用）

- **2026-12-15**：建立全量接口协作清单；落地 `ListRecentMatches` 瘦身 + `ArchiveVersion` 30s 内存缓存、`GET /api/rooms` + `ensureLobbyRooms()` 去瀑布流、`/api/rooms/{id}/alive` 入场预载（零重复查库）、`/news` `afterSeq` 增量轮询、`POST /api/auth/login` 随附 `unreadMessages`、`/api/config/*` 弱 `ETag` + `configCache.ts` 单会话内存缓存，移除 `apiUpdateProfile`/`apiClubs` 死代码。
