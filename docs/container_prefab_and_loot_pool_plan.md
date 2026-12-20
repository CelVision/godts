# 容器 Prefab 化与有限库存多池掉落重构规范（Loot Prefab）

> **定位**：常磐大逃杀 2D（DTS-2D）从「二元大小宝箱 + 全图散落」升级为 **「容器组件预制体（`ContainerPrefab`）× 建筑子预制体（`SetpiecePrefab`）× 有限库存多池（`LootPool`）× 禁区广播解锁/补货」** 的权威设计规范（`/grill-me` 全量 8 项决策收口）。  
> **前置参考**：[map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) · [battlefield_rendering_architecture.md](./battlefield_rendering_architecture.md) · [DEVELOPMENT_STANDARDS.md](./DEVELOPMENT_STANDARDS.md) · [dts2d_api_catalog.md](./dts2d_api_catalog.md)  
> **执行顺序**：本规范为 **`#35`（MapPrefab MP3）前置底座**；先完成 `L1~L3` 容器与掉落重构，再在 `#35` 中组装带药柜/货架/路边摊/武器架的 `SetpiecePrefab` 并升级 `DevMapEditor.vue`。

---

## 一、现状痛点与改造目标

通过对现行掉落、宝箱与渲染链路的实测审计，当前存在 4 类结构性限制：

| 编号 | 现行问题 | 实测代码位置 | 具体表现 |
|---|---|---|---|
| **R-01** | **配置语义扁平化** | `server/data/map_templates/*.json` | 42 套模板的 `itemSpawns[].spawnTier` 几乎全为 `"ground"`，缺少设施/容器语义；运行时全靠 [`universe.go`](../server/internal/engine/universe.go) `isRareChestItem` 猜大箱/小箱，另在 [`spawns.go`](../server/internal/engine/spawns.go) 写死 `map_00` `煤气罐` 放地上。 |
| **R-02** | **投放与场景脱离** | [`spawns.go`](../server/internal/engine/spawns.go) `spawnStageLootAndTrapsLocked` | 大箱依赖 `chestPoints`，小箱按 `len(regList)/8` 调用 `findSafeSmallChestPos` 随机落空地，与房屋、设施职能无因果关系。 |
| **R-03** | **二元硬编码容器模型** | [`world_types.go`](../server/internal/engine/world_types.go) `Chest`、[`world_interact.go`](../server/internal/engine/world_interact.go)、[`messages.go`](../server/internal/protocol/messages.go) `ChestView`、[`propDevicePass.ts`](../client/src/game/renderer/propDevicePass.ts)、[`GameArena.vue`](../client/src/components/GameArena.vue) | 全链路仅认 `"large" \| "small"`，硬编码「稀有宝箱（10 SP）/ 小型补给箱（0 SP）」文案、贴图与交互规则，无法表达药柜、货架、路边摊、武器架、纸箱、垃圾桶等设施。 |
| **R-04** | **缺乏广播解锁与动态分池** | [`spawns.go`](../server/internal/engine/spawns.go) | 阶段刷新仅按 `AreaStage` 再往地面/小箱塞物品，不支持「开局可见但不可交互、听禁区广播才激活」的休眠容器，也不支持单张图挂多个按设施隔离的有限道具池。 |

---

## 二、`/grill-me` 已拍板的 8 项核心设计决策

1. **三层组合架构（容器模板独立成类）**：专门设立 `ContainerPrefab`（大小宝箱、药柜、货架、路边摊、武器架、枪架、盔甲架、纸箱、垃圾桶、储物箱、保险柜等全部归为容器模板）；制作组将容器实例与墙体/地砖/装饰组装成 `Building/SetpiecePrefab` 放入 `MapTemplate`。
2. **有限库存池为单一事实源（抽走即扣减）**：
   - `LootPool` 维护**有限总量库存**（类洗牌卡组 / 无放回抽取），每次容器请求装填都会从池中**抽走并扣减**对应数量，保证池内道具在刷新阶段充分投放到位。
   - **不**把来源池 ID 和爆率写入 2,480 条 `ItemTemplate` 当主数据源；`ItemTemplate` 仅按需在既有 `tags` 中补充轻量语义标签（如 `loot:med`、`loot:food`、`loot:ammo`、`loot:part`），供“按标签抽取”的池子筛选；后台所需的「该道具来自哪些池/容器」由加载期自动生成的反向索引提供。
