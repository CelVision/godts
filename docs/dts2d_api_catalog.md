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

战局连接的 `welcome.payload.clubs.clubs[]` 和 `GET /api/config/clubs` 共用社团配置。客户端 `ClubInfoSummary.mobility` 读取已有的可选字段 `cooldownSec`（冷却总秒数）、`staminaCost`（启动体力）和 `holdToSustain`（是否需要按住）。战斗栏据此配合自身快照的 `mobilityCd`、`activeCd`、`skillCds` 显示剩余时间。无冷却总时长时仅按剩余秒数提示。自定义键位只存在于浏览器，技能槽位、`input.actionBit` 和服务端技能判定不变。

战局首帧、静态更新与地图检查快照的 `ObstacleView`（`obstacles` 和 `terrainZones`）可带 `points`。顶点为世界坐标 `{x, y}`，单位为米，按屏幕顺时针排列，首尾自动闭合成凸多边形。存在时以该轮廓为准，`x、y、w、h` 保留外接矩形供快速筛选。省略时沿用原矩形判定。一个静态预制体可以拆成多个凸块，首块保留原实例 ID，其余块追加 `#1`、`#2` 等序号。碰撞使用全部块的并集，按预制体统计时需合并同源块。

`terrainZones[].kind = "void"` 表示深坑或墙外无落脚点的区域。与深水共用实体移动阻挡，禁止传送、NPC、掉落和陷阱刷新。它不触发涉水效果，不遮光，也不阻挡射击和爆炸。客户端预测与雷达按同一轮廓处理，环面边缘以最近副本判定。

建筑墙体还可携带 `visionPoints`，仅用于视线、瞄准镜和迷雾。省略时沿用障碍物类型与物理轮廓，空数组表示该块不单独遮光。非空数组是连续墙段的顺时针凸多边形，世界坐标以米为单位。遮光范围可覆盖多个物理块，必须从该数组重新计算外接矩形。开关门独立使用 `doors[].open` 和 `deviceKind`，玻璃门与铁栅门允许视线通过。

静态 `obstacles[].shadowGroup?: string` 表示同一连续表面，包括跨环面拼接的岩群。客户端只从本组投影中扣除本组表面，保留其他墙体投影和视野衰减。省略时按独立障碍渲染。该字段不改变服务端视线、移动、弹道或爆炸判定。

- `doors[].points` 可选，表示斜门的四个世界坐标顶点，顺序为旋转前的左上、右上、右下、左下。门扇宽度和朝向由前两个点决定。`x/y/w/h` 始终为外接矩形。开启后移除通行和遮光阻挡。
- `chests[].visualW/visualH` 可选，表示以 `x/y` 为中心、包含透明留白的贴图米制宽高。家具的实际占地由 `colliderW/colliderH` 表示，交互距离按到占地矩形最近点计算，半径为 2.6 米，视线须可达。无显示尺寸的普通箱子维持中心距离。检查快照和对局采用相同字段。
- `bushes[].bushMask` 可选，含正整数 `cols/rows` 和 Base64 字符串 `bits`。从世界外接矩形左上角起，按行连续编号，每字节低位在前，行末不填充。角色中心所在格为 1 时触发隐蔽与淡出。已包含贴图旋转，每个实例只有一个隐蔽区，允许穿行。缺省按原矩形处理。随静态几何缓存，切图或静态更新时替换。

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | 公开 | 0 DB（纯内存） | 运维健康检查 | 返回 `tickRate`、`tick`、`mapSize`、`roomCount` |
| `GET` | `/ws` | 可选 Token + Query 参数 | Join 时按 `userID` 预载 1 次生涯胜率到 `PlayerRuntime` 内存，战斗过程 0 DB；`WorldSnapshot` 对静态地形（`obstacles`/`bushes`/`terrainZones`/`scenery`，由 `staticIncluded` 标识）与 `maps` 列表（由 `mapsIncluded` 标识）按连接游标差量复用，仅在首帧/切图/地图状态或区内 NPC 数变更时下发；新增 `doors[]`/`nearDoorId`（`DoorView`）与 `devices[]`/`nearDeviceId`（`DeviceView`）承载可开关防爆/铁门/玻璃门与交互地标装置；`ActorView` 新增 `camoStealth`、`attackWindup`、`inWater`（涉水 `×0.60` 移速/`×0.68` 视野与脚下水纹水花物理反馈），新增可选语义字段 `relation`（`self`/`ally`/`friendly`/`neutral`/`hostile`）与 `interactive`，以及 `#22` 战斗对策可视字段 `barrierMask`（`1=B`/`2=b`/`4=h`/`8=broken`）、`barrierHeatPct`（`0..1`）与 `drainAuraMask`（`1=+`/`2=*`/`4=-`）；`buy_item` 指令通过 `BuyItemPayload` 支持可选 `quantity` 批量购买（可堆叠≤99、非堆叠≤20）；新增 `toggle_door`（`{ doorId }`）与 `use_device`（`{ deviceId }`）指令（`[F]` `interact` 亦自动优先响应最近门禁/装置）；新增 `use_deathnote` 指令（`UseDeathNotePayload`：`slot`, `targetName`, `gender`, `avatar`, `deathCause`）承载 `■DeathNote■` 与假笔记跨图/反杀判定；`WorldSnapshot.itemPrompt`（`ItemPromptView`）为提示纸条和未来提示道具提供一次性前景弹窗入口，`radarReport` 继续承载生命探测器/广域扫描的详细结果弹窗 | `net.ts`（`GameArena.vue`） | 30Hz 实时战场双向 WebSocket（移动/攻击/交互门禁/合成/商店/传送/聊天等） |

