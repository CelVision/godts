# 常磐大逃杀 2D 实时版（PHPDTS-2D）美术素材与复用清单

> **定位**：规范 M1~M3 阶段美术资源替换路径、规格标准、旧版资产复用策略，以及未就位素材的 PixiJS 程序化白盒兜底规范。所有运行期静态资源统一收敛在 `client/public/assets/`（或经由 `/img/` 直接代理/挂载旧仓库 `backend/public/img/`）。

---

## 1. 直接复用的旧版仓库素材（零新增美术成本）

旧仓库 `backend/public/img/` 已包含 470 个图片文件，Go 后端与 Vite 开发代理均通过 `/img/*` 直接挂载提供访问，UI 与头像层优先 100% 复用：

| 资产类别 | 旧仓库路径规则 | M1 Demo / 正式版用途 | 说明 |
| :--- | :--- | :--- | :--- |
| **参战者女/男头像** | `backend/public/img/f_{icon}.gif`<br>`backend/public/img/m_{icon}.gif` | 左上角玩家头像、战场角色圆盘内嵌肖像、结算名片 | 例如 `f_0.gif`~`f_20.gif`、`m_0.gif`~`m_21.gif` |
| **受伤/特殊状态立绘** | `backend/public/img/f_{icon}a.gif`<br>`backend/public/img/avatar_kh/*_{a,fk}.jpg` | 受伤警报态头像切换、特定角色外观 | 直接按角色 `avatar` ID 映射 |
| **NPC 头像** | `backend/public/img/n_{id}.*`<br>部分复用 `f_7.gif` 等 | Boss（红暮/蓝凝）、全息幻象、杂兵肖像与血条头标 | `npcs.json` 中 `avatar` 字段直接对应 |
| **区域地点缩略图** | `backend/public/img/location/{mid}.jpg` | 右上角地图名称卡配图、右侧菜单 11 图传送选择缩略图 | M1 无月之影直接复用 `location/0.jpg` |
| **旧版 UI 视觉规范** | `frontend/src/styles/main.css` | `#111` / `#1c1c1c` 深色面板、`#98fb98`（薄荷绿）、`#cceafa` 标题等常磐大逃杀经典配色 | 保持老玩家直观辨识度 |

---

## 2. M1~M2 已生成演示素材（7 大地图主题群组，可随时 1:1 覆盖替换）

以下素材由渲染层 `SpriteRegistry`（`client/src/game/assets.ts`）按 `getBiomeForMap(mapId)` 自动映射加载；若文件缺失，自动退化为无月之影默认贴图与与碰撞体 1:1 对齐的矢量白盒图形：

### 2.1 基准公共道具与无月默认层
| 文件名 | 存放路径 | 规格要求 | 用途说明 | 当前状态 |
| :--- | :--- | :--- | :--- | :--- |
| `ground_moonless.png` | `client/public/assets/ground_moonless.png` | `512×512` 无缝平铺 90° 正俯视地面 | `moonless`（无月之影 0 / 端点 1 / 永恒的世界 24 / 英灵殿 34）默认地面 | `[x]` 已生成演示贴图 |
| `prop_cover_crate.png` | `client/public/assets/prop_cover_crate.png` | `256×256` 90° 正俯视方形战术掩体障碍物 | `moonless` 群组 AABB 实体遮挡掩体 | `[x]` 已生成演示贴图 |
| `prop_chest_supply.png` | `client/public/assets/prop_chest_supply.png` | `256×256` 90° 正俯视补给宝箱（含闭合态发光锁芯） | 全地图固定点高价值宝箱（开启后爆散掉落） | `[x]` 已生成演示贴图 |

### 2.2 多地图主题群组资产（覆盖全 35 张地图 `0..34`）
参考旧版 `backend/public/img/location/*.jpg` 背景与对应作品 neta，为其余 6 大地图主题群组分别配套 `512×512` 无缝平铺地面（`client/public/assets/tiles/`）与 `256×256` 正俯视战术掩体（`client/public/assets/props/`）：

