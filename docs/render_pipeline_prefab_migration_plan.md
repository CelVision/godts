# 战场渲染管线性能优化与 Prefab 化重构施工案（方案 B）

> **定位**：常磐大逃杀 2D（DTS-2D）PixiJS v8 渲染管线的渐进式性能优化与声明式 Prefab 化迁移说明书（方案 B）。  
> **前置参考**：[battlefield_rendering_architecture.md](./battlefield_rendering_architecture.md) · [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) · [standalone_client_and_3d_architecture_evaluation.md](./standalone_client_and_3d_architecture_evaluation.md)  
> **任务边界**：零服务端/协议改动，逐期可合入、可回滚、零停服，分 B1 → B4 四阶段交付（预估总工期 **9.5～12.5 工作日**）。

---

## 一、改造目标与架构红线

### 1.1 核心策略：方案 B 混合架构
保留 PixiJS v8 现有高性能 26 层夹心渲染管线（`StaticWorldPass` / `FogPass` / `WeatherPass`），**拒绝**在 JS/TS 内仿写破坏 WebGL 合批的 Unity 深层级 `GameObject + MonoBehaviour` 对象树。改采以下组合策略：

- **声明式 `PrefabRegistry`**：将爆发特效、近战挥舞、地图装置、弹幕外观、角色/Boss 光环、静态地标与屏幕干扰贴图抽象为数据驱动的 `PrefabDef` / `PrefabPartDef`，未来可与 `/dev` 可视化编辑器及 Unity `Prefab` / Godot `.tscn` 1:1 映射。
- **零销毁 `ObjectPool` / `SpritePool` / `TextPool`**：消灭战斗热路径中 `new` / `destroy` 与频繁 Canvas2D 文字光栅化引发的 GC 抖动。
- **Split-Layer 分层合批**：同一逻辑实体按渲染特性拆挂载至全局扁平图层（共享 `Graphics` → 扁平 `Sprite` → 共享 `HUD Graphics` → `Text/BitmapText`），消除逐角色 Stencil 蒙版并显著压低 Draw Call。
- **多 Pass 拆解**：按职责将单体 `renderer.ts` 拆解为内聚、可独立压测的多个 Render Pass。

### 1.2 零侵入边界与向后兼容
- **服务端零改动**：Go 30Hz 权威仿真引擎、`server/internal/protocol/` 与 WS/HTTP 接口 **0 改动**；客户端仍由 `WorldSnapshot` 驱动表现与插值。
- **`ArenaRenderer` 对外 API 100% 兼容**：全仓库唯一外部调用方为 [`client/src/components/GameArena.vue`](../client/src/components/GameArena.vue)。重构期间保持 [`client/src/game/renderer.ts`](../client/src/game/renderer.ts) 全部既有公开成员不变：
  - 字段：`showDebugRings`
  - 方法：`init`、`render`、`destroy`、`resize`、`setViewportBasePpm`、`zoomBy`、`resetZoom`、`getZoomPct`、`getAimYawFromScreen`、`getAimDistMetersFromScreen`、`setCursorFromScreen`、`setCursorReticleVisible`、`hitTestEnemyAtScreen`、`refreshCanvasRect`、`pushSpeechBubble`、`clearSpeechBubbles`
  - 仅增量扩展调试/能力接口：`getPerfStats(): RenderPerfStats` 与 `pushScreenFx(ev: ScreenFxEvent): void`。
- **命名导出保持不变**：`export { MAP_SIZE, wrapCoord, wrapDelta }` 原样保留。

### 1.3 代码治理目标（清偿体量债）
对照 [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md)（新文件 ≤ 500 行，硬上限 800 行）：

| 文件 | 现状行数 | 重构目标行数 | 说明 |
|---|---:|---:|---|
| `client/src/game/renderer.ts` | **2,273** | **≤ 450** | 退化为纯粹的 Orchestrator / Facade |
| `client/src/game/renderer/staticWorldPass.ts` | **749** | **≤ 500** | 表驱动地标/掩体 + 跨图 SpritePool |
| 新建 `client/src/game/renderer/*Pass.ts` 及底座 | 0 | 每个 **≤ 450** | 严格控制单文件职责与体量 |