---

## 三、账号鉴权与在局暂离会话

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/auth/register-challenge` | 公开 | 0 DB（纯内存 + HMAC 签发），单 IP `20次/5分` 限流、`Cache-Control: no-store` | `RegisterView.vue` | 下发注册人机验证挑战（默认内置抗篡改 PNG 验证码；配置 Turnstile 密钥后切换为 Turnstile SiteKey） |
| `POST` | `/api/auth/register` | 公开 | IP/全局多层滑动窗口限流 + 蜜罐校验 + 单次人机挑战核验后才写 `users`（防撞库与哈希 CPU 耗尽） | `RegisterView.vue` | 新账号注册，签发 Token + `user` |
| `POST` | `/api/auth/login` | 公开 | 防爆破锁定（单 IP `10次/10分`、单账号 `8次/10分`）+ 查 `users` + `CountUnreadMessages` | `LobbyView.vue`（经 `App.vue`） | 登录并**一并返回 `unreadMessages`**（不再额外打未读数接口） |
| `GET` | `/api/auth/me` | 登录 | 查 `users` + `CountUnreadMessages` | `App.vue`（启动鉴权） | 校验本地 Token，返回 `user` 与 `unreadMessages` |
| `GET` | `/api/session/status` | 公开（按 `roomId`+`sessionToken`） | 0 DB（纯内存） | `session.ts`（`App.vue` 暂离倒计时） | 查询挂机/暂离角色存活与 `disconnectLeftSec` |
| `POST` | `/api/session/leave` | 公开（按 `roomId`+`sessionToken`） | 0 DB（纯内存） | `session.ts`（放弃在局角色） | 大厅主动放弃暂离/掉线角色 |

---

## 四、大厅、房间与场外实时情报（零冗余架构）

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/lobby/overview` | 公开 | **内存版本缓存（30s TTL，终局写库时 `ArchiveVersion` 立刻失效）** + 轻量 `ListRecentMatches(12)`（不读 `winner_json`/`news_json`、不跑 `COUNT(*)`） | `LobbyView.vue`（首屏 / 终局跃迁 / ≥30s 低频同步） | 返回版本、管理员公告、房间列表、`recentMatches`、全服在线与小房上限 |
| `GET` | `/api/rooms` | 公开 | **0 DB（纯内存）** | `lobbyRoom.ts`（`LobbyView` 5s、`/map`、`/news`、`/alive`、`/entry`、`DevMapEditor`） | 获取实时房间摘要列表的唯一推荐轻量接口 |
| `POST` | `/api/rooms` | 登录 | 0 DB（纯内存；玩家端强制 `quick` 快速房，每人最多 2 间） | `LobbyView.vue` | 新建快速模式房间（创建 `demo` 训练房收口至管理端 `POST /api/admin/rooms`） |
| `POST` | `/api/rooms/{id}/close` | 登录（仅房主） | 0 DB（纯内存；不可关闭 `room-1`） | `LobbyView.vue` | 房主解散自己创建的快速小房间（强删他人房间收口至管理端） |
| `GET` | `/api/rooms/{id}/maps` | 公开 | **0 DB（纯内存）**，严禁返回单图玩家数 | `StatusPagesView.vue`（`/map`） | 10×10 棋盘安全/预告/禁区态势与最新 `room` |
| `GET` | `/api/rooms/{id}/news` | 公开 | **0 DB（纯内存）**，支持 `mode=last/all/chat`、`kind`、`limit`、**`afterSeq`** | `LobbyView.vue`、`/news`（5s 增量轮询） | 进行状况电文、分类计数、旧版红暮公告，以及**统一号外头版与字符画种子 `extra`** |
| `GET` | `/api/rooms/{id}/alive` | 公开（可选登录读取个人切糕与押注） | **正常 0 DB**（依赖 WS 入场预载；仅测试或未预载角色按缺失 `userID` 补查并回填内存），支持 `mode=last/all` | `StatusPagesView.vue`（`/alive` 5s 轮询） | 场外幸存者名单（隐去坐标/血量/装备；连斗/死斗隐队伍），附带 `gamble` 切糕刚不灵摘要与 `sponsorOpen` |
| `POST` | `/api/rooms/{id}/alive/gamble` | 登录 | 原子事务扣除 `credits2` 并写 `user_reward_logs`；终局通过 `GameEventMatchEnd` 幂等派奖/退款 | `AliveQiegaoPanel.vue` | 切糕刚不灵冠军竞猜押注（仅常驻标准大房间且入场开放期；赔率 `5.0x`→`1.5x` 线性衰减；单局上限 `1000`，奖池 `>=8000` 单笔上限 `50`） |
| `POST` | `/api/rooms/{id}/alive/sponsor` | 登录 | 原子事务扣除 `credits2`（失败立即退款）并扣减 `Match.ShopStock` | `AliveQiegaoPanel.vue` | 切糕点外卖：向指定存活玩家派遣 `T99 迷之搬运工` 空投单件商店补给（不泄露坐标；禁自送/禁并发多只搬运工） |
| `POST/GET` | `/api/rooms/{id}/entry-prepare` | 可选登录 | 0 DB（纯内存校验/签发随机出身配给票据） | `EntryView.vue` | 校验宣言、派发/刷新入场装备包与 `EntryStories` |

