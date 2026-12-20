package engine

import (
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestRoomNewsExcludesTeamChatAndArchivesWinnerSnapshot(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261207, "quick")

	p1 := w.AddPlayerWithUser(101, "红暮挑战者", "f_2.gif", 2)
	p2 := w.AddPlayerWithUser(102, "路人甲", "m_1.gif", 1)

	w.SetPlayerDeclarations(p1, "一刀两断，不留遗憾！", "下次再来吧", "终究还是倒下了")
	w.SetPlayerTitle(p1, "红杀特工", "tmagenta")

	w.CreateTeam(p1, "Crimson", "123")
	w.SendChat(p1, "team", "SECRET_TEAM_PLAN_NEVER_LEAK")
	w.SendChat(p1, "public", "PUBLIC_HELLO_EVERYONE")

	w.mu.Lock()
	a1 := w.actors[p1]
	a2 := w.actors[p2]
	if a1 == nil || a2 == nil {
		w.mu.Unlock()
		t.Fatalf("expected both actors spawned")
	}
	wep := gd.NewItemBySpec(config.ItemSpec{
		Name:   "测试名刀·红月",
		Kind:   "WK",
		Effect: 240,
		Stack:  50,
		Flags:  []string{"N"},
	})
	_ = wep.Compile()
	a1.Equipment["weapon"] = &wep
	a1.Kills = 3
	a1.Player.DamageDealt = 880
	w.Match.HighDamage = 420
	w.Match.HighPlayer = a1.Name

	a2.HP = 0
	a2.Alive = false
	a2.Player.Eliminated = true
	w.Match.RestrictStage = 2
	w.Match.Phase = MatchPhaseCombo
	w.recountPlayersLocked()
	w.checkSurvivalEndingLocked()
	w.mu.Unlock()

	newsLast := w.ExportRoomNews(RoomSummary{ID: "room-test", Name: "测试快局"}, "last", 50)
	if len(newsLast.Events) < 2 {
		t.Fatalf("expected multiple match news entries, got %d", len(newsLast.Events))
	}
	for _, ev := range newsLast.Events {
		if strings.Contains(ev.Text, "SECRET_TEAM_PLAN_NEVER_LEAK") {
			t.Fatalf("team chat leaked into last news feed: %+v", ev)
		}
	}

	chatOnly := w.ExportRoomNews(RoomSummary{ID: "room-test"}, "chat", 50)
	sawPublicChat := false
	for _, ev := range chatOnly.Events {
		if strings.Contains(ev.Text, "SECRET_TEAM_PLAN_NEVER_LEAK") {
			t.Fatalf("team chat leaked into public chat feed: %+v", ev)
		}
		if ev.Channel == "chat_public" && strings.Contains(ev.Text, "PUBLIC_HELLO_EVERYONE") {
			sawPublicChat = true
		}
	}
	if !sawPublicChat {
		t.Fatalf("expected public chat message in off-field chat feed, got %+v", chatOnly.Events)
	}

	arch := w.ExportMatchArchiveSnapshot()
	if arch.HighDamage != 420 || arch.HighPlayer != "红暮挑战者" {
		t.Fatalf("unexpected high damage archive: dmg=%d player=%q", arch.HighDamage, arch.HighPlayer)
	}
	if arch.HighKills != 3 || arch.HighKillPlayer != "红暮挑战者" {
		t.Fatalf("unexpected high kills archive: kills=%d player=%q", arch.HighKills, arch.HighKillPlayer)
	}
	if len(arch.Winners) != 1 {
		t.Fatalf("expected 1 archived winner snapshot, got %d", len(arch.Winners))
	}
	win := arch.Winners[0]
	if win.Name != "红暮挑战者" || win.Motto != "一刀两断，不留遗憾！" || win.ActiveTitle != "红杀特工" || win.ActiveTitleCss != "tmagenta" {
		t.Fatalf("unexpected winner identity/motto archive: %+v", win)
	}
	if win.WeaponName != "测试名刀·红月" || win.WeaponEffect != 240 || len(win.Equipment) == 0 {
		t.Fatalf("unexpected winner equipment archive: %+v", win)
	}
	if len(arch.News) == 0 {
		t.Fatalf("expected archived match news timeline")
	}
	for _, ev := range arch.News {
		if strings.Contains(ev.Text, "SECRET_TEAM_PLAN_NEVER_LEAK") {
			t.Fatalf("team chat leaked into archived news log: %+v", ev)
		}
	}
}

