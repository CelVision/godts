# 地图四级嵌套 Prefab、实体对象化与资产治理规范

> **定位**：常磐大逃杀 2D（DTS-2D）地图重构、**四级嵌套 Prefab（L1 原子件 → L2 房屋单元 → L3 建筑整体 → L4 地图）**、地砖/对象语义区域属性、三级开发者专用工坊及未来跨引擎（Unity / Godot）迁移的长期权威规范。  
> **前置文档**：[DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) · [map_42_design_and_art_manifest.md](./map_42_design_and_art_manifest.md) · [map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) · [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) · [map_logic_refactor_worklog.md](./map_logic_refactor_worklog.md)  
> **状态**：`已定稿 · S1 施工基线`

---

## 一、四级嵌套 Prefab 体系与 5 条组装规则

所有封闭建筑与地图结构一律遵循**从小到大四级组装**，禁止把墙壁直接铺进地图尝试一步到位：

| 级别 | 名称 | 组成 | 负责什么 | 权威目录 |
|---|---|---|---|---|
| **L1 原子件** | Atom | 地砖、墙段（直段/转角/T 字/端头）、门、窗、容器、家具、灯、树、掩体 | 一张贴图（或多态图）+ 碰撞 + 光照属性 + 真实米制尺寸；只描述“一个东西本身” | `server/data/prefabs/atoms/` |
| **L2 房屋单元** | Room | 单个房间 / 小屋单元：地板 + 墙段 + 门 + 家具/容器挂点 | 室内区域、墙体闭合、门洞槽、容器用途挂点（`lootRole`）、单间掀顶暗房 | `server/data/prefabs/rooms/` |
| **L3 建筑整体** | Building | 多个 L2 房屋单元 + 连廊 + 外立面 + 入口 + 整栋屋顶组（+ 可选整栋外观贴图） | 整栋楼外轮廓、房间互通、入口可达、楼级室内属性与整栋屋顶淡出 | `server/data/prefabs/buildings/` |
| **L4 地图** | Map | 纯净 L0 底模 + 若干 L3 建筑 + 室外类 L1 散件 + 语义区域 + 掉落池 | 全图布局、刷新规则、语义区域与掉落池绑定 | `server/data/map_templates/` |

### 5 条硬性组装规则
1. **不许跳级装墙**：构成封闭空间的墙段只能放在 **L2 房屋单元**内；**L4 地图**只能直接放置室外类 L1 散件（树、矮墙、礁石、栅栏、海堤等）。即使只有一间屋的小棚子，也必须封装为“含 1 个 L2 单元的 L3 建筑”再放进 L4，确保所有建筑走同一条管线。
2. **局部坐标 + 引用式嵌套**：每一级仅使用自身局部坐标系，上一级只记录下一级的 ID 与 `(x, y, rotDeg)`，**禁止复制内容**。修改任意 L1 原子件或 L2 房屋单元，所有引用处自动同步更新。**L2 / L3 旋转限定为 `90°` 倍数**以保证地砖对齐与像素清晰；自由旋转仅开放给 L1 小物件。
3. **启动一次性展开与路径式 ID**：服务端加载时将 L4 逐级展开为既有运行时 `MapZone`（碰撞、视线、门禁、容器缓存无需推翻重写）。展开后的实体 ID 采用层级路径拼接（如 `bld_nw/room_locker/wall_n_02`），审计报错可直接定位到哪栋楼、哪个房间、哪段墙。
4. **建筑管“放在哪”，地图管“装什么”**：L2 中的容器挂点仅声明用途标签（例如 `lootRole: "military_locker"`），具体掉落池与固定物品由 **L4 地图**按标签或挂点路径绑定。同一栋建筑可无痛复用到不同地图且掉落各自独立。
5. **逐级独立验收**：L1 / L2 / L3 必须各自在工坊内独立渲染“贴图 + 碰撞 + 门洞/室内区”叠加图并校验达标后，方允许被上一级引用；L4 继续走全照亮巡检接口。