---

## 五、历史优胜、排行榜、玩家档案与站内信（SQLite）

| Method | Path | 鉴权 | DB / 缓存策略 | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/matches` | 公开 | `ListMatchesArchive` 分页查询 | `StatusPagesView.vue`（`/winner`） | 历届终局归档列表（含 `limit`/`offset` 与 `total`） |
| `GET` | `/api/matches/{id}` | 公开 | 按主键读单局 `summary_json`、`winner_json`、`news_json` | `StatusPagesView.vue`（`/winner?cmd=info/news`、`胜利报告`） | 查看单局优胜者完整快照、胜利调查报告或全量战局存档 |
| `POST` | `/api/matches/{id}/manifesto` | 登录（仅本局优胜者） | 更新 `matches.winner_json`（及主优胜者 `summary_json.winnerMotto`）并递增 `ArchiveVersion` 失效大厅缓存；长度截断 120 字符 | `GameArena.vue`、`WinnerArchiveTab.vue`（经 `InvestigationReportSheet.vue`） | 优胜者在终局或历史优胜报告内填写/封缄「胜者宣言」 |
| `GET` | `/api/rank` | 公开 | `ListLeaderboard` SQL 聚合分页（`tab=credits/credits2/winrate/kills/damage`，`q` 搜索） | `StatusPagesView.vue`（`/rank`） | 全服参展者排行榜 |
| `GET` | `/api/profile` / `/api/profile/me` | 登录 | 查当前登录玩家战绩、最近 15 场、头衔、成就、每日挑战、奖励流水 | `ProfileView.vue` | 读取本人完整账号档案 |
| `GET` | `/api/profile/{username}` | 公开（带 Token 可判断 `isSelf`） | 查指定账号公开档案（非本人屏蔽未解锁隐藏成就与奖励流水） | `ProfileView.vue` | 查阅任意玩家公开主页 |
| `PUT/POST` | `/api/profile` / `/api/profile/me` | 登录 | 更新用户资料/宣言/佩戴头衔/修改密码 | `ProfileView.vue` | 唯一推荐的账号资料保存接口 |
| `POST` | `/api/profile/daily/refresh` | 登录 | 冷却校验后刷新 3 个每日挑战 | `ProfileView.vue` | 手动刷新每日挑战 |
| `POST` | `/api/profile/credits/exchange` | 登录 | 原子事务兑换积分与切糕并写 `user_reward_logs` | `ProfileView.vue` | 积分 ↔ 切糕双向兑换 |
| `GET` | `/api/messages` | 登录 | 分页读取收件箱（`box=inbox`）或回收站（`box=trash`）与 `unreadCount` | `MessagesView.vue` | 站内信列表 |
| `GET` | `/api/messages/unread-count` | 登录 | 仅按需查询未读数（登录已随 `/api/auth/login` 返回，普通用户登录后不再调用） | 保留按需刷新能力 | 查询未读邮件数量 |
| `POST` | `/api/messages/send` | 登录（仅普通私信；系统/群发/附件需走管理端口） | 写 `messages` | `MessagesView.vue` | 发送玩家间普通站内私信 |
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
| `GET` | `/api/config/item-icons` | **实时渲染/工坊** | `getConfigItemIcons()` | 道具 `1:N` 自定义贴图索引（含 `worldAsset` 俯视件）与射弹精灵清单 |
| `GET` | `/api/config/combat-math` | **帮手预留（/help/calculator）** | `getConfigCombatMath()` | 计划接入 `HelpView.vue`（目前待接通） |
| `GET` | `/api/config/summary` | **运维诊断只读** | 暂无前端调用 | 数据集条目规模核查（与 `config/catalog` 健康检查同源） |
| `GET` | `/api/config/audio` | **扩展预留** | 暂无前端调用 | 服务端 `audio.json` 外部索引 |

---

## 七、独立管理港口（`-admin-addr 127.0.0.1:9090`，玩家面返回 `404`）

> 全部管理员与开发者接口仅挂载在 `AdminRoutes()`（默认监听回环 `127.0.0.1:9090`，通过 SSH 隧道/内网访问）。必须使用 `POST /api/admin/auth/login` 签发的 4 小时 `admin` 作用域令牌，所有写操作均受 Origin/Sec-Fetch-Site CSRF 校验并记入 `admin_audit_logs`。玩家端 7 天令牌在管理端口会被直接拒绝 (`401`)。

| Method | Path | 前端主调用点 | 用途说明 |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/admin/auth/status` | `AdminApp.vue` | 查询是否启用二次访问口令 `DTS2D_ADMIN_ACCESS_KEY` 与监听模式 |
| `POST` | `/api/admin/auth/login` | `AdminApp.vue` | 管理员登录（5次失败锁定10分钟防爆破），签发 4 小时管理令牌 |
| `GET` | `/api/admin/auth/me` | `AdminApp.vue` | 校验当前管理令牌与过期时间 |
| `POST` | `/api/admin/auth/logout` | `AdminApp.vue` | 吊销当前管理令牌并记入审计日志 |
| `GET` | `/api/admin/overview` | `AdminOpsView.vue`、`AdminUsersMailView.vue` | 读取全服账号、近期 20 场归档与运行房间概况 |
| `POST` | `/api/admin/notice` | `AdminOpsView.vue` | 更新大厅管理员广播公告 |
| `POST` | `/api/admin/rooms` | `AdminOpsView.vue` | 管理员新建 `quick` 或 `demo` 练习训练房 |
| `POST/DELETE` | `/api/admin/rooms/{id}` / `/{advance,reset,abort}` | `AdminOpsView.vue`、`DevMapEditor.vue` | 管理员推进禁区、重置回 0 禁、中止对局或强制删房 |
| `GET` | `/api/admin/rooms/{id}/actors` | `AdminOpsView.vue` | 查看指定房间活跃真人玩家列表 |
| `POST` | `/api/admin/rooms/{id}/grant-item` | `AdminOpsView.vue` | 向指定房间/玩家定向刷发道具 |
| `POST` | `/api/admin/users/{id}/role` | `AdminUsersMailView.vue` | 变更玩家/管理员权限（保留最后一位管理员） |
| `POST` | `/api/admin/users/{id}/credits` | `AdminUsersMailView.vue` | 管理员调账积分/切糕并写入 `user_reward_logs` |
| `POST` | `/api/admin/users/{id}/password` | `AdminUsersMailView.vue` | 管理员重置指定账号密码 |
| `POST` | `/api/admin/messages/send` | `AdminUsersMailView.vue` | 以系统名义发送私信、全服群发广播及奖励附件 |
| `POST` | `/api/admin/rewards/settle` | `AdminUsersMailView.vue` | 手动颁发头衔或结算成就进度 |
| `GET` | `/api/admin/catalog/health` | `AdminOpsView.vue` | 物品目录完整性与失效引用体检 |
| `GET` | `/api/admin/catalog/items` | `AdminOpsView.vue`、`DevItemEditor`、`DevItemCodexTable` | 完整分页（≤500）与多维筛选（分域/细类/武器子类/贴图状态/NPC/系列）查询物品图鉴，附 `codex` 与 `summary` 进度统计 |
| `GET` | `/api/admin/catalog/projectiles` | `DevItemCodexTable` | 查询已注册射弹贴图及 `weapons.json` 全量灵系 `barrage.shape` A/B/C 分级汇总 |
| `POST` | `/api/admin/catalog/validate` / `/reload` | `AdminOpsView.vue` | 校验或热重载 `server/data`（会递增静态配置 `ETag` 版本） |
| `GET` | `/api/admin/db/tables` / `/{table}` | `AdminDbExplorerView.vue` | 白名单数据表结构与分页浏览（`password_hash` 强制脱敏） |
| `POST` | `/api/admin/db/query` | `AdminDbExplorerView.vue` | 受限只读 SQL 诊断（`mode=ro`、`2s` 超时、200 行上限、`password_hash` 脱敏） |
| `GET` | `/api/admin/configs` | `AdminConfigCenterView.vue` | 枚举 `server/data/` 白名单 `.json` 文件列表 |
| `GET` | `/api/admin/configs/refs` | `AdminConfigCenterView.vue` | 返回物品模板、NPC 与地图名称轻量字典，供可视化 JSON 阅读器/选择器实时反查中文名 |
| `GET/PUT` | `/api/admin/configs/file` | `AdminConfigCenterView.vue` | 读取或原子保存白名单 `.json` 配置（SHA256 冲突保护 + `LoadAll` 严格校验 + 失败自动回滚 + 热重载） |
| `GET` | `/api/admin/audit` | `AdminAuditBackupView.vue` | 分页查询 `admin_audit_logs` 管理操作审计记录 |
| `POST` | `/api/admin/backup/db` | `AdminAuditBackupView.vue` | `VACUUM INTO` 生成一致性 SQLite 在线快照并流式下载 |
| `POST` | `/api/admin/backup/data` | `AdminAuditBackupView.vue` | 仅打包 `server/data/` 白名单 JSON 的 `.tar.gz` 归档下载（绝不含 `.env`） |
| `GET` | `/api/dev/maps` | `DevMapEditor.vue`、`DevLootEditor.vue`、`DevNpcEditor.vue` | 列出可编辑地图（`0..34`） |
| `GET/PUT` | `/api/dev/maps/{id}` / `/spatial` / `/spatial/apply-preset` / `/spawns` / `/rebalance-loot` | `DevMapEditor.vue`、`DevLootEditor.vue`、`DevNpcEditor.vue` | 读取、保存地图拓扑、刷物/NPC 池与一键平衡 |
| `GET` | `/api/dev/templates` | `DevMapEditor.vue`、`DevMapWorkshopV2.vue`（隔离管理端） | 按 `templateId` 列出全部独立 `MapTemplate` 摘要（含 v2 `schemaVersion`、`roomFrames`、`zoneRegions` 计数） |
| `GET/PUT` | `/api/dev/templates/{templateId}` | `DevMapEditor.vue`、`DevMapWorkshopV2.vue`（隔离管理端） | 读取或经 `ValidateMapTemplate` + `commitDevDataChange` 原子写入并热重载 `map_templates/<templateId>.json` |
| `GET` | `/api/dev/room-shells` | `DevRoomShellEditor.vue`、`DevMapWorkshopV2.vue`（隔离管理端） | 列出全部已注册的复合房间壳 `RoomShellDef` |
| `GET/PUT/DELETE` | `/api/dev/room-shells/{shellId}` | `DevRoomShellEditor.vue`（隔离管理端） | 读取、原子保存并热重载 `room_shells/<shellId>.json`，或删除（被 `MapTemplate.roomFrames` 引用时返回 `409 Conflict`） |
| `GET` | `/api/dev/assets/list` | `DevRoomShellEditor.vue`、`DevMapWorkshopV2.vue`（隔离管理端） | 按可选 `?category=` 枚举 `webDir/assets/{tiles,terrains,room_shells,props,containers,devices}/*.png`（排除 `scene_layouts/`） |
| `GET` | `/api/dev/inspect/maps` | `DevMapInspect.vue`（隔离管理端） | 列出全部已加载 `MapTemplate` 及其在指定 `?room=` 房间内的实体与异常计数摘要 |
| `GET` | `/api/dev/inspect/map/{templateId}` | `DevMapInspect.vue`（隔离管理端） | 返回无迷雾/无视线遮挡的完整 `90m×90m` `WorldSnapshot`（含真实 `ground_hidden` 物品名）及纯函数审计报告 |
| `POST/GET` | `/api/dev/inspect/map/{templateId}/screenshot` | `DevMapInspect.vue`（隔离管理端） | 保存或读取全照亮巡检 PNG 截图（`variant=clean\|overlay`，仅接受 PNG 魔数头，落盘 `scratch/inspect_shots/`） |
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