func TestNewsLegacyParityNoLocationLeakAndReset(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261214, "quick")

	p1 := w.AddPlayerWithUser(201, "观测者一号", "f_1.gif", 2)
	p2 := w.AddPlayerWithUser(202, "目标乙", "m_2.gif", 1)
	w.SetPlayerDeclarations(p2, "宣言", "干掉一个", "绝不低头！")
	w.SendChat(p1, "public", "NO_LOCATION_LEAK_CHAT")

	// Craft, gem enhance, corpse sweep, poison non-fatal, and WK combat kill
	w.mu.Lock()
	a1 := w.actors[p1]
	a2 := w.actors[p2]
	if a1 == nil || a2 == nil {
		w.mu.Unlock()
		t.Fatalf("expected both players present")
	}
	spawnZone1 := ""
	if z := w.zones[a1.MapID]; z != nil {
		spawnZone1 = z.Meta.Name
	}

	// Simulate crafting news + corpse sweep + poison + combat kill
	mat1 := gd.NewItemBySpec(config.ItemSpec{Name: "水", Kind: "HS", Effect: 30, Stack: 1})
	mat2 := gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 30, Stack: 1})
	a1.Inventory = []config.ItemSpec{mat1, mat2}
	resSpec := gd.NewItemBySpec(config.ItemSpec{Name: "红暮便当", Kind: "HB", Effect: 120, Stack: 1})
	w.finalizeMixConsumeAndGrantLocked(a1, []int{2, 3}, config.MixCandidate{
		Type:   "normal",
		Result: resSpec,
	})

	fish := gd.NewItemBySpec(config.ItemSpec{Name: "凸眼鱼", Kind: "Y", Effect: 1, Stack: 1, BehaviorID: config.BehaviorUtilCorpseSweep})
	a1.Inventory = append(a1.Inventory, fish)
	w.useCorpseSweepLocked(a1, len(a1.Inventory)+1, &a1.Inventory[len(a1.Inventory)-1])

	wep := gd.NewItemBySpec(config.ItemSpec{Name: "太刀测试", Kind: "WK", Effect: 300, Stack: 30})
	_ = wep.Compile()
	a1.Equipment["weapon"] = &wep
	a1.StanceIdx = 1 // combat stance for deterministic fatal hit
	a2.MapID = a1.MapID
	a2.X, a2.Y = a1.X+1.0, a1.Y
	a2.HP = 1
	w.ResolveCombatHit(a1, a2, CombatOpts{})
	w.mu.Unlock()

	allNews := w.ExportRoomNewsFiltered(RoomSummary{ID: "room-test"}, RoomNewsQuery{Mode: "all"})
	if allNews.NewsNotice == "" || allNews.LatestSeq == 0 {
		t.Fatalf("expected NewsNotice and LatestSeq, got %+v", allNews)
	}
	if allNews.Counts["entry"] < 2 || allNews.Counts["item"] < 2 || allNews.Counts["kill"] < 1 {
		t.Fatalf("expected categorized counts populated, got %+v", allNews.Counts)
	}

	var sawNewPC, sawMix, sawSweep, sawDeath22 bool
	for _, ev := range allNews.Events {
		if ev.NewsType == "newpc" {
			sawNewPC = true
			if ev.MapID != 0 || ev.MapName != "" || (spawnZone1 != "" && strings.Contains(ev.Text, spawnZone1)) {
				t.Fatalf("entry news leaked player location: %+v (zone=%q)", ev, spawnZone1)
			}
		}
		if ev.NewsType == "itemmix" {
			sawMix = true
		}
		if ev.NewsType == "corpseclear" {
			sawSweep = true
		}
		if ev.NewsType == "death22" {
			sawDeath22 = true
			if ev.LastWord != "绝不低头！" || !strings.Contains(ev.Text, "绝不低头！") {
				t.Fatalf("expected inline lastword on death22 event: %+v", ev)
			}
		}
	}
	if !sawNewPC || !sawMix || !sawSweep || !sawDeath22 {
		t.Fatalf("missing expected legacy news types: newpc=%v itemmix=%v corpseclear=%v death22=%v", sawNewPC, sawMix, sawSweep, sawDeath22)
	}

	// Chat stream must not leak location
	chatNews := w.ExportRoomNewsFiltered(RoomSummary{ID: "room-test"}, RoomNewsQuery{Mode: "chat"})
	for _, ev := range chatNews.Events {
		if ev.Channel == "chat_public" && (ev.MapID != 0 || ev.MapName != "") {
			t.Fatalf("chat_public leaked mapId/mapName in news feed: %+v", ev)
		}
	}

	// Kind filtering + AfterSeq cursor
	itemOnly := w.ExportRoomNewsFiltered(RoomSummary{ID: "room-test"}, RoomNewsQuery{Mode: "last", Kind: "item"})
	if len(itemOnly.Events) < 2 {
		t.Fatalf("expected >=2 item news entries, got %d", len(itemOnly.Events))
	}
	afterLatest := w.ExportRoomNewsFiltered(RoomSummary{ID: "room-test"}, RoomNewsQuery{Mode: "last", AfterSeq: allNews.LatestSeq})
	if len(afterLatest.Events) != 0 {
		t.Fatalf("expected 0 events after latestSeq=%d, got %d", allNews.LatestSeq, len(afterLatest.Events))
	}

	// Match reset must clear stale news feed and reflect SetRoundNum
	w.SetRoundNum(2)
	w.AdminResetMatchFresh()
	resetSnap := w.ExportRoomNewsFiltered(RoomSummary{ID: "room-test", RoundNum: 2}, RoomNewsQuery{Mode: "all"})
	if len(resetSnap.Events) != 1 || resetSnap.Events[0].NewsType != "newroomgame" || !strings.Contains(resetSnap.Events[0].Text, "第 2 回") {
		t.Fatalf("expected reset news feed to contain only Round 2 opening line, got %+v", resetSnap.Events)
	}
}