---

## 二、实测渲染瓶颈诊断与量化 KPI 基线

### 2.1 五项实测瓶颈与改造对照

| 编号 | 瓶颈类别 | 代码位置（实测） | 根因分析 | 方案 B 改造手段 | 预期收益 |
|---|---|---|---|---|---|
| **P1** | **角色 Stencil 蒙版与每帧矢量重建** | `renderer.ts` `syncActors`（L1629–L1945） | 每个角色为独立 `Container(ring + portraitMask + portrait + hpBg + 2 Text)`；每帧 60Hz 执行 `portraitMask.clear().circle().fill()` 与 `ring`/`hpBg` 重建；`pSp.mask = node.portraitMask` 逐角色触发 WebGL Stencil 压栈/出栈，20～30 人同屏即产生 80～150+ Draw Calls。 | `assets.ts` 新增一次性离屏圆形头像烘焙缓存 `getOrLoadCircularPortrait`（`Math.round(64 * dpr)`，≤ `128×128`，彻底废除 `portraitMask`）；`ActorPass` 拆分为 4 个全局合批子槽：`actorGroundGfx` → `actorPortraitLayer` → `actorHudGfx` → `actorLabelLayer`。 | 密集交战场景 Draw Call **下降 60%～80%**，Stencil 操作 **归零** |
| **P2** | **战斗热路径 `new/destroy` 与文字光栅化 GC** | `renderer.ts` L1012/L1021/L1124/L1186/L1199、`syncCombatFloats`（L2129–L2168）、`syncSpeechBubbles`（L2182–L2254）、`destroyPooledRoot`（L335–L338） | 每次挥砍/爆炸新建并销毁 `Sprite`；每条伤害跳字新建 `Container + 2 Text + 2 TextStyle`，触发双 Canvas2D 光栅化与 GPU 纹理上传并在 ~1s 后销毁；宝箱/尸体/地面物/角色离屏即 `destroy({ children: true })`。 | 引入通用零销毁 `ObjectPool<T>` / `SpritePool` / `TextPool`；数值伤害跳字（`0-9+-!·MISS/CRIT`）切 PixiJS `BitmapFont`（零 Canvas 光栅化）；中文后缀标签与气泡走共享 `TextStyle` 的 `TextPool` + 脏值守卫。 | 团战高频命中/爆炸场景 **零 `Sprite/Text` 销毁**，纹理上传锐减 |
| **P3** | **每帧 10+ 次临时集合堆分配** | `renderer.ts` `render()`（L638/L921/L987/L992）、`syncActors`（L1622–L1623）、`syncMobilityFX`（L2017）、`syncChests/Corpses/ItemSense/CombatFloats` | 每帧反复 `new Set<number>()`、`new Map()`、`visibleActors` 数组、`lastScreenActors = []` 及 `keep: MobilityParticle[] = []`（60fps 下合计 600+ 次/秒临时分配）。 | 各 Pass 持有复用 `Scratch` 集合（每帧 `.clear()` / `.length = 0`）；`mobilityParticles` 改为原地 swap-remove。 | 热路径每帧 JS 临时容器分配 **趋近于 0** |
| **P4** | **宝箱/尸体/地面物每帧矢量重建与样式抖动** | `renderer.ts` `syncChests`（L1472–L1552）、`syncCorpses`（L1554–L1619）、`syncItemSense`（L2045–L2113） | 每实体独立 `Container(Graphics + Sprite + Text)`；60Hz `clear()` 重绘光环/阴影；`node.badge.style.fill = ...` 无脏检查写入触发 PixiJS `Text` 重绘。 | `PropDevicePass` 采用 Split-Layer（单一共享光环/阴影 `Graphics` + 扁平 `Sprite` 层 + 脏值守卫 `Text` 池）。 | 静态装置区合批提交，消除无效 `Text` 脏标记 |
| **P5** | **`StaticWorldPass` 硬编码 `switch` 与跨图非池化** | `staticWorldPass.ts`（749 行，`switch (sc.kind)`、`switch (ob.style)`、`removeChild`） | 地标与掩体视觉分支硬编码，难以承接 35 图差异化地标装置扩展；切图时直接移除 Sprite 未跨图复用。 | 抽出 `SceneryPrefabRegistry` 表驱动渲染规则 + `SpritePool` 跨图复用 + 90m 环形安全裁剪。 | 新增地标/掩体仅需配置注册表，切图零重复分配 |

