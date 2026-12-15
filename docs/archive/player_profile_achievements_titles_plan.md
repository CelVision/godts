# 玩家资料、成就图鉴与头衔系统（Profile / Achievements / Titles）实施规划（Plan）

> 本文档基于对旧版 `legacy/backend/`（`user.php`, `user_profile.php`, `gamedata/cache/achievement_1.php`, `gamedata/cache/titles_1.php`, `include/game/achievement.func.php`, `include/game/titles.func.php`）的完整考据，以及对当前 `server/`（Go 1.23 + SQLite WAL）与 `client/`（Vue 3 + TypeScript + PixiJS）架构的盘点，制定 **ACFUN 大逃杀 2D（dts2d）** 玩家资料、成就判定与头衔系统的分阶段落地规划。

---

## 一、旧版资料、成就与头衔系统考据

### 1.1 玩家资料与账号扩展字段（`user.php` + `user_profile.php`）

旧版将账号信息分为「**个人编辑页（`user.php`）**」和「**公开生涯档案页（`user_profile.php?playerID=...`）**」：

1. **基础与战备个性化设置**：
   - `username`、`password`（支持在资料页修改密码）、`gender`（默认性别）、`icon`（默认立绘头像，入场下一局生效）。
   - `motto`（口头禅）、`killmsg`（杀人宣言）、`lastword`（遗言），旧版在入场 `valid.php` 时默认从账号拉取并支持修改后回写。
   - `nick`（当前佩戴的头衔 ID）与 `nicksrev`（JSON 列表：`{"nicks": [0, ...]}`，记录已解锁头衔）。
   - `u_templateid`（界面视觉偏好，2D 版已由 `ProfileView.vue` 的 `classic`/`neo` 主题切换接管）。
2. **生涯统计与经济数值**：
   - `validgames`（累计参战局数）、`wingames`（历史优胜次数）、`winning_rate`（胜率 = `wingames / validgames`）。
   - `credits`（积分）与 `credits2`（切糕），通过结局胜利、成就完成与日常挑战获得。
3. **每日挑战（`daily`）**：
   - 虽名「每日挑战」，原版刷新冷却为 **`6 小时`（`$reset_daily_cd`）**。
   - 每次从 `daily` 池（601~610 共 10 题）随机抽取 **3 个不重复任务** 写入 `users.daily`（`{"st": timestamp, "ach": [id1, id2, id3]}`）；到期后玩家点击按钮重置旧每日进度并抽取新一轮 3 个任务。

---

### 1.2 成就体系全景与存储结构（`achievement_1.php`）

旧版成就使用紧凑 JSON `achrev` 存储：`achrev[achId] = { "l": 已完成阶段, "v": 进度值(整数或去重ID数组) }`。全量包含 **8 大常驻分类** + **1 个独立「合成日记」** + **6 个隐藏成就**：

| 分类 Key | 分类名 | 包含成就编号（旧版） | 计入总完成度 | 代表判定内容 |
|---|---|---|---|---|
| `daily` | 每日挑战 | `601..610`（共 10 项） | 否（每 6 小时重置进度） | 击杀 10 名 NPC、击杀 1 名活跃玩家、达成解禁/解离、开启死斗、击杀 10 名种火、毒杀/陷阱杀活跃玩家、凸眼鱼 20 尸、移动 PC 破禁、合成 KEY 弹、歌唱 1 次 |
| `end` | 结局成就 | `16, 17, 18, 34, 19, 100, 101, 102` | 是 | 最后幸存（1/5/20 次）、核爆全灭（1/7 次）、锁定解除（1/5/20 次）、独自逃脱（无队伍解禁/解离）、幻境解离、元素大师特殊解离等 |
| `hunt` | 猎人成就 | `2, 60..69` | 是 | 累计击杀活跃玩家、一局连斩/多杀、毒杀/陷阱击杀玩家、死斗模式击杀玩家等 |
| `battle` | 战斗成就 | `3, 56, 57, 27, 4, 13, 20..26, 255` | 是 | 累计击杀 NPC（10/100/1000）、种火、回声、推倒红暮/蓝凝、击破三女主二阶段与特定 Boss（虚子/水月/冴冴/四面/北京/yoshiko/吉祥物）、英灵殿全破 |
| `mixitem` | 合成成就 | `0, 14, 15, 49, 50, 51, 52` | 是 | KEY 系催泪弹、燃烧弹、生命弹（1/5/30 次），四季拼图、一发逆转、EX、光之创造神合成 |
| `explore` | 探索成就 | `31, 32, 33` + **隐藏成就 `103, 501..505`** | 是（隐藏成就完成后方显形） | 踩死/特殊死因、被陷阱反弹、`诅咒刀` 合成；隐藏含「围棋饼干+果酱存活」「翼人羽毛 7230+ 伤」「熊装 64 连击」「RF 高校全系击杀」「一击秒静流」「元素大师直出 GAMEOVER」 |
| `lifetime` | 生涯成就 | `29, 30, 53, 54, 55, 208, 600` | 是 | 美食补给、打钉子、磨刀石、针线包使用次数、套装收集（1/3/5 套）、累计完成每日挑战（1/10/100/1001 次） |
| `challenge` | 挑战成就 | `1, 28, 200..207` | 是 | 速通合成（KEY 弹/贤者/烈埋火）、25 分钟解禁、55 分钟解离、0 合成解禁/解离、0 杀小兵解禁、开启死斗、混沌伤害打满、承受百万一击 |
| `mixdiary` | 合成日记 | `35..48`（共 14 项） | **否**（独立图鉴切换页） | 记录历史上合成过的代表装备（`T-LINK念动冲拳`, `Azurewrath`, `Two Become One`, `迷你鲨`, `金色闪光`, `星尘龙`, `流星龙`, `超级球`, `莫洛托夫`, `BIUBIUBIU`, `Royal Flare`, `贤者之石`, `生命探测器`, `法式面包棍棒`） |