| 主题 Biome ID | 对应地图 ID | 风格与原版/Neta 参考 | 地面资产 (`512×512`) | 掩体资产 (`256×256`) | 生成方式 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `daisy_forest` | `33, 16, 29, 22, 6, 25` | 雏菊之丘（Rewrite 灵力月夜雏菊草坡）、常磐森林、风祭森林、梦幻馆、初始之树、妖精驿站 | `tiles/ground_daisy_forest.png` | `props/cover_forest_stone.png` | AI 生成透明 RGBA（苔藓巨石+雏菊蕨叶） |
| `school_urban` | `14, 17, 2, 11, 21, 27, 12, 18, 20, 7` | 光坂高校（CLANNAD 暗色食堂砖地与课桌路障）、常磐台中学、RF高校、作战本部、圣Gradius学园、花菱商厦、春夏秋之镇、清水池 | `tiles/ground_school_urban.png` | `props/cover_school_desk.png` | AI 生成透明 RGBA |
| `shrine_eastern` | `15, 8` | 守矢神社（东方 山巅青苔花岗岩参道、赛钱箱供桌与御柱石座）、白穗神社 | `tiles/ground_shrine_eastern.png` | `props/cover_shrine_pillar.png` | AI 生成透明 RGBA（朱漆木制赛钱箱供桌） |
| `scifi_facility` | `32, 5, 30, 19, 28, 31` | SCP研究设施（冷青金属走廊格栅与收容立方）、指挥中心、天使队移动格纳库、精灵中心、FARGO前基地、和田町研究所 | `tiles/ground_scifi_facility.png` | `props/cover_scifi_unit.png` | AI 生成透明 RGBA |
| `snow_frost` | `3, 23` | 雪之镇（Kanon 月夜积雪公园石砖与覆雪长椅花坛）、幻想世界 | `tiles/ground_snow_frost.png` | `props/cover_snow_bench.png` | AI 生成透明 RGBA |
| `wasteland_grave` | `26, 9, 13, 4, 10` | 键刃墓场（王国之心 焦土裂隙与插满古剑/键刃的石冢）、墓地、三体星、索拉利斯、麦斯克林 | `tiles/ground_wasteland_grave.png` | `props/cover_grave_monolith.png` | AI 生成透明 RGBA |

---

## 3. 待制作 / 后续替换的正式美术清单（M1 白盒已兜底，按需增补）

### 3.1 战场地形与建筑环境（M2 扩展至 11 张快速模式地图）

| 素材 ID | 目标路径 | 建议尺寸 | 规格与美术要求 | 当前兜底方案 | 状态 / 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `ground_{biome}.png` | `client/public/assets/tiles/ground_*.png` | `512×512` PNG | 7 大主题无缝平铺地砖，低对比暗色调保证黑雾外轮廓与弹道可读性 | 6 套新群组贴图已落地并随 `mapId` 自动切换 | `[x]` 已完成（M2） |
| `cover_{biome}.png` | `client/public/assets/props/cover_*.png` | `256×256` PNG | 各群组专属 90° 正俯视方形掩体，与 AABB 碰撞盒 1:1 对齐 | 6 套主题掩体已接入 `syncObstacles`（其中 2 套为过渡纹理合成） | `[x]` 已完成（M2） |
| `grass_bush_patch.png` / `grass_bush_patch_v.png` | `client/public/assets/props/grass_bush_patch{,_v}.png` | `320×240` / `240×320` 透明 RGBA | 方形潜行草丛（横/纵双版，与方形判定盒 1:1 贴合） | `[x]` 已实装 |
| `water_pond_tile.png` | `client/public/assets/tiles/water_pond_tile.png` | `256×256` 无缝平铺 PNG | 方形池塘/冰湖水面纹理（匹配方形水体边界与动态波纹） | `[x]` 已实装 |
| `prop_chest_open.png` | `client/public/assets/props/chest_open.png` | `256×256` 透明 PNG | 宝箱开启后的空箱盖表现 | 变暗半透明 `prop_chest_supply.png` | P2 |
| `prop_obstacle_wall.png` | `client/public/assets/props/wall_tile.png` | `256×256` 可平铺 PNG | 室内墙壁/高校墙体九宫格拉伸贴图 | 复用对应 Biome 掩体 | P2 |

### 3.4 Phase 8 建筑墙体、室内地板与场景装饰素材（已实装）

