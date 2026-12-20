# 整图 Prefab 模板化与地图轮换重构施工案（Map Prefab）

> **定位**：常磐大逃杀 2D（DTS-2D）全量地图（35 主图 + 7 命名双分支 = **42 套独立地图模板**）整图 Prefab 化、轮换直载与前后端解耦设计规范。  
> **前置参考**：[standard_big_room_34maps_plan.md](./standard_big_room_34maps_plan.md) · [battlefield_rendering_architecture.md](./battlefield_rendering_architecture.md) · [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) · [dts2d_api_catalog.md](./dts2d_api_catalog.md)  
> **核心决策**：**所有双分支地图必须独立做成完整 `MapPrefab`**；轮换与分支切换时直接加载对应独立模板，**彻底取消**「改名字 + 回退借用主分支掉落物 + 共用 `ID % 4` 旋转壳 + 硬编码 `mapId` 群系/天气」的混装机制。

---

## 一、改造动机与既有 5 处混装/回退 Bug 根因盘点

通过对 `server/data/maps/map_*.json` 全量 35 张地图及引擎源码实测审计，定位到导致「替换名字后掉落物、建筑、群系错乱」的 5 处根因：

| 编号 | 问题点 | 代码实测位置 | 具体表现与隐患 |
|---|---|---|---|
| **M-01** | **双分支随机切换与空占位混用** | [`universe.go`](../server/internal/engine/universe.go) L40–L44 | 仅靠 `b1.Name != "" && (b1.Name != b0.Name \|\| len(b1.ItemSpawns) > 0)` 判定；7 张有命名 `Branch 1` 几乎都是 `itemSpawns=0`、`npcSpawns=0`、`spatial=空`，另 25 张图还保留了 `name=""` 的空占位 `Branch 1`。 |
| **M-02** | **掉落静默回退至 Branch 0** | [`spawns.go`](../server/internal/engine/spawns.go) L485–L488、[`universe.go`](../server/internal/engine/universe.go) L171–L174 | 分支掉落池为空时静默借用 `Branches[0].ItemSpawns`，导致切到双分支后实际掉落与新地图身份/主题不符，问题极难排查。 |
| **M-03** | **NPC 与掉落回退规则不对称** | [`npc_spawn.go`](../server/internal/engine/npc_spawn.go) L498–L502 | `npc_spawn.go` **不回退** Branch 0，导致双分支切入后「偷用了主分支掉落、却丢光了固定 NPC」。 |
| **M-04** | **34/35 地图与全部 Branch 1 无独立地形** | [`sim.go`](../server/internal/engine/sim.go) L93–L101、[`map_layouts.go`](../server/internal/engine/map_layouts.go) L157–L422 | 实测仅 `map_07 清水池` Branch 0 有自定义 `spatial`（`obs=22, sc=6, bu=6`）；其余 **34 张主图 + 全部 7 张命名双分支均为空**，一律退回 7 套模板按 `mapId % 4` 旋转。 |
| **M-05** | **群系与天气暴露度三处硬编码 `mapId`** | `map_layouts.go` L11（`BiomeForMapID`）、[`assets.ts`](../client/src/game/assets.ts) L72（`MAP_BIOME_TABLE`）、[`weatherProfiles.ts`](../client/src/game/renderer/weatherProfiles.ts) L227–L233 | `精灵中心[室外]` 切 `雪町[室内]`、`梦幻馆` 切 `红魔馆`、`指挥中心` 切 `荒废的河岸街` 时，贴图群系、网格色与室内外雨雪遮蔽仍死锁在数字 `mapId` 上，前后两端也容易漂移。 |

---

## 二、目标架构：三层解耦模型

采用 **「逻辑槽位（`mapId`）× 独立整图预制体（`MapPrefab`）× 建筑子预制体（`SetpiecePrefab`）」**：

1. **逻辑槽位（`MapSlot`，保留于 `server/data/maps/map_XX.json` / `index.json`）**
   - 仅负责全图棋盘上的**空间锚点与轮换入口**：`id`（`0..34`）、`gridCoord`（`A-1..G-7`）、`tag`、轮换权重与候选模板列表 **`templatePool: string[]`**（如 `["m06_dream_manor", "m06_scarlet_manor"]`）。
   - 保留 `mapId` 不变，确保成就、禁区顺序、传送面板与历史战报零破坏性兼容。