---

### 1.3 旧版 6 大成就判定钩子总结（`achievement.func.php`）

旧版将全部判定按游戏事件分散在 6 个入口函数中：

1. `check_mixitem_achievement_rev($nn, $item)`：道具合成/同调/元素合成完成瞬间判定（物品名精准匹配，支持快速开局内时间限制如 `200`/`201`/`1`）。
2. `check_end_achievement_rev($w, $m, $data)`：对局进入 `gameover` 时触发，根据 `winmode`（`2/3/5/7`）、同队成员共享名单、`gtime`（25 分钟/55 分钟速通）、局内辅助标记（是否使用过合成 `no_mix`、是否杀过小兵/种火 `no_minion`、是否单人无队）结算。
3. `check_battle_achievement_rev($pa, $pd)`：战斗/陷阱/毒药致死结算时触发，区分死斗状态、击杀者武器系别、被击杀 NPC 类型与姓名、武器/中毒/陷阱死因。
4. `check_item_achievement_rev($nn, $i, $ie, $is, $ik, $isk)`：道具使用瞬间触发（食物恢复类、打钉/磨刀/针线包强化类、移动 PC 黑客成功类、歌唱触发类、凸眼鱼一次吸收 ≥ 20 尸类、死斗激活类）。
5. `check_misc_achievement_rev(&$pa)`：特殊动作或受击状态回勾（借助局内临时字典 `clbpara.achvars` 计数并在回合末尾统一检查，例如连击 64 次、承受 100 万伤害、套装集齐数）。
6. `check_nums_achievement($nn, $aid, $anums)`：通用数值累加器，写入 `v` 并按每阶段阈值自动晋升 `l`、奖励头衔及积分切糕。

---

### 1.4 称号/头衔系统与入场奖励（`titles_1.php` + `titles.func.php`）

1. **头衔分级与表现**：
   - 共登记约 `0..120` 编号头衔 + 社区/除错纪念头衔（`6001..6002`, `7771..7776`）。
   - 样式按 6 档稀有度着色：`tgrey`（默认灰：`0 参展者`）、`tlime`（亮绿）、`tclan`（浅青）、`tmagenta`（洋红）、`torange`（橙红）、`minirainbow`（彩虹流光）。
   - 未获取头衔不出现在下拉菜单中；获得新头衔后存入用户 `nicksrev`，在个人资料和入场页可选佩戴，并在进行状况（`news`）、遗言/聊天、排行榜中以彩色角标展示。
2. **入场奖励（`$title_valid`）机制**：
   - 旧版约 16 个头衔附带开局入场修正（如 `0 参展者` 校服改「二次元漫展背包」、`5 越红者` 赠「红杀铁剑」、`19 美食家` 替换高级食品、`63 实用主义者` 全熟练 +25 与福袋、`14 赌玉狂魔` +3210 金钱但腿部替换为 `增殖之腿` 等）。
   - **2D 竞技公平性考量**：2D 是快节奏 11 区多人同场实时对抗，开局直接送高威力武器（如 `wepe=500` 核糖弹、`90` 寻星勇者）会破坏 0 禁节奏。**规划建议将头衔入场效果拆分为「外观角标（全模式）」+「轻量公平彩蛋/房间规则受控加成（仅在标准/娱乐模式或显式开启时生效）」**。

---

## 二、2D 实时架构下的设计方案

当前 `server/internal/store/schema.sql` 仅有 `users`、`matches`、`match_participants` 三张表，`client/src/views/ProfileView.vue` 的生涯战绩与成就图鉴处于「`- 局 / - 次 / 即将开放`」占位状态。我们设计如下前后端解耦方案：

### 2.1 数据库 Schema 扩展（SQLite WAL 增量迁移）

