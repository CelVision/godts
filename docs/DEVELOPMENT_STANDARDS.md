# 常磐大逃杀 2D（DTS-2D）开发规范与架构治理细则

> 本文档与根目录 [`AGENTS.md`](../AGENTS.md) 共同构成仓库强约束开发基线，适用于所有人工开发与 AI Agent 协作。

---

## 第 1 章 仓库边界与单向依赖

1. **服务端分层与依赖单向化**（`server/internal/`）：
   ```text
   protocol / config  <--  engine / store  <--  lobby  <--  cmd/server
   ```
   - `protocol` 与 `config` 为最底层契约与只读配置层，不得依赖 `engine`、`store`、`lobby`。
   - `engine` 为 30Hz 权威仿真域，**严禁**依赖 `lobby` 或 `store`；需要持久化的事件通过回调/返回结构交由上层编排处理。
   - `lobby` 负责 HTTP/WS 协议解析、鉴权、参数校验、缓存与编排 `engine`/`store`，**不得**内联编写复杂战斗或 AI 规则公式。
2. **前端目录职责分工**（`client/src/`）：
   - `views/`：路由级页面容器（只编排当前页面状态与子组件）。
   - `components/`：可复用业务/UI 组件（严禁新页面级路由文件继续放入 `components/`）。
   - `game/`：非 UI 领域模块（`api.ts`、`configCache.ts`、`net.ts`、`predictor.ts`、`types.ts`、`renderer/` 等）。
   - `styles/`：设计令牌与模块样式（按主题/域拆分）。
3. **Legacy 严格隔离**：
   - `server/internal/`、`server/cmd/server/`、`server/cmd/catalog-ctl/` 与 `client/src/` **严禁**引用或导入 `legacy/` 路径（仅历史迁移工具 `server/cmd/migrate-data` 除外）。

---

## 第 2 章 运行判定与逻辑执行拆分规范

为消除 `sim.go` / `combat.go` / `npcs.go` / `victory.go` 中纯规则与副作用耦合的问题，所有新增及重构后的规则判定必须遵循**判定层（Judgment）与执行层（Execution）分离**：

1. **纯判定层（`judge_*.go`）硬性约束**：
   - **零状态写入**：严禁修改 `SimWorld`、`MapZone`、`Actor` 字段或切片/Map 内容；输入参数只读。
   - **零锁与零 IO**：严禁持有/申请互斥锁，严禁调用 `pushLog`、`broadcastTypedNewsLocked`、数据库写入或生成 VFX/SFX 副作用。
   - **确定性输出**：输入纯只读上下文，输出明确的决策结果结构体（例如 `CombatPlan`、`BotIntent`、`VictoryDecision`、`VisibilityResult`）。
   - **强制表驱动测试**：每个 `judge_*.go` 必须配套纯单元测试（无需启动完整房间或定时器）。
2. **状态执行层**：
   - 仅负责按 `CombatPlan` / `BotIntent` / `VictoryDecision` 修改世界状态、扣减耐久/血量、生成掉落/尸体、发射日志与全局新闻播报。

---

## 第 3 章 统一协议治理（Single Protocol Source of Truth）

1. **`server/internal/protocol/` 为前后端唯一权威协议源**：
   - 所有 WebSocket 帧与 HTTP 公开 API 的请求/响应体均须以强类型 Go `struct` 定义于 `server/internal/protocol/`（按域分文件：`ws_snapshot.go`、`ws_events.go`、`http_rooms.go`、`http_portal.go`、`http_account.go`、`http_dev.go` 等）。
2. **严禁新增裸 `map[string]any` 接口响应**：
   - `server/internal/lobby/` 新增或重构接口禁止返回无类型 `map[string]any`（仅允许极少数只读调试透传字段并附注释说明原因）；存量接口在阶段 D 按批收敛并执行棘轮计数清零。
3. **双端契约同步**：
   - 新增或修改任何接口路由、字段名、枚举值，必须同步更新：
     1. `server/internal/protocol/*.go`；
     2. `client/src/game/types.ts`；
     3. [接口协调用全表（`docs/dts2d_api_catalog.md`）](./dts2d_api_catalog.md)。
4. **客户端 HTTP 收口规则**：
   - `client/src/` 内禁止在任何 Vue 组件或页面中裸调 `fetch(`；所有网络请求必须通过 [`client/src/game/api.ts`](../client/src/game/api.ts) 或 [`client/src/game/configCache.ts`](../client/src/game/configCache.ts) 统一发起，以保证鉴权头、错误处理与缓存策略一致。

---

## 第 4 章 30Hz 服务端与 60fps 渲染热路径红线

1. **禁止 30Hz 全服 `range w.actors` 扫描**：
   - 碰撞、近战/弹道命中、索敌、潜行探测等热路径必须使用 `z.Grid` 空间网格或 `z.Actors` 区域索引。
   - 区域人数/NPC 计数、全服存活统计优先使用 $O(1)$ 增量维护计数器，禁止每帧循环汇总。
2. **热路径零大内存分配**：
   - 30Hz tick 与快照构建循环严禁每帧 `make(map[...])` 重建历史帧或空间索引；复用环形缓冲与预分配缓冲。
3. **静态地形与低频数据不得 30Hz 重复广播**：
   - 不变的地图障碍物、草丛、地景几何仅在入图/切图时随状态版本同步；`maps` 摘要等低频元数据按脏标记或低频同步。
4. **前端 PixiJS 渲染热路径红线**：
   - 战争迷雾禁止无节流每帧 CPU 整屏重画与纹理重传（须做位移/视角阈值节流，或迁至 GPU 通道）。
   - 静态障碍物与地景不得在 `render()` 中每帧 `clear()` 全量重绘。
   - 禁止在 60fps 主循环内无缓存地反复 `new Text` / `new Graphics`。

---

## 第 5 章 文件体量棘轮与编码格式规范

1. **文件行数上限（棘轮原则）**：
   - **新文件**（`.go` / `.ts` / `.vue` / `.css`）软上限 **500 行**，硬上限 **800 行**。
   - **存量超标文件**执行「触碰即拆解」棘轮原则：严禁在 800+ 行巨石文件中继续追加大规模逻辑，每次修改应同步剥离独立职责模块，只减不增。
2. **文件编码与换行符**：
   - 所有源码、配置、JSON 与文档必须保存为 **UTF-8 无 BOM**。
   - 源码/配置/JSON/Markdown 统一 **LF** 换行符（`.ps1` 脚本为 **CRLF**），由仓库根目录 `.gitattributes` 与 `.editorconfig` 约束。
3. **格式化与静态检查**：
   - 提交前 Go 代码必须保持 `gofmt -l .` **零输出**、`go vet ./...` **零错误**；
   - 前端构建需通过 `vue-tsc --noEmit` 与 `vite build`（阶段 D 接入 ESLint 后需同步通过 `npm --prefix client run lint`）。

---

## 第 6 章 统一验证门禁

每次修改代码、配置或文档后、提交或部署前，必须在仓库根目录执行：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1
```

门禁自动校验：**UTF-8 无 BOM**、**Legacy 隔离**、**前端裸 `fetch()` 边界**、**文档相对链接完整性**、**`gofmt`**、**`go vet`**、**`go test -count=1 ./...`**、**`go build`**、**`npm --prefix client run build`**，并打印超大文件与 `map[string]any` 存量棘轮指标。