---

## 二、六项长期开发与美术铁律

35 张主地图的静态障碍已接入[贴图碰撞烘焙与逐像素验收](../server/cmd/bake-colliders/README.md)。更换贴图、尺寸或摆放后，请重新生成并核对 `prefabs/colliders/<templateId>.json`。未通过形状验收的部件保留原判定。动态门与容器各自处理，M32 酸池按透明内孔单独取样。

### 铁律 1：唯一真相源（Single Source of Truth）
- **永久废除**“离线 Python 脚本定义布局坐标、服务端 `map_templates/*.json` 另写一套、前端再旁路读一份 `scene_layouts/*.json`”的多轨制。
- 地图唯一权威源是 `server/data/prefabs/{atoms,rooms,buildings}/` + `server/data/map_templates/*.json`。
- 所有验收截图统一由服务端引擎自身的全照亮巡检接口（`/api/dev/inspect/map/{templateId}`）产出，做到 **“所见即所玩、工坊改完即所见”**。

### 铁律 2：底模纯净（Zero-Baked-Structure）
- L0 地表层（`mXX_ground_base.png` 或无缝基础地砖）**只允许自然地形、路面与水体 `alpha = 0` 透明镂空洞**。
- **严禁**将任何墙壁、房间轮廓、门窗、屋顶、树冠、家具或容器烘死进 L0 底模。
- 凡已混入烘焙墙体或树木的底模（如第一类 7 张地图 `m21`/`m05`/`m11`/`m19`/`m02`/`m17`/`m20`），直接花 \$0.01 重抽纯净底模，**禁止**靠打补丁贴图或手写 `baked_wall` 近似框妥协。

### 铁律 3：低成本（\$0.01/张）生图红利与「先组装、后生壳」流程
- **整块建筑外观贴图降级为可选的 L3 `buildingSkin`**：不再把整块 AI 房间壳当作物理权威源。需要高完成度手绘整体感时，严格执行 3 步闭环：
  1. 先用 **L1 原子件**拼装出结构精确的 **L2 / L3 建筑**；
  2. 将 L3 拼装预览图作为**参考图**调用 API 生成整栋外观贴图（约 \$0.01/张，抽 **3~4 版择优**）；
  3. 验收时将生成贴图的墙体像素与 L2/L3 展开后的碰撞区域叠图对比**重合度（IoU）**，达标才能入库 `building_skins/`。
- **无 `buildingSkin` 亦可直接游玩**：未绑定 L3 外观贴图时，引擎直接渲染 L1 原子件拼装结果，视觉与物理天然 100% 一致。
- **多态锁轮廓与自然物多变体**：门（`closed/open`）、容器（`dormant/active`、`locked/unlocked`）、可破坏掩体（`intact/broken`）全部以基准图局部重绘并过轮廓 IoU 门禁；每张含树林/灌木/残骸的地图标配至少 **3~4 款独立变体 PNG**。

### 铁律 4：全场景实体对象化与引擎无关红线
- 每个 L1 原子件及派生实例必须将四类属性原子绑定在一起：`visual`（贴图/多态/图层/真实米制尺寸/动画标记）、`physics`（形状/高度层/`blocksMove`/`blocksBullets`/`blocksBlast`）、`lighting`（`blocksVision`/`castsShadow`/`lightEmitter`/`roofMode`）、`zones`（语义区域标签）。
- **严禁**在前端渲染器中按 `templateId` 硬编码坐标、叠加地板或动态特效（如风机旋翼、星辰闪烁、能量管线等一律收口为实体声明式字段）。
- **跨引擎 1:1 映射保证**：

