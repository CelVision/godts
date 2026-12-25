# 地图逻辑重构工作日志（Map Logic Refactor Worklog）

> 本日志用于持续记录 DTS-2D 地图重构各阶段的**已完成项、精确文件锚点、已通过的验证命令、实机阻塞项与剩余待办**，避免跨会话重复盘点与重复验收。
> 关联 Issue：`#26`、`#32`（`#33~#36`）、`#37`（`#38~#41`） · 规范基线：[map_42_design_and_art_manifest.md](./map_42_design_and_art_manifest.md)

---

## #42 碰撞、墙体遮光与场景复查

[GitHub 验收留言](https://github.com/CelVision/godts/issues/42#issuecomment-8041555433)记录了关闭时的基线。先在 M32 检查柱子、斜墙和酸池，在 M09 复验后再覆盖 35 张主地图。首次烘焙通过 1,336 / 1,365 个静态实例。试玩暴露了建筑接缝漏光，随后把物理凸块和连续遮光轮廓分开。原有 1,920 个建筑物理块归并成 576 个遮光段，双侧抽查 36,864 个墙后采样点，全部不透光。

### 关闭后的三项复查

1. **互动家具**。原渲染器用碰撞矩形长边乘 1.15 作为正方形贴图边长，搜索也只量到中心。对照摆放稿、透明留白和房间净空，在 `server/data/containers.json` 为 74 种家具指定显示宽高，覆盖 86 个实例。以贴图主体的外接矩形作为固定占地。比如 M12 酒吧台架为 6.48 × 3.18 米，M17 衣柜为 3.85 × 3.64 米，M09 石棺为 6.15 × 2.90 米。双态容器沿用关闭时的占地，打开的盖子不扩张碰撞。提示、读条、物品可见性与拾取共用最近点和视线检查。普通补给箱保留中心距离。移除 M18 和 M19 四处重叠的静态摆设后，静态实例数变为 1,361，自动通过 1,332，29 个保留原判定。
2. **草丛与帘幕**。对 32 张有隐蔽区的地图生成 275 份位图，按贴图旋转和透明度判定人物中心。修正 M31 至 M34 的绘制图层，排除 M08 鸟居和 M12 装饰船。客户端淡出、雷达与巡检共用位图。详见[烘焙工具](../server/cmd/bake-colliders/README.md)。
3. **指挥中心**。保留 M05 地面贴图和八角房型，以地图中心为原点将八门半径从 20.2 米调整到 17.6 米。四角暗房边长从 22 米调整到 24.4 米，贴合地面金属边界。同步房间区域、门禁、密码箱、机柜、物资点和场景清单。斜门传递四个顶点，关闭时按门扇遮挡，打开时保持道路畅通。

### 复验

- `go run -C server ./cmd/bake-colliders -all -check` 校验静态轮廓和隐蔽位图。更换草丛图片或调整旋转后须重新烘焙。家具大小由目录配置，更换素材时单独校准可见边界。
- `go test -C server -count=1 ./internal/engine -run 'TestScene|TestBakedDoorClearance|TestWallVision'` 检查跨边界隐蔽、家具交互、隔墙中断、106 个门洞和 M05 中央闭门时的 720 条径向视线。M18 茶摊和 M21 武装柜曾阻碍开门通行，已重新摆放并通过复测。
- `node --test client/tests/*.test.mjs` 与 `powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1` 通过。另用 Chrome 加载全图检查快照与客户端渲染模块，逐一核对 86 个家具显示尺寸、275 处掩体内外透明度和 M05 的 20 扇门。该项为离线渲染检查，不覆盖多人实战。

### 指挥中心底图复核

- 按 `m05_ground_base.png` 核对通路。四边各有一处环面入口，中央大厅只接东西两座横桥和四座斜桥。四角暗房仍可进入，房内物资、密码箱和机柜保持原位。大厅正北、正南原有的两扇门直对深坑，已改成连续舱壁。当前 M05 共 18 扇门，其中中央 6 扇。
- `bld.m05.perimeter` 在四个方向复用 `room.m05.perimeter_gate`，补齐暗房至出口的外墙和入口两侧短墙。每个入口净宽约 11.6 米。墙体通过预制体逐级展开，服务端碰撞由贴图重新烘焙，M05 的 78 个静态实例全部通过，共 122 块。
- `m05_command.json` 以 14 个凸多边形覆盖六处深坑及其边沿，以 8 条矩形封闭墙外夹层。地形类型 `void` 禁止移动、出生、传送、NPC、物品和陷阱刷新，允许视线和射击通过。客户端补齐静态地形跨帧缓存，切换地图时清空，预测、巡检和雷达使用同一轮廓。
- `TestSceneM05Perimeter` 以 5 厘米间距检查四边跨界与墙体遮挡，另以角色移动穿过各出口。`TestSceneM05BridgesAndPits` 覆盖桥面、暗房、坑沿和跨坑射线。35 张主图的 104 个门洞检查、全图烘焙校验、客户端 6 项测试和统一验证通过。
- 本地 8080 服务返回的 18 扇门与巡检快照逐一对齐。全开门后，以 0.45 米角色半径在 540 × 540 网格上对比客户端与服务端碰撞函数，291,600 个采样点的判定全部一致，174,264 个可站立点全部连通。另用客户端预测器走过四个跨界口和六座桥。以上为离线采样及本地服务检查，未覆盖多人实战。

## 总进度快照

| 阶段 | 范围 | 状态 | 关键证据 / 锚点 |
|---|---|---|---|
| 美术底模 & 资产 | `35/35` 表分支（`b0`）`581/581` 素材；7 图水体 `alpha=0` 挖孔；`m08/m09/m14` 去树重绘；`m14` 南侧双楼梯打通 | ✅ 完成 | `m08` `alpha0=33075`、`1.16×/1.06×`；`m09` `1.02×/1.07×`；`m14` `0.92×/0.69×` |
| 碰撞与门禁底座 | 高/低掩体与玻璃/铁栅判定、三份权威目录（`176/439/23`）、`[F]` 开关门与 `m32` 中控联控 | ✅ 完成 | `judge_collision.go`、`containers.json`、`map_props.json`、`devices.json`、`doors_runtime.go` |
| 水域/林冠/35 图骨架 | `TerrainZone` 服务端减速/视野衰减、`waterPass.ts`、`canopyPass.ts`、35 张 `b0` 模板 `90×90` 布局（168 容器 / 53 设备含补装门禁 / 37 林冠） | ✅ 完成 | `judge_terrain.go`、`flagship_templates_test.go`、`TestAll35TemplatesRolloutInvariants` |
| 底模直出 & 首批设备脚本 | `groundBasePass.ts`、`ambientFxPass.ts`（`m24`/`m28`/`m17`）、`judge_devices.go`、`device_scripts.go`（贩卖机/`SCP-294`/终端/密码箱/PC/篝三态/英灵殿圣坛） | ✅ 完成 | `device_scripts_test.go` |
| **Phase 1+（修复水体/旧图层/墙体/植物/m12/m21）** | `waterPass.ts` 全屏无缝底水 + 隐藏旧 `groundTiling`/`gridGfx`；`spawns.go` 全量水域禁刷（含岸沿边距）；`wallAssetMap.ts`（28 墙）/ `bushAssetMap.ts`（全量草/帘/纱/花丛）；`m12`/`m21` 对齐 `process_and_compose` 设计稿；`m25/m27/m29/m30` 补入室内地板 | ✅ 完成 + 实机通过 | `verify.ps1` **12/12 PASS**；Chrome 实机复验 `m12`/`m21`/`m07`（**0** `/assets/` 404，**0** 警告，**0** 水中道具，`TestNoLootChestOrTrapInWater` 全绿） |
| **ExactScenePass（35 图原画逐像素还原 + 清除旧资产）** | `capture_exact_layouts.py`（UV 裁切 + 环面去重 + `_paste_wall_seg`/`_paste_rot_strip` + `_place_flush` 旋转后缩放修正）产出全部 **35/35** `client/public/assets/scene_layouts/*.json`；`exactScenePass.ts` 接入渲染栈（`scale.set` 防 PixiJS v8 旋转失真 + `cache: 'no-cache'` 破除 7 天缓存）；`fogPass.ts` 跳过 `wallCapGfx` 线框；`doorDevicePass.ts` 同步 `scale.set` 并对已还原地标去重；`ambientFxPass.ts` 对齐 `m17` 风机 `(66.09, 64.86)` / `17.4m`；`NeoLeftNearby.vue` 同步真实容器名；同步 5 个设备模板坐标（`m00/m02/m05/m11/m19`）；**删除 35 个旧版非 `mXX` 地图资产 PNG** | ✅ 完成 + 实机通过 | `verify.ps1` **12/12 PASS** + 终版构建 `index-CucOAATq.js` + `eslint src` 全绿；Chrome 实机复验 `m12`/`m21`/`m07`/`m08`/`m17`/`m32`（**0** 错误，**0** 警告，**0/161** 失败请求，**0** `/assets/` 404） |
| **全照亮巡检 API & 35 图全面审查** | 新增 `judge_inspect.go` / `inspect_zone.go` / `dev_inspect_api.go` / `inspectOverlay.ts` / `DevMapInspect.vue`；`handler.go` 管理端 `/assets/*` 无遮蔽回退；`middleware.go` 对 `scene_layouts/` 强制 `no-cache`；批量抓取全部 **42/42** 全照亮 `clean` + `overlay` PNG 至 `scratch/inspect_shots/` | ✅ 完成 + 审查报告已产出 | `verify.ps1` **12/12 PASS**；Chrome 批量巡检 **42/42 成功、0 失败、0/831 HTTP ≥400**；定量盘点与逐图分类报告已出具 |
| **长期治理规范与环境切换** | 定稿 [map_entity_and_asset_governance.md](./map_entity_and_asset_governance.md)（四级嵌套 Prefab：`L1 原子件 → L2 房屋单元 → L3 建筑整体 → L4 地图`、先组装后可选生 L3 `buildingSkin` + IoU 验收、9 项语义区域属性、三级工坊规格与 S1→S3→P2 路线）；服务运行于 `:8080` + `127.0.0.1:9090` 并挂载旧用户库 `server/dts2d.db` | ✅ 已定稿 | `docs/README.md` 已同步 |
| **Stage S1（Schema v2 + 房间壳工坊 + V2 装配工坊） & `m12`/`m10` 底模边框修复** | 修复 `m12_ground_base.png` 四边 5px 青绿实心边框与 `m10_ground_base.png` 上下 4px 玄武岩边条；落地 `room_shells.go` / `judge_zones.go` / `compile_template.go`、`spawns.go` 语义区禁刷、`TestM2NpcStageSpawningAndEvolution` 确定性修复、`dev_room_shells_api.go`（`/api/dev/room-shells*` + `/api/dev/assets/list` + `409` 引用删除拦截）、`dev_templates_api.go` 原子热重载、`middleware.go` `assets/room_shells/` `no-cache`、`DevRoomShellEditor.vue` 与 `DevMapWorkshopV2.vue`（均接入 `AdminDevStudioView.vue`） | ✅ 完成 + 全绿验证 | `verify.ps1` **12/12 PASS**（`index-CCIaRbYz.js` / `admin-DtSG6x8V.js`）；`m12`/`m10` 边沿像素全清；`:8080` + `127.0.0.1:9090` 挂载 `server/dts2d.db` 运行中 |
| **Phase 2（`#41` + Rules #11/#12）** | `ground_hidden`（隐藏名/零浮空/零光圈/≥10m 间距 + `m32` 浮云锁 SCP 脚底）、`maxPerContainer: 1`、`loot_pools_global.json`（6 池 515 条）、`m00` 煤气罐改标 `ground_forced` | ✅ 核心落地 | `hidden_loot.go`、`hidden_loot_test.go`、`judge_loot.go`、`containers.go` |
| **Phase 3（`#26` / `#36`）** | `trap_hazard` / `defense_node` 触发与冷却、8 类地图 `events[]` 运行时激活、7 张有墙地图补装 14 扇可开关门禁 | ✅ 核心落地 | `judge_hazards.go`、`device_hazards.go`、`device_hazards_test.go` |
| **Phase 4（`#35` / `#36`）** | `setpieces/` 2 个样板 + `ExpandSetpiece` 旋转展开器、在线禁用 `ID%4` 静默兜底、`/api/dev/templates` 强类型 API | ✅ 后端完成 | `config/setpieces.go`、`setpieces_test.go`、`lobby/dev_templates_api.go`、`engine/sim.go` |

---

## 实机阻塞与后续待收口清单（诚实留档）

### ✅ ExactScenePass 终版 Chrome 实机验收已通过（`index-CucOAATq.js`）
- 当时用于实机复验的临时 `http://127.0.0.1:18080`（管理端 `http://127.0.0.1:19090`，临时库 `scratch/verify_phase1.db`）已随 `v0.2.0-beta.8` 收口退役清理，不再保持运行。
- 复验结果：**0** 控制台错误、**0** 警告、**0/161**（累计含 `m12/m17/m32` 轮次 `0/231`）HTTP ≥400 失败、**0** `/assets/` 或 `/assets/scene_layouts/` 404。
- 实机亮点：
  - **`m21` 圣Gradius学园**：SE 停机坪角竖向战术绿篱（`prop_m21_academy_tactical_hedge.png`）已精准还原为竖向锐利比例（根因是 PixiJS v8 `width/height` 旋转矩阵反算 + 服务端 `max-age=604800` 缓存，现已双修），零白框、零双墙。
  - **`m12` 夏之镇**：海堤护栏分段清晰无拉伸，木栈桥/台阶/榻榻米/海岸屋墙体与窗框对齐无白框，无旧棕色棋盘格，道具全在陆地。
  - **`m17` 常磐台中学**：三叶风力涡轮机转子居中贴合塔座，零白框压盖。
  - **`m32` SCP研究设施**：120 段实体重型防爆墙（含八角中控室 45° 斜墙）、20 段排水沟、竖向防爆门、八角酸蚀格栅坑与角堡全部锐利呈现，零空心青框。
  - **`m07` 清水池 / `m08` 白穗神社**：动态焦散水波被弧形池沿精准裁切，冰斑贴花与鸟居/木廊/容器贴图完整。
- **已清除 35 个旧版非 `mXX` 地图资产 PNG**（`tiles/` 10 个 + `props/` 23 个 + 根目录 `ground_moonless.png` / `prop_cover_crate.png`）；仅保留仍用于运行时的 2 个通用非 `mXX` 图标：`client/public/assets/prop_chest_supply.png`（溢出/补给箱兜底）与 `client/public/assets/props/prop_corpse.png`（尸体图标）。
- **留档细节（如实披露）**：`/img/f_0.gif` 旧头像文件本身为噪点灰块（非 404）；`m04_solaris.json` 保留前序生成的有效清单（因 `process_and_compose_m04_v2.py` 预览引用已删除的 `water_pond_tile.png`，后续若重跑该脚本需改指向 `m04_colloidal_ocean.png`）。

### 仍保留在日志中的长尾待办
1. **其余 `m00..m11, m13..m20` 服务端物理碰撞体精确校准**：✅ 已闭环（`#42`，`bake-colliders` 覆盖 35/35 主图 1,415 实例 / 5,690 凸块 + 275 草丛位图 + 576 遮光段）。
2. **服务端静态缓存策略优化（可选）**：✅ 已闭环（`middleware.go` 已对 `scene_layouts/` 与 `room_shells/` 下发 `no-cache`）。
3. **35 张 `b0` 模板 `itemSpawns[]` 全量迁移至 `lootPools[]`（`#41` 尾项）**：✅ 已闭环（`#37~#41`，`04e07bf` 已完成 34/35 主图迁移与 7 套 `b1` 语义归一）。
4. **`DevMapEditor.vue` 前端可视化升级（`#35`）**：后端 `/api/dev/templates` 已上线（强类型、原子写盘、校验）；前端仍待切换为按 `templateId` 浏览/摆放 `setpieces[]`、`devices[]` 与 `containers[]`。
5. **地块级室内判定（Rule #10）、特殊地标与 7 套里分支（`b1`）DLC**：基于 `floor_*` 地块的动态 `weatherExposure`、索拉利斯太空车/神社赛钱箱/怪潮警报器、以及 7 套 `b1` DLC 制作。
6. **API 文档同步**：已完成——已补登 `/api/dev/templates` 与 `/api/dev/templates/{templateId}` 至 [dts2d_api_catalog.md](./dts2d_api_catalog.md)。

---

## 本轮改动与校验记录

- **ExactScenePass & 清理旧版资产**：`scratch/capture_exact_layouts.py`、`client/public/assets/scene_layouts/*.json`（35 份）、`client/src/game/configCache.ts`、`client/src/game/assets.ts`、`client/src/game/renderer.ts`、`client/src/game/renderer/exactScenePass.ts`、`client/src/game/renderer/staticWorldPass.ts`、`client/src/game/renderer/groundBasePass.ts`、`client/src/game/renderer/canopyPass.ts`、`client/src/game/renderer/waterPass.ts`、`client/src/game/renderer/ambientFxPass.ts`、`client/src/game/renderer/fogPass.ts`、`client/src/game/renderer/doorDevicePass.ts`、`client/src/components/neo/NeoLeftNearby.vue`、`server/data/map_templates/{m00_moonless_shadow,m02_rf_school,m05_command,m11_anti_angel_hq,m19_pokecenter}.json`
- **统一验证门禁**：`powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1` → **12/12 `ALL VERIFICATION GATES PASSED`（exit 0，`index-BTmG96g2.js`）**；其后仅改动前端渲染/缓存三文件并均通过 `npm --prefix client run build`（`index-CucOAATq.js`）+ `npm --prefix client run lint`（exit 0）+ Chrome 实机全绿复验。
- **2026-12-23（`m12`/`m10` 底模边框修复 + Stage S1 落地）**：
  - 修复 `client/public/assets/tiles/m12_ground_base.png` 四边 5px 不透明青绿边框（保留陆地行 `112..908`）与 `m10_ground_base.png` 上下 4px 跨河玄武岩边条；同步排查确认截图左半棕灰棋盘格为旧版已删除 `ground_school_urban.png` 的浏览器缓存画面（提示强制刷新 `Ctrl+Shift+R`）。
  - 完成 Stage S1：`server/internal/config/{room_shells,room_shells_test,types,loader,map_templates}.go`、`server/internal/engine/{judge_zones,judge_zones_test,compile_template,world_types,sim,inspect_zone,spawns,sim_test}.go`、`server/internal/protocol/{http_admin_dev,contract_test}.go`、`server/internal/lobby/{dev_room_shells_api,dev_room_shells_api_test,dev_templates_api,handler,middleware}.go`、`client/src/admin/{types,api}.ts`、`client/src/admin/dev/{workshopConstants,workshopCanvas,DevRoomShellEditor,DevMapWorkshopV2}.vue/.ts`、`client/src/admin/views/AdminDevStudioView.vue`、`docs/dts2d_api_catalog.md`。
  - 校验：`powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1` → **12/12 `ALL VERIFICATION GATES PASSED`**（`index-CCIaRbYz.js` / `admin-DtSG6x8V.js`，`dts2d-server.exe` 已停旧重编并在 `:8080` + `127.0.0.1:9090` 挂载 `server/dts2d.db` 恢复运行）。
- **2026-12-23（35 图资产全量审计 + 11 张 L0 底模去墙重绘 + 缺失 L1 原子件 + 首批 5 栋 L1→L2→L3 小屋预制体）**：
  - 完成 `35/35` 概念图、`115` 瓦片、`559` 道具量化审计（`0` 损坏 / `0` 无透明通道 / `0` 4px 边沿泄漏）；目视分级 `24` 张纯净 L0 + `11` 张烘焙墙/建筑/木台 L0。
  - 调用 `gpt-image-2.6-sunburst` 双候选重绘全部 **11** 张脏 L0 底模（`m21`/`m11`/`m17`/`m19`/`m18`/`m20`/`m14`/`m16`/`m15`/`m08`/`m13`），原图备份至 `scratch/art_gen/backups/pre_clean_l0/`；`m08`/`m13`/`m15` 精确保留原 `alpha=0` 水体镂空，`m11`/`m18`/`m19` 改选无跨角染色的原始候选；已部署至 `client/public/assets/tiles/` 与 `terrains/`。
  - 生成 **16** 个缺失 L1 模块化原子件（`m25`/`m27`/`m29` 转角墙、`m21` 端柱、`m12`/`m03` 窗墙、`m21`/`m16`/`m12`/`m03`/`m25` 5 套开关双态门），按 `64 px/m` 紧裁边入库 `client/public/assets/{walls,devices,containers}/`（保留旧 `props/` 零破坏；`m21` 双态门 `bbox_iou=0.9857`）。
  - 落地四级嵌套 Prefab Go 底座 `server/internal/config/{prefabs,prefabs_test}.go`、`server/internal/engine/prefab_parity_test.go`（校验 `ActorRadius=0.45` → 最小门洞净宽 `2.20m`、容器防嵌墙、L2/L3 仅限 `90°` 旋转、可选 `buildingSkin` `IoU>=0.80` 门禁及 `placement/room/part` 路径式展开）。
  - 装配首批 **5** 栋底向上 L1→L2→L3 建筑（`35` atoms / `6` rooms / `5` buildings：`m16` 护林员木屋、`m12` 海滨民居小屋、`m03` 雪镇木屋商店、`m25` 妖精林间小屋、`m21` 双间共墙军械宿舍楼），并通过 `render_prefab_overlays.py` 独立 `32 px/m` 贴图+碰撞叠图验收（`prefab_huts_l2_l3_overlay.png`）。
- **2026-12-24（圣Gradius `m21` 斜角/非方形整墙边框 `L3 buildingSkin` A/B 实验）**：
  - 将 `server/internal/config/prefabs.go` 的 `ValidateRoomDef` 防嵌墙检测升级为精确旋转 OBB（含 45° 斜墙单测），并在 `TestRealPrefabsDirectoryAndAssetsExist` 中补齐启用 `buildingSkin` 的磁盘资产存在校验。
  - 运行 `scratch/art_gen/exp_chamfer_whole_wall.py` 对比 **A1（纯空心整墙边框，内外全透明）** 与 **A2（墙体+室内地板整壳，外透明）**，在严格未裁切预掩膜指标下全部 **3/3 栋通过门禁**（`aligned_wall_iou >= 0.80`、`intLeak < 5%`、`doorBlk < 10%`）：
    - `bld.m21.north_barracks_chamfer`：`A1 c2` `raw=0.4723` / **`aligned=0.9222`**、`intLeak=2.73%`、`doorBlk=3.84%`；`A2 fpIoU=0.9712`。
    - `bld.m21.ne_diagonal_hangar`（含 45° 斜向 `2.4m` 防爆门洞）：`A1 c1` `raw=0.9134` / **`aligned=0.9228`**、`intLeak=2.03%`、`doorBlk=4.61%`；`A2 fpIoU=0.9862`。
    - `bld.m21.sw_dorm_chamfer`：`A1 c5`（收紧边界提示词重试）`raw=0.2360` / **`aligned=0.8551`**、`intLeak=4.60%`、`doorBlk=4.40%`；`A2 fpIoU=0.9782`。
  - 3 张达标 A1 空心整墙皮肤已按 `64 px/m` 入库 `client/public/assets/building_skins/`，并在 `server/data/prefabs/` 注册对应斜墙原子、L2 单元与启用 `buildingSkin` 的 L3 建筑（`go vet ./...` 与 `go test -count=1 ./internal/config/...` 全绿）。
- **2026-12-24（`m00` 无月之影 四级格式重装 + L4 引擎编译器打通 + 全量资产分类）**：
  - 打通 Go 端 L4 `Buildings[]` / `OutdoorEntities[]` 展开管道：`server/internal/config/{prefabs,prefabs_test,map_templates}.go`、`server/internal/engine/{compile_template,compile_template_test}.go`（修复门原子件不得重复写入静态障碍墙的问题）。
  - 补生并过门禁入库 `m00` 缺失素材：`door_m00_void_gate_{closed,open}.png`（`bbox_iou=0.929`）、`wall_m00_diag_monolith_barrier.png`、`prop_m00_shadow_bush_v{2,3}.png`、`prop_m00_void_rubble_cover_v2.png`；`bld_m00_north_sanctum` A1 整墙试验 `IoU=0.587` 未过门禁，按铁律 #3 主动改用模块化 L1 黑曜石墙拼装。
  - 将全部 `m00` 贴图按铁律 #5 分类规整至 `client/public/assets/{terrains,tiles,walls,devices,containers,props}/`（紧裁边 `<=4px`）。
  - 重建 `m00` 四级定义：`server/data/prefabs/`（19 atoms / 2 rooms / 2 buildings，东西两侧 C 形掩体共用 `bld.m00.tactical_alcove` `0°/180°` 旋转复用），重写 `server/data/map_templates/m00_moonless_shadow.json`（`schemaVersion: 2`，清除 4 组空气墙与 2 扇浮空 `m05` 门，补齐北侧圣殿/斜角防爆护盾/C 形回廊/双语义安全区），并由单一真相源编译 `client/public/assets/scene_layouts/m00_moonless_shadow.json`（`88` items）；`m00_v2_four_level_review.png` 4 宫格验收通过。
- **2026-12-24（`m00` v3 高对比度重装 + `m01`–`m05` 批量四级重装、A1 整墙与资产全量分类）**：
  - `m00`：`doorDevicePass.ts` 补登全部 6 套新 L1 双态门及设备贴图（彻底消除实机纯色回退框）；重绘高对比度银灰黑曜石厚墙（`2.0m`）、双态虚空滑门（`IoU=0.9658`）与横版军械柜（`IoU=0.9808`），重出零调试框纯实图 `m00_v3_pure_art_review.png`。
  - `m01`–`m05`：补生 `m01`/`m02` 双态门（`m01 IoU=0.9665`）、多变体树/灌木（`v2`/`v3`）、`m04` 圆形研究平台甲板；**7 套斜角/八角 A1 空心整墙皮肤中 6 套严格过门禁（`IoU 0.873–0.956`）**：`bld_m01_corner_lab`（`0.9201`）、`bld_m01_se_ruin_outpost`（`0.9127`）、`bld_m02_nw_classroom`（`0.8854`）、`bld_m02_sw_clubroom`（`0.9559`）、`bld_m03_chamfer_shop`（`0.8733`，3× 复用）、`bld_m05_corner_darkroom`（`0.8970`，4× 复用）；`bld_m05_central_octagon`（`0.6966`）自动回退至 L1 模块化装甲墙体。
  - 全量分类 `m01`–`m05` 贴图至 `client/public/assets/{terrains,tiles,walls,devices,containers,props,building_skins}/`，紧裁边桥面并裁剪 45° 斜角室内地板补丁（零溢出）；消除 `m03`/`m05` 旧 `devices[]` 重复门禁；全部 6 张四级地图（`m00`–`m05`）通过 `TestRealM00ToM05FourLevelInspectZeroErrors`（**`errors=0, warns=0, issues=[]`**）。
  - 验证：`gofmt`、`go vet ./...`、`config`/`engine` 测试、`npm --prefix client run build`（`index-D6Mj0UYp.js` / `admin-Bk9Vhd5I.js`）与 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`。
- **2026-12-24（`m06`–`m10` 批量四级重装、A1 整墙壳、环面修复与 demo 水域禁刷修复）**：
  - `m06`–`m10`（梦幻馆、清水池、白穗神社、墓地、麦斯克林）重写为四级 Prefab（`schemaVersion: 2`），同步编译 `client/public/assets/scene_layouts/*.json`（`24`/`23`/`39`/`20`/`13` items）并全量分类贴图至 `client/public/assets/{terrains,tiles,walls,devices,containers,props,building_skins}/`。
  - **3/3 A1 空心整墙壳严格过门禁**：`bld_m06_corner_wing`（`IoU=0.9038`，`intLeak=1.92%`，`doorBlk=0.00%`，`4×` 旋转复用）、`bld_m07_corner_pavilion`（`IoU=0.8952`，`intLeak=0.85%`，`doorBlk=8.19%`，`2×` 复用）、`bld_m07_sw_gazebo`（`IoU=0.9228`，`intLeak=0.00%`，`doorBlk=2.35%`）；新增 **14** 张多变体植被/道具 PNG 及 **3** 块斜角/八角裁切室内地板（`floor_m06_corner_wing`、`floor_m07_corner_pavilion`、`floor_m07_sw_gazebo`）；`doorDevicePass.ts` 同步更新 `landmark.m06.wrought_iron_gate` 并补登 `prop.m06.youkai_ward_node` 与 `prop.m09.pitfall_rune_tile`。
  - **环面接缝修复与验证**：修复 `m08`（`(1.78, 1.55) → (0.0, 0.0)`，精确保留 `33075` `alpha=0` 水体像素）与 `m10`（`(1.57, 1.13) → (1.09, 0.0)`，精确保留 `108594` `alpha=0` 水体像素）底模接缝；总成后 2×2 环面平铺与 50% 滚动 X-Ray 接缝比全 `< 1.0×`（`m06 0.33/0.33`、`m07 0.37/0.36`、`m08 0.04/0.04`、`m09 0.93/0.95`、`m10 0.43/0.05`）；`m10` 两座残骸栈桥对齐实测 `alpha=0` 河道中心 `(36.2, 20.0)` 与 `(55.2, 65.0)`。
  - **引擎修复**：`TestRealM00ToM10FourLevelInspectZeroErrors` 捕获 `m10_mesklin` demo 模式 5 处 `item_in_water`；修复 `server/internal/engine/sim.go` `seedMapPoolsLocked`（第 `263`/`278` 行）补齐 `pointNearNoSpawnTerrain(z, lx, ly, 1.0) || JudgeSpawnBlockedByZone(z.ZoneRegions, lx, ly, false)`；重编 `server/bin/dts2d-server.exe`。
  - **验证**：`gofmt -l internal/`、`go vet ./...`、`TestRealM00ToM10FourLevelInspectZeroErrors`（**11/11 `errors=0, warns=0, issues=[]`**）、`TestAll35TemplatesRolloutInvariants`、`TestNoLootChestOrTrapInWater`、`TestPrefabActorRadiusParity`、`TestM2NpcStageSpawningAndEvolution`、`npm --prefix client run build`（`index-_3dzXn8y.js` / `admin-l72L4Fys.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`（挂载 `server/dts2d.db`）。
- **2026-12-24（`m06`–`m10` 装饰细节打磨与 Rule #17 `L4` 树冠分离）**：
  - 引擎与布局编译器分离高树冠（`L4 canopy`，重叠渐隐、不当潜行草丛）与低灌木（`L3 bush`）：`server/internal/config/prefabs.go`、`scratch/art_gen/compile_l4_scene_layout.py`。
  - 通过 `scratch/art_gen/gen_m06_m10_decor.py` 新生 **17** 个定制透明装饰贴图 + **1** 张程序化棋盘格走廊条 `floor_m06_corridor_strip.png`（全数 QA 检视零底色框）：`m06` 红绒餐桌/碎砖残片/木箱花圃/斜走廊；`m07` 断柱/大理石花瓮；`m08` 双变体雪松树冠/神龛祭坛/绘马架/透明锦鲤莲叶池面；`m09` 苔藓石棺/残破石墙/散骨贴花/金色烛台祭坛；`m10` 锯齿玄武岩簇/坠毁残骸拖痕/远征雪橇架。
  - 重装 `m06`–`m10`：`scene_layouts` 增至 **`57`/`51`/`74`/`63`/`47` 项**（`m06` 4 条斜走廊接通广场并挪开十字大道矮墙；`m07` 8 把弧形长椅+8 路灯+12 绿篱+4 花瓮+3 断柱；`m08` 16 雪松+4 樱树高冠+锦鲤池面+祭坛/绘马/8 灯笼；`m09` 6 石棺+14 墓碑+5 残墙+3 铁栅+4 金烛祭坛+8 枯橡+10 荆棘；`m10` 残骸拖痕+双雪橇架+8 玄武岩簇+12 晶簇+14 地衣）。
  - 环面接缝再验证全优：`m06 0.30/0.30`、`m07 0.36/0.35`、`m08 0.03/0.03`、`m09 0.84/0.85`、`m10 0.40/0.05`；`gofmt`、`go vet`、`TestRealM00ToM10FourLevelInspectZeroErrors`（**11/11 `errors=0, warns=0, issues=[]`**，`m08 bushes=13`）、`go build`、`npm --prefix client run build`（`index-_3dzXn8y.js` / `admin-l72L4Fys.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`。
- **2026-12-24（`m11`–`m15` 批量四级重装、高密度装饰与环面修复）**：
  - 修复底模环面接缝（保留全部 `alpha=0` 水体像素）：`m11` `(2.81,3.52)→(0.0,0.0)`、`m12` `(0.0,1.25)→(0.0,0.6)`（`240705` px）、`m14` `(1.2,1.06)→(0.0,0.0)`、`m15` `(1.07,0.99)→(0.0,0.0)`（`109214` px）；`m13` 原 `0.0/0.0`（`15660` px）直拷 `terrains/`。
  - 生成 **33** 张素材（含 2 套紧裁边双态滑门：`door_m11_office_door` `bbox_iou=1.0000`、`door_m14_school_door` `bbox_iou=0.9737`；12 个植被/岩簇变体；17 个概念图定制装饰）并紧裁边 `m11`–`m15` 既有墙/桥/栈桥/台阶/家具，归档至 `client/public/assets/{terrains,tiles,walls,devices,containers,props}/`。
  - 重建 `m11`–`m15` 四级 Prefab（`schemaVersion: 2`）与 `scene_layouts`（`88`/`80`/`52`/`82`/`85` 项）：`m11` 精确对齐 7 色块 5 室+贴边外墙收口+4 门防侵入踏板；`m12` 双段南木栈桥直通海堤至海面+去除 `groundBasePass.ts` 旧栈桥补丁（单真相源）+ 移除 `devices[]` 重复门；`m13` 保留 NE 脱水池干岸卷轴/水滴残骸+巨型单摆+SW 撞击坑+雷达残骸；`m14` 保持南北直道畅通、双贩卖机贴教室南外墙、仅留南侧 2 座可行台阶、课桌/熊玩偶书架/病床/刨冰摊/车棚；`m15` 风神湖双莲旋叠加+木桥+4 御柱+主拜殿分离注连绳帘与祭坛+绀青地毯+18 高山雪松高冠。
  - `doorDevicePass.ts` 补登 `device.m11.office_door`/`device.m14.school_door`/`prop.m11.booby_trap_plate` 并更新 `m11`/`m12` 设备路径至 `/assets/devices/`；`compile_template_test.go` 扩展为 `TestRealM00ToM15FourLevelInspectZeroErrors`（**16/16 全部 `errors=0, warns=0, issues=[]`**）。
  - 环面总成接缝比：`m11 0.02/0.44`、`m12 0.73/0.42`、`m13 0.04/0.05`、`m14 0.03/0.04`、`m15 0.04/0.04`；`gofmt`、`go vet`、`config`/`engine` 测试、`npm --prefix client run build`（`index-Bwu8WP6g.js` / `admin-BUHrAgam.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`。
- **2026-12-24（`m16`–`m20` 批量四级重装、A1 整墙壳、风机居中与 `m19` 病床/双室修复）**：
  - 修复底模环面接缝（全部 `alpha=0` 计数 `0`）：`m16` `(0.71,0.73)→(0.0,0.0)`、`m17` `(0.88,0.62)→(0.0,0.0)`、`m18` `(1.03,0.94)→(0.0,0.0)`、`m19` `(4.46,4.45)→(0.0,0.0)`（外墙下方 `16px` 珊瑚红边缘带收口青砖象限，走廊开口余弦过渡）、`m20` `(1.03,0.75)→(0.0,0.0)`。
  - 资产与门禁：`m17` 风机扇叶经 `distance_transform_edt` 最大内切圆纠偏 `(+1, 0)` 像素，轮毂死锁 `(128,128)` 且底座严丝对齐 `ambientFxPass.ts` `(66.09, 64.86)`；生成 4 套双态门（联合外接框 tight-fit 至 `256×96`）：`m17_academy_door`（`IoU=0.9251`）、`m18_showa_door`（`0.8037`）、`m19_auto_glass_door` v2（`0.9608`，中央完全透明 `alpha=0`）、`m20_town_door`（`0.9075`）；生成/重绘 **27** 张概念图风格道具（含重绘 `m19` 病床、浅青隔帘、冷冻柜、六槽治疗机台及新增手术台/长凳）；**5/8 A1 空心整墙壳过门禁**（`bld_m17_ne_lab=0.9175`、`bld_m17_se_turbine=0.8065`、`bld_m18_se_showroom=0.8962`、`bld_m19_ne_wing=0.8115`、`bld_m19_se_wing=0.8416`），其余 3 栋（`m18_sw_diner`、`m19_nw_wing`、`m19_sw_wing`）干净回退模块化 L1 斜角墙；紧裁边 53 张既有资产（跳过风机扇叶与整墙壳）。
  - 重建 `m16`–`m20` 四级 Prefab（`schemaVersion: 2`）与 `scene_layouts`（`91`/`84`/`104`/`87`/`81` 项），全量遵守 Rule #17（`L4` 树冠与 `L3` 潜行草丛分离）：`m16` 双木屋陈设+篝火长凳+SW 栅栏迷宫+苹果树与蘑菇倒木；`m17` 实验室线圈/核心舱/控制台+风机庭院+SW 玫瑰花坛迷宫+交错收窄边缘绿篱；`m18` NW 双昭和铺货架+复古咖啡馆+秋日公园推车+SE 展厅起居组/薄荷冰箱+错落秋枫高冠；`m19` 精灵球徽章+六槽治疗台/PC 终端+NW 更衣冷库+NE 药房+SW 青砖手术室+SE 病房与 **2 间东侧副室宽敞 `3.4m` 开口（零封死）** 并移除顶层重复门 `m19_glass_nw`/`ne`；`m20` 古河面包店砖窑/柜台/双面包架+樱丘双石阶+棒球场 **3 段式斜角铁丝护网（0°/45°/90°）**+本垒板/球棒桶+座钟+团子铺三排货架。
  - `doorDevicePass.ts` 补登 `device.m17.{academy_door,academy_gate}`、`device.m18.showa_door`、`device.m19.{auto_glass_door,outer_glass_door}`（及更新 `prop.m19.auto_glass_door`）、`device.m20.town_door`、`prop.m16.bear_trap`、`prop.m17.academy_defense_node`、`landmark.m19.pc_link_terminal`；`compile_template_test.go` 扩展至 `TestRealM00ToM20FourLevelInspectZeroErrors`（**21/21 全部 `errors=0, warns=0, issues=[]`**，修复 `room.m17.se_turbine_main` 未知标签 `outdoor_courtyard→no_trap_spawn`、`m17_def_se` 与 `m19_ctr_2` 两处重合偏移）。
  - 环面总成接缝比：`m16 0.03/0.04`、`m17 0.09/0.04`、`m18 0.04/0.03`、`m19 0.35/0.36`、`m20 0.04/0.04`；`gofmt -l internal/`、`go vet ./...`、全部 engine 测试、`npm --prefix client run build`（`index-CIjGY0Sp.js` / `admin-BkvMwtma.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`（保留 `server/dts2d.db`）。注：`TestMapTemplatesIntegrity` 存在既有陈旧断言 `m07_clear_pool.Spatial.Obstacles==9`（未改动，非本批引入）。
- **2026-12-24（`m21`–`m25` 批量四级重装、A1 整墙壳 `1.45×` 复用与整数平铺 `tileMeters: 15` 环面消除）**：
  - 修复 5 张底模/平铺砖接缝（均 `alpha=0`）：`m21_ground_base` `(1.13,1.21)→(0.0,0.0)`、`m22_emerald_meadow_grass` `(1.06,0.98)→(0.0,0.0)`、`m23_desolate_snowfield` `(1.05,1.1)→(0.0,0.0)`、`m24_eternal_sky_mirror` `(0.89,0.9)→(0.0,0.0)`、`m25_fairy_glade_meadow` `(0.69,0.95)→(0.0,0.0)`。
  - 资产与复用：生成 **20** 张概念图风格透明道具（`m23_snow_ridge_curve` 发现白底后重绘为 `84.0%` 透明）并紧裁边 50 张既有资产（跳过 `building_skins/`）；完整保留既有试点 `bld.m21.*` / `bld.m25.fairy_cottage`，将 3 套已过门禁 A1 空心整墙壳（`ne_diagonal_hangar=0.9228`、`north_barracks_chamfer=0.9222`、`sw_dorm_chamfer=0.8551`）等比放大 `1.45×` 为 `bld.m21.*_v2` 并生成裁切双材质地板补丁（木+钢）。
  - **关键环面发现**：`m22`–`m25` 原 `tileMeters: 12 / 14` 无法整除 `90m` 导致 `m23`（`EW=1.38x`）/`m24`（`NS=1.10x/1.19x`）接缝错位；统一改为 **`tileMeters: 15`**（`90/15=6` 精确整除），同步更新 [`groundBasePass.ts`](../client/src/game/renderer/groundBasePass.ts) 并移除重复 `m21`/`m25` 旧地板覆盖项。
  - 重建 `m21`–`m25` 四级 Prefab（`schemaVersion: 2`）与 `scene_layouts`（`75`/`40`/`33`/`28`/`92` 项）：`m21` 八角停机坪精确对齐 `(44.96, 42.32)`+4 炮塔+红蓝集装箱+西机库/南地堡/双女武神舱；`m22` 起源巨树 `L4` 高冠+盘根+四季石祭坛（雪/樱/日/枫）+野餐毯/石凳；`m23` 碎裂时钟+坠毁飞艇+半埋齿轮/船壳/雪脊/薄雪覆盖+3 光玉祭坛；`m24` 永恒水镜漩涡/星阵+记忆书桌浮岛+断环之门+悬浮窗框/浮岛/星雾；`m25` 全息训练阵/3 信标/苔石矮墙/木人桩+秘药石台+4 座木屋糖果桌+6 营火，全部植被/树冠内缩 `>= 6.2m`。
  - `doorDevicePass.ts` 补登 `device.m21.blast_door_lg` 与 `prop.m21.defense_line_turret`；`compile_template_test.go` 扩展至 `TestRealM00ToM25FourLevelInspectZeroErrors`（**26/26 全部 `errors=0, warns=0, issues=[]`**）。
  - 环面总成接缝比：`m21 0.04/0.05`、`m22 0.27/0.19`、`m23 0.16/0.12`、`m24 0.15/0.08`、`m25 0.15/0.18`；`gofmt -l internal/`、`go vet ./...`、全部 config/engine/lobby（含 `TestDevInspectAPIAndAdminAssetFallback`）、`npm --prefix client run build`（`index-jgH-Mg7x.js` / `admin-COIq5Ok8.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`（保留 `server/dts2d.db`）。
- **2026-12-24（`m21` 增补掩体 + `m26`–`m30` 批量四级重装、A1 整墙壳与 `m29` 溪流元数据对齐）**：
  - `m21_st_gradius` 按反馈新增 **14** 处战术掩体（`scene_layouts` `75 → 89` 项，`obs=95`，环面接缝比 `NS=0.04x / EW=0.04x`），已更新纯美术对比审阅板。
  - 修复 6 张平铺砖/水体环面接缝至 `(0.0, 0.0)`：`m26_ochre_wasteland_dust`、`m27_ruined_mall_terrazzo`、`m28_fargo_ruined_floor`、`m29_kazamatsuri_moss_floor`、`m30_hangar_steel_grating`、`m29_forest_brook_water`。
  - 资产与门禁：生成 **18** 张概念图风格透明道具（`m26`×3、`m27`×4、`m28`×4、`m29`×4、`m30`×3；检出 `prop_m30_tactical_tech_crate.png` 白棋盘底后重绘为 `35.0%` 透明），紧裁边 60 张既有资产（跳过 `building_skins/`）；**3/3 A1 空心整墙壳过门禁**：`bld_m27_nw_planetarium_skin`（`iou=0.8295, leak=4.40%, db=3.79%`）、`bld_m27_se_wing_skin`（`iou=0.9361, leak=2.03%, db=2.96%`）、`bld_m28_corner_wing_skin`（`iou=0.9343, leak=1.65%, db=4.91%`，`0°/90°/180°/270°` 四角复用）。
  - 统一 `tileMeters: 15`（`90/15=6` 整数环面）并同步更新 [`groundBasePass.ts`](../client/src/game/renderer/groundBasePass.ts)（移除 `m27`/`m29`/`m30` 旧 `TEMPLATE_FLOOR_OVERLAYS` 覆盖项）；[`doorDevicePass.ts`](../client/src/game/renderer/doorDevicePass.ts) 补登 `device.m28.blast_door` 与 `device.m30.blast_door`。
  - 重建 `m26`–`m30` 四级 Prefab（`schemaVersion: 2`）与 `scene_layouts`（`49`/`53`/`37`/`50`/`72` 项），修复 `m29_kazamatsuri_forest` `spatial.scenery` 树冠元数据左上角越界（`m29_canopy_meta_4`），`TestWaterTemplatesTerrainZonesAndCanopies/m29_kazamatsuri_forest` 通过；`compile_template_test.go` 扩展至 `TestRealM00ToM30FourLevelInspectZeroErrors`（**31/31 全部 `errors=0, warns=0, issues=[]`**）。
  - 环面总成接缝比：`m26 0.14/0.14`、`m27 0.20/0.24`、`m28 0.06/0.06`、`m29 0.24/0.17`、`m30 0.18/0.09`；`gofmt -l internal/`、`go vet ./...`、`TestValidateAtomRoomBuildingAndExpand`、`TestCompileTemplateV2FourLevelExpandsWithoutDoorDuplication`、`TestAll35TemplatesRolloutInvariants`、`TestNoLootChestOrTrapInWater`、`TestPrefabActorRadiusParity`、`TestDevInspectAPIAndAdminAssetFallback`、`npm --prefix client run build`（`index-Dvo-YeMg.js` / `admin-BXdyp3Iy.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`（`player_healthz=200 admin_healthz=200`，保留 `server/dts2d.db`）。注：未触碰既有非本批断言 `TestWaterTemplatesTerrainZonesAndCanopies/{m08_shiraho_shrine,m15_moriya_shrine}`（旧 `scenery` 树冠计数断言）与 `TestMapTemplatesIntegrity`（`m07_clear_pool.Spatial.Obstacles==9`）。
- **2026-12-24（`m31`–`m34` 收官批四级重装：**35/35 全图 `schemaVersion: 2` 达成零错误验收**）**：
  - 引擎修复：[`room_shells.go`](../server/internal/config/room_shells.go) `ShellColliderBoundingRect` 补充圆形高掩体映射为 `kind="pillar"` / `style="room_shell_pillar"`，保证 `m34_valhalla`（0 墙 / 8 柱 / 8 火盆 / 4 火幕）与 `m32_scp_facility`（8 承重柱）语义一致，已重编 `server/bin/dts2d-server.exe`。
  - 修复 11 张重复地砖接缝至 `(0.0, 0.0)`（统一 `tileMeters: 15`，`90/15=6`）：[`groundBasePass.ts`](../client/src/game/renderer/groundBasePass.ts) 同步更新 `m31`–`m34` 为 `15m` 并清空 `TEMPLATE_FLOOR_OVERLAYS`（35 张地图全部由 `ExactScenePass` / `outdoorEntities` 单一数据源驱动）。
  - 资产与门禁：生成 **17** 张概念图风格透明道具（全部 `corners_a=[0,0,0,0]`），紧裁边 50 张既有资产（跳过 `building_skins/` 与 `tiles/`）；经 `v2` 严格像素锁定精修，**3/3 A1 空心整墙壳过门禁**：`bld_m31_north_hall_skin`（`iou=0.8450, leak=4.96%, db=6.59%`）、`bld_m32_cell_nwse_skin`（`iou=0.9206, leak=2.19%, db=2.28%`）、`bld_m32_cell_nesw_skin`（`iou=0.9228, leak=2.15%, db=2.28%`，对称镜像复用确保 4 舱钢板严丝一致）。
  - 布局与测试契约：重建 `m31`（`34` 项，保留 3.0m 厚墙与 `x=45` 南北直道无遮挡）、`m32`（`35` 项，4 斜切钢舱+酸池挖孔透出实时 `water_deep`+保留全部 6 个 `devices[]` 与 4 扇 `m32_containment` 防爆门+`m32_sw_coffin` 低掩体）、`m33`（`21` 项，生命之理古卷+4 残骸低掩体+篝虚影+11 容器无阻挡）、`m34`（`27` 项，0 墙/8 柱/8 火盆/4 火幕/1 圣坛/0 箱/0 掉落）。
  - 环面总成接缝比：`m31 0.17/0.13`、`m32 0.30/0.13`、`m33 0.34/0.34`、`m34 0.21/0.23`；`gofmt -l internal/`、`go vet ./...`、`TestValidateAtomRoomBuildingAndExpand`、`TestCompileTemplateV2FourLevelExpandsWithoutDoorDuplication`、`TestRealM00ToM34FourLevelInspectZeroErrors`（**35/35 全部 `errors=0, warns=0, issues=[]`**）、`TestFlagshipTemplatesLiveWorldContracts`、`TestAll35TemplatesRolloutInvariants`、`TestNoLootChestOrTrapInWater`、`TestPrefabActorRadiusParity`、`TestDevInspectAPIAndAdminAssetFallback`、`TestDevRoomShellsAndAssetsAPI`、`go build -o bin/dts2d-server.exe ./cmd/server`、`npm --prefix client run build`（`index-BeoXAXUo.js` / `admin-DPi0yu2w.js`）及 `eslint src` 全绿；已重启 `:8080` / `127.0.0.1:9090`（保留 `server/dts2d.db`）。
- **2026-12-24（35/35 收口：语义区域打标 `no_player_tp` + 刷点/传送安全加固 + 开发者工坊 V2 对齐 + 全量门禁全绿）**：
  - 语义标签与纯函数判定：[`room_shells.go`](../server/internal/config/room_shells.go) `ValidZoneTags` 新增第 10 项 `no_player_tp`；[`judge_zones.go`](../server/internal/engine/judge_zones.go) 新增 `JudgeHasAnyZoneTag`、`JudgePlayerTPForbidden`、`JudgeSmallChestBlockedByZone`（禁止兜底箱刷入 `player_tp_safe` / `no_player_tp` / 水域），收紧 `JudgePlayerSafeTP`（被 `no_player_tp` 与水域覆盖）与 `JudgeNpcForbidden`（覆盖深水与浅水）；[`compile_template.go`](../server/internal/engine/compile_template.go) 将 `spatial.terrainZones` 水域自动镜像进 `z.ZoneRegions` 统一执法。
  - 全图打标（`scratch/art_gen/audit_and_tag_zones_35.py`）：`room.m32.cell_{nwse,nesw}_main` 标为 `["no_trap_spawn", "no_player_tp", "indoor_shelter"]`（保留 4 只 Type-88 SCP 舱内刷新，严禁玩家传进锁闭舱）；`m32_scp_facility` 补齐主控室与十字走廊 `player_tp_safe` 及酸池 `water_deep`/`no_player_tp`；全部 9 张水域图（`m04`/`m07`/`m08`/`m10`/`m12`/`m13`/`m15`/`m29`/`m32`）补齐显式水域 `no_player_tp` 区域；`m30_angel_hangar` 四角风扇死区标为 `["no_player_tp", "no_loot_spawn", "no_trap_spawn", "npc_forbidden"]`；`room.m31.north_hall_main` 补齐 `indoor_shelter`；校验 35/35 `b0` 模板均为 `schemaVersion: 2` 且含至少 1 处 `player_tp_safe`。
  - 刷点与传送加固：[`world_geo_spawn.go`](../server/internal/engine/world_geo_spawn.go) 新增 `samplePointInSafeRegions`，`findSafeSpawn` 与 `findSafeTeleportSpawn` 优先采 `player_tp_safe` 并全路径拦截水域/`no_player_tp`/障碍/陷阱；[`area_restriction.go`](../server/internal/engine/area_restriction.go) 禁区紧急撤离人类玩家改走 `findSafeTeleportSpawn`；[`spawns.go`](../server/internal/engine/spawns.go) `FindOpenActorSpawn` 排除水域与 `npc_forbidden`，`findSafeSmallChestPos` 改用 `JudgeSmallChestBlockedByZone`，`findSafeTrapSpawn` 兜底循环补齐水域与 `no_trap_spawn` 检查；[`hidden_loot.go`](../server/internal/engine/hidden_loot.go) 补齐 `JudgeSpawnBlockedByZone`；新增 [`spawn_safety_test.go`](../server/internal/engine/spawn_safety_test.go) 覆盖 35/35 图（`m32` 200 次传送 0 次落入 4 舱/酸池）。
  - 开发者工坊与巡检对齐：新增 `GET /api/dev/prefabs`（`DevPrefabsResponse`）及 `DevTemplateSummary.{buildings,outdoorEntities}`，[`inspect_zone.go`](../server/internal/engine/inspect_zone.go) 在全照亮巡检快照下发 `zoneRegions`（零增加 30Hz 局内负载）；升级 [`inspectOverlay.ts`](../client/src/game/renderer/inspectOverlay.ts)、[`DevMapInspect.vue`](../client/src/admin/dev/DevMapInspect.vue)（新增「语义区域」图层开关与图例）、[`workshopCanvas.ts`](../client/src/admin/dev/workshopCanvas.ts) 与 [`DevMapWorkshopV2.vue`](../client/src/admin/dev/DevMapWorkshopV2.vue)（支持多边形语义区、`no_player_tp` 勾选、L3 `buildings` 轮廓与 L4 `outdoorEntities` 散件展示）；同步更新 [`dts2d_api_catalog.md`](./dts2d_api_catalog.md) 与 [`map_entity_and_asset_governance.md`](./map_entity_and_asset_governance.md)。
  - 测试清理与全量门禁：修复 5 处旧版 v1 遗留断言（`map_templates_test.go`、`flagship_templates_test.go`、`combat_test.go`×2、`phase6_weapons_test.go`、`radar_drag_stage_test.go`）；执行 `scripts/verify.ps1` **全部 11 道门禁绿灯通过（`ALL VERIFICATION GATES PASSED`）**，包含完整 `go test -count=1 ./...`、`go build -o bin/dts2d-server.exe ./cmd/server`、`npm --prefix client run build`（`index-DApu0tpn.js` / `admin-B9XKUqvA.js`）及 `eslint src`；已重启新版 `:8080` / `127.0.0.1:9090`（保留 `server/dts2d.db`）。

## 主图通行、地形和岩群光照复核

- 按 M00 至 M34 主分支重建工坊快照，7 个备用分支未改。M07 以四瓣池岸取代四个深水方框，M21 东南机库装饰舱沿西墙和北墙排布。两图各恢复两个交互点。M18、M20、M27 调整货架与座位，M17 调整风机房箱堆，M11、M19 补上外框墙背。M05 仍仅允许四边中段跨界，M28 保留开放外廊，M32 四扇门仍分别隔离舱室。
- M04、M07、M08、M10、M12、M13、M15、M29 的涉水与深水区域和禁刷、禁传送共用地形数据。M10 调整南北河口底图，M10、M12、M15、M29 的桥板及踏石按干路处理。保留 M09 浅坑和 M26 陨坑通行。
- M01 四边岩群拆成 12 张独立贴图和 41 块实体。跨界连续的岩面分成五组，客户端投影只排除本组岩面。两处低岩脊沿用生成样图，四座金属桥对准中央圆盘。M06 调整棋盘廊朝向和长度。M07 睡莲取自现有锦鲤贴图，M21 两处斜口导向线和停放位标线均为地面装饰。
- [烘焙器](../server/cmd/bake-colliders/README.md) 支持和贴图同尺寸的实体透明层。本轮补 22 张，覆盖斜网、课桌、黑曜石、雪橇、树干、四季台低坎、飞艇、雪脊、残骸、悬浮框、键刃簇、商场墙角与森林拱门。全图 1,415 个静态实例均烘焙成功，共 5,690 个凸块。M11、M19 的 16 条直墙背另用明确的矩形静态障碍。
- M21 旧出生点 (54.42, 36.13) 位于自动炮塔触发半径内。出生和传送候选现在主动避开固定伤害装置，M00 休眠炮塔例外。捕兽夹补帧测试单独固定随机序列，快速模式开箱测试会排除上锁与未到阶段的容器，未改命中率或解锁时机。
- 验收覆盖 35 张主图，104 扇门全开，每图按 0.125 米间距、0.45 米角色半径采样。环面八邻域检查 18,144,000 个站位，未发现孤立可站点。184/184 件静态容器在主区有满足视线和距离的交互点。四邻域复核亦为 184/184，8 个采样点仅通过对角接入。静态网格不模拟多人、技能和动态刷新。北口 (45, 7) 对照采用客户端画布投影，另测石后、闭门和独立岩群。
- 复测命令为 `go run -C server ./cmd/bake-colliders -all -check`、`go test -C server ./internal/engine -run 'TestMapShorelines|TestMapFootprintWitnesses|TestMapContainerApproaches|TestTerminusRockShadows|TestArrivalHazardRange'`、`node --test client/tests/fogShadows.test.mjs client/tests/sceneFootprints.test.mjs` 和 `powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1`。全量门禁通过。客户端构建保留分包体积提示。
- **2026-12-25（`v0.2.0-beta.8` 收口发布）**：
  - 汇总自 `aa969f0` 以来的全部交付：35/35 主图四级 Prefab v2 重装与 10 项语义区域安全加固（`59cf5ae`、`eb31f0b`）、休眠容器 `unlockStage` 守卫与溢出防占位箱修复及 `m02` 荣誉柜归位（`0f71a52`）、全图贴图碰撞烘焙/连续遮光/草丛位图与多图岸线通道复核（`5c72ca7`，关闭 `#42`）、`lootPools[]` 全量迁移与关键 NPC 固定点刷新（`04e07bf`，关闭 `#38~#41` 及 Epic `#37`）。
  - 同步收口 [ROADMAP_AND_BACKLOG.md](./ROADMAP_AND_BACKLOG.md) 与本工作日志，升级版本号至 `v0.2.0-beta.8`，清理 `scratch/` 与 `server/dts2d-preview-8081.db*` 临时文件，发布 `v0.2.0-beta.8` 分支/标签并合入 `main` 后打包部署至正式服。