### 2.2 量化验收 KPI 基线
在 **Phase B1** 接入 `getPerfStats()` 后，固定压测场景采样（**1080p，25+ 同屏 NPC/Boss 混战 + 高频连击/爆破 + 暴雨「完整」档**），于 B4 收口时输出前后对比：

| 指标 | 基线采集时机 | B4 验收目标 |
|---|---|---|
| 平均 FPS（桌面独显/核显） | B1 采样记录 | 稳定满帧 **60 FPS**（高刷屏 headroom 提升） |
| 帧耗时 P95 / P99（ms） | B1 采样记录 | P95 / P99 **较基线下降 ≥ 25%**，无明显尖刺 |
| 活跃 `Graphics` / Stencil `Mask` 数 | B1 采样记录 | Stencil `Mask` **= 0**；角色/装置层 Draw Call 估算 **下降 60%～80%** |
| 10 秒战斗 JS Heap GC 锯齿 | B1 Chrome DevTools Memory 记录 | 热路径临时对象分配显著收敛，Minor GC 频次 **下降 ≥ 50%** |
| `renderer.ts` / `staticWorldPass.ts` 行数 | 2,273 / 749 | **≤ 450** / **≤ 500**（新建 Pass 全部 ≤ 450） |

---

## 三、目标模块化架构与 26 层 Split-Layer 映射

### 3.1 目标文件清单与行数预算

| 文件路径（相对 `client/src/game/`） | 预算行数 | 职责定位 | 状态 |
|---|---:|---|---|
| `renderer.ts` | ≤ 450 | Orchestrator / Facade：`Application` 生命周期、DPR、环形相机、视野平滑缓冲、26 层总装配与 `getPerfStats()` | 重构 |
| `renderer/layerSlots.ts` | ~120 | `RenderLayerSlots` 统一创建与持有 26 层槽位及 Split-Layer 子槽，锁定层序契约 | 新建 |
| `renderer/objectPool.ts` | ~180 | 泛型 `ObjectPool<T>`、`SpritePool`、`TextPool`、`ScratchFrame`（零销毁复用与池容量上限） | 新建 |
| `renderer/prefabRegistry.ts` | ~280 | 声明式 `PrefabDef` / `PrefabPartDef` 注册表（覆盖 `burst`、`swing`、`prop`、`projectile`、`actorAura`、`scenery`、`screenFx`） | 新建 |
| `renderer/combatFxPass.ts` | ~350 | 挥砍动画、爆发动画（SpritePool）、移动拖尾（swap-remove）、战术烟雾 | 新建 |
| `renderer/projectilePass.ts` | ~380 | 弹幕插值与绘制、抛物线落点、地雷/陷阱、WP/WC 蓄力抛投引导、光束与 Boss 预警/危险区 | 新建 |
| `renderer/propDevicePass.ts` | ~320 | 宝箱、尸体、感知地面物（Split-Layer 共享 `Graphics` + 扁平 `Sprite` + 脏值守卫 `Text`） | 新建 |
| `renderer/floatSpeechPass.ts` | ~260 | `BitmapFont` 数值伤害跳字 + 中文标签与对话气泡 `TextPool` | 新建 |
| `renderer/actorPass.ts` | ~420 | 角色 2.4-tick 插值、`hitTestEnemyAtScreen`、圆形烘焙头像、4 层 Split-Layer 合批与 Boss/社团视觉槽位 | 新建 |
| `renderer/reticlePass.ts` | ~220 | 武器准星、狙击镜片与调试辅助圈 | 新建 |
| `renderer/screenFxPass.ts` | ~180 | 屏幕空间视觉干扰贴图管线（整蛊弹窗贴图、Boss 四面视线限制、闪光/噪点，`prefers-reduced-motion` 守卫） | 新建 |
| `renderer/staticWorldPass.ts` | ≤ 500 | 表驱动地形/掩体/灌木渲染 + 跨图 `SpritePool` | 重构 |
| `renderer/fogPass.ts` | 429 | 离屏 2D 射线视野遮罩（白底 Alpha + 动态 `fogTint`） | 保持复用 |
| `renderer/weatherPass.ts` | 687 | 预分配模板池天气系统（外雾、阳光、雨雪、边云、闪电、极光） | 保持复用 |
| `renderer/weatherProfiles.ts` | 328 | `0..18` 天气参数表、视野衰减与地图室内外暴露度 | 保持复用 |
| `renderer/vfxDraw.ts` | 523 | 无状态弹幕、光束、近战挥舞与爆发绘制辅助 | 保持复用 |
| `renderer/primitives.ts` / `math.ts` | 171 / 111 | 基础几何绘制与环形坐标数学工具 | 保持复用 |