- **2026-12-25（Neo 战斗界面与拾取）**
  - `WorldSnapshot.self` 新增可选 `gender`（`m`、`f`）和 `entryNo`（本次入场播报的编号，正整数）。两项仅随本人快照下发，重连沿用，不用作角色 ID。旧快照缺失时隐藏编号。`enemyVisionM` 与圆形索敌判定统一，包含天气、涉水地形和被动效果，`sectorBonusM` 仍单列。
  - `pickup_item`、`loot_chest`、`loot_corpse` 使用 [LootPayload](../server/internal/protocol/loot.go)，前端对应 [types.ts](../client/src/game/types.ts)。分别传 `itemId`、`chestId + itemIdx`、`corpseId + itemIdx`。物品索引从 0 起，遗体的 `-1` 代表取钱。`targetSlot` 为 0 时自动合并或选空格，1 和 8 分别为主副手，2～7 为指定背包格。
  - 可选的 `source`（容器或遗体物品）和 `destination`（指定背包格原物）传 `{name, kind, effect, stack, templateId?, enhanceLv?, flags?}`。服务器在转移物品的同一把锁内核验。地面物品只按场景 ID 定位，拒绝带 `source` 的请求。`requireEmpty` 要求目标格仍为空，`requireMerge` 要求仍能安全合并，防止属性差异造成未经确认的替换。旧客户端可省略这些条件。满包自动拾取失败时物品保留原处，指定格替换时旧物回箱或落在脚边。
  - 移除上行 `heal_ailment` 及扣除 200 体力的执行路径。`heal_injury` 每次消耗 50 体力处理一处部位伤。物品配置的同名药物行为仍由 `use_slot` 触发。