3. **三层混合作用域 + 单图多独立池**：
   - **地图专属有限池**（`MapTemplate.lootPools[]`）：单图可同时挂多个不同标签的独立池（例：`圣Gradius学园` 同时挂 `gun_rack` 枪架池、`weapon_rack` 武器架池、`armor_rack` 盔甲架池；`精灵中心` 挂 `med_cabinet` 药柜池；`雪之镇` 挂 `taiyaki_stall` 路边摊池）；
   - **全局共享有限池**（取代旧 `map_99`，如 `global_random`）：负责跨图共享的水、电子零件与常规物资；
   - **容器实例固定装载物**（`fixedItems[]`）：用于神器、钥匙或地标彩蛋，跳过随机抽取直装指定容器。
4. **专属纯净 + 开局比例核查 + 分布式动态溢出**：
   - 专属容器**严格只抽绑定的专属池**，绝不混抽全局共享池（空着就保持空着，保留设施语义纯净）。
   - **开局比例核查**：支持不同容量的容器混摆；分配前核查 `专属池总量` 与 `匹配容器总容量`，按各容器容量占比计算目标配额，取 **`min(按比例平均配额, 容器容量上限)`** 作为该容器请求刷新上限。
   - **动态溢出**：若池内仍有余量超出匹配容器总容量，按**轮询分布式溢出**到同图其他可用/溢出容器（严禁全部塞进同一个容器）；全图容器均满时才兜底落在该容器旁地面并触发启动/开局校验告警。
5. **全局共享池与 `ground_forced` 独立分流**：
   - 设立专门装载全图随机刷新物品的**普通通用容器**（如散落的 `cardboard_box` 纸箱、`trash_can` 垃圾桶、`storage_crate` 储物箱），**只承接打包一部分全局共享有限池**；
   - 全局池打包完毕后剩余的溢出道具，继续在非 `norandom_drop` 地图上**全图地面散落刷新**；
   - `ground_forced`（如 `map_00` `煤气罐`）单独走地面直刷路径，绝不塞进容器。
6. **可选物理碰撞体**：`ContainerPrefab` 支持可选绑定 `collider`（`solid`、`blocksVision`、`offsetX/Y`、`w/h`）；大件家具（药柜、货架、武器架、路边摊）可作为矮掩体挡移动不挡视线；未绑定碰撞体的小件（纸箱、垃圾桶、地面箱）仅保留贴图与交互点，避免堵死门洞与 AI 寻路。
7. **首批 4 种数据驱动 `interactScript`（统一复用 `[F]` 入口）**：
   - `instant_free`：秒开、0 SP（纸箱、货架、路边摊、垃圾桶）；
   - `instant_sp`：秒开、消耗 `spCost`（保险柜、稀有宝箱）；
   - `channel_noisy`：短读条（`searchSec`）+ 发声波（`noiseRadiusM`）惊动附近 NPC，移动或受击可打断（撬柜、军械箱、重锁武器架）；
   - `locked_key`：须背包/装备持有匹配 `unlockKey` 钥匙/道具才能开启（直接衔接 `#26`）。
8. **禁区广播双轨刷新（补货池 + 休眠新容器池）**：
   - **补货池（`restock`）**：新禁区阶段触发时，直接向同类型可补货容器按比例补充新阶段物资；
   - **新容器池（`unlock_on_stage` / 休眠容器）**：部分容器开局（Stage 0）就**物理刷在地图上但处于休眠/不可交互态**（视觉暗淡/封锁标记），收到对应 `unlockStage` 禁区广播后才切换为可交互并装载新阶段有限池物资。

---

## 三、架构总览与 Schema 草案