| 四级 Prefab 概念 | 当前 Go + PixiJS 2D | Unity 迁移映射 | Godot 迁移映射 |
|---|---|---|---|
| L1 原子件 (`atoms/`) | `prefabs/atoms/*.json` + 纹理 | 基础 `.prefab` | 基础 `.tscn` |
| L2 房屋单元 (`rooms/`) | `prefabs/rooms/*.json` | 嵌套房型 `.prefab` | 嵌套房间 `.tscn` |
| L3 建筑整体 (`buildings/`) | `prefabs/buildings/*.json` + 可选 `buildingSkin` | 嵌套建筑 `.prefab` | 嵌套建筑 `.tscn` |
| L4 地图 (`map_templates/`) | 展开为运行时 `MapZone` | Scene 根资产 | 主 Scene |
| 碰撞段（含 `45°` 斜墙） | `MapZone` 物理/弹道缓存 | `PolygonCollider2D` / `BoxCollider2D` | `StaticBody2D` + `CollisionPolygon2D` |
| `lighting.castsShadow` | `fogPass.ts` 动态墙影 | `ShadowCaster2D` | `LightOccluder2D` |
| `doorSlots[]` / `containerSlots[]` | 门禁 / 容器实例化挂点 | 子 `Transform` Anchor | `Marker2D` |
| `interiorZone` / `ZoneRegion` | 纯函数 `judge_zones.go` | Trigger `Collider2D` + Tag | `Area2D` + Metadata |

### 铁律 5：严格资产目录、分级物理标尺与注册门禁
- **资产目录对齐四级**（迁移完成后 `client/public/assets/` 严格按以下平级目录收口）：
  - `terrains/`：L0 纯净地表底模、自然地形无缝砖与水体滚动砖
  - `tiles/`：L1 室内地板砖、路面砖与地台嵌饰
  - `walls/`：L1 模块化墙段（直段/转角/T 字/端头）
  - `props/`：L1 室外散件、家具、树冠、灌木与地表装饰
  - `containers/`：L1 可交互容器及其双态/多态 PNG
  - `devices/`：L1 门禁、贩卖机、终端、陷阱、炮台与机关
  - `building_skins/`：**仅放 L3 可选整栋外观贴图与配套屋顶贴图**
  - `vfx/`、`items/`、`ui/`：跨地图通用非场景资产
- **分级物理比例标尺**：
  - **L1 ~ L3** 强制统一 **`32 px / m`** 物理密度（高清可选 `64 px / m` 二倍清晰档）；入库透明 PNG 必须裁紧无效透明外框（四边留白 `<= 4px`，严禁脏像素贴边），并显式声明 `(worldW, worldH)`，运行时严禁不等比随意拉伸；
  - **L0 底模单独规定**（无缝平铺地砖或 `90m` 整图 `1024px` ≈ `11.4 px/m`），不与 L1~L3 一刀切冲突。
- **自动注册门禁（规划纳入 `scripts/verify.ps1`）**：
  - Catalog 引用的每一张地图 PNG 必须真实存在于磁盘；
  - 各资产目录下的每一张地图 PNG 必须在权威 Catalog 中登记（零孤儿资产 / 零僵尸旧图）。

### 铁律 6：全照亮巡检验收门禁（Inspect Gate）
- 任何新建、重绘或迁移的 L4 地图在封板合并前，必须通过管理端 `GET /api/dev/inspect/map/{templateId}` 产出全照亮 `clean + overlay` 双图（`900×900` 线性无迷雾）：
  - 服务端纯函数审计 `JudgeZoneInspectAudit` 必须 **`0 error`**；
  - 人工对照 `overlay` 图核实红色墙体碰撞框、青色门禁槽、金色容器框、紫色设备菱形与贴图轮廓严丝合缝。

---

## 三、四级 Schema v2 数据契约与校验规则