- **2026-12-24（固定出生点与场景交互）**
  - 地图模板可在 `npcSpawnPoints` 中按 `npcSpawns` 的类型号配置有序的 `{x, y, name?}` 站位。数量不超过该类出生数。指定名称时须唯一匹配该类 NPC，未配站位的名额保留原有随机规则。该配置仅供地图编辑和模拟使用。
  - 玩家快照的 `ChestView.reachDistanceM` 仅在视线可达且交互距离不超过 2.6 米时下发，`0` 有效。场景家具按最近碰撞边缘计距，小箱按中心计距。解锁或搜索完成后，`items` 直接给出当前可拿的物品和槽位，离开范围即撤回。客户端无需按中心距离再筛选。
  - `nearDoorId` 和 `nearDeviceId` 最多下发一个，等距优先门。两者均优先于 `nearChestId`。容器优先选最近未开启且未封锁的目标。斜门的高亮和碰撞共用 `DoorView.points` 四角，`x/y/w/h` 表示其轴对齐外接范围。

- **2026-12-21（LootPrefab L1~L3 · #38/#39/#40）**：
  - 新增 `server/data/containers.json`（14 类 `ContainerPrefab` 字典）、`MapTemplate.containers[]` / `lootPools[]` 与 `ItemTemplate` 反向来源池索引 `PoolSourcesByItem`，纯函数 `judge_loot.go` 接管有限库存无放回抽取、异容比例配额、分布溢出与全局随机容器/地面分流（存量图平滑映射到 `chest_rare`/`chest_supply`）；
  - `ChestView`（复用 `WorldSnapshot.chests` / `nearChestId` / `loot_chest` 通道）增量新增可选字段：`containerId`、`prefabId`、`label`、`verb`、`interactScript`（`instant_free`/`instant_sp`/`channel_noisy`/`locked_key`）、`spCost`、`capacity`、`locked`、`dormant`、`unlockStage`、`unlockKey`、`searchSec`、`searchProgress`、`solid`、`colliderW`、`colliderH`（保留 `tier` 兼容）；同步更新 `client/src/game/types.ts`、`predictor.ts`、`prefabRegistry.ts`、`propDevicePass.ts`、`GameArena.vue` 与 `RightMenu.vue`。
