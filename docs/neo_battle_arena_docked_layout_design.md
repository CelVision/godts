# Neo 前端战斗页面重构设计方案：四边外置边框 + 中央纯净画布

> 文档状态：**方案 B 瘦身迭代已实施**（面向 `client/` Neo 风格战斗界面，兼顾零遮挡外框与高画布占比）  
> 适用范围：统一收口并设计于 **Neo 风格前端（`isNeoUi === true`）**；传统风格前端（`classic`）保持现有布局与交互不变。  
> 关联文档：[frontend_layout_ui_review.md](file:///c:/inetpub/wwwroot/docs/frontend_layout_ui_review.md)

## 0. 方案 B 瘦身与视觉聚焦迭代记录（当前实装版本）

基于玩家实测反馈（「画面没有重点、UI 复杂易疲劳」），当前 Neo 战斗页已按**方案 B（瘦身外框折叠版）**完成以下升级：

1. **去顶栏 + 右侧默认折叠，画布占比提升至 ~70%**：
   - 移除全宽 `NeoTopBar`；区域名、坐标、禁区倒计时、存活数、天气、缩放与 `[Esc]` 菜单统一归口到右上紧凑雷达模块，彻底消除跨区重复。
   - 右侧 `NeoRightDock` 默认以 **164~184px 精简战斗态**（圆形雷达 + 单源区域状态 + 6 项竖排图标导航轨 + `◀ Tab 展开面板`）停靠；点击任一页签或按 `Tab` 展开至 `356~408px` 整备态，按 `Esc` 或点击 `收起 ▶` 秒收。
2. **居中大棋盘传送弹窗（`NeoTeleportModal`）**：
   - 点击右侧 `传送` 图标或按 `M` 键在视口中央弹出宽敞的 `10×10` 非压缩 `ChessboardMap`（附 `棋盘/列表` 切换与 `ConsoleSubPanel` 终端控制子面板），选定目标后自动关闭并开始 `3s+1s` 读条。
3. **左侧单行物品耐久/弹匣背景进度条 + 道具分类配色**：
   - 后端通过 `BagItemView.maxStack`、`EquipSlotView.maxStack`、`GroundItemView.maxStack` 与 `ActorView.weaponMaxStack`（严格仅 Self 可见）下发权威上限（枪械取弹匣上限 `ReloadCap`，非枪械取 `max(模板最大耐久, 初始/合并上限)`，无限耐久为 `-1`）。
   - `NeoLeftBag`（`[1]~[7]`）与 `NeoLeftNearby` 整行背景即为实时耐久/弹匣进度条，并按道具类型着色：**武器淡红 / 补给绿色 / 电子设备蓝色 / 药剂与特殊黄色 / 弹药与陷阱暖橙 / 防具钢蓝紫 / 饰品淡紫 / 毒补给毒紫**。
   - 完整保留 **附近掉落（地面/箱子/尸体）整行或拖拽把手拖入 `[1~7]`** 与 **包裹物品拖到画布或附近区丢弃** 交互。
4. **状态栏与底部栏去重降噪**：
   - `NeoLeftVitals` 保留大号 HP/SP 与全屏唯一 `￥` 资金显示，**怒气与歌魂缩小为紧凑双列微条**；移除画布下方冗余的「未挂载社团」常驻栏（仅挂载社团或具备歌唱/切形态/起爆动作时显示 `NeoActionBar`）。
   - 移除右侧 `装备` 页中与左侧重复的 `武器与随身包裹 (1~7)` 表格及重复资金显示（传统抽屉模式保持不变）。
   - `NeoBottomComms` 默认收束为 **40~44px 单行超薄条**（`战况 | 进行` 单行最新播报 + 向上展开历史抽屉 + 单行 `[Enter] 聊天...`）；`BattleSpeechBar` 空闲时完全隐藏（0px），仅在触发交战/击杀/遗言台词时在底部上方以字幕条浮现。
   - 外框统一改为低对比哑光深炭黑（`#070a0f` + 极淡灰描边），突出中央 2D 战场为唯一亮区焦点。

---

---

## 1. 背景、社区反馈与核心设计原则

### 1.1 现存问题（社区核心痛点）
当前战斗页（`GameArena.vue`）无论传统还是旧版 Neo，均采用「全屏 PixiJS 画布 + 多张悬浮窗口叠放其上」的模式。实机体验中暴露了以下结构性缺陷：

1. **悬浮窗割裂感强且遮挡战场**：左上状态/背包、左下附近物品、右上雷达、底部聊天与技能栏像多个散落的网页浮层贴在 2D 画面上，视觉像「窗口堆叠」而非一体化的战术游戏客户端。
2. **展开菜单时信息严重挤压与重排**：打开右侧 `RightMenu` 抽屉后，右上雷达左移、画布右半区被遮盖，战斗中看合成/商店/地图时被迫丢失视野。
3. **战况/播报/聊天单窗切换导致漏消息**：底部日志框只能切单标签看 `战场状况 / 进行状况 / 聊天`，实战中盯伤害日志时容易漏掉禁区/击杀播报或队友消息。
4. **高频操作路径绕远**：附近战利品过多时需切入右侧「附近」页签，拖拽路径横穿战斗画布，既增加操作成本又易引发误触。

### 1.2 核心设计原则（统一归入 Neo）
本次重构**全部统一设计到 Neo 前端中**，遵循五大硬性原则：

1. **纯净中央画布原则（Pure Center Viewport）**：将浏览器视口通过 CSS Grid 明确切分为「外置四边 UI 边框 + 中央纯净 2D 战场视口」。所有常驻 HUD、雷达、背包、日志、终端均移出画布外侧，**中央 PixiJS 画布上不再叠放任何常驻悬浮窗口**。
2. **外置一体化战术边框（Docked Tactical Bezel）**：四边区域采用统一的 Neo 深色战术边框与 1px 细分割线（`--neo-border` / `--neo-bg-elevated`），取消浮窗圆角阴影与悬浮留白，呈现高密度、零遮挡、硬朗一体的桌面客户端观感。
3. **零切换直达高频信息**：
   - 左侧三段常驻：**左上血量状态 / 左中随身背包 / 左下附近物品**；
   - 下端三联常驻：**战况日志 / 进行状况 / 聊天与遗言** 同屏并排；
   - 右侧常驻标签终端：原版 Tab 菜单常驻化，支持 **`Tab` 快速左右切换标签页**。
4. **传统模式零回归、功能单源不漂移**：
   - `classic`（`isNeoUi === false`）保留原全屏画布 + 悬浮 HUD + 抽屉式 `RightMenu`，不破坏老玩家习惯；
   - `neo` 与 `classic` 共享同一套游戏会话状态（WebSocket / 预测器 / PixiJS 渲染器 / 拖拽引擎）以及同一套右侧功能页体（通过 `RightMenu` 支持 `mode="drawer" | "docked"`），杜绝后续接口或玩法更新时 Neo 再次落后。
5. **延续可读性与层级规范**：严格继承 [frontend_layout_ui_review.md](file:///c:/inetpub/wwwroot/docs/frontend_layout_ui_review.md) 的字号刻度（正文 `13px`、数字等宽 `tabular-nums`、微标签不小于 `11px`）与 `z-index` 分层约束。

---

## 2. 整体画面网格与多分辨率像素预算

### 2.1 四边外置边框总览图

```text
+----------------------------------------------------------------------------------------------------------+
| TOP BAR (外置顶栏，全宽 100vw，高 34~38px)                                                                |
| 房间名 | [#ID] 地图名 (棋盘坐标) | X/Y禁 | 阶段徽章(连斗/死斗/停激活/黑入) | 天气 | 禁区倒计时 | 缩放 | WS/RTT | [Esc]菜单 |
+-------------------------+-----------------------------------------------------+--------------------------+
| LEFT-TOP (左上：血量数值) |                                                     | RIGHT TABS (常驻全高标签栏)|
| 头像 / 称号 / 昵称 / Lv  |                                                     | 装备|合成|传送|技能|商店|队伍 |
| HP / SP / SS / 怒气条    |               PURE 2D PIXIJS CANVAS                 +--------------------------+
| 攻防 / 姿态[Ctrl] / 资金 |             (纯净中央游戏场景视口)                  |   RIGHT TAB BODY         |
+-------------------------+                                                     |   (RightMenu docked)     |
| LEFT-MID (左中：随身背包) |          · 零常驻悬浮窗，100% 纯净视野              |   · 装备(6防具+熟练+伤病) |
| [1] 主武器 / [2~7] 背包 |          · 仅允许极少数瞬态边缘提示                 |   · 合成(配方+特种合成)   |
+-------------------------+                                                     |   · 传送(紧凑棋盘免滚+子面板)|
| LEFT-BOTTOM (左下：附近) | CENTER ACTION BAR (画布下方外置战斗技能条)           |   · 技能 / 商店 / 队伍    |
+-------------------------+-----------------------------------------------------+--------------------------+
| SPEECH BAR (全宽外置台词演出条，高 26px) : 【击杀】玩家名「...」 [词开/关]    | 雷达 / 侦察 (右下角常驻)  |
+---------------------------------------+---------------------------------------+--------------------------+
| BOTTOM-LEFT: 战况 / 进行状况 (标签切换) | BOTTOM-MID: 聊天频道 (chat + 输入框)   | [TacticalRadar] | [动态槽]|
| 带未读角标，底部自动滚屏              | 全员/队内聊天 + 遗言 + Enter 发送     |  30m / 45m 雷达 | 地点/敌情|
+---------------------------------------+---------------------------------------+--------------------------+
```

> **为什么下端三联播报栏采用「全宽 100vw」而非仅夹在中间列下？**  
> 在 `1366×768` 或 `1280×720` 分辨率下，中间画布宽度约 `712~770px`；若 3 个文字窗口挤在中间列下方，每栏仅剩 `~237px`，中文击杀播报和聊天输入框会严重折行。采用全宽跨 3 列后，即使在 `1280×720` 下每栏也有 `~426px` 宽，在 `1920×1080` 下每栏达 `~640px`，阅读清晰且输入从容。

### 2.2 CSS Grid 外壳结构定义

Neo 战斗根容器设为 `h-screen w-screen overflow-hidden grid`（锁定视口不出现整页滚动条）：

```css
.neo-arena-shell {
  display: grid;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  grid-template-columns: var(--neo-left-w) minmax(0, 1fr) var(--neo-right-w);
  grid-template-rows: var(--neo-top-h) minmax(0, 1fr) var(--neo-bottom-h);
  grid-template-areas:
    "top    top    top"
    "left   center right"
    "bottom bottom bottom";
  background: #04070d;
}
```

- `center` 区域内部为垂直 Flex：`flex-1 min-h-0 relative` 承载纯净 `canvasHost` + `shrink-0` 承载外置战斗技能条 `NeoActionBar`（位于画布底框之外，不遮挡画布 1 像素）。
- `left` 区域内部为垂直三段布局（Grid/Flex），按比例分配「左上状态 / 左中背包 / 左下附近」，确保 `[1]~[7]` 槽位完整直视、左下列表可独立滚动。
- `right` 区域由常驻全高 `RightMenu (mode="docked")` 独占，保证 `1280×720` 下传送棋盘图也可一屏完整展示。
- `bottom` 区域分为两块：左侧（`BattleSpeechBar` + `战况/进行状况` 合并标签页与 `聊天` 并排两列）+ 右下角固定与右栏同宽的 `雷达 / 侦察` 槽位（`TacticalRadar` + 动态 `EnemyIntelCard`）。

### 2.3 多分辨率像素预算表

| 分辨率档位 | 顶栏高 | 左栏宽 (`--neo-left-w`) | 右栏宽 (`--neo-right-w`) | 下栏高 (`--neo-bottom-h`，含台词条) | 技能条高 | **中央纯净画布尺寸 (W×H)** | 画布宽高比 | 画布面积占比 |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **2560×1440 (2K)** | 40px | 320px | 460px | 228px | 50px | **1780 × 1122** | 1.59 : 1 | 54.2% |
| **1920×1080 (FHD)** | 38px | 304px | 436px | 200px | 48px | **1180 × 794** | 1.49 : 1 | 45.2% |
| **1440×900 (WXGA+)** | 36px | 268px | 364px | 172px | 44px | **808 × 648** | 1.25 : 1 | 40.4% |
| **1366×768 (主流笔电)** | 34px | 252px | 344px | 152px | 42px | **770 × 540** | 1.43 : 1 | 39.6% |
| **1280×720 (最低桌面)** | 32px | 240px | 328px | 142px | 40px | **712 × 506** | 1.41 : 1 | 39.1% |

> **极窄视口（`< 1100px` 或高度 `< 660px`）自动降级保护**：
> - 当 `viewportW < 1100px` 时：允许右栏点击顶栏「折叠右栏」临时收起（默认仍展开，或在 `< 960px` 时自动折叠为抽屉），下端三联栏切换为紧凑 3 标签单列，保证中央画布宽度不低于 `480px`。
> - 在 `1280×720` 及以上所有标准桌面视口下，**四边全部常驻展开，零重叠、零横向溢出**。

---

## 3. 四边常驻功能区详细设计

### 3.1 顶栏（`NeoTopBar` — 全宽，高 32~40px）
合并原 Neo 顶部遥测胶囊与传统模式右上角地图/缩放/网络信息，消除冗余重复：

- **左段（位置与战局识别）**：
  - 房间徽章（`activeRoomName || roomId`）
  - 当前区域：`[#mapId] mapName` + 棋盘坐标 `(gridCoord)`（点击可直接把右侧终端切到「区域传送」页）
- **中段（核心战局节奏）**：
  - 禁区进度：`restrictStage / maxRestrictStages禁`
  - 阶段告警徽章：`死斗模式` / `连斗` / `停激活` / `已黑入(HACK)`
  - 当前天气：`weatherName`
  - 下次禁区倒计时：`nextRestrictSec`（≤20s 琥珀脉动预警；已结束显示红标）
  - 信道能量指示（仅 `consoleUnlocked` 解锁时显示：`信道 api/max`）
- **右段（工具与连接状态）**：
  - 实时坐标与移速（`>=1440px` 显示）：`(x, y) · speed m/s`
  - 画布缩放控制：`[-]` `100%` `[+]`（对应 `-` / `0` / `+` 快捷键）
  - 网络指示：绿/琥珀圆点 + `WS` + `RTT ms` + `R回滚`
  - 系统菜单按钮：`[Esc] 菜单`（打开 `SystemMenuModal`：音频/BGM、显示视野圈、切换传统/Neo风格、返回大厅）

---

### 3.2 左侧三段常驻栏（`NeoLeftRail` — 宽 240~320px）

左侧严格按玩家反馈划分为**左上 / 左中 / 左下**三段独立模块化边框，共享 1px 水平分隔线。

#### ① 左上：玩家状态与血量数值（`NeoLeftVitals`）
- **身份头行**：
  - `44×44px`（紧凑档 `38×38px`）角色头像 + 在线/受击高亮描边
  - 称号徽章（`activeTitle` + `activeTitleCss`）+ 玩家昵称 + `Lv.X`（进度条或悬浮查看经验 `exp/upExp`）
  - 第二行紧凑胶囊：社团名（未选社团时显示醒目琥珀按钮「未选社团 → 点此挂载」，点击直达右侧「技能」页）、击杀数 `击杀 K`、资金 `￥Money`、技能点 `SP+N`（>0 时高亮）
- **核心四维数值条（固定高度，等宽数字 `neo-tabular`）**：
  - **HP（生命）**：粗进度条（高 14~16px）+ 精确值 `hp / maxHp`（低于 25% 红脉冲预警）
  - **SP（体力）**：进度条 + `sp / maxSp`
  - **SS（歌魂）** & **怒气（Rage）**：双列并排半宽进度条（`SS ss/maxSs` | `怒 rage/100`），节省纵向高度
- **即时战况小行**：
  - 简明属性速览：`攻 att` · `防 def` · `姿态 [Ctrl] 切换按钮`
  - 伤势与异常徽章行：有伤势/异常时紧凑横排高亮标签（点击标签直接把右侧终端切到「装备」页的包扎/净化区），无伤病时折叠为极简单行或隐藏以省出空间给背包和附近物品。

#### ② 左中：常驻随身背包（`NeoLeftBag`）
- **标题栏**：`随身背包` + 占用计数 `X/6` + 快捷提示 `点击使用 · 拖至画布丢弃`
- **主武器固定位 `[1]`**：
  - 展示当前装备武器名、系别徽标（`[殴/斩/射/投/爆/灵]`、非本系提醒）、攻击力/耐久（`formatDurability`）
  - 远程/充能武器行内嵌入**弹药胶囊 + `[R]` 装填按钮**；右侧提供卸下按钮（或拖入 `[2]~[7]` 换装）
  - 带有 `data-drop-zone="weapon"`，支持从背包或附近拖拽武器直接换装
- **6 格背包槽 `[2]~[7]`**：
  - 固定 6 行紧凑单列清单（每行高 `28~34px`），**在 `1366×768` 及以上完全无需滚动即可一眼看全 6 格**：
    - 左侧拖拽把手 `⋮⋮`（`startDragImmediate`）+ 键位标 `[2]..[7]`
    - 中段物品名 + 类别短标 + 特殊属性/毒药标记
    - 右段等宽数值 `效E / 耐久S` + 悬浮/常驻极简丢弃按钮（或直接拖到中央画布丢弃）
  - 保留全部现有交互：`2~7` 键盘使用、`startDragWithThreshold` 点击使用/拖拽互换、同种物品自动合并与**投毒警告红框高亮**（`canMergeItemsPreview`）。

#### ③ 左下：常驻附近物品（`NeoLeftNearby`）
- **标题栏**：`附近物品` + 实时总数徽标（宝箱/地面/尸体合计）+ 空态提示 `周围暂无可拾取物品`
- **优先级分区列表（`flex-1 min-h-0 overflow-y-auto`）**：
  1. **未开启宝箱（置顶强提示）**：醒目琥珀边框按钮 `[F] 开启稀有宝箱 (-10体力)` / `[F] 开启小型补给箱 (N格)`，并标注距离 `1.2m`；
  2. **已开宝箱内物品（`[箱]` 青色前缀）**：左 `⋮⋮` 拖拽把手 + 点击一键拾取进空槽 + 效/耐数值；
  3. **地面掉落物品（`[地]` 琥珀前缀）**：左 `⋮⋮` 拖拽把手 + 点击一键拾取 + 效/耐数值；
  4. **附近尸体（`[尸]` 玫瑰红前缀）**：折叠/展开式卡片，含尸体姓名、一键拿取资金 `￥N` 按钮、以及尸体内装备/背包物品清单（支持点击拿取与 `⋮⋮` 拖拽）。
- **核心人体工学收益**：
  - 左下「附近物品」紧贴左中「背包 `[2]~[7]`」正下方，包裹满时**将附近物品向上短距离拖拽 ~120px 即可精准替换指定槽位**，全程位于左栏内部，完全不经过中央战场画布，彻底杜绝拖拽误开火！

---

### 3.3 中央下方外置战斗技能条（`NeoActionBar` — 嵌于画布底框外，高 40~48px）

为了保持「中央画布 100% 纯净」且让战斗冷却一眼可见，原悬浮在画布底部的技能栏**外置下沉到画布下边框与下端播报栏之间**（仅占据中间列宽度，形成画布底部的战术仪器槽）：

- **未挂载社团时**：单行提醒条「尚未挂载社团 — 点击选择社团（直达右侧技能页）」。
- **已挂载社团时**，左至右紧凑排布：
  1. **身法位移槽**（`Space` / 兼容 `Shift`，冷却倒计时 / 就绪高亮，非本系武器置灰提示）
  2. **主动技槽**（`E`，如格挡/烟雾，按社团动态显示）
  3. 细分隔线
  4. **社团核心技能 3 槽**（`[Z]` / `[X]` / `[C]`，显示怒气消耗/剩余次数/CD/路线抉择高亮）
  5. **条件动态快捷按钮**（有才显示）：
     - 技能路线快捷切换（如 `c1_veteran` / `c3_offset` / `c5_focus`）
     - 歌卡歌唱按钮（`♪ 歌名 · -SS / CD`）
     - 变形武器切换（`weaponFlags.includes('j')`）
     - 爆破/地雷引爆状态提示（`RMB 引爆 · 已布雷 N`）

---

### 3.4 下端信息栏与右下角雷达槽（`NeoBottomComms` — 全宽，高 144~188px）

下端采用「左侧双列信息流 + 右下角雷达侦察槽」布局：

- **左半主区（`flex-1 min-w-0`）**：
  - 顶部窄条（高 26px）：紧凑版 [`BattleSpeechBar.vue`](file:///c:/inetpub/wwwroot/client/src/components/BattleSpeechBar.vue)。
  - 下方两列并排（`grid-cols-2`）：
    1. **左列 — `战况` / `进行状况` 合并标签框**：继承传统页签切换手感并带未读数量角标（切回一页自动清零并滚至底部），省出右侧空间。
    2. **右列 — `聊天` 与遗言常驻列**：顶部滚动流 + 底边紧凑输入行（`[公频/队内]` + 输入框 + 发送）。
- **右下角槽位（对齐右栏宽度 `var(--neo-right-w)`）**：
  - 左侧放置常驻 [`TacticalRadar.vue`](file:///c:/inetpub/wwwroot/client/src/components/TacticalRadar.vue)（`30m / 45m`）；
  - 右侧放置**双态动态情报位**：未悬停敌人时显示当前地图缩略图与所在区域玩家/NPC简报；悬停中央画布任意敌人时瞬切紧凑版 [`EnemyIntelCard.vue`](file:///c:/inetpub/wwwroot/client/src/components/EnemyIntelCard.vue)，画布零遮挡。

---

### 3.5 右侧全高常驻标签终端（`NeoRightDock` — 宽 316~428px）

`NeoRightDock` 100% 纵向空间分配给常驻 `RightMenu (mode="docked")`，因此即使在 `1280×720` 下：
- **2D 棋盘传送地图（[`ChessboardMap.vue`](file:///c:/inetpub/wwwroot/client/src/components/ChessboardMap.vue) `:dense="true"`）** 全 10×10 网格与状态条无需垂直滚动即可一屏看全；
- 6 个精简标签（`装备 / 合成 / 传送 / 技能 / 商店 / 队伍`）支持单键 `Tab` 向右循环切换与鼠标直接点击。

---

## 4. 中央纯净画布与 PixiJS 渲染工程适配

将 `<canvas>` 从全屏绝对定位迁移至 CSS Grid 中央格子，必须配套完成以下 5 项渲染与交互适配，确保精度、手感与公平性不受损：

### 4.1 容器尺寸监听（`ResizeObserver` → `app.resize()`）
- 现状：`client/src/game/renderer.ts:845` 使用 `Application.init({ resizeTo: container })`。PixiJS v8 的 `resizeTo` 仅监听 `window.resize`，**不会监听非窗口触发的容器宽高变化**（如切换主题、折叠雷达副头、折叠台词条或窄屏收起右栏）。
- 改造方案：
  1. 在 `renderer.ts` 暴露 `resize(): void`（内部调用 `this.app?.resize()` 并刷新相关缓存）；
  2. 在 `GameArena.vue` 对 `canvasHost` 挂载 `ResizeObserver`，尺寸变动时通过 `requestAnimationFrame` 防抖调用 `renderer.resize()`，并在 `onBeforeUnmount` 断开监听。
  3. 经核查 `renderer.ts` 中的坐标换算函数（`getAimYawFromScreen`、`getAimDistMetersFromScreen`、`setCursorFromScreen`、`hitTestEnemyAtScreen`）均已基于 `this.app.canvas.getBoundingClientRect()` 的 `rect.left / rect.top / rect.width * 0.5 / rect.height * 0.5` 计算，**天然支持任意偏移和尺寸的中央视口，无需重写数学公式**。

### 4.2 画布事件严格边界隔离
- 现状：`GameArena.vue:2933–3005` 在 `window` 上全局监听 `mousemove / mousedown / mouseup / contextmenu`，再用 `isUiInteractionTarget` 与 `data-ui-panel` 排除 UI 点击。
- 改造优化：
  1. `canvasHost` 作为独立 DOM 容器，悬停侦察（`hitTestEnemyAtScreen`）与开火起手（`mousedown`）严格限定为事件目标位于 `canvasHost` 内的 `<canvas>`；
  2. 保留 `window` 上的 `mouseup` 与 `mousemove` 追踪：当玩家**从画布内按住左键开火/蓄力并拖出画布边缘**时，仍可继续平滑更新瞄准角并在松开时正确结算（不会卡死蓄力状态）；而**在四边 UI 内按下的鼠标绝不会误触发攻击**。
  3. 滚轮缩放（可选增强）仅响应发生在 `canvasHost` 内的 `wheel` 事件，不影响左栏/右栏/底栏的正常文本滚动。

### 4.3 跨区域拖拽交互闭环（`dragDrop.ts`）
经核查 `client/src/game/dragDrop.ts:176–203`，`detectDropTarget(clientX, clientY)` 已按如下顺序判定：
1. `[data-drop-zone="bag"]`（slot `2~7`）或 `[data-drop-zone="weapon"]`（slot `1`）
2. `[data-ui-panel="true"]` → `'panel'`（安全取消，不丢弃）
3. `el.tagName === 'CANVAS'` → `'map'`（丢弃到角色脚下地面）

在四边外置边框下，这一机制天然契合且更加直观：
- **所有四边边框容器均标记 `data-ui-panel="true"`**；
- **拾取/替换**：从左下「附近物品」向上拖拽到左中「背包 `[2~7]`」或「主武器 `[1]`」——距离极短、不经过画布；
- **整理/合并**：在左中「背包 `[2~7]`」内互相拖拽；
- **丢弃物品**：将左中「背包 `[2~7]`」拖入中央纯净画布任意位置（命中 `CANVAS` → `target.kind === 'map'`），释放瞬间画布边框呈现醒目琥珀虚线提示「松手丢弃到地面」。

### 4.4 视野半径公平性（自动默认缩放建议）
- `renderer.ts:25` 当前固定初始 `BASE_PPM = 28`（1 米 = 28 像素）。
- 当画布高度由 `1080px` 变为中央视口的 `794px`（1080p）或 `540px`（768p）时，若仍按 `28 ppm` 渲染：
  - `1920×1080` 可见世界范围约 `42m × 28m`（角色居中半径 `14m`）；
  - `1366×768` 可见世界范围缩至 `27.5m × 19.3m`（半径 `9.6m`，可能小于远程武器与探测视野半径！）。
- **推荐自适应基准缩放**：
  - 在 Neo 边框模式下，首次进入房间或画布初始化时，根据 `canvasHost` 实际短边自动计算推荐 `defaultPpm = clamp(Math.round(canvasH / 28), 18, 28)`（例如 1080p 维持 `28`，900p 约 `23`，768p 约 `20`，720p 约 `18`），让各分辨率玩家默认都看到约 **28 米纵向战场视野**；
  - 玩家依然可随时用 `-` / `+` / `0` 手动缩放（`16~48 ppm`），`0` 键重置到当前分辨率的推荐基准。

### 4.5 允许叠加在中央画布上的「极少数瞬态元素」白名单
为坚守纯净画布原则，除以下 5 类非交互或强阻断瞬态元素外，**禁止在 `canvasHost` 内叠加任何 DOM 面板**：
1. 受击/后坐力边缘暗角（`pointer-events-none`）
2. 3s+1s 传送读条 / 物品使用与开箱引导条（悬浮于画布顶部居中极窄条，操作结束即消失）
3. 断线重连黄色紧急横幅（网络恢复即消失）
4. 成就解锁瞬时 Toast（3 秒自动淡出，不拦截点击）
5. 全屏阻断级模态弹窗（`z-[60]`：`SystemMenuModal`、目标选择弹窗、剧情过场、结算/胜利画面）

---

## 5. 键位重构与 `Tab` 快速切页方案

### 5.1 键位冲突规避：`Tab` vs `Shift` 身法键
- 当前 `ShiftLeft` / `ShiftRight` 与 `Space` 同时绑定为实时身法技能；因此 **不设立向左切换快捷键**，保留 `Shift` / `Space` 身法触发零延迟。
- 仅使用单键 `Tab` 向右循环切换 6 个右侧常驻标签页，配合鼠标直接点选任意标签。

### 5.2 确认键位方案（Neo 边框模式）

| 操作 | 确认键位 | 说明 |
| :--- | :--- | :--- |
| **右侧标签：向右循环切换** | `Tab` | 单键零组合，浏览器焦点由 `e.preventDefault()` 拦截 |
| **右侧标签：切换至指定页** | 鼠标直接点击 | 6 标签常驻可见，直点即切 |
| **快捷查看传送地图** | `M` | 一键跳转「传送」标签；若已在传送页，再按一次 `M` 返回上一标签页 |
| **快捷进入其他页** | 状态联动点击 | 点击「未选社团」直达 `skills`；点击伤势标签直达 `equip` |
| **取消 / 系统菜单** | `Esc` | `取消目标选择 → 取消读条 → 开关系统菜单` |
| **核心战斗键（完全不变）** | `WASD`/方向键、`Space`/`Shift` 身法、`LMB`/`J` 攻击、`RMB` 引爆、`E`/`Z`/`X`/`C`/`F`/`R`/`Ctrl`/`2~7`/`-`/`+`/`0` | 与传统模式完全一致 |

> **输入焦点安全规则**：当焦点位于下端聊天输入框、合成搜索框或队伍输入框内时（`INPUT` / `TEXTAREA` / `SELECT`），自动暂停所有战场与 `Tab` 切页热键（仅保留 `Esc` 失焦退出输入）。

---

## 6. 组件拆分与架构落地设计

当前 [`GameArena.vue`](file:///c:/inetpub/wwwroot/client/src/components/GameArena.vue) 超过 3200 行，将 Neo 新边框布局直接拆分为清晰的模块树，同时保持与 `classic` 共享引擎核心，**不再维护两套分离的业务接口调用**。

### 6.1 模块架构图

```mermaid
flowchart TD
    GA["GameArena.vue (共享会话宿主: WebSocket / Prediction / PixiJS / Audio / Modals)"]
    Canvas["唯一 canvasHost (PixiJS v8 + ResizeObserver)"]
    Classic["Classic 分支 (isNeoUi = false): 全屏画布 + 原悬浮 HUD + RightMenu(drawer)"]
    NeoShell["Neo 边框外壳 (isNeoUi = true): CSS Grid 4-Sided Tactical Frame"]

    GA --> Canvas
    GA --> Classic
    GA --> NeoShell

    NeoShell --> Top["neo/NeoTopBar.vue (全宽顶栏)"]
    NeoShell --> Left["neo/NeoLeftRail.vue (左侧三段)"]
    NeoShell --> Center["Center Cell: 挂载纯净 canvasHost + neo/NeoActionBar.vue"]
    NeoShell --> Right["neo/NeoRightDock.vue (右侧常驻终端)"]
    NeoShell --> Bottom["neo/NeoBottomComms.vue (台词条 + 下端三联播报/聊天)"]

    Left --> L1["neo/NeoLeftVitals.vue (左上: 血量/数值/状态)"]
    Left --> L2["neo/NeoLeftBag.vue (左中: 主武器 + 背包 2~7)"]
    Left --> L3["neo/NeoLeftNearby.vue (左下: 宝箱/地面/尸体)"]

    Right --> R1["TacticalRadar.vue + EnemyIntelCard.vue (docked)"]
    Right --> R2["RightMenu.vue (mode='docked', 隐藏背包副本与附近标签)"]

    Bottom --> B1["BattleSpeechBar.vue"]
    Bottom --> B2["战况(status) | 进行状况(news) | 聊天(chat)"]
```

### 6.2 关键组件改造清单

| 文件路径 | 变更类型 | 核心职责 |
| :--- | :---: | :--- |
| `client/src/game/renderer.ts` | 微调 | 新增 `resize()` 方法供 `ResizeObserver` 调用；新增 `setBasePpmForViewport(heightPx)` 保障窄高度下视野公平性 |
| `client/src/components/RightMenu.vue` | 增强 | 新增 `mode?: 'drawer' \| 'docked'`（默认 `'drawer'`）：<br>• `docked` 时改 `fixed` 为 `relative h-full w-full`，移除 `[M/Esc] 收起` 按钮<br>• `docked` 时标签数组改为 6 项（隐藏 `nearby`，由左下常驻承担），标签栏展示 `◀ Q/Tab ▶` 切换指示与左右切换按钮<br>• `docked` 时在 `equip` 页隐藏重复的背包 `[2~7]` 区块 |
| `client/src/components/GameArena.vue` | 重构编排 | 保留单一 `canvasHost` 与 `ResizeObserver`（通过模板结构让同一 `<div ref="canvasHost">` 在 `classic` 下全屏、在 `neo` 下处于 Grid `center` 区，**实现实时切换 Classic/Neo 风格时不重建 WebSocket、不断线、不重载 PixiJS 纹理！**）；更新 Neo 模式下 `Tab` / `Q` / `` ` `` / `[` / `]` / `M` / `Esc` 键位逻辑 |
| `client/src/components/neo/NeoTopBar.vue` | 新增 | 外置全宽顶栏（战局、地图坐标、禁区、天气、缩放、网络、菜单） |
| `client/src/components/neo/NeoLeftVitals.vue` | 新增 | 左上玩家血量、SP/SS/怒气、称号、攻防、姿态、伤病 |
| `client/src/components/neo/NeoLeftBag.vue` | 新增 | 左中主武器 `[1]` + 背包 `[2~7]`（拖拽、合并/毒药预览、装填、快捷使用） |
| `client/src/components/neo/NeoLeftNearby.vue` | 新增 | 左下附近未开宝箱、已开箱物品、地面物品、尸体资金与物品（支持向上短距拖入背包） |
| `client/src/components/neo/NeoActionBar.vue` | 新增 | 画布底框外置技能与社团操作条（位移/主动/Z/X/C/歌卡/变形/爆破） |
| `client/src/components/neo/NeoRightDock.vue` | 新增 | 右侧常驻外壳：顶部可折叠态势副头（`TacticalRadar` + 动态 `EnemyIntelCard`）+ 常驻 `RightMenu(mode="docked")` |
| `client/src/components/neo/NeoBottomComms.vue` | 新增 | 全宽下端栏：`BattleSpeechBar` + 三列并排（`战况日志` / `进行状况` / `聊天与输入`） |
| `client/src/style.css` | 增强 | 新增 `.neo-arena-shell` 响应式 CSS 变量（`--neo-left-w` / `--neo-right-w` / `--neo-top-h` / `--neo-bottom-h`）与统一 1px 边框分隔样式 |

> **关键工程亮点：无缝切换风格不掉线**  
> 如果 `isNeoUi` 切换时通过 `v-if` 销毁重建 `canvasHost`，会导致 PixiJS 上下文丢失。实现时应保持同一个 `<div ref="canvasHost">` 节点不被 `v-if` 卸载——具体做法是外层容器始终存在，在 `classic` 下该容器通过 class 切换为 `fixed inset-0`（四边栏不渲染），在 `neo` 下切换为 `grid-area: center` 的 flex 子项，再由 `ResizeObserver` 自动触发 `renderer.resize()`！这样在系统菜单里实时切换「传统 / Neo 风格」可以做到**零闪烁、零重连、零状态丢失**。

---

## 7. 视觉风格统一规范（Neo 边框语言）

1. **边框代替卡片浮层**：彻底移除战斗页悬浮卡片的 `shadow-2xl`、外边距 `gap-3 / p-3.5` 和半透明玻璃模糊（`backdrop-blur`），改为实底深空配色（`#070b14` 主板底、`#0b111e` 区块头）+ 统一 `1px solid rgba(45, 212, 191, 0.22)` 战术细线拼接，使整个屏幕像一块完整的电子战情终端。
2. **明确画布框界（Viewport Frame）**：中央纯净画布四周使用更醒目的 `1px solid rgba(45, 212, 191, 0.42)` 内嵌描边 + 极细四角 L 型准星装饰（纯 CSS `pointer-events-none`，不侵入画布交互），在拖拽背包物品悬停画布上时描边切换为琥珀虚线提示「丢弃到地面」。
3. **色彩克制与状态语义**：
   - 青绿（`teal-300/400`）：激活标签、雷达扫描、当前位置、边框骨架；
   - 鲜绿（`#98fb98` / `emerald-300`）：HP 健康、技能就绪、在线状态、技能点；
   - 琥珀（`amber-300`）：禁区倒计时、连斗、地面战利品、资金、未选社团提醒；
   - 玫瑰红（`rose-400`）：低血量警报、死斗、毒药合并警告、禁区地图、尸体与致命伤害。

---

## 8. 分阶段实施计划与验收清单

### Phase 1：外壳骨架与 PixiJS 视口适配（P0）
- 在 `renderer.ts` 新增 `resize()` 与可选视口基准 `ppm` 适配；
- 在 `GameArena.vue` + `style.css` 落地 `.neo-arena-shell` 四边网格，保证同一 `canvasHost` 在 `classic` / `neo` 之间无缝切换且触发 `ResizeObserver`；
- 验证画布瞄准、点击攻击、受击暗角、读条、拖拽丢弃到画布均坐标精准。

### Phase 2：顶栏、左侧三段与外置技能条（P1）
- 实现 `NeoTopBar`、`NeoLeftVitals`、`NeoLeftBag`、`NeoLeftNearby`、`NeoActionBar`；
- 校验左下附近物品向上拖入左中背包 `[2~7]`、背包拖入主武器 `[1]`、背包拖入中央画布丢弃的完整拖拽闭环与合并/投毒提示。

### Phase 3：下端三联播报与右侧常驻终端（P1）
- 实现 `NeoBottomComms`（`BattleSpeechBar` + `战况 / 进行状况 / 聊天` 三列并行 + 滚屏锁定 + 聊天输入）；
- 改造 `RightMenu.vue` 支持 `mode="docked"`，并实现 `NeoRightDock`（顶置可折叠 `TacticalRadar` + 悬停切换 `EnemyIntelCard` + 6 标签常驻）；
- 落地 Neo 键位方案（`Tab` 向右循环切页 + 鼠标直点、`M` 直达/往返传送页、`Esc` 简化流程），并精简全部 Neo 界面文本描述；

### Phase 4：多分辨率实机回归与验收（P2）
- 浏览器实机分别在 **`1920×1080`**、**`1440×900`**、**`1366×768`**、**`1280×720`** 四个视口截图验收：
  - [ ] 中央 PixiJS 画布 100% 无常驻 UI 遮挡，瞄准准星与点击坐标零偏差；
  - [ ] 左上血量、左中 `[1]~[7]` 背包、左下附近物品层次分明，无遮挡截断；
  - [ ] 下端三联窗口同时独立滚动，输入聊天不误触发移动/切页/技能热键；
  - [ ] 右侧 6 标签常驻完整，棋盘传送地图与 `ConsoleSubPanel` 布局不挤压，`Tab` 与反向键切换流畅且不误触身法位移；
  - [ ] 悬停敌人时右侧动态情报槽瞬时显示 `EnemyIntelCard`，移开恢复，画布无浮窗；
  - [ ] 切换回「传统风格 (`classic`)」后原版布局与快捷键 100% 保持原样；
  - [ ] 前端 `npm --prefix client run build` 与后端 `go test -count=1 ./...` 全部通过。

---

## 9. 已确认的细节决策

以下 3 项已由用户拍板定案并据此推进实现：

1. **标签切页快捷键**：仅保留单键 **`Tab` 向右循环切换** + **鼠标直接点击标签**；取消向左快捷键，保留 `Shift` / `Space` 身法无冲突。
2. **雷达与敌情卡落位**：放入**右下角外置槽位**（右栏下方，随敌情悬停瞬切紧凑 `EnemyIntelCard`），既不遮挡画面也不占用右侧标签页垂直空间，使传送棋盘全图可免滚动完整显示。
3. **文案精简与小屏视野**：Neo 界面移除多余英文眉标与长段提示文字，小屏按推荐方案自适应基准 `ppm` 维持约 28m 纵向视野公平性（仍支持 `-`/`+`/`0` 手动缩放）。
