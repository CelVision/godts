# 道具、武器与射弹贴图生图及绑定规范（v2 权威版）

> 本文档是常磐大逃杀 2D（DTS-2D）全量道具、武器、防具、饰品与射弹贴图的唯一治理规范，约束美术生产、Neta 考据、角度校准、1 对 N 解耦绑定、反作弊伪装与开发者工坊检视流程。

---

## 一、三层解耦与 1 对 N 资产管理模型

### 1. 禁止复制贴图文件
全库 2,480 条模板中存在 285 个同名多 `templateId` 名称（多出 438 条变体，如 14 个不同威力的 `磨刀石`、8 个 `针线包`、53 组同名毒食物、28 个跨分域玩梗 `脸`）。**严禁为数值变体复制多份相同图片**。采用：

- **物理文件层**（`client/public/assets/`）：每个独立视觉外观只存 **1 份** `128×128` 透明 RGBA WebP：
  - `items/custom/weapons/<iconId>.webp`（双视图俯视件同目录后缀 `<iconId>_top.webp`）
  - `items/custom/armor/<iconId>.webp`
  - `items/custom/accessories/<iconId>.webp`
  - `items/custom/consumables/<iconId>.webp`
  - `items/custom/ammo_traps/<iconId>.webp`
  - `items/custom/special/<iconId>.webp`
  - `projectiles/<spriteKey>.webp`
- **权威注册表层**（`server/data/`，不污染玩法数值表）：
  - `server/data/item_icons.json`：维护 `iconId`、`asset`、`worldAsset`、`viewLayout`、`resolution`、`seriesId`、`npcOwnerIds`、`npcAvatarRef`、`netaSource`、`anglePolicy`、`expectedAngleDeg`、`measuredAngleDeg`、`calibratedDeg`、`angleStatus`、`spriteMeta` 与 **`templateIds[]`（1 对 N 主键数组）**。
  - `server/data/projectile_sprites.json`：维护射弹 `spriteKey`、`group`、`shape`、`asset`、`tintable`、`nativeAngle`、`scale`、`spinRadPerSec`、`tier`（A/B/C）与状态。
- **运行时加载与解析层**：
  - 服务端 `LoadAll()` 在解析地图/NPC/配方/商店/掉落池前水合 `ItemTemplate.IconID` → `ItemSpec.IconID`（强化改名、下毒等运行时变更自动保留 `IconID`）。
  - 前端解析链固定为：**`iconId` → `templateId` → 无冲突安全 `originName/name` → 现有 38 张大类旧图兜底**。
  - 38 张旧大类图继续开局预加载零延迟兜底；自定义 `128×128` WebP 通过 `Map<string, Texture>` 按需懒加载缓存，绝不拖慢首屏启动。

### 2. 命名规范
- **道具贴图 ID**：`ico_<domain>_<slug>_<hash6>`（全小写 ASCII + 下划线，URL 安全）
  - `<domain>`：`wep` / `arm` / `acc` / `con` / `amm` / `trp` / `itm` / `shared`
  - `<slug>`：简短语义英文/拼音标识（≤ 20 字符）
  - `<hash6>`：视觉归并键 6 位短哈希，确保全球唯一
- **射弹贴图 ID**：`proj_<group>_<shape>`（例如 `proj_wb_arrow_fire`、`proj_wg_bullet`、`proj_wf_amulet`、`proj_wf_yinyang`）

### 3. 跨分域同名与毒补给反作弊铁律
- **跨分域同名（26 个名称）**：玩梗同外观型（如 `脸`、`寂寞`、`[数据删除]`、`节操`、`鲷鱼烧`）可显式共用 1 个 `iconId`；同名但**部位造型不同**（如 `天神的荣光` 头/身/腕/足/饰、`◆残火` 护臂与种火素材）须分别建 `iconId` 并归入同一 `seriesId` 锁风。
- **毒补给伪装铁律**：`consumables.json` 中凡与正常补给（`HH/HS/HB/HR/HM/HT`）精确同名的有毒补给（`PH/PS/PB/PR/PM/PT/PH2/PB2/PS2`），**必须绑定完全相同的 `iconId`**；由纯函数 `JudgeValidateItemIconsManifest` 在 `ValidateCatalogStrict` 中强校验拦截。
- **暗影隐藏掉落物防泄密**：快照中经 `JudgeHiddenItemDisplayName` 遮蔽的未识别掉落物严禁附带 `iconId` 与 `templateId`。