```mermaid
flowchart LR
  IT["ItemTemplate (items/*.json)<br/>+ 可选轻量 tags (loot:*)"] --> LP["LootPool (有限库存池)<br/>map_pools / global_pools"]
  CP["ContainerPrefab (containers.json)<br/>容量/碰撞/SP/interactScript/贴图"] --> SP["SetpiecePrefab (setpieces/*.json)<br/>房屋 + 墙体 + 容器实例"]
  CP --> MT["MapTemplate (map_templates/*.json)<br/>多池 + 容器实例覆写 + fixedItems"]
  SP --> MT
  LP --> JL["judge_loot.go (纯函数分配器)<br/>比例配额 / 无放回抽取 / 分布溢出"]
  MT --> JL
  JL --> RT["SimWorld.zones[id].Chests (泛化容器)<br/>+ 休眠解锁 / 阶段补货 / 地面溢出"]
  RT --> WS["ChestView (protocol/messages.go)<br/>复用 nearChestId & loot_chest"]
  WS --> UI["PropDevicePass + GameArena.vue<br/>prefabId 贴图 / 读条环 / 动态文案"]
```

### 3.1 容器模板字典：`server/data/containers.json`

```json
{
  "version": "dts2d-containers-v1",
  "containers": [
    {
      "containerId": "med_cabinet",
      "label": "药柜",
      "verb": "搜刮",
      "prefabId": "container.med_cabinet",
      "poolTags": ["med", "syringe"],
      "scope": "exclusive",
      "defaultCapacity": 6,
      "interactScript": "instant_free",
      "spCost": 0,
      "searchSec": 0,
      "noiseRadiusM": 0,
      "restockable": true,
      "collider": { "solid": true, "blocksVision": false, "w": 2.4, "h": 1.1, "offsetX": 0, "offsetY": 0 }
    },
    {
      "containerId": "cardboard_box",
      "label": "散落纸箱",
      "verb": "翻找",
      "prefabId": "container.cardboard_box",
      "poolTags": ["global_random"],
      "scope": "global_random",
      "defaultCapacity": 3,
      "interactScript": "instant_free",
      "spCost": 0,
      "searchSec": 0,
      "noiseRadiusM": 0,
      "restockable": false
    },
    {
      "containerId": "weapon_rack",
      "label": "武器架",
      "verb": "撬取",
      "prefabId": "container.weapon_rack",
      "poolTags": ["weapon"],
      "scope": "exclusive",
      "defaultCapacity": 4,
      "interactScript": "channel_noisy",
      "spCost": 0,
      "searchSec": 1.2,
      "noiseRadiusM": 14,
      "restockable": true,
      "collider": { "solid": true, "blocksVision": false, "w": 2.8, "h": 0.9, "offsetX": 0, "offsetY": 0 }
    }
  ]
}
```

- 首批内置模板清单：`chest_rare`（稀有宝箱，`instant_sp`，兼容原大箱）、`chest_supply`（补给箱，兼容原小箱）、`med_cabinet`（药柜）、`street_stall`（路边摊）、`shelf`（货架）、`weapon_rack`（武器架）、`gun_rack`（枪架）、`armor_rack`（盔甲架）、`ammo_crate`（弹药箱）、`locker`（储物柜）、`safe`（保险柜，`locked_key` 或 `instant_sp`）、`cardboard_box`（纸箱，`global_random`）、`trash_can`（垃圾桶，`global_random`）、`storage_crate`（储物箱，`global_random`）。

### 3.2 有限库存池定义（`LootPoolDef`）

- 地图专属多池直接挂在 `MapTemplate.lootPools[]`；
- 全局共享有限池独立存放于 `server/data/loot_pools_global.json`（替代旧 `map_99` 的角色，同时保留原 `loot_pools.json` 礼盒/随机包池兼容）。

```json
{
  "poolId": "m21_gun_rack",
  "scope": "exclusive",
  "tags": ["gun"],
  "stage": 0,
  "refreshMode": "initial",
  "entries": [
    { "item": { "templateId": "wep_wg_xxx" }, "count": 4 },
    { "item": { "templateId": "amm_gb_xxx" }, "count": 6 }
  ]
}
```