func TestRoomSummaryExtraTelemetry(t *testing.T) {
	gd := loadInternalTestData(t)
	r := NewRoomFull("room-1", "公共大房间", "standard", "system", 0, true, 20261128, gd)
	w := r.Sim

	p1 := w.AddPlayerWithUser(301, "杀手一号", "f_0.gif", 2)
	victims := []uint64{
		w.AddPlayerWithUser(302, "甲", "m_0.gif", 1),
		w.AddPlayerWithUser(303, "乙", "m_1.gif", 1),
		w.AddPlayerWithUser(304, "丙", "m_2.gif", 1),
		w.AddPlayerWithUser(305, "丁", "m_3.gif", 1),
	}

	w.mu.Lock()
	a1 := w.actors[p1]
	wep := gd.NewItemBySpec(config.ItemSpec{Name: "测试名刀", Kind: "WK", Effect: 500, Stack: 50})
	_ = wep.Compile()
	a1.Equipment["weapon"] = &wep

	// Defeating a regular NPC must NOT increment TopPlayerKills.
	var regularNpc *Actor
	for _, npc := range w.actors {
		if npc != nil && npc.IsBot && !strings.Contains(npc.Name, "红暮") && npc.Alive {
			regularNpc = npc
			break
		}
	}
	if regularNpc != nil {
		regularNpc.MapID = a1.MapID
		regularNpc.X, regularNpc.Y = a1.X+1.0, a1.Y
		regularNpc.HP = 10
		w.ResolveCombatHit(a1, regularNpc, CombatOpts{})
	}
	if w.Match.TopPlayerKills != 0 {
		w.mu.Unlock()
		t.Fatalf("expected regular NPC kill not to increment TopPlayerKills, got %d", w.Match.TopPlayerKills)
	}

	// Kill 4 human players -> TopPlayerKills == 4.
	for _, vid := range victims {
		va := w.actors[vid]
		va.MapID = a1.MapID
		va.X, va.Y = a1.X+1.0, a1.Y
		va.HP = 10
		w.ResolveCombatHit(a1, va, CombatOpts{})
	}

	// Defeat 红暮-自动托管 (armored boss; give attacker endgame stats for the test hit).
	var redNpc *Actor
	for _, npc := range w.actors {
		if npc != nil && npc.IsBot && strings.Contains(npc.Name, "红暮") && npc.Alive {
			redNpc = npc
			break
		}
	}
	if redNpc == nil {
		w.mu.Unlock()
		t.Fatalf("expected 红暮 NPC spawned in room-1")
	}
	a1.BaseAtt = 50000
	a1.Proficiencies["WK"] = 5000
	a1.Equipment["weapon"].Effect = 50000
	redNpc.MapID = a1.MapID
	redNpc.X, redNpc.Y = a1.X+1.0, a1.Y
	redNpc.HP = 1
	res := w.ResolveCombatHit(a1, redNpc, CombatOpts{})
	if redNpc.Alive {
		w.mu.Unlock()
		t.Fatalf("expected 红暮 killed by endgame test strike, res=%+v hp=%d", res, redNpc.HP)
	}
	expectedWeatherID := w.Match.WeatherID
	w.mu.Unlock()

	sum := r.Summary()
	if sum.WeatherID != expectedWeatherID {
		t.Fatalf("expected Summary.WeatherID=%d, got %d", expectedWeatherID, sum.WeatherID)
	}
	if sum.TopPlayerKills != 4 || sum.TopPlayerKiller != "杀手一号" {
		t.Fatalf("expected TopPlayerKills=4 killer=杀手一号, got %d %q", sum.TopPlayerKills, sum.TopPlayerKiller)
	}
	if !sum.RedDefeated || sum.RedDefeatedBy != "杀手一号" || !strings.Contains(sum.RedDefeatedTarget, "红暮") || sum.RedDefeatedMap == "" {
		t.Fatalf("expected RedDefeated telemetry populated, got %+v", sum)
	}

	// Reset match clears PvP kill streak & 红暮 defeat telemetry.
	w.AdminResetMatchFresh()
	afterReset := r.Summary()
	if afterReset.TopPlayerKills != 0 || afterReset.TopPlayerKiller != "" || afterReset.RedDefeated || afterReset.RedDefeatedBy != "" {
		t.Fatalf("expected telemetry cleared on match reset, got %+v", afterReset)
	}
}