### 1. L1 原子件：`server/data/prefabs/atoms/<atomId>.json`
```json
{
  "atomId": "wall.m21.concrete_straight_4m",
  "category": "wall",
  "worldW": 4.0,
  "worldH": 1.2,
  "visual": { "asset": "/assets/walls/wall_m21_concrete_4m.png", "layer": "L2", "pxPerM": 32 },
  "physics": { "shape": "rect", "heightClass": "high", "blocksMove": true, "blocksBullets": true, "blocksBlast": true },
  "lighting": { "blocksVision": true, "castsShadow": true, "opacity": 1.0 },
  "zones": ["no_loot_spawn", "no_trap_spawn"]
}
```
- **校验规则**：必填 `atomId`/`category`/`worldW > 0`/`worldH > 0`；贴图路径存在且尺寸比例与 `(worldW, worldH)` 一致；碰撞形状合法。

### 2. L2 房屋单元：`server/data/prefabs/rooms/<roomId>.json`
```json
{
  "roomId": "room.m21.locker_4x3",
  "name": "更衣室单元",
  "gridW": 12.0,
  "gridH": 10.0,
  "floorTileId": "tile.m21.hangar_steel_deck",
  "parts": [
    { "id": "wall_n_01", "atomId": "wall.m21.concrete_straight_4m", "x": 2.0, "y": 0.6, "rotDeg": 0 },
    { "id": "door_s_01", "atomId": "device.m21.iron_door", "x": 6.0, "y": 9.4, "rotDeg": 0 }
  ],
  "containerSlots": [
    { "id": "slot_locker_w", "x": 2.2, "y": 2.8, "rotDeg": 0, "lootRole": "military_locker" }
  ],
  "interiorZone": {
    "shape": "polygon",
    "points": [[1.2, 1.2], [10.8, 1.2], [10.8, 8.8], [1.2, 8.8]],
    "tags": ["indoor_shelter", "full_lit_interior"]
  },
  "roof": { "mode": "none", "asset": "" }
}
```
- **校验规则**：
  - 所有 `parts[]` 仅引用 **L1**（禁引用 L2/L3/L4）；
  - 墙体闭合度校验（无意外缺口漏风）；
  - **门洞最小净宽自动推算校验**：`门洞净宽 >= 角色碰撞直径 × 2 + 余量`（按引擎实际 `ActorRadius` 常数动态计算，避免硬拍经验值）；
  - 容器挂点不嵌墙、不堵死门洞通道。

### 3. L3 建筑整体：`server/data/prefabs/buildings/<buildingId>.json`
```json
{
  "buildingId": "bld.m21.nw_armory",
  "name": "圣Gradius西北军械楼",
  "worldW": 20.0,
  "worldH": 14.0,
  "rooms": [
    { "id": "room_locker", "roomId": "room.m21.locker_4x3", "x": 0.0, "y": 0.0, "rotDeg": 0 },
    { "id": "room_bay", "roomId": "room.m21.armory_bay", "x": 12.0, "y": 0.0, "rotDeg": 0 }
  ],
  "extras": [],
  "roofGroup": { "mode": "none", "asset": "" },
  "buildingSkin": {
    "enabled": false,
    "asset": "/assets/building_skins/bld_m21_nw_armory.png",
    "iouScore": 0.0
  }
}
```
- **校验规则**：
  - `rooms[]` 仅引用 **L2**（旋转仅限 `0/90/180/270`），`extras[]` 仅限少量 L1 连接件/外立面/门廊；
  - **房间互通与入口可达性校验**：从建筑主入口出发可步行到达所有 L2 房间室内区；
  - 若启用 `buildingSkin.enabled: true`，必须通过贴图墙体像素与 L2 展开碰撞区的 **IoU 重合度门禁**。