- `refreshMode`：
  - `"initial"`：开局 Stage 0 装填；
  - `"restock"`：对应 `stage` 禁区广播时向同标签可补货容器动态补货；
  - `"unlock_on_stage"`：对应 `stage` 禁区广播时唤醒该图处于休眠状态的匹配容器并装填。
- 若条目使用标签抽取模式（如 `fromTag: "loot:med", count: 8`），加载期校验匹配标签集合非空，运行期按有限数量无放回抽取并扣减。

### 3.3 容器实例挂载（`ContainerInstance`）

放在 `SetpieceDef.containers[]` 与 `MapTemplate.containers[]`（**或**统一合入 `DeviceAnchor` 扩展，施工 L1 确认字段名，保证不与 `#26` 重复造轮子）：

```json
{
  "instanceId": "snow_stall_taiyaki_01",
  "containerId": "street_stall",
  "label": "鲷鱼烧路边摊",
  "x": 28.5,
  "y": 41.0,
  "rot": 0,
  "capacityOverride": 5,
  "poolRef": "m03_taiyaki_stall",
  "unlockStage": 0,
  "interactScriptOverride": "",
  "unlockKey": "",
  "fixedItems": []
}
```

- `unlockStage > 0` 表示开局（Stage 0）**物理出现在地图上但不可交互（休眠态）**，广播到达对应阶段时激活并从 `unlock_on_stage` 池装填。
- `fixedItems[]` 先占槽位，剩余容量再向 `poolRef`（或同标签专属池）按比例请求抽取。

---

## 四、纯函数分配算法与协议演进（遵循 `DEVELOPMENT_STANDARDS.md`）

### 4.1 判定与执行分离：`server/internal/engine/judge_loot.go`（纯函数 + 表驱动测试）

1. **`AllocatePoolToContainers(poolEntries, containers, rng)`**：
   - 将有限库存展开为待发袋（Shuffle Deck，无放回扣减）；
   - 按 `containers` 各自的**可用剩余容量 `remCap[i]`** 占比计算目标配额 `quota[i] = min(remCap[i], proportionalShare)`（采用最大余数法保证总和精准且大小容器分配公平）；
   - **严禁**把全部物品或溢出全堆到单个容器：剩余未分配条目按可用容量轮询分布式塞入同图溢出容器列表；
   - 若所有匹配与溢出容器均满，返回 `groundOverflow[]` 供调用方就近落地面并记录校验告警。
2. **`PartitionGlobalPool(globalDeck, genericContainers, rng)`**：
   - 先用 `genericContainers`（`scope == "global_random"`）按总配额/容量占比抽走打包份额；
   - 余下物品返回 `groundScatter[]`，由调用方在非 `norandom_drop` 安全区地图均匀散落地面。
3. **`ground_forced` 独立通道**：不进入容器分配器，直接按坐标或安全空地刷新。

### 4.2 协议与前端渲染复用（零平行通道）

继续复用既有 `z.Chests` / `ChestView` / `nearChestId` / `loot_chest` / `PropDevicePass` / `PrefabRegistry`：

- **`ChestView` 增量可选字段**（同步 `server/internal/protocol/messages.go`、`client/src/game/types.ts`、`docs/dts2d_api_catalog.md`）：
  - `containerId?: string`、`prefabId?: string`、`label?: string`、`verb?: string`
  - `interactScript?: string`、`spCost?: number`、`capacity?: number`
  - `locked?: boolean`、`dormant?: boolean`、`unlockStage?: number`、`unlockKey?: string`
  - `searchSec?: number`、`searchProgress?: number`（供读条环渲染）
  - 保留 `tier` 供旧测试与老回放过渡兼容。
- **读条取消状态**：`channel_noisy` 开启期间玩家移动、受击或再次按中止即打断读条，发出声波仅在读条启动/撬动阶段触发（由 `interactScript` 参数控制）。
- **物理碰撞与 AI 寻路联动**：`solid: true` 的容器碰撞体在 `MapZone.RebuildStaticCaches()` 时并入障碍碰撞缓存（不进 `VisionWalls`，除非 `blocksVision: true`），确保服务端移动、弹道、寻路与客户端一致。