| 素材 ID | 文件路径 | 规格 | 生成方式 | 游戏中对应规则 |
| :--- | :--- | :--- | :--- | :--- |
| `wall_urban.png` | `client/public/assets/props/wall_urban.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`urban_wall` / 默认与雪地墙着色） |
| `wall_shrine.png` | `client/public/assets/props/wall_shrine.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`shrine_wall` / `wood_wall`） |
| `wall_scifi.png` | `client/public/assets/props/wall_scifi.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`scifi_bulkhead`） |
| `wall_ruin.png` | `client/public/assets/props/wall_ruin.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `wall`（`ruin_wall` / `moonless_wall`） |
| `floor_wood_interior.png` | `client/public/assets/tiles/floor_wood_interior.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `scenery`（`floor_wood` / `floor_shrine`） |
| `floor_tile_interior.png` | `client/public/assets/tiles/floor_tile_interior.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `scenery`（`floor_tile` / `floor_stone`） |
| `floor_metal_interior.png` | `client/public/assets/tiles/floor_metal_interior.png` | `256×256` 平铺 PNG | AI 无缝贴图缩放 | `scenery`（`floor_metal`） |
| `prop_torii_gate.png` | `client/public/assets/props/prop_torii_gate.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `scenery`（`torii_gate` / `torii`） |
| `prop_fountain_plaza.png` | `client/public/assets/props/prop_fountain_plaza.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "fountain"`） |
| `prop_tree_canopy.png` | `client/public/assets/props/prop_tree_canopy.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "tree"` 默认林地树） |
| `prop_tree_sakura.png` | `client/public/assets/props/prop_tree_sakura.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "tree"`, `style: "sakura"`） |
| `prop_tree_snow_pine.png` | `client/public/assets/props/prop_tree_snow_pine.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `obstacle`（`kind: "tree"`, `style: "snow_pine"`） |
| `prop_runic_circle.png` | `client/public/assets/props/prop_runic_circle.png` | `256×256` 透明 RGBA | 2x 超采样合成 | `scenery`（`runic_circle` 旋转法阵） |
| `pillar_moonless.png` | `client/public/assets/props/pillar_moonless.png` | `256×256` 透明 RGBA | AI 正俯视抠图 | `obstacle`（`kind: "pillar"`, `style: "moonless_wall"` / 无月立柱） |
| `pillar_shrine.png` | `client/public/assets/props/pillar_shrine.png` | `256×256` 透明 RGBA | AI 正俯视抠图 | `obstacle`（`kind: "pillar"`, `style: "shrine_pillar"` / 神社御柱） |
| `pillar_grave.png` | `client/public/assets/props/pillar_grave.png` | `256×256` 透明 RGBA | AI 正俯视抠图 | `obstacle`（`kind: "pillar"`, `style: "grave_monolith"` / 墓场残碑柱） |
| `pillar_stone.png` | `client/public/assets/props/pillar_stone.png` | `256×256` 透明 RGBA | AI 正俯视抠图 | `obstacle`（`kind: "pillar"`, `style: "stone"` 及通用石柱） |

### 3.2 角色俯视身姿与六系武器动作表现（M1~M2）

> **M1 策略**：角色圆盘内部直接裁剪显示旧版 `f_*.gif` / `m_*.gif` 头像，外圈以高对比度社团色环 + 朝向指针 + 武器挥砍/弹道/爆炸物 VFX 区分，兼具高辨识度与极低工作量；M2/M3 可逐步替换为俯视角纸娃娃或序列帧。

| 素材 ID | 目标路径 | 建议尺寸 / 帧数 | 用途与说明 | 当前兜底方案 | 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `char_topdown_{club}.png` | `client/public/assets/chars/topdown_{wk,wp,wf,wc,wg,wd}.png` | 每系 `4~6` 帧水平 SpriteSheet（单帧 `128×128`） | 基础 6 系人物俯视持武待机/移动/攻击动作帧 | 复用旧版头像圆盘 + 社团色环 + 武器朝向徽章 | P2 |
| `boss_crimson_sunset.png` | `client/public/assets/chars/boss_hongmu.png` | 单帧 `192×192`（待机/蓄力/弹幕态） | 红暮与三女主 Boss 专属俯视角大体型实体贴图 | 红杀金边大圆盘 + `f_7.gif` 头像 | P1（M3） |

### 3.3 投射物、技能特效与地面拾取图标（M1~M2）