在 `server/internal/store/` 通过启动幂等 `ALTER TABLE` + `CREATE TABLE IF NOT EXISTS` 升级：

```sql
-- 1. users 表增量扩展（支持资料编辑、宣言记忆、积分与每日任务）
ALTER TABLE users ADD COLUMN gender TEXT NOT NULL DEFAULT 'f';
ALTER TABLE users ADD COLUMN motto TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN kill_msg TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_word TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN active_title_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN credits INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN credits2 INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN daily_json TEXT NOT NULL DEFAULT '';

-- 2. 用户成就进度表（每条成就独立一行，避免大 JSON 读写竞态）
CREATE TABLE IF NOT EXISTS user_achievements (
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ach_id        INTEGER NOT NULL,
    stage         INTEGER NOT NULL DEFAULT 0,   -- 已完成最高阶段 0..N
    progress_num  INTEGER NOT NULL DEFAULT 0,   -- 数值型进度
    progress_json TEXT NOT NULL DEFAULT '',     -- 去重集合型进度（如收集套装ID、击杀武器系集合）
    completed_at  DATETIME NULL,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, ach_id)
);

-- 3. 用户已解锁头衔表
CREATE TABLE IF NOT EXISTS user_titles (
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title_id    INTEGER NOT NULL,
    source      TEXT NOT NULL DEFAULT '',       -- e.g. "ach:4:2" / "default" / "admin"
    unlocked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, title_id)
);
```

### 2.2 数据驱动配置（`server/data/achievements.json` & `titles.json`）

用结构化 JSON 代替 PHP 的 3000 行 `switch/if`，由 `server/internal/config/loader.go` 启动校验并缓存：

- **`server/data/titles.json`**：
  ```json
  {
    "titles": [
      {
        "id": 0,
        "name": "参展者",
        "rarity": "grey",
        "flavor": "“参展者就是参加会展的人。你还记得自己是来参加动漫展的吧？”",
        "unlockDesc": "开局自带",
        "entryRewardDesc": "暂无（外观角标展示）",
        "entryRewardSpec": null
      }
    ]
  }
  ```
- **`server/data/achievements.json`**：每条成就定义 `id`, `category`, `hidden`, `daily`, `countInCompletion`, `stages`（每阶段 `name`, `desc`, `target`, `rewardTitleId`, `rewardCredits`, `rewardCredits2`）与声明式触发器 `trigger`：
  ```json
  {
    "id": 4,
    "category": "battle",
    "name": "推倒红暮",
    "trigger": { "event": "npc_kill", "npcNames": ["红暮", "红暮-自动托管"] },
    "stages": [
      { "target": 1, "name": "冒烟突火", "titleId": 0, "credits": 50, "credits2": 75 },
      { "target": 10, "name": "红杀将军", "titleId": 5, "credits": 0, "credits2": 0 }
    ]
  }
  ```

### 2.3 30Hz 无阻塞成就判定引擎（`AchievementEvaluator`）

严禁在 30Hz 仿真锁内同步执行 SQLite 写盘：

```
[SimWorld 30Hz 事件] ──(轻量 struct 入 channel)──> [Lobby/Store 异步 Worker goroutine]
   • npc_kill / player_kill                           1) 查询 user_achievements & daily 激活池
   • craft_item (配方ID/产物名)                        2) 累加 progress_num / 更新 progress_json
   • item_use (食品/修补/PC/歌唱/毒/陷阱)               3) 达到 stage.target => 事务写库 + 解锁头衔/发积分
   • match_end (endingType, team, duration,flags)     4) 通过 WS ServerToast 下发「成就解锁弹窗通知」
```

- **局内防作弊与状态标记**：在 `engine.PlayerRuntime` 内新增 `MatchFlags`（如 `CraftCount`, `MinionKills`, `WeaponKillsByType`, `CorpseAbsorbPeak`, `HitStreakByTarget`），避免因单帧重复事件刷次数；对非登录游客（`UserID <= 0`）自动跳过持久化。
- **每日任务联动**：当 `event` 同时匹配账号 `users.daily_json` 中当前激活的 3 个每日任务 ID 时，自动推进对应每日成就进度；当所有 3 个都完成或单个完成时触发 `600 生涯每日累计` 累加。

### 2.4 HTTP API 与前端契约

| 接口 | 说明 |
|---|---|
| `GET /api/profile/me` | 返回当前登录用户的档案、真实战绩统计（场次/胜率/总击杀/最高伤害/常用社团/近 10 场战绩）、已解锁头衔、成就进度与每日挑战倒计时 |
| `GET /api/profile/{username}` | 公开查看指定玩家的公开战绩、当前佩戴头衔、解锁成就图鉴与合成日记（不含隐私/密码） |
| `PUT /api/profile` | 保存昵称、头像、性别、当前佩戴 `activeTitleId`、口头禅/杀人宣言/遗言（及可选修改密码） |
| `POST /api/profile/daily/refresh` | 检验 `now >= nextRefreshAt`（6 小时 CD），刷新 3 项每日挑战并清空旧每日计数 |
| `GET /api/config/achievements` & `/api/config/titles` | 返回成就与头衔权威配置目录，用于图鉴渲染（未解锁隐藏成就后端脱敏隐藏） |