- **2026-12-20（MapPrefab MP1/MP2 · #33/#34）**：
  - `WorldSnapshot` 增量携带当前槽位实际选中的独立地图模板契约：`templateId`、`biomeId`、`weatherExposure`（`*float64` 指针，确保 `0.0` 完整室内值不被 `omitempty` 吞掉）、`isIndoor`；
  - `MapListEntry` 增量携带 `templateId`、`biomeId`、`thumbnail`；`/api/config/maps` 公共契约保持不变，继续严禁泄露 `spatial`（`obstacles` / `bushes` / `scenery` / `chestPoints`）；
  - 前端 `resolveBiome(snap.biomeId, snap.mapId)`、`WeatherPass` 与 `audioMgr.syncWeatherAmbience` 改为以服务端下发 `biomeId` / `weatherExposure` 为权威源，仅在缺少字段的老快照/回放时回退 `MAP_BIOME_TABLE` / `getMapWeatherExposure`。
- **2026-12-19（调查报告与胜者宣言上线）**：
  - 新增 `server/data/death_reports.json`（完整导出 33 条原版阵亡标题/叙述与 `【Ｅ】`/`【Ｐ】` 便签吐槽）；死亡报告**严禁落库**，仅随 `WorldSnapshot.death`（新增 `stateCode` 与 `report: InvestigationReportView`）单次下发，支持客户端 2× PNG 导出；
  - `MatchEndingView` 新增可选 `matchId` 与 `report: InvestigationReportView`（胜利/解离报告严格清空 `comments`，绝不展示 `【Ｅ】`/`【Ｐ】` 便签）；`WinnerActorSnapshot` 扩展 `playerKills`、`npcKills`、`damageTaken`、`maxDamage`、`weatherName`、`manifesto`；
  - 新增 `POST /api/matches/{id}/manifesto`（登录且须为本局 `winners` 成员，401/403 校验），写回 `matches.winner_json` 与主优胜者 `summary_json.winnerMotto` 并递增 `ArchiveVersion`；
  - `/winner`（`WinnerArchiveTab.vue` / `WinnerProfilePanel.vue`）接入 `查看胜利报告` 入口，复用 `InvestigationReportSheet.vue` 与 `reportBuilder.ts` 从归档 `winners` + `news` 还原报告并支持优胜者补写宣言。