| 素材 ID | 目标路径 | 建议尺寸 | 用途与说明 | 当前兜底方案 | 优先级 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `vfx_slash_arc.png` | `client/public/assets/vfx/slash_arc.png` | `256×256`（含 Alpha） | 斩系三刀连段弧形刀光与偏折盾弧 | Pixi 动态几何弧形 + 拖尾渐变 | P2 |
| `vfx_talisman.png` | `client/public/assets/vfx/talisman.png` | `64×64` 透明 PNG | 灵系（WF）符札/法器旋转飞弹 | 发光青紫菱形符纸矢量 | P2 |
| `vfx_thrown.png` | `client/public/assets/vfx/thrown_blade.png` | `64×64` 透明 PNG | 投系（WC）飞刀/手里剑抛物回旋 | 橙色旋转棱形矢量 + 拖影 | P2 |
| `item_mine_wd.png` | `client/public/assets/items/mine_wd.png` | `64×64` 透明 PNG | 爆系（WD）延迟部署爆炸物本体（未就绪黄灯 / 就绪红灯） | 带闪烁核心与读条外环的金属地雷矢量 | P1 |
| `icon_item_{kind}.png` | `client/public/assets/items/*.png`（见 3.5.1 全量表） | `64×64` 透明 RGBA PNG | 地面掉落、左侧 `[1~7]` 耐久条前置微图标与装备 6 槽统一图标 | 已升级为暗金战术描边透明 PNG | `[x]` P0（已实装） |

---

## 3.5 Neo 战术终端 UI 资产清单与代码对应表（`client/public/assets/ui/`）

> **统一视觉语言**：**常磐战术终端 · 暗金机能风（Tactical Noir × Brass & Jade）**，对齐 `prop_chest_supply.png` 的哑光深枪灰金属（`#090d14` ~ `#151d29`）+ 哑光古铜金 + 萤绿/冷青信号色；所有边框与底板保持低对比度，不抢占中央 2D 战场焦点；所有行内小图标均为**纯透明底 + 暗描边**，确保叠加在动态耐久进度条上清晰可读。

### 3.5.1 P0 — 道具与武器图标全量对应表（33 枚，地图掉落 + Neo 背包/装备共用）
代码登记表：[`client/src/game/assets.ts`](../client/src/game/assets.ts)（`ItemIconKey` / `resolveItemIconKey` / `itemIconUrl`）

