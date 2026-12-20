# 战场渲染系统架构与天气系统工作记录

> 本文档梳理常磐大逃杀 2D（DTS-2D）基于 PixiJS v8 的完整战场渲染管线（地图装置、角色与 NPC、弹幕与技能特效、战争迷雾与天气系统），并记录天气渲染一至三期的实施内容与参数规范。

---

## 一、总体架构与 26 层渲染栈

核心控制器位于 [`client/src/game/renderer.ts`](../client/src/game/renderer.ts)，采用以下策略保障高帧率与低输入延迟：

- **渲染器初始化**：`pixi.js ^8.6.6`、`autoStart: false`（由 [`GameArena.vue`](../client/src/components/GameArena.vue) 主 `rAF` 循环显式调用 `renderer.render(...)` 与 `this.app.render()`）、`antialias: true`、`resolution = Math.min(2, window.devicePixelRatio || 1)`、`powerPreference: 'high-performance'`。
- **环形坐标系**：地图为 `MAP_SIZE = 90.0` 米的无缝环形空间（`wrapCoord` / `wrapDelta`），所有相机跟踪、实体插值、地形偏移与阴影投射均走最短环形差值。
- **完整图层顺序（由底至顶，挂载于 `worldLayer`）**：

| 序号 | 图层 / 节点 | 负责内容 |
| :---: | :--- | :--- |
| 1 | `groundTiling` | `TilingSprite` 生物群系地面平铺（随 `unwrappedCamX/Y` 连续滚动） |
| 2 | `gridGfx` | 10m 战术网格线（色值跟随 `getBiomeForMap`） |
| 3–4 | `staticWorldPass.sceneryLayer` / `sceneryGfx` | 道路、广场、室内木/砖/金属地板、水池、花坛、鸟居、停机坪、符文阵 |
| 5–6 | `staticWorldPass.obstacleGfx` / `propLayer` | 墙体、柱子、掩体木箱/课桌/神柱/终端/雪椅/墓碑与装饰贴图 |
| 7 | `corpseLayer` | 阵亡角色与 NPC 尸体节点池（含光环、像素贴图与名字标签） |
| 8 | `mineGfx` | 已部署地雷与天然/布置陷阱（触发菱形、未武装读条弧） |
| 9–10 | `telegraphLayer` / `telegraphGfx` | 复用预警贴图池（地雷/投掷落点圈）与引导箭头、滞空椭圆阴影 |
| 11 | `mobilityGfx` | 冲刺、翻滚、疾跑移动反向拖尾粒子 |
| 12 | `actorLayer` | 玩家与 NPC 节点池（圆形遮罩头像、血条、护盾/结界/三抽光环、状态字） |
| 13 | `staticWorldPass.bushLayer` | 可遮挡视线与隐蔽身形的灌木丛（支持自身进入半透明） |
| 14 | `swingLayer` | 近战武器挥舞贴图动画池（刀剑斩击/殴打/偏折） |
| 15 | `vfxGfx` | 实时弹幕几何体、光束（`WF_wave`/`beam`）、危险区与扇形/圆形预警 |
| 16 | `fxLayer` | 爆炸火球、冲击环、水花与歌魂波纹 `Sprite` 爆发动画池 |
| 17 | `floatLayer` | 伤害跳字与暴击/破甲/反伤/治疗标签对象池 |
| 18 | `speechLayer` | 局部角色对话与临终遗言气泡（同地图最多 4 条，自动淡出） |
| 19 | `smokeGfx` | 爆系战术烟雾弹圆形边界与半透明烟幕（独立于全局天气雾） |
| 20–21 | `fogPass.fogSprite` / `fogPass.fogGfx` | 离屏 2D 射线视野遮罩（白底 Alpha + 动态 `fogTint`）与外屏四分条带 |
| 22 | `fogPass.wallCapGfx` | 压在迷雾之上的墙体/柱体屋顶描边，保持建筑轮廓清晰 |
| 23 | **`weatherPass.root`** | **天气渲染层（外雾、阳光、雨雪、边云、闪电、极光）** |
| 24 | `itemSenseLayer` | 感知范围内的地面掉落物（始终锐利浮于迷雾与天气之上） |
| 25 | `ringGfx` | 可选调试辅助圈（视野、感知、隐身探测、陷阱探测半径） |
| 26 | `reticleGfx` / `reticleLayer` | 枪械扩散准星、瞄准镜镜片与鼠标反馈 |