2. **独立整图预制体（`MapPrefab`，`server/data/map_templates/<templateId>.json`）**
   - **单一事实源**，每套模板完整自包含一张图的全部表现、地形、装置与玩法数据，**禁止跨模板静默借用 `itemSpawns` / `npcSpawns` / `spatial`**。
   - 轮换或抽中双分支时，引擎只需把槽位绑定到一个 `templateId`，**名字、描述、背景图、群系贴图、天气暴露度、墙体建筑、装饰、交互装置、箱点、事件、掉落、NPC 一次性全量切走**。
3. **可复用建筑/景观子预制体（`SetpiecePrefab`，`server/data/setpieces/<setpieceId>.json`）**
   - 避免 42 套模板纯手工重复摆墙：将「教学楼」「神社正殿+鸟居」「收容隔舱」「水池凉亭」「商业中庭」抽成带锚点尺寸的小块，支持 `(x, y, rotation, styleOverride)` 展开（编译/保存或启动加载时展开为精确 AABB）。
   - 完美衔接已完工的渲染层 [`worldPrefabs.ts`](../client/src/game/renderer/worldPrefabs.ts) 与 [`prefabRegistry.ts`](../client/src/game/renderer/prefabRegistry.ts)。

---

## 三、Schema 设计、协议契约与硬校验

### 3.1 `MapSlot` 与 `MapPrefab` JSON 草图

```json
// server/data/maps/map_06.json（逻辑槽位，仅负责棋盘定位与候选模板池）
{
  "id": 6,
  "gridCoord": "C-4",
  "tag": "equip",
  "templatePool": [
    { "templateId": "m06_dream_manor", "weight": 50 },
    { "templateId": "m06_scarlet_manor", "weight": 50 }
  ]
}
```

```json
// server/data/map_templates/m06_scarlet_manor.json（完全独立的整图 Prefab）
{
  "templateId": "m06_scarlet_manor",
  "name": "红魔馆",
  "description": "猩红洋馆笼罩在薄雾之中……",
  "tag": "equip",
  "bg": "6_alt",
  "thumbnail": "location/6_alt.jpg",
  "biomeId": "shrine_eastern",
  "isIndoor": true,
  "weatherExposure": 0.22,
  "flags": [],
  "events": [],
  "setpieces": [
    { "setpieceId": "manor_main_hall", "x": 16, "y": 14, "rot": 0, "styleOverride": "shrine_wall" }
  ],
  "spatial": {
    "width": 90,
    "height": 90,
    "landmarks": [],
    "chestPoints": [],
    "obstacles": [],
    "bushes": [],
    "scenery": []
  },
  "devices": [],
  "itemSpawns": [],
  "npcSpawns": {}
}
```

> 说明：`devices[]` 与 `#26`（35 图可交互地标装置）共享同一结构体设计（`id`, `deviceKind`, `prefabId`, `x`, `y`, `w`, `h`, `interactRadiusM`, `cooldownS`, `unlockKey`）；M1 先落字段契约与静态校验，具体交互状态机在 `#26` 实装。

### 3.2 协议与前端解耦（遵循唯一协议源）
同步修改 `server/internal/protocol/messages.go`、`client/src/game/types.ts` 与 [dts2d_api_catalog.md](./dts2d_api_catalog.md)：
- **`WorldSnapshot`（及 `MapListEntry`）** 增量携带当前槽位实际选中的模板渲染契约：
  - `templateId: string`
  - `biomeId: string`（取代前端 `MAP_BIOME_TABLE[mapId]`）
  - `weatherExposure: number`（取代前端 `INDOOR_MAP_IDS` / `SEMI_INDOOR_MAP_IDS`）
  - `isIndoor?: boolean`
- **`/api/config/maps` 公共契约守卫**：继续严禁泄露 `spatial`（`obstacles` / `bushes` / `scenery`）字段（维持 `portal_api_test.go` 断言）；仅允许公开模板名、描述、缩略图、`biomeId` 与 `tag`。
- **前端回退兜底**：当快照未携带 `biomeId` / `weatherExposure` 时（兼容老回放），保留轻量默认回退；一旦下发则 **100% 以服务端模板为准**。