| 资产键 (`ItemIconKey`) | 文件路径 (`client/public/assets/items/`) | 对应 `weaponClass` / `ItemSpec.Kind` | 状态 |
| :--- | :--- | :--- | :---: |
| `wep_wk_blade` | `wep_wk_blade.png` | `wk_blade`, `wk_default`, `WK*` 锐器刀刃 | `[x]` P0 升级 |
| `wep_wk_sword` | `wep_wk_sword.png` | `wk_sword` 长剑/大剑 | `[x]` P0 升级 |
| `wep_wk_rapier` | `wep_wk_rapier.png` | `wk_rapier` 细剑/刺剑 | `[x]` P0 升级 |
| `wep_wk_claw` | `wep_wk_claw.png` | `wk_claw` 爪刃/拳刺 | `[x]` P0 升级 |
| `wep_wp_club` | `wep_wp_club.png` | `wp_club`, `wp_default`, `WP*` 钝器短棍 | `[x]` P0 升级 |
| `wep_wp_heavy_club` | `wep_wp_heavy_club.png` | `wp_heavy_club` 重型钝器/大锤 | `[x]` P0 升级 |
| `wep_wp_gauntlet` | `wep_wp_gauntlet.png` | `wp_gauntlet`, `wn_unarmed` 拳套/空手 | `[x]` P0 升级 |
| `wep_wp_whip` | `wep_wp_whip.png` | `wp_whip` 软鞭/链鞭 | `[x]` P0 升级 |
| `wep_wp_brick` | `wep_wp_brick.png` | `wp_brick` 拍砖/重块 | `[x]` P0 升级 |
| `wep_wg_semi` | `wep_wg_semi.png` | `wg_semi`, `wg_default`, `WG*` 手枪/半自动 | `[x]` P0 升级 |
| `wep_wg_burst` | `wep_wg_burst.png` | `wg_burst` 冲锋枪/连发步枪 | `[x]` P0 升级 |
| `wep_wg_shotgun` | `wep_wg_shotgun.png` | `wg_shotgun` 霰弹枪 | `[x]` P0 升级 |
| `wep_wg_gas` | `wep_wg_gas.png` | `wg_gas` 喷火器/气枪 | `[x]` P0 升级 |
| `wep_wg_laser` | `wep_wg_laser.png` | `wg_laser` 激光/能量枪 | `[x]` P0 升级 |
| `wep_wg_cannon` | `wep_wg_cannon.png` | `wg_cannon` 榴弹炮/火箭筒 | `[x]` P0 升级 |
| `wep_wj_heavy` | `wep_wj_heavy.png` | `wj_heavy`, `WJ*` 重型枪械 | `[x]` P0 升级 |
| `wep_wc_flat` | `wep_wc_flat.png` | `wc_flat`, `wc_default`, `WC*` 平投飞刀/手里剑 | `[x]` P0 升级 |
| `wep_wc_lob` | `wep_wc_lob.png` | `wc_lob` 抛投重物/手雷 | `[x]` P0 升级 |
| `wep_wc_card` | `wep_wc_card.png` | `wc_card`, `WC\d\d` 卡片类投掷 | `[x]` P0 升级 |
| `wep_wb_bow` | `wep_wb_bow.png` | `wb_bow`, `wb_default`, `WB*` 弓箭 | `[x]` P0 升级 |
| `wep_wd_mine` | `wep_wd_mine.png` | `wd_mine`, `wd_default`, `WD*` 遥控爆炸物 | `[x]` P0 升级 |
| `wep_wf_orb` | `wep_wf_orb.png` | `wf_*`, `WF*` 灵力法器/符札 | `[x]` P0 升级 |
| `wep_compound` | `wep_compound.png` | `w_compound`, `WGK/WCF/WCP/WKF/WKP/WFK/WDG/WDF` 复合武器 | `[x]` P0 升级 |
| `item_armor` | `item_armor.png` | `DB/DH/DA/DF/DN` 防具 | `[x]` P0 升级 |
| `item_accessory` | `item_accessory.png` | `A*` 饰品 | `[x]` P0 升级 |
| `item_heal` | `item_heal.png` | `HH/HS/HB/HR/HM/HT` 及 `PH/PS/PB/PR/PM/PT`（有毒补给伪装为普通补给图标与绿色耐久条，避免泄露下毒信息） | `[x]` P0 升级 |
| `item_poison` | `item_poison.png` | 独立毒药试剂（`P` / `Y` 类 `毒药` 道具本身） | `[x]` P0 新增 |
| `item_electronic` | `item_electronic.png` | `EE/EW/ER/U/B*` 移动PC/雷达/天气仪/电池（新增） | `[x]` P0 新增 |
| `item_potion` | `item_potion.png` | `M*/C*` 强化药/异常解药 | `[x]` P0 升级 |
| `item_ammo` | `item_ammo.png` | `GB*/GA` 弹药/箭矢 | `[x]` P0 升级 |
| `item_trap` | `item_trap.png` | `T*/TN/TO` 陷阱（新增） | `[x]` P0 新增 |
| `item_songcard` | `item_songcard.png` | `ss*` 歌词卡片（新增） | `[x]` P0 新增 |
| `item_special` | `item_special.png` | `V*/X*/Y*/Z*` 技能书/合成素材/特殊道具 | `[x]` P0 升级 |

### 3.5.2 P0 — 战斗核心微图标、伤病状态、按钮与边框资产（`client/public/assets/ui/`）

