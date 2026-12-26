# ACFUN大逃杀 2D · Neo 写实调查卷宗前端设计规范与资产档案

> 本规范覆盖默认 Neo 界面。大厅延续调查卷宗的纸面风格，战场沿用纸签与黄铜刻度，切换至深色战地终端。未迁移页面继续使用暗色背景。经典版保持独立布局。

## 大厅与战斗的衔接

- 首屏和 Vue 使用同一规则。没有保存偏好、偏好无效或浏览器禁止读写时进入 Neo。已保存的 `classic` 继续生效。个人设置和战局内 Esc 菜单均可切换。
- 从纸质卷宗转入战斗，保留黄铜、暖白和纸纹三个辨认点。用黄铜标示选中项和主操作，青绿标示生命与可用状态，朱红留给危急和禁区。状态同时有文字或数字。
- 战斗 UI 只在 `.neo-arena-shell` 中启用。详见[战地终端布局与操作](./neo_battle_arena_docked_layout_design.md)。
- 登录、大厅、入场、个人设置和帮助页使用各自的卷宗样式。新加的战斗字号与按钮规则应限定在战斗组件中，避免影响这些页面。

---

## 1. 核心设计理念

### 1.1 世界观叙事：从“战术终端”回归“时空特使调查档案袋”
- 玩家在游戏中扮演受「无名机关」派遣、追踪幻境异常与「红暮」线索的**时空特使（调查员）**。
- 大厅视觉隐喻采用 **「PB.gif 虚空桌面 × 写实牛皮纸档案袋 × 卷边打印档案纸 × 金龙通讯社特派号外」**：
  - 将“大房间 / 快速模式战况”视为摆在调查员桌案上的打印战况简报与特派号外报纸；
  - 用真实材质肌理、铅笔随手涂鸦徽记、回形针、钢笔、Loonie 硬币与朱红印章建立触感焦点；
  - 彻底清除“35图 / 11图 / 0/12”等硬核数字噪音、二次元立绘看板与“初始位置随机分配，无需选择地点”等面向开发者的提示语。

### 1.2 信息边界与拷贝约束
1. **模式命名统一**：仅使用 **`大房间`** 与 **`快速模式`**，严禁出现 `35图`、`11图`、`0/12`。
2. **顶栏简洁识别**：顶栏标题纯白纸黑字刊印 **`ACFUN大逃杀 2D`**，移除旁侧多余的 `DTS-2D` 标签。
3. **无开发者提示**：大厅正文与 CTA 区仅保留世界观内自然叙事文案与《游戏帮助》索引。
4. **外链与导航分层**：
   - **`时空帧（TS-FRAMES）`**：仅收录姊妹服链接，采用原版游戏 `标题：链接` 句式与历代开发者特色字体/配色；
   - **社区/设定/致谢索引**：统一沉降到底部页脚（`世界观设定集 ↗`、`官方讨论区 ↗`、`常磐大逃杀鸣谢页面 ↗`、`无名机关爱发电 ↗`）。

---

## 2. 三层物理空间与桌案道具规范