> **跨引擎演进对齐**：`prefabRegistry.ts` 中的 `prefabId` 与部件描述（贴图键、锚点、混合模式、层级槽、缩放/淡出曲线）可直接作为未来 `/dev` 可视化编辑器数据源，以及转向 Unity `Prefab` / Godot `.tscn` 客户端时的 1:1 映射清单。

### 3.2 原有 26 层 ↔ Split-Layer 子槽精确对照表

层序严格由底至顶挂载于 `worldLayer`，**保证既有夹心关系 100% 不变**（灌木仍压在角色之上、`fogPass`/`weatherPass` 仍夹在战场与 `itemSenseLayer` 之间、新增 `screenFxLayer` 严格置于 `weatherPass` 之后与 `reticleLayer` 之前）：

| 原层号 | 原图层 | 新 `RenderLayerSlots` 槽位 | Split-Layer 子槽与合批说明 |
| :---: | :--- | :--- | :--- |
| 1 | `groundTiling` | `groundTiling` | `TilingSprite` 连续滚动地面 |
| 2 | `gridGfx` | `gridGfx` | 10m 战术网格 |
| 3–4 | `staticWorldPass.sceneryLayer` / `sceneryGfx` | `sceneryLayer` / `sceneryGfx` | 表驱动道路/地板/符文阵（`SpritePool`） |
| 5–6 | `staticWorldPass.obstacleGfx` / `propLayer` | `obstacleGfx` / `propLayer` | 静态障碍 + `propGroundGfx` / `propSpriteLayer` / `propLabelLayer`（宝箱合批） |
| 7 | `corpseLayer` | `corpseGroundGfx` / `corpseSpriteLayer` / `corpseLabelLayer` | 尸体阴影/光环、贴图、标签分层合批 |
| 8 | `mineGfx` | `mineGfx` | 已部署地雷与陷阱核心 |
| 9–10 | `telegraphLayer` / `telegraphGfx` | `telegraphLayer` / `telegraphGfx` | 落点圈贴图池、蓄力与抛投引导 |
| 11 | `mobilityGfx` | `mobilityGfx` | 反向冲刺/翻滚拖尾（swap-remove） |
| 12 | `actorLayer` | **`actorGroundGfx` → `actorPortraitLayer` → `actorHudGfx` → `actorLabelLayer`** | **核心优化**：废除逐角色 `Container` 与 `portraitMask`，4 层全局扁平合批 |
| 13 | `staticWorldPass.bushLayer` | `bushLayer` | 灌木丛遮挡（仍压在角色层之上） |
| 14 | `swingLayer` | `swingLayer` | 近战武器挥舞 `SpritePool` |
| 15 | `vfxGfx` | `vfxGfx` | 弹幕、光束与 Boss 危险区几何体 |
| 16 | `fxLayer` | `fxLayer` | 爆炸/冲击环/水花 `SpritePool`（`add` 混合合批） |
| 17 | `floatLayer` | `floatBitmapLayer` / `floatTagLayer` | `BitmapFont` 数值跳字 + 共享样式后缀标签 |
| 18 | `speechLayer` | `speechLayer` | 同图对话气泡 `TextPool`（最多 4 条） |
| 19 | `smokeGfx` | `smokeGfx` | 爆系战术烟雾弹 |
| 20–21 | `fogPass.fogSprite` / `fogGfx` | `fogSprite` / `fogGfx` | 战争迷雾离屏遮罩 + 外屏四分条带 |
| 22 | `fogPass.wallCapGfx` | `wallCapGfx` | 屋顶/墙体高亮轮廓 |
| 23 | `weatherPass.root` | `weatherRoot` | 天气渲染层（外雾/阳光/雨雪/云/闪电/极光） |
| **23.5** | *（新增预留）* | **`screenFxLayer`** | **屏幕空间视觉干扰层（整蛊贴图 / 四面限视 / 闪光，受减少动态开关保护）** |
| 24 | `itemSenseLayer` | `itemGroundGfx` / `itemSpriteLayer` / `itemLabelLayer` | 感知地面物分层合批（始终锐利浮于迷雾与天气之上） |
| 25 | `ringGfx` | `ringGfx` | 调试辅助圈 |
| 26 | `reticleGfx` / `reticleLayer` | `reticleGfx` / `reticleLayer` | 准星与狙击镜片 |