| 分类 | 文件路径 (`client/public/assets/ui/`) | 规格 | 接入组件 | 状态 |
| :--- | :--- | :--- | :--- | :---: |
| **雷达暗金刻度外环** | `frames/radar_bezel.png` | `512×512` 透明 RGBA | 已保留在资产目录；为增大 Neo 雷达可视面积，HUD 默认改用极简 1px 细边无框放大样式 | `[~]` 备选保留 |
| **头像暗金切角框 + 方形经验环** | `frames/avatar_frame.png` + SVG 方形进度环 | `256×256` 透明 RGBA + 4 边经验条 | `NeoLeftVitals.vue` 头像外框（四周 LoL 风格方形经验进度条） | `[x]` P0 实装 |
| **弹窗/面板九宫格边框** | `frames/panel_frame_9slice.svg` | 矢量 9-Slice | `neo.css`（`.neo-modal-frame` / `NeoTeleportModal.vue` / 结算弹窗） | `[x]` P0 实装 |
| **主 CTA 切角金属按钮** | `buttons/btn_primary_9slice.svg` | 矢量 9-Slice | `neo.css`（`.neo-cta-primary` / `.neo-btn-primary`） | `[x]` P0 实装 |
| **次级暗钢切角按钮** | `buttons/btn_secondary_9slice.svg` | 矢量 9-Slice | `neo.css`（`.neo-btn-tactical` / 右侧导航轨 / 状态按钮） | `[x]` P0 实装 |
| **危险/警示切角按钮** | `buttons/btn_danger_9slice.svg` | 矢量 9-Slice | `neo.css`（`.neo-btn-danger`） | `[x]` P0 实装 |
| **7 系武器系别徽章** | `icons/wep_{wn,wp,wk,wg,wc,wd,wf}.svg` | `24×24` 矢量双色 | `NeoLeftVitals.vue` / `NeoLeftBag.vue` / `UiIcon.vue` | `[x]` P0 实装 |
| **4 种姿态图标** | `icons/stance_{loot,combat,stealth_defend,heal}.svg` | `24×24` 矢量双色 | `NeoLeftVitals.vue` 姿态切换按钮 | `[x]` P0 实装 |
| **核心数值图标 (7)** | `icons/stat_{hp,sp,rage,ss,money,kill,reload}.svg` | `24×24` 矢量双色 | `NeoLeftVitals.vue` 数值/资金/击杀/装弹 | `[x]` P0 实装 |
| **右侧 6 导航双态图标** | `icons/nav_{equip,craft,teleport,skills,shop,team}.svg` | `24×24` 矢量双色 | `NeoRightDock.vue` 折叠轨与 `RightMenu.vue` | `[x]` P0 实装 |
| **4 部位负伤 + 5 异常图标** | `status/inj_{h,b,a,f}.svg`, `status/ail_{p,u,i,e,w}.svg` | `24×24` 矢量高辨识 | `NeoLeftVitals.vue` / `RightMenu.vue` / `EnemyIntelCard.vue` | `[x]` P0 实装 |
| **战术人形部位伤势轮廓** | `status/body_silhouette.svg`（组件动态高亮） | 矢量可交互剪影 | `RightMenu.vue` 装备页「部位致伤与异常状态清理」 | `[x]` P0 实装 |
| **大厅主视觉指挥横幅** | `banners/lobby_hero_banner.jpg` | `1280×440` 暗金战术夜色全景 | `LobbyView.vue` Neo 顶部指挥横幅 | `[x]` 已实装 |
| **常磐战术终端徽章 Logo** | `banners/logo_dts2d.png` | `256×256` 透明 RGBA | `AppShell.vue` Neo 顶栏 + `LobbyView.vue` 指挥横幅 | `[x]` 已实装 |
| **历史优胜金杯徽章** | `banners/trophy_win.png` | `192×192` 透明 RGBA | `LobbyView.vue` 终局记录卡 + `StatusPagesView.vue` `/winner` 页 | `[x]` 已实装 |
| **大厅卡片九宫格边框** | `frames/lobby_card_9slice.svg` | 矢量 9-Slice | `neo.css`（`.neo-card` 全站 Neo 门户卡片） | `[x]` 已实装 |
| **大厅遥测与栏目微图标 (7)** | `icons/lobby_{zone,shield,alive,online,rooms,guide,archive}.svg` | `24×24` 矢量双色 | `LobbyView.vue` KPI 指标卡、小房间与新手栏 | `[x]` 已实装 |

### 3.5.4 Neo 写实调查卷宗大厅资产（`client/public/assets/ui/dossier/`、`assets/fonts/`、`img/story/`）
完整视觉与排版规范参见 [`docs/neo_dossier_ui_design_system.md`](./neo_dossier_ui_design_system.md)。

