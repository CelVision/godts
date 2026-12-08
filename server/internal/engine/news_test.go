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