### 3.3 加载期严格校验（彻底消灭静默混装 Bug）
在 `server/internal/config/` 加载器及测试门禁中启用硬校验：
1. `templatePool` 不能为空；每个 `templateId` 必须唯一存在且文件可解析。
2. `biomeId` 必须属于合法 7 套群系枚举；`weatherExposure` 必须位于 `[0, 1]`。
3. `spatial.obstacles` / `bushes` / `scenery` / `chestPoints` / `devices` 坐标必须严格位于 `[0, 90]`，禁止 `w <= 0` 或 `h <= 0`。
4. **双分支独立性校验**：非空 `itemSpawns` / 非空 `spatial` 不可再静默回退到其他模板；若某个模板缺少 `itemSpawns`（`0` 号 / `34` 号等 `norandom_drop` 特殊图除外），必须显式声明 `allowEmptyLoot: true` 才允许通过校验。

---

## 四、四阶段施工与迁移路线（MP1 → MP4）

预估总工期 **9～13 工作日**（不含 `#26` 全部 35 图精修美术与装置业务逻辑），每期独立可合入、可回滚。

| 阶段 | 工期估算 | 核心目标与改动范围 | 验收标准 |
|---|---:|---|---|
| **MP1 · 模板库 Schema 与存量迁移工具** | 2～3 天 | 1. 扩充 `config` 类型：`MapTemplate`、`SetpieceDef`、`MapSlot.TemplatePool`、`DeviceAnchor`；<br>2. 编写一次性迁移 CLI（`server/cmd/migrate-data/` 子命令），将现有 35 主图 + 7 命名双分支导出固化为 **42 份独立 `server/data/map_templates/*.json`**（清除 25 个空占位 `Branch 1`）；<br>3. `universe.go` / `sim.go` / `spawns.go` / `npc_spawn.go` 改为按 `TemplateID` 直载，**彻底移除 `Branches[0]` 静默回退**；<br>4. 编写 `TestMapTemplatesIntegrity` 启动校验测试（覆盖 42 套模板、边界、重复 ID、`allowEmptyLoot`）。 | 42 套模板全部通过校验；无任何 `Branches[0]` 静默 fallback；`TestMap21` 等既有回归测试全绿。 |
| **MP2 · 协议下发与前后端群系/天气解耦** | 1.5～2 天 | 1. `WorldSnapshot` 与 `MapListEntry` 新增 `templateId`、`biomeId`、`weatherExposure`、`isIndoor` 并同步 `types.ts`、`dts2d_api_catalog.md`；<br>2. `renderer.ts` 改为读取 `snap.biomeId`（回退兜底保留兼容），`weatherPass.ts` / `weatherProfiles.ts` 改为读取 `snap.weatherExposure`；<br>3. 移除 `map_layouts.go` 中 `BiomeForMapID` 对新模板的强耦合。 | 同一 `mapId` 切换不同 `biomeId` / `weatherExposure` 模板时，地面、墙体、网格色与室内外雨雪衰减即时切换；`/api/config/maps` 仍不泄露 `spatial`。 |
| **MP3 · Setpiece 子预制体、`DevMapEditor` 升级与首批样板** | 3～4 天 | 1. 建立 `server/data/setpieces/` 与展开器（支持旋转与 `styleOverride`），复用 `worldPrefabs.ts` 风格键；<br>2. 升级 `server/internal/lobby/dev_api.go` 与 `client/src/admin/dev/DevMapEditor.vue` 支持按 **`templateId`** 列出/编辑/预览/保存独立整图模板与 `devices[]` 锚点（含新建分支模板/克隆模板）；<br>3. 率先精修并实机验收 **7 组双分支（14 套独立 Prefab）+ 3 张核心图（`0 无月之影`、`7 清水池`、`34 英灵殿`）**，重点修正 `map_19`（`精灵中心` 室外 ↔ `雪町` 室内）等差异。 | `DevMapEditor.vue` 可直接切编任意 `templateId`；7 组双分支抽样切换时名字、地形、装饰、群系、天气、掉落、NPC 全部独立无串扰。 |
| **MP4 · 剩余模板去同质化、#12 Phase B/C 衔接与旧代码清理** | 2.5～4 天 | 1. 按 `#26` 推进其余 25 张主图的专属建筑装饰与 `devices[]` 位置配置（可结合 `setpieces` 批量提效）；<br>2. 衔接 `#12` Phase B（禁区停止刷物、商店阶段锁与库存扣减、无玩家区 AI 降频）与 12 张地图 `events[]` 触发器；<br>3. 将 `BuildDefaultMapSpatial` 收缩为仅单测/工具命令使用，在线房间彻底禁用静默旋转兜底。 | 42 套模板 100% 脱离 `ID % 4` 旋转壳；通过 `scripts/verify.ps1` 与多轮随机种子轮换压力验收。 |