### 3.3 核心 TypeScript 接口设计草图

```ts
// client/src/game/renderer/layerSlots.ts
export interface RenderLayerSlots {
  worldLayer: Container;
  sceneryLayer: Container;
  sceneryGfx: Graphics;
  obstacleGfx: Graphics;
  propGroundGfx: Graphics;
  propSpriteLayer: Container;
  propLabelLayer: Container;
  corpseGroundGfx: Graphics;
  corpseSpriteLayer: Container;
  corpseLabelLayer: Container;
  mineGfx: Graphics;
  telegraphLayer: Container;
  telegraphGfx: Graphics;
  mobilityGfx: Graphics;
  actorGroundGfx: Graphics;
  actorPortraitLayer: Container;
  actorHudGfx: Graphics;
  actorLabelLayer: Container;
  bushLayer: Container;
  swingLayer: Container;
  vfxGfx: Graphics;
  fxLayer: Container;
  floatBitmapLayer: Container;
  floatTagLayer: Container;
  speechLayer: Container;
  smokeGfx: Graphics;
  weatherRoot: Container;
  screenFxLayer: Container;
  itemGroundGfx: Graphics;
  itemSpriteLayer: Container;
  itemLabelLayer: Container;
  ringGfx: Graphics;
  reticleGfx: Graphics;
  reticleLayer: Container;
}

// 传递至各 Pass 的每帧只读上下文（复用同一实例，零每帧分配）
export interface RenderFrameContext {
  snap: WorldSnapshot;
  renderSelf: ActorView;
  selfX: number;
  selfY: number;
  sw: number;
  sh: number;
  ppm: number;
  dpr: number;
  dtSec: number;
  nowMs: number;
  nowSec: number;
  interpTick: number;
  biomeId: BiomeId;
  showDebugRings: boolean;
  reducedMotion: boolean;
  toScreenX: (wx: number) => number;
  toScreenY: (wy: number) => number;
}

// client/src/game/renderer/prefabRegistry.ts
export type PrefabLayerSlot =
  | 'scenery'
  | 'prop'
  | 'telegraph'
  | 'actorGround'
  | 'actorHud'
  | 'swing'
  | 'fx'
  | 'screenFx';

export interface PrefabPartDef {
  layer: PrefabLayerSlot;
  textureKey: string;
  anchorX?: number;
  anchorY?: number;
  scale?: number;
  tint?: number;
  alpha?: number;
  blendMode?: 'normal' | 'add' | 'multiply';
  rotationOffset?: number;
}

export interface PrefabDef {
  id: string;
  category: 'burst' | 'swing' | 'prop' | 'projectile' | 'actorAura' | 'scenery' | 'screenFx';
  durationMs?: number;
  parts: readonly PrefabPartDef[];
}

export interface RenderPerfStats {
  frameMs: number;
  poolStats: Record<string, { active: number; pooled: number; created: number }>;
  activeGraphicsCount: number;
  activeSpriteCount: number;
  activeTextCount: number;
  activeMaskCount: number;
  mobilityParticles: number;
}
```

---

## 四、四阶段渐进施工与迁移路线（B1 → B4）

每个阶段均**独立可合入、独立跑通验证门禁、可随时暂停或回滚**，总工期约 **9.5～12.5 工作日**。