- **2026-12-24（四级语义区域与工坊收口）**：
  - 管理面（`127.0.0.1:9090`）新增 `GET /api/dev/prefabs`（`DevPrefabsResponse`），返回已加载的 L1 `atoms`、L2 `rooms`、L3 `buildings` 摘要供 `DevMapWorkshopV2.vue` 渲染四级装配清单与轮廓；
  - `GET /api/dev/templates`（`DevTemplateSummary`）新增可选计数 `buildings` 与 `outdoorEntities`；
  - `WorldSnapshot` 新增可选 `zoneRegions?: ZoneRegionView[]`（仅在全照亮巡检快照 `BuildFullZoneInspectSnapshot` 中下发，包含地图级、L2/L3 继承室内区及镜像水域标签，零增加 30Hz 局内同步开销）。
- **2026-12-19（#2 / #3 / #21 二批）**：
  - `WorldSnapshot` 新增可选 `death`（`DeathReportView`：`deathCause`、`killerName`、`lastWord`、`pages`），仅在 `!self.alive && matchPhase != "ended"` 时下发，承载 `dead_local` 阵亡剧情弹窗；
  - `POST /api/rooms` 与 `POST /api/admin/rooms` 请求体支持可选 `titlePerksEnabled?: boolean` 开关（默认 `true`）；
  - `MatchArchiveSummary` 新增 `winnerTitles?: WinnerTitleBrief[]` 列出合作胜利全部优胜者头衔（首位保留触发结局道具的主攻手）；
  - 属性强化药与技能书（`MA`/`MD`/`MH`/`MS`/`MV`/`ME`/`VP`..`VV`）改为无读条即时生效且禁止批量使用。
- **2026-12-19（#2 / #3 / #21 第一批）**：
  - `WorldSnapshot` 新增 `shopStockIncluded` 与 `shopStock`（按连接游标 `ShopStockVer` 差量同步商店剩余库存，`client/src/game/net.ts` 缓存复用）；
  - `ActorView` 新增副手武器摘要字段 `offhandKey`、`offhandName`、`offhandClass`、`offhandEffect`、`offhandStack`、`offhandMaxStack`、`offhandFlags`（并在 `equipment` 列表中包含 `"offhand"` 槽位）；
  - WS `use_slot` 载荷（`UseSlotPayload`）新增可选 `quantity` 支持即时强化/修补类道具（磨刀石/钉/针线包/纽扣）批量使用（单次 ≤99，失败/碎裂自动中止）；WS 新增 `swap_offhand` 指令（快捷键 `Q`），原子交换主手与副手武器并保留枪械弹匣存弹；
  - `loot_corpse` 移除 0.8s 摸尸读条改为立即执行，`pickup_item`/`loot_chest`/`loot_corpse`/`swap_bag_slots`/`drop_slot` 均支持槽位 `8`（副手）；
  - `RoomSummary` 新增只读字段 `titlePerksEnabled`；`RoomAlivePlayer`、`WinnerActorSnapshot` 新增 `activeTitleId`，`MatchArchiveSummary` 新增 `winnerTitleId`；`LogEventPayload.channel` 支持 `"achievement"` 实时推送成就解锁提示。