---

## 五、全量 42 套独立 `MapPrefab` 清单（35 主图 + 7 命名双分支）

### 5.1 必须独立建档的 7 组双分支（14 套模板，MP3 优先精修）

| `mapId` | 槽位Tag | 主模板（Branch 0） | 副模板（Branch 1） | 已知差异与迁移注意事项 |
|---:|---|---|---|---|
| **1** | `growth` | `m01_terminus`（端点） | `m01_trantor`（川陀） | 主室内 / 副室外，原 `b1` 无掉落无 NPC，需独立补齐掉落与地形 |
| **2** | `equip` | `m02_rf_school`（RF高校） | `m02_empty_school`（空无一人的高校） | `b0` 含 `mask_stranger` 事件；`b1` 需独立荒废学园装饰与掉落 |
| **5** | `growth` | `m05_command`（指挥中心） | `m05_ruined_river`（荒废的河岸街） | 群系不同（科幻设施 vs 荒原废墟），切换时 `biomeId` 须跟着变 |
| **6** | `equip` | `m06_dream_manor`（梦幻馆） | `m06_scarlet_manor`（红魔馆） | 群系/室内度需独立配置，补齐各自掉落与红魔馆特征建筑 |
| **14** | `shop` | `m14_hikarizaka`（光坂高校） | `m14_sumisora`（澄空学园） | 同为商业枢纽双校，须拥有各自独立校园平面与掉落表 |
| **19** | `growth` | `m19_pokecenter`（精灵中心） | `m19_snow_town`（雪町） | `b0` 室外科技设施 vs `b1` 室内雪镇，天气暴露度与群系必须分离 |
| **32** | `growth` | `m32_scp_facility`（SCP研究设施） | `m32_level_0`（Level 0） | `b0` 含 Type 88 SCP 固定刷新与 `deepzone`；`b1` 为异空间独立掉落与布景 |

### 5.2 其余 28 张单分支主图（MP1 固化导出，MP3/MP4 分批精修）

`0 无月之影`（`lockbranch`）、`3 雪之镇`、`4 索拉利斯`、`7 清水池`（**已有自定义 `spatial` 优先保留**）、`8 白穗神社`、`9 墓地`、`10 麦斯克林`、`11 对天使用作战本部`、`12 夏之镇`、`13 三体星`、`15 守矢神社`、`16 常磐森林`、`17 常磐台中学`、`18 秋之镇`、`20 春之镇`、`21 圣Gradius学园`（原占位 `b1` 清理）、`22 初始之树`、`23 幻想世界`、`24 永恒的世界`、`25 妖精驿站`、`26 键刃墓场`、`27 花菱商厦`、`28 FARGO前基地`、`29 风祭森林`、`30 天使队移动格纳库`、`31 和田町研究所`、`33 雏菊之丘`（`lockbranch`）、`34 英灵殿`（`lockbranch`）。

*(注：旧 `map_99.json` 保留为「全局随机池」，不计入 42 套可进入地图模板。)*

---

## 六、关键防回退与协作边界

1. **禁止“假独立”**：迁移工具导出副分支时，若原 `Branch 1` 的 `itemSpawns` 为空，应显式克隆一份可编辑的初始副本并打上 `"_needsAuthoring": true`（或列出审阅清单），**运行时严禁跨模板 fallback**。
2. **保护既有自定义数据**：迁移工具绝对不能覆盖 `map_07 清水池` 已有的 `obs=22, sc=6, bu=6` 空间布局。
3. **测试兼容性**：`map_layout_ai_loot_test.go`、`combat_test.go`（`map_21` 防空占位校验）、`dev_api_test.go`、`portal_api_test.go` 须随 MP1/MP2/MP3 同步适配并通过 `scripts/verify.ps1`。
4. **缩略图与 UI 名称同步**：如副分支有独立背景/缩略图，放在 `client/public/img/location/` 并经 `thumbnail` 字段声明，缺少专属图时回退槽位图但不影响地形/群系加载。
5. **与既有工单的协作分工**：
   - 本专题解决 **「地图整包模板化、轮换直载与双分支彻底解耦」**；
   - **`#26`**：聚焦 35 图职能玩法定义、7 大类可交互地标装置逻辑与 Meshy/Blender 2.5D 预渲染贴图管线；
   - **`#12`**：聚焦大/小房生命周期、禁区停刷、商店阶段锁/库存、35 图 AI 降频与 `events[]` 触发规则。