### 4. L4 地图模板：`server/data/map_templates/<templateId>.json`
```json
{
  "schemaVersion": 2,
  "templateId": "m21_st_gradius",
  "baseFloor": { "asset": "/assets/terrains/m21_ground_base.png", "tileMeters": 90, "isFullMap": true },
  "buildings": [
    { "id": "bld_nw", "buildingId": "bld.m21.nw_armory", "x": 8.0, "y": 6.0, "rotDeg": 0 }
  ],
  "outdoorEntities": [
    { "id": "turret_01", "atomId": "device.m21.defense_turret", "x": 30.2, "y": 27.5, "rotDeg": 0, "tags": ["no_loot_spawn"] }
  ],
  "zoneRegions": [
    { "id": "tp_center", "shape": "circle", "cx": 45, "cy": 45, "r": 10, "tags": ["player_tp_safe", "no_trap_spawn"] }
  ],
  "lootRoleBindings": {
    "military_locker": "pool_m21_weapons"
  }
}
```
- **校验规则**：
  - **禁止在 `outdoorEntities[]` 中放置封闭建筑墙体**（仅限室外散件）；
  - 全局 **DAG 循环引用检测**（确保 `L4 → L3 → L2 → L1` 无环）；
  - 执行现有全图 `JudgeZoneInspectAudit`（越界、水中刷物/容器、墙内嵌箱/设备、缺失预制体）。

### 5. 语义区域属性与层级继承（`judge_zones.go`）
以下 10 项标准标签可挂载在 **L1 地砖/物件、L2 `interiorZone`、L3 外轮廓及 L4 `zoneRegions[]`**，统一由无锁纯函数模块 `server/internal/engine/judge_zones.go` 判定，并**随层级向下自动继承**：
- L2 房屋单元的 `indoor_shelter` / `full_lit_interior` / `dark_room_roof` 随该单元落到 L4 的世界坐标与旋转自动生效；
- **掀顶区分两级**：L2 单间 `roof` 仅在玩家踏入该单间时透明（适配 `m05` 暗房）；L3 `roofGroup` 在玩家进入整栋建筑任一房间时整栋屋顶平滑淡出。

| 标签 ID | 中文名 | 典型挂载处 | 引擎消费点 |
|---|---|---|---|
| `player_tp_safe` | 玩家传送安全区 | 中央广场、安全出生厅 | 开局出生与随机传送选点（严禁卡墙/落水/贴脸陷阱/禁刷兜底箱） |
| `no_player_tp` | 禁玩家传送/出生区 | SCP 锁闭收容舱、水域、四角死区 | 强制阻止玩家出生、传送与禁区紧急撤离落入（高于 `player_tp_safe`） |
| `npc_forbidden` | NPC 禁区 | 深水区、出生安全区、死角装饰区 | NPC 刷新与寻路/漫游排除 |
| `no_loot_spawn` | 禁刷物品区 | 水域、悬崖、道路中线、装饰垫 | `spawns.go` 地面刷物与溢出容器排除 |
| `no_trap_spawn` | 禁刷陷阱区 | 出生安全区、门洞通道、水域 | 地雷与天然陷阱刷新排除 |
| `indoor_shelter` | 室内遮蔽区 | L2 `interiorZone` / 室内地砖 | 动态天气暴露度与雨雪遮挡（取代整图一刀切 `isIndoor`） |
| `full_lit_interior` | 全照明室内 | 全亮科技大厅 / 特定明亮房间 | 渲染层 `fogPass` 室内照明策略（免烘假光晕） |
| `dark_room_roof` | 掀顶暗房 | L2 单间暗房（如 `m05`） | 玩家进入该单间时平滑淡出单间顶棚 |
| `water_deep` | 深水阻挡区 | `m07` 圆池、`m32` 酸池、深海 | 不可涉水阻挡 + 禁刷物/容器/陷阱/NPC/传送 |
| `water_wadeable` | 可涉水区 | 浅海、溪流、浅滩 | 涉水移速 `×0.60` / 视野 `×0.68` + 波纹 + 禁刷 |

### 6. 容器溢出原则（P2）
- 短期仅加底线约束：严禁在 `no_loot_spawn` 或 `player_tp_safe` 区域生成兜底 `chest_supply`。
- 溢出优先微幅上调当前地图已摆放真实容器的容量上限；`#41` 35 图 `lootPools[]` 迁入与精调留至 **P2**。