| 资产类别 | 文件路径 (`client/public/...`) | 规格 / 用途 | 接入位置 | 状态 |
| :--- | :--- | :--- | :--- | :---: |
| **牛皮纸档案袋纹理** | `assets/ui/dossier/kraft_tile.webp` | `512×512` 无缝 WebP，档案袋底板与右上标签页底纹 | `neo.css`（`.neo-dossier-folder-back` / `-tab`） | `[x]` 已实装 |
| **暖色棉质档案纸纹理** | `assets/ui/dossier/paper_tile.webp` | `512×512` 无缝 WebP，调查报告纸页与名片底纹 | `neo.css`（`.neo-dossier-paper` / `-idcard`） | `[x]` 已实装 |
| **金龙徽记铅笔草稿水印** | `assets/ui/dossier/crimsong_pencil.webp` | 仅取 `crimsong.png` 上方龙虎图案的淡石墨侧涂草稿 | `AppShell.vue`（报告纸右下角 `330px` 乘算水印） | `[x]` 已实装 |
| **金龙通讯社原始徽记** | `img/story/crimsong.png` | 原版金龙通讯社龙虎徽记原图 | `client/public/img/story/` 随包分发归档 | `[x]` 已实装 |
| **风格化加拿大 Loonie 硬币** | `assets/ui/dossier/loonie_stylized.webp` | `184×184` 透明背景复古青铜金质感 1 加元硬币 | `AppShell.vue`（档案袋外左下角案头静物） | `[x]` 已实装 |
| **原版像素全量字体 (3)** | `assets/fonts/{VonwaonBitmap-16px,fusion-pixel-12px-proportional-zh_hans,fusion-pixel-10px-proportional-zh_hans}.woff2` | 完整 `.woff2` 像素刊头/时空帧字体 | `neo.css` `@font-face` | `[x]` 已实装 |
| **3D 方形便携雷达终端外框** | `assets/ui/dossier/radar_terminal_frame.webp` | `960×960` 透明中空 RGBA，立体重型枪灰军工雷达机身 | `StatusPagesView.vue`（`/map` 终端压纸面呈现） | `[x]` 已实装 |

### 3.5.3 P1 / P2 — 暂缓排期清单（留作后续迭代提醒）

> 以下资产本期按排期**暂缓绘制**，先以清晰文档留档提醒后续推进：

| 资产类别 | 规划路径 | 规划规格与数量 | 接入位置 | 优先级 / 状态 |
| :--- | :--- | :--- | :--- | :---: |
| **6 大基础社团纹章** | `client/public/assets/ui/clubs/club_{1..6}.png` | `128×128` 透明 PNG × 6（街头霸王/见敌必斩/黑衣组织/投系/拆弹专家/灵系） | 入场登记、头像旁徽章、技能树头部 | `[ ]` P1 暂缓（待做） |
| **社团技能槽图标** | `client/public/assets/ui/skills/{skillId}.png` | `64×64` 透明 PNG × ~24（`Shift/E/Z/X/C` 主动/位移/奥义 + 通用技能） | `NeoActionBar.vue` / 技能树卡片 | `[ ]` P1 暂缓（待做） |
| **气象系统微图标** | `client/public/assets/ui/weather/w_{id}.svg` | `24×24` 矢量 × 10（晴/多云/小雨/暴雨/浓雾/暴雪/雷暴/极光/辐射尘等） | `NeoRightDock.vue` 雷达区天气标签旁 | `[ ]` P1 暂缓（待做） |
| **自定义战斗准星 Sprite** | `client/public/assets/ui/cursors/reticle_{wg,wc,melee,wd}.png` | `64×64` 透明 PNG × 4 | `renderer.ts` 准星层 | `[ ]` P1 暂缓（待做） |
| **战局事件 / 结算横幅底纹** | `client/public/assets/ui/banners/banner_{win,dead,combo,duel,ruin}.png` | `720×120` 透明 PNG × 5 | 胜利/阵亡结算弹窗、连斗/死斗/破灭之诗横幅 | `[ ]` P2 暂缓（待做） |

---

## 4. 热替换接入规范
1. 将按尺寸规范做好的透明背景 PNG 放入上表对应 `client/public/assets/...` 路径；
2. 在 [`client/src/game/assets.ts`](../client/src/game/assets.ts) 的清单表中登记对应 URL；
3. 刷新前端或重新执行 `npm --prefix client run build` 即可生效，无需修改任何后端逻辑或碰撞参数。