### 2.1 三层物理结构（`.neo-dossier-*`）
| 层级 | 对应载体 | 关键视觉规范 | 运行时资产路径 |
| :--- | :--- | :--- | :--- |
| **Layer 1 · 虚空桌面与牛皮纸档案袋** | `.neo-dossier-desk` + `.neo-dossier-folder-wrap` | `/img/PB.gif` 铺底配径向暗角柔光；牛皮纸底板（`inset: -12px -15px -16px -18px`）+ 右上角独立未裁剪标签 `CASE FILE // TS-104B6` + 左脊压痕虚线 + 黄铜眼扣红绳（`.neo-dossier-eyelet`）+ 两张微错位垫底纸边（`.neo-dossier-stack-a/b`） | `/img/PB.gif`<br>`/assets/ui/dossier/kraft_tile.webp` |
| **Layer 2 · 卷边棉质档案白纸** | `.neo-dossier-paper` | Warm Archival Paper 纹理，中心横向折痕（`top: 48%` 细渐变）、右下角 `44px` `clip-path` 折角卷边 + `.neo-dossier-curl-shadow/flap/crease` 三层投影；设 `color-scheme: light` 及 `:-webkit-autofill` 覆写防止深色填充污染 | `/assets/ui/dossier/paper_tile.webp` |
| **Layer 2 纸面水印 · 金龙徽记铅笔草稿** | `.neo-dossier-pencil-watermark` | 仅取原版 `crimsong.png` 上方龙虎几何主徽（去文字），放大至 `width: 330px` 置于纸面右下角（`right: 22px; bottom: 48px; transform: rotate(-6deg); opacity: 0.19; mix-blend-mode: multiply; z-index: 1;`），模拟特使开会临摹红暮相关线索的铅笔侧涂涂鸦 | `/assets/ui/dossier/crimsong_pencil.webp`（原稿归档 `/img/story/crimsong.png`） |
| **Layer 3 · 写实案头静物** | 纸夹 / 钢笔 / 加元硬币 | 1. **金属曲别针**：直接夹在左栏调查员名片左上角（`.neo-dossier-clip-behind` `z:1` + `.neo-dossier-clip-on` `z:8`；未登录标题左留 `44px` 避让）；<br>2. **放大复古黑漆 14K 金尖钢笔**：`248×350px` 高精矢量，位于档案袋右下外缘（`right: -158px; bottom: 10px; rotate(9deg)`），不遮挡纸面印章与页脚；<br>3. **加拿大 1 加元 Loonie 硬币**：基于 Wikipedia `2023_Loonie_-_reverse.webp` 风格化铜金质感，`92×92px` 位于档案袋**左下角**外缘（`left: -86px; bottom: 22px; rotate(-11deg)`）。<br>*(外缘静物及眼扣在视口 `<= 1400px` 时自动隐藏，防止溢出水平滚动条)* | `/assets/ui/dossier/loonie_stylized.webp` |

---

## 3. 排版、字体与色彩 Token

### 3.1 默认「混排」字体系统（原版像素刊头 + 仿宋公文正文）
| Token | 字体栈 | 用途 |
| :--- | :--- | :--- |
| `--dossier-font-head` | `"Vonwaon16px", "FusionPixel12px", "Songti SC", "SimSun", serif` | 顶栏主标题、左侧游戏大标题、金龙号外头条、栏目标题、朱红封印按钮 |
| `--dossier-font-body` | `"FangSong", "STFangsong", "Songti SC", "SimSun", serif` | 公文正文、广播公告、调查报告表格单元格、电讯播报正文 |
| `--dossier-font-ui` | `"PingFang SC", "Microsoft YaHei", -apple-system, BlinkMacSystemFont, sans-serif` | 导航菜单、表单按钮、表头、禁区标签、页脚声明 |
| `--dossier-font-mono` | `ui-monospace, SFMono-Regular, Menlo, Consolas, "Courier New", monospace` | 倒计时、人数/伤害统计、`CASE FILE` 标签、50×13 战况种子字符画 |

字体文件托管路径（全量完整字库 `.woff2`）：
- `/assets/fonts/VonwaonBitmap-16px.woff2`
- `/assets/fonts/fusion-pixel-12px-proportional-zh_hans.woff2`
- `/assets/fonts/fusion-pixel-10px-proportional-zh_hans.woff2`

### 3.2 纸面与印油色彩 Token
```css
--dossier-ink: #1e1b18;        /* 铅印正黑墨水 */
--dossier-ink-soft: #4d463c;   /* 次级标注深褐灰 */
--dossier-ink-muted: #766d60;  /* 注释/时间戳浅褐 */
--dossier-paper: #f6f1e6;      /* 主档案暖白纸 */
--dossier-paper-alt: #ece5d6;  /* 表头/公告底色 */
--dossier-rule: #c6beae;       /* 细虚线与表格内框线 */
--dossier-rule-strong: #23201c;/* 刊头双线与强外框 */
--dossier-red: #b91c1c;        /* 朱红印章/封锁禁区/击倒标签 */
--dossier-red-deep: #991b1b;   /* 链接与深印油高光 */
--dossier-amber: #b45309;      /* 琥珀警示/下批禁区预告 */
```

### 3.3 自选头衔稀有度纸面适配
使用 `/api/config/titles` 下发的 `TitleSpec.rarity`，替代固定「时空特使」标签，点击头衔直接跳转 `/profile` 更换：
- `grey`: 灰墨 `#374151` / 浅灰底 `#f3f4f6`
- `lime`: 深翠 `#166534` / 淡绿底 `#dcfce7`
- `clan`: 靛蓝 `#075985` / 淡青底 `#e0f2fe`
- `magenta`: 绛紫 `#86198f` / 淡紫底 `#fae8ff`
- `orange`: 赭橙 `#9a3412` / 淡橙底 `#ffedd5`
- `rainbow`: 动态复古彩虹渐变字体