func TestNewsExtraHeadlinePriorityAndSeed(t *testing.T) {
	gd := loadInternalTestData(t)
	r := NewRoomFull("room-1", "公共大房间", "standard", "system", 0, true, 20261128, gd)
	w := r.Sim

	// Helper to fetch snapshot through the same ExportRoomNewsFiltered path used by /api/rooms/{id}/news.
	fetchExtra := func(nextStartSec float64) *RoomExtraHeadline {
		sum := r.Summary()
		if nextStartSec > 0 {
			sum.NextStartSec = nextStartSec
		}
		snap := w.ExportRoomNewsFiltered(sum, RoomNewsQuery{Mode: "last", Limit: 8})
		if snap.Extra == nil {
			t.Fatalf("expected Extra payload embedded in RoomNewsSnapshot")
		}
		return snap.Extra
	}

	// 1. 0禁 -> 简报
	w.mu.Lock()
	w.Match.WeatherID = 6 // 雷雨
	w.Match.RestrictStage = 0
	w.Match.Phase = MatchPhaseActive
	w.mu.Unlock()
	ex := fetchExtra(0)
	if ex.Stamp != "简报" || ex.StampTone != "brief" {
		t.Fatalf("expected 简报 on stage 0, got %+v", ex)
	}
	if ex.WeatherID != 6 || ex.WeatherName != "雷雨" || !strings.Contains(ex.SeedCode, "-Z0-W06-M") {
		t.Fatalf("unexpected weather/seed telemetry: %+v", ex)
	}

	// 2. 1禁 / 2禁 -> 号外
	w.mu.Lock()
	w.Match.RestrictStage = 1
	w.mu.Unlock()
	ex = fetchExtra(0)
	if ex.Stamp != "号外" || ex.StampTone != "extra" {
		t.Fatalf("expected 号外 on stage 1, got %+v", ex)
	}
	w.mu.Lock()
	w.Match.RestrictStage = 2
	w.mu.Unlock()
	ex = fetchExtra(0)
	if ex.Stamp != "号外" || ex.StampTone != "extra" {
		t.Fatalf("expected 号外 on stage 2, got %+v", ex)
	}

	// 3. 连斗继续 -> 急报 (when AlivePlayers > 0)
	p1 := w.AddPlayerWithUser(401, "连斗勇者", "f_0.gif", 2)
	_ = p1
	w.mu.Lock()
	w.Match.RestrictStage = 3
	w.Match.Phase = MatchPhaseCombo
	w.recountPlayersLocked()
	w.mu.Unlock()
	ex = fetchExtra(0)
	if ex.Stamp != "急报" || ex.StampTone != "urgent" {
		t.Fatalf("expected 急报 on ongoing combo, got %+v", ex)
	}

	// 4. TopPlayerKills == 3 must NOT trigger 震惊; TopPlayerKills == 4 MUST trigger 震惊 (overrides 急报/号外/简报)
	w.mu.Lock()
	w.Match.TopPlayerKills = 3
	w.Match.TopPlayerKiller = "连斗勇者"
	w.mu.Unlock()
	ex = fetchExtra(0)
	if ex.Stamp == "震惊" {
		t.Fatalf("did not expect 震惊 at exactly 3 PvP kills, got %+v", ex)
	}
	w.mu.Lock()
	w.Match.TopPlayerKills = 4
	w.mu.Unlock()
	ex = fetchExtra(0)
	if ex.Stamp != "震惊" || ex.StampTone != "shock" || !strings.Contains(ex.SeedCode, "-PK4") {
		t.Fatalf("expected 震惊 at 4 PvP kills, got %+v", ex)
	}

	// 5. RedDefeated == true triggers 重磅 (overrides 震惊 and 急报)
	w.mu.Lock()
	w.Match.RedDefeated = true
	w.Match.RedDefeatedBy = "破阵者"
	w.Match.RedDefeatedTarget = "红暮"
	w.Match.RedDefeatedMap = "无月之影"
	w.mu.Unlock()
	ex = fetchExtra(0)
	if ex.Stamp != "重磅" || ex.StampTone != "bombshell" || ex.FocusMapID != 0 || !strings.Contains(ex.SeedCode, "-M00-RD") {
		t.Fatalf("expected 重磅 overriding 震惊 & anchored on M00, got %+v", ex)
	}

	// 6. Ended with nextStart countdown -> 预告; ended without countdown -> 终局
	w.mu.Lock()
	w.Match.Phase = MatchPhaseEnded
	w.mu.Unlock()
	ex = fetchExtra(120)
	if ex.Stamp != "预告" || ex.StampTone != "preview" {
		t.Fatalf("expected 预告 when ended with nextStart countdown, got %+v", ex)
	}
	ex = fetchExtra(0)
	if ex.Stamp != "终局" || ex.StampTone != "ended" {
		t.Fatalf("expected 终局 when ended without nextStart countdown, got %+v", ex)
	}
}