---

## 五、加载期严格校验门禁

1. `containers.json` 中 `containerId` 唯一、`prefabId` 非空、`defaultCapacity > 0`、`interactScript` 属于合法枚举 4 项之一；若声明 `collider` 则 `w > 0 && h > 0`。
2. `MapTemplate.lootPools[]` 内 `poolId` 同图唯一、所有 `item` 须经 `ResolveItemSpec` 解析成功；`fromTag` 模式下匹配集合非空；`stage >= 0`。
3. `ContainerInstance` 引用的 `containerId` 须存在、`poolRef` 须指向同图已定义池（禁止跨图引用）、坐标与碰撞体均须严格位于 `[0, 90]` 边界内。
4. 比例健康度校验：启动/单测报告 `poolTotal > sum(matchingContainerCapacity)` 的溢出警告（非硬崩或可配置严格模式），杜绝策划误配导致半张图满地溢流。

---

## 六、四阶段施工切片（L1 → L4，对接 `#35`）

| 阶段 | 核心目标 | 改动范围 | 验收标准 |
|---|---|---|---|
| **L1 · Schema、有限多池与纯函数分配引擎** | 落地 `containers.json`、`ContainerPrefab`、`LootPoolDef`、`ContainerInstance`、反向来源索引、`server/internal/engine/judge_loot.go`（比例配额 + 无放回 + 分布溢出 + 全局/ground_forced 分流）与启动校验。 | `server/data/containers.json`、`server/internal/config/`、`server/internal/engine/judge_loot.go` | 表驱动单测覆盖大小异容比例配额、零跨池混抽、分布溢出、全局池容器+地面分流、`ItemTemplate` 反向索引；零 `Branches[0]`/`isRareChestItem` 猜箱依赖。 |
| **L2 · 4 种 `interactScript`、碰撞体与广播解锁/补货** | 接入 `instant_free` / `instant_sp` / `channel_noisy`（读条+打断+声波）/ `locked_key`；`solid` 容器并入 `MapZone` 碰撞与寻路缓存；禁区广播驱动 `restock` 与 `unlockStage` 休眠容器唤醒。 | `server/internal/engine/world_types.go`、`world_interact.go`、`spawns.go`、`area_restriction.go`、`sim.go` | 实测读条移动/受击取消、撬锁声波惊动 NPC、钥匙校验、休眠容器 Stage 0 不可开 → 广播后激活并装载、可补货容器 Stage 1/2 补货、`solid` 容器挡移动不挡视线。 |
| **L3 · 协议泛化、渲染 Prefab 与动态交互 UI** | 扩展 `ChestView`（同步 `types.ts`、`dts2d_api_catalog.md`）；`PropDevicePass` 支持 `prefabId` 贴图、休眠暗态与读条进度环；`GameArena.vue` 按 `verb + label` 显示交互提示与容器名；补齐首批占位/差异化图标。 | `server/internal/protocol/messages.go`、`client/src/game/types.ts`、`propDevicePass.ts`、`prefabRegistry.ts`、`GameArena.vue` | `scripts/verify.ps1` 全绿；Chrome 实测药柜/路边摊/武器架/休眠柜/读条环渲染与文案正确，`0 error / 0 warning`。 |
| **L4 · 存量 42 图无损迁移、样板池拆分与衔接 `#35`** | 编写无损迁移工具将 42 套模板及 `map_99` 转写至新结构（保持 `TestQuickModeMapFixedItemsAndStageFiltering` 等全绿）；拆分 `精灵中心`（药柜）、`雪之镇`（路边摊/货架）、`圣Gradius学园`（枪架/武器架/盔甲架）等样板池；正式移交 `#35` 组装 `SetpiecePrefab` 与 `DevMapEditor`。 | `server/cmd/migrate-data/`、`server/data/map_templates/*.json`、`server/data/loot_pools_global.json` | 42 套模板全量通过新校验；核心样板图无跨设施/跨图串池；`#35` 可直接在编辑器摆容器与绑池。 |