---

## 二、地图与场景装置渲染

主要由 [`staticWorldPass.ts`](../client/src/game/renderer/staticWorldPass.ts) 与 `renderer.ts` 内置同步方法完成：

- **生物群系切换**：[`assets.ts`](../client/src/game/assets.ts) 将 `mapId 0..34` 映射至 7 套群系（`moonless`、`daisy_forest`、`school_urban`、`shrine_eastern`、`scifi_facility`、`snow_frost`、`wasteland_grave`），切图时自动替换 `groundTiling` 与掩体贴图。
- **视口裁剪与节点池**：`renderScenery`、`syncObstacles`、`syncBushes` 均使用 `active*Scratch` 集合与 `cullMargin` 仅更新屏幕可见区域，超出屏幕自动 `visible = false`，避免大地图无意义绘制。
- **场景装置**：
  - **物资箱（`syncChests`）**：区分普通/大型箱体，显示未开启光环与数量徽章。
  - **尸体（`syncCorpses`）**：保留阵亡者位置与可摸尸提示。
  - **地雷与陷阱（`mineGfx` + `telegraphLayer`）**：未布设完地雷绘制黄色 `armPct` 读条弧；已布设地雷和陷阱按元素色显示触发核心，调试圈开启时复用 `aimMineRing` 贴图展示爆炸半径。
  - **地面物品（`syncItemSense`）**：置于迷雾与天气之上，带轻微正弦上下浮动与图标/名称提示。

---

## 三、角色与 NPC 渲染

由 `syncActors` 与 `syncMobilityFX`（[`renderer.ts`](../client/src/game/renderer.ts)）统一维护对象池（`actorNodes`）：

- **位置平滑策略**：
  - 本机玩家使用客户端预测位置（`ClientPredictor.sampleVisualPos`）零延迟渲染。
  - 远端玩家与 NPC 采用 **`2.4 tick` 插值缓冲**（`history` 最多保留 12 个采样），若单帧位移 `> 4.5m`（传送/换位）自动清空历史防拉丝；当快照落后时允许最多 `1.5 tick` 温和外推。
- **视觉语义分层**：
  - 按 `relation`（`self` / `ally` / `friendly` / `neutral` / `hostile`）与 `clubId` 绘制外圈颜色与 `interactive` 标识。
  - 头像使用圆形 `portraitMask` 裁切并按需异步加载（`getOrLoadPortrait`）。
  - 血条（仅自身与可见目标）、受击护盾闪光（`shieldFlashLeft`）、**过热结界（`barrierMask` / `barrierHeatPct`）与近身三抽光环（`drainAuraMask`）**。
  - 异常与负伤短标签（`头/胸/腕/足/毒/烧/冻/麻/乱/现形`）。
- **反馈层**：移动拖尾粒子严格沿着**角色实际移动反方向**发射；伤害跳字（`syncCombatFloats`）与同图气泡（`syncSpeechBubbles`）按 TTL 淡出并回收销毁。

---

## 四、弹幕、近战挥舞、光束与危险区渲染

结合 `renderer.ts` 主循环与 [`vfxDraw.ts`](../client/src/game/renderer/vfxDraw.ts)：

- **弹幕预测插值**：`projInterp` 缓存每颗弹丸最近一次快照位置与速度，在帧间执行最多 `55ms` 的航位推算（`leadSec`），确保 30Hz 快照在 60fps 屏幕上丝滑飞行。
- **抛物线投掷物（`lobbed`）**：根据 `arcProgress` 计算二次函数抬高高度 `elevPx = 4*p*(1-p)*peakHPx`，地面同步绘制移动椭圆阴影、旋转落点环（复用 `aimLobRing`）与向内收缩的倒计时圆环。
- **多样化弹幕样式（`drawStyledProjectileFX`）**：覆盖 `gas`、`cannon`、`pellet/shotgun`、`amulet/square_spin`、`yinyang`、`star/snowflake`、`ring`、`knife/needle/diamond_bolt/double_tip/rice`、`serpent`、`thrown`。
- **光束与预警区**：`WF_wave`/`beam` 走 `drawOrientedBeamFX`；Boss 技能预警与持续地形伤害区（`telegraph_circle`、`telegraph_sector`、`hazard_fire`、`hazard_frost_fire`、`hazard_pillar`）按相位脉冲高亮边框，保证高危提示不被雾雪淹没。
- **近战与爆发动画**：`renderMeleeSwingAnim`（`swingLayer`）与 `renderBurstVfxAnim`（`fxLayer`，复合爆炸火焰/冲击环/水花/歌魂波纹）均采用 `add` 混合模式与缓存去重（`seenSlashIds` / `seenBurstIds`）。