| 阶段 | 工期估算 | 核心交付 | 依赖前提 |
|---|---:|---|---|
| **Phase B1 · 底座与探针** | 1.5～2 天 | `layerSlots.ts`、`objectPool.ts`、`prefabRegistry.ts`、圆形头像烘焙、`getPerfStats()` 与基线采样 | 无 |
| **Phase B2 · 战斗热路径零 GC** | 2.5～3 天 | `combatFxPass.ts`、`projectilePass.ts`、`floatSpeechPass.ts` + `BitmapFont` 跳字 | B1 |
| **Phase B3 · 角色与装置 Split-Layer 合批** | 3～4 天 | `actorPass.ts`、`propDevicePass.ts`、`reticlePass.ts`，彻底去除 `portraitMask` | B1（可与 B2 串行） |
| **Phase B4 · 静态地形表驱动与收口** | 2.5～3.5 天 | `staticWorldPass.ts` ≤ 500 行 + 跨图 `SpritePool`、`screenFxPass.ts`、文档与压测报告 | B2 + B3 |

### Phase B1：底座建设与基线采样（1.5～2 天）
- **改动文件**：
  - 新建 `client/src/game/renderer/layerSlots.ts`
  - 新建 `client/src/game/renderer/objectPool.ts`
  - 新建 `client/src/game/renderer/prefabRegistry.ts`
  - 修改 `client/src/game/assets.ts`（新增 `circularPortraits` 缓存与 `getOrLoadCircularPortrait` 一次性离屏圆切烘焙）
  - 修改 `client/src/game/renderer.ts`（接入 `RenderLayerSlots` 初始化与 `getPerfStats()` 探针，**暂不变更绘制逻辑**）
- **验收标准**：
  - 既有画面与 26 层前后遮挡 100% 一致；
  - `objectPool.ts` 通过单测/自检（`acquire` 脏状态归零、`release` 回池、`clear` 销毁、软上限生效）；
  - 记录固定 1080p 压测场的 **重构前基线 KPI**（FPS、P95/P99、Mask 数、Heap GC）。

### Phase B2：战斗热路径零 GC 拆解（2.5～3 天）
- **改动文件**：
  - 新建 `client/src/game/renderer/combatFxPass.ts`（接管 `slashAnims`、`burstAnims`、`mobilityParticles` swap-remove、`smokeGfx`）
  - 新建 `client/src/game/renderer/projectilePass.ts`（接管 `projInterp`、抛物线落点、地雷/陷阱、WP/WC 蓄力抛投引导、光束与 Boss 预警/危险区）
  - 新建 `client/src/game/renderer/floatSpeechPass.ts`（接管 `syncCombatFloats` + `BitmapFont` 数值跳字、`syncSpeechBubbles` + `TextPool`）
  - 修改 `client/src/game/renderer.ts`（移除上述实现，瘦身约 **950 行**）
- **验收标准**：
  - 连续触发高频近战连击、爆炸、抛物线手雷、Boss 预警光束与 20+ 条跳字时，`poolStats` 显示 `created` 收敛稳定、`active` 与 `pooled` 正常循环、无内存泄漏；
  - 伤害数值清晰锐利无模糊，中文状态后缀（暴击/破甲/反伤/治疗）与对话气泡位置/淡出与重构前一致。

### Phase B3：角色、装置与准星 Split-Layer 合批重构（3～4 天）
- **改动文件**：
  - 新建 `client/src/game/renderer/actorPass.ts`（接管 `syncActors`、2.4-tick 插值、`hitTestEnemyAtScreen`、圆形烘焙头像、4 层 Split-Layer 合批、Boss/社团/过热结界/三抽光环视觉槽位）
  - 新建 `client/src/game/renderer/propDevicePass.ts`（接管 `syncChests`、`syncCorpses`、`syncItemSense` 的 Split-Layer 合批与脏值守卫 `Text`）
  - 新建 `client/src/game/renderer/reticlePass.ts`（接管 `drawReticle`、狙击镜片与 `ringGfx` 调试辅助圈）
  - 修改 `client/src/game/renderer.ts`（降至 **≤ 450 行**，仅保留 Orchestrator 职责）