---

## 二、Neta 考据、同系列锁风与 NPC 套装参考规则

1. **三步视觉考据法**：
   - 先查知识库识别明确 ACG/军武/梗来源；
   - 凡冷门设定、角色装备配色、现实器械不确定的，**强制先用 `search_web` 查证原设描述与配色**，整理出结构化 `visualSpec` 后再写 Prompt；
   - 允许不同 Neta 之间保留自然画风差异，但**同系列功能/套装道具强制锁风**。
2. **强制同系列锁风核心清单**：
   - 异常状态解药 `C*`（`麻痹药剂 / 解冻药水 / 解毒剂 / 烧伤药剂 / 清醒药剂 / 全恢复药剂`）：统一药瓶、瓶塞与贴纸版式，以药液主色和微徽记区分；
   - 属性强化剂 `M*`：`【xx强化剂】` 试管组、`冴月麟的生日蛋糕` 6 色同模组、`攻击/防御之源` 与 `勇气/防卫数据` 成对组；
   - 技能书籍 `V*`：`xx系指南/速成书` 统一版式与系色；具名 Neta 书按各自原典特色装帧；
   - 种火与数据 `🎆*`（28 件）：4 色主轴 + 符号阶梯发光复杂度递进；
   - 箭矢与弹药 `GA / GB*`、套装防具、`EW/ER/EE` 电子装置、`ss` 歌卡、`p*` 补给礼盒。
3. **NPC 装备套装头像双参考规则**：
   - 针对 `npcs.json` 中单 NPC 专属装备，强制读取归属 NPC 头像 `client/public/img/n_<id>.gif`（脚本自动提取第 0 帧转 RGBA PNG）与 `aiProfile.description` 作为风格与 Neta 源。
   - **两波并发锁风**：
     - **Wave 1（锚点件）**：参考 `n_<id>.png` 生成胸甲 `DB` + 专属武器 `W*`；
     - **Wave 2（整套并发）**：同一并发批次同时引用 `n_<id>.png` + Wave 1 胸甲母本（网关不支持多图字段时自动合成无字左右参考板 `[NPC头像 | 母本件]`），出齐 `DH / DA / DF / A`。
   - **防人物污染红线**：Prompt 必须声明 `isolated standalone equipment icon only, NO character, NO face, NO mannequin, NO body`；目视发现人物脸/身体混入一律打回重抽。
   - 多 NPC 共享制服（如 `SSS战队校服` 套、`全息幻象的虚拟制服` 套）归入统一 `seriesId`，不按单个角色重复覆写。

---

## 三、生成模式分级与双视图投影方案

终产物统一导出 **`128×128` 透明 RGBA WebP**（`quality=92, method=6`），源文件由 Kedaya `gpt-image-2.6-sunburst`（`1024×1024`, `--background transparent`）直出：

| 资产大类 | 视图布局 | 说明 |
| --- | --- | --- |
| **射系 `WG` / 重火器 `WJ` / 含枪复合 `WGK/WDG`** | **`dual_side_top`（上下 2×1）** | `1024×1024` 水平中线切分：上半格 `asset` 易读侧视图（`0°` 枪口朝右）用于 UI 与地面；下半格 `worldAsset` 正俯视图（`0°` 枪口朝右）用于战场俯视持枪 |
| **弓系 `WB`** | **`dual_side_top`（上下 2×1）** | 上半格斜 `-45°` 带箭图标（UI），下半格正俯视无箭弓身（战场叠加实际装填箭矢） |
| **近战 `WK` / 钝器 `WP` / 投掷 `WC`** | **`solo`（单图 `-45°`）** | 刀剑真俯视图只剩细线缺乏辨识度，俯视角动作游戏统一用侧视图旋转挥砍/投掷 |
| **爆系 `WD` / 灵系 `WF` / 防具 / 饰品** | **`solo`（单图正视或微 3/4）** | 地雷微 3/4 俯斜兼顾背包与地面部署；防具/饰品正面饱满呈现 |
| **补给 / 药剂 / 特殊 / 素材 / 弹药陷阱** | **`grid_2x2`（4 件拼盘）** | 4 象限布局，禁止任何网格线/边框/文字/投影，中线 `±12px` 全透明零粘连 |
| **弓 / 射 / 灵系射弹** | **`grid_2x2`（4 件拼盘）** | 有向射弹一律弹头水平朝右 `0°`；多色灵弹使用纯白高亮基底配合运行期 `tint` 复色 |