### 3.4 「时空帧（TS-FRAMES）」开发者风格类
在纸面保持 WCAG 可读性的同时还原原版 `index.php` 姊妹服文字特征：
- `.ts-evergreen`: `#15803d` × `FusionPixel12px`（桃箱主服：`MOMOBAKO`）
- `.ts-minirainbow`: `FusionPixel12px` × `neoDossierTsRainbow`（先锋服 / 先锋 2 服 / 新电波）
- `.ts-classic`: `#1d4ed8` × 宋体铅字（1 服：`GE经典版本`）
- `.ts-sienna`: `#c2410c` × `FusionPixel12px`（春原服：`沙包之地`）
- `.ts-violet`: `#7e22ce` × `FusionPixel12px`（璃梦服：`据说国内速度很快？`）

---

## 4. 大厅布局与交互结构

### 4.1 左栏自上而下顺序（`324px` 固定列）
1. **曲别针别住的调查员名片**：登录表单 + 注册/游客通道，或已登录头像 + **自选头衔徽章** + 积分/切糕 + 个人主页/站内信/历史优胜/管理后台/退出。
2. **游戏版本与大标题横幅**（`.neo-dossier-game-banner`）：上方小字 `游戏版本：...`，下方粗黑大字 `ACFUN 大 逃 杀 2D`。
3. **广播公告（`ADMINMSG`）**：展示并过滤掉 `35图`/`11图` 字段；附适度游戏提示。
4. **时空帧（`TS-FRAMES`）**：仅列举 7 个姊妹服（`标题：链接`）。
5. **当前房间的战况播报**：通过 `/api/rooms/{id}/news` 实时跟随右侧当前选定房间（大房间或快速模式所选房间）。

### 4.2 右栏布局与快速模式单行下拉表
1. **金龙通讯社 · 特派号外 + 智能战况种子字符画**：
   - `dossierAsciiArt.ts` 基于 `(roundNum, kills, restrictedCount, restrictStage, weatherName, hotMapName)` 生成 `50×13` 确定性字符画，配朱红印章与动态号外标题。
2. **游戏模式切换与计时条**：`大房间 | 快速模式`。
3. **快速模式专属单行下拉表（`.neo-dossier-quick-bar`）**：
   - 为避免快速房间列表过多挤占竖向版面，切换至 `快速模式` 后仅占**一行高**：
     - 顶层左侧触发条显示**当前选定/参战中的房间**（或无房间提示 + 可选数量 `N 间`），点击向下浮层展开可滚动列表；
     - 同行右侧集成 **`退出`（退出选中或当前战局）、`解散`（房主/管理员）、`+ 新建`（打开浮层内联建房栏）、`刷新`**；
     - 当对局结束倒计时归零，后端 `RoomManager` 自动清理房间后，前端自动移除选项并重置为空态提示；
     - 下拉表下方直接展开该快速房间的**独立调查报告表**（独立禁区节奏、参战概况、最高伤害、自动逃避禁区、已封锁禁区与下批禁区预告），与大房间表共享同一套报表结构。
4. **近期归档卷宗（最多 3 条） + 唯一朱红印章式主行动栏**。

---

## 5. 后续全站子页面迁移路线图（预留阶段）

待各子页面（整备入场 `/entry`、地图 `/map`、进行状况 `/news`、幸存 `/alive`、历史优胜 `/winner`、排行榜 `/rank`、个人档案 `/profile`、游戏帮助 `/help/*`、管理台 `/admin`）基础业务功能全部稳定后，按以下方式分批接入档案袋主题：
1. 将 `AppShell.vue` 中的档案袋包裹条件从 `isNeoUi && path === '/'` 放宽至已迁移路由白名单；
2. 复用本文件定义的 `--dossier-*` 变量、`.neo-dossier-sec`、`.neo-dossier-table`、`.neo-dossier-btn`、`.neo-dossier-seal-btn` 与 `.neo-dossier-stamp` 替换对应页面的 `.neo-card` 与深色 `text-slate-*` 类；
3. 子页面全部迁完前，未列入白名单的路由（尤其是 `/dev` 开发工坊）继续保持深色 `.neo-shell-bg`。