---

## 五、战争迷雾（`FogPass`）与姿态缓冲缩放

由 [`fogPass.ts`](../client/src/game/renderer/fogPass.ts) 实现：

- **白底 Alpha 遮罩 + 动态 `tint`**：离屏 2D Canvas（`384~512px`）只绘制纯白色 Alpha 遮罩（包含圆形视野、狙击/射系扇形加成以及实时 2D 墙壁/柱体射线阴影体积），统一通过 `fogSprite.tint = fogTint` 与 `fogGfx.fill({ color: fogTint, alpha: 0.90 })` 着色。切换天气时**零重烘 `baseMaskCanvas`**。
- **外屏四分条带**：将 `fogSprite` 以外的区域切为上下左右 4 个互斥矩形，彻底避免 PixiJS Earcut 三角剖分孔洞伪影。
- **姿态切换平滑缓冲**：`ArenaRenderer` 维护 `smoothVisionM`、`smoothSectorBonusM`、`smoothSectorHalfDeg`（指数平滑 `1 - exp(-11.0 * dt)`，约 `0.25s` 收敛，误差 `< 0.015m` 自动吸附停止重烘；切图与 `prefers-reduced-motion` 下瞬时对齐），同步驱动 `FogPass`、`WeatherPass` 雾/雨衰减边界与调试圈。

---

## 六、天气系统工作记录（一期 ~ 三期）

服务端权威天气 `0..18` 定义于 [`state.go`](../server/internal/engine/state.go)，视野倍率由 [`judge_visibility.go`](../server/internal/engine/judge_visibility.go) 控制（`浓雾 0.62`、`起雾 0.78`、`暴雨/台风/雷雨/暴风雪 0.85`）。客户端渲染采用 **5 个预分配公共模板 + 数据配置表**（零默认全屏 WebGL `Filter`，零每帧对象分配）。

### 阶段 1：基础骨架、白雾分离与玩家开关（已完成）
- **改造**：`FogPass` 升级为白底 Alpha + 动态 `fogTint`；新增 [`weatherSettings.ts`](../client/src/game/weatherSettings.ts)（`off / simple / full` 三档 `localStorage` 持久化 + 自动响应 `prefers-reduced-motion`）。
- **UI**：[`SystemMenuModal.vue`](../client/src/components/SystemMenuModal.vue) 新增「天气与环境渲染」实时切换卡片。
- **核心效果**：`weatherProfiles.ts` 建立 `0..18` 全量参数表；`outerMist` 白/异色柔雾严格聚焦在玩家视野圈外黑区（中心极低泄漏 `0.02~0.04`）。

### 阶段 2：降水、边框阳光、边缘积云与闪电（已完成）
- **生成并羽化抠图 7 张 RGBA 透明 PNG 资产**（均位于 `client/public/assets/vfx/`，四角 Alpha 均为 `0`，注册于 [`assets.ts`](../client/src/game/assets.ts)）：
  - `weather_mist_puff.png`（`384×384`）、`weather_cloud_edge.png`（`512×256`）、`weather_sunbeam.png`（`512×512`）、`weather_lightning_arc.png`（`384×384`）、`weather_snowflake.png`（`64×64`）、`weather_rain_drop.png`（`32×128`）、`weather_orb_glow.png`（`64×64`）。
