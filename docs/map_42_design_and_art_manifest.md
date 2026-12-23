# 全量 42 套地图设计与美术素材总清单（Map 00 → 34）

> **定位**：常磐大逃杀 2D（DTS-2D）全量 **42 套独立 `MapPrefab`**（35 主图 + 7 命名双分支）的逐图空间布局、容器/有限多池分配、交互装置与专属美术素材总设计稿及去重生产台账。  
> **前置规范**：[map_prefab_and_rotation_plan.md](./map_prefab_and_rotation_plan.md) · [container_prefab_and_loot_pool_plan.md](./container_prefab_and_loot_pool_plan.md) · [dts2d_asset_manifest.md](./dts2d_asset_manifest.md)  
> **基线说明**：本表所有掉落数量、NPC、事件与标记均严格提取自本仓现行 `server/data/map_templates/*.json`；外部参考仅取材原作 **NETA / 题材出处**（`00` 号保持 **无月之影**），不采纳外部文字版数值或评星体系。  
> **当前里程碑**：**35/35 表分支（`b0`，`00 → 34`）全部定稿**；7/7 里分支（`b1`）留作 DLC。§五全量去重原子素材 **410 项**（含 26 项双态/多态组件），全部统一为 **90° 正交纯俯视图（Top-Down）** 口径，待审阅后进入批量生图与工程落地。

---

## 一、已锁定的 16 项全局设计标准

1. **审定顺序**：严格按 **`mapId 00 → 34`** 逐张过审；**本阶段仅推进 35 张表分支（`b0`），7 张里分支（`b1`：`川陀`、`空无一人的高校`、`荒废的河岸街`、`红魔馆`、`澄空学园`、`雪町`、`Level 0`）留作后续 DLC 内容**。单张表分支完全定稿后再进入下一张。
2. **美术差异化尺度**：**允许每张图自由定制独立地砖、室内地板、墙体、容器与地标全套美术**，最大化各图辨识度与原作氛围。
3. **统一画风与生产管线**：延续现有 **暗调手绘墨线 + 90° 正交纯俯视图（Top-Down Orthographic）**（与现有石板/金属/樱花树/视野迷雾无缝衔接）；统一使用 `gpt-image-2.6-sunburst` / `image-generator` 批量生产无缝地砖与透明底单件贴图（重点 3D 物件后期可按需补 Blender 渲染）。
4. **数据源与双分支口径**：`00` 号保持 **无月之影**；所有掉落与 NPC 均以本仓实际数据与 2D 实时动作体验为准，7 张命名副分支允许彻底独立设计专属建筑、容器与掉落。
5. **生产节奏**：先逐张过审填完 `00 → 34` 全部设计卡 → 自动汇总并去重「全量美术素材生产总台账」→ 统一批量生图、验收并衔接 `#41`（L4）与 `#35`（MP3）。
6. **初设必附概念图**：从 `00 → 34` 每张地图提出 6 栏初设方案时，须同步附带一张 **90° 正交纯俯视角整图概念图** 供视觉与空间布局确认；**概念图仅供后期空间摆放、动线尺度与色板参考，不直接切图入库**，定稿后再汇入美术素材总台账。
7. **反单点垄断与风险-收益动线原则**：发育类与常规装备类地图严禁把同类高价值武器/弹药集中塞在单一房间或单座容器内，须跨象限分散布置多个中小型节点（交由 `judge_loot.go` 按容量比例拆分投放），杜绝单人开局一键掳空；天然陷阱（如脉冲防线、地雷、落穴）须部署在「高价值捷径 / 关键门廊」，与外围掩体/灌木慢路构成“安全绕行 vs 冒风险抢点”的真实博弈。
8. **可涉水地形通用规则（`TerrainZone` / `baseTerrain`）**：海岛类或含水体地图采用方案 B——通过 `baseTerrain: "water"`（海包岛，全屏 `groundTiling` 铺设无缝水波地砖、陆地与甲板作为上层覆盖）或局部 `water` 区域实现**可涉水通行**，完好保留 90×90 环面绕后自由度；涉水时同步施加移速衰减（`×0.60`，服务端 `actor_step.go` 与前端 `predictor.ts` 一致防拉扯）与视野压低（`×0.68`，沿用 `smoothVisionM` 平滑过渡），水体不阻挡子弹与岸上视线，且水域严格禁刷物品、容器、陷阱、NPC 与玩家出生/传送点（`04 索拉利斯`、`12 夏之镇` 等复用；`07 清水池` 环形深水池改为**不可涉水**阻挡地形）。**动态水体物理隔离规范（RGBA 镂空底图）**：含局部水域的手绘 `ground_base` **严禁**将静态水纹烘死在底图内，须将水域盆地抠除为 **`alpha = 0` 透明镂空洞**（保留岸沿苔石羽化边缘与上方木桥），由引擎在底图**下方**动态平铺并滚动对应无缝 `tile.*_water.png`（配合涉水波纹、光照与 `TerrainZone` 物理区域对齐）；`15 · 守矢神社` 已按此重构，既有 `08/13` 留待 `#35` 前同步镂空校验。
9. **室内潜行暗区通用规则（幕布 / 顶层房顶遮罩暗房）**：室内设施类地图禁止直接复用室外绿植草丛，统一以「悬挂工业幕布 / 电缆帘」或「带顶层房顶遮罩的隐蔽暗房」承载 `bushes[]` 潜行判定——外界看到幕布或房顶遮罩，玩家踏入内部时沿用既有 `syncBushes` 半透明掀盖表现显露内部视野（`05 指挥中心` 及后续室内地图复用）。
10. **地块级室内/室外动态判定规划（Footprint Grid Indoor/Outdoor）**：远期将室内外状态与天气暴露度从“整图宏观静态属性”演进为“按玩家脚踩地块 Grid 动态判定”——各图 `floor_*` 建筑室内地板区域自动作为室内足迹（踏入屋檐时平滑降低天气暴露与风雪干扰），室外开阔地走地图基础暴露度；现阶段设计卡继续标注宏观 `isIndoor` / `weatherExposure` 作为室外默认底值，并标明室内建筑足迹区以便无缝衔接。
11. **场景嵌入式隐蔽地面掉落（`ground_hidden`）**：针对易成型的强力合成材料或关键线索道具（如清水池 KEY 系半身像），严禁放入显眼容器或普通高亮地面掉落；统一采用 `spawnTier: "ground_hidden"`，在前端 `syncItemSense` 中关闭浮空动画、关闭高亮光圈、永久隐藏头顶道具名，改用低饱和、半埋于阴影/砖缝/树根且仅露出一角的场景融合贴图（配 2~3 种露角变体），服务端强制最小分散间距（`≥ 10m`）且避开水域；玩家肉眼寻获并贴近至拾取半径（`≤ 1.5m`）时仅在底部栏给出克制匿名提示（如 `[E] 拾取可疑物品`），拾入背包后才揭晓具体道具名，并可搭配纯装饰同款物件充当视觉障眼法。
12. **空间拓扑反模板化与同池异箱互斥（`maxPerContainer: 1`）**：从 `09 → 34` 严禁套用“中心圆坛 + 四角斜向辐射”模板，每张地图必须采用贴合原作题材的原生非对称地形（如露天乱葬岗、斜贯冰河裂谷、街区纵横、阶梯坡道、狭长机库、废墟商厦等），并在概念图自检门禁中常驻「反辐射对称雷同」核验；同时在 `judge_loot.go` 扩展同池单容器上限约束 `maxPerContainer: 1`，确保成套关键件（如艾克佐迪亚 5 部件）与多份顶级保命神器（如 `德古拉的斗篷×2`）强制落入完全不同的容器，永不同箱连出。
13. **单层浅阶伪高低差地形规范（零管线改动）**：山地、裂谷、陨坑与坡道类地图采用方案 1「纯视觉单层浅阶伪高低差」——高台/陨坑底层以差异化 `scenery` 铺地，边缘摆放带投影的单层矮崖 `obstacle`（`kind: "cover"`，**阻挡通行，但不阻挡视线与子弹**），缺口处铺设斜坡/石阶 `scenery` 供上下通行，形成“隔矮崖架枪对射 + 抢坡绕行”的 2D 战术地形；美术统一控制为约 1~1.5m 单层浅阶差（不画多层叠悬崖），零渲染层级与迷雾改造成本（`10 麦斯克林`、`14 光坂高校`、`15 守矢神社`、`20 春之镇` 等复用）。**物理隔离实装待办（`#35` MapPrefab 前必修）**：目前 `server/internal/engine/los.go:9-15` 已仅用 `wall/pillar` 阻挡视线与爆炸，但 `server/internal/engine/lagcomp.go:136-180` 的 `segmentObstacleHitDist`/`segmentBlockedByObstacle` 仍遍历全部 `z.Obstacles` 未过滤 `kind == "cover"`，实装时须补齐“矮墙不挡普通子弹/射线”或拆分 `low_wall/BlocksBullets` 字段；另如 `14 光坂高校` 南挡土墙/绿化带碰撞体须严格避开 3 处已凿通阶/坡口（西 `x=374..424`、中 `x=436..588`、东 `x=600..650`）。
14. **环面对边衔接一致性（Torus Opposite-Edge Seam Continuity）**：所有 90×90 环面地图在概念图自检门禁与实装 JSON 阶段，必须强制核验 **北边（`y=0`）↔ 南边（`y=90`）** 与 **西边（`x=0`）↔ 东边（`x=90`）** 在水陆材质、干道、栈桥与河流开口位置上一一对位连续，杜绝“一边大海一边围墙”的拓扑撕裂。（回溯备忘：`10 · 麦斯克林` 实装 JSON 时同步对齐其液态甲烷河在南北缘的入/出 `x` 坐标，使其在环面上连成首尾相接的无尽冰河。）
15. **可交互门禁与建筑内外封闭（`DoorDevice` / 联控开关，已纳入 `#26` 排期）**：针对既有与后续大量室内建筑（小屋、教室、医院病房、实验室、地堡、SCP 收容舱室等），新增双态可交互门装置 `DoorDevice`（`closed` 闭合态作为实心 `wall` 碰撞体，阻挡通行、弹道与视线，同时封闭室内外天气/隔离室内 NPC；`open` 开启态取消碰撞允许通行与透视）。支持「普通手动 `[E]` 开关门」与「电子门禁 / 中控联动门」（如 `32 · SCP研究设施` 中央主控室红按钮一键同时开启全部 4 座收容舱门禁），纳入 `#26` / `MapPrefab` 后续专项施工。
16. **原子素材批量生产与纯俯视提示词规范（Top-Down & Multi-Pass QA）**：① **全量资产一律纯俯视图**：§五全量 410 项原子素材（地砖、室内地板、无顶墙体、容器、地标、掩体、潜行暗区、机关与地表装饰）生图提示词**必须强制 90° 正交纯俯视图（Top-Down）**，严禁 2.5D 斜轴透视、立面侧视或带外框/文字/人物；② **概念图定位**：35 张已过审整图概念图仅作后期 `MapPrefab` JSON 摆放参考及批量生图时的场景参考锚图，最终游戏贴图全部按 §五 `asset key` 独立生成并入库 `client/public/assets/`；③ **低成本多轮抽卡择优**：利用 `gpt-image-2.6-sunburst` 单价低廉优势，批量生图阶段如遇透视偏斜、透明底残留白/黑边、无缝砖接缝可见或辨识度不足，**主动多生成 2~3 版择优入库**，确保高一致性与实战可读性（固定生图模式、参考图锚定与验收门禁详见本文档第七节）。
17. **大面积树冠遮罩独立层与视野重叠穿透规则（`canopyLayer`，严禁烘死进底图）**：① **独立层而非草丛**：大面积树林/高大树冠**严禁**当作 `bushes[]` 潜行草丛处理，也不完全等同于“踏入整间掀顶”的暗房；树干中心仅留极小实心 `pillar` 碰撞（可绕行），宽大树冠作为独立透明 PNG 物件放置于角色与地面物品之上的 **`canopyLayer`**；② **按单棵视野重叠半透明穿透**：只有**与玩家当前有效视野范围（LOS / 视野圆）重叠**的树冠实体平滑淡出为半透明（建议 `alpha ≈ 0.30~0.42`）以显露树下的道具、容器与 NPC（仍受服务端视野权威判定约束，不泄露视野外实体），**玩家视野外的树木保持 `100%` 实心不透明（`alpha = 1.0`）**；③ **底图零烘树 + 多树种变体**：从 `15 · 守矢神社` 起（并回溯清理既有含树底图清单：`02/03/08/09/14` 待 `#35` 前集中剥离重构），**严禁**将任何树木/树冠烘死进 `ground_base` 贴图；`ground_base` 仅保留纯草地、青苔泥土、碎石与低矮地表植被，每张林地地图须至少配备 **`3~4` 款不同形态/色阶的独立树冠变体 PNG** 供 `canopyLayer` 混排。

> [!IMPORTANT]
> - **表分支先行与完全隔离提醒**：本阶段先行完成全部 35 张表分支（`b0`），双分支切换与轮换刷新机制统一放在项目收尾阶段实现；届时表分支与里分支的 `MapTemplate` 与 `LootPool` 必须保持 **100% 完全隔离**，零跨分支共享或回退。*(注：当前仓库内 `server/data/maps/map_{01,02,05,06,14,19,32}.json` 的 `templatePool` 暂维持 `50/50` 且 `TestDualBranchMapTemplateDirectLoading` 覆盖双分支直载，统一留至收尾切换。)*
> - **`T92 种火` 延后 DLC 提醒**：`T92 种火`（原版需切换次元方可看见）本阶段不纳入 35 张表分支基础设计，统一延后为 DLC 内容。

---

## 二、全量 42 套模板基线总清单（`00 → 34`）

> 状态标记：`待设计` / `讨论中` / `已定稿`

| 槽位 | 分支 | `templateId` | 地图名称 | 原作 NETA / 题材出处 | 槽位Tag / 特性标记 | 现行真实基线（`map_templates/*.json`） | 设计状态 |
|---:|:---:|---|---|---|---|---|---|
| **00** | `b0` | `m00_moonless_shadow` | **无月之影** | DTS 战场中枢 / 永久禁区入口（`煤气罐` 音同“没气罐”） | `商店` · `deepzone, norandom_drop, norandom_npc, lockbranch` | NPC：`T1 红暮×1`；掉落 8 条/92 件（5 阶段最终防线 `TO`×80、`煤气罐`×10、`曾经的荣光-煤气`×1、`→【神器任意门】←`×1） | `已定稿` |
| **01** | `b0` | `m01_terminus` | **端点** | 阿西莫夫《基地》：基地首都端点星（Terminus） | `growth` | 掉落 16 条/68 件（增幅设备、脉冲防线、枪械电池、电子件等） | `已定稿` |
| **01** | `b1` | `m01_trantor` | **川陀** | 阿西莫夫《基地》：银河帝国首都川陀（钢铁穹顶巨城） | `growth` · `_needsAuthoring` | 暂克隆 `b0` 68 件，待独立设计 | `DLC延后` |
| **02** | `b0` | `m02_rf_school` | **RF高校** | 《Little Busters!》校园（Refrain / 覆唱） | `equip` · `ev:mask_stranger` | NPC：`T92 种火×1`；掉落 37 条/162 件（手枪/霰弹枪、游戏王卡等） | `已定稿` |
| **02** | `b1` | `m02_empty_school` | **空无一人的高校** | 荒废/无人校园异变分支 | `equip` · `_needsAuthoring` | NPC：`T92×1`；暂克隆 `b0` 162 件，待独立设计 | `DLC延后` |
| **03** | `b0` | `m03_snow_town` | **雪之镇** | 《Kanon》雪国小镇（鲷鱼烧、秋子桔黄色果酱） | `growth` · `ev:crash_girl` | NPC：`T92×1`；掉落 30 条/131 件（空瓶、磨刀石、针线包、果酱、酒类等） | `已定稿` |
| **04** | `b0` | `m04_solaris` | **索拉利斯** | 莱姆《索拉利斯星》（智慧海洋异星） | `growth` | 掉落 13 条/57 件（宇航服、索拉利斯之雨、辐射IED、手榴弹、探测器等） | `已定稿` |
| **05** | `b0` | `m05_command` | **指挥中心** | 《大逃杀 BR》管理指挥设施 | `growth` | 掉落 14 条/73 件（子弹、电池、探测器电池、项圈、电子零件等） | `已定稿` |
| **05** | `b1` | `m05_ruined_river` | **荒废的河岸街** | 战火/灾后荒废河岸街区 | `growth` · `_needsAuthoring` | 暂克隆 `b0` 73 件，待独立设计 | `DLC延后` |
| **06** | `b0` | `m06_dream_manor` | **梦幻馆** | 《东方幻想乡》风见幽香的公馆与向日葵花田 | `equip` | 掉落 11 条/68 件（向日葵、镰刀、艾丽的镰刀、地板砖块、月光碎片等） | `已定稿` |
| **06** | `b1` | `m06_scarlet_manor` | **红魔馆** | 《东方红魔乡》蕾米莉亚猩红洋馆（雾之湖畔） | `equip` · `_needsAuthoring` | 暂克隆 `b0` 68 件，待独立设计 | `DLC延后` |
| **07** | `b0` | `m07_clear_pool` | **清水池** | 《大逃杀 BR》经典水源池（已有自定义 `22/6/6` 布局） | `equip` · `ev:slip_pool` | 掉落 21 条/85 件（水×30、鲨鱼鳍、地雷、冰冻青蛙、半身像等） | `已定稿` |
| **08** | `b0` | `m08_shiraho_shrine` | **白穗神社** | 《AIR》供奉翼人羽毛的山丘神社 | `growth` | 掉落 13 条/72 件（空白符卡、御神签、落魂符、面具、白色羽毛等） | `已定稿` |
| **09** | `b0` | `m09_graveyard` | **墓地** | 《游戏王 DM》怪兽沉眠墓地 & 吸血鬼古墓 | `equip` | 掉落 36 条/185 件（落穴/爆裂装甲/奈落陷阱、游戏王卡、斗篷、幽灵怨灵等） | `已定稿` |
| **10** | `b0` | `m10_mesklin` | **麦斯克林** | 《重力使命》超重扁平异星麦斯克林 | `growth` | 掉落 10 条/52 件（长矛、巨大透镜、手机、笔记本、生命探测器、甲烷等） | `已定稿` |
| **11** | `b0` | `m11_anti_angel_hq` | **对天使用作战本部** | 《Angel Beats!》死后世界战线（SSS）校长室总部 | `equip` · `ev:hammer` | 掉落 34 条/132 件（枪弹、铁管/棍棒、折凳、M-200 狙击步枪等） | `已定稿` |
| **12** | `b0` | `m12_summer_town` | **夏之镇** | 《AIR》海滨夏日小镇（浓厚粘稠桃子汁） | `seed` · `ev:crows` | NPC：`T92×1`；掉落 34 条/138 件（碗/锅/玻璃杯、果汁、甜生姜、调酒材料等） | `已定稿` |
| **13** | `b0` | `m13_trisolaris` | **三体星** | 《三体》三体人母星（乱纪元/恒纪元） | `growth` | 掉落 19 条/78 件（钟摆、巨大钟摆、智子、水滴、二向箔、增幅、驱云弹等） | `已定稿` |
| **14** | `b0` | `m14_hikarizaka` | **光坂高校** | 《CLANNAD》光坂坡道学园 | `shop`（商店） | 掉落 31 条/132 件（粉笔/彩粉笔/粉笔灰、手枪子弹、冰沙等） | `已定稿` |
| **14** | `b1` | `m14_sumisora` | **澄空学园** | 《秋之回忆 Memories Off》澄空学园 | `shop`（商店） · `_needsAuthoring` | 暂克隆 `b0` 132 件，待独立设计 | `DLC延后` |
| **15** | `b0` | `m15_moriya_shrine` | **守矢神社** | 《东方风神录》妖怪之山守矢神社（神奈子/诹访子/早苗） | `equip` · `ev:youkai` | NPC：`T92×1`；掉落 23 条/120 件（蓝白巫女服、蛇/蛙发饰、御柱、弹幕符札、神签等） | `已定稿` |
| **16** | `b0` | `m16_viridian_forest` | **常磐森林** | 《宝可梦》关都常磐森林（小黄） | `equip` · `ev:pikachu` | 掉落 30 条/133 件（毒药、虫系素材、精灵球、坂木半身像、树叶等） | `已定稿` |
| **17** | `b0` | `m17_tokiwadai` | **常磐台中学** | 《科学超电磁炮》学园都市大小姐名校 | `equip` | 掉落 21 条/93 件（学园都市防御装置 `TO`×21、造雾设备、天候棒、安全裤、硬币等） | `已定稿` |
| **18** | `b0` | `m18_autumn_town` | **秋之镇** | 《ONE～辉之季节～》秋日街镇 | `seed` · `ev:crows` | NPC：`T92×1`；掉落 28 条/101 件（水果刀、菜刀、果汁、立顿茶包、炒冰、牛肉汤等） | `已定稿` |
| **19** | `b0` | `m19_pokecenter` | **精灵中心** | 《宝可梦》红顶医疗中心（回血回复设施） | `growth` | 掉落 24 条/109 件（各档疗伤药/伤药/好伤药/毒药/针筒等） | `已定稿` |
| **19** | `b1` | `m19_snow_town` | **雪町** | 冬日室内雪镇街区分支 | `growth` · `_needsAuthoring` | 暂克隆 `b0` 109 件，待独立设计 | `DLC延后` |
| **20** | `b0` | `m20_spring_town` | **春之镇** | 《CLANNAD》樱花坂道与古河面包房（早苗彩虹面包） | `seed` | NPC：`T92×1`；掉落 11 条/48 件（水果刀、棒球、团子/团子玩偶、仙贝/彩虹面包等） | `已定稿` |
| **21** | `b0` | `m21_st_gradius` | **圣Gradius学园** | 《少女巡航机》魔法少女飞行学院 | `equip` · `ev:angel_barrage` | 掉落 45 条/154 件（各系枪弹、火枪/连击枪/激光枪、风魔激光刃、激光鞭、飞行员服等） | `已定稿` |
| **22** | `b0` | `m22_origin_tree` | **初始之树** | 北欧神话世界树 Yggdrasil + KEY 社众作纪念物 | `seed` | NPC：`T92×1`；掉落 15 条/95 件（红发圈、翅膀书包、桔黄大衣、玩偶、柠檬汁、微弱灵气剑） | `已定稿` |
| **23** | `b0` | `m23_fantasy_world` | **幻想世界** | 《CLANNAD》人偶与少女的幻想世界 | `seed` | NPC：`T92×1`；掉落 12 条/14 件（幻之套 4 件、幻之刃、幻之使魔） | `已定稿` |
| **24** | `b0` | `m24_eternal_world` | **永恒的世界** | 《ONE～辉之季节～》永恒世界 | `seed` | NPC：`T92×1`；掉落 12 条/18 件（永恒套 4 件、永恒飞刃、永恒之桶） | `已定稿` |
| **25** | `b0` | `m25_fairy_station` | **妖精驿站** | 《宝可梦》妖精休息站（奇异甜食经验糖果） | `growth` | 掉落 6 条/28 件（奇异甜食×12、攻击之源×8、防御之源×8） | `已定稿` |
| **26** | `b0` | `m26_keyblade_graveyard` | **键刃墓场** | 《王国之心》无数键刃插满荒野的古战场 | `equip` · `ev:kagari_graveyard` | 掉落 15 条/60 件（王国之键/D、去往黎明、约定守护、地裂坚刃、大地尽头、寻星勇者等） | `已定稿` |
| **27** | `b0` | `m27_hanabishi_mall` | **花菱商厦** | 《星之梦 planetarian》废墟百货与天象馆 | `shop`（商店） | 掉落 5 条/28 件（垃圾花束、电池、打火机、地雷 `TN/TO`） | `已定稿` |
| **28** | `b0` | `m28_fargo_base` | **FARGO前基地** | 《MOON.》旧设施遗址基地 | `growth` | 掉落 25 条/145 件（铁链、铁棒、钉棍棒、电击器、电击鞭、地雷等） | `已定稿` |
| **29** | `b0` | `m29_kazamatsuri_forest` | **风祭森林** | 《Rewrite》风祭市林间与生态秘境 | `seed` | NPC：`T92×1`；掉落 26 条/102 件（天然水/水、香蕉、西瓜、苹果、甜生姜等） | `已定稿` |
| **30** | `b0` | `m30_angel_hangar` | **天使队移动格纳库** | 《少女巡航机》天使队空中移动机库 | `equip` | 掉落 22 条/139 件（杯装水/蒸馏水、水果、原型武器系列、实验装甲系列） | `已定稿` |
| **31** | `b0` | `m31_wadamachi_lab` | **和田町研究所** | 《太鼓达人》和田町（太鼓鼓棒研究所） | `growth` | 掉落 3 条/16 件（普通/玄人/达人太鼓棍棒） | `已定稿` |
| **32** | `b0` | `m32_scp_facility` | **SCP研究设施** | SCP 基金会收容站点（SCP-076/173/682、SCP-294） | `growth` · `deepzone` | NPC：`T88 SCP×4`；掉落 7 条/61 件（浮☆云×1、SCP-294 饮料×45、SCP-006×5 等） | `已定稿` |
| **32** | `b1` | `m32_level_0` | **Level 0** | 后室 The Backrooms Level 0（潮湿黄地毯与嗡鸣荧光灯迷宫） | `growth` · `_needsAuthoring` | 掉落 1 条/20 件（`杏仁水(HS)×20`），待独立扩展迷宫/容器 | `DLC延后` |
| **33** | `b0` | `m33_daisy_hill` | **雏菊之丘** | 《Rewrite》篝所在的雏菊花海山丘 | `equip` · `deepzone, lockbranch` · `ev:kagari_hill` | 掉落 28 条/176 件（各系兵器坯子、黑白黄粉雏菊、歌魂道具等） | `已定稿` |
| **34** | `b0` | `m34_valhalla` | **英灵殿** | 北欧神话瓦尔哈拉殿堂（武神与天神试炼圣殿） | `deepzone, norandom_drop, norandom_npc, noesc_tp, lockbranch` · `ev:valhalla_gate` | NPC：`T20 英雄×10`、`T21 武神×5`、`T22 天神×2`、`T24 制作组×3`、`T26 mtkkk×1`；掉落 0（`allowEmptyLoot`） | `已定稿` |

---

## 三、单图统一 6 栏设计卡模板

每张地图按 `00 → 34` 逐一拍板后，按以下 6 栏落入本文档第四节：
1. **氛围、室内外与天气暴露**：题材基调、`isIndoor`、`weatherExposure`、视野/掩体节奏。
2. **90×90 空间分区与建筑/地标布局**：中心出生安全区 `[35..55, 35..55]`、关键建筑/道路/水体/掩体/草丛与环面边界衔接。
3. **专属容器与有限多池拆分**：本图有哪些 `ContainerInstance`（含固定装载物 `fixedItems`）与独立 `LootPoolDef`（标注容器碰撞与 `interactScript`）。
4. **全局随机容器、地面直刷与禁区广播机制**：是否放 `cardboard_box`/`trash_can`/`storage_crate`、`ground_forced` 项、以及 `restock` 补货或 `unlockStage` 休眠容器。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：固定 NPC 站位/巡逻区、既有 `events[]` 与后续可交互装置预留。
6. **专属美术素材清单**：无缝地砖、室内地板、墙体、容器贴图、专属地标与装饰件（带规范 asset key，定稿后合并进第五节去重台账）。

---

## 四、逐图定稿设计稿（`00 → 34`）

### 00 · 无月之影（`m00_moonless_shadow`）— 已定稿

1. **氛围、室内外与天气暴露**：无月虚空 × 战场时空管理中枢（黑曜石裂隙石板 + 幽青时空能量管线）；室外露天虚空平台 `isIndoor: false`、`weatherExposure: 1.0`。
2. **90×90 空间分区与建筑/地标布局**（四周采用环面无缝开放口，无封闭死墙）：
   - **中央**：`[35..55, 35..55]` 无障碍时空传送阵广场（保留 `m0_bush_n (42,12,6,4.5)` 潜行单测草丛）；
   - **北区**：三面开放式红暮控制台主殿（符文方尖碑柱方便拉扯）；
   - **西翼**：中枢补给终端廊；
   - **东翼**：战备防线炮台廊；
   - **南区**：碎裂虚空掩体与暗影潜行草丛。
3. **专属容器与有限多池拆分**：
   - 北殿主控旁 1 座「中枢密匣」（`container.m00.nexus_vault`，`instant_sp` 10 SP，`fixedItems` 直装 `→【神器任意门】←`）；
   - 东翼战备区 1 座 1 禁休眠「军械柜」（`container.m00.armory_locker`，`unlockStage: 1`，1 禁广播唤醒刷 `曾经的荣光-煤气`）；
   - 其余 5 阶段 80 个最终防线保留为天然 `TO` 陷阱。
4. **全局随机容器、地面直刷与禁区广播机制**：严守 `norandom_drop`，不放任何全局随机容器；`煤气罐 × 10` 走 `ground_forced` 地面直刷于东西翼能源管道旁（兼容无煤气规则）。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：`T1 红暮` 镇守北殿前方；预留西翼「中枢补给终端」、北殿「战场管理控制台（衔接 `调制解调器`/`破灭之诗`/`end7` 解离）」、中央「时空传送阵」3 个交互地标锚点。
6. **专属美术素材清单（16 项，含 L0~L3 分层补件）**：`tile.m00.void_obsidian`、`floor.m00.nexus_grid`、`ground_base.m00.void_courtyard`、`floor_patch.m00.nexus_grid_edged`、`wall.m00.nexus_monolith`、`wall_corner.m00.nexus_monolith`、`pillar.m00.rift_obelisk`、`prop.m00.shadow_bush`、`prop.m00.void_rubble_cover`、`prop.m00.gas_canister`、`container.m00.nexus_vault`、`container.m00.armory_locker`、`landmark.m00.central_console`、`landmark.m00.rift_portal_pad`、`landmark.m00.supply_terminal`、`prop.m00.turret_pad`。

### 01 · 端点（`m01_terminus`）— 已定稿

1. **氛围、室内外与天气暴露**：阿西莫夫《基地》银河边缘蓝白色岩地 + 冷银蓝科研哨站（暗调雾效适配）；室外星表 + 半开放哨站 `isIndoor: false`、`weatherExposure: 0.85`。
2. **90×90 非对称空间分区（四向环面开放）**：
   - **中央**：`[35..55, 35..55]` 无障碍「基地共鸣广场」；
   - **4 条内环斜向捷径桥**：直连四角哨站，每条入口由 `脉冲防线(TO)` 电弧桩 + 矮掩体把守（高风险抢点）；
   - **外环安全绕行步道**：碎岩脊 + 蓝翠异星潜行灌木 + 通用补给箱，连通四向环面边界；
   - **四角非对称哨站**：西北配药哨站（圆角钢蓝实验舱）、东北脉冲变电所（工业格栅平台+变压器电弧桩）、西南心理史学主控馆（弧形穹顶）、东南裂隙外哨塔（半废墟石墙+乱石灌木掩体）。
3. **专属容器与 3 组有限多池 + 1 禁休眠舱**（清除 `st1 精神制剂 ×0` 死条目）：
   - **池 1 `m01_tech_amp`**（西北/东北/东南共 3 座 `tech_cabinet` 比例分配）：Stage 0 `增幅设备×3` + `某种电子零件×3`；
   - **池 2 `m01_mental_med`**（西北/西南共 2 座 `med_cabinet` 比例分配）：Stage 0/99 `精神制剂(HS)×14` + `精神制剂(PS)×3`；
   - **池 3 `m01_pulse_armory`**（四角各 1 座、共 4 座小型 `pulse_ammo_crate`，`channel_noisy`）：Stage 0/99 `枪械电池×10`、`手枪子弹×5`、`手榴弹×5`、`电磁IED×7`、`脉冲防线(TN)×6`；
   - **1 禁休眠舱**（西南主控馆 `unlockStage: 1` 休眠「心灵界面隔离舱」）：1 禁广播解锁刷 `精神界面×2`、`增幅设备×3`、`电磁脉冲IED×3`；
   - 4 条内环斜向捷径桥各布 1 个天然 `脉冲防线(TO)` 陷阱。
4. **全局随机容器、地面直刷与禁区广播机制**：外环绕行步道四象限散放 4~6 个 `storage_crate` / `cardboard_box`（`scope: global_random`），承接部分全局随机池，其余地面散落；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC；预留西南主控馆「心理史学 / 增幅核心主控」（后续衔接 `#26` 数据破译 / 雷达增幅装置）地标锚点。
6. **专属美术素材清单（17 项，含 L0~L3 分层补件）**：`tile.m01.pale_basalt_wave`、`floor.m01.foundation_alloy`、`ground_base.m01.terminus_basin`、`scenery.m01.alloy_plaza_pad`、`scenery.m01.metal_bridge_deck`、`floor_patch.m01.grating_substation_edged`、`wall.m01.foundation_hull`、`wall_corner.m01.foundation_hull`、`wall.m01.ruin_stone_outpost`、`prop.m01.basalt_ridge_cover`、`prop.m01.pulse_pylon`、`prop.m01.alien_scrub_bush`、`container.m01.tech_cabinet`、`container.m01.mental_med_cabinet`、`container.m01.pulse_ammo_crate`、`container.m01.dormant_pod`、`landmark.m01.amplification_core`。

### 02 · RF高校（`m02_rf_school`）— 已定稿

1. **氛围、室内外与天气暴露**：《Little Busters!》郊区暮色校园（红土棒球场 + 暖灯木地板教室 + 事故校车残骸意象）；半室内校园 `isIndoor: false`、`weatherExposure: 0.72`。
2. **90×90 反垄断非对称空间分区（四向环面开放）**：
   - **中央**：`[35..55, 35..55]` 无障碍「棒球场内场」（4 条斜向穿场捷径布 `地雷(TO)`）；
   - **西北**：L 型木地板教学楼西翼（绿呢牌桌 + 课桌 + 走廊更衣柜 + 外廊拐角饮料贩卖机）；
   - **东北**：体育器材棚与北红土跑道（棒球器材箱 + 铁柜 + 看台长凳 + 树篱）；
   - **西南**：异形宿舍社团室（卡牌桌 + 2 禁休眠荣誉柜 + 暗柜）；
   - **东南**：校门开放弯道与事故校车残骸（硬掩体 + 休息区器材箱 + 车后违禁储物箱 + 灌木绕行线）。
3. **专属容器与 3 组有限多池 + 阶段补货/休眠荣誉柜**（清除 `st1 ★RPG-7★ ×0` 死条目）：
   - **池 1 `m02_baseball_club`**（东北器材室 + 东南休息区 + 中央外侧共 3 座 `baseball_crate`，`instant_free`）：Stage 0/99 `棒球×10`、`雷神喵喵球×5`、`轻质球棒×2`、`棒球手套×5`、`罐子×5`、`塑料瓶火箭×3`、`☆礼花弹☆×3`；Stage 1 `restock` 补货 `雷神喵喵球×10`；
   - **池 2 `m02_duel_cards`**（西北教室课桌×2 + 西南卡牌社陈列桌×2，共 4 座 `card_desk`，`instant_free`）：Stage 0/99 比例分发 74 张游戏王卡；Stage 1 `restock` 补货 `游戏王十星素材×4`；
   - **池 3 `m02_contraband_arms`**（反单点垄断，拆散至四角 4 座小型 `channel_noisy` `school_locker` 暗柜，每座 `capacity: 4~5`）：Stage 0/99 比例分发 `.357/.50/沙鹰/贝雷塔/霰弹枪/RPG-7/Minigun/枪弹/地雷TN`；Stage 1 `restock` 补货 `霰弹枪×2`；
   - 西南社团室 1 座 `unlockStage: 2` 休眠「社团荣誉柜」（`trophy_vault`）：2 禁广播解锁刷 `★多鲁基★ × 1` + `手机 × 5`；
   - 天然陷阱：`地雷(TO)×12` 守棒球场直插捷径与教室窄门，1 禁 `杀人激光束(TO)×3` 封锁中庭主干道。
4. **全局随机容器、地面直刷与禁区广播机制**：校园外环步道、校门与看台旁散放 4~5 个 `trash_can` / `cardboard_box`（`scope: global_random`），其余地面散落；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["mask_stranger"]`（原 `T92 种火` 延后至 DLC）；预留西北拐角「RF高校饮料贩卖机」（`#26` 投币随机饮品/Buff）与东南「事故校车残骸」剧情地标。
6. **专属美术素材清单（18 项，含 L0~L3 分层补件）**：`tile.m02.campus_asphalt_grass`、`tile.m02.baseball_clay`、`floor.m02.classroom_wood`、`ground_base.m02.campus_courtyard`、`floor_patch.m02.classroom_wood_edged`、`scenery.m02.baseball_infield_pad`、`wall.m02.school_concrete`、`wall_corner.m02.school_concrete`、`prop.m02.campus_hedge_bush`、`prop.m02.campus_tree_canopy`、`prop.m02.bleacher_bench`、`prop.m02.chainlink_fence`、`container.m02.baseball_crate`、`container.m02.card_desk`、`container.m02.school_locker`、`container.m02.trophy_vault`、`landmark.m02.vending_machine`、`landmark.m02.wrecked_bus`。

### 03 · 雪之镇（`m03_snow_town`）— 已定稿

1. **氛围、室内外与天气暴露**：《Kanon》冬日飘雪俄式小镇（暖灯木屋 + 积雪石板街 + 路边热食摊 + 伏特加酒馆）；露天雪国城镇 `isIndoor: false`、`weatherExposure: 1.0`。
2. **90×90 反垄断非对称空间分区（四向环面开放）**：
   - **中央**：`[35..55, 35..55]` 无障碍「雪国石板广场」，北缘设标志性「鲷鱼烧路边摊」；
   - **内圈窄巷捷径 vs 外圈宽街慢路**：四角之间穿插多条窄巷捷径，入口布设天然 `钢琴线(TO)×5` 与 `地雷(TO)×3`（高风险抢点）；外圈宽街铺设积雪松林灌木与干净长凳掩体（安全绕行）；
   - **四角非对称俄式铺面**：西北杂货果酱铺、东北裁缝工坊 + `unlockStage: 1` 休眠气象亭、西南温馨民居 + 西侧小吃摊、东南原木砖石酒馆 + 集市小吃摊。
3. **专属容器与 4 组有限多池 + 阶段补货/休眠气象亭**：
   - **池 1 `m03_street_stalls`**（北缘鲷鱼烧摊 + 西侧/东南共 3 座 `taiyaki_stall`，`instant_free`）：Stage 0 `鲷鱼烧(HS×5, PS×2)`、`“狐不理”包子(HH×5, PH×2)`、`空瓶×5`、`水果刀(st99)×3`；
   - **池 2 `m03_grocery_tavern`**（西北 `jam_shelf` 果酱货架 + 东南 `tavern_crate` 酒箱比例分发）：Stage 0/99 `桔黄色的果酱(HS×5, PS2×2)`、`草莓果酱(HB×5)`、`伏特加(st0×5, st99×10)`、`一杯八分满的啤酒(st99×7)`；Stage 1 `restock` 补货 `草莓果酱(HB)×5`；
   - **池 3 `m03_winter_crafts`**（东北裁缝工坊 + 西南民居共 2~3 座 `craft_chest`，`instant_free`）：Stage 0 `磨刀石×2`、`针线包×5`、`睡衣×5`、`“大眼蛙”布偶×3`、`小型闹钟×3`、`天使玩偶×5`；Stage 1 `restock` 补货 `磨刀石×5`、`针线包×5`；Stage 2 `restock` 补货 `磨刀石×5`、`针线包×5`；
   - **池 4 `m03_alley_traps`**（分散至四角窄巷口 3~4 座小型 `channel_noisy` `trap_locker`）：Stage 0 `钢琴线(TN)×5`、`地雷(TN)×3`、`爆竹×5`、`鞭炮×5`；
   - **1 禁休眠气象亭**（东北 `weather_kiosk`，`unlockStage: 1`）：1 禁广播唤醒刷 `天候棒 × 1`；
   - 天然陷阱：`钢琴线(TO)×5` + `地雷(TO)×3` 封锁内圈穿场窄巷。
4. **全局随机容器、地面直刷与禁区广播机制**：外圈宽街四象限散放 4~5 个 `cardboard_box` / `trash_can`（`scope: global_random`），其余地面散落；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["crash_girl"]`（原 `T92 种火` 延后至 DLC）；预留北缘「鲷鱼烧摊」与东北「气象亭」作为后续 `#26` 交互地标锚点。
6. **专属美术素材清单（18 项，含 L0~L3 分层与 §7.7 光源补件）**：`tile.m03.snow_cobblestone`、`tile.m03.packed_snow_road`、`floor.m03.timber_shop`、`ground_base.m03.snow_town_square`、`floor_patch.m03.timber_shop_edged`、`scenery.m03.cobble_plaza_pad`、`wall.m03.timber_brick_snow`、`wall_corner.m03.timber_brick_snow`、`prop.m03.snowy_pine_bush`、`prop.m03.snowy_pine_tree`、`prop.m03.snow_bench_clean`（替换原白边渗色 `cover_snow_bench.png`）、`prop.m03.street_lantern_post`、`container.m03.taiyaki_stall`、`container.m03.jam_shelf`、`container.m03.tavern_crate`、`container.m03.craft_chest`、`container.m03.trap_locker`、`container.m03.weather_kiosk`。

### 04 · 索拉利斯（`m04_solaris`）— 已定稿

1. **氛围、室内外与天气暴露**：参照塔可夫斯基 **1972 版《索拉里斯》实拍剧照**（终幕低平胶体海小岛 `#243630→#909e9a`、舷窗雾金海面 `#373431→#d5cca7`、冷银灰苏式空间站 `#525b5d→#ccd2dd`）与索德伯格 **2002 版靛紫等离子海脉**（`#130e35→#5756a1`）重制 `v2`：改为 **极低平湿润砾石浅滩环岛（零高崖落差，水体顺滑漫过卵石滩，一眼可读可涉水）** + 雾青灰绿/雾金/靛紫三款胶体海候选用砖 + 拉丝银灰/淡赭锈色复古科幻甲板；室外海岛平台 `isIndoor: false`、`weatherExposure: 1.0`；采用全局规则 #8 方案 B（`baseTerrain: "water"`），涉水移速 `×0.60`、视野 `×0.68`、水域严禁刷物/陷阱/落点。
2. **90×90 反垄断非对称空间分区（海岛 + 可涉水环面）**：
   - **中央**：`[35..55, 35..55]` 无障碍圆形钢制起降台核心枢纽；
   - **内环高风险捷径 vs 外环安全绕行**：4 条窄钢格栅桥直插中央起降台，桥面横设天然 `钢琴线(TO)×4`；外环暗赭色矿物浅滩步道较宽且掩体充足，点缀幽青发光海藻潜行灌木与通用灰箱；最外围为可涉水胶体海（高风险跨环面绕背线）；
   - **四角非对称科考模块**（每角严格仅放 1 座 `hazard_case`，落实反垄断）：西北六边形主气闸舱（`eva_locker` + 终端 + `hazard_case`×1）、东北对称体气象观测台（雷达 + 固定 `weather_box` + `eva_locker` + `hazard_case`×1）、西南胶体潮汐采样栈桥（虹彩潮池 + `sample_vat`×2 + `unlockStage: 2` 休眠 `orbital_pod` + `hazard_case`×1）、东南太空车停机坪（六轮装甲太空车地标 + `sample_vat`×1 + `eva_locker` + `hazard_case`×1）。
3. **专属容器与 3 组有限多池 + 固定终端柜 + 2 禁休眠舱**：
   - **池 1 `m04_eva_gear`**（西北/东北/东南共 3 座 `eva_locker`，`instant_free`）：Stage 0 `【宇航服】(eff=80)×2`、`生命探测器(ER)×5`；Stage 1 `restock` 补货 `【宇航服】(eff=160)×2`；
   - **池 2 `m04_ocean_samples`**（西南×2 + 东南×1 共 3 座 `sample_vat`，`instant_free`）：Stage 0/99 `索拉利斯之雨(HB×10, PB×4)`；
   - **池 3 `m04_expedition_ordnance`**（四角各 1 座、共 4 座小型 `hazard_case`，`channel_noisy`）：Stage 0 `手榴弹×5`、`辐射IED×5`、`钢琴线(TN)×4`、`枪械电池×5`；Stage 1 `restock` 补货 `辐射IED×5`；
   - **东北固定终端箱 `weather_box`**：`fixedItems` 直装 `天气控制器(EW)×1`；
   - **西南 2 禁休眠空投舱 `orbital_pod`**（`unlockStage: 2`）：2 禁广播唤醒刷 `生命探测器(ER)×5`；
   - 天然陷阱：`钢琴线(TO)×4` 横置 4 条内环钢桥捷径。
4. **全局随机容器、地面直刷与禁区广播机制**：外环浅滩陆地四象限散放 4 个 `storage_crate`（`scope: global_random`），严禁在水域刷任何随机物品或箱子；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与事件；预留东南「索拉利斯太空车」（`#26` 跨图高速转移载具/撤离点）与东北「气象控制终端」2 处地标锚点。
6. **专属美术素材清单（18 项，`v2` 电影剧照色调 + 低平浅滩重制）**：`tile.m04.solaris_shoal`、`tile.m04.colloidal_ocean`（已出 `1972 雾青灰绿` / `1972 雾金琥珀` / `1972×2002 靛紫神经脉` 三款无缝候选砖待拍板）、`floor.m04.station_grating`、`ground_base.m04.solaris_island`、`floor_patch.m04.station_grating_edged`、`scenery.m04.helipad_hub`、`scenery.m04.grating_bridge`、`wall.m04.research_module`、`wall_corner.m04.research_module`、`prop.m04.symmetriad_spire`（`v2` 改为低平苔藓礁石浅滩簇）、`prop.m04.alien_kelp_bush`、`prop.m04.radar_dish_decor`、`container.m04.eva_locker`、`container.m04.sample_vat`、`container.m04.hazard_case`、`container.m04.weather_box`、`container.m04.orbital_pod`、`landmark.m04.space_rover`。

### 05 · 指挥中心（`m05_command`）— 已定稿

1. **氛围、室内外与天气暴露**：《大逃杀 BR》海岛军用指挥掩体（潮湿锈迹防爆混凝土 + 深钢灰工业格栅 + 暗红琥珀警戒条 + 冷青雷达柔光）；室内设施 `isIndoor: true`、`weatherExposure: 0.22`；遵循全局规则 #9，室内以「悬挂幕布 / 电缆帘」与「带顶层房顶遮罩的隐蔽暗房」承载 `bushes` 潜行功能。
2. **90×90 反垄断非对称空间分区（四向开放防爆廊门）**：
   - **中央**：`[35..55, 35..55]` 嵌入式全息态势雷达监控大厅（替代原占位 `helipad`），中心圆盘无障碍可战斗，北缘布置弧形控制台；
   - **内圈高危警戒廊 vs 外圈设备检修慢路**：放射状直通警戒廊铺设红黑警戒条与地面激光防御发射器（高伤 `TO` 密集捷径）；外圈检修廊利用服务器矮掩体、幕布与带顶层房顶遮罩的暗房构成隐蔽安全绕行线；东西南北四向防爆廊门开放衔接环面；
   - **四角非对称舱室**（每角严格仅放 1 座 `ammo_case`，落实反垄断）：西北项圈与配发室（工作台 + `tech_rack` + `ammo_case`×1）、东北雷达与破译室（监视墙 + `tech_rack` + **加密保险箱 / 数据终端**地标 + `ammo_case`×1）、西南值班室与配膳间（值班台 + `ration_cabinet`×2 + `ammo_case`×1）、东南后勤与神奇寄放室（`tech_rack` + `ration_cabinet` + **金光神奇寄放箱**地标 + `ammo_case`×1）。
3. **专属容器与 3 组有限多池 + 3 阶段自动防御装置**（严格对齐真实基线 73 件）：
   - **池 1 `m05_guard_armory`**（四角各 1 座小型 `channel_noisy` `ammo_case`，共 19 件）：`手枪子弹(st0×5, st99×5)`、`玩具手枪×2`、`飞刀×2`、`项圈(DH)×5`；
   - **池 2 `m05_command_electronics`**（西北/东北/东南共 3 座 `instant_free` `tech_rack`，共 16 件）：`电池(BE)×5`、`探测器电池(BR)×5`、`某种机械设备(WP)×3`、`某种电子零件(A)×3`；
   - **池 3 `m05_duty_rations`**（西南×2 + 东南×1 共 3 座 `instant_free` `ration_cabinet`，共 8 件）：`饼干(HH×5, st99 PH×3)`；
   - **天然高危陷阱**：`指挥中心防御装置(TO)` 0 禁×10（`eff=400`）、1 禁×10（`eff=500`）、2 禁×10（`eff=600`）分阶段布防于内圈警戒廊与舱口。
4. **全局随机容器、地面直刷与禁区广播机制**：外圈检修廊四象限散放 4 个 `storage_crate` / `cardboard_box`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与事件；保留 2 处 `#26` 交互地标锚点：东北 **「加密保险箱 / 数据终端」**（`landmark.m05.cipher_safe`，保留破译/保险箱玩法）与东南 **「神奇寄放箱」**（`landmark.m05.magic_depot_box`，呼应文案与 `itemdepot` 寄放系统）。
6. **专属美术素材清单（19 项，含 L0~L3 分层、双态电子门、暗房顶层盖板与光源灯带）**：`tile.m05.bunker_concrete`、`floor.m05.command_steel`、`ground_base.m05.command_bunker`、`floor_patch.m05.grating_room_edged`、`scenery.m05.hazard_strip_floor`、`wall.m05.command_bulkhead`、`wall_corner.m05.command_bulkhead`、`prop.m05.blast_door`（闭合/开启双态电子防爆门，Rule #15）、`prop.m05.darkroom_roof`（类草丛暗房顶层不透明遮罩，进入时淡出）、`prop.m05.cable_rack_blind`（室内悬挂幕布）、`prop.m05.ceiling_lamp_strip`（`§7.7` 室内灯带锚点）、`prop.m05.server_cover`、`prop.m05.defense_turret_node`、`container.m05.ammo_case`、`container.m05.tech_rack`、`container.m05.ration_cabinet`、`landmark.m05.tactical_holo_ring`、`landmark.m05.magic_depot_box`、`landmark.m05.cipher_safe`。

### 06 · 梦幻馆（`m06_dream_manor`）— 已定稿

1. **氛围、室内外与天气暴露**：《东方幻想乡》风见幽香「梦幻馆」与月光向日葵花田（象牙石雕公馆 + 黑白棋盘大理石地砖 + 暮色金黄向日葵丛 + 紫红妖怪结界符阵）；宏观默认底值设为半开放公馆+庭院 `isIndoor: false`、`weatherExposure: 0.65`，四角公馆翼楼棋盘地板区标记为室内足迹区（衔接规则 #10 后续地块级室内/室外动态判定）。
2. **90×90 反垄断非对称空间分区（四向开放向日葵花园）**：
   - **中央**：`[35..55, 35..55]` 无障碍圆形黑白棋盘中庭，嵌「向日葵弦月」镶嵌地纹；
   - **内圈高危结界直廊 vs 外圈月光花田绕行路**：4 条斜向棋盘长廊直连四角翼楼，廊内布设紫红妖怪结界符阵（30 个 `梦幻馆防御装置 TO` 高风险捷径）；外圈蜿蜒泥石花田小径由高耸月光向日葵潜行灌木、低矮苔藓石墙与零星木箱构成，四向无缝衔接环面；
   - **四角非对称公馆翼楼 / 花房**（每角严格仅放 1 座 `scythe_rack`，落实反垄断）：西北门卫花房（雕花铁门 + `scythe_rack` + `tile_pile` + `sunflower_planter`）、东北符卡书斋翼（绯红长毯 + `spell_desk`×2 + `scythe_rack` + `tile_pile`）、西南月光温室花房（玻璃石雕凉亭 + **幽香阳伞与月光花座**地标 + `sunflower_planter`×2 + `moonlight_basin` + `scythe_rack`）、东南碎裂棋盘回廊（`tile_pile`×2 + `spell_desk` + `moonlight_basin` + `scythe_rack`）。
3. **专属容器与 5 组有限多池 + 3 阶段自动防御装置**（严格对齐真实基线 68 件）：
   - **池 1 `m06_manor_scythes`**（四角各 1 座 `channel_noisy` `scythe_rack`，反垄断跨四角随机分配）：`镰刀(eff=70)×5` + `艾丽的镰刀(eff=240)×1`；
   - **池 2 `m06_dream_tiles`**（四角共 4 座 `instant_free` `tile_pile`）：`地板砖块(WC)×8`；
   - **池 3 `m06_sunflower_garden`**（西北×1 + 西南×2 共 3 座 `instant_free` `sunflower_planter`）：Stage 0 `向日葵×3` + Stage 1 `restock ×3` + Stage 2 `restock ×3`；
   - **池 4 `m06_spell_archive`**（东北×2 + 东南×1 共 3 座 `instant_free` `spell_desk`）：`空白符卡(X)×10`；
   - **池 5 `m06_moonlight_dew`**（西南×1 + 东南×1 共 2 座 `instant_free` `moonlight_basin`）：`月光碎片(HB)×5`；
   - **天然高危陷阱**：`梦幻馆防御装置(TO)` 0 禁×10（`eff=400`）、1 禁×10（`eff=500`）、2 禁×10（`eff=600`）布防于内圈棋盘直廊与公馆门廊。
4. **全局随机容器、地面直刷与禁区广播机制**：外圈向日葵花田小径散放 4 个 `storage_crate` / `cardboard_box`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与事件；预留 2 处地标锚点：西南花房 **「幽香阳伞与月光花座」**（`landmark.m06.yuuka_parasol_seat`，`#26` 交互预留）与西北 **「梦幻馆雕花铁门」**（视觉剧情地标）。
6. **专属美术素材清单（18 项，含 L0~L3 分层、雕花铁门与绯红长毯补件）**：`tile.m06.manor_garden_grass`、`floor.m06.dream_checkered`、`ground_base.m06.manor_garden`、`floor_patch.m06.checkered_wing_edged`、`scenery.m06.crimson_runner_rug`、`wall.m06.manor_victorian`、`wall_corner.m06.manor_victorian`、`prop.m06.sunflower_bush`、`prop.m06.mossy_garden_wall`、`prop.m06.youkai_ward_node`、`container.m06.scythe_rack`、`container.m06.tile_pile`、`container.m06.sunflower_planter`、`container.m06.spell_desk`、`container.m06.moonlight_basin`、`landmark.m06.dream_mosaic_plaza`、`landmark.m06.yuuka_parasol_seat`、`landmark.m06.wrought_iron_gate`。

### 07 · 清水池（`m07_clear_pool`）— 已定稿

1. **氛围、室内外与天气暴露**：《大逃杀 BR》欧式雕塑公园与澄澈大水池（重构替换旧占位 `school_urban` 教学楼布局）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，西北雕塑长廊 / 西南饮水亭 / 东南管理亭大理石地板标为室内足迹区（规则 #10）；**环形深水池为不可涉水地形**（连续封闭石沿护边 + 无下水台阶 + 深宝蓝青瓷池水，**阻挡玩家步行通行**，但不阻挡子弹与视线；水域严禁刷物/陷阱/NPC/落点）。
2. **90×90 反垄断非对称空间分区（四向开放石灰岩步道）**：
   - **中央**：`[35..55, 35..55]` 干爽无障碍湖心大理石喷泉广场（古典镶嵌纹 + 四角低矮喷泉口）；
   - **不可涉水环形深池 & 4 座拱桥**：深宝蓝青色封闭池壁环绕湖心岛（无任何下水石阶），东西南北 4 座白石拱桥为**唯一**登岛通路（桥头伏 `地雷 TO×5`，强制形成桥头博弈）；
   - **外环欧式步道**：黄杨树篱潜行灌木、大理石长凳、纯装饰欧式雕像柱（视觉障眼法）与通用箱，四向无缝衔接环面；
   - **四角非对称园区**：西北雕塑长廊（`poolside_fountain` + `park_tool_box`）、东北⑨号结霜浅滩（`ice_bucket`×2 + `poolside_fountain`）、西南八角饮水亭与水闸（**清水饮水泉**地标 + `sluice_basket`）、东南公园管理花棚（`ice_bucket` + `sluice_basket` + `park_tool_box`）。
3. **专属容器、3 组有限多池与 `ground_hidden` 隐蔽半身像**（严格对齐真实基线 85 件）：
   - **22 座半身像 → 全量走规则 #11 `ground_hidden` 隐蔽地面掉落**（含 3 组 KEY 系合成关键材料 18 座：`亚由/观铃/渚`、`郁末/瑞佳/枣铃`、`小毬/琴美/SSS团长`，加 4 座鬼作/藤枝作为天然烟雾弹）：**外形口径为手办盲盒/景品式迷你 PVC 半身手办（非古典艺术石雕）**；严禁进容器，全图强分散（间距 `≥ 10m`）；采用 **`~0.45–0.55m` 真实掌上可读微型尺寸**（`BASE_PPM=28 px/m` 实机镜头下仅约 `14–15px`）、**无粗黑描边、边缘羽化、低饱和防跳色（苔绿/浅象牙/暗石板 3 款表面融合款）**，紧贴树篱底、墙角阴影与砖缝暗藏（严禁放大成贴纸摆在开阔地面），不飘名称与动画，靠眼力搜寻；
   - **池 1 `m07_clear_water_fins`**（西北/东北 `poolside_fountain`×2 + 西南/东南 `sluice_basket`×2，共 4 座 `instant_free`）：Stage 0/99 `水(HS) st0×20 + st99×10` + `鲨鱼鳍(PB2×5, st99 HB×1)`（共 36 件）；
   - **池 2 `m07_cirno_ice`**（东北冰霜浅滩×2 + 东南池角×1 共 3 座 `instant_free` `ice_bucket`）：Stage 0 `冰冻青蛙(WC)×10` + `バカ⑨制冰块(HB)×10`（共 20 件）；
   - **池 3 `m07_park_mines`**（西北桥头 + 东南管理亭共 2 座 `channel_noisy` `park_tool_box`）：Stage 99 `地雷(TN)×2`（2 件）；
   - **天然陷阱**：`地雷(TO)` st99×5 守卫 4 座跨池石桥桥头与长廊入口（5 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：外环步道四象限散放 4 个 `trash_can` / `cardboard_box`（`scope: global_random`），严禁在水池内刷任何随机物品或箱子；22 座半身像走 `ground_hidden` 直刷；无额外 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["slip_pool"]`（池畔打滑事件，后续可联动涉水边沿）；预留西南 **「清水饮水泉」**（`landmark.m07.clear_drinking_font`，`#26` 直饮回复/彩蛋交互点）与中央 **「湖心喷泉广场」** 锚点。
6. **专属美术素材清单（18 项 / 20 张 PNG，含 L0~L3 分层、镶嵌地纹、路灯锚点与 3 枚盲盒迷你 PVC 半身手办变体）**：`tile.m07.park_limestone`、`tile.m07.clear_pool_water`（`v2` 深宝蓝不可涉水）、`floor.m07.gazebo_marble`、`ground_base.m07.clear_pool_park`（`v2` 封闭石沿无台阶）、`wall.m07.colonnade_stone`、`wall_corner.m07.colonnade_stone`、`prop.m07.park_hedge_bush`、`prop.m07.ice_patch_decor`、`prop.m07.park_statue_decor`（纯场景欧式石雕景观/掩体，与掉落手办区分）、`prop.m07.park_bench_marble`、`prop.m07.park_lamp_post`（§7.7 暖灯锚点）、`prop.m07.hidden_bust_corner`（`v3` 盲盒式迷你 PVC 半身手办，无黑边低饱和苔绿/象牙/暗影 3 变体）、`container.m07.poolside_fountain`、`container.m07.sluice_basket`、`container.m07.ice_bucket`、`container.m07.park_tool_box`、`landmark.m07.center_fountain_mosaic`、`landmark.m07.clear_drinking_font`。

### 08 · 白穗神社（`m08_shiraho_shrine`）— 已定稿

1. **氛围、室内外与天气暴露**：《AIR》空无一人的海风山丘古神社（暮色靛蓝阴影 + 暖灯石灯笼 + 风化朱红木构 + 桧木本殿 + 飘落白羽）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，本殿 / 社务所 / 神乐殿桧木地板区标为室内足迹区（规则 #10）；西南御手洗锦鲤池复用规则 #8 局部浅水 `"water"`（涉水移速 `×0.60`、视野 `×0.68`、池内禁刷物/陷阱/落点）。
2. **90×90 反垄断非对称空间分区（四向开放参道与林径）**：
   - **中央**：`[35..55, 35..55]` 无障碍石板前庭广场（四角立苔藓石灯笼），南缘跨立朱红大鸟居；
   - **中路直插参道 vs 东西杉林慢路**：穿过鸟居直冲本殿的石板参道为最快捷径（伏 `地雷 TO×3`）；东西两侧古杉与夏草潜行灌木间为安全绕行土径，四向无缝衔接环面；
   - **北侧本殿**：高台桧木本殿（正中供奉 **赛钱箱** + 3 禁休眠 **翼人圣匣**，两侧配 `feather_box` + `talisman_stand`）；
   - **四角非对称园区**（羽毛盒跨四角分散，单座限容 3~4）：西北社务所与绘马架（`omikuji_box`×2 + `vestment_chest` + `feather_box`）、东北古杉樱花坡（`feather_box` + `talisman_stand` + 石灯笼暗匣）、西南御手洗池与手水舍（涉水锦鲤池 + 手水舍 + `talisman_stand` + 石灯笼暗匣）、东南开放神乐殿（`feather_box` + `omikuji_box` + `vestment_chest`）。
3. **专属容器与 5 组有限多池 + 3 禁休眠圣匣**（严格对齐真实基线 72 件）：
   - **池 1 `m08_wing_feathers`**（本殿侧/西北/东北/东南共 4 座 `channel_noisy` `feather_box`）：Stage 0 `白色的羽毛×10` + Stage 1 `restock` `闪耀的羽毛×8` + Stage 2 `restock` `彩虹光芒的羽毛×5`（23 件）；
   - **3 禁休眠圣匣 `wing_reliquary`**（本殿正中祭坛，`unlockStage: 3`）：3 禁广播唤醒刷 `翼人的羽毛×3`（3 件）；
   - **池 2 `m08_omikuji_talismans`**（西北×2 + 东南×1 共 3 座 `instant_free` `omikuji_box`）：`御神签(st0×10, st99×2)` + `空白符卡(st99×10)`（22 件）；
   - **池 3 `m08_spirit_wards`**（本殿/东北/西南共 3 座 `channel_noisy` `talisman_stand`）：Stage 0 `落魂符×5` + Stage 2 `restock` `落魂符×5`（10 件）；
   - **池 4 `m08_shrine_vestments`**（西北 + 东南共 2 座 `instant_free` `vestment_chest`）：`面具×3` + `巫女服×5`（8 件）；
   - **池 5 `m08_shrine_traps`**（西南池畔 + 东北山林共 2 座 `channel_noisy` 石灯笼暗匣）：`地雷(TN)×3`（3 件）；
   - **天然陷阱**：`地雷(TO)×3` 伏于中路参道与本殿入口捷径（3 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：外环林道四象限散放 4 个 `cardboard_box` / `storage_crate`（`scope: global_random`），严禁刷入御手洗池；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；预留 2 处 `#26` 地标锚点：北本殿 **「赛钱箱」**（`landmark.m08.saisen_box`，投币祈福/随机御神签 Buff）与西南 **「手水舍」**（洗尘净化/微弱回体）。
6. **专属美术素材清单（18 项 / 19 张 PNG，含 L0~L3 分层、双态圣匣与新版纯俯视大鸟居）**：`tile.m08.shrine_moss_stone`、`tile.m08.koi_pond_water`、`floor.m08.shrine_hinoki`、`ground_base.m08.shiraho_grounds`、`wall.m08.shrine_timber`、`wall_corner.m08.shrine_timber`、`prop.m08.shrine_cedar_bush`、`prop.m08.stone_lantern`（§7.7 暖灯锚点）、`prop.m08.sakura_canopy_decor`、`prop.m08.feather_petal_decal`、`container.m08.feather_box`、`container.m08.wing_reliquary`（双态）、`container.m08.omikuji_box`、`container.m08.talisman_stand`、`container.m08.vestment_chest`、`landmark.m08.saisen_box`、`landmark.m08.chozuya_basin`、`landmark.m08.torii_gate`（独立升级替代旧扁平 `prop_torii_gate.png`）。

### 09 · 墓地（`m09_graveyard`）— 已定稿

1. **氛围、室内外与天气暴露**：全露天冷月哥特祭品乱葬岗与古老墓园；`isIndoor: false`、`weatherExposure: 1.0`（100% 全露天，无封闭建筑与室内足迹区）。
2. **90×90 全露天不规则空间拓扑（遵循规则 #12 反模板化）**：
   - 中央 `[35..55, 35..55]` 为不规则开阔泥石空地（仅留磨损淡痕，无高墙圆坛），确保安全出生与拉扯；
   - 蜿蜒不对称泥土墓道连通四向开放边界，错落分布歪斜墓碑林、断续黑铁栅栏、枯死老树与东侧浅凹骸骨坑；
   - **16 口外观统一的露天石棺（`grave_coffin`）** 呈有机乱葬聚落散落全图（进一步稀释开出概率，提升盗墓悬念），西北低矮残垣石台露天安放 **1 座 1 禁休眠猩红圣棺（`blood_coffin`）**，西侧立 **「墓地召唤碑」**，墓碑林间散置 **4 座烛火祭龛（`tomb_trap_cache`）**；
   - 窄墓碑缝与石棺周缘密布 70 个三阶段天然落穴陷阱（`TO`），外围干枯黑荆棘潜行灌木与曲折泥径构成安全绕行线。
3. **专属容器与全露天「百棺盗墓」有限多池**（严格对齐真实基线 185 件，核心神器强制异棺）：
   - **16 口露天石棺（`grave_coffin`，全部 `channel_noisy` 沉重推棺读条发声）** 共同承接 **87 件**核心与惊悚混装池（平均每口约 5~6 件，推棺前真假难辨）：
     - **池 1 `m09_exodia_parts`**（`maxPerContainer: 1` **强制分落 5 口不同棺材**）：`st99 「被封印的艾克佐迪亚」/ 左腕 / 右腕 / 左足 / 右足` 各×1（5 件）；
     - **池 2 `m09_dracula_cloaks`**（`maxPerContainer: 1` **强制分落 2 口不同棺材**）：`st0 德古拉的斗篷(DB, eff=520 ∞, [B] 一次性无敌斗篷) × 2`（2 件）；
     - **池 3 `m09_vampire_glory_relics`**（跨 16 口棺材分散，单棺限容 2）：`Vampire Killer×2`、`德古拉的牙×2`、`【纳吉尼的毒牙】×2`、`曾经的荣光-晦暗/巨盾/迷宫 各×2`（12 件）；
     - **池 4 `m09_coffin_cards_and_ghosts`**（混填全 16 口棺材制造真假博弈）：不死族怪兽卡×20 + `「栗子球」×7` + `僵尸带菌者×8` + `沉默磨刀石×8` + Stage 1 `restock` `黑磨刀石×5` + `幽灵×5` + `怨灵×5` + `肥料×10`（68 件）；
   - **1 座露天 1 禁休眠「猩红圣棺」`blood_coffin`**（西北残垣石台，`unlockStage: 1`）：1 禁广播唤醒刷 `鲜红的生血(eff=580)×1`（1 件）；
   - **池 5 `m09_tomb_traps`**（4 座散落墓碑林的 `channel_noisy` `tomb_trap_cache` 烛火墓龛）：Stage 0 `落穴(TN)×7` + Stage 1 `restock` `爆裂装甲(TN)×10` + Stage 2 `restock` `【奈落的落穴】(TN)×10`（27 件）；
   - **天然高危陷阱**：70 个三阶段陷阱卡（`落穴 TO×20` / `爆裂装甲 TO×25` / `【奈落的落穴】 TO×25`）布防于墓碑缝隙与石棺周边（70 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：外围曲折泥径散放 4 个 `cardboard_box` / `storage_crate`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；预留西侧 **「墓地召唤碑」**（`landmark.m09.duel_grave_stele`）交互锚点。
6. **专属美术素材清单（14 项 / 17 张 PNG，含 L0~L3 分层、3 款墓碑变体、双态猩红圣棺与幽光墓灯锚点）**：`tile.m09.graveyard_mud_slate`、`ground_base.m09.graveyard_field`、`wall.m09.iron_fence_ruin`、`wall_corner.m09.iron_fence_ruin`、`prop.m09.thorn_grave_bush`、`prop.m09.gravestone_cover`（3 变体）、`prop.m09.dead_oak_tree`、`prop.m09.pitfall_rune_tile`、`prop.m09.bone_pit_decal`、`prop.m09.tomb_candle_lantern`（§7.7 幽光灯锚点）、`container.m09.grave_coffin`、`container.m09.blood_coffin`（双态）、`container.m09.tomb_trap_cache`、`landmark.m09.duel_grave_stele`。

### 10 · 麦斯克林（`m10_mesklin`）— 已定稿

1. **氛围、室内外与天气暴露**：《重力使命》超重扁平异星「麦斯克林」（暗黑褐压扁层状玄武岩 + 苍青虹彩液态甲烷浅河 + 失事极地科考探测器）；全露天 `isIndoor: false`、`weatherExposure: 1.0`；液态甲烷浅河复用规则 #8 可涉水地形（`baseTerrain: "land"` + 河道 `"water"`，涉液移速 `×0.60`、视野 `×0.68`、河内严禁刷物/落点）；玄武岩阶脊与双陨坑采用规则 #13「单层浅阶伪高低差」（`cover` 矮崖挡走不挡弹 + 斜坡缺口通行）；备注预留远期可选“高重力/高压体力微增耗”环境词条。
2. **90×90 非对称原生空间拓扑（斜贯甲烷冰河 × 坠毁拖痕带）**：
   - 中央 `[35..55, 35..55]` 为开阔黑玄武岩砾石坪（带坠机犁痕，无高墙障碍）；
   - 液态甲烷浅河自西北偏西蜿蜒斜贯至东南偏南，仅设 2 座残骸金属浮桥作干燥快道，其余浅滩可涉液绕背；
   - 西岸为极地探测器失事残骸带（压扁钛金圆盘探测器残骸地标 + 沿拖痕分散 `probe_case` + 河岸 `gas_cylinder_rack` + 紫青压扁异星地衣潜行灌木）；
   - 东岸为单层浅阶层状玄武岩阶脊与土著冰橇营地（`rock_pile` 碎岩堆 + 骨木 `sled_weapon_rack` 长矛架），东北高地浅陨坑与西南尾舱浅陨坑各置 1 座 1 禁休眠圆柱光学载荷舱；四向谷道敞开衔接环面。
3. **专属容器与 4 组有限多池 + 双点 1 禁休眠载荷舱**（严格对齐真实基线 52 件）：
   - **池 1 `m10_probe_comms`**（沿西岸坠毁拖痕分散 4 座 `channel_noisy` `probe_case`）：Stage 0 `手机(X)×5` + `笔记本电脑(X)×5` + `生命探测器(ER)×5`（15 件，防单点秒合移动 PC）；
   - **1 禁双点休眠载荷舱 `m10_st1_optics`**（东北高地×1 + 西南尾舱坑×1，共 2 座 `unlockStage: 1` `optics_pod`）：1 禁广播唤醒分刷 `巨大透镜(WP, eff=150)×3`（3 件，反单点垄断）；
   - **池 2 `m10_methane_chemistry`**（河岸 3 座 `instant_free` `gas_cylinder_rack`）：Stage 0 `甲烷(PB2)×3` + `氯化氢(PB2)×3` + `一氧化二氢(HS)×5`（11 件，真水与毒气混装）；
   - **池 3 `m10_mesklin_spears`**（东岸冰橇营地 2 座 `instant_free` `sled_weapon_rack`）：Stage 0 `长矛(WC, eff=50)×5`（5 件）；
   - **池 4 `m10_gravity_rocks`**（分散全图岩脊下 4 座 `instant_free` `rock_pile`）：Stage 0 `岩石(WC)×10` + Stage 2 `restock` `岩石(WC)×8`（18 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：东西两岸外围谷道散放 4 个 `storage_crate`（`scope: global_random`），严禁刷入液态甲烷河；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；预留西岸 **「坠毁的极地科考探测器」**（`landmark.m10.crashed_polar_probe`，`#26` 数据打捞/移动 PC 联动破译地标）。
6. **专属美术素材清单（14 项 / 15 张 PNG，含 L0~L3 分层、环面无缝甲烷河、规则 #13 斜坡、双态光学舱与晶簇光源锚点）**：`tile.m10.mesklin_basalt`、`tile.m10.methane_river`、`ground_base.m10.mesklin_valley`（Rule #14 环面河道无缝修缝）、`prop.m10.pressure_lichen_bush`、`prop.m10.basalt_slab_cover`（规则 #13 单层矮崖边沿）、`prop.m10.basalt_ramp_scenery`（规则 #13 斜坡过渡）、`prop.m10.hull_bridge_scrap`、`prop.m10.methane_crystal_cluster`（§7.7 青晶光源锚点）、`container.m10.probe_case`、`container.m10.optics_pod`（双态）、`container.m10.gas_cylinder_rack`、`container.m10.sled_weapon_rack`、`container.m10.rock_pile`、`landmark.m10.crashed_polar_probe`。

### 11 · 对天使用作战本部（`m11_anti_angel_hq`）— 已定稿

1. **氛围、室内外与天气暴露**：《Angel Beats!》死后世界战线（SSS）校长室作战本部 × 公会地下铁匠工坊 × 食堂麻婆豆腐茶水间；全室内 `isIndoor: true`、`weatherExposure: 0.22`；遵循规则 #9，室内以「深色遮光幕布 + 顶层房顶遮罩储藏暗格」承担 `bushes` 潜行（零室外绿植草丛）。
2. **90×90 非对称日式校园楼层隔间拓扑（遵循规则 #12 反模板化）**：
   - 横贯东西水磨石主走廊 + 两条错位南北通道（东西南北四向敞开衔接环面）；
   - 中央 `[35..55, 35..55]` 校长室主厅（胡桃木办公桌靠北墙留出中庭战斗空间，双皮沙发低掩体）；
   - 机关连接廊铺设夸张黄红压力踏板与弹簧铁锤轨道警示纹（呼应 `ev: hammer`）；
   - 五大非对称功能间：西北机密会议室、东北钢格栅公会铁匠工坊、西中食堂麻婆豆腐茶水间、西南黑板通讯爆破室、东南沙盘战术模拟室。
3. **专属容器与 5 组有限多池 + 3 座 1 禁休眠「特装机密柜」**（严格对齐真实基线 132 件，清理 2 条 `st1 麻婆豆腐 count=0` 死条目）：
   - **池 1 `m11_sss_firearms`**（跨西北×1 / 东北×2 / 西南×1 / 东南×2 分散 6 座小型 `channel_noisy` `sss_gun_case`，防单人扫光重火器）：Stage 0 枪械与重火器 24 件 + Stage 1 `restock` 升级版 `RPG-7(320)×5 / 标枪(360)×3 / M-200(360)×3`（共 35 件）；
   - **池 2 `m11_sss_ordnance_ammo`**（西南×2 + 东南×1 共 3 座 `channel_noisy` `sss_ammo_crate`）：`手枪子弹×5`、`机枪子弹×5`、`☆三村式爆彈☆×10`（20 件）；
   - **池 3 `m11_guild_workshop`**（东北铁匠工坊×2 + 西南×1 共 3 座 `instant_free` `guild_workbench`）：Stage 0/99 `铁管×3 / 棍棒×5 / 小棍棒×7 / 电焊刀×2 / 钉(5)×10` + Stage 1/2/3 各 `restock` 10 根高阶钉（共 57 件）；
   - **池 4 `m11_office_chairs`**（校长室 + 茶水间共 2 座 `instant_free` `sss_chair_rack`）：Stage 0/99 `★好折凳★(100)×1`、`肩章×3` + Stage 2 `restock` `★好折凳★(200)×1`（5 件）；
   - **池 5 `m11_mapo_tofu`**（西中茶水间 2 座 `instant_free` `mapo_warmer`）：Stage 0 `麻婆豆腐(HB×7, PB×3)`（10 件）；
   - **1 禁休眠「特装机密柜」`m11_st1_distortion`**（西北/东北/东南共 3 座 `unlockStage: 1` `distortion_vault`，配合规则 #12 `maxPerContainer: 1` 强制 3 件不同属性 `『扭曲力场』` 分落 3 座不同机密柜）：1 禁唤醒分刷 `『扭曲力场』×3` + `高级军服×2`（5 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：走廊拐角散放 4 个 `cardboard_box` / `trash_can`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["hammer"]`（夸张陷阱铁锤事件）；预留 2 处 `#26` 地标交互锚点：中央校长室 **「校长作战办公桌」**（`landmark.m11.principal_desk`）与西侧茶水间 **「食堂餐券机」**（`landmark.m11.meal_ticket_machine`）。
6. **专属美术素材清单（19 项 / 20 张 PNG，含 L0~L3 分层、双态特装机密柜、吸顶灯锚点，并复用 `m05` 双态电子门）**：`tile.m11.school_corridor_tile`、`floor.m11.principal_parquet`、`floor.m11.guild_grating`、`ground_base.m11.sss_hq_floorplan`（`--mask` 环面修缝 `v2`）、`wall.m11.school_office_wall`、`wall_corner.m11.school_office_wall`、`scenery.m11.principal_crimson_rug`、`prop.m11.blackout_curtain_alcove`、`prop.m11.booby_trap_plate`、`prop.m11.leather_sofa_cover`、`prop.m11.ceiling_lamp_strip`（§7.7 灯条锚点）、`container.m11.sss_gun_case`、`container.m11.sss_ammo_crate`、`container.m11.guild_workbench`、`container.m11.sss_chair_rack`、`container.m11.mapo_warmer`、`container.m11.distortion_vault`（双态）、`landmark.m11.principal_desk`、`landmark.m11.meal_ticket_machine`（走廊电子门复用 `prop.m05.blast_door`）。

### 12 · 夏之镇（`m12_summer_town`）— 已定稿

1. **氛围、室内外与天气暴露**：《AIR》阳光海滨夏日渔村（海风浅滩 + 混凝土海堤 + 沿海公路 + 日式木屋与海边小酒馆）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，北侧民居/杂货铺/小酒馆与西南救生棚木地板标为室内足迹区（规则 #10）；南北两岸浅海湾复用规则 #8 可涉水地形（`baseTerrain: "land"` + 南北浅海 `"water"`，涉水移速 `×0.60`、视野 `×0.68`、海中严禁刷物）；单层混凝土海堤与双下滩石阶采用规则 #13 单层浅阶伪高低差（`cover` 海堤挡走不挡弹 + 石阶上下）。
2. **90×90 东西向海堤长滩半岛拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - **南北无缝衔接**：北缘（`y=0`）与南缘（`y=90`）均为等色浅海，中轴（`x≈50%`）架设上下完全对位的跨海木栈桥（南栈桥直达南缘、北栈桥自北缘接上村中石巷）；
   - **东西无缝衔接**：左右两边从上到下各带高度完全对齐（`浅海 → 北沙滩 → 沿海松林院边 → 东西柏油公路 → 单层海堤 → 南沙滩 → 浅海`）；
   - **空间布局**：北带错落布置神尾家榻榻米木屋（后院蓝布罩家具堆）、老杂货铺厨具货架、暖光海边小酒馆（侧院蓝布罩家具堆）；中带 `[35..55, 35..55]` 为干燥无障碍村口柏油路十字（北缘立蓝白饮料贩卖机与冷饮箱）；南带为单层海堤双石阶、西南救生棚、金色沙滩、系泊小舟与跨海木栈桥。
3. **专属容器与 4 组有限多池 + 2 座 3 禁休眠「搬家家电库」**（严格对齐真实基线 138 件，清理 3 条 `count=0` 死条目：`st2 碗×0 / st2 锅×0 / st1 潜水服×0`）：
   - **池 1 `m12_seaside_drinks`**（中路贩卖机旁 + 西南沙滩 + 东南/中轴栈道共 3 座 `instant_free` `beach_cooler`）：`水(HS)×20` + `浓厚粘稠果汁(HB×5, PB×5)`（30 件）；
   - **池 2 `m12_cocktail_bar`**（东北小酒馆×2 + 栈道酒摊×1 共 3 座 `channel_noisy` `seaside_bar_rack`，`密封的酒瓶×2` 启用规则 #12 `maxPerContainer: 1` 强制异架）：`咖啡酒(st0×7, st99×2)` + `百利甜(st0×7, st99×2)` + `密封的酒瓶(X)×2`（20 件）；
   - **池 3 `m12_village_kitchen`**（北中杂货铺×2 + 西北厨房×1 + 栈道摊位×1 共 4 座 `instant_free` `kitchen_shelf`）：Stage 0/99 `碗/锅/玻璃杯/杯子/空瓶 各×5` + `水果刀×1` + `甜生姜(HB×1, PB2×4)` + Stage 2 `restock` `玻璃杯×5 / 杯子×3`（39 件）；
   - **池 4 `m12_home_crafts`**（西北民居木橱 + 西南救生棚 + 北中杂货铺共 3 座 `instant_free` `home_cupboard`）：Stage 0 `恐龙玩偶×5 / 救生服×5 / 针线包(6)×5` + Stage 1 `restock` `磨刀石(5)×8` + Stage 2 `restock` `针线包(10)×5 / 磨刀石(8)×4` + Stage 3 `restock` `针线包(20)×5 / 磨刀石(12)×2`（39 件）；
   - **3 禁休眠「搬家家电库」`m12_st3_furniture`**（西北后院 + 东北侧院共 2 座 `unlockStage: 3` `furniture_cache`）：3 禁广播唤醒分刷全套可投掷重家具 `电视机 / 饭桌 / 柜子 / 沙发 / 冰箱 各×2`（10 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：沿海公路与村巷散放 4 个 `trash_can` / `cardboard_box`（`scope: global_random`），严禁刷入南北浅海湾；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["crows"]`（`T92 种火` 延后 DLC）；预留中路 **「夏日浓厚果汁贩卖机」**（`landmark.m12.peach_vending_machine`）与南海岸 **「跨海木栈道码头」** 2 处地标锚点。
6. **专属美术素材清单（12 项）**：`tile.m12.coastal_town_road`、`tile.m12.summer_sea_shallows`、`floor.m12.tatami_wood`、`wall.m12.coastal_house_wall`、`prop.m12.seawall_embankment`、`prop.m12.coastal_pine_bush`、`container.m12.beach_cooler`、`container.m12.seaside_bar_rack`、`container.m12.kitchen_shelf`、`container.m12.home_cupboard`、`container.m12.furniture_cache`、`landmark.m12.peach_vending_machine`。

### 13 · 三体星（`m13_trisolaris`）— 已定稿

1. **氛围、室内外与天气暴露**：《三体》恒/乱纪元交替异星废墟（炙烤黑曜岩焦土 + 阶梯金字塔观测台 + 浸泡池与脱水卷轴 + 巨摆遗迹）；全露天 `isIndoor: false`、`weatherExposure: 1.0`；东北内嵌矩形浸泡池复用规则 #8 可涉水地形（`baseTerrain: "land"` + 池区 `"water"`，涉水移速 `×0.60`、视野 `×0.68`、池内禁刷物）；西北单层黑曜石金字塔底座采用规则 #13 单层浅阶伪高低差（`cover` 矮阶挡走不挡弹 + 双石阶上下）；四周统一黑曜焦土且南北/东西干道精准对位（规则 #14 环面无缝）。
2. **90×90 非对称三体文明遗址拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - 中央 `[35..55, 35..55]` 为无障碍矩形「巨摆弧槽中庭」（地面平嵌铜弧槽 + 北缘双巨柱），南北石道对位 `x≈50%`、东西干道对位 `y≈50%`；
   - 西北单层黑曜石金字塔观测台（顶置 4 禁执剑人威慑台 + 智子 + 二向箔圆筒匣）；东北完全内嵌的矩形浅水「浸泡池」（脱水卷轴堆 + 蓄水石缸 + 水滴舱）；西南炙烤残骸带与浅陨坑（第二座水滴舱 + 终端箱 + 灰晶碎屑潜行带）；东南倾斜雷达监听站残垣（终端箱 + 第二座二向箔圆筒匣）。
3. **专属容器与 4 组有限多池 + 2/3/4 禁分阶段休眠宇宙兵器舱**（严格对齐真实基线 78 件，清理 2 条 `st1/st2 驱云弹 count=0` 死条目）：
   - **池 1 `m13_pendulum_monument`**（中央巨摆侧×2 + 西南×1 + 东南×1 共 4 座 `instant_free` `pendulum_rack`）：`钟摆×15` + `巨大钟摆×5`（20 件）；
   - **池 2 `m13_sophon_field`**（西北/西南/东南共 3 座 `channel_noisy` `sophon_array`）：Stage 0 `超距作用【智子】(50)×5` + Stage 1 `restock` `超距作用【智子】(100)×5`（10 件）；
   - **池 3 `m13_trisolaran_tech`**（西南×2 + 东南×2 共 4 座 `channel_noisy` `trisolaran_terminal`）：Stage 0 `手机×3 / 笔记本×3 / 增幅×3 / 枪械电池×5 / 压缩气罐×5` + Stage 1 `restock` `手机×3 / 笔记本×3 / 增幅×3`（28 件，防单点秒合移动 PC）；
   - **池 4 `m13_rehydration_basin`**（东北浸泡池畔 3 座 `instant_free` `rehydration_cistern`）：`水(HS)×10` + `驱云弹(EW)×3`（13 件）；
   - **2 禁休眠「水滴封存舱」`m13_st2_droplet`**（东北边缘 + 西南陨坑共 2 座 `unlockStage: 2` `cosmic_vault`）：2 禁唤醒各分 2 颗 `强相互作用【水滴】(650)×4`（4 件）；
   - **3 禁休眠「二向箔封装匣」`m13_st3_foil`**（西北台侧 + 东南深处共 2 座 `unlockStage: 3` `cosmic_vault`，规则 #12 `maxPerContainer: 1` 强制异匣）：3 禁唤醒分刷 `维度跌落【二向箔】(700)×2`（2 件）；
   - **4 禁休眠「执剑人威慑台」`deterrence_pedestal`**（西北金字塔顶，`unlockStage: 4`）：4 禁唤醒刷 `奇怪的按钮(Z)×1`（1 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：外围焦土干道散放 4 个 `storage_crate`（`scope: global_random`），严禁刷入浸泡池；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；预留 2 处 `#26` 地标锚点：中央 **「三体巨摆遗迹」**（`landmark.m13.giant_pendulum_arc`）与西北顶 **「监听与威慑开关台」**。
6. **专属美术素材清单（12 项）**：`tile.m13.scorched_obsidian`、`tile.m13.rehydration_water`、`floor.m13.pyramid_basalt`、`wall.m13.trisolaran_monolith`、`prop.m13.ash_ridge_bush`、`prop.m13.dehydrated_scrolls`、`container.m13.pendulum_rack`、`container.m13.sophon_array`、`container.m13.trisolaran_terminal`、`container.m13.rehydration_cistern`、`container.m13.cosmic_vault`、`landmark.m13.giant_pendulum_arc`。

### 14 · 光坂高校（`m14_hikarizaka`）— 已定稿

1. **氛围、室内外与天气暴露**：《CLANNAD》暮色樱花坂道与寂寥光坂高校（**商店图 `tag: "shop"`**）；室外底值 `isIndoor: false`、`weatherExposure: 0.72`，北翼教室/演剧部与理科室/保健室地板区标为室内足迹区（规则 #10）；南侧樱花坂道单层挡土石墙与东西双侧阶采用规则 #13 单层浅阶伪高低差（`cover` 挡走不挡弹 + 中坡/侧阶上下）；南北坂道与东西校园大道严格对位（规则 #14 环面无缝）。
2. **90×90 非对称校园建筑带 + 南向樱花坂道拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - **北翼**：东西两栋无屋顶剖面教学楼（西北教室 + 演剧部，东北理科室 + 保健室），中轴 `x≈50%` 敞开穿廊直贯北缘；
   - **中央前庭**：`[35..55, 35..55]` 无障碍樱瓣校门广场，北廊壁设发光 **「光坂自动售货机商店组」**，东西校园大道精准对位 `y≈50%`；
   - **南带**：单层樱花挡土石墙 + 中央宽坡道（对位 `x≈50%`）+ 东西双侧石阶（伏 `地雷 TO×8` 捷径）、西南冰沙小摊、东南自行车棚与樱树灌木掩体。
3. **专属容器与 6 组语义纯净的有限多池**（严格对齐真实基线 132 件，清理 1 条 `st1 【智代专用熊装】 count=0` 死条目）：
   - **池 1 `m14_classroom_podiums`**（西北教室×2 + 走廊教具柜×1 共 3 座 `instant_free` `chalk_podium`）：`粉笔×3 / 一整盒粉笔(60)×6 / 彩色粉笔×5 / 一整盒彩色粉笔(150)×6 / 粉笔灰×5 / 黑板擦×5 / 巨大三角板(∞)×1 / 巨大圆规(∞)×1 / 拖把×1`（33 件）；
   - **池 2 `m14_science_lab`**（东北理科室 2 座 `instant_free` `science_lab_bench`）：`装有未知试剂的烧瓶(128, [p])×5 / 灯油×5 / 人体模型(∞)×3`（13 件）；
   - **池 3 `m14_infirmary`**（东北保健室 2 座 `instant_free` `infirmary_cabinet`）：`疗伤药(HH×6, PH×4)`（10 件）；
   - **池 4 `m14_drama_and_library`**（西北演剧部×2 + 北翼资料柜×2 共 4 座 `channel_noisy` `drama_club_rack`，启用规则 #12 `maxPerContainer: 1` 强制 3 件 **`【智代专用熊装】`** 异架）：`【智代专用熊装】(80, [G,D])×3 / 光坂高校校服×10 / 椅子(100/150 ∞)各×1 / 《221的照片》(221)×3 / 《广辞苑》(100)×3 / 「电子龙」-仮×20`（41 件）；
   - **池 5 `m14_shaved_ice`**（西南冰沙亭 2 座 `instant_free` `shaved_ice_counter`）：`冰沙(HH×7, PH2×5)`（12 件）；
   - **池 6 `m14_campus_sports_ordnance`**（西南 + 东南共 2 座 `channel_noisy` `sports_locker`）：`木质球棒×3 / 铝球棒(99)×3 / 手枪子弹×5 / 地雷(TN)×4`（15 件）；
   - **天然陷阱**：`地雷(TO)×8` 守卫东西侧石阶捷径与北教学楼窄门廊（8 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：樱花坂道两侧与连廊散放 4 个 `trash_can` / `cardboard_box`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；核心商店地标：中央穿廊北壁 **「光坂自动售货机商店组」**（`landmark.m14.shop_vending_bank`，呼应文案与 `tag: "shop"` 商店入口）。
6. **专属美术素材清单（12 项）**：`tile.m14.sakura_campus_stone`、`floor.m14.classroom_parquet`、`floor.m14.lab_ceramic_tile`、`wall.m14.hikarizaka_school_wall`、`prop.m14.sakura_retaining_wall`、`prop.m14.sakura_hedge_bush`、`container.m14.chalk_podium`、`container.m14.science_lab_bench`、`container.m14.infirmary_cabinet`、`container.m14.drama_club_rack`、`container.m14.shaved_ice_counter`、`landmark.m14.shop_vending_bank`。

### 15 · 守矢神社（`m15_moriya_shrine`）— 已定稿

1. **氛围、室内外与天气暴露**：《东方风神录》妖怪之山风神之湖与守矢神社（冷调高山青苔石、素木桧板与靛蓝白注连绳配色，与 `08 白穗神社` 朱红黄昏彻底差异化）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，东岸守矢本殿、巫女偏亭、南岸蛙祠与西岸木屋标为室内足迹区（规则 #10）；西侧内嵌「风神之湖」采用规则 #8 可涉水浅水地形（移速 `×0.60`、视野 `×0.68`、水中禁刷物）；东岸本殿石基高台采用规则 #13 单层浅阶伪高低差（`cover` 挡走不挡弹 + 东西南石阶上下）；四周统一山林对边衔接且南北/东西山道对位（规则 #14 环面无缝）。
2. **90×90 非对称湖泊御柱圣域拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - **西侧**：完全内嵌的「风神之湖」（不触及任何边界，湖腰跨木桥连通 `y≈50%` 东西山道）+ 环湖不对称矗立 4 根缠注连绳巨型「御柱」；最西湖后林间设静默潜行绕后小径与木亭；
   - **中央**：`[35..55, 35..55]` 为干燥无障碍「湖畔风坪广场」（`x≈50%` 南北山道与 `y≈50%` 东西山道无遮挡十字交汇）；
   - **东侧与南北偏祠**：东侧单层石砌高台承托无屋顶剖面「守矢本殿」（朝南敞开于东西石道）与南侧巫女偏亭；北中岩崖设「神奈子蛇坛」、南中湖湾设「诹访子蛙祠」（均偏置直道东侧，零挡路）。
3. **专属容器与 4 组有限多池 + 本殿固定祭坛 + 1 禁休眠信仰圣匣**（严格对齐真实基线 120 件，0 死条目）：
   - **池 1 `m15_moriya_attire`**（本殿偏室/西岸木屋/南蛙祠共 3 座 `instant_free` `miko_wardrobe`）：`蓝白巫女服(10)×3 / 蛇发饰(125,[c])×5 / 青蛙发卡(125,[I])×5 / 御币(150)×3 / ☆东方电气笛☆(128,[w])×2`（18 件）；
   - **池 2 `m15_moriya_omikuji`**（本殿阶前/中庭湖畔/西岸林亭/南蛙祠共 4 座 `instant_free` `moriya_omikuji_rack`）：`空白符卡×30 / 御神签(st99)×20 / ☆守矢神签☆(st0×7 + st1 restock ×3) / ☆残页的魔导书☆×5`（65 件）；
   - **池 3 `m15_st0_danmaku`**（环湖 4 根御柱底座各 1 座小型 `channel_noisy` `onbashira_talisman_box`，防单点扫空全部灵符）：Stage 0 `弹幕符札(50)×5 / 蛇符【神代大蛇】(180)×5 / 蛙符【操控群蛙】(150,[d])×5 / 开海【海水分开之日】(200,[i])×2 / 天流【天水奇迹】(240)×2 / 神具【洩矢的铁轮】(150,[r])×2` + Stage 1 `restock` `弹幕符札×5`（26 件）；
   - **固定祭坛 `wind_blessing_altar`**（本殿正中 `instant_free` `fixedItems`）：Stage 99 `【风神的神德】(EW)×1`（1 件）；
   - **1 禁休眠「御柱信仰圣匣」`m15_st1_faith_vault`**（东本殿内殿/北神奈子蛇坛/南诹访子蛙祠共 3 座 `unlockStage: 1` `channel_noisy` `faith_reliquary`，启用规则 #12 `maxPerContainer: 1` 强制 `御柱×3` 与 400/500 效高威灵符异匣分散）：Stage 1 `御柱(WP, 180)×3 / 奇迹【神之风】(220)×2 / 【信仰之山】(400)×2 / 祟符【诹访明神】(270,[d])×2 / 乱入【御社神的作祟】(500, stk=1)×1`（10 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：山道与高台阶口散放 4 个 `storage_crate` / `cardboard_box`（`scope: global_random`），严禁刷入风神之湖；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["youkai"]`（`T92 种火` 延后 DLC）；预留东本殿 **「守矢风神祭坛 / 赛钱箱」**（`landmark.m15.moriya_wind_altar`）与环湖 **「巨型御柱」** 作为后续 `#26` 交互装置锚点。
6. **专属美术素材清单（12 项）**：`tile.m15.mountain_cedar_moss`、`tile.m15.wind_lake_water`、`floor.m15.moriya_hinoki`、`wall.m15.moriya_timber_wall`、`prop.m15.shrine_terrace_ledge`、`prop.m15.mountain_cedar_bush`、`prop.m15.onbashira_pillar`、`container.m15.miko_wardrobe`、`container.m15.moriya_omikuji_rack`、`container.m15.onbashira_talisman_box`、`container.m15.faith_reliquary`、`landmark.m15.moriya_wind_altar`。

### 16 · 常磐森林（`m16_viridian_forest`）— 已定稿

1. **氛围、室内外与天气暴露**：《宝可梦》关都常磐森林（幽暗密林斑驳日光 + 经典深翠高草丛伏击迷宫 + 腐木菌环与野果林）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，西北护林木屋与东南守林木屋木地板标为室内足迹区（规则 #10）；纯陆地森林迷宫（无水体，与 `15 守矢神社` 彻底区隔）；四周统一古林对边衔接且南北/东西土径精准对位（规则 #14 环面无缝）。
2. **90×90 非对称高草迷宫与林屋拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - **中央**：`[35..55, 35..55]` 为宽阔无障碍「常磐林间空地」（`x≈50%` 南北土径与 `y≈50%` 东西土径交汇）；
   - **四象限非对称分布**：西北无屋顶剖面「护林木屋与捕虫营地」、东北「野果林与古木菌环」、西南宝可梦经典「高草伏击迷宫」+ 深处「坂木古树桩遗座」、东南无屋顶剖面「守林木屋与野营地」；
   - **高风险伏击与陷阱动线**：天然 `捕兽器(TO)×5` 守卫高草捷径隘口，形成“钻高草抄近道防踩夹/遇伏 vs 走宽土径绕行”博弈。
3. **专属容器与 5 组有限多池 + 固定遗座 + 1 禁休眠训练家箱**（严格对齐真实基线 133 件，0 死条目）：
   - **池 1 `m16_bug_catcher_kit`**（西北营地/中庭边/西南草隙/东南屋旁共 4 座 `instant_free` `bug_catcher_crate`）：`精灵球(10, stk=6)×10 / 独角虫角(15,[p])×5 / 铁甲蛹壳(30,[E])×5 / 蝴蝶鳞粉(20,[p])×5 / 树叶(1)×5`（30 件）；
   - **池 2 `m16_forest_fungi`**（东北×2 + 西北×1 + 西南×1 共 4 座 `instant_free` `mushroom_log`，真毒蘑菇原味混装）：`蘑菇(HS×3, PS×3) / 香菇(HS×8, PS×2) / 松茸(HS×5, PS×5)`（26 件）；
   - **池 3 `m16_woodland_orchard`**（东北果林×2 + 东南×1 + 西中×1 共 4 座 `instant_free` `fruit_basket`，好果/毒果/烂苹果混装）：Stage 0/99 `香蕉(HB×11, PB×3) / 苹果(HB×11, PB×3) / 烂苹果(PB2, 90)×5`（33 件）；
   - **池 4 `m16_poacher_traps`**（西北屋侧 + 东南屋侧共 2 座 `channel_noisy` `hunter_trap_box`）：Stage 99 `捕兽器(TN, 240)×5 / 毒药(Y)×5`（10 件）；
   - **天然陷阱**：Stage 99 `捕兽器(TO, 240)×5` 守卫高草捷径与狭窄林隙（5 件）；
   - **固定林隙遗座 `giovanni_bust_stump`**（西南高草秘境，`instant_free` `fixedItems`）：Stage 0 `坂木老人的半身像(WP, 55, [r])×1`（1 件）；
   - **池 5 `m16_yellow_camp_st0`**（反垄断拆散至四角林间共 4 座小型 `channel_noisy` `trainer_camp_pack`，杜绝单点一键齐集 3 件秒合 `386 效无限弹《小黄的精灵球》`）：Stage 0 `《小黄的草帽》(50)×5 / 《小黄的背心》(60,[G])×5 / 《小黄的钓鱼竿》(50)×5 / 《小黄的行军靴》(50)×5`（20 件）；
   - **1 禁休眠「常磐之力训练家箱」`m16_yellow_camp_st1`**（西北护林木屋 + 东南守林木屋对角 2 座 `unlockStage: 1` `channel_noisy` `viridian_trainer_vault`，启用规则 #12 `maxPerContainer: 1` 强制 4 部位高耐久升级装各分落不同木屋）：Stage 1 `《小黄的草帽》(70)×2 / 《小黄的背心》(80,[G])×2 / 《小黄的钓鱼竿》(70)×2 / 《小黄的行军靴》(70)×2`（8 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：林间主土径两侧散放 4 个 `storage_crate` / `cardboard_box`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["pikachu"]`（林间皮卡丘电击/邂逅事件）；预留西南 **「青苔古树桩遗座」**（`landmark.m16.viridian_glade_stump`）与西北/东南 **「护林补给木屋」** 作为后续 `#26` 交互锚点。
6. **专属美术素材清单（12 项）**：`tile.m16.viridian_forest_floor`、`floor.m16.ranger_cabin_wood`、`wall.m16.ranger_log_wall`、`prop.m16.tall_grass_bush`、`prop.m16.ancient_forest_tree`、`container.m16.bug_catcher_crate`、`container.m16.mushroom_log`、`container.m16.fruit_basket`、`container.m16.hunter_trap_box`、`container.m16.trainer_camp_pack`、`container.m16.viridian_trainer_vault`、`landmark.m16.viridian_glade_stump`。

### 17 · 常磐台中学（`m17_tokiwadai`）— 已定稿

1. **氛围、室内外与天气暴露**：《科学超电磁炮》学园都市「学舍之园」常磐台中学（冷峻银白未来派混凝土 + 电青玻璃能量导槽 + 修剪黄杨玫瑰园 + 警示红琥珀自动防卫节点，与 `02 RF高校` / `11 作战本部` / `14 光坂高校` 视觉彻底区隔）；室外底值 `isIndoor: false`、`weatherExposure: 0.72`，西北宿舍楼、东北高压实验翼与西南玻璃研习室标为室内足迹区（规则 #10）；四周统一学舍之园绿化廊边且南北/东西林荫主道精准对位（规则 #14 环面无缝）。
2. **90×90 非对称学舍之园四区 + 阶梯式防卫网拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - **中央**：`[35..55, 35..55]` 为平坦无障碍八角形「电磁石板广场」（地嵌青光电纹，无凸起喷泉挡道，南北 `x≈50%` 与东西 `y≈50%` 干道十字贯通）；
   - **四区非对称布局**：西北「常磐台女子宿舍楼」（暖橡木地板）、西南「黄杨玫瑰灌木潜行园 + 玻璃研习室」、东北「超能力高压实验翼」（蓝灰防静电地砖）、东南「风力发电塔基与机电维护坪」；
   - **防卫网博弈动线**：天然 3 阶段递增 `学院都市防御装置(TO, 400/500/600)×21` 沿建筑正门与内圈直插捷径分层部署，迫使玩家在“硬闯高压自动防卫线抢近路”与“走外圈黄杨树篱/廊道潜行绕侧”间权衡。
3. **专属容器与 5 组有限多池 + 1 禁休眠学园机密舱 + 21 座阶梯自动防卫网**（严格对齐真实基线 93 件，清理 1 条 `st1 某种电子零件 count=0` 死条目）：
   - **池 1 `m17_dorm_wardrobe`**（西北宿舍 208 室×2 + 西南研习室×1 共 3 座 `instant_free` `dorm_wardrobe`）：`安全裤(DB, 5, stk=200)×5 / 媚药(HS×2, HH×2, PH×5, eff=200)`（14 件）；
   - **池 2 `m17_vending_kiosks`**（中庭东北缘 + 西南露台 + 东南步道共 3 座 `instant_free` `academy_vending`，呼应“踢自动售货机”名场面）：`硬币(GBe, stk=10)×10` + Stage 0 `红石榴汁(HS, 75×2)×7` + Stage 2 `restock` `红石榴汁×7`（24 件）；
   - **池 3 `m17_esper_audio`**（东北实验翼 + 西南研习室对角 2 座 `channel_noisy` `esper_audio_terminal`，启用规则 #12 `maxPerContainer: 1` 强制 2 份 `【幻想御手】` 异台分落）：Stage 0 `【幻想御手】(MV, +25全熟练×2)×2 / 随身听(A, [W])×2`（4 件）；
   - **池 4 `m17_esper_power_lab`**（东北高压实验室×2 + 东南风塔坪×1 共 3 座 `channel_noisy` `hv_coil_rack`，对 `造雾设备×2` 与 `某种机械设备×2` 启用 `maxPerContainer: 1`）：Stage 0 `高压线圈(120)×3 / 某种机械设备(100)×2 / 某种电子零件×4` + Stage 99 `造雾设备(EW)×2`（11 件）；
   - **池 5 `m17_fuel_and_fuze`**（东南机电坪×1 + 西南维护间×1 + 西北后勤间×1 共 3 座 `channel_noisy` `maintenance_locker`）：Stage 0 `轻油(PS2, 200)×10 / 信管(X)×6`（16 件）；
   - **1 禁休眠「学园都市机密舱」`m17_st1_academy_vault`**（东北洁净室 + 西北宿管安保室共 2 座 `unlockStage: 1` `channel_noisy` `academy_tech_vault`，启用规则 #12 `maxPerContainer: 1` 强制 1 禁 `【幻想御手】×2` 异舱）：Stage 1 `【幻想御手】(MV, +25全熟练×2)×2 / 天候棒(EW)×1`（3 件）；
   - **天然递增防卫网（21 件）**：`st0 学院都市防御装置(TO, 400)×7` + `st1 (500)×7` + `st2 (600)×7`（严密布防内圈通道与实验翼入口）。
4. **全局随机容器、地面直刷与禁区广播机制**：外圈林荫道与树篱旁散放 4 个 `storage_crate` / `trash_can`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；预留 2 处 `#26` 地标锚点：东南 **「学园都市风力发电塔基」**（`landmark.m17.wind_turbine_base`）与中庭 **「电磁自动售货机（踢机彩蛋/硬币交互）」**。
6. **专属美术素材清单（13 项）**：`tile.m17.academy_white_paving`、`floor.m17.dorm_cream_parquet`、`floor.m17.esper_lab_tile`、`wall.m17.tokiwadai_modern_wall`、`prop.m17.academy_hedge_bush`、`prop.m17.academy_defense_node`、`container.m17.dorm_wardrobe`、`container.m17.academy_vending`、`container.m17.esper_audio_terminal`、`container.m17.hv_coil_rack`、`container.m17.maintenance_locker`、`container.m17.academy_tech_vault`、`landmark.m17.wind_turbine_base`。

### 18 · 秋之镇（`m18_autumn_town`）— 已定稿

1. **氛围、室内外与天气暴露**：《ONE～辉之季节～》暮秋伤感昭和商店街（暗调落叶红枫与金黄银杏 + 暖琥珀灯火木造商铺 + 复古红邮筒，与 `03 雪之镇`、`12 夏之镇` 形成鲜明四季对照）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，西北刃物/餐具商铺、东北喫茶店、西南牛奶汤馆与东南家具电器行地板区标为室内足迹区（规则 #10）；四周统一落叶街边且南北商店街与东西横街精准对位（规则 #14 环面无缝）。
2. **90×90 非对称昭和商店街十字街区拓扑（遵循规则 #12 反模板化 + 规则 #14 环面对边无缝）**：
   - **中央**：`[35..55, 35..55]` 为宽阔无障碍「秋枫十字街口广场」（`x≈50%` 南北商业街与 `y≈50%` 东西横街贯通，东北街角立复古圆筒红邮筒地标）；
   - **四街区非对称分布**：西北「刃物五金铺 + 餐具百货」狭巷双联铺、东北「秋日喫茶店 + 红枫口袋公园 + 露天茶摊」、西南「长森牛奶铺与牛肉汤洋食馆 + 餐具外摊」、东南「复古家具电器行（双展厅）+ 街边奶箱与五金摊」；
   - **战斗动线**：无天然 `TO` 陷阱，主打多店铺门廊拉扯、窄巷穿插与红枫树丛潜行。
3. **专属容器与 4 组商铺有限多池 + 3 禁休眠复古家具电器行**（严格对齐真实基线 101 件，0 死条目）：
   - **池 1 `m18_cutlery_whetstone`**（西北刃物铺×2 + 东南五金摊×1 共 3 座 `instant_free` `cutlery_counter`）：Stage 0 `菜刀(35, stk=6×2 & stk=8×1 共3) / 水果刀(Z)×2 / 厨师帽(DH, 50)×3 / 磨刀石(eff=2)×8` + Stage 1 `restock` `磨刀石(eff=4)×4` + Stage 2 `restock` `磨刀石(eff=6)×2`（22 件）；
   - **池 2 `m18_tableware_market`**（西北餐具百货×2 + 窄巷货架×1 + 西南外摊×1 共 4 座 `instant_free` `tableware_shelf`）：Stage 0 `碗×3 / 锅×3 / 玻璃杯×3 / 杯子(stk=30)×8 / 空瓶×3` + Stage 2 `restock` `碗×3 / 锅×5 / 玻璃杯×5 / 杯子(stk=20)×5`（38 件）；
   - **池 3 `m18_autumn_teahouse`**（东北喫茶店×2 + 枫林露天推车×1 共 3 座 `instant_free` `teahouse_counter`）：Stage 0 `立顿茶包(HB, 15)×5 / 果汁(HH, 25)×5 / 炒冰(HS, 35)×2` + Stage 2 `restock` `立顿茶包×8`（20 件）；
   - **池 4 `m18_nagamori_diner`**（西南长森牛奶汤馆×2 + 东南街角奶箱×1 共 3 座 `instant_free` `milk_diner_cooler`，真/毒牛奶原味混装）：Stage 0 `牛肉汤(HB, 80×2)×7` + Stage 99 `长森牛奶(HS, 55×3)×8 / 长森牛奶(PS, 55×3)×1`（16 件）；
   - **3 禁休眠「复古家具电器行」`m18_st3_furniture_shop`**（东南电器家具行前后双展厅共 2 座 `unlockStage: 3` `furniture_showroom`）：3 禁广播唤醒分刷全套可投掷大件 `电视机(30)×1 / 饭桌(30)×1 / 柜子(30)×1 / 沙发(30)×1 / 冰箱(35,[i])×1`（5 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：商店街巷口与枫树下散放 4 个 `cardboard_box` / `trash_can`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留 `events: ["crows"]`（暮秋乌鸦群事件，`T92 种火` 延后 DLC）；预留东北街角 **「昭和复古圆筒红邮筒」**（`landmark.m18.autumn_postbox`）与西南 **「长森牛奶冷柜」** 作为后续 `#26` 交互地标锚点。
6. **专属美术素材清单（12 项）**：`tile.m18.autumn_brick_street`、`floor.m18.shophouse_wood`、`floor.m18.retro_cafe_tile`、`wall.m18.showa_storefront_wall`、`prop.m18.autumn_maple_bush`、`prop.m18.autumn_streetlamp_bench`、`container.m18.cutlery_counter`、`container.m18.tableware_shelf`、`container.m18.teahouse_counter`、`container.m18.milk_diner_cooler`、`container.m18.furniture_showroom`、`landmark.m18.autumn_postbox`。

### 19 · 精灵中心（`m19_pokecenter`）— 已定稿

1. **氛围、室内外与天气暴露**：《宝可梦》经典红白精灵中心医疗设施（暮色弱光临床珍珠白 + 珊瑚红边 + 无菌浅青手术瓷砖 + 暖琥珀治疗槽，与 `05 指挥中心` 暗黑地堡、`11 作战本部` 胡桃木校舍彻底差异化）；呼应文案「巨大的建筑物内」，将原占位 `isIndoor: false / 1.0` 校正为 **100% 全室内 `isIndoor: true`、`weatherExposure: 0.0`**；全图采用规则 #9 淡薄荷半透明病房隔离帘承载 `bushes[]` 潜行区（零室外绿植）；四面外墙对位开启东西/南北玻璃自动门通道（规则 #14 环面无缝）。
2. **90×90 非对称全室内医疗中心平面拓扑（遵循规则 #12 反模板化 + 规则 #9 隔离帘 + 规则 #14 环面对边无缝）**：
   - **中央**：`[35..55, 35..55]` 为宽阔无障碍「精灵中心中庭候诊大厅」（地面平嵌珊瑚红白精灵球地纹，`x≈50%` 南北主廊与 `y≈50%` 东西连廊直通四边玻璃门），中庭东北侧退缩设弧形 **「自动恢复医疗台（6 暖光治疗槽）」** 与 **「PC 通讯终端」**；
   - **四翼非对称分布**：西北「医护更衣室 + 高危冷链库」、东北「主配药房与急救药局」、西南「浅青无菌手术室」、东南「静养病房（隔离帘潜行迷宫）+ 后置隔离冷库」。
3. **专属容器与 5 组语义纯净的医疗有限多池**（严格对齐真实基线 109 件，0 死条目）：
   - **池 1 `m19_pharmacy_potions`**（东北主药房×2 + 西南手术室北壁×1 + 东南病房×1 共 4 座 `instant_free` `medicine_cabinet`，真/毒药剂原味混装）：`st0/99` `疗伤药(HH×8, PH×4, eff=40)`、`st0` `伤药(HH×10, PH×1, eff=60) / 好伤药(HH×5, PH×1, eff=120) / 营养饮料(HS×5, PS×2, eff=75)`（36 件）；
   - **池 2 `m19_ailment_dispensary`**（东北药局×2 + 东南静养病房×1 共 3 座 `instant_free` `ailment_shelf`）：`st0` `全恢复药剂(Ca, stk=1)×5` + `st99` `解毒剂(Cp)×6 / 烧伤药剂(Cu)×4 / 解冻药水(Ci)×4 / 麻痹药剂(Ce)×4 / 清醒药剂(Cw)×4`（27 件）；
   - **池 3 `m19_surgical_tray`**（西南手术室×2 + 东南病房×1 共 3 座 `instant_free` `surgical_cart`）：`st0/99` `针筒(WK, 10, stk=2)×20`（`st0×15 + st99×5`）+ `st0` `雾岛 圣的手术刀(WC, 72)×3 / 雾岛 圣的手术刀(WK, 72)×3`（26 件）；
   - **池 4 `m19_nurse_locker`**（西北医护更衣室×2 + 东南值班柜×1 共 3 座 `instant_free` `nurse_locker`，对 `白衣×3` 启用规则 #12 `maxPerContainer: 1` 强制 3 件 100 效强甲分落 3 柜）：`st0` `白衣(DB, 100, stk=20)×3 / 护士帽(DH, 30, stk=8)×5`（8 件）；
   - **池 5 `m19_biohazard_fridge`**（西北高危冷链库 + 东南隔离冷库对角 2 座 `channel_noisy` `biohazard_cooler`，对 `装有H173的注射器×2` 启用规则 #12 `maxPerContainer: 1` 强制异柜）：`st99` `毒药(Y)×10 / 装有H173的注射器(Y)×2`（12 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：四向走廊壁龛散放 4 个医疗风 `storage_crate` / `trash_can`（`scope: global_random`）；无 `ground_forced`，无阶段休眠容器（全量 109 件均为 `st0/99`）。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定 NPC 与旧事件；核心 `#26` 地标交互钩子：中庭 **「自动恢复医疗台」**（`landmark.m19.healing_machine_bay`，呼应文案「机器为人治疗伤口和恢复精力」，后续接入定时/消耗回血回体互动装置）与 **「PC 通讯终端」**（`landmark.m19.pc_link_terminal`）。
6. **专属美术素材清单（12 项）**：`tile.m19.pokecenter_lobby_tile`、`floor.m19.surgical_aqua_tile`、`floor.m19.ward_cream_tile`、`wall.m19.pokecenter_coral_wall`、`prop.m19.ward_privacy_curtain`、`prop.m19.recovery_bed_cover`、`container.m19.medicine_cabinet`、`container.m19.ailment_shelf`、`container.m19.surgical_cart`、`container.m19.nurse_locker`、`container.m19.biohazard_cooler`、`landmark.m19.healing_machine_bay`、`landmark.m19.pc_link_terminal`。

### 20 · 春之镇（`m20_spring_town`）— 已定稿

1. **氛围、室内外与天气暴露**：《CLANNAD》衰败萧条的春日暮色小镇（低饱和淡绿春草 + 裂纹褪色灰泥 + 飘零淡粉落樱 + 古河面包房暖光烤炉，与 `14 光坂高校` 校园、`18 秋之镇` 红枫商业街彻底区隔）；室外底值 `isIndoor: false`、`weatherExposure: 1.0`，西北古河面包房/闭店老宅、东北杂物铁棚与东南团子铺地板标为室内足迹区（规则 #10）；东北单层樱花堤岸采用规则 #13 单层浅阶伪高低差（`cover` 挡走不挡弹 + 双阶上下）；四周统一褪色春樱街边且南北/东西道路精准对位（规则 #14 环面无缝）。
2. **90×90 非对称萧条春日小镇拓扑（遵循规则 #12 反模板化 + 规则 #13 单层浅阶 + 规则 #14 环面对边无缝）**：
   - **中央**：`[35..55, 35..55]` 为宽阔无障碍「落樱石砖小镇广场」（`x≈50%` 南北老街与 `y≈50%` 东西樱道十字贯通）；
   - **四街区非对称分布**：西北「古河面包房（暖光玻璃柜 + 后厨砖炉）与闭店空宅」、东北单层石砌「樱花公园高台（规则 #13）与废弃涂装杂物铁棚」、西南荒废长草「河岸棒球草地（锈蚀挡球网矮掩体 + 休息长凳 + 路边团子摊）」、东南「团子大家族杂货铺与褪色街角钟台」。
3. **专属容器与 3 组语义纯净的有限多池**（严格对齐真实基线 48 件，0 死条目）：
   - **池 1 `m20_furukawa_bakery`**（西北古河面包房玻璃展示柜×2 + 后厨冷却架×1 共 3 座 `instant_free` `bakery_display`，原味保留 **1/3 超强回复 + 2/3 早苗剧毒** 经典开盲盒刺激感）：`st0` `仙贝面包(HS×2, PS×4, eff=90×2) / 彩虹光芒的面包(HH×2, PH2×4, eff=250×2) / 海星面包(HB×2, PB×4, eff=135×2)`（18 件）；
   - **池 2 `m20_dango_family`**（东南团子大家族铺×2 + 西南路边和果子摊×1 共 3 座 `instant_free` `dango_shelf`）：`st0` `团子玩偶(X)×5 / 水果刀(Z)×2` + `st99` `团子(WC, 1, stk=25)×10`（17 件）；
   - **池 3 `m20_riverside_hardware`**（东北高台废弃铁棚×2 + 西南棒球草地木箱×1 共 3 座 `instant_free` `town_shed_crate`）：`st0` `喷雾器罐(Y)×10 / 棒球(WC, 12, stk=15)×3`（13 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：老街人行道与公园阶口散放 4 个 `cardboard_box` / `trash_can`（`scope: global_random`）；无 `ground_forced`，无阶段休眠容器（全量 48 件均为 `st0/99`）。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件（`T92 种火` 延后 DLC）；预留 2 处 `#26` 地标交互锚点：西北 **「古河面包房暖光砖炉」**（`landmark.m20.furukawa_brick_oven`）与东南街角 **「褪色小镇时钟公告座」**（`landmark.m20.spring_town_clock`）。
6. **专属美术素材清单（12 项）**：`tile.m20.faded_spring_street`、`floor.m20.bakery_timber`、`floor.m20.faded_shop_tile`、`wall.m20.weathered_town_wall`、`prop.m20.spring_embankment_ledge`、`prop.m20.spring_blossom_bush`、`prop.m20.sandlot_backstop_fence`、`container.m20.bakery_display`、`container.m20.dango_shelf`、`container.m20.town_shed_crate`、`landmark.m20.furukawa_brick_oven`、`landmark.m20.spring_town_clock`。

### 21 · 圣Gradius学园（`m21_st_gradius`）— 已定稿

1. **氛围、室内外与天气暴露**：《少女巡航机》表里双面学园基地（表面红砖象牙石贵族女校偏翼 + 内里深钢灰停机坪、军械提货舱与密集防爆掩体，彻底打破大十字马路套路）；室外底值 `isIndoor: false`、`weatherExposure: 0.72`，离散分布的贵族更衣室与军械/通讯机库地板标为室内足迹区（规则 #10）；四周统一深灰停机坪外坪与错位窄巷入口（规则 #14 环面无缝且无贯通直道）。
2. **90×90 中央停机坪 + 离散基地 + 杂乱密掩体反视距拓扑（遵循规则 #12 + 规则 #14）**：
   - **废除大十字主干道**：中央 `[35..55, 35..55]` 为干燥无障碍 **「中央停机坪」**（无字母标、仅同心起降环纹），外圈紧贴错位斜置的混凝土防爆导流墙、货箱托盘与离散建筑转角，彻底截断出坪后的所有长直枪线；
   - **四周离散设施与杂乱窄巷**：8 座体量不一的离散红砖校舍偏翼与钢甲地堡舱不规则错落环绕（正北/正南/正东/正西均设挡位建筑），构成纵横曲折的短距 CQB 窄巷与高密度掩体群（有效直视射界刻意压缩至约 8~12m），防止落地圣 G 摸到射系武器的幸运玩家原地架枪白嫖开刷；
   - **环面窄巷衔接**：四边对位预留 2 处错开窄巷出入口（南北 `x≈26% / 74%`、东西 `y≈26% / 74%`），入内即被防爆墙折转挡线，兼顾环面穿行与反长直枪线；**不做独立地下室场景（避免层间判定问题），全图保持单一地表平面**。
3. **专属容器与 4 组离散有限多池 + 1/2 禁休眠地面加密舱 + 14 座三阶防线**（严格对齐真实基线 154 件，0 死条目，极致反垄断分散）：
   - **池 1 `m21_ordnance_ammo`**（4 座小型 `channel_noisy` `ammo_pallet` 藏于外圈 4 处不同杂乱巷湾，防单点扫光全部重装弹）：`st0` `重装子弹(GBh, stk=5)×15 / 手枪子弹(GB, ovStk=10)×1 / 机枪子弹(GBr)×1 / 枪械电池(GBe)×1` + `st1 restock` `手枪子弹×5 / 机枪子弹×5 / 枪械电池×3`（31 件）；
   - **池 2 `m21_st0_ranged_armory`**（6 座小型 `channel_noisy` `angel_weapon_pod` 散落于 6 栋独立离散设施/暗巷掩体后）：`st0` `老式火枪(40)×5 / 60mm火神炮×5 / 120mm火神炮×4 / 环形激光/高性能子机/单发榴弹炮/黑洞激光/单向火箭炮/贯穿激光/连射激光/精神震荡弹/音波装备/热源制导导弹 各×3` + `st1 restock` `老式火枪(50)×2`（46 件）；
   - **池 3 `m21_melee_and_comms`**（3 座 `channel_noisy` `academy_ops_locker` 分置 3 处不同通讯/军械舱，防一键秒合 `移动PC`）：`st0` `『风魔激光刃』(70)×5 / 『心灵激光鞭』(70)×3 / 非法枪械部件×3 / 手机×3 / 笔记本电脑×3`（17 件）；
   - **池 4 `m21_angel_wardrobe`**（4 座 `instant_free` `pilot_wardrobe` 分置离散红砖女校更衣/飞行整备室，对 `飞行员服×2 / 公主服×2 / 银白裙×3 / 高性能制服×3` 启用规则 #12 `maxPerContainer: 1`）：`st0` `『天使队』制服(120,[G])×5 / 飞行员服×2 / 公主服×2` + `st1 restock` `『天使队』制服G(200,[G,D])×5 / 银白裙(75,[A,a])×3` + `st2 restock` `高性能『天使队』制服(221,[A])×3`（20 件）；
   - **1 禁休眠「地面军械提货舱」`m21_st1_underground_vault`**（外圈 3 处远离停机坪的 `unlockStage: 1` `channel_noisy` 地面常规容器 `underground_hatch_vault`，**仅作普通地面容器交互、不切地下室场景**，对 `高性能双重激光×2 / 奥丁巨核装备×2` 启用 `maxPerContainer: 1`）：`st1` `高性能环形激光(300)×4 / 高性能黑洞激光(300)×4 / 高性能双重激光(450)×2 / 心灵圣水(573)×3 / 风魔手中剑(573)×3 / 奥丁巨核装备(600)×2`（18 件）；
   - **2 禁休眠「决战兵器空投舱」`m21_st2_legendary_pod`**（外围 3 处深巷防爆凹位 `unlockStage: 2` `channel_noisy` `valkyrie_drop_pod`，对 `干扰用强袭装备×3 / 对舰用闪击装备×3` 启用 `maxPerContainer: 1`）：`st2` `干扰用强袭装备(540)×3 / 对舰用闪击装备(540)×3 / 传说中的旋风激光(1146,[N,Z])×1 / 传说中的穿刺激光(1146,[n,Z])×1`（8 件）；
   - **天然 3 阶段自动防线（14 件）**：`st0 机枪防线(TO, 400)×6` + `st1 火炮防线(TO, 500)×4` + `st2 电脑防线(TO, 600)×4`，守卫出停机坪的快捷折巷与提货舱入口。
4. **全局随机容器、地面直刷与禁区广播机制**：离散小巷掩体旁散放 4 个 `storage_crate`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：保留并记录高危空中事件钩子 **`events: ["angel_barrage"]`**（未来扩展「直升机空中巡航事件」：直升机沿随机空中航道在地图上空盘旋，对暴露空地实施扫射与轰炸，与中央停机坪和外圈密集掩体巷战形成天然联动，后续单独设计实装）；预留中央 **「战术停机坪」**（`landmark.m21.central_helipad`）作为 `#26` 地标锚点。
6. **专属美术素材清单（14 项）**：`tile.m21.tarmac_academy_apron`、`floor.m21.pilot_dorm_wood`、`floor.m21.hangar_steel_deck`、`wall.m21.gradius_brick_steel_wall`、`prop.m21.angled_blast_barrier`、`prop.m21.academy_tactical_hedge`、`prop.m21.defense_line_turret`、`container.m21.ammo_pallet`、`container.m21.angel_weapon_pod`、`container.m21.academy_ops_locker`、`container.m21.pilot_wardrobe`、`container.m21.underground_hatch_vault`、`container.m21.valkyrie_drop_pod`、`landmark.m21.central_helipad`。

### 22 · 初始之树（`m22_origin_tree`）— 已定稿

1. **氛围、室内外与天气暴露**：北欧世界树意象 × KEY 社四季圣地纪念碑（纯开放暮色翡翠草坪 + 正中央唯一参天巨木「初始之树」+ 环绕大树的春夏秋冬四座纪念台；**全图零土路、零建筑、零额外大树**）；全露天 `isIndoor: false`、`weatherExposure: 1.0`；四季台采用规则 #13 单层浅阶草丘矮坎（`cover` 挡走不挡弹 + 石阶上下）；四边全开放纯草坪天然 100% 环面无缝（规则 #14）。
2. **90×90 正中孤树 + 四季环绕纯草坪拓扑（遵循规则 #12 + 规则 #13 + 规则 #14）**：
   - **正中央 `(45, 45)`**：唯一参天巨木 **「初始之树」**（实心树干碰撞核紧凑控在约 `4×4m`，外周 `[35..55, 35..55]` 保留宽阔可通行草坪环带，确保传送与落点自然环绕树下，树冠采用高空半透明叠层渲染），辐射盘根间嵌 **3 处发光「奇迹树洞」**；
   - **春夏秋冬四台环绕**：东「春之台（落樱）」、南「夏之台（暖阳）」、西「秋之台（红枫）」、北「冬之台（雪花）」环绕中央大树坐落于单层青苔草丘上，彼此间全为无道路纯草坪；
   - **草坪掩体与潜行**：四周开放草坪间自然点缀三叶草野花潜行丛与青苔矮石，兼顾纯净意境与野外拉扯掩体。
3. **专属容器与 3 组有限多池 + 三座独立玩偶台 + 五禁递进奇迹树洞**（严格对齐真实基线 95 件，0 死条目）：
   - **池 1 `m22_memorial_keepsakes`**（春夏秋冬四台旁各 1 座、共 4 座 `instant_free` `memorial_satchel`）：`st0` `红色的发圈(DH, 37)×5 / 带翅膀的书包(DA, 37)×5 / 桔黄色的大衣(DB, 37,[I])×5`（15 件，月宫亚由全套）；
   - **三座独立玩偶纪念台**（分落三季不同台面，防一键秒合 `333 效恐龙喷火分队`）：东·春之台 `m22_doll_dango`（`st0 团子玩偶×3`）、南·夏之台 `m22_doll_dino`（`st0 恐龙玩偶×3`）、北·冬之台 `m22_doll_angel`（`st0 天使玩偶×3`）（共 9 件；西·秋之台承托纪念石凳与野餐篮，呼应《ONE》暮秋余韵）；
   - **池 2 `m22_meadow_picnic`**（春夏秋冬四台旁各 1 座、共 4 座草坪野餐篮 `instant_free` `picnic_basket`）：`st0` `杏仁豆腐(HB, 77)×37 / 柠檬汁(HS, 75×2)×7` + `st99` `杏仁豆腐×7` + `st2 restock` `柠檬汁×5`（56 件）；
   - **池 3 `m22_origin_miracles`**（环绕正中央大树盘根的 3 处发光 `channel_noisy` `miracle_root_hollow`，**全 5 禁期分阶段 `restock` 结实** + 规则 #12 `maxPerContainer: 1` 强制每禁期每树洞恰绽 1 颗）：`st0` `奇迹-白魔法(1232×1)×3` → `st1` `奇迹-幻想(2343×2)×3` → `st2` `奇迹-永恒(3454×3)×3` → `st3` `奇迹-希望(4565×4)×3` → `st4` `奇迹-友情(5676×5)×3`（15 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：四季台外围草坪散放 4 个木质 `storage_crate` / `cardboard_box`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件（`T92 种火` 延后 DLC）；核心 `#26` 地标交互锚点：正中央 **「初始之树本体」**（`landmark.m22.origin_world_tree`）与环绕四座 **「春夏秋冬四季纪念台」**。
6. **专属美术素材清单（9 项，零土路/零建筑）**：`tile.m22.emerald_meadow_grass`、`prop.m22.meadow_slope_ledge`、`prop.m22.clover_meadow_bush`、`prop.m22.ancient_root_cover`、`container.m22.memorial_satchel`、`container.m22.season_doll_monument`、`container.m22.picnic_basket`、`container.m22.miracle_root_hollow`、`landmark.m22.origin_world_tree`。

### 23 · 幻想世界（`m23_fantasy_world`）— 已定稿

1. **氛围、室内外与天气暴露**：《CLANNAD》少女与人偶的荒芜白雪幻想世界（冷月暮蓝无垠雪原 + 锈蚀废铁飞艇残骸 + 半埋残破时空表盘 + 淡金青微光「光玉」，零房屋、零松林、零道路，与 `03 雪之镇` 暖灯城镇彻底区隔）；全露天 `isIndoor: false`、`weatherExposure: 1.0`；蜿蜒雪丘矮坎采用规则 #13 单层浅阶伪高低差；四边全开放纯雪原天然 100% 环面无缝（规则 #14）。
2. **90×90 自由有机荒芜雪原拓扑（彻底摆脱十字路四象限 + 规则 #13/#14）**：
   - **中央**：`[35..55, 35..55]` 为开阔无障碍风蚀雪原空地，两条柔和蜿蜒的弧形单层风蚀雪脊斜贯西北与西南外弧并留平滑雪坡上下；
   - **非对称遗迹与掩体**：东南雪谷半埋核心地标 **「废铁木骨小飞艇残骸」**，西北雪丘平嵌无刻度 **「残破时空表盘遗迹」**；全图散落半埋废铁齿轮掩体与枯白覆雪芦苇灌木潜行丛，主打纯净寂寥的高视野荒原拉扯与雪脊卡位。
3. **专属容器与 2 组分散有限多池 + 1 禁休眠时空冰晶匣**（严格对齐真实基线 14 件精简高质装备，0 死条目）：
   - **池 1 `m23_st0_phantom_relics`**（全图 5 处离散覆雪废铁遗物堆 `channel_noisy` `scrap_relic_pile`，配合规则 #12 `maxPerContainer: 1` 强制 0 禁 5 件幻之装备打散至 5 个不同雪堆，杜绝一箱摸齐整套）：`st0` `幻之盔(DH, 70)×1 / 幻之甲(DB, 70,[q])×1 / 幻之手镯(DA, 70)×1 / 幻之靴(DF, 70)×1 / 幻之刃(WK, 80)×1`（5 件）；
   - **池 2 `m23_st0_familiars`**（全图 3 处远距微光雪环 `instant_free` `light_orb_cradle`，启用 `maxPerContainer: 1` 每环恰含 1 枚）：`st0` `幻之使魔(X, 70)×3`（3 件）；
   - **1 禁休眠「时空冰晶封存匣」`m23_st1_phantom_cache`**（东南飞艇旁 / 西北表盘旁 / 西南雪脊共 3 座 `unlockStage: 1` `channel_noisy` `chrono_snow_coffer`，均匀分散 6 件 1 禁升级装）：`st1` `幻之盔(DH, 80)×1 / 幻之甲(DB, 80)×1 / 幻之手镯(DA, 80)×1 / 幻之靴(DF, 80)×1 / 幻之刃(WK, 80)×1 / 幻之使魔(WD, 80,[d])×1`（6 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：雪脊与残骸外围散放 4 个覆雪 `storage_crate`（`scope: global_random`）；无 `ground_forced`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件（`T92 种火` 延后 DLC）；预留 2 处 `#26` 地标交互锚点：东南 **「废铁小飞艇残骸」**（`landmark.m23.scrap_airship_wreck`）与西北 **「残破时空表盘遗迹」**（`landmark.m23.shattered_clock_dial`）。
6. **专属美术素材清单（9 项，零道路/零房屋）**：`tile.m23.desolate_snowfield`、`prop.m23.snow_ridge_ledge`、`prop.m23.frost_drift_bush`、`prop.m23.rusted_scrap_cover`、`container.m23.scrap_relic_pile`、`container.m23.light_orb_cradle`、`container.m23.chrono_snow_coffer`、`landmark.m23.scrap_airship_wreck`、`landmark.m23.shattered_clock_dial`。

### 24 · 永恒的世界（`m24_eternal_world`）— 已定稿

1. **氛围、室内外与天气暴露**：《ONE～辉之季节～》超现实「永恒的世界」（无边暮紫星云倒影镜面虚空——呼应文案「脚下已经看不见什么地面了」；漂浮洁白大理石记忆残片、超现实白色旧木门窗框与银紫梦境雾霭潜行云团，与 `00 无月之影`、`23 幻想世界` 彻底区隔）；全露天 `isIndoor: false`、`weatherExposure: 1.0`；四边全开放无缝星云空镜天然 100% 环面衔接（规则 #14）。**镜面与漂浮渲染/物理实现规范**：① 镜面地面物理走普通全速陆地（`baseTerrain: "land"`，无减速），客户端 `groundTiling` 叠加低透明慢速偏移星云层（微视差 `tilePosition`）+ 移动脚步涟漪（复用 `fxLayer` 池化光环）+ `actorGroundGfx` 轻量化翻转低透明倒影（`scale.y = -0.65, alpha ≈ 0.22`，零全屏 RenderTexture 开销）；② 漂浮星纹/光环纯装饰无碰撞，置于 `sceneryLayer` 慢速自转与呼吸透明度，空中星尘花瓣复用 `weatherPass` 粒子；③ 漂浮残片/门窗框/容器服务端保持严格固定静态碰撞体（矮浮石 `cover` 挡走不挡弹，断柱/高门框 `wall`/`pillar` 挡弹挡视线，容器固定 AABB，雾霭走 `bushes[]`），仅在客户端渲染层执行纯视觉 `float_bob` 上下微浮与阴影反相缩放。
2. **90×90 自由漂浮记忆残片空镜拓扑（彻底非十字/非四象限 + 规则 #12/#14）**：
   - **中央**：`[35..55, 35..55]` 为澄明无障碍星辉涟漪空镜；
   - **非对称遗迹与掩体**：东北偏东飘浮碎石岛承托孤单 **「白色课桌与丝带」** 地标，西南偏西静卧 **「残破新月石门与星环」** 地标；全图不规则漂浮洁白大理石残片、白色门窗框掩体与银紫半透明雾霭潜行带（承载 `bushes[]`，零绿色草丛），营造轻盈空灵的异界追逐与错位拉扯。
3. **专属容器与 3 组反垄断有限多池**（严格对齐真实基线 18 件有效物品，清理 6 条 `st1 count=0` 死条目）：
   - **池 1 `m24_eternal_armor`**（全图 4 处不规则浮石岛上的 `channel_noisy` `mirror_shard_coffer`，对 4 个部位各自启用规则 #12 `maxPerContainer: 1` 防止同匣连出重复部位）：`st0` `永恒之盔(DH, 70)×3 / 永恒之甲(DB, 70)×3 / 永恒之手镯(DA, 70)×3 / 永恒之靴(DF, 70)×3`（12 件）；
   - **池 2 `m24_eternal_daggers`**（3 处远距星纹 `channel_noisy` `floating_blade_pedestal`，启用 `maxPerContainer: 1` 每环恰含 1 组）：`st0` `永恒飞刃(WC, 70, stk=200, [r])×3`（3 件）；
   - **池 3 `m24_eternal_buckets`**（3 处涟漪孤立点位 `instant_free` `eternal_bucket_shrine`，启用 `maxPerContainer: 1` 每座恰含 1 只）：`st0` `永恒之桶(X, 110)×3`（3 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：碎石浮片边缘散放 4 个漂浮银白木箱 `storage_crate`（`scope: global_random`）；无 `ground_forced`，清理 6 条 `st1 count=0` 死条目后无阶段休眠容器。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件（`T92 种火` 延后 DLC）；预留 2 处 `#26` 地标交互锚点：东北东 **「记忆孤桌残岛」**（`landmark.m24.eternal_memory_desk`）与西南西 **「永恒新月镜门」**（`landmark.m24.eternal_gate_ring`）。
- **验收记录（`已验收`，11 键 / 12 PNG，`90×90` 比例）**：地砖 `m24_eternal_sky_mirror.png` 已绑定 `m24_concept.png` 重出 `v3` 低饱和灰蓝-暮青镜面云海（`RGB≈82,91,139`, `S=0.41`, 分离对称余弦无缝 `tb=2.02 [0.89×] / lr=1.76 [0.90×]`）；运行期星辰闪烁与漂移特效遵循 `§7.7` 净底规范不烘入静态贴图，交由 `renderer.ts` / `#35` 以程序化微星（约 `420` 颗）、稀疏 `4-pt` 细芒（`4–9px`）与 `26` 枚暖金/淡青星屑实现，**完整闪烁与漂移周期放慢至预览的 `1/10` 速（约 `25s` 慢呼吸循环）**，并叠加低透明翻转倒影（`scale.y=-0.65, alpha≈0.22`）。
6. **专属美术素材清单（9 项，零道路/零建筑/零绿植）**：`tile.m24.eternal_sky_mirror`、`prop.m24.memory_shard_cover`、`prop.m24.floating_doorframe_cover`、`prop.m24.eternal_mist_veil`、`container.m24.mirror_shard_coffer`、`container.m24.floating_blade_pedestal`、`container.m24.eternal_bucket_shrine`、`landmark.m24.eternal_memory_desk`、`landmark.m24.eternal_gate_ring`。

### 25 · 妖精驿站（`m25_fairy_station`）— 已定稿

1. **氛围、室内外与天气暴露**：《宝可梦》妖精林间驿站 × 弃置全息练功前哨（暮色暗翡翠野花草坪、4 座造型各异的无顶剖面木石小屋、青紫全息训练盘与外围暖光石圈营火；无柏油路/大十字土路、无水域）；室外林地 + 敞开小屋 `isIndoor: false`、`weatherExposure: 1.0`（待后续规则 #10 按脚踩 `floor_wood` 动态下调室内暴露）；四边全开放野花草坪天然满足规则 #14 环面无缝衔接。
2. **90×90 多屋分流与营火环带布局（规则 #12/#14）**：
   - **中央**：`[35..55, 35..55]` 为开阔无障碍草地，中心平嵌圆形青紫 **「全息训练盘」**（外缘 3 根发射柱，无阻塞出生点的实心体）；
   - **四角 4 座无顶剖面小屋**：NW 较大主屋（带木门廊、暖光提灯与空白木告示牌）、NE L 型副屋、SW 带柴堆前哨屋、SE 紧凑休憩屋，将稀有经验药 `奇异甜食` 彻底分散至四屋与室外；
   - **北侧建筑夹道焦点的石台**：NW 与 NE 两座小屋之间设苔石台放置 1 座高收益 **「中央强化药大宝箱」**（`channel_noisy` 开箱读条，易遭两翼小屋拉枪伏击）；
   - **外围 6 处石圈营火营地 & 4 张树桩桌**：均匀散落外围林间空地，辅以练功木桩、低矮苔石掩体与暗紫蕨类灌木（`bushes[]`）构成非单调拉扯动线。
3. **专属容器与 4 组防垄断有限多池**（严格对齐真实基线 6 行 / 28 件，0 死条目）：
   - **池 1 `m25_fairy_candies_st0`**（4 座小屋室内各 1 + 4 处室外树桩桌各 1，共 8 座 `instant_free` `fairy_candy_jar`，启用规则 #12 `maxPerContainer: 1` 彻底杜绝经验糖扎堆）：`st0` `奇异甜食(ME, 12×2) ×8`（8 件）；
   - **池 2 `m25_fairy_candies_st1`**（4 座小屋内东角各 1，共 4 座 `unlockStage: 1` `channel_noisy` `holo_training_pod`，启用 `maxPerContainer: 1`）：`st1` `奇异甜食(ME, ovStk=4) ×4`（4 件）；
   - **池 3 `m25_central_elixir_chest`**（NW 与 NE 两屋间石台 1 座 `channel_noisy` `grand_elixir_chest`）：`st0` `攻击之源(MA, 12×2) ×1 + 防御之源(MD, 12×2) ×1` 及 `st1 restock` `攻击之源(ovStk=4) ×1 + 防御之源(ovStk=4) ×1`（4 件，两阶段各含 1 组强化药）；
   - **池 4 `m25_campfire_elixirs`**（外围 6 处营火营地各 1 座 `instant_free` `campfire_pack`，启用 `maxPerContainer: 1` 严格每火每阶段仅 1 瓶）：`st0` `攻击之源 ×3 + 防御之源 ×3` 及 `st1 restock` `攻击之源(ovStk=4) ×3 + 防御之源(ovStk=4) ×3`（12 件）。
   - *合成链注*：`攻击之源` 同时作为 `『巨兽鲨』` 合成链关键素材，分散营火与中央大箱提供低/高风险双路线获取。
4. **全局随机容器、地面直刷与禁区广播机制**：小屋檐角与石墙外围散放 4 个木质 `storage_crate`（`scope: global_random`）；无 `ground_forced`；1 禁广播同步触发 4 座室内 `holo_training_pod` 解锁与中央大宝箱/6 处营火药包 `restock`。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件与固定 NPC；预留中央 **「全息训练盘」**（`landmark.m25.holo_training_pad`，后续承载 `GA-04` 全息对练/熟练度训练）与 NW 门廊空白木告示牌交互文案挂点。
6. **专属美术素材清单（12 项）**：`tile.m25.fairy_glade_meadow`、`floor.m25.cottage_oak_plank`、`wall.m25.fairy_cottage_wall`、`prop.m25.fairy_fern_bush`、`prop.m25.training_dummy_cover`、`prop.m25.holo_emitter_pylon`、`prop.m25.campfire_hearth`、`container.m25.fairy_candy_jar`、`container.m25.campfire_pack`、`container.m25.grand_elixir_chest`、`container.m25.holo_training_pod`、`landmark.m25.holo_training_pad`。

### 26 · 键刃墓场（`m26_keyblade_graveyard`）— 已定稿

1. **氛围、室内外与天气暴露**：《王国之心》古战场焦土峡谷（呼应原版 `location/26.jpg` 与既有 `ground_wasteland_grave` 的深焦褐/炭灰龟裂裂土基调；零建筑、零道路、零水体、零绿植，点缀扭曲无叶枯树、玄武岩断碑与暗赤血灰旋涡）；全露天室外 `isIndoor: false`、`weatherExposure: 1.0`；四边保留宽阔裂土荒原与内缩对称岩坎，满足规则 #14 环面无缝衔接。
2. **90×90 全剑冢荒原与内缩岩坎布局（规则 #12/#13/#14）**：
   - **中央**：`[35..55, 35..55]` 为浅凹圆形古战陨坑（全速穿行无障碍）；
   - **西北与东南内缩单层风蚀岩坎**：约 1m 视觉落差（规则 #13，挡走不挡弹），以清晰碎石坡道与地面衔接，并向画幅内缩确保四边环面出口全开；
   - **枯树、残刃与暗赤潜行**：散落焦枯扭曲无叶枯树（`withered_dead_tree`）、断碑柱、锈断键刃丛掩体，以及挂载 `bushes[]` 的暗赤血灰潜行旋涡（`blood_ash_whirl_bush`，彻底替代绿草）。
3. **专属容器与全剑冢拔剑四池拆分**（严格对齐真实基线 15 行 / 60 件全 `WK` 斩系键刃，0 死条目；**全图共 18 座剑冢 = 0 禁 15 座 + 1 禁 3 座，所有模板启用 `maxPerContainer: 1` 且容器硬上限 `maxItems: 5`，确保每座剑冢内绝无同名剑且总量 `≤ 5` 把**）：
   - **池 A `m26_oathkeeper_flames`**（5 座 **「炎息剑冢」** `flame_keyblade_mound`，底座炽橙余烬烈焰特效，每座固定必含 1 把）：`st0` `冰封的『Oathkeeper』(30/10, [u]) ×5`（5 件）；
   - **池 B `m26_oblivion_frosts`**（5 座 **「寒霜剑冢」** `frost_keyblade_mound`，底座苍蓝冰晶寒雾特效，每座固定必含 1 把）：`st0` `冰封的『Oblivion』(30/10, [i]) ×5`（5 件）；
   - **池 C `m26_keyblade_mounds_regular`**（均摊至全部 15 座 0 禁剑冢 = `5 炎息 + 5 寒霜 + 5 荒野古剑冢`，全部 10 种常规键刃各自 `maxPerContainer: 1`）：`st0` `『午夜钟声』(160,[w])×6`、`『王国之键D』(168)×5`、`『约定守护』(77,[r])×5`、`『寻星勇者』(90,[d])×5`、`『英雄之证』(50,[r])×5`、`『王国之键』(134)×4`、`『地裂坚刃』(140,[c])×4`、`『大地尽头』(180,[c])×4`、`『去往黎明』(188,[e])×3`、`『精灵之翼』(160,[e])×3`（44 件；均摊每座 2~3 把，叠加炎/霜冢的 1 把冰封刃后所有 0 禁剑冢严格落在 3~4 把 `≤ 5` 且无重复，亦防单冢凑齐 3 把 `『午夜钟声』` 速合 `电子马克笔`）；
   - **池 D `m26_st1_apex_mounds`**（3 座外围 1 禁休眠 **「冰火圣剑冢」** `apex_sealed_mound`，`unlockStage: 1`，`channel_noisy`，底座冰晶与余烬双息交织，3 种均 `maxPerContainer: 1`）：`st1` `冰封的『χ-blade』(60/3,[p,u,i])×2`、`冰封的『虚空装备』(40/4,[p,w])×2`、`冰封的『无名』(40/4,[u])×2`（6 件，每座精确 2 把不重复）。
   - *合成链定位*：`『Oathkeeper』+『Oblivion』→『Two Become One』` 为 `Last Remote`（`悲叹之种 + 《寻星流奥义书》 + D.D.D + 『Two Become One』`）前置材料，因 `Last Remote` 真正门槛在于大量金钱，本图不人为封卡双刃，直接通过炎/冰特效剑冢明确指引玩家博弈拔取。
4. **全局随机容器、地面直刷与禁区广播机制**：外围岩脚散放 4 个焦土风化 `storage_crate`（`scope: global_random`）；无 `ground_forced`；1 禁广播唤醒 3 座冰火圣剑冢。
5. **事件、NPC 动线与 `#26` / 渲染阶段 3 预留**：保留 `events: ["kagari_graveyard"]`（「篝火之瞳」），**明确登记后续接入渲染阶段 3 视线干扰管线，以鬼影闪现特效 + 玩家短暂视线模糊/干扰呈现**（具体参数留待后续专题设计）；中央 `ancient_clash_crater` 预留 `#26` 古战回响/彩蛋交互锚点。
6. **专属美术素材清单（11 项，零房屋/零道路/零水体/零绿草）**：`tile.m26.ochre_wasteland_dust`、`prop.m26.canyon_mesa_ledge`、`prop.m26.withered_dead_tree`、`prop.m26.rusted_keyblade_thicket`、`prop.m26.blood_ash_whirl_bush`、`prop.m26.ruined_monolith_pillar`、`container.m26.keyblade_mound`、`container.m26.flame_keyblade_mound`、`container.m26.frost_keyblade_mound`、`container.m26.apex_sealed_mound`、`landmark.m26.ancient_clash_crater`。

### 27 · 花菱商厦（`m27_hanabishi_mall`）— 已定稿

1. **氛围、室内外与天气暴露**：《星之梦 planetarian》停电漏雨的废弃百货与顶层天象馆（潮湿裂纹灰白水磨石地砖 + 碎玻璃与浅积水反光、西北深靛蓝星毯天象馆、东北微光自动售货机凹角；零绿植、零柏油路）；破损天窗微漏雨的废弃室内商场 `isIndoor: true`、`weatherExposure: 0.22`；四边全开放水磨石通道满足规则 #14 环面无缝衔接。
2. **90×90 非对称废墟商场与天象馆分区（规则 #9/#14）**：
   - **中央**：`[35..55, 35..55]` 为平整无障碍、受上方破损天窗冷月光与窗格投影照亮的湿滑水磨石中庭；
   - **西北**：弧形无顶剖面 **「花菱天象馆」**（深蓝星纹地毯、弧形绒布座椅排、双球光学天象投影仪 **「耶拿小姐」** 与入口破损深蓝丝绒暗帘）；
   - **东北**：黑暗角落中仍通电泛暖青微光的 **「自动售货机群」**（`shop` 商店地标），斜向直冲近道由 1 枚天然激活 `TO` 地雷把守、外侧留安全绕行廊；
   - **西南**：锈蚀坍塌自动扶梯残骸、碎裂玻璃柜台、停电商铺杂货货架与试衣间暗帘；
   - **东南**：水泥维修储藏隔间（4 座重型锈蚀铁柜，正门缺口由第 2 枚天然 `TO` 地雷把守）。
3. **专属容器与三池拆分 + 天然激活地雷**（严格对齐真实基线 5 行 / 28 件，0 死条目）：
   - **池 1 `m27_scrap_bouquets`**（5 处散落天象馆入口、中庭边缘与商铺的 `instant_free` `bouquet_display_stand`，启用 `maxPerContainer: 1`）：**`st99`（每禁刷新）`垃圾花束(WC, 40/1) ×5`**（5 件/禁）；
   - **池 2 `m27_mall_salvage`**（6 处废弃商铺 `instant_free` `mall_salvage_shelf`，`电池` 启用 `maxPerContainer: 1`）：`st0` `电池(BE, 1/1) ×5` + `打火机(Y, 1/1) ×8`（13 件，兼顾多条火/电/爆系合成催化剂）；
   - **池 3 `m27_war_mines_tn`**（4 处东南维修隔间 `channel_noisy` `war_salvage_locker`，每柜精确 2 枚）：`st0` `地雷(TN, 300/1) ×8`（8 件，与日常货架彻底隔离）；
   - **天然激活陷阱 `TO`（不入容器）**：`st0` `地雷(TO, 300/1) ×2`（2 件，分别把守中庭直冲东北售货机近道与东南铁柜正门缺口，侧翼均留安全绕行路线，贯彻规则 #7）。
4. **全局随机容器、地面直刷与禁区广播机制**：严守规则 #9 以破损天象馆丝绒幕布/试衣间暗帘（`tattered_drape_curtain` 挂载 `bushes[]`）替代草丛；商铺死角散放 4 个废墟纸箱 `cardboard_box`（`scope: global_random`）；无 `ground_forced`；每禁广播触发 `st99` 5 座花艺托座 `垃圾花束` 刷新。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件与固定地图 NPC（`T14 讲解员/战斗模式 梦美` 属全图数据碎片池，与本图强题材呼应）；东北 **「微光自动售货机群」**（`landmark.m27.powered_vending_bank`）承载 `shop` 商店地标；西北 **「光学投影仪·耶拿小姐」**（`landmark.m27.jena_projector`）预留 `#26` 星空投影/天象讲解彩蛋。
6. **专属美术素材清单（12 项，零绿植/零柏油路）**：`tile.m27.ruined_mall_terrazzo`、`floor.m27.planetarium_carpet`、`wall.m27.ruined_mall_wall`、`prop.m27.tattered_drape_curtain`、`prop.m27.shattered_display_counter`、`prop.m27.theater_seat_row`、`prop.m27.collapsed_escalator`、`container.m27.bouquet_display_stand`、`container.m27.mall_salvage_shelf`、`container.m27.war_salvage_locker`、`landmark.m27.jena_projector`、`landmark.m27.powered_vending_bank`。

### 28 · FARGO前基地（`m28_fargo_base`）— 已定稿

1. **氛围、室内外与天气暴露**：《MOON.》蓝靛横纹弧形舱壁废墟研究基地（呼应原版 `location/28.jpg`；暗钢蓝环氧树脂地坪、倒塌灰白混凝土碎板、龟裂发光青蓝电路玻璃柱；零绿植、零柏油路）；局部塌顶的密闭/地下废墟设施 `isIndoor: true`、`weatherExposure: 0.22`；四边中央主廊及四隅外廊完全对称开放，满足规则 #14 环面无缝衔接。
2. **90×90 弧形圆厅、安全箱与分层雷区布局（规则 #7/#9/#14）**：
   - **中央圆厅**：`[35..55, 35..55]` 为平整无障碍圆形废墟大厅，北缘弧形破损接待台内置 **「FARGO 神奇安全箱」**（`landmark.m28.fargo_safebox_vault`），东西两侧立龟裂电路玻璃柱；
   - **四角有机弧形翼舱**：NW/SW 为高压电击与工程器材翼，NE/SE 为军需地雷与异常兵器收容翼；外圈保留低雷绕行窄廊；
   - **三档天然 `TO` 雷区分带随机（`trapZones`）+ 原版持续叠加**：① `st99 地雷(TO, 300) ×8` 分带布于中央圆厅连接四翼的 4 条内环近道与十字主干廊中段，**每禁按原版持续累加不截断上限**（中央出生区、北缘安全箱前 4m 扇区与最外圈窄廊保底零预设雷）；② `st0 ★阔剑地雷★(TO, 450) ×4` 分带布于四翼面向中庭的主缺口门道（每翼 1 枚带内随机，外廊侧门/垂帘潜行口安全绕行）；③ `st1 ★中子地雷★(TO, 800) ×3` 随 1 禁唤醒 NW/NE/SE 3 座收容舱同步埋于各舱门前 `4~8m` 扇形警戒带（所有天然 `TO` 仍守 `MinTrapLootClearanceM = 3.2m` 不贴箱重叠）。
3. **专属容器与 7 组防垄断有限多池 + 15 枚天然 `TO` 陷阱**（严格对齐真实基线 25 行 / 145 件：`WP:42, WD:44, WK:2, TN:42, TO:15`，0 死条目）：
   - **天然激活陷阱 `TO`（15 件，不入容器）**：`st99 地雷(300) ×8`（每禁叠加）+ `st0 ★阔剑地雷★(450) ×4` + `st1 ★中子地雷★(800) ×3`；
   - **池 1 `m28_mine_crates_st99`**（8 座走廊 `channel_noisy` `mine_ordnance_crate`，每禁每箱 4 枚）：`st99 地雷(TN, 300) ×32`（32 件/禁）；
   - **池 2 `m28_heavy_mines`**（4 座南北防爆隔间 `channel_noisy` `blast_mine_locker`，`★阔剑地雷★` 启用 `maxPerContainer: 1`）：`st0 ★阔剑地雷★(TN, 450) ×4` + `st1 restock ★中子地雷★(TN, 800) ×6`（10 件）；
   - **池 3 `m28_scrap_melee_racks`**（8 处碎板墙根 `instant_free` `scrap_tool_rack`，`钉棍棒(120)` 与 `电焊刀` 启用 `maxPerContainer: 1`）：`st0` `铁链(65)×12`、`铁棒(80)×8`、`钉棍棒(60)×7`、`钉棍棒(120)×3`、`电焊刀(WK, 80,[e,u])×2`（32 件）；
   - **池 4 `m28_shock_lockers`**（5 处蓝纹实验舱 `channel_noisy` `shock_restraint_locker`，`☆电击器☆` 与 `电击鞭` 各自 `maxPerContainer: 1`）：`st0` `☆电击器☆(100,[e])×5` + `电击鞭(64,[e])×5` + `st1 restock ☆电击器☆(160,[e])×2`（12 件）；
   - **池 5 `m28_dud_bomb_bins`**（7 处碎混凝土堆旁 `instant_free` `dud_bomb_bin`，7 种哑弹均 `maxPerContainer: 1`，每桶 3 枚不重样）：`st0` 焦臭/微温/开孔/泥泞/变形/裂缝/潮湿的哑弹 `(WD, 150/1,[d])` 各 ×3（21 件）；
   - **池 6 `m28_tactical_bomb_cases`**（5 处实验室 `channel_noisy` `detonator_case`，`☆遥控炸弹☆` 启用 `maxPerContainer: 1`）：`st0` `定时炸弹(60/15)×10` + `☆遥控炸弹☆(120/8)×5`（15 件）；
   - **池 7 `m28_staged_psi_vaults`**（NW/NE/SE 3 座 `unlockStage: 1` `channel_noisy` `psi_ordnance_vault`，`★玩具直升机炸弹★` 每舱 `≤2`、`【心灵风暴】` 启用 `maxPerContainer: 1`）：`st1 ★玩具直升机炸弹★(180/14)×5` + `st2 restock 【心灵风暴】(256/6,[w,d])×3`（8 件）。
4. **全局随机容器、地面直刷与禁区广播机制**：严守规则 #9 以破损暗蓝防尘隔离塑帘/垂落线缆（`fargo_containment_curtain` 挂载 `bushes[]`）替代绿草；走廊死角散放 4 个金属 `storage_crate`（`scope: global_random`）；无 `ground_forced`；每禁广播叠加刷新 `st99` 8 枚 `TO` 地雷与 8 座地雷木箱 `TN` 补货，1 禁唤醒 3 座收容舱并同步埋入 3 枚 `★中子地雷★(TO)`，2 禁触发收容舱 `【心灵风暴】` 补货。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件与固定 NPC；中央北缘 **「FARGO 神奇安全箱」**（`landmark.m28.fargo_safebox_vault`）承载原版 `$depots` 物品寄放功能，与 `06 梦幻馆` 保险箱互为双寄放地标。
- **验收记录（`已验收`，16 键 / 17 PNG，`90×90` 比例）**：舱壁墙体已升级 `v2` 双倍厚重装甲板（`wt=28px`）+ 拐角墩帽、排水地栅/双股电缆槽、研究监控控制台；地面能量管线特效遵循 `§7.7` 净底规范交由 `renderer.ts` / `#35` 以 L0.5 凹槽导轨 + 慢速脉冲光珠（建议 `20–30s` 舒缓周期）实现，`NW/NE` 激活紫舱为紫→冰青渐变通电、`SE` 休眠舱为断电暗灰迹线并随 `1禁` 点亮，十字主干线严格对齐环面中线。
6. **专属美术素材清单（13 项，零绿植/零柏油路）**：`tile.m28.fargo_ruined_floor`、`wall.m28.fargo_striped_bulkhead`、`prop.m28.fallen_slab_cover`、`prop.m28.cracked_data_pillar`、`prop.m28.fargo_containment_curtain`、`container.m28.mine_ordnance_crate`、`container.m28.blast_mine_locker`、`container.m28.scrap_tool_rack`、`container.m28.shock_restraint_locker`、`container.m28.dud_bomb_bin`、`container.m28.detonator_case`、`container.m28.psi_ordnance_vault`、`landmark.m28.fargo_safebox_vault`。

### 29 · 风祭森林（`m29_kazamatsuri_forest`）— 已定稿

1. **氛围、室内外与天气暴露**：《Rewrite》暮雾神秘翡翠秘境森林（呼应原版 `location/29.jpg`；深翠苔原落叶地坪、漂浮淡金微光孢子、西侧澄澈浅溪、东北 1 座藤蔓植物温室与西南古石拱门废墟；无大十字土路、无四屋结构，与 `16`/`22`/`25` 完全区隔）；全露天室外 `isIndoor: false`、`weatherExposure: 1.0`；西侧浅溪南北出口在正式 JSON 中对齐 `x≈28%`，四边全开放苔原林地满足规则 #14 环面无缝衔接。
2. **90×90 溪流、古石环与隐秘温室布局（规则 #8/#14）**：
   - **西侧贯通浅溪**：走 **规则 #8 方案 B**（可涉水通行、移动 `×0.60`、视野 `×0.68`、水中零刷物，南北 `x≈28%` 对齐，配 2 处踏石渡口）；
   - **中央**：`[35..55, 35..55]` 为平整无障碍、以低矮苔石环绕的微光空地（`landmark.m29.kazamatsuri_stone_ring`）；
   - **东北**：1 座无顶剖面藤蔓植物温室小屋（后廊藏有第 1 架覆苔遗弃轮椅）；
   - **西南**：藤蔓缠绕的古老苔石拱门废墟（拱门下藏有第 2 架遗弃轮椅，周边散落幽光符石龛）。
3. **专属容器与 6 组多池拆分 + 10 枚天然激活 `TO` 陷阱**（严格对齐真实基线 26 行 / 102 件，0 死条目）：
   - **池 1 `m29_spring_water`**（6 处溪流干岸 `instant_free` `spring_water_basin`，严守水中零刷物）：`st0 天然水(55/3,[z])×3 + 水(HS,60)×5 + 水(PS毒,60)×3` + `st99 restock 天然水×10 + 水(HS)×3`（24 件）；
   - **池 2 `m29_wild_orchard_baskets`**（8 处东/南林隙 `instant_free` `wild_fruit_bush_basket`）：`st0 香蕉×5 + 西瓜×5 + 苹果×5 + 甜生姜(HB,42/5)×3 + 甜生姜(PB2毒,42/5)×3` + `st99 restock 香蕉(HB)×5 + 西瓜(HB)×5 + 苹果(HB)×5 + 香蕉(PB)×2 + 西瓜(PB)×2 + 苹果(PB)×2 + 烂苹果(PB2,90)×5`（47 件，保留野果真假混采与 `甜生姜`→`曾经的荣光-橙黄`）；
   - **池 3 `m29_critter_hollows`**（4 处暗角苔藓枯树洞 `instant_free` `hollow_log_nest`，3 种生物均 `maxPerContainer: 1`）：`st99 野生的雪貂(PH,400)×2 + 花天牛(PH,300)×3 + 走失的猫咪(PH,400)×2`（7 件/禁，定向供给 `●驱电马车●`/`●雄猫红甲虫●`）；
   - **池 4 `m29_abandoned_wheelchairs`**（NE 温室后廊 & SW 古石拱门下 2 处 `channel_noisy` `wheelchair_wreck_spot`，`maxPerContainer: 1`）：`st99 轮椅(DF, 99, 无限耐久) ×2`（2 件/禁，杜绝单点双摸）；
   - **池 5 `m29_spirit_card_altars`**（5 处古石环与林隙 `instant_free` `spellcard_moss_shrine`，每龛 2 张）：`st99 空白符卡(X) ×10`（10 件/禁）；
   - **池 6 `m29_snare_stashes`**（2 处林道弯角 `instant_free` `hunter_snare_pack`，`maxPerContainer: 1`）：`st99 绳索(TN, 120)×1 + 圣石之种(TN, 240)×1`（2 件/禁）；
   - **天然激活陷阱 `TO`（10 件/禁，分带随机 + 每禁原版持续叠加，水中及中央出生空地零刷新）**：`st99 绳索(TO, 120) ×5`（踏石渡口与林道捷径带）+ `st99 圣石之种(TO, 240) ×5`（SW 古石废墟与 NE 温室门前近道带）。
4. **全局随机容器、地面直刷与禁区广播机制**：林缘散放 4 个藤木 `storage_crate`（`scope: global_random`）；无 `ground_forced`；每禁广播同步触发 `st99` 水源/野果/树洞生物/轮椅/符卡/行囊补货与 10 枚天然 `TO` 陷阱叠加刷新。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件（`T92 种火×1` 延后 DLC）；中央 `kazamatsuri_stone_ring` 与 NE 植物温室预留 `#26` 生态秘境/地脉回响交互锚点。
6. **专属美术素材清单（13 项）**：`tile.m29.kazamatsuri_moss_floor`、`tile.m29.forest_brook_water`、`floor.m29.greenhouse_timber`、`wall.m29.greenhouse_frame_wall`、`prop.m29.ancient_canopy_fern`、`prop.m29.gaia_moss_monolith`、`container.m29.spring_water_basin`、`container.m29.wild_fruit_bush_basket`、`container.m29.hollow_log_nest`、`container.m29.wheelchair_wreck_spot`、`container.m29.spellcard_moss_shrine`、`container.m29.hunter_snare_pack`、`landmark.m29.kazamatsuri_stone_ring`。

### 30 · 天使队移动格纳库（`m30_angel_hangar`）— 已定稿

1. **氛围、室内外与天气暴露**：《少女巡航机》集装箱式移动空中机库内部（呼应原版 `location/30.jpg`；暗钢冲孔格栅甲板、四角巨型双联散热风机舱壁、橄榄灰绿灯起降坪与北侧发光超级计算机主控阵列；零绿植、零 `"H"` 字母）；半封闭移动机库 `isIndoor: true`、`weatherExposure: 0.22`；四边钢格栅走廊对称开放（正式 JSON 于北侧主控阵列与北通口间留出 3m 环面绕行道），满足规则 #14 环面无缝衔接。
2. **90×90 起降坪与分类整备舱布局（规则 #9/#14）**：
   - **中央**：`[35..55, 35..55]` 为平整无障碍、四角嵌翠绿地灯的橄榄灰黄黑警示边起降坪；
   - **正北**：青绿微光超级计算机主控阵列（`landmark.m30.angel_mainframe_core`）；
   - **色条分区整备舱**（纯地面色条区隔、零文字标注）：西北琥珀色条近战武器区、东北青色条射投武器区、东侧紫色条爆灵武器区、西南/东南双侧实验装甲整备区、外角独立油料区与侧翼乘员纯水/餐配凹角。
3. **专属容器与 9 组清晰分类多池**（严格对齐真实基线 22 行 / 139 件，全部 `st0`，0 死条目）：
   - **【原型武器三大分系区（42 件，9 座 `proto_weapon_rack`）】**：① `m30_proto_wep_melee`（NW 琥珀区 3 架）：`原型武器P×7 + K×7`（14）；② `m30_proto_wep_ranged`（NE 青区 3 架）：`原型武器G×7 + C×7`（14）；③ `m30_proto_wep_special`（E 紫区 3 架）：`原型武器D×7 + F×7`（14）；
   - **【实验装甲 & 饰品独立区（35 件）】**：④ `m30_proto_armor_suits`（SW 4 座 + SE 3 座 = 7 座 `proto_armor_locker`，4 部位各自 `maxPerContainer: 1`，每柜精确头/体/臂/足各 1 件成套不重）：`实验装甲B/H/A/F(60/1)` 各 ×7（28）；⑤ `m30_proto_accessories`（主控外环 4 座 `proto_accessory_case`，每匣 `≤2`）：`实验饰品A(60/1) ×7`（7）；
   - **【工程重工部件 & 航空油料隔离区（15 件）】**：⑥ `m30_hangar_engineering`（风机壁旁 5 座 `channel_noisy` `hangar_parts_crate`，3 种合成核心均 `maxPerContainer: 1`）：`某种机械设备(WP,100/2)×4 + 高压线圈(WP,120/2)×3 + 非法枪械部件(X)×3`（10，支撑 `电磁发射装置` 与高阶枪械合成）；⑦ `m30_fuel_drums`（外角油料区 3 组 `instant_free` `fuel_drum_rack`）：`汽油(PS2,200/1) ×5`（5，与饮水物理隔离）；
   - **【乘员纯水与野战补给区（47 件）】**：⑧ `m30_crew_water`（两侧通道 6 台 `instant_free` `water_dispenser_unit`）：`蒸馏水(HS,55/3,[z])×20 + 杯装水(HS,60)×10 + 杯装水(PS毒,60)×1`（31）；⑨ `m30_crew_rations`（休息凹角 4 台 `instant_free` `crew_ration_fridge`，`无铭补给B` 每柜 `≤2`）：`无铭补给B(HB,60/5)×7 + 香蕉×3 + 西瓜×3 + 苹果×3`（16）。
4. **全局随机容器、地面直刷与禁区广播机制**：严守规则 #9 以工业防尘软门帘/遮尘布（`hangar_strip_curtain` 挂载 `bushes[]`）替代草丛；外廊散放 4 个金属 `storage_crate`（`scope: global_random`）；无 `ground_forced` 与阶段休眠容器。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件与固定 NPC；北侧 **「格纳库主控超级计算机阵列」**（`landmark.m30.angel_mainframe_core`）预留 `#26` 机库系统检索/情报终端交互锚点。
6. **专属美术素材清单（13 项，零绿植/零 `"H"` 字母）**：`tile.m30.hangar_steel_grating`、`floor.m30.launch_deck_apron`、`wall.m30.hangar_fan_bulkhead`、`prop.m30.hangar_strip_curtain`、`prop.m30.deck_beacon_barrier`、`container.m30.proto_weapon_rack`、`container.m30.proto_armor_locker`、`container.m30.proto_accessory_case`、`container.m30.hangar_parts_crate`、`container.m30.fuel_drum_rack`、`container.m30.water_dispenser_unit`、`container.m30.crew_ration_fridge`、`landmark.m30.angel_mainframe_core`。

### 31 · 和田町研究所（`m31_wadamachi_lab`）— 已定稿

1. **氛围、室内外与天气暴露**：《太鼓达人》和田町声学研究所与后院时空裂缝（呼应原版 `location/31.jpg` 白墙酒红檐建筑与绿地庭院，融合和风太鼓测音厅与紫金时空裂缝）；由占位 `isIndoor: true, wx: 0.22` **校准为半室半院复合结构 `isIndoor: false`、`weatherExposure: 0.55`**（待规则 #10 按脚踩 `floor_wood` 动态下调室内暴露）；四边绿地与对齐石道全开放，正式 JSON 于北楼测音厅后墙补开北门以保障 `N↔S` 环面直线贯通（规则 #14）。
2. **90×90 声学主楼、鼓面广场与后院裂缝布局（规则 #9/#14）**：
   - **中央**：`[35..55, 35..55]` 为平整无障碍、平嵌朱红青蓝同心圆鼓面马赛克的石砌庭院广场（`landmark.m31.taiko_mosaic_plaza`，无文字、无卡通鼓脸）；
   - **北翼**：无顶剖面三开间白墙酒红檐声学研究所（西练习室 / 中央祭典大鼓测音主厅 / 东调音检测室，前后双通门）；
   - **南院**：西南侧设紫金微光 **「后院时空裂缝」**（`landmark.m31.backyard_time_rift`），东南侧设祭典鼓亭。
3. **专属容器与三禁三档严格防垄断拆分**（严格对齐真实基线 3 行 / 16 件，0 死条目，全员启用 `maxPerContainer: 1`）：
   - **池 1 `m31_normal_bachi`**（7 座分散于西实验室与庭院廊角的 `instant_free` `normal_bachi_rack` 原木鼓棒架）：`st0` `普通的太鼓棍棒(WP, 60/35) ×7`（7 件）；
   - **池 2 `m31_kuroto_bachi`**（7 座分散于东实验室与庭院外侧的 `unlockStage: 1` `channel_noisy` `kuroto_bachi_cabinet` 玄人声学青光柜）：`st1` `玄人的太鼓棍棒(WP, 140/70, [N]) ×7`（7 件）；
   - **池 3 `m31_master_bachi`**（南北跨极远分隔 2 座——北楼中央测音厅大鼓旁 ×1 + 南院时空裂缝旁祭典鼓亭 ×1——`unlockStage: 2` `channel_noisy` `master_bachi_case` 达人朱红金漆秘匣）：`st2` `达人的太鼓棍棒(WP, 765/765, [N]) ×2`（2 件，杜绝 2 禁单点连拿两把 765 神武）。
4. **全局随机容器、地面直刷与禁区广播机制**：严守规则 #9 双轨潜行——室外绿地用修剪灌木篱（`trimmed_lab_hedge`）、室内实验室用深灰吸音棉垂幕（`acoustic_baffle_curtain`）均挂载 `bushes[]`；庭院边角散放 4 个木箱 `storage_crate`（`scope: global_random`）；无 `ground_forced`；1 禁广播唤醒 7 座玄人青光柜，2 禁广播唤醒南北 2 座达人红金秘匣。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无旧事件与固定 NPC；北楼 **「祭典太鼓测音主台」**（`landmark.m31.master_taiko_stage`）与南院 **「后院时空裂缝」**（`landmark.m31.backyard_time_rift`）预留 `#26` 节拍测音与“裂缝外的小镇”彩蛋交互锚点。
6. **专属美术素材清单（12 项）**：`tile.m31.institute_lawn_paving`、`floor.m31.acoustic_studio_floor`、`wall.m31.wadamachi_white_wall`、`prop.m31.trimmed_lab_hedge`、`prop.m31.acoustic_baffle_curtain`、`prop.m31.practice_taiko_cover`、`container.m31.normal_bachi_rack`、`container.m31.kuroto_bachi_cabinet`、`container.m31.master_bachi_case`、`landmark.m31.taiko_mosaic_plaza`、`landmark.m31.master_taiko_stage`、`landmark.m31.backyard_time_rift`。

### 32 · SCP研究设施（`m32_scp_facility`）— 已定稿

1. **氛围、室内外与天气暴露**：SCP 基金会全封闭地下收容站点（呼应原版 `location/32.jpg` 灰白拼接墙面、暗青重型钢壁、中央下沉钢格栅排水槽与红色警报灯；零绿植、零天空）；由占位 `wx: 0.22` **校准为纯地下全封闭 `isIndoor: true`、`weatherExposure: 0.0`**（里分支 `b1 · Level 0` 维持 `DLC延后`）；狭长十字无菌过道四边对称贯通满足规则 #14 环面无缝衔接。
2. **90×90 大舱室 + 狭长过道与门禁隔离布局（规则 #9/#14/#15）**：
   - **四角巨型独立收容舱（占画幅 ~70%，每舱约 `32×32m`）**：NW 翠酸格栅池舱（`SCP-682`）、NE 黄黑警示水泥舱（`SCP-173`）、SW 暗岩板石台舱（`SCP-076`）、SE 无菌白瓷舱（`SCP-958`），每舱内置双掩体柱/石岛/环廊，留足开门后与 888 万血无敌 SCP 绕柱拉扯周旋的空间；每舱面向主廊设 **1 道开局默认闭合的 `prop.m32.scp_blast_door` 重型防爆电子门禁**（门外设刷卡终端与红光警报柱）将 4 名无敌 SCP 彻底收容隔离；
   - **狭长压抑十字外廊（宽约 `6~7m`）**：外部过道压窄且 **零地图池专属掉落**，兼具劝退前期空手路人与收容失效后的窒息追逃张力；
   - **中央紧凑八边形主控室（`[35..55, 35..55]`）**：四向常开可自由通行，隔斜向防爆观察窗俯瞰四舱，北侧控制台置 **「紧急收容全开大红按钮」**（`landmark.m32.breach_master_button`），西侧内柱置 `SCP-294` 咖啡贩卖机主机地标。
3. **专属容器与全舱内随机多池 + 脚底暗藏 `浮☆云`**（严格对齐真实基线 7 行 / 61 件，全部 `st0`，0 死条目；**过道 0 件专属池，全部 61 件严格锁入四座 SCP 舱室内**）：
   - **脚底暗藏核心大奖 `浮☆云(fy, pack_fy) ×1`**（规则 #11 `ground_hidden` + 扩展锚点 `anchoredToRandomNpcSpawn: type88`）：开局从 4 名 `T88` SCP 中随机选 1 名直接将 `浮☆云` 锁在其初始脚底，**零浮空、零光圈、零头顶道具名**，逼迫玩家冒死开门将无敌 SCP 引离原位绕柱折返盲摸偷取（1 件）；
   - **池 1 `m32_cell_scp294_drinks`**（4 舱内各 2 座 = 8 座 `instant_free` `scp294_dispenser_bar`）：`st0` `SCP-294的饮料(HB,500/10)×20 + PB剧毒(500/10)×20 + MS(30/4)×5`（45 件，跨四舱随机盲盒混装）；
   - **池 2 `m32_cell_anomalies`**（4 舱内各 2 座 = 8 座 `channel_noisy` `scp_cell_vault_locker`，3 种均启用 `maxPerContainer: 1`）：`st0` `SCP-294(PB,70/-1,[Z])×5 + SCP-006(VV,全熟练+60)×5 + SCP-500(ME,20×6经验)×5`（15 件，跨四舱随机打散）。
4. **全局随机容器、地面直刷与禁区广播机制**：严守规则 #9 以暗青生化消杀软帘（`bio_decon_curtain` 挂载 `bushes[]`）提供舱口与过道隐蔽点；狭长过道仅在死角留 4 个通用金属箱 `storage_crate`（`scope: global_random`）；无阶段休眠容器。
5. **事件、NPC 动线与 `#26` / 规则 #15 门禁联控钩子**：`T88` 4 名无敌 SCP 开局各自收容于对应大舱内；单舱门外刷卡可单独开门拉扯，**拍下中央主控室大红按钮则同时开启全部 4 座收容舱门禁**触发全站收容失效！主控室内 `landmark.m32.scp294_main_machine` 预留 `#26` 输入词条出随机饮料彩蛋。
6. **专属美术素材清单（11 项，零绿植/零室外天空）**：`tile.m32.scp_sterile_corridor`、`floor.m32.containment_cell_floor`、`wall.m32.scp_containment_wall`、`prop.m32.scp_blast_door`、`prop.m32.bio_decon_curtain`、`prop.m32.breach_alarm_podium`、`prop.m32.floating_cloud_hidden`、`container.m32.scp294_dispenser_bar`、`container.m32.scp_cell_vault_locker`、`landmark.m32.breach_master_button`、`landmark.m32.scp294_main_machine`。

### 33 · 雏菊之丘（`m33_daisy_hill`）— 已定稿

1. **氛围、室内外与天气暴露**：《Rewrite》Moon 篇终局孤寂与诗意反差——全图 100% 铺满冷银月光暗靛草底的**白色雏菊花海**（四角微泛翡翠欧若拉光雾，无灰岩外圈/无护坎/无房间建筑），`biomeId` 升级为 `moon_daisy_hill`，维持室外 `isIndoor: false`、`weatherExposure: 1.0`；四边全开放花海天然满足规则 #14 环面无缝衔接。
2. **90×90 空间分区与建筑/地标布局**：
   - **全图无缝白色雏菊花海**：连续覆盖 `90×90m`，四向边缘完全开放平坦且零陷阱；
   - **低占比零星大小战场遗骸堆（总占地 ~12%，保留 85%+ 开阔花海）**：外中圈零星散落 `4×` 大型半掩残骸堆（破碎水泥块、折弯路灯/碎石太刀等月篇防卫战遗物，白雏菊攀附边缘）+ `4×` 小型苔石/卵石/木箱残骸堆 + `4×` 青色欧若拉晶簇残骸 + NW/SE `2×` 黑曜石红丝带共鸣墩；
   - **花海可摘四色雏菊簇与潜行暗洼**：花海中自然嵌布 12 处高亮可采摘四色雏菊簇（白/黑/黄/粉）与 `8×` 月下高草野花暗洼（`prop.m33.tall_daisy_patch` 挂载 `bushes[]`）；
   - **中央 `[45, 45]` 焦点区**：平坦可踩踏深宝蓝『绘卷』（`landmark.m33.theory_of_life_scroll`，45° 青白电路树与圆形节点、轻巧卷轴木杆、红丝带环绕，东南角外沿置迷你咖啡保温瓶石台），其正中在破灭之诗使用前浮现小比例半透明俯视 **篝的虚影**（`landmark.m33.kagari_phantom`）。
3. **专属容器与有限多池拆分**（严格对齐 `m33_daisy_hill.json` 28 条 / 176 件，0 死条目，14 条 `recipes.json` 合成链核对无误）：
   - **池 1 四色可摘雏菊簇（`st0`，12 处 `instant_free`，共 54 件）**：`4× container.m33.daisy_clump_white`（`白色雏菊 HB 120/1 [z] ×20`）、`4× container.m33.daisy_clump_black`（`黑色雏菊 HS 120/1 [z] ×20`）、`2× container.m33.daisy_clump_yellow`（`黄色雏菊 HM 120/1 [z] ×7`）、`2× container.m33.daisy_clump_pink`（`粉红雏菊 HT 120/1 [z] ×7`）；
   - **池 2 零星大小战场遗骸堆（`st0`，`4× container.m33.battle_wreck_large` + `4× container.m33.battle_wreck_small`，6 系混放防垄断，共 52 件）**：`对魔物用卵石(WC)×7`、`二重战斗匕首(WK)×7`、`巨大太刀(WK)×7`、`巨大路灯柱(WP)×7`、`节操炸弹(WD,[i,d])×10`、`『9mm鲁格枪』(WG)×7`、`黑魔法-权利(WF)×7`（全部 `120/5 [i]`）；
   - **池 3 社团遗留提包（`st0`，紧依 4 处大遗骸堆的 `4× container.m33.occult_satchel_relic`，各部位启用 `maxPerContainer: 1`，共 30 件）**：`风祭学院校服(DB,76/5)×10` + `寂寞(DH/DA/DF/A,76/5)` 各×5；
   - **池 4 咖啡守望点（`st0`，『绘卷』外沿 `3× container.m33.coffee_thermos_spot`，共 10 件）**：`节操(HB,120/5)×5` + `节操(PB毒,120/5)×5`（安全/毒药经典双赌）；
   - **池 5 中圈欧若拉晶簇（`unlockStage: 1`，`4× container.m33.aurora_wreck_pod`，`maxPerContainer: 1`，共 18 件）**：`对魔物用巨大卵石(WC)`、`断钢太刀(WK)`、`ｃ－飞拳(WP)`、`ｃ－火焰(WD,[i,d])`、`ｃ－光线(WG)`、`黑魔法-奇技(WF)` 各×3（全部 `240/5 [i]`）；
   - **池 6 陷阱残骸箱 & 中环雷区（`unlockStage: 1`，共 10 件）**：`2× container.m33.druidic_trap_wreck` 装 `对魔物用陷阱群(TN,240/1)×5`；中环遗骸与『绘卷』间通道 `trapZones` 刷 `对魔物用陷阱群(TO,240/1)×5`（中心虚影区与四边环面边缘 100% 零陷阱）；
   - **池 7 终局红丝带共鸣墩（NW/SE `2× container.m33.aurora_ribbon_relic`，`channel_noisy`，共 2 件）**：NW（`unlockStage: 1`）固定 `超级篝酱加农炮(WG,2400/200,[i])×1`；SE（`unlockStage: 2`）固定 `究级篝酱加农炮(WG,4800/200,[i,r])×1`。
   - 核对关键合成链：`风祭河水`、`仪水镜`、`八咫镜`、`生命之源`、`红色的丝带(DB/DA/WK)`、5 把羁绊武装、`篝酱的奇迹☆胶带～刃`、`【KEY系未来弹】`。
4. **全局随机容器、地面直刷与禁区广播机制**：花海四角遗骸外沿放 4 个木箱 `storage_crate`（`scope: global_random`）；无 `ground_forced`；1 禁广播唤醒 4 处欧若拉晶簇、2 处陷阱箱、中环 `TO` 陷阱与 NW 超级篝酱共鸣墩，2 禁广播唤醒 SE 究级篝酱共鸣墩。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：无固定野生 NPC；**`events: ["kagari_hill"]` 绑定中央 `landmark.m33.kagari_phantom` 虚影三态互动**：① 破灭之诗使用前（`$flag == 0`），篝的虚影半透明静坐『绘卷』中央，玩家靠近 `[E]` 互动直接触发原版 `kagari_hill` 事件（低 RP 扔保温瓶增益 / 偷看『绘卷』全熟练度豪赌 / 高 RP 丝带重创与 `death_kagari`）；② 破灭之诗召唤 `■` 出场后（`$flag == 1`），中央虚影化为红丝带余烬消散消失，『绘卷』关闭互动；③ `■` 战败后（`$flag == 2`），虚影保持消失，『绘卷』光效转为静谧微光。
6. **专属美术素材清单（15 项）**：`tile.m33.white_daisy_sea`、`landmark.m33.theory_of_life_scroll`、`landmark.m33.kagari_phantom`、`prop.m33.tall_daisy_patch`、`container.m33.daisy_clump_white`、`container.m33.daisy_clump_black`、`container.m33.daisy_clump_yellow`、`container.m33.daisy_clump_pink`、`container.m33.battle_wreck_large`、`container.m33.battle_wreck_small`、`container.m33.occult_satchel_relic`、`container.m33.aurora_wreck_pod`、`container.m33.druidic_trap_wreck`、`container.m33.coffee_thermos_spot`、`container.m33.aurora_ribbon_relic`。

### 34 · 英灵殿（`m34_valhalla`）— 已定稿

1. **氛围、室内外与天气暴露**：北欧神话瓦尔哈拉终极首领试炼圣殿（冷银石板与浅白大理石平滑广场 + 暖金/冰青结纹仪仗大道 + 中央蓝金星焰神龛；**零房间、零围墙、零容器、零绿植**）；`biomeId` 升级为 `valhalla_sanctuary`，默认维持穹顶圣殿 `isIndoor: true`、`weatherExposure: 0.22`（审阅阶段可按需改调为云端露天 `false / 0.45`）；四向金纹大道直通边缘天然满足规则 #14 环面无缝衔接。
2. **90×90 空间分区与建筑/地标布局**：彻底拆除旧占位 `m34_bunk_nw` / `m34_bunk_se` 两间黑曜房间与室外绿草丛，全图仅保留平滑广场地面 + 中央神龛 + 极简独立首领拉扯构件：
   - **中央神龛区（`[35..55, 35..55]`）**：直径 `~20m` 平坦圆盘金色圣坛基座（零高差完全可走），正中矗立紧凑 `~3×3m` 浅白大理石镀金 **中央神龛**（`landmark.m34.valhalla_central_shrine`，内燃蓝金永恒星焰），四周留出 `~8.5m` 宽阔环道防出生卡位；
   - **外环独立首领拉扯构件（绝无房间与连墙）**：8 根大间距独立镀金大理石柱（外八边形 `r≈28m`，`prop.m34.valhalla_pillar`，`pillar` 挡弹挡视线）、8 盏低矮石金圣火盆（`prop.m34.glory_brazier_cover`，`cover` 可跨射）、6 处外侧压平纯俯视半透明金青星光潜行帷幕（`prop.m34.astral_veil_shroud`，挂载 `bushes[]`，规则 #9 替代绿草）、4 枚四角平嵌盾牌月桂纪念徽（`prop.m34.fallen_hero_emblem`，零碰撞纯装饰）。
3. **专属容器与有限多池拆分**：严守 `allowEmptyLoot: true` + `norandom_drop`——**0 容器、0 掉落物、0 `chestPoints`、0 陷阱**。
4. **全局随机容器、地面直刷与禁区广播机制**：严守 `norandom_drop` 与 `norandom_npc`，不放任何 `global_random` 通用容器，无地面直刷与禁区刷新。
5. **事件、NPC 动线与 `#26` 交互装置钩子**：固定驻守 21 名英灵殿首领（`T20 英雄×10`、`T21 武神×5`（含既有 `computeNpcSameTierRepelLocked` 同阶斥力防扎堆）、`T22 天神×2`（`冴月麟MK-II` / `星莲船四面BOSS`）、`T24 制作组×3`（`OGAS` / `胶冻` / `菌菌子`）、`T26 mtkkk×1`）；既有 `events: ["valhalla_gate"]`（已于 `actor_step.go` 实装，常规局未佩戴 `Untainted Glory`【荣光烙印】即弹出至随机安全区）；中央神龛预留 `#26` 试炼荣誉交互锚点。
6. **专属美术素材清单（7 项）**：`tile.m34.valhalla_marble_plaza`、`prop.m34.glory_avenue_inlay`、`landmark.m34.valhalla_central_shrine`、`prop.m34.valhalla_pillar`、`prop.m34.glory_brazier_cover`、`prop.m34.astral_veil_shroud`、`prop.m34.fallen_hero_emblem`。

---

## 五、去重美术素材生产总台账

> 已完成 `00 → 34` 全部 35 张表分支设计汇总与去重核验（共 **410 项唯一 `asset key`**，含 **26 项双态/多态组件**）。所有条目均已按规则 #16 统一为 **90° 正交纯俯视图（Top-Down）** 生产口径；`地砖`/`室内地板` 产出不透明无缝拼砖，其余单件一律透明底输出，待审阅后分批调用 `gpt-image-2.6-sunburst` 多轮择优入库 `client/public/assets/`。

| Asset Key | 类别 | 规格与透视说明（统一 90° 纯俯视） | 复用地图（slotId） | 现有可复用 / 需新建 | 生产状态 |
|---|---|---|---|---|---|
| `tile.m00.void_obsidian` | 地砖 | 无缝 90° 纯俯视黑曜石裂隙石板（幽青紫光脉） | `00` | 需新建 | 已验收 |
| `floor.m00.nexus_grid` | 室内地板 | 无缝 90° 纯俯视中枢能量网格地板 | `00` | 需新建 | 已验收 |
| `wall.m00.nexus_monolith` | 墙体 | 透明底 90° 纯俯视玄石主殿墙体（暗青倒角） | `00` | 需新建 | 已验收 |
| `pillar.m00.rift_obelisk` | 掩体 | 透明底 90° 纯俯视符文裂隙方尖碑柱 | `00` | 需新建 | 已验收 |
| `container.m00.nexus_vault` | 容器 | 透明底 90° 纯俯视暗金琥珀光中枢密匣 | `00` | 需新建 | 已验收 |
| `container.m00.armory_locker` | 容器 | 透明底 90° 纯俯视封锁/激活双态军械柜 | `00` | 需新建 | 已验收 |
| `landmark.m00.central_console` | 地标 | 透明底 90° 纯俯视北殿战场管理控制台 | `00` | 需新建 | 已验收 |
| `landmark.m00.rift_portal_pad` | 地标 | 透明底 90° 纯俯视圆形符文时空传送阵底座 | `00` | 需新建 | 已验收 |
| `landmark.m00.supply_terminal` | 地标 | 透明底 90° 纯俯视幽青中枢补给终端 | `00` | 需新建 | 已验收 |
| `prop.m00.turret_pad` | 机关/隐蔽件 | 透明底 90° 纯俯视圆形防线炮台底座 | `00` | 需新建 | 已验收 |
| `ground_base.m00.void_courtyard` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 无月虚空石院总体底图（L0 空地基底层） | `00` | 需新建 | 已验收 |
| `floor_patch.m00.nexus_grid_edged` | 过渡地板块 | 透明底 90° 纯俯视 `16m×13m` 带碎石风化过渡边缘中枢网格整块地板 | `00` | 需新建 | 已验收 |
| `wall_corner.m00.nexus_monolith` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 黑曜石直墙转角/柱头盖缝块（可跨暗石图复用） | `00` | 需新建 | 已验收 |
| `prop.m00.shadow_bush` | 潜行暗区 | 透明底 90° 纯俯视 `4.5m×3.5m` 暗青黑夜影潜行灌木丛 | `00` | 需新建 | 已验收 |
| `prop.m00.void_rubble_cover` | 掩体 | 透明底 90° 纯俯视 `3.2m×2.8m` 裂隙黑曜石碎石低矮掩体堆 | `00` | 需新建 | 已验收 |
| `prop.m00.gas_canister` | 机关/隐蔽件 | 透明底 90° 纯俯视 `1.0m×0.7m` 双联灰钢红带煤气罐地面直刷件 | `00` | 需新建 | 已验收 |
| `tile.m01.pale_basalt_wave` | 地砖 | 无缝 90° 纯俯视蓝白波动岩地（青光裂隙） | `01` | 需新建 | 已验收 |
| `floor.m01.foundation_alloy` | 室内地板 | 无缝 90° 纯俯视银蓝基地科研合金地板 | `01` | 需新建 | 已验收 |
| `wall.m01.foundation_hull` | 墙体 | 透明底 90° 纯俯视银白蓝边弧形设施墙 | `01` | 需新建 | 已验收 |
| `prop.m01.pulse_pylon` | 机关/隐蔽件 | 透明底 90° 纯俯视脉冲电弧防御桩（低掩体） | `01` | 需新建 | 已验收 |
| `prop.m01.alien_scrub_bush` | 潜行暗区 | 透明底 90° 纯俯视蓝翠异星潜行灌木 | `01` | 需新建 | 已验收 |
| `container.m01.tech_cabinet` | 容器 | 透明底 90° 纯俯视电子增幅机柜 | `01` | 需新建 | 已验收 |
| `container.m01.mental_med_cabinet` | 容器 | 透明底 90° 纯俯视心灵配药试剂柜 | `01` | 需新建 | 已验收 |
| `container.m01.pulse_ammo_crate` | 容器 | 透明底 90° 纯俯视琥珀警戒条脉冲军械箱 | `01` | 需新建 | 已验收 |
| `container.m01.dormant_pod` | 容器 | 透明底 90° 纯俯视休眠/激活双态隔离舱 | `01` | 需新建 | 已验收 |
| `landmark.m01.amplification_core` | 地标 | 透明底 90° 纯俯视基地全息增幅核心主控 | `01` | 需新建 | 已验收 |
| `ground_base.m01.terminus_basin` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 蓝白裂隙玄武岩盆地与浅沙外环总体底图（L0 空地基底层） | `01` | 需新建 | 已验收 |
| `scenery.m01.alloy_plaza_pad` | 地表装饰 | 透明底 90° 纯俯视 `20m` 直径淡银合金共鸣广场底盘（带碎石沙尘过渡外缘） | `01` | 需新建 | 已验收 |
| `scenery.m01.metal_bridge_deck` | 地表装饰 | 透明底 90° 纯俯视 `16m×4m` 斜向工业钢蓝桥板（两端带斜坡过渡舌片） | `01` | 需新建 | 已验收 |
| `floor_patch.m01.grating_substation_edged` | 过渡地板块 | 透明底 90° 纯俯视 `14m×13m` 东北变电所金属格栅整块平台（带沙尘倒角过渡边缘） | `01` | 需新建 | 已验收 |
| `wall_corner.m01.foundation_hull` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 银白蓝边科幻直墙转角/柱头盖缝块（可跨 `01/05/17/28/30` 复用） | `01,05,17,28,30` | 需新建 | 已验收 |
| `wall.m01.ruin_stone_outpost` | 墙体 | 透明底 90° 纯俯视 `4m×1m` 东南外哨塔残破浅灰石墙段 | `01` | 需新建 | 已验收 |
| `prop.m01.basalt_ridge_cover` | 掩体 | 透明底 90° 纯俯视 `3.5m×3.0m` 裂隙蓝灰异星碎岩簇低掩体（带沙尘裙边） | `01` | 需新建 | 已验收 |
| `tile.m02.campus_asphalt_grass` | 地砖 | 无缝 90° 纯俯视暮色校园柏油与草坪过渡地砖 | `02` | 需新建 | 已验收 |
| `tile.m02.baseball_clay` | 地砖 | 无缝 90° 纯俯视棒球场红土砂地（纯无白线无缝基底） | `02` | 需新建 | 已验收 |
| `floor.m02.classroom_wood` | 室内地板 | 无缝 90° 纯俯视日式教室旧木地板（零烘焙灯斑） | `02` | 需新建 | 已验收 |
| `wall.m02.school_concrete` | 墙体 | 透明底 90° 纯俯视旧校舍混凝土窗墙 | `02` | 需新建 | 已验收 |
| `prop.m02.campus_hedge_bush` | 潜行暗区 | 透明底 90° 纯俯视暮色校园修剪灌木树篱 | `02` | 需新建 | 已验收 |
| `prop.m02.bleacher_bench` | 掩体 | 透明底 90° 纯俯视棒球场/跑道木质看台长凳 | `02` | 需新建 | 已验收 |
| `container.m02.baseball_crate` | 容器 | 透明底 90° 纯俯视木质棒球器材箱 | `02` | 需新建 | 已验收 |
| `container.m02.card_desk` | 容器 | 透明底 90° 纯俯视绿呢卡牌社对决课桌/展示桌 | `02` | 需新建 | 已验收 |
| `container.m02.school_locker` | 容器 | 透明底 90° 纯俯视钢制走廊更衣暗柜 | `02` | 需新建 | 已验收 |
| `container.m02.trophy_vault` | 容器 | 透明底 90° 纯俯视平置玻璃展柜休眠/激活双态社团荣誉柜（`§7.7` 零外溢光晕） | `02` | 需新建 | 已验收 |
| `landmark.m02.vending_machine` | 地标 | 透明底 90° 纯俯视日式饮料贩卖机（`§7.7` 紧凑前缘灯带、零外溢光斑） | `02` | 需新建 | 已验收 |
| `landmark.m02.wrecked_bus` | 地标 | 透明底 90° 纯俯视 `8.5m×2.6m` 事故旧旅行校车残骸（硬掩体） | `02` | 需新建 | 已验收 |
| `ground_base.m02.campus_courtyard` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 暮色校园球场/跑道/车道总体底图（L0 空地基底层） | `02` | 需新建 | 已验收 |
| `floor_patch.m02.classroom_wood_edged` | 过渡地板块 | 透明底 90° 纯俯视 `16m×13m` 带混凝土门槛风化过渡边缘教室木地板整块 | `02` | 需新建 | 已验收 |
| `scenery.m02.baseball_infield_pad` | 地表装饰 | 透明底 90° 纯俯视 `34m×34m` 八角形棒球红土内场底盘（含白线/垒包，供模块拼装） | `02` | 需新建 | 已验收 |
| `wall_corner.m02.school_concrete` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 旧校舍混凝土直墙转角/柱头盖缝块（可跨 `02/11/14/17` 复用） | `02,11,14,17` | 需新建 | 已验收 |
| `prop.m02.campus_tree_canopy` | 地表装饰 | 透明底 90° 纯俯视 `6m×6m` 暮色秋叶校园树冠（平视零树干阴影） | `02` | 需新建 | 已验收 |
| `prop.m02.chainlink_fence` | 掩体 | 透明底 90° 纯俯视 `5m×0.4m` 深绿棒球场铁丝网护栏段（真透明网格） | `02` | 需新建 | 已验收 |
| `tile.m03.snow_cobblestone` | 地砖 | 无缝 90° 纯俯视积雪石板广场地砖（平直错缝 `v2`） | `03` | 需新建 | 已验收 |
| `tile.m03.packed_snow_road` | 地砖 | 无缝 90° 纯俯视压实雪路与街巷过渡地砖 | `03` | 需新建 | 已验收 |
| `floor.m03.timber_shop` | 室内地板 | 无缝 90° 纯俯视暖色木屋/铺面地板（`§7.7` 零烘焙灯斑） | `03` | 需新建 | 已验收 |
| `wall.m03.timber_brick_snow` | 墙体 | 透明底 90° 纯俯视积雪俄式原木砖石墙体 | `03` | 需新建 | 已验收 |
| `prop.m03.snowy_pine_bush` | 潜行暗区 | 透明底 90° 纯俯视覆雪松林潜行灌木 | `03` | 需新建 | 已验收 |
| `prop.m03.snow_bench_clean` | 掩体 | 透明底 90° 纯俯视干净去白边积雪公园长凳（替换旧 `cover_snow_bench.png`） | `03` | 需新建 | 已验收 |
| `container.m03.taiyaki_stall` | 容器 | 透明底 90° 纯俯视鲷鱼烧路边摊位（`§7.7` 紧凑灯笼无外溢光斑） | `03` | 需新建 | 已验收 |
| `container.m03.jam_shelf` | 容器 | 透明底 90° 纯俯视杂货铺果酱木格展示箱（俯视圆罐盖） | `03` | 需新建 | 已验收 |
| `container.m03.tavern_crate` | 容器 | 透明底 90° 纯俯视酒馆伏特加/啤酒分格木箱（俯视瓶盖） | `03` | 需新建 | 已验收 |
| `container.m03.craft_chest` | 容器 | 透明底 90° 纯俯视裁缝/修缮木质工具箱 | `03` | 需新建 | 已验收 |
| `container.m03.trap_locker` | 容器 | 透明底 90° 纯俯视窄巷暗器/爆竹金属工具匣 | `03` | 需新建 | 已验收 |
| `container.m03.weather_kiosk` | 容器 | 透明底 90° 纯俯视八角铜顶休眠/激活双态气象亭（`§7.7` 紧凑核光） | `03` | 需新建 | 已验收 |
| `ground_base.m03.snow_town_square` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 冬日石板广场与雪坡总体底图（L0 空地基底层） | `03` | 需新建 | 已验收 |
| `floor_patch.m03.timber_shop_edged` | 过渡地板块 | 透明底 90° 纯俯视 `16m×13m` 带积雪木石门槛风化过渡边缘木屋地板整块 | `03` | 需新建 | 已验收 |
| `scenery.m03.cobble_plaza_pad` | 地表装饰 | 透明底 90° 纯俯视 `28m×28m` 圆形同心积雪石板广场底盘（供模块拼装） | `03` | 需新建 | 已验收 |
| `wall_corner.m03.timber_brick_snow` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 积雪砖木直墙转角/柱头盖缝块（可跨 `03/12/18/20` 复用） | `03,12,18,20` | 需新建 | 已验收 |
| `prop.m03.snowy_pine_tree` | 地表装饰 | 透明底 90° 纯俯视 `5.5m×5.5m` 覆雪冷杉松树冠（平视零树干阴影） | `03` | 需新建 | 已验收 |
| `prop.m03.street_lantern_post` | 机关/隐蔽件 | 透明底 90° 纯俯视 `1.0m×1.0m` 铸铁路灯顶帽（`§7.7` 光源锚点，无烘焙光斑） | `03` | 需新建 | 已验收 |
| `tile.m04.solaris_shoal` | 地砖 | 无缝 90° 纯俯视 `v2` 极低平湿润灰褐砾石浅滩泥滩（零高崖） | `04` | 需新建 | 已验收 |
| `tile.m04.colloidal_ocean` | 地砖 | 无缝 90° 纯俯视 `v2` 电影色调胶体海（已出 `1972 雾青 / 1972 雾金 / 1972×2002 靛紫` 三版候选） | `04` | 需新建 | 已验收 |
| `floor.m04.station_grating` | 室内地板 | 无缝 90° 纯俯视 `v2` 1972 冷银灰拉丝工业钢格栅甲板（微淡赭铜旧化） | `04` | 需新建 | 已验收 |
| `wall.m04.research_module` | 墙体 | 透明底 90° 纯俯视 `v2` 冷银灰拉丝铝舱壁与淡赭边条 | `04` | 需新建 | 已验收 |
| `prop.m04.symmetriad_spire` | 掩体 | 透明底 90° 纯俯视 `v2` 低平湿润苔藓卵石礁簇（适配浅滩涉水高度） | `04` | 需新建 | 已验收 |
| `prop.m04.alien_kelp_bush` | 潜行暗区 | 透明底 90° 纯俯视 `v2` 雾青灰绿海藻苔藓潜行灌木 | `04` | 需新建 | 已验收 |
| `container.m04.eva_locker` | 容器 | 透明底 90° 纯俯视 `v2` 冷银拉丝平置玻璃舱米白宇航服箱 | `04` | 需新建 | 已验收 |
| `container.m04.sample_vat` | 容器 | 透明底 90° 纯俯视 `v2` 不锈钢圆盖雾青琥珀胶体采样罐 | `04` | 需新建 | 已验收 |
| `container.m04.hazard_case` | 容器 | 透明底 90° 纯俯视 `v2` 拉丝铝制科考行李箱（淡赭黑条纹） | `04` | 需新建 | 已验收 |
| `container.m04.weather_box` | 容器 | 透明底 90° 纯俯视 `v2` 复古示波器气象终端箱 | `04` | 需新建 | 已验收 |
| `container.m04.orbital_pod` | 容器 | 透明底 90° 纯俯视 `v2` 银灰休眠/激活双态轨道空投舱（`§7.7` 紧凑核光） | `04` | 需新建 | 已验收 |
| `landmark.m04.space_rover` | 地标 | 透明底 90° 纯俯视 `v2` `6.5m×3.6m` 1972 米灰淡赭六轮科考太空车 | `04` | 需新建 | 已验收 |
| `ground_base.m04.solaris_island` | 总体底图 | 无缝/全幅 90° 纯俯视 `v2` `90m×90m` 极低平漫水砾石沙洲环岛总体底图（零高崖） | `04` | 需新建 | 已验收 |
| `floor_patch.m04.station_grating_edged` | 过渡地板块 | 透明底 90° 纯俯视 `v2` `14m` 圆八角银灰混凝土钢板平台整块（湿卵石苔边） | `04` | 需新建 | 已验收 |
| `scenery.m04.helipad_hub` | 地表装饰 | 透明底 90° 纯俯视 `v2` `22m` 直径冷银灰中央观测枢纽圆台（零 `"H"` 字样） | `04` | 需新建 | 已验收 |
| `scenery.m04.grating_bridge` | 地表装饰 | 透明底 90° 纯俯视 `v2` `16m×4m` 银灰钢网窄栈桥（两端平缓斜坡板） | `04` | 需新建 | 已验收 |
| `wall_corner.m04.research_module` | 墙体 | 透明底 90° 纯俯视 `v2` `1.4m×1.4m` 银灰淡赭舱壁转角压帽（可跨 `04/05/28/30` 复用） | `04,05,28,30` | 需新建 | 已验收 |
| `prop.m04.radar_dish_decor` | 地标 | 透明底 90° 纯俯视 `v2` `3.2m` 银灰抛物面气象雷达盘 | `04` | 需新建 | 已验收 |
| `tile.m05.bunker_concrete` | 地砖 | 无缝 90° 纯俯视潮湿锈迹防爆混凝土基底地砖 | `05` | 需新建 | 已验收 |
| `floor.m05.command_steel` | 室内地板 | 无缝 90° 纯俯视深钢灰工业格栅走廊地板（无外溢红边） | `05` | 需新建 | 已验收 |
| `wall.m05.command_bulkhead` | 墙体 | 透明底 90° 纯俯视加厚冷灰钢防爆舱壁墙体（`v2` 纯平对称压顶） | `05` | 需新建 | 已验收 |
| `prop.m05.server_cover` | 掩体 | 透明底 90° 纯俯视低矮服务器机柜掩体 | `05` | 需新建 | 已验收 |
| `prop.m05.cable_rack_blind` | 潜行暗区 | 透明底 90° 纯俯视室内悬挂遮光幕布 / 电缆帘 | `05` | 需新建 | 已验收 |
| `prop.m05.defense_turret_node` | 机关/隐蔽件 | 透明底 90° 纯俯视地面自动激光防御发射节点（`§7.7` 紧凑红芯） | `05` | 需新建 | 已验收 |
| `container.m05.ammo_case` | 容器 | 透明底 90° 纯俯视军绿红条小型弹药/项圈箱（`v2` 真透明） | `05` | 需新建 | 已验收 |
| `container.m05.tech_rack` | 容器 | 透明底 90° 纯俯视俯视敞口电子铜圈与电池配件托盘 | `05` | 需新建 | 已验收 |
| `container.m05.ration_cabinet` | 容器 | 透明底 90° 纯俯视军绿钢制值班配膳补给箱 | `05` | 需新建 | 已验收 |
| `landmark.m05.tactical_holo_ring` | 地标 | 透明底 90° 纯俯视 `20m` 圆形嵌入式冷青雷达地环（`§7.7` 锐利细线） | `05` | 需新建 | 已验收 |
| `landmark.m05.magic_depot_box` | 地标 | 透明底 90° 纯俯视铆接黄铜钢制神奇寄放箱 | `05` | 需新建 | 已验收 |
| `landmark.m05.cipher_safe` | 地标 | 透明底 90° 纯俯视转盘青屏加密保险箱 / 数据终端 | `05` | 需新建 | 已验收 |
| `ground_base.m05.command_bunker` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 室内防爆混凝土平面底图（L0 空地基底层） | `05` | 需新建 | 已验收 |
| `wall_corner.m05.command_bulkhead` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 重型钢混舱壁转角压帽（可跨 `05/11/28/30/32` 复用） | `05,11,28,30,32` | 需新建 | 已验收 |
| `prop.m05.blast_door` | 机关/隐蔽件 | 透明底 90° 纯俯视双开电子滑动防爆门（闭合红灯/开启青灯双态，Rule #15） | `05` | 需新建 | 已验收 |
| `prop.m05.darkroom_roof` | 潜行暗区 | 透明底 90° 纯俯视 `12m×9m` 暗房顶层不透明钢板顶盖（`bushLayer` 进门淡出） | `05` | 需新建 | 已验收 |
| `prop.m05.ceiling_lamp_strip` | 机关/隐蔽件 | 透明底 90° 纯俯视 `2.4m×0.5m` 工业嵌入式走廊灯带（`§7.7` 光源锚点） | `05` | 需新建 | 已验收 |
| `floor_patch.m05.grating_room_edged` | 过渡地板块 | 透明底 90° 纯俯视 `15m×13m` 警示边钢格栅房间地板整块 | `05` | 需新建 | 已验收 |
| `scenery.m05.hazard_strip_floor` | 地表装饰 | 透明底 90° 纯俯视 `6m×1.4m` 红黄黑斜纹走廊门槛警戒带 | `05` | 需新建 | 已验收 |
| `tile.m06.manor_garden_grass` | 地砖 | 无缝 90° 纯俯视暮色月光花园草地与碎石小径地砖 | `06` | 需新建 | 已验收 |
| `floor.m06.dream_checkered` | 室内地板 | 无缝 90° 纯俯视黑白/象牙岩灰棋盘大理石地板 | `06` | 需新建 | 已验收 |
| `wall.m06.manor_victorian` | 墙体 | 透明底 90° 纯俯视象牙石雕维多利亚公馆墙体（`v2` 纯平对称压顶） | `06` | 需新建 | 已验收 |
| `prop.m06.sunflower_bush` | 潜行暗区 | 透明底 90° 纯俯视暮色月光高耸向日葵潜行花丛 | `06` | 需新建 | 已验收 |
| `prop.m06.youkai_ward_node` | 机关/隐蔽件 | 透明底 90° 纯俯视紫红妖怪结界符阵防御节点（`§7.7` 锐利细纹） | `06` | 需新建 | 已验收 |
| `container.m06.scythe_rack` | 容器 | 透明底 90° 纯俯视铁艺平置双镰陈列架 | `06` | 需新建 | 已验收 |
| `container.m06.tile_pile` | 容器 | 透明底 90° 纯俯视碎裂棋盘地砖散落堆 | `06` | 需新建 | 已验收 |
| `container.m06.sunflower_planter` | 容器 | 透明底 90° 纯俯视石砌向日葵盛开花圃 | `06` | 需新建 | 已验收 |
| `container.m06.spell_desk` | 容器 | 透明底 90° 纯俯视绯红桌布空白符卡书案 | `06` | 需新建 | 已验收 |
| `container.m06.moonlight_basin` | 容器 | 透明底 90° 纯俯视银青微光月光凝露石盆（`§7.7` 紧凑水心） | `06` | 需新建 | 已验收 |
| `landmark.m06.dream_mosaic_plaza` | 地标 | 透明底 90° 纯俯视 `12m` 圆形向日葵弦月镶嵌地纹 | `06` | 需新建 | 已验收 |
| `landmark.m06.yuuka_parasol_seat` | 地标 | 透明底 90° 纯俯视幽香碎花蕾丝阳伞与铁艺茶座 | `06` | 需新建 | 已验收 |
| `ground_base.m06.manor_garden` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 月光花园与蜿蜒砾径总体底图（L0 空地基底层） | `06` | 需新建 | 已验收 |
| `wall_corner.m06.manor_victorian` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 象牙绯红雕花石墙转角压帽（可跨 `06/07` 复用） | `06,07` | 需新建 | 已验收 |
| `floor_patch.m06.checkered_wing_edged` | 过渡地板块 | 透明底 90° 纯俯视 `15m×14m` 苔石包边棋盘大理石翼楼整块 | `06` | 需新建 | 已验收 |
| `scenery.m06.crimson_runner_rug` | 地表装饰 | 透明底 90° 纯俯视 `8m×2.6m` 绯红金边维多利亚走廊长毯 | `06` | 需新建 | 已验收 |
| `prop.m06.mossy_garden_wall` | 掩体 | 透明底 90° 纯俯视 `3.6m×1.0m` 苔藓低矮石雕花园矮墙掩体 | `06` | 需新建 | 已验收 |
| `landmark.m06.wrought_iron_gate` | 地标 | 透明底 90° 纯俯视 `4.5m×0.9m` 西北门卫黑色雕花铁门顶架 | `06` | 需新建 | 已验收 |
| `tile.m07.park_limestone` | 地砖 | 无缝 90° 纯俯视欧式浅石灰岩公园步道与草坪过渡地砖 | `07` | 需新建 | 已验收 |
| `tile.m07.clear_pool_water` | 地砖 | 无缝 90° 纯俯视深宝蓝青瓷深水池底水波地砖（`v2` 不可涉水阻挡池） | `07` | 需新建 | 已验收 |
| `floor.m07.gazebo_marble` | 室内地板 | 无缝 90° 纯俯视欧式凉亭/长廊浅白大理石地板 | `07` | 需新建 | 已验收 |
| `wall.m07.colonnade_stone` | 墙体 | 透明底 90° 纯俯视古典浅石灰岩实心墙顶压帽（对称平面截面） | `07` | 需新建 | 已验收 |
| `prop.m07.park_hedge_bush` | 潜行暗区 | 透明底 90° 纯俯视修剪整齐的欧式黄杨树篱潜行灌木 | `07` | 需新建 | 已验收 |
| `prop.m07.ice_patch_decor` | 地表装饰 | 透明底 90° 纯俯视东北⑨号冰霜浅滩薄冰覆盖贴图 | `07` | 需新建 | 已验收 |
| `prop.m07.park_statue_decor` | 掩体 | 透明底 90° 纯俯视纯装饰欧式石雕像柱（场景建筑掩体，非半身像掉落物） | `07` | 需新建 | 已验收 |
| `prop.m07.hidden_bust_corner` | 机关/隐蔽件 | 透明底 90° 纯俯视盲盒式迷你 PVC 半身手办（`v3`，非石雕；无黑边低饱和苔草/象牙/暗影 3 表面融合变体） | `07` | 需新建 | 已验收 |
| `container.m07.poolside_fountain` | 容器 | 透明底 90° 纯俯视池畔石雕蓄水盆/水泉容器 | `07` | 需新建 | 已验收 |
| `container.m07.sluice_basket` | 容器 | 透明底 90° 纯俯视水闸铁丝滤网捞鱼筐 | `07` | 需新建 | 已验收 |
| `container.m07.ice_bucket` | 容器 | 透明底 90° 纯俯视覆霜冰块木桶 | `07` | 需新建 | 已验收 |
| `container.m07.park_tool_box` | 容器 | 透明底 90° 纯俯视公园深绿金属维修工具箱 | `07` | 需新建 | 已验收 |
| `landmark.m07.clear_drinking_font` | 地标 | 透明底 90° 纯俯视八角亭古典清水直饮喷泉 | `07` | 需新建 | 已验收 |
| `ground_base.m07.clear_pool_park` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 欧式封闭石沿深水环池与四向步道总体底图（`v2` 无下水台阶不可涉水，L0 空地基底层） | `07` | 需新建 | 已验收 |
| `wall_corner.m07.colonnade_stone` | 墙体 | 透明底 90° 纯俯视 `1.4m×1.4m` 古典浅石灰岩墙角方帽 | `07` | 需新建 | 已验收 |
| `landmark.m07.center_fountain_mosaic` | 地标 | 透明底 90° 纯俯视 `12m` 圆形古典茛苕花瓣喷泉镶嵌地纹 | `07` | 需新建 | 已验收 |
| `prop.m07.park_bench_marble` | 掩体/装饰 | 透明底 90° 纯俯视 `2.4m×0.8m` 苔纹浅白大理石公园长凳 | `07` | 需新建 | 已验收 |
| `prop.m07.park_lamp_post` | 光源锚点 | 透明底 90° 纯俯视锻铁欧式庭院灯顶盖（§7.7 无烘焙泛光，紧凑暖黄玻璃芯） | `07` | 需新建 | 已验收 |
| `tile.m08.shrine_moss_stone` | 地砖 | 无缝 90° 纯俯视暮色青苔神社石板参道与林土地砖 | `08` | 需新建 | 已验收 |
| `tile.m08.koi_pond_water` | 地砖 | 无缝 90° 纯俯视清澈翡翠锦鲤池水波地砖（可涉水） | `08` | 需新建 | 已验收 |
| `floor.m08.shrine_hinoki` | 室内地板 | 无缝 90° 纯俯视暖木色桧木本殿/社务所地板 | `08` | 需新建 | 已验收 |
| `wall.m08.shrine_timber` | 墙体 | 透明底 90° 纯俯视风化朱红与铁瓦脊神社实心墙顶压帽 | `08` | 需新建 | 已验收 |
| `prop.m08.shrine_cedar_bush` | 潜行暗区 | 透明底 90° 纯俯视暮色古杉夏草潜行灌木 | `08` | 需新建 | 已验收 |
| `prop.m08.stone_lantern` | 光源锚点/掩体 | 透明底 90° 纯俯视青苔石灯笼顶盖（§7.7 无烘焙泛光，紧凑暖黄玻璃芯，兼暗匣外观） | `08` | 需新建 | 已验收 |
| `container.m08.feather_box` | 容器 | 透明底 90° 纯俯视注连绳木质羽毛匣 | `08` | 需新建 | 已验收 |
| `container.m08.wing_reliquary` | 容器 | 透明底 90° 纯俯视休眠/激活双态翼人圣匣神龛（激活态露发光三羽，无外溢光晕） | `08` | 需新建 | 已验收 |
| `container.m08.omikuji_box` | 容器 | 透明底 90° 纯俯视木质御神签抽屉柜 | `08` | 需新建 | 已验收 |
| `container.m08.talisman_stand` | 容器 | 透明底 90° 纯俯视平置式符札/绘马木托盘（`v2` 纯俯视） | `08` | 需新建 | 已验收 |
| `container.m08.vestment_chest` | 容器 | 透明底 90° 纯俯视朱漆巫女服/面具木箱 | `08` | 需新建 | 已验收 |
| `landmark.m08.saisen_box` | 地标 | 透明底 90° 纯俯视本殿格栅木制赛钱箱 | `08` | 需新建 | 已验收 |
| `ground_base.m08.shiraho_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 暮色神社参道、桧木空台与可涉水浅锦鲤池总体底图（L0 空地基底层） | `08` | 需新建 | 已验收 |
| `wall_corner.m08.shrine_timber` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 朱红铁瓦神社墙角方帽 | `08` | 需新建 | 已验收 |
| `prop.m08.sakura_canopy_decor` | 地表装饰 | 透明底 90° 纯俯视暮色樱树俯视花冠（东北山坡） | `08` | 需新建 | 已验收 |
| `prop.m08.feather_petal_decal` | 地表装饰 | 透明底 90° 纯俯视散落白羽与淡樱花瓣贴花（《AIR》意象） | `08` | 需新建 | 已验收 |
| `landmark.m08.chozuya_basin` | 地标 | 透明底 90° 纯俯视青苔花岗岩竹筒手水舍水钵（`#26` 交互锚点） | `08` | 需新建 | 已验收 |
| `landmark.m08.torii_gate` | 地标 | 透明底 90° 纯俯视对称朱漆黑脊大鸟居顶梁笠木（替代旧扁平 `prop_torii_gate.png`） | `08` | 需新建 | 已验收 |
| `tile.m09.graveyard_mud_slate` | 地砖 | 无缝 90° 纯俯视冷月泥土与碎石苔藓墓园地砖 | `09` | 需新建 | 已验收 |
| `wall.m09.iron_fence_ruin` | 墙体 | 透明底 90° 纯俯视断续锈蚀铁栏与残破石垣顶面压帽 | `09` | 需新建 | 已验收 |
| `prop.m09.thorn_grave_bush` | 潜行暗区 | 透明底 90° 纯俯视干枯黑绿荆棘潜行灌木 | `09` | 需新建 | 已验收 |
| `prop.m09.gravestone_cover` | 掩体 | 透明底 90° 纯俯视歪斜青苔墓碑顶面掩体（3 变体：方碑/圆拱/十字） | `09` | 需新建 | 已验收 |
| `prop.m09.dead_oak_tree` | 掩体 | 透明底 90° 纯俯视枯死扭曲老树（透空枝干） | `09` | 需新建 | 已验收 |
| `prop.m09.pitfall_rune_tile` | 机关/隐蔽件 | 透明底 90° 纯俯视黑曜石紫纹落穴陷阱方砖（§7.7 无外溢泛光） | `09` | 需新建 | 已验收 |
| `container.m09.grave_coffin` | 容器 | 透明底 90° 纯俯视露天青苔灰石棺（16 口混装开棺） | `09` | 需新建 | 已验收 |
| `container.m09.blood_coffin` | 容器 | 透明底 90° 纯俯视休眠/激活双态猩红封印圣棺（激活态露鲜红圣瓶，无外溢光晕） | `09` | 需新建 | 已验收 |
| `container.m09.tomb_trap_cache` | 容器 | 透明底 90° 纯俯视三烛石祭龛（§7.7 紧凑烛芯无烘焙泛光） | `09` | 需新建 | 已验收 |
| `landmark.m09.duel_grave_stele` | 地标 | 透明底 90° 纯俯视阶梯哥特方碑顶椎（`v2` 对称平俯视） | `09` | 需新建 | 已验收 |
| `ground_base.m09.graveyard_field` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 非对称冷月乱葬岗蜿蜒泥道与西北石台底图（L0 空地基底层） | `09` | 需新建 | 已验收 |
| `wall_corner.m09.iron_fence_ruin` | 墙体 | 透明底 90° 纯俯视 `1.3m×1.3m` 青苔铁饰墓墙转角方帽 | `09` | 需新建 | 已验收 |
| `prop.m09.bone_pit_decal` | 地表装饰 | 透明底 90° 纯俯视东侧浅凹遗骸土坑贴花 | `09` | 需新建 | 已验收 |
| `prop.m09.tomb_candle_lantern` | 光源锚点 | 透明底 90° 纯俯视八角锻铁墓园幽光灯顶盖（§7.7 紧凑青绿灯芯，无烘焙泛光） | `09` | 需新建 | 已验收 |
| `tile.m10.mesklin_basalt` | 地砖 | 无缝 90° 纯俯视暗黑褐层状重玄武岩砾石地砖 | `10` | 需新建 | 已验收 |
| `tile.m10.methane_river` | 地砖 | 无缝 90° 纯俯视苍青虹彩液态甲烷浅河水波地砖（可涉水） | `10` | 需新建 | 已验收 |
| `prop.m10.pressure_lichen_bush` | 潜行暗区 | 透明底 90° 纯俯视紫青压扁异星地衣潜行灌木 | `10` | 需新建 | 已验收 |
| `prop.m10.basalt_slab_cover` | 掩体 | 透明底 90° 纯俯视单层矮崖边沿（规则 #13 伪高低差） | `10` | 需新建 | 已验收 |
| `prop.m10.hull_bridge_scrap` | 地表装饰 | 透明底 90° 纯俯视残骸金属浮桥 | `10` | 需新建 | 已验收 |
| `container.m10.probe_case` | 容器 | 透明底 90° 纯俯视钛灰橙条黑匣子通讯箱 | `10` | 需新建 | 已验收 |
| `container.m10.optics_pod` | 容器 | 透明底 90° 纯俯视休眠/激活双态圆柱高耐压光学载荷舱（激活态露青色巨透镜） | `10` | 需新建 | 已验收 |
| `container.m10.gas_cylinder_rack` | 容器 | 透明底 90° 纯俯视河岸采样高压气瓶架 | `10` | 需新建 | 已验收 |
| `container.m10.sled_weapon_rack` | 容器 | 透明底 90° 纯俯视骨木土著冰橇长矛架 | `10` | 需新建 | 已验收 |
| `container.m10.rock_pile` | 容器 | 透明底 90° 纯俯视重玄武岩碎岩堆 | `10` | 需新建 | 已验收 |
| `landmark.m10.crashed_polar_probe` | 地标 | 透明底 90° 纯俯视压扁失事钛金极地科考探测器残骸 | `10` | 需新建 | 已验收 |
| `ground_base.m10.mesklin_valley` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 玄武岩谷地、双陨坑与环面连续可涉水甲烷河底图（L0 空地基底层） | `10` | 需新建 | 已验收 |
| `prop.m10.basalt_ramp_scenery` | 地表装饰 | 透明底 90° 纯俯视单层浅阶玄武岩斜坡模块（规则 #13 过渡） | `10` | 需新建 | 已验收 |
| `prop.m10.methane_crystal_cluster` | 光源锚点 | 透明底 90° 纯俯视冰青甲烷结晶簇（§7.7 紧凑冰芯，无烘焙泛光） | `10` | 需新建 | 已验收 |
| `tile.m11.school_corridor_tile` | 地砖 | 无缝 90° 纯俯视日式高校水磨石主走廊地砖 | `11` | 需新建 | 已验收 |
| `floor.m11.principal_parquet` | 室内地板 | 无缝 90° 纯俯视校长室深胡桃拼木地板（红毯已拆为独立 `scenery`） | `11` | 需新建 | 已验收 |
| `floor.m11.guild_grating` | 室内地板 | 无缝 90° 纯俯视公会地下工坊深灰工业钢格栅地板 | `11` | 需新建 | 已验收 |
| `wall.m11.school_office_wall` | 墙体 | 透明底 90° 纯俯视日式校园办公楼对称内隔墙顶帽 | `11` | 需新建 | 已验收 |
| `prop.m11.blackout_curtain_alcove` | 潜行暗区 | 透明底 90° 纯俯视深色遮光幕布与滑轨暗格（规则 #9） | `11` | 需新建 | 已验收 |
| `prop.m11.booby_trap_plate` | 机关/隐蔽件 | 透明底 90° 纯俯视黄红夸张压力踏板与弹簧铁锤轨道警示纹 | `11` | 需新建 | 已验收 |
| `container.m11.sss_gun_case` | 容器 | 透明底 90° 纯俯视军绿硬壳战术装备/枪械箱 | `11` | 需新建 | 已验收 |
| `container.m11.sss_ammo_crate` | 容器 | 透明底 90° 纯俯视木质军需弹药箱 | `11` | 需新建 | 已验收 |
| `container.m11.guild_workbench` | 容器 | 透明底 90° 纯俯视公会铁匠杂物工具台 | `11` | 需新建 | 已验收 |
| `container.m11.sss_chair_rack` | 容器 | 透明底 90° 纯俯视平置式折叠凳金属托架（`v2` 纯俯视无轮子侧视） | `11` | 需新建 | 已验收 |
| `container.m11.mapo_warmer` | 容器 | 透明底 90° 纯俯视对称不锈钢辣味麻婆豆腐保温台（`v2` 纯俯视） | `11` | 需新建 | 已验收 |
| `container.m11.distortion_vault` | 容器 | 透明底 90° 纯俯视休眠/激活双态青光特装机密柜（无外溢光晕） | `11` | 需新建 | 已验收 |
| `landmark.m11.principal_desk` | 地标 | 透明底 90° 纯俯视胡桃木校长作战办公桌（含双皮椅与紧凑台灯） | `11` | 需新建 | 已验收 |
| `landmark.m11.meal_ticket_machine` | 地标 | 透明底 90° 纯俯视复古红光食堂餐券贩卖机顶盖（§7.7 无外溢光晕） | `11` | 需新建 | 已验收 |
| `ground_base.m11.sss_hq_floorplan` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 对天使用作战本部四向对齐空室内平面底图（`--mask` 环面修缝 `v2`，L0 基底层） | `11` | 需新建 | 已验收 |
| `wall_corner.m11.school_office_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 校园办公楼转角方帽（可跨 `11/14/17` 复用） | `11,14,17` | 需新建 | 已验收 |
| `scenery.m11.principal_crimson_rug` | 地表装饰 | 透明底 90° 纯俯视 `9m×6m` 校长室绯红金边织锦地毯 | `11` | 需新建 | 已验收 |
| `prop.m11.leather_sofa_cover` | 掩体 | 透明底 90° 纯俯视 `2.4m×1.0m` 深棕黑拉扣真皮办公沙发 | `11` | 需新建 | 已验收 |
| `prop.m11.ceiling_lamp_strip` | 光源锚点 | 透明底 90° 纯俯视双管荧光吸顶灯条（§7.7 紧凑灯芯，无烘焙泛光） | `11` | 需新建 | 已验收 |
| `tile.m12.coastal_town_road` | 地砖 | 无缝 90° 纯俯视海边渔村柏油路地砖（沙滩已拆为独立无缝 `tile`） | `12` | 需新建 | 已验收 |
| `tile.m12.summer_sea_shallows` | 地砖 | 无缝 90° 纯俯视澄澈翡翠夏日浅海水波地砖（可涉水） | `12` | 需新建 | 已验收 |
| `floor.m12.tatami_wood` | 室内地板 | 无缝 90° 纯俯视日式海滨民居 `2×2` 榻榻米地板 | `12` | 需新建 | 已验收 |
| `wall.m12.coastal_house_wall` | 墙体 | 透明底 90° 纯俯视海滨木屋对称顶帽墙体 | `12` | 需新建 | 已验收 |
| `prop.m12.seawall_embankment` | 掩体 | 透明底 90° 纯俯视单层混凝土海堤顶梁（规则 #13，石阶拆为独立 `prop`） | `12` | 需新建 | 已验收 |
| `prop.m12.coastal_pine_bush` | 潜行暗区 | 透明底 90° 纯俯视海岸防风黑松潜行灌木 | `12` | 需新建 | 已验收 |
| `container.m12.beach_cooler` | 容器 | 透明底 90° 纯俯视蓝白海滩冷饮保温箱 | `12` | 需新建 | 已验收 |
| `container.m12.seaside_bar_rack` | 容器 | 透明底 90° 纯俯视海边小酒馆木制俯视酒瓶台架 | `12` | 需新建 | 已验收 |
| `container.m12.kitchen_shelf` | 容器 | 透明底 90° 纯俯视老杂货铺碗锅玻璃杯厨具货架 | `12` | 需新建 | 已验收 |
| `container.m12.home_cupboard` | 容器 | 透明底 90° 纯俯视日式民居木橱柜（含救生衣/恐龙玩偶/针线） | `12` | 需新建 | 已验收 |
| `container.m12.furniture_cache` | 容器 | 透明底 90° 纯俯视休眠/激活双态蓝布罩搬家家电堆（无外溢光晕） | `12` | 需新建 | 已验收 |
| `landmark.m12.peach_vending_machine` | 地标 | 透明底 90° 纯俯视蓝白复古夏日果汁贩卖机顶盖（§7.7 紧凑灯芯） | `12` | 需新建 | 已验收 |
| `ground_base.m12.summer_coast_base` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 夏之镇数学 `C^∞` 周期海岸线与柏油公路底图（南北浅海可涉水，L0 基底层） | `12` | 需新建 | 已验收 |
| `tile.m12.summer_beach_sand` | 地砖 | 无缝 90° 纯俯视阳光金色沙滩波纹细沙地砖 | `12` | 需新建 | 已验收 |
| `tile.m12.village_grass_stone` | 地砖 | 无缝 90° 纯俯视海滨村落庭院草地地砖 | `12` | 需新建 | 已验收 |
| `wall_corner.m12.coastal_house_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 海滨木屋转角方帽（可跨 `12/18/20` 复用） | `12,18,20` | 需新建 | 已验收 |
| `scenery.m12.wooden_pier_deck` | 地表装饰 | 透明底 90° 纯俯视跨海木栈桥纵向模块（南北对位环面连通） | `12` | 需新建 | 已验收 |
| `prop.m12.wooden_rowboat_decor` | 掩体/装饰 | 透明底 90° 纯俯视南栈桥系泊风化木制小舟 | `12` | 需新建 | 已验收 |
| `prop.m12.seawall_stairs` | 地形过渡 | 透明底 90° 纯俯视单层海堤下滩五级混凝土石阶（规则 #13） | `12` | 需新建 | 已验收 |
| `tile.m13.scorched_obsidian` | 地砖 | 无缝 90° 纯俯视炙烤黑曜岩与铁锈焦土地砖 | `13` | 需新建 | 已验收 |
| `tile.m13.rehydration_water` | 地砖 | 无缝 90° 纯俯视苍青浸泡池水波地砖（可涉水，高斯高通展平） | `13` | 需新建 | 已验收 |
| `floor.m13.pyramid_basalt` | 室内地板 | 无缝 90° 纯俯视三体黑曜石金字塔平台 `4×4` 玄武岩方砖 | `13` | 需新建 | 已验收 |
| `wall.m13.trisolaran_monolith` | 墙体 | 透明底 90° 纯俯视粗野主义棱角黑石壁对称顶帽 | `13` | 需新建 | 已验收 |
| `prop.m13.ash_ridge_bush` | 潜行暗区 | 透明底 90° 纯俯视金属灰晶碎屑潜行带 | `13` | 需新建 | 已验收 |
| `prop.m13.dehydrated_scrolls` | 掩体 | 透明底 90° 纯俯视浅褐纤维脱水卷轴堆 | `13` | 需新建 | 已验收 |
| `container.m13.pendulum_rack` | 容器 | 透明底 90° 纯俯视平置式铜铁三体钟摆仪器架 | `13` | 需新建 | 已验收 |
| `container.m13.sophon_array` | 容器 | 透明底 90° 纯俯视银镜多面体智子阵列箱 | `13` | 需新建 | 已验收 |
| `container.m13.trisolaran_terminal` | 容器 | 透明底 90° 纯俯视黑银棱角通讯终端箱（§7.7 紧凑灯芯） | `13` | 需新建 | 已验收 |
| `container.m13.rehydration_cistern` | 容器 | 透明底 90° 纯俯视浸泡池畔石雕蓄水缸 | `13` | 需新建 | 已验收 |
| `container.m13.cosmic_vault` | 容器 | 透明底 90° 纯俯视休眠/激活双态水滴/二向箔银铬封装舱（无外溢光晕） | `13` | 需新建 | 已验收 |
| `landmark.m13.giant_pendulum_arc` | 地标 | 透明底 90° 纯俯视巨型黄铜钟摆弧槽遗迹地纹 | `13` | 需新建 | 已验收 |
| `ground_base.m13.trisolaris_ruins_base` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 三体星手绘空底图（`v2`，保留概念图碎石带/浮尘路缘/倒角广场，`--mask` 环面修缝，L0 基底层） | `13` | 需新建 | 已验收 |
| `wall_corner.m13.trisolaran_monolith` | 墙体 | 透明底 90° 纯俯视 `1.3m×1.3m` 黑曜石壁转角方帽（可跨 `13/28/30/32` 复用） | `13,28,30,32` | 需新建 | 已验收 |
| `prop.m13.obsidian_stairs` | 地形过渡 | 透明底 90° 纯俯视单层黑曜石五级观测台台阶（规则 #13） | `13` | 需新建 | 已验收 |
| `prop.m13.deterrence_pedestal` | 光源/机关锚点 | 透明底 90° 纯俯视执剑人威慑红钮黑石座（4 禁解锁，`#26` 交互锚点，§7.7 无烘焙泛光） | `13` | 需新建 | 已验收 |
| `prop.m13.droplet_pod_decor` | 掩体/装饰 | 透明底 90° 纯俯视镜面银铬强相互作用水滴探测器 | `13` | 需新建 | 已验收 |
| `landmark.m13.ruined_radar_dish` | 地标 | 透明底 90° 纯俯视东南残破抛物面监听雷达盘 | `13` | 需新建 | 已验收 |
| `prop.m13.obsidian_boulder_cluster` | 掩体/装饰 | 透明底 90° 纯俯视黑曜岩焦土巨石露头与碎岩堆（2 变体：`v1` 岩块露头 / `v2` 离散碎砾） | `13` | 需新建 | 已验收 |
| `prop.m13.plaza_monolith_pillar` | 掩体/装饰 | 透明底 90° 纯俯视中央广场北口黑曜石黄铜线刻方柱顶帽 | `13` | 需新建 | 已验收 |
| `scenery.m13.dust_crack_decal` | 地表装饰 | 透明底 90° 纯俯视焦土浮尘与石面细裂纹风化贴花（软化石板边沿） | `13` | 需新建 | 已验收 |
| `scenery.m13.ash_pebble_patch` | 地表装饰 | 透明底 90° 纯俯视火山灰烟迹与碎黑曜石砾屑贴花（外围荒原铺陈） | `13` | 需新建 | 已验收 |
| `tile.m14.sakura_campus_stone` | 地砖 | 无缝 90° 纯俯视暮春落樱校园石板坡道地砖 | `14` | 需新建 | 已验收 |
| `floor.m14.classroom_parquet` | 室内地板 | 无缝 90° 纯俯视光坂教室与演剧部暖木拼接地板 | `14` | 需新建 | 已验收 |
| `floor.m14.lab_ceramic_tile` | 室内地板 | 无缝 90° 纯俯视理科室与保健室 `4×4` 浅灰陶瓷地砖 | `14` | 需新建 | 已验收 |
| `wall.m14.hikarizaka_school_wall` | 墙体 | 透明底 90° 纯俯视暮色白灰校舍对称顶帽墙体 | `14` | 需新建 | 已验收 |
| `prop.m14.sakura_retaining_wall` | 掩体 | 透明底 90° 纯俯视单层樱花坂道石砌挡土墙顶梁（规则 #13） | `14` | 需新建 | 已验收 |
| `prop.m14.sakura_hedge_bush` | 潜行暗区 | 透明底 90° 纯俯视落樱修剪灌木树篱潜行丛 | `14` | 需新建 | 已验收 |
| `container.m14.chalk_podium` | 容器 | 透明底 90° 纯俯视木质教室讲台与粉笔教具柜 | `14` | 需新建 | 已验收 |
| `container.m14.science_lab_bench` | 容器 | 透明底 90° 纯俯视理科实验台（烧瓶与试剂架，无外溢光晕） | `14` | 需新建 | 已验收 |
| `container.m14.infirmary_cabinet` | 容器 | 透明底 90° 纯俯视保健室白漆医药玻璃柜（无红十字标） | `14` | 需新建 | 已验收 |
| `container.m14.drama_club_rack` | 容器 | 透明底 90° 纯俯视演剧部平置式服装道具箱（含折叠智代专用熊装/校服/书与照片） | `14` | 需新建 | 已验收 |
| `container.m14.shaved_ice_counter` | 容器 | 透明底 90° 纯俯视木质冰沙小摊推车与糖浆冷柜台面 | `14` | 需新建 | 已验收 |
| `landmark.m14.shop_vending_bank` | 地标 | 透明底 90° 纯俯视复古红蓝白三联自动售货机商店组顶盖（§7.7 紧凑灯芯） | `14` | 需新建 | 已验收 |
| `ground_base.m14.hikarizaka_campus` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 光坂高校手绘空底图（去光束去家具、双侧石阶凿通，`--mask` 环面修缝 + 樱冠包裹，L0 基底层） | `14` | 需新建 | 已验收 |
| `wall_corner.m14.hikarizaka_school_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 校舍墙体转角方帽（可跨 `14/17/19` 复用） | `14,17,19` | 需新建 | 已验收 |
| `container.m14.sports_locker` | 容器 | 透明底 90° 纯俯视深绿钢制校园体育器材锁箱（含木/铝球棒，对齐 §四 池 6） | `14` | 需新建 | 已验收 |
| `prop.m14.sakura_canopy_decor` | 地表装饰 | 透明底 90° 纯俯视暮春樱花树俯视花冠（边界包裹压缝与林冠补料） | `14` | 需新建 | 已验收 |
| `prop.m14.sakura_stairs` | 地形过渡 | 透明底 90° 纯俯视单层混凝土樱花坂道六级侧阶（规则 #13） | `14` | 需新建 | 已验收 |
| `prop.m14.student_desk_cover` | 掩体/装饰 | 透明底 90° 纯俯视日式教室木质学生课桌椅（纯 90° 俯视） | `14` | 需新建 | 已验收 |
| `prop.m14.bicycle_rack_cover` | 掩体/装饰 | 透明底 90° 纯俯视东南波纹板自行车棚顶盖 | `14` | 需新建 | 已验收 |
| `prop.m14.infirmary_bed_cover` | 掩体/装饰 | 透明底 90° 纯俯视保健室白框薄荷被静养病床 | `14` | 需新建 | 已验收 |
| `scenery.m14.petal_drift_decal` | 地表装饰 | 透明底 90° 纯俯视飘散暮粉落樱花瓣贴花（软化广场石板与压缝） | `14` | 需新建 | 已验收 |
| `tile.m15.mountain_cedar_moss` | 地砖 | 无缝 90° 纯俯视妖怪之山青苔杉林地砖 | `15` | 需新建 | 已验收 |
| `tile.m15.wind_lake_water` | 地砖 | 无缝 90° 纯俯视风神之湖澄澈碧青浅水波地砖（可涉水，高斯高通展平） | `15` | 需新建 | 已验收 |
| `floor.m15.moriya_hinoki` | 室内地板 | 无缝 90° 纯俯视守矢神社浅色素木桧板地板（X 余弦无缝） | `15` | 需新建 | 已验收 |
| `wall.m15.moriya_timber_wall` | 墙体 | 透明底 90° 纯俯视守矢神社素木石基对称顶帽墙体（无朱红漆） | `15` | 需新建 | 已验收 |
| `prop.m15.shrine_terrace_ledge` | 掩体 | 透明底 90° 纯俯视东岸神社单层青苔石砌挡土矮沿（规则 #13） | `15` | 需新建 | 已验收 |
| `prop.m15.mountain_cedar_bush` | 潜行暗区 | 透明底 90° 纯俯视深翠高山冷杉与山蕨潜行灌木 | `15` | 需新建 | 已验收 |
| `prop.m15.onbashira_pillar` | 掩体 | 透明底 90° 纯俯视缠绕注连绳与纸垂的巨型御柱顶帽（纯 90° 俯视） | `15` | 需新建 | 已验收 |
| `container.m15.miko_wardrobe` | 容器 | 透明底 90° 纯俯视靛蓝白风祝木制神职服饰与祭具箱 | `15` | 需新建 | 已验收 |
| `container.m15.moriya_omikuji_rack` | 容器 | 透明底 90° 纯俯视素木御神签抽屉与空白符卡架 | `15` | 需新建 | 已验收 |
| `container.m15.onbashira_talisman_box` | 容器 | 透明底 90° 纯俯视御柱底座暗铜灵符弹幕匣 | `15` | 需新建 | 已验收 |
| `container.m15.faith_reliquary` | 容器 | 透明底 90° 纯俯视休眠/激活双态靛蓝注连绳信仰圣匣（无外溢光晕） | `15` | 需新建 | 已验收 |
| `landmark.m15.moriya_wind_altar` | 地标 | 透明底 90° 纯俯视守矢本殿紧凑素木木格赛钱箱（`v2`，仅箱体不含注连绳/靛蓝帷幕，尺寸收缩不挡正门） | `15` | 需新建 | 已验收 |
| `prop.m15.shimenawa_banner` | 门楣挂饰 | 透明底 90° 纯俯视守矢本殿门楣注连绳、白纸垂与靛蓝神纹帷幕（独立挂饰层，与赛钱箱物理拆离） | `15` | 需新建 | 已验收 |
| `ground_base.m15.moriya_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 守矢神社手绘**零烘树 + 动态水体 RGBA 镂空**空底图（`v3`，去树去暖光，风神之湖盆地抠除 `alpha=0` 透出底层动态滚动 `tile.m15.wind_lake_water`，规则 #8/#17） | `15` | 需新建 | 已验收 |
| `wall_corner.m15.moriya_timber_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 守矢素木石基转角方帽 | `15` | 需新建 | 已验收 |
| `scenery.m15.wind_swirl_mosaic` | 地表装饰 | 透明底 90° 纯俯视中央风坪花岗岩螺旋风纹浮雕圆盘 | `15` | 需新建 | 已验收 |
| `scenery.m15.lake_wood_bridge` | 地表装饰 | 透明底 90° 纯俯视横跨风神之湖风化木栈桥 | `15` | 需新建 | 已验收 |
| `prop.m15.cedar_canopy_decor` | 树冠遮罩层 | 透明底 90° 纯俯视高山树冠 **`4` 种变体**（`canopyLayer` 规则 #17：`v1` 冷杉 / `v2` 蓝杉 / `v3` 扁柏 / `v4` 山毛榉淡金，视野重叠单棵半透明） | `15` | 需新建 | 已验收 |
| `scenery.m15.moss_ground_decal` | 地表装饰 | 透明底 90° 纯俯视潮湿青苔碎石针叶地被贴花（纯地面压缝，零树木） | `15` | 需新建 | 已验收 |
| `prop.m15.stone_lantern_cool` | 光源锚点 | 透明底 90° 纯俯视青苔花岗岩冷调石灯笼顶盖（§7.7 紧凑暖芯，无烘焙泛光） | `15` | 需新建 | 已验收 |
| `landmark.m15.snake_statue_altar` | 地标 | 透明底 90° 纯俯视北中神奈子盘蛇石像方座（纯 90° 俯视） | `15` | 需新建 | 已验收 |
| `landmark.m15.frog_statue_altar` | 地标 | 透明底 90° 纯俯视南岸诹访子青苔石蛙方座（纯 90° 俯视） | `15` | 需新建 | 已验收 |
| `tile.m16.viridian_forest_floor` | 地砖 | 无缝 90° 纯俯视常磐森林青苔林地与碎叶野花地砖 | `16` | 需新建 | 已验收 |
| `floor.m16.ranger_cabin_wood` | 室内地板 | 无缝 90° 纯俯视林间护林原木屋松木地板（X 余弦无缝） | `16` | 需新建 | 已验收 |
| `wall.m16.ranger_log_wall` | 墙体 | 透明底 90° 纯俯视原木拼接护林小屋墙体顶帽（左右对称拼接） | `16` | 需新建 | 已验收 |
| `prop.m16.tall_grass_bush` | 潜行暗区 | 透明底 90° 纯俯视关都经典深翠高草丛伏击潜行带（`2` 款有机变体：`v1` 经典高草 / `v2` 暗蕨高草，`bushes[]`） | `16` | 需新建 | 已验收 |
| `prop.m16.ancient_forest_tree` | 树冠遮罩层 | 透明底 90° 纯俯视常磐森林树冠 **`4` 种变体**（`canopyLayer` 规则 #17：`v1` 古橡 / `v2` 野苹果树 / `v3` 暖榆 / `v4` 深松，视野重叠单棵半透明） | `16` | 需新建 | 已验收 |
| `container.m16.bug_catcher_crate` | 容器 | 透明底 90° 纯俯视捕虫网与红白精灵球木质捕虫箱 | `16` | 需新建 | 已验收 |
| `container.m16.mushroom_log` | 容器 | 透明底 90° 纯俯视覆红斑毒菇与松茸的倾倒青苔腐木 | `16` | 需新建 | 已验收 |
| `container.m16.fruit_basket` | 容器 | 透明底 90° 纯俯视林间藤编果篮（`2` 款变体：`v1` 红苹果 / `v2` 香蕉） | `16` | 需新建 | 已验收 |
| `container.m16.hunter_trap_box` | 容器 | 透明底 90° 纯俯视暗铁捕兽夹与毒剂收纳铁箱 | `16` | 需新建 | 已验收 |
| `container.m16.trainer_camp_pack` | 容器 | 透明底 90° 纯俯视鹅黄草帽款训练家野营帆布包 | `16` | 需新建 | 已验收 |
| `container.m16.viridian_trainer_vault` | 容器 | 透明底 90° 纯俯视休眠/激活双态翡翠金饰常磐训练家锁箱（无外溢光晕） | `16` | 需新建 | 已验收 |
| `landmark.m16.viridian_glade_stump` | 地标 | 透明底 90° 纯俯视青苔古树桩与坂木半身像林隙遗座 | `16` | 需新建 | 已验收 |
| `ground_base.m16.viridian_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 常磐森林手绘**零烘树、零草丛、零道具**空底图（规则 #17，`--mask` 环面修缝 + 碎叶贴花，L0 基底层） | `16` | 需新建 | 已验收 |
| `wall_corner.m16.ranger_log_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 护林原木十字榫接转角方帽 | `16` | 需新建 | 已验收 |
| `prop.m16.tree_trunk_core` | 掩体 | 透明底 90° 纯俯视树木核心根桩（`canopyLayer` 下方极小 `pillar` 碰撞锚点，树冠淡出时显露） | `16` | 需新建 | 已验收 |
| `prop.m16.wooden_maze_fence` | 掩体 | 透明底 90° 纯俯视西南高草迷宫低矮圆木护栏横段 | `16` | 需新建 | 已验收 |
| `prop.m16.bear_trap` | 机关/陷阱 | 透明底 90° 纯俯视暗铁锯齿捕兽器（`TO` 天然守隘陷阱） | `16` | 需新建 | 已验收 |
| `prop.m16.campfire_ring` | 光源锚点 | 透明底 90° 纯俯视东南护林营地石砌营火圈（§7.7 紧凑余烬芯，无烘焙泛光） | `16` | 需新建 | 已验收 |
| `prop.m16.forest_boulder_decor` | 掩体 | 透明底 90° 纯俯视青苔花岗岩林地石块掩体 | `16` | 需新建 | 已验收 |
| `scenery.m16.moss_leaf_decal` | 地表装饰 | 透明底 90° 纯俯视潮湿青苔落叶野花地被贴花（纯地面压缝，零树木） | `16` | 需新建 | 已验收 |
| `tile.m17.academy_white_paving` | 地砖 | 无缝 90° 纯俯视学园都市银白石板林荫道地砖 | `17` | 需新建 | 已验收 |
| `floor.m17.dorm_cream_parquet` | 室内地板 | 无缝 90° 纯俯视常磐台女子宿舍暖橡木拼接地板（X 余弦无缝） | `17` | 需新建 | 已验收 |
| `floor.m17.esper_lab_tile` | 室内地板 | 无缝 90° 纯俯视超能力高压实验室冷蓝灰防静电地砖 | `17` | 需新建 | 已验收 |
| `wall.m17.tokiwadai_modern_wall` | 墙体 | 透明底 90° 纯俯视银白未来派学园混凝土与玻璃隔墙顶帽（左右对称拼接） | `17` | 需新建 | 已验收 |
| `prop.m17.academy_hedge_bush` | 潜行暗区 | 透明底 90° 纯俯视学舍之园修剪黄杨与暗玫瑰潜行树篱（`2` 款变体：`v1` 条带 / `v2` 团簇，`bushes[]`） | `17` | 需新建 | 已验收 |
| `prop.m17.academy_defense_node` | 机关/隐蔽件 | 透明底 90° 纯俯视银白自动防卫炮塔节点与红琥珀内嵌感应环（§7.7 无外溢光晕） | `17` | 需新建 | 已验收 |
| `container.m17.dorm_wardrobe` | 容器 | 透明底 90° 纯俯视常磐台宿舍白木双门衣柜 | `17` | 需新建 | 已验收 |
| `container.m17.academy_vending` | 容器 | 透明底 90° 纯俯视钴蓝学园都市自动售货机（无外溢光晕） | `17` | 需新建 | 已验收 |
| `container.m17.esper_audio_terminal` | 容器 | 透明底 90° 纯俯视幻想御手声波分析终端桌 | `17` | 需新建 | 已验收 |
| `container.m17.hv_coil_rack` | 容器 | 透明底 90° 纯俯视铜钢高压特斯拉线圈与造雾设备架（无外溢电弧） | `17` | 需新建 | 已验收 |
| `container.m17.maintenance_locker` | 容器 | 透明底 90° 纯俯视黄红警戒条钢制轻油与信管维护柜 | `17` | 需新建 | 已验收 |
| `container.m17.academy_tech_vault` | 容器 | 透明底 90° 纯俯视休眠/激活双态青光生物识别机密舱（无外溢光晕） | `17` | 需新建 | 已验收 |
| `landmark.m17.wind_turbine_base` | 地标 | 透明底 90° 纯俯视学园都市风力发电塔圆基座（动静拆分，不含旋转扇叶） | `17` | 需新建 | 已验收 |
| `ground_base.m17.tokiwadai_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 常磐台中学手绘**零烘树、零树篱、零道具、零泛光**空壳底图（规则 #17，L0 基底层） | `17` | 需新建 | 已验收 |
| `wall_corner.m17.tokiwadai_modern_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 银白未来派学园混凝土转角方帽 | `17` | 需新建 | 已验收 |
| `prop.m17.wind_turbine_rotor` | 动态组件 | 透明底 90° 纯俯视独立 3 叶白色玻璃钢风机扇轮（叠加于基座上由引擎平滑旋转） | `17` | 需新建 | 已验收 |
| `prop.m17.academy_tree_canopy` | 树冠遮罩层 | 透明底 90° 纯俯视学舍之园景观树冠 **`3` 种变体**（`canopyLayer` 规则 #17：`v1` 深绿樟树 / `v2` 银鼠尾草榆 / `v3` 白木兰，视野重叠单棵半透明） | `17` | 需新建 | 已验收 |
| `prop.m17.campus_bench` | 掩体 | 透明底 90° 纯俯视钢架石青条木校园公园长凳 | `17` | 需新建 | 已验收 |
| `prop.m17.dorm_desk_bed_decor` | 室内陈设 | 透明底 90° 纯俯视女子宿舍浅橡木单人床与藏青床尾毯 | `17` | 需新建 | 已验收 |
| `scenery.m17.plaza_em_ring_decal` | 地表装饰 | 透明底 90° 纯俯视八角广场银钢青槽电磁镶边环（中空透明，零泛光） | `17` | 需新建 | 已验收 |
| `tile.m18.autumn_brick_street` | 地砖 | 无缝 90° 纯俯视暮秋落叶石砖商店街与人行道地砖 | `18` | 需新建 | 已验收 |
| `floor.m18.shophouse_wood` | 室内地板 | 无缝 90° 纯俯视昭和木造商铺与汤馆旧杉木地板（X 余弦无缝） | `18` | 需新建 | 已验收 |
| `floor.m18.retro_cafe_tile` | 室内地板 | 无缝 90° 纯俯视复古米褐方格喫茶店地砖（raw 清晰网格） | `18` | 需新建 | 已验收 |
| `wall.m18.showa_storefront_wall` | 墙体 | 透明底 90° 纯俯视昭和木框灰泥商店街店铺隔墙顶帽（左右对称拼接） | `18` | 需新建 | 已验收 |
| `prop.m18.autumn_maple_bush` | 潜行暗区 | 透明底 90° 纯俯视红枫与金黄银杏落叶潜行灌木丛（`bushes[]`） | `18` | 需新建 | 已验收 |
| `prop.m18.autumn_streetlamp_bench` | 掩体 | 透明底 90° 纯俯视复古铁艺木质公园长凳（与街灯帽物理拆离） | `18` | 需新建 | 已验收 |
| `container.m18.cutlery_counter` | 容器 | 透明底 90° 纯俯视刃物五金铺木质菜刀与磨刀石柜台 | `18` | 需新建 | 已验收 |
| `container.m18.tableware_shelf` | 容器 | 透明底 90° 纯俯视餐具百货堆满碗锅与玻璃杯的木货架 | `18` | 需新建 | 已验收 |
| `container.m18.teahouse_counter` | 容器 | 透明底 90° 纯俯视昭和喫茶店露天木质茶摊推车与茶罐台 | `18` | 需新建 | 已验收 |
| `container.m18.milk_diner_cooler` | 容器 | 透明底 90° 纯俯视长森牛奶蓝白玻璃冷柜与热汤餐台 | `18` | 需新建 | 已验收 |
| `container.m18.furniture_showroom` | 容器 | 透明底 90° 纯俯视休眠/激活双态复古彩电沙发冰箱展厅（帆布遮罩 / 揭幕陈列） | `18` | 需新建 | 已验收 |
| `landmark.m18.autumn_postbox` | 地标 | 透明底 90° 纯俯视昭和复古圆筒红邮筒（秋枫街角地标） | `18` | 需新建 | 已验收 |
| `ground_base.m18.autumn_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 秋之镇手绘**零烘树、零街灯泛光、零陈设**空壳底图（规则 #17，L0 基底层） | `18` | 需新建 | 已验收 |
| `wall_corner.m18.showa_storefront_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 昭和暗杉木灰泥转角方帽 | `18` | 需新建 | 已验收 |
| `prop.m18.autumn_tree_canopy` | 树冠遮罩层 | 透明底 90° 纯俯视秋日树冠 **`3` 种变体**（`canopyLayer` 规则 #17：`v1` 深红枫 / `v2` 金黄银杏 / `v3` 焦橙秋榆，视野重叠单棵半透明） | `18` | 需新建 | 已验收 |
| `prop.m18.retro_streetlamp` | 光源锚点 | 透明底 90° 纯俯视昭和铸铁八角路灯顶帽（§7.7 紧凑暖芯，无烘焙泛光） | `18` | 需新建 | 已验收 |
| `scenery.m18.maple_plaza_emblem` | 地表装饰 | 透明底 90° 纯俯视中央十字路口黄铜石雕秋枫圆徽 | `18` | 需新建 | 已验收 |
| `scenery.m18.fallen_leaves_decal` | 地表装饰 | 透明底 90° 纯俯视零星飘落红枫银杏枯叶地被贴花（纯地面压缝，零树木） | `18` | 需新建 | 已验收 |
| `tile.m19.pokecenter_lobby_tile` | 地砖 | 无缝 90° 纯俯视精灵中心珍珠白大厅方砖 | `19` | 需新建 | 已验收 |
| `floor.m19.surgical_aqua_tile` | 室内地板 | 无缝 90° 纯俯视无菌浅青临床手术室方砖 | `19` | 需新建 | 已验收 |
| `floor.m19.ward_cream_tile` | 室内地板 | 无缝 90° 纯俯视静养病房与更衣室暖米色防滑地砖 | `19` | 需新建 | 已验收 |
| `wall.m19.pokecenter_coral_wall` | 墙体 | 透明底 90° 纯俯视白珊瑚红饰边医疗中心隔墙顶帽（左右对称拼接） | `19` | 需新建 | 已验收 |
| `prop.m19.ward_privacy_curtain` | 潜行暗区 | 透明底 90° 纯俯视淡薄荷半透明病房滑轨隔离帘（规则 #9 `bushes[]`） | `19` | 需新建 | 已验收 |
| `prop.m19.recovery_bed_cover` | 掩体 | 透明底 90° 纯俯视医疗中心病床与手术台（`2` 款变体：`v1` 蓝白静养病床 / `v2` 不锈钢手术台） | `19` | 需新建 | 已验收 |
| `container.m19.medicine_cabinet` | 容器 | 透明底 90° 纯俯视青白玻璃药剂柜（§7.7 无外溢光晕） | `19` | 需新建 | 已验收 |
| `container.m19.ailment_shelf` | 容器 | 透明底 90° 纯俯视五色异常状态解药分类药架 | `19` | 需新建 | 已验收 |
| `container.m19.surgical_cart` | 容器 | 透明底 90° 纯俯视不锈钢滚轮手术刀与针筒器械车 | `19` | 需新建 | 已验收 |
| `container.m19.nurse_locker` | 容器 | 透明底 90° 纯俯视粉白医护白衣与护士帽更衣柜 | `19` | 需新建 | 已验收 |
| `container.m19.biohazard_cooler` | 容器 | 透明底 90° 纯俯视黄紫警戒条高危冷链毒剂冰箱（无外溢光雾） | `19` | 需新建 | 已验收 |
| `landmark.m19.healing_machine_bay` | 地标 | 透明底 90° 纯俯视弧形珊瑚白 6 槽暖光自动恢复医疗台（紧凑暖芯无泛光） | `19` | 需新建 | 已验收 |
| `landmark.m19.pc_link_terminal` | 地标 | 透明底 90° 纯俯视青光精灵中心医疗 PC 通讯终端（紧凑青屏无泛光） | `19` | 需新建 | 已验收 |
| `ground_base.m19.pokecenter_shell` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 精灵中心 100% 全室内**零家具、零病床、零隔离帘、零泛光**空壳底图（L0 基底层） | `19` | 需新建 | 已验收 |
| `wall_corner.m19.pokecenter_coral_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 珊瑚红白医疗隔墙转角方帽 | `19` | 需新建 | 已验收 |
| `prop.m19.auto_glass_door` | 交互门 | 透明底 90° 纯俯视冰青磨砂双扇自动玻璃滑门（四向环面出口锚点） | `19` | 需新建 | 已验收 |
| `prop.m19.lobby_bench_counter` | 掩体 | 透明底 90° 纯俯视珍珠白配药房接待台与更衣室长凳 | `19` | 需新建 | 已验收 |
| `prop.m19.medical_crate_bin` | 杂物陈设 | 透明底 90° 纯俯视拉丝不锈钢医疗废液桶与小型补给箱 | `19` | 需新建 | 已验收 |
| `scenery.m19.pokeball_floor_emblem` | 地表装饰 | 透明底 90° 纯俯视中庭大厅平嵌珊瑚白红精灵球圆徽 | `19` | 需新建 | 已验收 |
| `tile.m20.faded_spring_street` | 地砖 | 无缝 90° 纯俯视衰败褪色裂纹春樱老街柏油地砖 | `20` | 需新建 | 已验收 |
| `floor.m20.bakery_timber` | 室内地板 | 无缝 90° 纯俯视古河面包房暖色旧木地板（X 余弦无缝） | `20` | 需新建 | 已验收 |
| `floor.m20.faded_shop_tile` | 室内地板 | 无缝 90° 纯俯视团子大家族杂货铺米白方格地砖（偶数周期裁剪） | `20` | 需新建 | 已验收 |
| `wall.m20.weathered_town_wall` | 墙体 | 透明底 90° 纯俯视风化灰绿与褪色灰泥老镇商铺墙体顶帽 | `20` | 需新建 | 已验收 |
| `prop.m20.spring_embankment_ledge` | 掩体 | 透明底 90° 纯俯视东北单层青苔石砌樱花公园堤岸矮沿（规则 #13） | `20` | 需新建 | 已验收 |
| `prop.m20.spring_blossom_bush` | 潜行暗区 | 透明底 90° 纯俯视淡粉落樱与荒草春灌木潜行丛（`bushes[]`） | `20` | 需新建 | 已验收 |
| `prop.m20.sandlot_backstop_fence` | 掩体 | 透明底 90° 纯俯视锈蚀铁丝挡球网矮掩体顶帽 | `20` | 需新建 | 已验收 |
| `container.m20.bakery_display` | 容器 | 透明底 90° 纯俯视严格顶视古河面包房玻璃面包柜（无外溢泛光） | `20` | 需新建 | 已验收 |
| `container.m20.dango_shelf` | 容器 | 透明底 90° 纯俯视严格顶视粉彩团子玩偶与和果子木货架 | `20` | 需新建 | 已验收 |
| `container.m20.town_shed_crate` | 容器 | 透明底 90° 纯俯视废弃铁棚喷雾罐与棒球器材木箱 | `20` | 需新建 | 已验收 |
| `landmark.m20.furukawa_brick_oven` | 地标 | 透明底 90° 纯俯视古河面包房贴墙红砖烤炉顶盖（紧凑暖口无泛光） | `20` | 需新建 | 已验收 |
| `landmark.m20.spring_town_clock` | 地标 | 透明底 90° 纯俯视萧条小镇空白石制街角时钟基座顶帽 | `20` | 需新建 | 已验收 |
| `ground_base.m20.spring_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 春之镇手绘**零烘树、零灌木、零道具、零泛光**空壳底图（规则 #17，L0 基底层） | `20` | 需新建 | 已验收 |
| `wall_corner.m20.weathered_town_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 风化灰绿灰泥转角方帽 | `20` | 需新建 | 已验收 |
| `prop.m20.spring_tree_canopy` | 树冠遮罩层 | 透明底 90° 纯俯视淡春树冠 **`3` 种变体**（`canopyLayer` 规则 #17：`v1` 淡粉垂樱 / `v2` 暮玫旧樱 / `v3` 鼠尾草春榆，视野重叠单棵半透明） | `20` | 需新建 | 已验收 |
| `prop.m20.weathered_park_bench` | 掩体 | 透明底 90° 纯俯视风化旧木公园与球场长凳 | `20` | 需新建 | 已验收 |
| `prop.m20.dango_stall_cart` | 容器/摆设 | 透明底 90° 纯俯视路边旧木顶棚团子小推车 | `20` | 需新建 | 已验收 |
| `scenery.m20.sakura_petal_decal` | 地表装饰 | 透明底 90° 纯俯视零星褪色淡粉落樱花瓣地被贴花（纯地面压缝，零树木） | `20` | 需新建 | 已验收 |
| `tile.m21.tarmac_academy_apron` | 地砖 | 无缝 90° 纯俯视深钢灰战术停机坪外坪与混凝土道地砖 | `21` | 需新建 | 已验收 |
| `floor.m21.pilot_dorm_wood` | 室内地板 | 无缝 90° 纯俯视圣G贵族女校飞行员整备室暖木地板（X 余弦无缝） | `21` | 需新建 | 已验收 |
| `floor.m21.hangar_steel_deck` | 室内地板 | 无缝 90° 纯俯视军械/通讯地堡舱深灰防滑钢板地板 | `21` | 需新建 | 已验收 |
| `wall.m21.gradius_brick_steel_wall` | 墙体 | 透明底 90° 纯俯视酒红砖象牙石贵族女校与钢甲地堡混合墙体顶帽 | `21` | 需新建 | 已验收 |
| `prop.m21.angled_blast_barrier` | 掩体 | 透明底 90° 纯俯视斜置混凝土防爆导流墙块（CQB 反视距掩体） | `21` | 需新建 | 已验收 |
| `prop.m21.academy_tactical_hedge` | 潜行暗区 | 透明底 90° 纯俯视深翠修剪女校庭院暗巷潜行树篱（`bushes[]`） | `21` | 需新建 | 已验收 |
| `prop.m21.defense_line_turret` | 机关/隐蔽件 | 透明底 90° 纯俯视严格顶视红琥珀三阶自动防线炮塔底座（无外溢光晕） | `21` | 需新建 | 已验收 |
| `container.m21.ammo_pallet` | 容器 | 透明底 90° 纯俯视军绿重装弹药与电池木托盘箱 | `21` | 需新建 | 已验收 |
| `container.m21.angel_weapon_pod` | 容器 | 透明底 90° 纯俯视白藏青天使队火神炮与激光武装柜 | `21` | 需新建 | 已验收 |
| `container.m21.academy_ops_locker` | 容器 | 透明底 90° 纯俯视通讯机房激光近战与非法枪械零件工作台 | `21` | 需新建 | 已验收 |
| `container.m21.pilot_wardrobe` | 容器 | 透明底 90° 纯俯视贵族女校飞行员服红木更衣柜顶盖 | `21` | 需新建 | 已验收 |
| `container.m21.underground_hatch_vault` | 容器 | 透明底 90° 纯俯视休眠/激活双态钴青地面加密军械提货舱（无外溢光晕，不切场景） | `21` | 需新建 | 已验收 |
| `container.m21.valkyrie_drop_pod` | 容器 | 透明底 90° 纯俯视休眠/激活双态白藏青决战兵器空投舱（无外溢光晕） | `21` | 需新建 | 已验收 |
| `landmark.m21.central_helipad` | 地标 | 透明底 90° 纯俯视八角形战术停机坪同心起降环贴花（中空透明，无字母标） | `21` | 需新建 | 已验收 |
| `ground_base.m21.gradius_grounds` | 总体底图 | 无缝/全幅 90° 纯俯视 `90m×90m` 圣G手绘**零烘树、零炮塔、零货箱、零泛光**反视距 CQB 基地空壳底图（规则 #17，L0 基底层） | `21` | 需新建 | 已验收 |
| `wall_corner.m21.gradius_brick_steel_wall` | 墙体 | 透明底 90° 纯俯视 `1.2m×1.2m` 红砖象牙石钢甲转角方帽 | `21` | 需新建 | 已验收 |
| `prop.m21.cargo_container_cover` | 掩体 | 透明底 90° 纯俯视军绿锈迹波纹钢制货运集装箱顶盖（CQB 阻视线掩体） | `21` | 需新建 | 已验收 |
| `prop.m21.academy_tree_canopy` | 树冠遮罩层 | 透明底 90° 纯俯视军校庭院树冠 **`2` 种变体**（`canopyLayer` 规则 #17：`v1` 深橄榄橡树 / `v2` 冷炭松柏，视野重叠单棵半透明） | `21` | 需新建 | 已验收 |
| `scenery.m21.tarmac_decal_patch` | 地表装饰 | 透明底 90° 纯俯视碎石裂纹与胎痕地被贴花（纯地面压缝，零树木） | `21` | 需新建 | 已验收 |
| `tile.m22.emerald_meadow_grass` | 地砖 | 无缝 90° 纯俯视暮色翡翠三叶草与野花纯草坪地砖（无土路） | `22` | 需新建 | 已验收 |
| `prop.m22.meadow_slope_ledge` | 掩体 | 透明底 90° 纯俯视单层青苔草丘石砌矮坎（规则 #13） | `22` | 需新建 | 已验收 |
| `prop.m22.clover_meadow_bush` | 潜行暗区 | 透明底 90° 纯俯视高三叶草与野花潜行丛（`2` 款变体：`v1` 白雏菊 / `v2` 黄野花，`bushes[]`，零额外大树） | `22` | 需新建 | 已验收 |
| `prop.m22.ancient_root_cover` | 掩体 | 透明底 90° 纯俯视青苔草坪矮石掩体 | `22` | 需新建 | 已验收 |
| `container.m22.memorial_satchel` | 容器 | 透明底 90° 纯俯视青苔石凳与亚由纪念装束包（发圈/书包/大衣） | `22` | 需新建 | 已验收 |
| `container.m22.season_doll_monument` | 容器 | 透明底 90° 纯俯视四季单层草丘石阶八角雕纹石台（`4` 季节变体：`v1` 春樱 / `v2` 夏阳 / `v3` 秋枫 / `v4` 冬雪，旋转朝向树心） | `22` | 需新建 | 已验收 |
| `container.m22.picnic_basket` | 容器 | 透明底 90° 纯俯视草坪格布野餐垫与编织野餐篮（杏仁豆腐/柠檬汁） | `22` | 需新建 | 已验收 |
| `container.m22.miracle_root_hollow` | 容器 | 透明底 90° 纯俯视休眠/激活双态中央巨树根下奇迹树洞（0~4 禁递进结实，无外溢光晕） | `22` | 需新建 | 已验收 |
| `landmark.m22.origin_world_tree` | 树冠遮罩层 | 透明底 90° 纯俯视正中央唯一巨木「初始之树」纯树冠层（规则 #17 `canopyLayer` 独立拆分，玩家走入时半透明显露根洞） | `22` | 需新建 | 已验收 |
| `prop.m22.origin_trunk_roots` | 地标底座 | 透明底 90° 纯俯视「初始之树」辐射盘根与紧凑实心树心基座（规则 #17 L1 层，与树冠物理拆离） | `22` | 需新建 | 已验收 |
| `container.m22.gift_doll_box` | 容器 | 透明底 90° 纯俯视四季石台丝带纪念玩偶礼盒（团子/恐龙/天使） | `22` | 需新建 | 已验收 |
| `tile.m23.desolate_snowfield` | 地砖 | 无缝 90° 纯俯视冷月暮蓝荒芜雪原与风蚀雪纹地砖（无道路） | `23` | 需新建 | 已验收 |
| `prop.m23.snow_ridge_ledge` | 掩体 | 透明底 90° 纯俯视蜿蜒单层风蚀冰雪雪脊矮坎（`2` 款变体：`v1` 直脊 / `v2` 弧脊，规则 #13） | `23` | 需新建 | 已验收 |
| `prop.m23.frost_drift_bush` | 潜行暗区 | 透明底 90° 纯俯视覆雪枯白芦苇与冰霜风雪灌木潜行丛（`2` 款变体：`bushes[]`） | `23` | 需新建 | 已验收 |
| `prop.m23.rusted_scrap_cover` | 掩体 | 透明底 90° 纯俯视半埋积雪锈蚀铁板与废弃齿轮掩体（`v2` 增强积雪半埋羽化，2 款变体） | `23` | 需新建 | 已验收 |
| `container.m23.scrap_relic_pile` | 容器 | 透明底 90° 纯俯视覆雪人偶废铁遗物堆（0 禁幻之套/刃分散容器） | `23` | 需新建 | 已验收 |
| `container.m23.light_orb_cradle` | 容器 | 透明底 90° 纯俯视淡金微光「光玉」雪地石环龛（紧凑暖芯无外溢光晕） | `23` | 需新建 | 已验收 |
| `container.m23.chrono_snow_coffer` | 容器 | 透明底 90° 纯俯视休眠/激活双态时空冰晶封存匣（1 禁升级装容器，无外溢光晕） | `23` | 需新建 | 已验收 |
| `landmark.m23.scrap_airship_wreck` | 地标 | 透明底 90° 纯俯视精修半埋雪中的人偶废铁木骨小飞艇残骸（`v2` 加强帆布补丁/铜桨/断梁质感与积雪埋入） | `23` | 需新建 | 已验收 |
| `landmark.m23.shattered_clock_dial` | 地标 | 透明底 90° 纯俯视半埋积雪的无刻度残破石质时空表盘遗迹（`v2` 南缘柔雪掩埋，零文字数字） | `23` | 需新建 | 已验收 |
| `scenery.m23.snow_drift_blanket` | 地表装饰 | 透明底 90° 纯俯视柔边羽化风蚀积雪覆盖贴花（叠加压合残骸、遗物堆与表盘底缘，强化半埋雪地融合感） | `23` | 需新建 | 已验收 |
| `tile.m24.eternal_sky_mirror` | 地砖 | 无缝 90° 纯俯视灰蓝-暮青星云倒影镜面虚空地砖（配微视差云层与运行期慢速星辰层，周期约 `25s`） | `24` | 需新建 | 已验收 |
| `prop.m24.memory_shard_cover` | 掩体 | 透明底 90° 纯俯视漂浮洁白大理石记忆碎片与断柱帽掩体（`2` 款变体：`v1` 碎石板 / `v2` 断柱帽，支持纯视觉微浮） | `24` | 需新建 | 已验收 |
| `prop.m24.floating_doorframe_cover` | 掩体 | 透明底 90° 纯俯视严格平躺中空白色旧木窗框残件掩体（内框真透明） | `24` | 需新建 | 已验收 |
| `prop.m24.eternal_mist_veil` | 潜行暗区 | 透明底 90° 纯俯视银紫半透明梦境雾霭潜行云团（`bushes[]`，替代草丛） | `24` | 需新建 | 已验收 |
| `container.m24.mirror_shard_coffer` | 容器 | 透明底 90° 纯俯视浮石银白星光记忆残片匣（永恒套装分散容器） | `24` | 需新建 | 已验收 |
| `container.m24.floating_blade_pedestal` | 容器 | 透明底 90° 纯俯视淡青星纹悬空银刃光环座（永恒飞刃容器） | `24` | 需新建 | 已验收 |
| `container.m24.eternal_bucket_shrine` | 容器 | 透明底 90° 纯俯视星光倒影银白记忆铁桶座（正俯视圆口倒映星云） | `24` | 需新建 | 已验收 |
| `landmark.m24.eternal_memory_desk` | 地标 | 透明底 90° 纯俯视碎石浮岛上的孤单白色课桌与金色丝带地标 | `24` | 需新建 | 已验收 |
| `landmark.m24.eternal_gate_ring` | 地标 | 透明底 90° 纯俯视破损新月石门中空圆环遗迹（内嵌旋转星纹层） | `24` | 需新建 | 已验收 |
| `scenery.m24.star_rune_ring` | 动态装饰 | 透明底 90° 纯俯视中空冰青星轨符文环贴花（引擎 `sceneryLayer` 慢速自转） | `24` | 需新建 | 已验收 |
| `scenery.m24.center_ripple_decal` | 动态装饰 | 透明底 90° 纯俯视中空银金螺旋镜面涟漪与星花贴花（中央空镜） | `24` | 需新建 | 已验收 |
| `tile.m25.fairy_glade_meadow` | 地砖 | 无缝 90° 纯俯视暮色翡翠野花与萤火草坪地砖（无道路） | `25` | 需新建 | 已验收 |
| `floor.m25.cottage_oak_plank` | 室内地板 | 无缝 90° 纯俯视妖精小屋暖色旧橡木板地板 | `25` | 需新建 | 已验收 |
| `wall.m25.fairy_cottage_wall` | 墙体 | 透明底 90° 纯俯视木石混建妖精小屋无顶剖面墙体与门廊 | `25` | 需新建 | 已验收 |
| `prop.m25.fairy_fern_bush` | 潜行暗区 | 透明底 90° 纯俯视暗翡翠薰衣草蕨类林间潜行灌木丛（`2` 款变体：`v1b` 蕨丛 / `v2` 紫花灌丛） | `25` | 需新建 | 已验收 |
| `prop.m25.training_dummy_cover` | 掩体 | 透明底 90° 纯俯视十字底座练功木桩与低矮苔石掩体（`2` 款变体：`v1` 木桩 / `v2` 苔石矮墙） | `25` | 需新建 | 已验收 |
| `prop.m25.holo_emitter_pylon` | 掩体 | 透明底 90° 纯俯视青蓝微光金属全息投影发射柱 | `25` | 需新建 | 已验收 |
| `prop.m25.campfire_hearth` | 地表装饰 | 透明底 90° 纯俯视暖橙微光石圈林间营火堆 | `25` | 需新建 | 已验收 |
| `container.m25.fairy_candy_jar` | 容器 | 透明底 90° 纯俯视桌/树桩置放的发光粉蓝玻璃奇异甜食罐（`2` 款变体：`v1` 室外树桩 / `v2` 室内独立罐） | `25` | 需新建 | 已验收 |
| `container.m25.campfire_pack` | 容器 | 透明底 90° 纯俯视营火旁帆布红蓝强化药行囊包 | `25` | 需新建 | 已验收 |
| `container.m25.grand_elixir_chest` | 容器 | 透明底 90° 纯俯视石台中央精钢嵌金强化药大宝箱 | `25` | 需新建 | 已验收 |
| `container.m25.holo_training_pod` | 容器 | 透明底 90° 纯俯视休眠/激活双态室内全息补给舱（1 禁解锁，像素级锁边 `IoU=1.0000`） | `25` | 需新建 | 已验收 |
| `landmark.m25.holo_training_pad` | 地标 | 透明底 90° 纯俯视中央平嵌圆形青紫同心环全息训练盘 | `25` | 需新建 | 已验收 |
| `scenery.m25.fairy_canopy` | 树冠遮罩层 | 透明底 90° 纯俯视 3 种林地树冠层（规则 #17 `canopyLayer`：`v1` 纯翠绿橡木 / `v2` 蓝松 / `v3` 紫花仙林，交错跨缝布置，玩家入林时半透） | `25` | 需新建 | 已验收 |
| `scenery.m25.tree_trunk_core` | 地表底座 | 透明底 90° 纯俯视紧凑苔藓树根核（规则 #17 L1 层，与树冠物理拆离） | `25` | 需新建 | 已验收 |
| `scenery.m25.wildflower_cluster` | 地表装饰 | 透明底 90° 纯俯视可通行野花与粉紫蘑菇簇贴花 | `25` | 需新建 | 已验收 |
| `scenery.m25.moss_rock_cluster` | 地表装饰 | 透明底 90° 纯俯视苔藓鹅卵石与碎砾小簇装饰 | `25` | 需新建 | 已验收 |
| `scenery.m25.cabin_props_cluster` | 地表装饰 | 透明底 90° 纯俯视正俯视木箱、铁箍橡木桶与盘绳杂物组（小屋贴墙陈设） | `25` | 需新建 | 已验收 |
| `scenery.m25.firewood_stack` | 地表装饰 | 透明底 90° 纯俯视绳束劈柴堆装饰（小屋墙外与营火旁） | `25` | 需新建 | 已验收 |
| `scenery.m25.stepping_stones` | 地表装饰 | 透明底 90° 纯俯视稀疏苔边青灰踏步石（串联四屋门廊与中央训练盘） | `25` | 需新建 | 已验收 |
| `tile.m26.ochre_wasteland_dust` | 地砖 | 无缝 90° 纯俯视深焦褐炭灰龟裂荒原焦土与风蚀暗尘地砖（对齐概念图 `RGB≈72,49,44`，无发光噪点） | `26` | 需新建 | 已验收 |
| `prop.m26.canyon_mesa_ledge` | 掩体 | 透明底 90° 纯俯视单层风蚀焦褐峡谷岩坎与可通行碎石坡道（`2` 款变体：`v1` 直脊 / `v2` 弧脊，规则 #13） | `26` | 需新建 | 已验收 |
| `prop.m26.withered_dead_tree` | 掩体 | 透明底 90° 纯俯视焦枯扭曲无叶荒原枯树与枯木树桩（`3` 款变体：`v1` 中型 / `v2` 树桩 / `v3` 大型巨枯树） | `26` | 需新建 | 已验收 |
| `prop.m26.rusted_keyblade_thicket` | 掩体 | 透明底 90° 纯俯视密集斜插锈蚀残断巨型键刃低掩体丛 | `26` | 需新建 | 已验收 |
| `prop.m26.blood_ash_whirl_bush` | 潜行暗区 | 透明底 90° 纯俯视暗赤尘雾旋风与阴影潜行带（替代草丛） | `26` | 需新建 | 已验收 |
| `prop.m26.ruined_monolith_pillar` | 掩体 | 透明底 90° 纯俯视风化焦黑裂纹古战场玄武岩断碑柱 | `26` | 需新建 | 已验收 |
| `container.m26.keyblade_mound` | 容器 | 透明底 90° 纯俯视荒野古剑冢（龟裂石土冢辐射插 4 把不同造型键刃，≤5 把无重复） | `26` | 需新建 | 已验收 |
| `container.m26.flame_keyblade_mound` | 容器 | 透明底 90° 纯俯视炎息剑冢（炽橙余烬裂纹紧凑核心，4 把不同键刃含白金翼刃 Oathkeeper） | `26` | 需新建 | 已验收 |
| `container.m26.frost_keyblade_mound` | 容器 | 透明底 90° 纯俯视寒霜剑冢（苍蓝冰晶紧凑核心，4 把不同键刃含暗紫蝙翼刃 Oblivion） | `26` | 需新建 | 已验收 |
| `container.m26.apex_sealed_mound` | 容器 | 透明底 90° 纯俯视休眠/激活双态一禁冰火圣剑冢（5 把不同键刃，像素级锁边 `IoU=1.0000`） | `26` | 需新建 | 已验收 |
| `landmark.m26.ancient_clash_crater` | 地标 | 透明底 90° 纯俯视中央浅凹古战陨坑与暗红残裂剑痕环 | `26` | 需新建 | 已验收 |
| `scenery.m26.ancient_bones` | 地表装饰 | 透明底 90° 纯俯视半埋焦灰风化古战场骸骨残骸装饰（肋骨/头骨/股骨/碎石） | `26` | 需新建 | 已验收 |
| `tile.m27.ruined_mall_terrazzo` | 地砖 | 无缝 90° 纯俯视停电废弃百货潮湿裂纹灰白水磨石地砖（`6×6` 砖缝精裁，对齐概念图 `RGB≈69,71,77`） | `27` | 需新建 | 已验收 |
| `floor.m27.planetarium_carpet` | 室内地板 | 无缝 90° 纯俯视花菱天象馆深靛蓝星尘纹理旧地毯地板 | `27` | 需新建 | 已验收 |
| `wall.m27.ruined_mall_wall` | 墙体 | 透明底 90° 纯俯视停电废弃商厦无顶剖面水泥隔墙与碎裂橱窗框 | `27` | 需新建 | 已验收 |
| `prop.m27.tattered_drape_curtain` | 潜行暗区 | 透明底 90° 纯俯视破损天象馆深蓝丝绒幕布与试衣间暗帘（替代草丛，规则 #9） | `27` | 需新建 | 已验收 |
| `prop.m27.shattered_display_counter` | 掩体 | 透明底 90° 纯俯视倾倒碎裂玻璃百货展示柜低掩体 | `27` | 需新建 | 已验收 |
| `prop.m27.theater_seat_row` | 掩体 | 透明底 90° 纯俯视弧形废弃天象馆旧绒布座椅排低掩体 | `27` | 需新建 | 已验收 |
| `prop.m27.collapsed_escalator` | 掩体 | 透明底 90° 纯俯视停运锈蚀坍塌商场自动扶梯残骸 | `27` | 需新建 | 已验收 |
| `prop.m27.concrete_pillar_cover` | 掩体 | 透明底 90° 纯俯视商场中庭方形混凝土承重柱掩体（包钢防撞角） | `27` | 需新建 | 已验收 |
| `prop.m27.ruined_planter_rubble` | 掩体 | 透明底 90° 纯俯视坍塌天花板碎块与锈蚀通风管道低掩体（零绿植） | `27` | 需新建 | 已验收 |
| `container.m27.bouquet_display_stand` | 容器 | 透明底 90° 纯俯视废墟展示托座（置放废线彩玻扎成「垃圾花束」，每禁 `st99` 补货） | `27` | 需新建 | 已验收 |
| `container.m27.mall_salvage_shelf` | 容器 | 透明底 90° 纯俯视断电商铺倾斜杂货货架与收银柜台（电池/打火机） | `27` | 需新建 | 已验收 |
| `container.m27.war_salvage_locker` | 容器 | 透明底 90° 纯俯视东南维修隔间锈蚀重型工业铁柜（`TN` 地雷） | `27` | 需新建 | 已验收 |
| `landmark.m27.jena_projector` | 地标 | 透明底 90° 纯俯视花菱天象馆双球哑铃状光学投影仪「耶拿小姐」与微光星环 | `27` | 需新建 | 已验收 |
| `landmark.m27.powered_vending_bank` | 地标 | 透明底 90° 纯俯视黑暗角落泛暖青微光的复古自动售货机群（`shop` 商店地标） | `27` | 需新建 | 已验收 |
| `scenery.m27.broken_glass_debris` | 地表装饰 | 透明底 90° 纯俯视碎玻璃渣与剥落灰泥碎片贴花（可通行走廊细节） | `27` | 需新建 | 已验收 |
| `scenery.m27.shallow_puddle_decal` | 地表装饰 | 透明底 90° 纯俯视漏雨浅水洼反光贴花（可通行） | `27` | 需新建 | 已验收 |
| `scenery.m27.fallen_signage_decal` | 地表装饰 | 透明底 90° 纯俯视压扁潮湿纸箱、盘绕黑电缆与无字传单杂物贴花 | `27` | 需新建 | 已验收 |
| `tile.m28.fargo_ruined_floor` | 地砖 | 无缝 90° 纯俯视暗钢蓝环氧废墟实验室地坪地砖（无发光噪点） | `28` | 需新建 | 已验收 |
| `wall.m28.fargo_striped_bulkhead` | 墙体 | 透明底 90° 纯俯视加厚蓝靛横纹装甲实验室无顶剖面舱壁墙体（`v2` 双倍厚重感） | `28` | 需新建 | 已验收 |
| `prop.m28.fallen_slab_cover` | 掩体 | 透明底 90° 纯俯视倒塌灰白混凝土天花碎板与扭曲铁格栅低掩体 | `28` | 需新建 | 已验收 |
| `prop.m28.cracked_data_pillar` | 掩体 | 透明底 90° 纯俯视龟裂发光幽蓝电路玻璃数据圆柱 | `28` | 需新建 | 已验收 |
| `prop.m28.fargo_containment_curtain` | 潜行暗区 | 透明底 90° 纯俯视破损半垂暗蓝防尘隔离塑帘与垂落线缆（替代草丛，规则 #9） | `28` | 需新建 | 已验收 |
| `container.m28.mine_ordnance_crate` | 容器 | 透明底 90° 纯俯视走廊黄黑警示条纹地雷木箱（每禁 `st99` 补货） | `28` | 需新建 | 已验收 |
| `container.m28.blast_mine_locker` | 容器 | 透明底 90° 纯俯视南北防爆隔间重型钢制防爆锁柜（阔剑/中子雷） | `28` | 需新建 | 已验收 |
| `container.m28.scrap_tool_rack` | 容器 | 透明底 90° 纯俯视废墟金属工程工具架（铁链/铁棒/钉棍棒/电焊刀） | `28` | 需新建 | 已验收 |
| `container.m28.shock_restraint_locker` | 容器 | 透明底 90° 纯俯视黄黑高压电击器材柜（电击器/电击鞭） | `28` | 需新建 | 已验收 |
| `container.m28.dud_bomb_bin` | 容器 | 透明底 90° 纯俯视密封彩色顶盖报废哑弹处理圆桶（7 种哑弹） | `28` | 需新建 | 已验收 |
| `container.m28.detonator_case` | 容器 | 透明底 90° 纯俯视战术灰黑防震引爆器手提箱（定时/遥控炸弹） | `28` | 需新建 | 已验收 |
| `container.m28.psi_ordnance_vault` | 容器 | 透明底 90° 纯俯视休眠/激活双态紫色异常兵器加密收容舱（1~2 禁解锁，像素级锁边 `IoU=1.0000`） | `28` | 需新建 | 已验收 |
| `landmark.m28.fargo_safebox_vault` | 地标 | 透明底 90° 纯俯视中央北缘弧形弹痕接待台与发青金微光「FARGO 神奇安全箱」 | `28` | 需新建 | 已验收 |
| `scenery.m28.corner_bulkhead_bastion` | 墙体装饰 | 透明底 90° 纯俯视厚重倒角蓝靛装甲舱壁转角墩帽 | `28` | 需新建 | 已验收 |
| `scenery.m28.floor_grate_conduit` | 地表装饰 | 透明底 90° 纯俯视嵌入式工业钢格栅排水口与双股粗黑电缆槽 | `28` | 需新建 | 已验收 |
| `scenery.m28.lab_console_bank` | 地表装饰 | 透明底 90° 纯俯视装甲研究监控控制台桌（贴墙陈设，紧凑状态灯） | `28` | 需新建 | 已验收 |
| `tile.m29.kazamatsuri_moss_floor` | 地砖 | 无缝 90° 纯俯视暮雾翡翠苔原落叶地砖（100% 无树/无水/无路径） | `29` | 需新建 | 已验收 |
| `tile.m29.forest_brook_water` | 地砖 | 无缝 90° 纯俯视半透翠青林间浅溪与鹅卵石河床水砖（规则 #8 动态滚动） | `29` | 需新建 | 已验收 |
| `floor.m29.greenhouse_timber` | 室内地板 | 无缝 90° 纯俯视林中植物温室旧木板地板（`15` 板缝精裁） | `29` | 需新建 | 已验收 |
| `wall.m29.greenhouse_frame_wall` | 墙体 | 透明底 90° 纯俯视藤蔓攀附的加厚木框石基植物温室无顶剖面墙体 | `29` | 需新建 | 已验收 |
| `prop.m29.ancient_canopy_fern` | 潜行暗区 | 透明底 90° 纯俯视 3 种林下潜行灌木（`bushes[]`：`v1` 深翠蕨丛 / `v2` 阔叶玉簪 / `v3` 野莓荆棘丛） | `29` | 需新建 | 已验收 |
| `prop.m29.gaia_moss_monolith` | 掩体 | 透明底 90° 纯俯视缠绕青藤的古石拱门/断碑与林间巨岩掩体 | `29` | 需新建 | 已验收 |
| `container.m29.spring_water_basin` | 容器 | 透明底 90° 纯俯视溪岸竹筒引泉石钵（天然水/水，严格岸边零入水） | `29` | 需新建 | 已验收 |
| `container.m29.wild_fruit_bush_basket` | 容器 | 透明底 90° 纯俯视林间野果姜丛编织采摘篮（`2` 款变体：`v1` 苹果生姜 / `v2` 香蕉西瓜） | `29` | 需新建 | 已验收 |
| `container.m29.hollow_log_nest` | 容器 | 透明底 90° 纯俯视苔藓空心枯木洞（雪貂/花天牛/走失猫咪） | `29` | 需新建 | 已验收 |
| `container.m29.wheelchair_wreck_spot` | 容器 | 透明底 90° 纯俯视覆苔林间遗弃轮椅点位（无限耐久轮椅 `DF`） | `29` | 需新建 | 已验收 |
| `container.m29.spellcard_moss_shrine` | 容器 | 透明底 90° 纯俯视泛淡青灵光的古林符石龛（每禁空白符卡） | `29` | 需新建 | 已验收 |
| `container.m29.hunter_snare_pack` | 容器 | 透明底 90° 纯俯视林道帆布陷阱行囊（绳索/圣石之种 `TN`） | `29` | 需新建 | 已验收 |
| `landmark.m29.kazamatsuri_stone_ring` | 地标 | 透明底 90° 纯俯视中央平嵌中空青苔石环空地 | `29` | 需新建 | 已验收 |
| `scenery.m29.forest_canopy` | 树冠遮罩层 | 透明底 90° 纯俯视 4 种差异化林地树冠（规则 #17：`v1` 山毛榉 / `v2` 冷杉 / `v3` 橄榄琥珀枫 / `v4` 溪边垂柳，避开边缘防撞缝） | `29` | 需新建 | 已验收 |
| `scenery.m29.tree_trunk_core` | 地表底座 | 透明底 90° 纯俯视紧凑苔藓树根核（规则 #17 L1 层，与树冠物理拆离） | `29` | 需新建 | 已验收 |
| `scenery.m29.forest_understory_patch` | 地表装饰 | 透明底 90° 纯俯视林下三叶草/蘑菇/落叶稀疏贴花（可通行） | `29` | 需新建 | 已验收 |
| `scenery.m29.greenhouse_planter_bed` | 地表装饰 | 透明底 90° 纯俯视温室高架木质花圃床（蕨类/香草/陶盆） | `29` | 需新建 | 已验收 |
| `tile.m30.hangar_steel_grating` | 地砖 | 无缝 90° 纯俯视暗钢冲孔格栅机库金属甲板地砖 | `30` | 需新建 | 已验收 |
| `floor.m30.launch_deck_apron` | 室内地板 | 无缝 90° 纯俯视橄榄灰黄黑警示边起降坪与三色整备区地板（无字母 `"H"`） | `30` | 需新建 | 已验收 |
| `tile.m30.outer_hull_plate` | 地砖 | 无缝 90° 纯俯视暗炭灰实心重装甲外甲板地砖（四角不可通行死区与外廊区分） | `30` | 需新建 | 已验收 |
| `floor.m30.bay_decks` | 室内地板 | 5 款做旧军事钢板整备区地坪贴花（琥珀近战/灰青射投/暗梅紫爆灵/海军蓝装甲/铁锈油料隔离槽，零霓虹色块） | `30` | 需新建 | 已验收 |
| `wall.m30.hangar_fan_bulkhead` | 墙体 | 透明底 90° 纯俯视加厚瓦楞集装箱式钢制机库装甲隔墙（`wt=28px` 无顶剖面） | `30` | 需新建 | 已验收 |
| `scenery.m30.exhaust_fan_bastion` | 墙体装饰 | 透明底 90° 纯俯视四角重型 8 叶涡轮散热风机墩帽 | `30` | 需新建 | 已验收 |
| `prop.m30.hangar_strip_curtain` | 潜行暗区 | 透明底 90° 纯俯视半透暗青工业防尘软门帘与维护遮尘布（替代草丛，规则 #9） | `30` | 需新建 | 已验收 |
| `prop.m30.deck_beacon_barrier` | 掩体 | 透明底 90° 纯俯视翠绿穹顶甲板指示灯墩与低矮防撞钢栏低掩体 | `30` | 需新建 | 已验收 |
| `prop.m30.hangar_tactical_cover` | 掩体 | 透明底 90° 纯俯视格纳库战术掩体组（`ammo_pallet_cover` 捆扎弹药托盘 + `blast_shield_wall` 喷流偏转防爆挡板） | `30` | 需新建 | 已验收 |
| `container.m30.proto_weapon_rack` | 容器 | 透明底 90° 纯俯视模块化原型兵器整备舱顶盖（分近战/射投/爆灵三色区） | `30` | 需新建 | 已验收 |
| `container.m30.proto_armor_locker` | 容器 | 透明底 90° 纯俯视蓝白灯带实验装甲整备舱（头/体/臂/足成套防重） | `30` | 需新建 | 已验收 |
| `container.m30.proto_accessory_case` | 容器 | 透明底 90° 纯俯视精密电子实验饰品检定手提匣 | `30` | 需新建 | 已验收 |
| `container.m30.hangar_parts_crate` | 容器 | 透明底 90° 纯俯视灰黄工业工程部件维修箱（机械设备/高压线圈/非法枪械部件） | `30` | 需新建 | 已验收 |
| `container.m30.fuel_drum_rack` | 容器 | 透明底 90° 纯俯视橙红航空油料桶架（物理隔离 `PS2` 汽油） | `30` | 需新建 | 已验收 |
| `container.m30.water_dispenser_unit` | 容器 | 透明底 90° 纯俯视青白纯水补给饮水机（蒸馏水/杯装水） | `30` | 需新建 | 已验收 |
| `container.m30.crew_ration_fridge` | 容器 | 透明底 90° 纯俯视钢制乘员野战餐配冷柜（无铭补给B/水果） | `30` | 需新建 | 已验收 |
| `landmark.m30.angel_mainframe_core` | 地标 | 透明底 90° 纯俯视北侧运转青绿微光格纳库超级计算机主控阵列 | `30` | 需新建 | 已验收 |
| `tile.m31.institute_lawn_paving` | 地砖 | 无缝 90° 纯俯视暮色修剪绿草坪地砖（无树/无路径） | `31` | 需新建 | 已验收 |
| `tile.m31.courtyard_stone_paving` | 地砖 | 无缝 90° 纯俯视日式研究所花岗岩石板庭院地砖（`4×4` 砖缝精裁） | `31` | 需新建 | 已验收 |
| `floor.m31.acoustic_studio_floor` | 室内地板 | 无缝 90° 纯俯视研究所浅色桦木吸音工作室地板（`17` 板缝精裁） | `31` | 需新建 | 已验收 |
| `wall.m31.wadamachi_white_wall` | 墙体 | 透明底 90° 对称厚重白石肩+暗酒红瓦檐无顶剖面墙体（v2 升级：外墙加厚至 `wt=34px`、内隔墙 `22px`，配套 `wall_m31_corner_pilaster.png` `40px` 重型角/门柱） | `31` | 需新建 | 已验收 |
| `prop.m31.trimmed_lab_hedge` | 潜行暗区 | 透明底 90° 纯俯视庭院室外修剪灌木篱（室外 `bushes[]`，`2` 款：`v1` 条形黄杨 / `v2` 圆形杜鹃） | `31` | 需新建 | 已验收 |
| `prop.m31.acoustic_baffle_curtain` | 潜行暗区 | 透明底 90° 纯俯视顶视拉丝钢轨+波浪褶皱深炭蓝绒面隔音帘（v3 修正为纯顶视细轨条，室内 `bushes[]`，规则 #9） | `31` | 需新建 | 已验收 |
| `prop.m31.practice_taiko_cover` | 掩体 | 透明底 90° 纯俯视架立式练习小太鼓低掩体（正俯视鼓面无文字/无表情） | `31` | 需新建 | 已验收 |
| `container.m31.normal_bachi_rack` | 容器 | 透明底 90° 纯俯视 0 禁原木鼓棒陈列架（普通太鼓棍棒） | `31` | 需新建 | 已验收 |
| `container.m31.kuroto_bachi_cabinet` | 容器 | 透明底 90° 纯俯视休眠/激活双态 1 禁青蓝光声学鼓棒柜（玄人太鼓棍棒，像素级锁边 `IoU=1.0000`） | `31` | 需新建 | 已验收 |
| `container.m31.master_bachi_case` | 容器 | 透明底 90° 纯俯视休眠/激活双态 2 禁朱红金漆达人秘匣（765 攻达人棍棒，像素级锁边 `IoU=1.0000`） | `31` | 需新建 | 已验收 |
| `landmark.m31.taiko_mosaic_plaza` | 地标 | 透明底 90° 纯俯视中央庭院平嵌朱红与青蓝同心圆鼓面马赛克广场 | `31` | 需新建 | 已验收 |
| `landmark.m31.master_taiko_stage` | 地标 | 透明底 90° 纯俯视北楼测音厅桧木镶铜主台与大型牛皮祭典朱木太鼓展示座（v2 高质感重制，配套东南敞顶鼓亭 `landmark_m31_drum_pavilion_deck.png` 替换手绘矩形） | `31` | 需新建 | 已验收 |
| `landmark.m31.backyard_time_rift` | 地标 | 透明底 90° 纯俯视西南后院泛紫金微光的时空裂隙环与石灯座 | `31` | 需新建 | 已验收 |
| `tile.m32.scp_sterile_corridor` | 地砖 | 无缝 90° 纯俯视冷灰白无菌走廊瓷板（配套 `prop_m32_drain_grate_strip.png` 连续暗色钢格栅排水槽） | `32` | 需新建 | 已验收 |
| `floor.m32.containment_cell_floor` | 室内地板 | 无缝 90° 纯俯视四座巨型收容舱区分 AI 地坪（`m32_cell_nw_acid_tile.png` + `ne_concrete` / `sw_slate` / `se_white` + `control_room_tile` 共 5 张配套） | `32` | 需新建 | 已验收 |
| `wall.m32.scp_containment_wall` | 墙体 | 透明底 90° 对称厚重白钢暗青防爆收容隔墙（`wt=26px`，配套 `wall_m32_corner_bastion.png` 重型钢角柱） | `32` | 需新建 | 已验收 |
| `prop.m32.scp_blast_door` | 机关/隐蔽件 | 透明底 90° 纯俯视闭合/开启双态重型电子防爆滑动门（`closed`/`open` 2 PNG，红光锁条，规则 #15） | `32` | 需新建 | 已验收 |
| `prop.m32.bio_decon_curtain` | 潜行暗区 | 透明底 90° 顶视拉丝钢轨+暗青半透波浪生化消杀气闸软帘（替代草丛，规则 #9） | `32` | 需新建 | 已验收 |
| `prop.m32.breach_alarm_podium` | 掩体 | 透明底 90° 纯俯视门外刷卡终端与红光警报灯柱（配套 `prop_m32_cover_pillar.png` 舱内防爆掩体柱、`acid_grate_pit` / `hazard_ring_decal` / `stone_coffin_dais`） | `32` | 需新建 | 已验收 |
| `prop.m32.floating_cloud_hidden` | 机关/隐蔽件 | 透明底 90° 纯俯视零特效零发光低对比哑光灰蓝 `浮☆云` 地面贴图（规则 #11，随机锁 T88 SCP 脚底） | `32` | 需新建 | 已验收 |
| `container.m32.scp294_dispenser_bar` | 容器 | 透明底 90° 纯俯视舱内不锈钢纸杯饮料盲盒配给车（`SCP-294的饮料` ×45，全放舱内） | `32` | 需新建 | 已验收 |
| `container.m32.scp_cell_vault_locker` | 容器 | 透明底 90° 纯俯视舱内青光复合异常封装锁柜（`SCP-294/006/500`，全放舱内） | `32` | 需新建 | 已验收 |
| `landmark.m32.breach_master_button` | 地标 | 透明底 90° 纯俯视中央主控室曲线控制台与醒目「紧急收容全开大红按钮」 | `32` | 需新建 | 已验收 |
| `landmark.m32.scp294_main_machine` | 地标 | 透明底 90° 纯俯视主控室复古银灰咖啡贩卖机主机（零文字，西南斜壁腾空通道） | `32` | 需新建 | 已验收 |
| `tile.m33.white_daisy_sea` | 地砖 | 无缝 90° 纯俯视冷银月光暗靛草底连续白色雏菊花海地砖（四角微泛翡翠欧若拉雾） | `33` | 需新建 | 已验收 |
| `landmark.m33.theory_of_life_scroll` | 地标 | 透明底 90° 纯俯视深宝蓝半透明电路树『绘卷』（45° 青白分支光纹、圆形节点、木杆、红丝带） | `33` | 需新建 | 已验收 |
| `landmark.m33.kagari_phantom` | 地标 | 透明底 90° 纯俯视小比例半透明白发黑裙红丝带虚影（独立拆分，支持三态显隐飘散） | `33` | 需新建 | 已验收 |
| `prop.m33.tall_daisy_patch` | 潜行暗区 | 透明底 90° 纯俯视月下略高暗靛野花高草潜行暗洼（`bushes[]`） | `33` | 需新建 | 已验收 |
| `container.m33.daisy_clump_white` | 容器 | 透明底 90° 纯俯视露水盛放亮白可摘取雏菊花簇 | `33` | 需新建 | 已验收 |
| `container.m33.daisy_clump_black` | 容器 | 透明底 90° 纯俯视曜石暗蓝花瓣金芯可摘取黑色雏菊花簇 | `33` | 需新建 | 已验收 |
| `container.m33.daisy_clump_yellow` | 容器 | 透明底 90° 纯俯视暖金黄花瓣可摘取黄色雏菊花簇 | `33` | 需新建 | 已验收 |
| `container.m33.daisy_clump_pink` | 容器 | 透明底 90° 纯俯视柔粉玫瑰色花瓣可摘取粉红雏菊花簇 | `33` | 需新建 | 已验收 |
| `container.m33.battle_wreck_large` | 容器 | 透明底 90° 纯俯视大型白雏菊半掩碎石钢筋战场遗骸堆（含折弯路灯/太刀变体） | `33` | 需新建 | 已验收 |
| `container.m33.battle_wreck_small` | 容器 | 透明底 90° 纯俯视小型苔石卵石与碎金属遗骸堆 | `33` | 需新建 | 已验收 |
| `container.m33.occult_satchel_relic` | 容器 | 透明底 90° 纯俯视遗留旧帆布社团提包（风祭校服/寂寞套） | `33` | 需新建 | 已验收 |
| `container.m33.aurora_wreck_pod` | 容器 | 透明底 90° 纯俯视休眠/激活双态青色欧若拉晶簇残骸（`dormant`/`active` 2 PNG，`IoU=1.0000`，1 禁 6 系进阶兵器） | `33` | 需新建 | 已验收 |
| `container.m33.druidic_trap_wreck` | 容器 | 透明底 90° 纯俯视花海半埋风化木质陷阱箱（`TN` 对魔物陷阱群） | `33` | 需新建 | 已验收 |
| `container.m33.coffee_thermos_spot` | 容器 | 透明底 90° 纯俯视矮石台银色保温瓶与棕色罐装咖啡守望点（`HB/PB` 节操） | `33` | 需新建 | 已验收 |
| `container.m33.aurora_ribbon_relic` | 容器 | 透明底 90° 纯俯视黑曜石红丝带缠绕欧若拉光球共鸣墩（1/2 禁篝酱加农炮） | `33` | 需新建 | 已验收 |
| `tile.m34.valhalla_marble_plaza` | 地砖 | 无缝 90° 纯俯视英灵殿平滑冷银石板与浅白大理石广场地砖 | `34` | 需新建 | 已验收 |
| `prop.m34.glory_avenue_inlay` | 地表装饰 | 透明底 90° 纯俯视四向暖金冰青北欧结纹荣光大道平嵌地纹（零碰撞） | `34` | 需新建 | 已验收 |
| `landmark.m34.valhalla_central_shrine` | 地标 | 透明底 90° 纯俯视中央平滑金边圆盘圣坛与紧凑蓝金星焰神龛 | `34` | 需新建 | 已验收 |
| `prop.m34.valhalla_pillar` | 掩体 | 透明底 90° 纯俯视独立镀金凹槽大理石巨柱（挡弹挡视线） | `34` | 需新建 | 已验收 |
| `prop.m34.glory_brazier_cover` | 掩体 | 透明底 90° 纯俯视低矮雕石镀金长明圣火盆座（可跨射低掩体） | `34` | 需新建 | 已验收 |
| `prop.m34.astral_veil_shroud` | 潜行暗区 | 透明底 90° 纯俯视压平半透明金青星辉光幕潜行帷幕（替代绿草，规则 #9） | `34` | 需新建 | 已验收 |
| `prop.m34.fallen_hero_emblem` | 地表装饰 | 透明底 90° 纯俯视平嵌金属盾牌与月桂冠纪念地徽（零碰撞纯装饰） | `34` | 需新建 | 已验收 |

---

## 六、全量资产汇总、多态清单与施工路线

### 6.1 35 套表分支与 410 项原子素材分类总览

| 规范类别 | 资产数 | 输出格式与透视规范 | 推荐生产批次 |
|---|---:|---|---|
| **地砖** | 45 | 不透明无缝拼砖 · 90° 纯俯视（含水体地砖） | 第 1 批（地表基底） |
| **室内地板** | 33 | 不透明无缝拼砖 · 90° 纯俯视（兼未来地块级室内足迹） | 第 1 批（地表基底） |
| **墙体** | 28 | 透明底无顶剖面墙段 · 90° 纯俯视 | 第 2 批（结构与战术掩体） |
| **掩体** | 44 | 透明底单件（石柱/矮崖/残骸/火盆等）· 90° 纯俯视 | 第 2 批（结构与战术掩体） |
| **潜行暗区** | 35 | 透明底单件（室外灌木 / 室内幕布 / 星光帷幕）· 90° 纯俯视 | 第 2 批（结构与战术掩体） |
| **地表装饰** | 5 | 透明底平铺零碰撞（地纹/浮桥/营火/地徽）· 90° 纯俯视 | 第 2 批（结构与战术掩体） |
| **地标** | 50 | 透明底焦点建筑/机关锚点 · 90° 纯俯视 | 第 3 批（地标与交互件） |
| **机关/隐蔽件** | 11 | 透明底单件（防线节点/电子门禁/伪装露角掉落）· 90° 纯俯视 | 第 3 批（地标与交互件） |
| **容器** | 159 | 透明底单件（含花簇/遗骸堆/书架/冰柜/剑冢/圣棺等）· 90° 纯俯视 | 第 4 批（容器与双态对） |
| **合计** | **410** | **全部统一为 90° 正交纯俯视图（规则 #16）** | **预计 ~438 张独立 PNG** |

> **说明**：`410` 项唯一 `asset key` 中含 26 项双态/多态组件（25 项 × 2 态 + 1 项 `kagari_phantom` 3 态），加上 `prop.m07.hidden_bust_corner` 等多露角变体预留，预计共约 **438 张 PNG**。利用 `gpt-image-2.6-sunburst` 单价低廉优势，每项资产如遇透视偏移、底边残留或无缝接缝瑕疵，均按规则 #16 主动抽卡 **2~3 版** 择优入库。

### 6.2 双态 / 多态素材专项汇总（26 项）

- **封锁 / 激活（2 态，1 项）**：`container.m00.armory_locker`（`00`）
- **休眠 / 激活（2 态，23 项）**：`container.m01.dormant_pod`（`01`）、`container.m02.trophy_vault`（`02`）、`container.m03.weather_kiosk`（`03`）、`container.m04.orbital_pod`（`04`）、`container.m08.wing_reliquary`（`08`）、`container.m09.blood_coffin`（`09`）、`container.m10.optics_pod`（`10`）、`container.m11.distortion_vault`（`11`）、`container.m12.furniture_cache`（`12`）、`container.m13.cosmic_vault`（`13`）、`container.m15.faith_reliquary`（`15`）、`container.m16.viridian_trainer_vault`（`16`）、`container.m17.academy_tech_vault`（`17`）、`container.m18.furniture_showroom`（`18`）、`container.m21.underground_hatch_vault`（`21`）、`container.m21.valkyrie_drop_pod`（`21`）、`container.m23.chrono_snow_coffer`（`23`）、`container.m25.holo_training_pod`（`25`）、`container.m26.apex_sealed_mound`（`26`）、`container.m28.psi_ordnance_vault`（`28`）、`container.m31.kuroto_bachi_cabinet`（`31`）、`container.m31.master_bachi_case`（`31`）、`container.m33.aurora_wreck_pod`（`33`）
- **闭合 / 开启（2 态，2 项）**：`prop.m05.blast_door`（`05`，全通道电子防爆门）、`prop.m32.scp_blast_door`（`32`，规则 #15 电子防爆门禁）
- **显隐飘散（3 态，1 项）**：`landmark.m33.kagari_phantom`（`33`，破灭之诗使用前居中互动 / 召唤 `■` 后消散 / `■` 战败后熄灭）
- **多露角伪装变体预留（2 项）**：`prop.m07.hidden_bust_corner`（`07`，半埋砖缝 2~3 变体）、`prop.m32.floating_cloud_hidden`（`32`，锁随机 SCP 脚底零特效露角）

### 6.3 全局机制跨图索引与实装回溯备忘

- **规则 #8 可涉水地形（`TerrainZone` / `baseTerrain`）**：`04`（索拉利斯海）、`08`（御手洗锦鲤池）、`10`（液态甲烷浅河）、`12`（夏之镇海湾）、`29`（风祭森林西侧浅溪）；另 **`07`（清水池）环形深水池改为不可涉水阻挡地形**（封闭石沿护边 + 无下水台阶，阻挡步行不挡弹道/视线）
- **规则 #9 室内 / 圣域非绿植潜行暗区（`bushes[]`）**：`05, 11, 19, 27, 28, 30, 31, 32, 34`（幕布 / 隔帘 / 吸音屏 / 消杀软帘 / 星光帷幕）
- **规则 #11 伪装地面掉落（`ground_hidden`）**：`07`（半身像露角分散）、`32`（`浮☆云` 锚定随机 `T88` SCP 初始脚底）
- **规则 #13 单层浅阶伪高低差（`cover` 矮崖 + 斜坡）**：`10, 12, 13, 14, 15, 20` 等
- **规则 #14 环面实装对边修正备忘**：`10` 液态甲烷河 N↔S 对齐、`29` 西侧浅溪 N↔S 对齐、`30` 北墙主机留 3m 通道、`31` 北墙补门对齐南院
- **规则 #15 可交互门禁（`DoorDevice`，`#26` 排期）**：`32`（4 座收容舱防爆门 + 中控室大红按钮一键全开联控）及各室内建筑地图手动 `[E]` 门
- **渲染三期地图事件特效预留**：`21` 圣G 直升机盘旋扫射轰炸、`26` 键刃墓场鬼影闪烁与短时视线模糊、`33` 雏菊之丘篝的虚影三态互动与高 RP 丝带警告演出

### 6.4 审阅后推进路线

1. **文档与清单审阅**：审阅本清单 §二~§六（尤其核查各图容器拆分、`34` 天气参数 `isIndoor: true / wx: 0.22` 及双态清单）。
2. **分批纯俯视生图与多轮质检**：按 6.1 的 4 个批次，统一以 **90° 正交纯俯视图提示词** 调用 `gpt-image-2.6-sunburst`（概念图仅作后期摆放参考），低成本多过 2~3 版择优入库 `client/public/assets/`。
3. **工程落地衔接**：`#41`（LootPrefab L4 精细化容器投放）→ `#35`（MapPrefab MP3 全量 35 张 `b0` 空间模板重排）→ `#26`（`DoorDevice` 门禁与互动地标）。
4. **DLC 与收尾阶段**：独立设计并实装 7 张 `b1` 里分支（`川陀 / 空无一人的高校 / 荒废的河岸街 / 红魔馆 / 澄空学园 / 雪町 / Level 0`）、表里分支 100% 隔离轮换开关及 `T92 种火` DLC。

---

## 七、固定生图模式、参考图锚定与验收规范

> **目标**：固化全量 410 项原子素材的生图参数、参考图路由、纯俯视提示词母版与分层验收门禁，确保每一张独立贴图既严格延续统一手绘墨线暗调画风，又能直接对齐对应地图的已过审场景参考图。

### 7.1 固定生图管线与参数矩阵

- **统一 CLI 工具**：`C:\Users\david\.kedaya\gen_image.mjs`（密钥仅读取本机 `C:\Users\david\.kedaya\config.json` 或环境变量 `KEDAYA_API_KEY`，严禁写入仓库、文档、提示词或日志）。
- **固定默认模型**：`gpt-image-2.6-sunburst`（快速试稿可选 `gpt-image-2.6-flare`，正式入库统一用 `sunburst` + `quality: high`）。
- **现有 CLI 能力边界**：当前 `gen_image.mjs` 调用 `/images/edits` 仅支持**单张 `--image <refPath>`**，暂不支持同时传多张参考图。若后续需要「全局画风锚图 + 当图场景参考图 + 态 A 母图」三图联控，需先扩展脚本支持重复 `--image` 参数；在扩展前，统一按 **7.2 三级单图参考路由**执行（已可同时保住画风与当图配色）。

| 资产类别 | `--background` | `--size`（生图母版） | `--quality` | 入库后处理目标尺寸 | 特殊说明 |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **地砖（`tile.*`，45）** | `opaque` | `1024x1024` | `high` | `512×512` 无缝 PNG | 必须通过 `2×2` 拼接无十字缝检测 |
| **室内地板（`floor.*`，33）** | `opaque` | `1024x1024` | `high` | `256×256` 无缝 PNG | 保持低对比度，兼作未来地块级室内足迹 |
| **墙体（`wall.*`，28）** | `transparent` | `1024x1024` | `high` | `256×256` RGBA PNG | 仅展示无顶剖面厚度与材质，零侧墙透视 |
| **掩体 / 潜行 / 地表装饰 / 机关 / 容器（254）** | `transparent` | `1024x1024` | `high` | `256×256` 或 `512×512` RGBA PNG | 裁切紧致留白（4%~8%），大型残骸/摊位/剑冢用 `512` |
| **地标（`landmark.*`，50）** | `transparent` | `1024x1024` | `high` | `512×512` RGBA PNG | 超大平铺中心地标（神龛/绘卷/广场）可保留 `768×768` |

- **标准命令模板**：

```powershell
node C:\Users\david\.kedaya\gen_image.mjs `
  --prompt-file scratch\art_gen\prompts\<asset_key>.txt `
  --image <ref_image_path> `
  --out scratch\art_gen\raw\mXX\<asset_key>_v1.png `
  --model gpt-image-2.6-sunburst `
  --size 1024x1024 `
  --quality high `
  --background <opaque|transparent> `
  --output-format png
```

- **提示词安全词替换卫生（规避上游 HTTP 502 误拦截）**：
  - `landmine` → `circular floor pressure-disk`
  - `military / war / war-salvage` → `tactical / utility / weathered salvage`
  - `girls`（尤其与 `school` 共现）→ `characters` / `campus`
  - `corpse / skeleton / blood / kill` → `weathered wreckage / dark moss / scorched mark`
  - `bomb / explosive` → `compact canister / steel case`

### 7.2 三级参考图锚定模式与目录规范

> **核心原则**：由于 `00 → 34` 全部 35 张定稿概念图本身已统一继承 `m02` 基准墨线与暗调水粉质感，单图 `--image` 模式下**直接传当图定稿概念图**即可同时锁死「统一画风」与「当图材质/配色/地标特征」。

| 路由层级 | 适用场景 | `--image` 传入目标 | 提示词约束重点 |
| :--- | :--- | :--- | :--- |
| **L1 全局画风锚** | 未来 7 张 `b1` 里分支整图概念设计、或跨图通用母版 | `m02` 定稿概念图（`concept_m02_rf_school_1797789526746.jpg`） | 显式写明 `"Take ONLY the ink-outline and muted twilight cel-gouache texture; ZERO school buildings, walls, brick, or courtyards"` |
| **L2 当图场景锚（批量默认必传）** | 某张图 `mXX` 的全部**单态原子资产**（地砖/地板/墙体/掩体/潜行/装饰/机关/地标/容器） | **`mXX` 对应的定稿概念图**（见下表 35 图索引） | 显式锚定参考图中对应区域的配色、材质、纹理与光影温度，并强制 `"isolate ONLY this single object in strict 90-degree flat top-down view"` |
| **L3 态 A 母图锚（多态与变体必传）** | §六 6.2 中 **26 项双态/多态组件**的第二/第三态，以及 `hidden_bust_corner` 等多露角变体 | **已验收通过的态 A（休眠 / 闭合 / 完整）透明底 PNG** | 显式写明 `"Keep exact identical silhouette, position, scale, and camera angle; change ONLY the specified seal/glow/open-door/opacity state"` |

- **工作与入库路径隔离**：
  - **临时生图与多轮候选**：`scratch/art_gen/prompts/`、`scratch/art_gen/raw/mXX/<asset_key>_v{1,2,3}.png`（gitignored，禁止直接进 `client/public/`）。
  - **正式运行期入库**：
    - `tile.mXX.<slug>` → `client/public/assets/tiles/mXX_<slug>.png`
    - `floor.mXX.<slug>` → `client/public/assets/tiles/floor_mXX_<slug>.png`
    - `wall.* / prop.* / container.* / landmark.*` → `client/public/assets/props/<prefix>_mXX_<slug>.png`（多态后缀：`_dormant` / `_active`、`_locked` / `_active`、`_closed` / `_open`、`_s0` / `_s1` / `_s2`、`_v1` / `_v2`）
  - **参考图永久化建议**：以下 35 张定稿概念图当前存放于本次会话产物目录，**不建议放入 `client/public/`**（避免打包膨胀）。建议正式开工批量生图前，统一拷贝重命名为 **`docs/references/map_concepts/m{00..34}_concept.{jpg,png}`**（或外置资产库并同步校验表），确保跨会话/跨机器稳定引用。

#### 7.2.1 35 套定稿地图场景参考图映射表（`00 → 34`）

| 槽位 | `templateId` | 现存最终定稿概念图文件名（会话产物目录） | 建议固化路径 |
|---:|---|---|---|
| `00` | `m00_moonless_shadow` | `concept_m00_moonless_shadow_1797787945716.jpg` | `docs/references/map_concepts/m00_concept.jpg` |
| `01` | `m01_terminus` | `concept_m01_terminus_v2_1797788609385.jpg` | `docs/references/map_concepts/m01_concept.jpg` |
| `02` | `m02_rf_school` | `concept_m02_rf_school_1797789526746.jpg` *(全局画风锚)* | `docs/references/map_concepts/m02_concept.jpg` |
| `03` | `m03_snow_town` | `concept_m03_snow_town_1797790038632.jpg` | `docs/references/map_concepts/m03_concept.jpg` |
| `04` | `m04_solaris` | `concept_m04_solaris_v2a.png` *(film-ref `v2`，旧 `v1` 归档)* | `docs/references/map_concepts/m04_concept_v2.png` |
| `05` | `m05_command` | `concept_m05_command_v2.png` *(含全通道电子门 + 4 暗房顶盖)* | `docs/references/map_concepts/m05_concept_v2.png` |
| `06` | `m06_dream_manor` | `concept_m06_dream_manor_1797791462366.jpg` | `docs/references/map_concepts/m06_concept.jpg` |
| `07` | `m07_clear_pool` | `concept_m07_clear_pool_1797791730720.jpg` | `docs/references/map_concepts/m07_concept.jpg` |
| `08` | `m08_shiraho_shrine` | `concept_m08_shiraho_shrine_v2.png` | `docs/references/map_concepts/m08_concept.png` |
| `09` | `m09_graveyard` | `concept_m09_graveyard_v2.png` | `docs/references/map_concepts/m09_concept.png` |
| `10` | `m10_mesklin` | `concept_m10_mesklin.png` | `docs/references/map_concepts/m10_concept.png` |
| `11` | `m11_anti_angel_hq` | `concept_m11_anti_angel_hq.png` | `docs/references/map_concepts/m11_concept.png` |
| `12` | `m12_summer_town` | `concept_m12_summer_town_v2.png` | `docs/references/map_concepts/m12_concept.png` |
| `13` | `m13_trisolaris` | `concept_m13_trisolaris.png` | `docs/references/map_concepts/m13_concept.png` |
| `14` | `m14_hikarizaka` | `concept_m14_hikarizaka.png` | `docs/references/map_concepts/m14_concept.png` |
| `15` | `m15_moriya_shrine` | `concept_m15_moriya_shrine_v2.png` | `docs/references/map_concepts/m15_concept.png` |
| `16` | `m16_viridian_forest` | `concept_m16_viridian_forest.png` | `docs/references/map_concepts/m16_concept.png` |
| `17` | `m17_tokiwadai` | `concept_m17_tokiwadai.png` | `docs/references/map_concepts/m17_concept.png` |
| `18` | `m18_autumn_town` | `concept_m18_autumn_town.png` | `docs/references/map_concepts/m18_concept.png` |
| `19` | `m19_pokecenter` | `concept_m19_pokecenter.png` | `docs/references/map_concepts/m19_concept.png` |
| `20` | `m20_spring_town` | `concept_m20_spring_town.png` | `docs/references/map_concepts/m20_concept.png` |
| `21` | `m21_st_gradius` | `concept_m21_st_gradius.png` | `docs/references/map_concepts/m21_concept.png` |
| `22` | `m22_origin_tree` | `concept_m22_origin_tree_v3.png` | `docs/references/map_concepts/m22_concept.png` |
| `23` | `m23_fantasy_world` | `concept_m23_fantasy_world.png` | `docs/references/map_concepts/m23_concept.png` |
| `24` | `m24_eternal_world` | `concept_m24_eternal_world.png` | `docs/references/map_concepts/m24_concept.png` |
| `25` | `m25_fairy_station` | `concept_m25_fairy_station_v3.png` | `docs/references/map_concepts/m25_concept.png` |
| `26` | `m26_keyblade_graveyard` | `concept_m26_keyblade_graveyard_v2.png` | `docs/references/map_concepts/m26_concept.png` |
| `27` | `m27_hanabishi_mall` | `concept_m27_hanabishi_mall_v2.png` | `docs/references/map_concepts/m27_concept.png` |
| `28` | `m28_fargo_base` | `concept_m28_fargo_base.png` | `docs/references/map_concepts/m28_concept.png` |
| `29` | `m29_kazamatsuri_forest` | `concept_m29_kazamatsuri_forest.png` | `docs/references/map_concepts/m29_concept.png` |
| `30` | `m30_angel_hangar` | `concept_m30_angel_hangar.png` | `docs/references/map_concepts/m30_concept.png` |
| `31` | `m31_wadamachi_lab` | `concept_m31_wadamachi_lab.png` | `docs/references/map_concepts/m31_concept.png` |
| `32` | `m32_scp_facility` | `concept_m32_scp_facility_v4.png` | `docs/references/map_concepts/m32_concept.png` |
| `33` | `m33_daisy_hill` | `concept_m33_daisy_hill_v3.png` | `docs/references/map_concepts/m33_concept.png` |
| `34` | `m34_valhalla` | `concept_m34_valhalla.png` | `docs/references/map_concepts/m34_concept.png` |

### 7.3 标准化纯俯视提示词母版（三套直接填空）

#### 模板 A：无缝地砖 / 室内地板（`--background opaque`，L2 当图概念图）

```text
Strict 90-degree flat straight-down orthographic top-down seamless tileable 2D game ground texture, square 1:1 full-bleed pattern.
Match the crisp dark ink linework, muted twilight cel-gouache painting style, color palette, and surface material of the <TARGET_GROUND_AREA> visible in the attached map concept image.
Asset to render: <ASSET_SPEC_IN_ENGLISH>.
Seamless tiling rules: edges must wrap smoothly left-to-right and top-to-bottom with uniform even lighting, balanced low-contrast nocturnal tone (compatible with fog-of-war and combat projectile readability), NO large focal landmark, NO dark vignette, NO directional border shadow, NO repeating obvious spot or grid scar.
Strictly NO text, NO letters, NO kanji, NO numbers, NO logos, NO UI, NO frames, NO watermarks, NO people, NO animals, NO standalone props or containers.
```

#### 模板 B：透明底单件（墙体 / 掩体 / 潜行 / 装饰 / 机关 / 地标 / 容器，`--background transparent`，L2 当图概念图）

```text
Strict 90-degree flat straight-down orthographic top-down 2D game prop sprite, single isolated object centered on a pure transparent background with generous clear margin (6–10% empty border on all four sides).
Match the exact crisp dark ink-outline style, muted twilight cel-gouache brushwork, lighting temperature, and material palette of the matching structure/object in the attached map concept image. Do NOT copy the entire map layout or surrounding terrain.
Asset to render: <ASSET_SPEC_IN_ENGLISH>.
Camera and silhouette rules: pure overhead 90-degree top-down projection ONLY (zero isometric angle, zero side-elevation perspective, zero visible tall facade wall). Clean outer ink contour ready for alpha cutout; NO baked rectangular ground patch, NO floating backdrop circle, NO outer glow box.
Strictly NO text, NO letters, NO kanji, NO numbers, NO logos, NO UI, NO frames, NO watermarks, NO people, NO silhouettes, NO animals (exception only if asset is explicitly kagari_phantom).
```

#### 模板 C：双态 / 多态配对图（`--background transparent`，L3 态 A 已验收母图）

```text
Edit the attached approved State-A top-down 2D game sprite. Keep the EXACT identical silhouette, outer ink outline, bounding box, canvas position, scale, and 90-degree flat overhead camera angle with zero drift.
Pure transparent background preserved with clean alpha margins.
Change ONLY the object's state from <STATE_A_DESC> to <STATE_B_DESC>. Keep all unchanged materials, surface details, and painterly cel-gouache shading identical to State A.
Strictly NO text, NO letters, NO kanji, NO numbers, NO UI, NO extra surrounding ground, NO people, NO animals.
```

### 7.4 分层验收门禁与状态流转

#### 第一道：自动化硬指标校验（批检脚本）

1. **文件与通道**：有效 PNG；`tile.*` / `floor.*` 为不透明 RGB/RGBA；其余所有单件必须具备真实 Alpha 透明通道（不得是白底/黑底/棋盘格假透明）。
2. **边缘纯净与留白**：透明件四边外圈 `4px` 内 Alpha 必须全为 `0`（零贴边裁切、零背景框残留）；主体包围盒距四边留白建议 `≥ 4%`（墙段平铺件除外）。
3. **无缝拼砖接缝指标（地砖 / 地板必检）**：输出 `2×2` 平铺预览图并比对上下/左右接缝边缘 2px 色差均值，无明显十字断层或四角明暗渐变。
4. **双态对齐指标（26 项多态必检）**：态 A 与态 B 透明包围盒 IoU 须 `≥ 0.92`（电子门开启态与 `kagari_phantom` 消散态除外），确保切换零跳位。

#### 第二道：8 项高分辨率视觉 QA（每件必过，禁盲入库）

1. **纯 90° 正交俯视**：零斜轴、零 2.5D 立面透视，墙体仅见顶剖面厚边与倒角。
2. **当图场景一致性**：墨线粗细、材质质感、明暗色调与 7.2.1 对应 `mXX` 概念图自然融为一体。
3. **抠图纯净度**：透明件无白边/黑边/半透明脏雾/残留泥土地块或圆形底垫。
4. **零禁元素**：无任何文字、乱码汉字、数字、UI、水印、多余人物/动物（`kagari_phantom` 除外）。
5. **战场可读性**：地砖不刺眼过曝、不死黑吞弹幕；`ground_hidden` 伪装件（`07`/`32`）严守低饱和、零光圈、零浮空（规则 #11）。
6. **无缝平铺观感**：`2×2` 拼接肉眼无周期斑点、明显重复斜纹或亮暗接缝。
7. **状态区分度**：双态件一眼可区分 `封锁/休眠/闭合` 与 `激活/开启`；三态件节奏递进明确。
8. **资产登记一致**：落盘路径、§五 `asset key`、`client/src/game/assets.ts`（或 `prefabRegistry.ts`）三方一一对应。

#### 第三道：多轮抽卡淘汰与 §五 状态流转

- **抽卡重试策略**：单张生成未过任一门禁 → 记录具体缺陷并针对性修订提示词，以相同参考图重跑 **2~3 版候选（`v1 / v2 / v3`）**，高分辨率并排比对择优。
- **连续 3 轮未过兜底**：记入问题清单，切换为程序后处理（边缘去杂色、四方镜像无缝融合、居中重缩放）或改走 `image-generator` / Blender 正交渲染兜底。
- **§五 `生产状态` 流转枚举**：`待生图` → `生成中` → `待复核` → `已验收` → `已入库`（不通过退回 `需重制`）。

### 7.5 批量开工前 Checklist

1. 将 7.2.1 表中 35 张定稿概念图统一固化拷贝至 `docs/references/map_concepts/m{00..34}_concept.{jpg,png}`（或确认外置存档路径）。
2. 如需单命令同时传「全局画风锚 + 当图场景锚 + 态 A 母图」，先扩展 `gen_image.mjs` 支持多 `--image` 表单字段。
3. 准备批检脚本（Alpha 外圈校验、包围盒留白、`2×2` 拼砖预览、双态 IoU 计算）落入 `scratch/art_gen/`。
4. 严格按 §六 `6.1` 的 4 个批次推进：**先试跑 `00` / `02` / `33` 三张代表图（涵盖室内、校园、纯花海、双态、三态虚影）做小样本打样验收**，定标后再全量铺开其余 32 张地图。

### 7.6 图层遮罩地面合成管线、过渡边缘与尺度标注规范（`00`、`01` 实证通过）

> 针对试产暴露的“单直墙转角留缝”“副地表/掩体不足”“瓷砖与地面硬直角切割”三类问题，正式升级为 **L0 → L3 分层遮罩地面管线**，后续 `02 → 34` 统一照此执行：

1. **四层合成结构（杜绝生硬矩形拼贴）**：
   - **L0 总体空地底图（`ground_base.mXX.*`，`1024×1024 opaque`）**：先整张生成 **`90m × 90m` 纯地面空图**（仅含自然地形、主道路、广场凹位与环面 N↔S/W↔E 开口，严禁含建筑墙体/容器/地标/草丛）。
   - **L1 过渡边缘地板块 / 噪声羽化遮罩层（`floor_patch.*` / `scenery.*` + Alpha Mask）**：二选一并行使用——① 对独特功能区（如 `m00` 中枢网格、`m01` 金属格栅平台/圆盘广场/钢桥），直接生成 **透明底整块资产并强制要求四边带碎石/沙尘/倒角过渡边缘**；② 对常规拼砖室内地板（如 `m01` NW/SW 合金室），使用 **低频噪声 + 高斯羽化 Alpha 遮罩**（`compose_layered.py`）柔和叠入 L0，彻底消除硬直角边界。
   - **L2 表面肌理统一叠加层（Overlay / Grit）**：叠加轻度低频尘土与颗粒统一层（强度约 `~4%`），并可在后期按图增加裂隙、积雪、苔藓、油污贴花打破重复。
   - **L3 结构件与接触阴影层（Contact AO）**：墙体、转角柱头、掩体、灌木、地标、容器置于最上层并自动在底部衬垫软椭圆 Contact AO 阴影。
2. **Prompt 强制标注地图真实尺度（`90m × 90m`）**：
   - 整图底图写明：`90m x 90m square tactical battle arena (1024x1024 px, approx. 11.4 px per meter)` 及主广场/道路/房基米制尺寸。
   - 单件/墙段/地板块写明对应米制尺寸（如直墙 `4m×1m`、转角柱头 `1.4m×1.4m`、低掩体 `~3.2m×2.8m`、灌木 `~4.5m×3.5m`、室内整块 `~14m×13m`、地面道具 `~1.0m×0.7m`），保证跨资产比例一致。
3. **跨图墙体与结构件复用原则**：
   - 凡带围合建筑的地图优先配齐 **`直墙 + 90° 扁平正方转角/柱头盖缝块（wall_corner.*）`**（生成 `wall_corner` 时建议用 **L3 模式锚定已过审直墙 PNG**，防止模型擅自画成 3/4 等轴立方体）。
   - 同色系/同材质阵营优先跨图复用已验收墙体与转角件（如 `wall_corner.m01.foundation_hull` 可直接复用于 `05/17/28/30` 等银蓝科幻设施，`wall_corner.m00.nexus_monolith` 可复用于暗石/无月系地图），降低生图量与风格漂移。
4. **合成与验收脚本**：`scratch/art_gen/compose_layered.py` 负责 L0~L3 分层合成与 Contact AO 预览输出，后续新图试产一律同时输出「总览合图」+「L0~L3 分层实景拼装图」供验收。

### 7.7 光照与全视野室内图规范（Art vs Engine 分工）

> **核心原则**：静态 PNG 素材**只负责绘制材质、结构和紧凑自发光核心高光**；一切大面积光晕、地面亮斑、呼吸/闪烁、开关灯态变色以及全明室内图照明，一律交给 **PixiJS 引擎 + `MapTemplate` 参数实时渲染**，杜绝双重过曝、贴图边缘发脏与动态失控。

1. **美术素材红线（`00` 补清 + `02 → 34` 强制执行）**：
   - 所有发光物件（控制台屏幕、传送阵符文、壁灯、路灯、贩卖机灯箱、篝火、火盆、冰/火剑冢、欧若拉晶体、SCP 警报门、地面导能管线）**仅保留紧凑锐利的本体自发光核心色块或细缝高光**。
   - **严禁烘焙**：宽幅模糊外扩光晕（bloom halo）、大面积溢色到透明背景的光雾、洒向周边地面/墙面的圆形暖/冷光斑。
   - 地面接触暗角与柔和投影继续由 `compose_layered.py` 与引擎 Contact AO 统一处理。
2. **引擎侧局部点光源草案（`MapTemplate` / `Prefab` `lights[]`）**：
   - 建议结构：`{ id, x, y, color, radiusM, intensity, flicker?, punchFog?, stateKey? }`（可与多态组件联动，如 `dormant` 熄灭、`active` 点亮，`scp_blast_door` 开关切换红/青灯色）。
   - **双路渲染**：
     - **氛围光晕层（`lightGlowLayer`）**：复用现行 `weatherOrbGlow`（或程序化径向渐变贴图）+ `blendMode: 'add'`，挂于 `propSpriteLayer` 之上、`fogSprite` 之下做局部染色（警报灯/篝火/晶石可按需在雾后叠极低透明度点光防止死黑完全吞没）。
     - **可选视觉破雾（`punchFog: true`）**：在 `FogPass` 绘制完基础视野与墙影后、上传纹理前，复用现行 `scopeFogRadiusM` 的 `destination-out` 路径在 `fogCanvas` 上打出柔边亮洞。
   - **玩法边界**：默认区分 **纯视觉提亮（客户端）** 与 **战术显敌（服务端视野/LOS）**；禁止单纯因某处有灯而越墙泄漏远处敌人位置，避免破坏潜行平衡。
3. **地图级照明模式（参数化 `FogPass` 现行硬编码 `fogMaxAlpha = 0.90`）**：
   - **`default`**：标准迷雾（`fogMaxAlpha ≈ 0.90`）+ 天气 `fogTint`，适用于露天夜景与常规外景地图。
   - **`lit_indoor`（明亮/局部照明室内，保留墙影战术视野）**：降低 `fogMaxAlpha`（建议 `0.25~0.55`）并叠轻微室内冷/暖色调，建筑墙体与柱子的射线遮挡仍保留（室内通亮可读，墙后仍受视野限制）。
   - **`full_vision`（全照明无暗雾大厅/圣域）**：`fogMaxAlpha = 0`（跳过遮罩暗化）；若连敌我均须全图可见，再由服务端单独放宽视野同步距离。
   - **草案归类（待后续单图验收微调，现阶段不改 Go/TS 代码）**：
     - 候选 `full_vision`：`19 精灵中心`（或明亮 `lit_indoor: 0.15~0.20`）、`34 英灵殿`（无房间全明首领广场）。
     - 候选 `lit_indoor`：`05 指挥中心`（`0.55` 暗调战术室）、`11 对天使用作战本部`（`0.40`）、`27 花菱商厦`（`0.55~0.65` 停电废弃商场）、`28 FARGO前基地`（`0.45`）、`30 天使队移动格纳库`（`0.35`）、`32 SCP研究设施`（`0.45~0.65` 保持压迫感+红灯警报）。
     - 未来衔接规则 #10「按脚踩地块动态切换室内/室外」时，客户端只需沿用 `stepSmoothVision` 的阻尼插值平滑过渡 `fogMaxAlpha` 与环境色调即可。
4. **验收补充项**：试产分层预览除「总览合图」+「L0~L3 无光洁净拼装图」外，发光密集地图同步附一张 **模拟引擎叠光预览（`*_lit_preview.png`）**，用以直观验证洁净底图在 PixiJS `'add'` 光源下的真实表现（禁止把模拟光晕回写进基础 PNG）。

### 7.8 环面拼接验收门禁（每图验收前必做）

> 所有 `90m × 90m` 地图均为无缝环面（Torus：`y=0 ↔ y=90`、`x=0 ↔ x=90`）。自 `09 · 墓地` 起，**每张地图提交用户验收前，必须额外执行一次环面拼接检查**并附对比图：

1. **双视角拼接校验图（`mXX_torus_wrap_check.png`）**：
   - **左图：`2×2` 平铺全景**（标记黄虚线接缝），直观核验道路、水岸、围墙与地表肌理是否出现明显拼块重复或割裂；
   - **右图：`50%` 偏移十字接缝 X 光视图**（`np.roll` 平移 `(H/2, W/2)`，青虚线居中交叉），将原本的四边接缝拉到画面正中央，直接放大检出所有 **N↔S / E↔W 断路、断河、色差跳变与围墙撞空**。
2. **量化与视觉门禁**：输出边界 RMSE 与内邻基线比值（`tb_ratio` / `lr_ratio` 理想 `≤ 1.3x`；若因非对称路网偏高且存在明显断头路，不得带病验收）。
3. **无损修缝标准技法（Roll-and-Heal）**：若检出 `ground_base` 对边断路或色差，将 `ground_base` 平移 `50%` → 交由生图模型修补中央十字过渡并连通断路 → 以余弦羽化遮罩回贴整条中央十字带（**严禁在十字带四端加 `edge_taper` 退回原图，否则会把旧刀缝重新贴回接缝两端！**），仅在反向还原前的外边做 4px 轻柔对齐 → 反向平移 `50%` 落盘，并**加做 `2×` 四段接缝微距放大图（`TOP / CTR / LFT / BOT`）**自检无任何刀缝/断路后再送审。
4. **回溯排查与修复台账（`00 → 09` 全量 10 张已达标待审）**：`00 / 03 / 05 / 06 / 07` 原生接缝顺畅通过；`01`（`v3` `1.22x/0.99x`）、`02`（`v2` 移除截断断头路 + 角树环面包裹，`1.14x/0.86x`）、`04`（`v3` 深海波纹消缝，`0.92x/0.77x`）、`08`（`v3` 移除旧 `edge_taper` + 杉林斜径微距精修，`1.02x/1.07x`，合成图 `1.00x/1.20x`）、`09`（`v3` 移除旧 `edge_taper` + 底部/左侧泥径灌木微距精修，`0.80x/0.94x`，合成图 `0.70x/0.94x`）均已通过 `2×` 接缝微距复检。
