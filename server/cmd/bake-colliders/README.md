# 场景贴图碰撞烘焙

在仓库根目录运行。工具只使用 Go 标准库和项目配置，游戏运行时只读 JSON。

```powershell
# 预览单张地图，再写入并确认可重复生成
go run -C server ./cmd/bake-colliders -map m09_graveyard
go run -C server ./cmd/bake-colliders -map m09_graveyard -write
go run -C server ./cmd/bake-colliders -map m09_graveyard -check

# 处理全部有场景清单的地图，先查看 KEEP 和 TOTAL 行
go run -C server ./cmd/bake-colliders -all
go run -C server ./cmd/bake-colliders -all -write
go run -C server ./cmd/bake-colliders -all -check
go test -C server -count=1 ./cmd/bake-colliders ./internal/engine -run 'TestBatch|TestBaked|TestM32|TestRealM00ToM34'
```

不带 `-map` 或 `-all` 时只执行原来的 M32 柱子、斜墙和酸池专项烘焙。`-map m32_scp_facility` 还包括其余静态障碍。`-check` 检测文件是否过期，不能替代对回退项和游戏内通行的验收。

## 输入和输出

- 位置、尺寸、层级和阻挡类型由 `server/data/map_templates` 和 `server/data/prefabs` 决定。核对 `client/public/assets/scene_layouts` 中的地址、中心、尺寸与旋转角度，每处必须有唯一匹配。当前不支持 UV 裁剪。
- 客户端按清单中 `-rotDeg` 渲染。建筑内的墙、整栋皮肤和对应地板要与房间和门洞的顺时针世界旋转一致，清单角度取反。独立室外贴图沿用清单角度，局部碰撞点随贴图一起旋转。
- 输出到 `server/data/prefabs/colliders/<templateId>.json`。独立素材以原子 ID 标识，整栋皮肤以建筑 ID 和相对部件路径标识。数值为相对贴图或墙段中心的米制坐标，保留四位小数。文件不存储摆放位置。
- 静态凸块仅处理原本阻挡的部件。门、容器、树冠和普通水区继续使用各自规则。无场景清单且无原子或建筑的模板保持原样。

## 带光效、积雪或架空结构的素材

默认沿原贴图的透明边缘烘焙。原图无法表示落地范围时，在 `server/data/prefabs/collider_masks/<atomId>.png` 放一张同尺寸、同朝向的透明图。透明度达到 128 的位置表示实心。保留原图的留白、锚点和分辨率，不做裁边或预旋转。相同原子在不同地图中共用这张图。

例如 `prop.m29.arch.png` 只保留两排柱脚，保留拱顶下的通路。`prop.m20.backstop.png` 则封住铁网小孔。遮罩仍经过凸分解与拟合检查，拟合度对照这张实体图计算。尺寸错误、整张透明或不透明、分解失败都会停止本批写入。只在离线工具中读取这些图，客户端无需加载。

调整后运行 `go test -C server ./cmd/bake-colliders -run TestAuthoredCollisionMask`、单图烘焙和 `-all -check`。再用工坊对照实体边沿、开口、可交互位置和相邻障碍。

## 可穿行掩体

同一条 `-map` 或 `-all` 命令还会生成 `server/data/prefabs/bush_masks/<templateId>.json`。按实例 ID 保存世界坐标外接矩形中的隐蔽位图。仅烘焙可穿行的 L3 草丛、绿篱、帘幕等，清单须标为 `bush`。L2 装饰物和 L4 树冠不授予草丛隐蔽。

每格边长最多 8 厘米，4×4 个子采样点逆旋转到 PNG，至少 8 点达到透明度阈值 128 才计入。一个实例共用一个隐蔽身份，允许贴图中间有空洞。遮蔽和淡出按人物中心取样，不增加移动阻挡。用 `go test -C server ./cmd/bake-colliders ./internal/engine -run 'TestBushBake|TestScene'` 和 `node --test client/tests/sceneFootprints.test.mjs` 检查旋转、透明区、地图接缝和客户端显示。

## 取样和验收

PNG 透明度达到 128 的像素计入实体。以像素边界拟合凸包。遇到凹陷或分离的部分，沿能最大限度减少多余面积的行或列切开，分别拟合。小于约 10 厘米的细缝与纹理细节可能被简化。每个部件最多 48 块，每块最多 24 个顶点。保留原实例 ID，后续块附加 `#1`、`#2` 等序号。

整栋皮肤按离各墙段中心线的距离分配像素，在接缝处重叠一个像素。用全部墙段的并集与整张 PNG 逐像素核对，避免把房间内部和门洞当成实墙。每个独立素材或整栋皮肤的交并比（IoU）须达到 96%。角色通行另由引擎测试检查，开门后在门中心线两侧各取 1.5 米，角色半径为 0.45 米。

- `FIT` 和 `SKIN` 分别报告独立素材和整栋皮肤。前者列凸块数，后者列生成的墙段数。最后一列为交并比。
- `KEEP` 表示未通过。未烘焙过的素材保留原判定，已存在的烘焙条目若会丢失则整批停止写入。对于铁丝网、枝条、碎片等形状，可拆分素材或提供专用碰撞图层后再评估。
- `TOTAL` 按原始实例计数，另列实际烘焙凸块数。移动、弹道与爆炸继续使用各自的物理凸块。

## 建筑遮光

地图编译时按建筑原始墙段及 `blocksVision` 生成 `visionPoints`。同一建筑中等厚相接的直墙合并，转角柱按相邻墙厚对齐，斜墙保留旋转后的顶点。门框只补到不透明门的边缘。门洞、透视窗和室内空间保持独立。服务端视线、客户端迷雾和瞄准镜共用此轮廓。室外独立物件仍按烘焙轮廓遮光。

在仓库根目录执行 `go test -C server -count=1 ./internal/engine -run 'TestWallVision|TestBakedDoorClearance|TestM32PrefabOutlines'` 和 `node --test client/tests/fogShadows.test.mjs`，检查接缝、门洞、贴墙投影及开关门后的画面更新。

同一室外遮光实体拆成多个凸块时，编译器默认将实例 ID 作为投影组。跨地图接缝的连续表面可为多个 `outdoorEntities` 指定相同的 `shadowGroup`。M01 北口左右岩面各自与南侧对应岩面成组。不要把隔着通道的两片岩石合为一组。客户端从各组自己的投影中扣除本组表面，再叠加到原有视野遮罩上，其他建筑和门的投影继续生效。碰撞和服务端射线仍逐块判断。

## M32 特殊取样

| 目标 | 取样 | 写入位置 |
|---|---|---|
| 承重柱 | 单张贴图的不透明主体 | `prop.m32.pillar` 的局部轮廓 |
| 收容舱斜墙 | 按墙段中心和方向投影整栋皮肤，中部测厚，两端与直墙重叠。两张皮肤共用轮廓并分别验收 | `wall.m32.seg_785x230` 的局部轮廓 |
| 酸池 | 从钢框中央向四邻域扩展，只取封闭透明孔，保留钢框通行面 | `m32_scp_facility` 中 `m32_acid_pit` 的世界轮廓和外接矩形 |

这三类样本采用单个凸轮廓，拒绝分离主体、未封闭的内孔和超过 3 像素的深缺口。引擎另按客户端布局与服务端实际判定核对 13 处实例。