---

## 三、分阶段实施计划（Phase 1 ~ Phase 3）

### Phase 1：玩家资料全量补全 + 真实战绩统计 + 头衔基础架构
- **目标**：消除 `ProfileView.vue` 所有占位符，接通数据库持久化与云端个人宣言同步。
- **核心任务**：
  1. SQLite `schema.sql` 与迁移函数扩展 `users`（宣言、积分、切糕、性别、`active_title_id`）及 `user_titles` 表；`repository.go` 新增聚合查询（基于现有 `matches` + `match_participants` 统计出战、胜场、胜率、总击杀、最高输出、最常使用社团与最近战绩列表）。
  2. 新增 `GET /api/profile/me`、`GET /api/profile/{username}`、扩展 `PUT /api/profile` 支持佩戴已解锁头衔与保存宣言/密码。
  3. 改造 `EntryView.vue`：未修改草稿时自动预填账号云端保存的 `gender` / `motto` / `killMsg` / `lastWord`，入场后将玩家 `TitleName` / `TitleRarity` 写入 `ActorView` 与 `LogEventPayload`，在头顶/战况/排行榜（`/rank`, `/winner`, `/alive`）展示头衔角标。
  4. 升级 `ProfileView.vue`：顶部账号名片（佩戴头衔 + 性别/头像 + 积分/切糕）+ 「编辑资料（昵称/头像/头衔/宣言/改密）」标签页 + 「生涯战绩 & 近局记录」标签页 + 好友战绩查询入口（`/profile/:username`）。

### Phase 2：声明式成就引擎 + 6 小时每日挑战 + 2D 核心成就落地
- **目标**：落地不阻塞 30Hz 帧率的 `AchievementEvaluator`，覆盖 2D 当前已实装玩法的全部核心成就（约 30 项 + 10 项每日挑战）。
- **核心任务**：
  1. 编写 `server/data/titles.json` 与 `server/data/achievements.json`（优先纳入：`daily 601..610`、`battle` 击杀小兵/种火/红暮/蓝凝/三女主、`hunt` PvP 击杀、`mixitem` 核心武器合成、`explore/lifetime` 食品补给/强化磨刀/移动 PC 黑客/歌唱）。
  2. 在 `engine` 事件节点（击杀、合成、使用补给、唱歌、黑入、局末汇总）发出轻量 `GameEvent` 到异步 Worker；新解锁成就通过实时消息下发并在游戏画面右上角弹出轻量「成就达成」Toast。
  3. `ProfileView.vue` 新增「成就图鉴（8 大分类筛选 + 阶段进度条）」与「每日挑战（3 格卡片 + 6 小时刷新倒计时）」。

### Phase 3：结局联动成就 + 合成日记 + 隐藏彩蛋 + 平衡向头衔入场效果
- **目标**：与 `docs/victory_judge_and_endings_design.md`（[victory_judge_and_endings_design.md](../victory_judge_and_endings_design.md)）闭环，补全高阶成就与娱乐入场效果。
- **核心任务**：
  1. 待 `victory_judge` 接入 `end2/end3/end5/end7` 与 `duel` 后，接通结局成就（`16..19, 34, 202..207, 603, 604`）和合成日记（`35..48`）。
  2. 对照旧版隐藏成就（`501..505, 103`）接入对应物品/连击追踪标记，完成后在成就图鉴显形。
  3. 按房间规则（如非竞技快速房/标准房开关）渐进开放安全且有趣的头衔入场效果（如 `0 参展者` 漫展背包外壳、纯风味外观食品替换等），避免数值碾压破坏公平。

---

## 四、验收与测试规划
1. **数据迁移测试（`store/sqlite_test.go`）**：旧库启动自动迁移不报错、重复启动幂等、聚合战绩查询在 0 场/多场边界准确。
2. **异步判定单测（`lobby/achievement_test.go`）**：
   - 验证并发触发不会重复解锁同一成就阶段或双倍发放积分；
   - 验证 6 小时每日挑战刷新在 CD 内拒绝刷新、过期后清空旧每日进度并抽取 3 个不重复 ID；
   - 验证未解锁的隐藏成就在公开接口中默认屏蔽，完成后正常返回。
3. **前后端联调验证**：个人资料页编辑宣言与佩戴头衔保存后，刷新 `EntryView.vue` 自动带出，入场后在存活名单/进行状况/聊天频道可见新头衔与昵称样式。