---

## 四、角度校对与自动旋正闭环

| 类别 | `anglePolicy` | 期望角度 | 允许容差 | 自动修正阈值 |
| --- | --- | --- | --- | --- |
| 近战 `WK/WP`、弓 UI、长条投掷 `WC` | `diag_45` | `-45°`（柄左下 → 尖右上） | `±12°` | 偏差 `12°~30°` 时在 `1024×1024` 源图无损旋正并记录 `calibratedDeg`；`>30°` 或反向则重抽 |
| 枪械/重火器（侧视+俯视） | `horiz_0` | `0°`（枪托左 → 枪口朝右） | `±8°` | 偏差 `8°~25°` 时无损旋正；枪口朝左或 `>25°` 重抽 |
| 有向射弹（箭/子弹/飞刀/针/晶锥） | `horiz_0` | `0°`（弹头朝右） | `±5°` | 偏差 `5°~22°` 时无损旋正；反向重抽 |
| 拳套、软鞭、爪、地雷、灵球、符纸、防具、饰品、道具 | `exempt` | — | — | 免角度拦截，仅做透明边缘/占位比 QA |

---

## 五、射弹与灵系 26 种 `barrage.shape` 分级规则

- **爆系 `WD` 地雷**：直接复用武器自身贴图渲染于地面（叠加武装光环与未武装倒计时弧）。
- **投系 `WC` 武器**：直接复用武器自身贴图做飞行/旋转射弹（保留抛物线高度抬升、阴影与落点预警圈）。
- **弓系 `WB` / 射系 `WG`/`WJ`**：通用箭 + 4 种 `GA` 属性箭（火/蓄能/毒/爆裂）、子弹、弹丸、炮弹、气雾、光能弹；激光保持程序化光束。
- **灵系 `WF` 三级分类与「不勉强」熔断**：
  - **A 级（17 种具象形态，优先拼盘生图）**：`amulet`、`yinyang`（不 tint）、`knife`、`needle`、`star`、`snowflake`、`leaf`、`umbrella`（不 tint）、`fish`、`scroll`、`ring`、`diamond_bolt`、`double_tip`、`rice`、`bubble`、`droplet`、`talisman`（默认兜底）。
  - **B 级（6 种发光体/动态体，试画评估）**：`orb`、`orb_trail`、`wisp`、`square_spin`、`swirl`、`serpent`。实机暗场观感若不如程序化灵动，立即保留程序化或「头图+程序化尾迹」混排。
  - **C 级（4 种光束/地波，保留程序化 VFX）**：`beam`、`slash_beam`、`spear_beam`、`ground_wave`。

---

## 六、QA 门禁与开发者工坊检视流程

每批生成自动执行：四角全透明检查（防假透明）、拼盘安全带零跨越检查（防粘连）、有效像素占比 `10%~85%` 检查、角度检测/旋正记录、毒食物同 `iconId` 断言，并合成 Contact Sheet 人工视觉验收后方可写入清单。

开发者工坊提供 **「表格化物品全列表图鉴阅读器」**（支持 6 分域完整分页、NPC 头像筛选、贴图进度统计、射弹图鉴子表及 `tint` 试色）与 **`128×128` 角度/双视图检视弹窗**（叠加 `-45°`/`0°` 基准轴线与锚点十字线）。

### 分阶段推进节奏
1. **阶段 1**：底座与协议（`item_icons.json` / `projectile_sprites.json`、纯函数校验、协议 `iconId`/`spriteKey` 透传、前端懒加载与渲染通道、开发者工坊全表图鉴阅读器）。
2. **阶段 2（小规模试产）**：红暮 6 格 NPC 双参考套装（含双视图加农炮）、复合弓双视图、4 把独立 Neta 武器、1 组解药 2×2、1 组 1 对 N + 毒伪装 2×2、3 张射弹 2×2，产出 Contact Sheet 验收。
3. **阶段 3（全量分批）**：按「射弹 → 补给/药剂/弹药陷阱 → 特殊/素材 → 武器 → 防具/饰品」分批生产并逐批验收。