- **视野感知衰减**：`computeVisionWeatherFactor` 让雨丝、雪片、冰雹、辐射尘、光玉雨在视野外保持 `1.0×` 清晰度，进入玩家视野圈内（含扇形视野）平滑降至 `0.20~0.34×`。
- **视窗四边构图（2026-12-20 调优）**：
  - `edgeClouds`（多云/小雨/暴雨/台风/雷雨/下雪/龙卷风/暴风雪/冰雹/离子暴）沿四条边框漂移。
  - `sunbeams`（晴天/大晴）移至视窗四角/边缘（左上、右上、左侧、右下反光）并柔和降低透明度（`0.18` / `0.26`）。
  - `lightning`（暴雨/雷雨/离子暴）仅在 `完整` 档且非减少动态时沿四周低频双闪（`edgeGlowAlpha <= 0.14`，冷却 `>= 4.5s`）。
  - `aurora`（极光/臭氧洞）沿视窗顶部柔和波动。

### 阶段 3（首版开工）：室内外衰减系数与程序化环境音（已完成）
- **地图室内外暴露度 `getMapWeatherExposure(mapId)`**（[`weatherProfiles.ts`](../client/src/game/renderer/weatherProfiles.ts)、[`weatherPass.ts`](../client/src/game/renderer/weatherPass.ts)）：
  - **室内设施（`0.22`）**：地图 `5, 6, 11, 19, 27, 28, 30, 31, 32, 34` — 隐藏雨雪粒子、闪电、边云与阳光，仅保留弱化后的色温与极淡外围雾气。
  - **半室内学园/廊道（`0.72`）**：地图 `2, 14, 17, 21` — 适度降低降水、阳光与闪电强度。
  - **全室外（`1.00`）**：其余 21 张室外区域 — 完整渲染效果。
  - 跨图时 `currentExposure` 指数平滑过渡（`1 - exp(-3.5 * dt)`），`stepFogTint` 同步按暴露度混合暗色基底。
- **WebAudio 程序化雨风环境音**（[`audio.ts`](../client/src/game/audio.ts)）：
  - 零外部音频文件，首次用户交互后才惰性创建 2 秒粉红噪声循环缓冲 + `BiquadFilterNode` + `GainNode` 平滑淡入淡出。
  - 支持小雨（带通细雨）、暴雨/雷雨（低通闷雨）、台风/龙卷风/暴风雪（低频呼啸风声）、雪/雾/冰雹（柔和底风）、离子暴/辐射尘（细微电流风噪）。
  - 室内自动压低滤波截止频率与音量（闷声效应），并在 [`SystemMenuModal.vue`](../client/src/components/SystemMenuModal.vue) 新增独立开关 **`雨风环境音`**（持久化 `dts2d_weather_ambience`），联动静音、总音量与 `weatherQuality`。

### 阶段 3 后续待办（可选演进）
- **地面微涟漪与落雪积痕**：在 `sceneryGfx` 之上、`actorLayer` 之下补充少量池化雨滴涟漪（仅室外 `full` 档）。
- **远雷音频脉冲**：配合 `WeatherPass` 闪电触发回调，在 `audio.ts` 中播放低频远雷滚音。
- **瞬态屏幕事件通道（`ScreenFxEvent`）**：已在渲染管线 B4 阶段落地 [`screenFxPass.ts`](../client/src/game/renderer/screenFxPass.ts)（挂载于 `weatherPass.root` 之后、`itemSenseLayer` 与 `reticleLayer` 之前，支持 `flash`/`vignette`/`blind`/`meme_popup`/`scanline_glitch` 与 `prefers-reduced-motion` 守卫），后续按业务接入网络事件触发即可。

---

## 七、方案 B 模块化与 Prefab 化重构记录（B1 ~ B4，2026-12-20）

完整施工与设计规范见 [render_pipeline_prefab_migration_plan.md](./render_pipeline_prefab_migration_plan.md)。重构保持 Go 服务端与 WS/HTTP 协议 **0 改动**、`ArenaRenderer` 对 `GameArena.vue` **100% API 向后兼容**，并保留原有 26 层夹心关系与 90m 环形投影语义。

### 7.1 模块拆分清单（`client/src/game/`）