- **2026-12-19**：**Issue #22 战斗对策重构**在 `ActorView` 新增可选字段 `barrierMask`、`barrierHeatPct`、`drainAuraMask`，同步更新 `server/internal/protocol/messages.go`、`client/src/game/types.ts` 与 `renderer.ts` 外环可视化。
- **2026-12-19**：**NPC Step 2A 底座**在 `WorldSnapshot.actors`（`ActorView`）新增两个可选语义字段 `relation`（`self`/`ally`/`friendly`/`neutral`/`hostile`）与 `interactive`（布尔值，标识可交互 NPC），同步更新 `server/internal/protocol/messages.go` 与 `client/src/game/types.ts`（通过 `TestProtocolGoTSContract` 契约校验）。
- **2026-12-18**：落地**玩家面基础网络安全与反垃圾注册防线**：新增 `GET /api/auth/register-challenge`（内置 5×7 扭曲位图 PNG 验证码 + HMAC 单次防重放令牌 + 最小人工填写耗时 + 隐藏蜜罐字段，同时支持可选 Cloudflare Turnstile Siteverify）、多层注册与登录/建房/发信滑动窗口限流、同 IP 并发 WS 连接上限、`TrustedProxies` + `TrustCloudflare` 经 Cloudflare CIDR 校验的真实客户端 IP 解析（防灰云/绕过 CDN 场景下的 `CF-Connecting-IP` 与 `X-Forwarded-For` 伪造）、全站玩家面安全响应头与请求体大小封顶（`/api/auth/*` 16KiB、其他写接口 64KiB）。
- **2026-12-19（复合武器滚轮切换）**：`ActorView` 新增可选字段 `weaponModeIdx`（当前激活模组索引 `0`/`1`）与 `weaponAltKey`（非空表示手持双系复合武器 `w_compound` / `WXY`，值对应另一系子键如 `WG`/`WK`）；WS 新增上行指令 `compound_mode_switch`（payload `{ delta: number }`），仅切换复合武器当前攻防模组并后台保留装填进度，与 `j` 词条变形指令 `weapon_swap` 相互独立。
- **2026-12-19（技能模块化一期）**：`ActorView` 新增可选字段 `activeTitleId` 与 `grantedSkills`（非社团来源技能列表，如头衔独占/NPC 独占/Buff）；`GET /api/admin/configs/refs` 新增 `skills` 技能模组字典（`AdminConfigRefSkill`）供 DIY NPC 组装器复用；`POST / PUT /api/dev/npcs` 强校验 `skills[]` 禁止挂载 `player_only` / `title_only` 技能。
- **2026-12-19**：新增 `#17` `/alive` 切糕刚不灵与切糕点外卖接口（`POST /api/rooms/{id}/alive/gamble`、`POST /api/rooms/{id}/alive/sponsor`），并在 `GET /api/rooms/{id}/alive` 内嵌 `gamble` 与 `sponsorOpen`（复用现有轮询，零新增轮询通道）。
- **2026-12-16**：实施**方案 A 双端口隔离与可视化后台**：拆分 `Routes()`（玩家面 `:8080`）与 `AdminRoutes()`（回环管理面 `127.0.0.1:9090`），彻底清理玩家 SPA `/admin`/`/dev` 界面与端口残留特权；新增 4 小时管理作用域令牌、防爆破限流、CSRF/安全头、`admin_audit_logs` 审计表、白名单 SQLite 只读浏览器、配置中心热重载与在线快照备份接口。
- **2026-12-15**：建立全量接口协作清单；落地 `ListRecentMatches` 瘦身 + `ArchiveVersion` 30s 内存缓存、`GET /api/rooms` + `ensureLobbyRooms()` 去瀑布流、`/api/rooms/{id}/alive` 入场预载（零重复查库）、`/news` `afterSeq` 增量轮询、`POST /api/auth/login` 随附 `unreadMessages`、`/api/config/*` 弱 `ETag` + `configCache.ts` 单会话内存缓存，移除 `apiUpdateProfile`/`apiClubs` 死代码。