- **验收标准**：
  - `getPerfStats().activeMaskCount === 0`；
  - 角色潜行、无敌、虚化、敌方显形残影、队友标签、Boss 环绕双星/五水晶、武器准星扩散与狙击镜片表现与重构前无视觉回归；
  - `renderer.ts` 总行数 **≤ 450 行**；鼠标悬停点选敌人（`hitTestEnemyAtScreen`）准确无偏移。

### Phase B4：静态地形表驱动、`ScreenFxPass` 与压测收口（2.5～3.5 天）
- **改动文件**：
  - 重构 `client/src/game/renderer/staticWorldPass.ts`（将 `switch (sc.kind)` / `switch (ob.style)` 收口到 `prefabRegistry.ts` 的 `scenery`/`prop` 注册表，切图改为归还 `SpritePool` 跨图复用，文件降至 **≤ 500 行**）
  - 新建 `client/src/game/renderer/screenFxPass.ts`（挂载于 `weatherPass` 之后、`itemSenseLayer` 与 `reticleLayer` 之前；提供 `pushScreenFx` 能力，兼容「我太酷啦」整蛊贴图、Boss 四面视线限制与 `prefers-reduced-motion` 守卫）
  - 更新 `docs/battlefield_rendering_architecture.md`（同步最新模块化管线与 **B1 vs B4 实测性能对比表**）
- **验收标准**：
  - `staticWorldPass.ts` ≤ 500 行，跨 5+ 张不同群系地图切换无残留贴图且零额外节点泄漏；
  - `ScreenFxPass` 通过调试/演示触发验收且不遮挡鼠标准星；
  - 输出重构前后量化 KPI 对比报告并勾选关联 Epic / 子 Issue。

---

## 五、关键技术陷阱与防回退核对清单

1. **90m 环形卷绕边界（`MAP_SIZE = 90`）**：禁止把静态 `Graphics` 或实体位置按普通平面世界坐标缓存平移而忽略跨 `0/90` 边界折返；所有世界坐标投影必须统一走 `RenderFrameContext.toScreenX/toScreenY` + `wrapDelta`。
2. **圆形头像烘焙显存与模糊防护**：
   - 按 `Math.round(64 * dpr)` 烘焙离屏圆形 `Canvas`（封顶 `128×128`），与原图 `reg.portraits` 分开存储于 `reg.circularPortraits`；
   - `destroy()` 时必须显式释放自建烘焙纹理防显存泄漏；
   - 兼容 `.gif` 头像首帧绘制；图片异步加载期间渲染占位圆底色，避免透明闪烁。
3. **Split-Layer 角色透明度一致性**：潜行（`0.45`）、无敌（`0.38`）、虚化（`0.35 / 0.52`）及敌方显形残影（`0.16..0.62`）拆层后不能只改 `Sprite.alpha`，必须同步乘算到 `actorGroundGfx` 笔触、`actorPortraitLayer` 头像、`actorHudGfx` 血条与 `actorLabelLayer` 文本。
4. **对象池脏状态归零规范**：`acquire()` 必须重置 `alpha`、`tint`、`rotation`、`scale`、`anchor`、`blendMode`、`visible`；`release()` 仅隐藏（`visible = false`）并移出活跃列表，严禁在热路径 `destroy()`；每个池配置软上限防止异常场景无限制膨胀。
5. **`BitmapFont` 字符集策略**：仅为数字与 ASCII 战斗符号（`0-9 + - ! ? . · / x % MISS CRIT BLOCK HEAL`）安装轻量 `BitmapFont`，避免打包数 MB 中文位图字体；中文名牌、物品名与短状态标签维持共享 `TextStyle` + `TextPool` + 字符串相等脏检查。
6. **每阶段统一验证门禁**：
   - 代码门禁：`powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1` 全绿（UTF-8 无 BOM、`vue-tsc --noEmit`、`vite build`、`eslint`、Go 全量测试）；
   - 实机视觉门禁：覆盖切图、滚轮缩放、潜行/虚化、战术烟雾、迷雾边缘、暴雨完整档、Boss 多段预警、高频连击/爆炸跳字与悬停选中敌人。