---

## 四、管理后台与三级专用工坊规格

依托隔离管理端（默认 `http://127.0.0.1:9090`，与玩家端 `:8080` 彻底隔离），将开发者地图工坊升级为**三个专职编辑器**：

1. **L1 原子件登记器（`DevAtomEditor.vue`）**
   - 上传/选择 PNG、按 `32 px/m` 标尺校验透明裁边与真实 `(worldW, worldH)`；
   - 可视化描绘碰撞框（`rect`/`circle`/`polygon`）、设置 `heightClass` / `blocksVision` / `castsShadow` / `lightEmitter` 与默认语义标签；
   - 写入 `server/data/prefabs/atoms/<atomId>.json`。
2. **L2/L3 房屋与建筑组装器（`DevBuildingEditor.vue`）**
   - **L2 模式**：在网格上拖放 L1 墙段、地板、门、家具与 `lootRole` 容器挂点，实时显示墙体闭合校验、门洞净宽（`>= 角色碰撞直径 × 2 + 余量`）与室内足迹；
   - **L3 模式**：在网格上拼装多个 L2 房屋单元（`90°` 旋转吸附）与连廊，实时验证房间互通与入口可达；
   - 支持导出 L3 拼装预览图供 API 生成可选 `buildingSkin`，并内置 **墙体像素 × 碰撞区 IoU 叠图验收**。
3. **L4 地图装配器（升级 `DevMapEditor.vue`）**
   - 复用 `DevMapInspect.vue` 的全照亮 `900×900` PixiJS 画布与图层开关；
   - 仅开放放置 **L3 建筑** 与 **室外 L1 散件**（拖拽/旋转时贴图、碰撞、光影与继承的室内区域同步联动）；
   - 绘制 `rect`/`circle`/`polygon` 语义区域 `zoneRegions[]` 并勾选 9 项标签，绑定 `lootRoleBindings`；
   - 实时展示自动审计异常并支持一键 **「保存热重载 + 生成巡检双图」**。

---

## 五、分阶段施工路线（S1 → S2 → S3 → P2）

| 阶段 | 目标 | 核心交付 |
|---|---|---|
| **S1 · 四级底座与三级工坊** | 落地 L1~L4 展开与编辑能力 | `server/internal/config/prefabs.go`（L1~L4 加载/DAG 校验/展开为 `MapZone`）+ 纯函数 `judge_zones.go` + 强类型管理端 API + 三级工坊 UI + `verify.ps1` 资产注册门禁；顺手修复 `TestM2NpcStageSpawningAndEvolution` 随机种子敏感问题（[sim_test.go](../server/internal/engine/sim_test.go)） |
| **S2 · `m21` 试点与第一类 7 图重绘** | 跑通四级组装与可选 L3 外观贴图闭环 | **`m21` 圣Gradius 试点**：生成 L1 原子件 → 组装 4~6 栋 L2/L3 建筑（可选生成 L3 `buildingSkin` 并过 IoU）→ 配合纯净无墙底模装入 L4 并全照亮验收 → 推广至 `m05`/`m11`/`m19`/`m02`/`m17`/`m20` |
| **S3 · 其余 14 图迁入与退役旧旁路** | 零生图成本收口既有可用地图 | 批量将 `m22~m34`、`m12` 等无烘焙墙/高完成度地图迁入四级体系；将 `m07` 圆池、`m10` 斜河、`m32` 八角酸池改为圆形/多边形水区；彻底退役 `scene_layouts/*.json` 并完成目录规范收口 |
| **P2 · 掉落精调与里分支 DLC** | 内容丰富化 | 溢出容量策略收口、`#41` 35 图 `lootPools[]` 迁移、`b1` 里分支 7 图独立制作 |