| 模块 | 行数 | 职责 |
|---|---:|---|
| [`renderer.ts`](../client/src/game/renderer.ts) | **419**（原 2,273） | Orchestrator / Facade：生命周期、环形相机、视野平滑缓冲、总装配、`getPerfStats()`、`pushScreenFx()` |
| [`renderer/layerSlots.ts`](../client/src/game/renderer/layerSlots.ts) | 197 | 统一创建并锁定 26 层 + Split-Layer 子槽 + `screenFxLayer` |
| [`renderer/objectPool.ts`](../client/src/game/renderer/objectPool.ts) | 313 | 零销毁 `ObjectPool<T>`、`SpritePool`、`TextPool`、`ScratchFrame`、`FrameTimeRing`、`collectScenePerfStats()` |
| [`renderer/prefabRegistry.ts`](../client/src/game/renderer/prefabRegistry.ts) | 317 | 声明式 `PrefabRegistry`（14 条默认预制体）与纹理键解析 |
| [`renderer/worldPrefabs.ts`](../client/src/game/renderer/worldPrefabs.ts) | 114 | 地面/广场/道路/墙体/柱体/树木/掩体表驱动配置表（承接 `#26` 35 图地标与可交互装置扩展） |
| [`renderer/staticWorldPass.ts`](../client/src/game/renderer/staticWorldPass.ts) | **438**（原 749） | 表驱动地形/障碍/灌木渲染，跨图 `SpritePool` 与 `TilingSprite` 对象池复用 |
| [`renderer/actorPass.ts`](../client/src/game/renderer/actorPass.ts) + [`actorAuraDraw.ts`](../client/src/game/renderer/actorAuraDraw.ts) | 387 + 148 | 4 层 Split-Layer 合批 + 离屏方形居中裁切（`cover`）圆形烘焙头像（**0 WebGL Stencil Mask**） |
| [`renderer/propDevicePass.ts`](../client/src/game/renderer/propDevicePass.ts) | 380 | 宝箱/尸体/感知地面物 Split-Layer 合批 + GPU `tint` 脏值守卫 |
| [`renderer/combatFxPass.ts`](../client/src/game/renderer/combatFxPass.ts) | 396 | 近战挥舞/爆炸 `SpritePool`（Prefabs 驱动）、原地 swap-remove 拖尾、战术烟雾 |
| [`renderer/projectilePass.ts`](../client/src/game/renderer/projectilePass.ts) + [`aimGuideDraw.ts`](../client/src/game/renderer/aimGuideDraw.ts) | 319 + 282 | 弹幕航位插值、地雷/陷阱、WP/WC 瞄准引导、光束与 Boss 预警 |
| [`renderer/floatSpeechPass.ts`](../client/src/game/renderer/floatSpeechPass.ts) | 332 | 轻量 ASCII `BitmapFont` 数值跳字 + 共享样式 `TextPool` 标签与气泡 |
| [`renderer/reticlePass.ts`](../client/src/game/renderer/reticlePass.ts) | 223 | 武器准星、狙击镜片与调试辅助圈 |
| [`renderer/screenFxPass.ts`](../client/src/game/renderer/screenFxPass.ts) | 174 | 屏幕空间干扰贴图管线（位于天气层之后、感知物与准星之前） |

### 7.2 重构前后验收对照

| 指标 | 重构前（基线） | 重构后（B4） | 说明 |
|---|---|---|---|
| `renderer.ts` 行数 | 2,273 | **419** | 移出项目 `>800` 行超体量文件名单（18 → 17） |
| `staticWorldPass.ts` 行数 | 749 | **438** | 硬编码 `switch` 全量表驱动化并跨图池化 |
| 角色头像 WebGL Stencil `Mask` | 1 / 角色（每帧重绘圆蒙版） | **0** | 单测 `B3_UNIT_CHECK_OK` 校验 `sp.mask === null`，且改为方形居中裁切（`cover`）消除横图拉伸 |
| 热路径特效 / 跳字 / 装置销毁 | 每次挥砍/爆炸/跳字/离屏均 `destroy()` | **零热路径销毁** | 单测 `B2`/`B3`/`B4` 验证跨波次爆炸、角色进出 AOI 与 5 图切换 `created` 收敛稳定 |
| 1080p 浏览器 Console / 视觉核验 | 0 PixiJS 错误 | 0 error / 0 warning | B1~B3 逐期强制刷新核验通过；B4 核验见收口记录 |
| `window.__dtsGetRenderStats()` 实时数值 | — | 已保留只读入口 | 因当前浏览器自动化权限策略拦截 `evaluate_script`，实时 FPS/P95/Heap GC 曲线留待用户在 DevTools Console 直接读取对比 |
