package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestInvestigationReportDeathSpecTimelineAndVictoryIsolation(t *testing.T) {
	gd := loadLOSTestData(t)
	if len(gd.DeathReportsByID) < 30 {
		t.Fatalf("expected >= 30 death report specs in death_reports.json, got %d", len(gd.DeathReportsByID))
	}
	spec31 := lookupDeathSpec(gd, 31)
	if spec31 == nil || spec31.Title != "L5病发" || len(spec31.Comments) == 0 {
		t.Fatalf("expected state #31 L5病发 with 【Ｅ】/【Ｐ】 comments, got %+v", spec31)
	}
	if spec50 := lookupDeathSpec(gd, 50); spec50 == nil || spec50.Title != "成为乐子" {
		t.Fatalf("expected state #50 成为乐子, got %+v", spec50)
	}

	w := NewSimWorld(gd)
	w.SetMatchDBID(777)

	pid := w.AddPlayer("调查员甲", "f_0.gif", 2)
	p := w.actors[pid]
	if p == nil || p.Player == nil {
		t.Fatalf("player actor missing")
	}
	p.Player.UserID = 42
	p.Player.MaxDamage = 1482
	p.Player.DamageDealt = 4920
	p.Player.DamageTaken = 1605
	p.Player.PlayerKills = 1
	p.Equipment["arm"] = &config.ItemSpec{Name: "战术护腕", Kind: "DA", Effect: 18, Stack: 40}
	p.Equipment["offhand"] = &config.ItemSpec{Name: "副手短匕", Kind: "WK", Effect: 22, Stack: 35}

	w.recordNpcKillTierLocked(p, "minion")
	w.recordNpcKillTierLocked(p, "minion")
	w.recordNpcKillTierLocked(p, "hologram")
	w.recordNpcKillTierLocked(p, "artisan")
	w.recordNpcKillTierLocked(p, "boss")
	w.recordNpcKillTierLocked(p, "unknown_kind")

	w.newsFeed = append(w.newsFeed,
		MatchNewsEntry{Seq: 1, ElapsedSec: 12, NewsType: "newpc", Text: "「调查员甲」加入了游戏。"},
		MatchNewsEntry{Seq: 2, ElapsedSec: 88, NewsType: "damage", Text: "「无关路人」造成了 99 点伤害。"},
		MatchNewsEntry{Seq: 3, ElapsedSec: 120, NewsType: "death31", Text: "「调查员甲」因 L5病发 而死。"},
	)

	// Death report must carry stateCode=31, L5 narrative, E/P comments, arm+offhand, 5-tier NPC breakdown, and news timeline.
	p.Alive = false
	w.freezeDeathRecordLocked(p, 31, "", "", "下次不乱打药了")
	dv := w.buildDeathViewForLocked(p)
	if dv == nil || dv.Report == nil {
		t.Fatalf("expected death view and report")
	}
	rep := dv.Report
	if rep.Kind != "death" || rep.StateCode != 31 || dv.StateCode != 31 || rep.Headline != "L5病发" {
		t.Fatalf("unexpected death headline/code: dv=%d rep=%+v", dv.StateCode, rep)
	}
	if rep.MatchID != 0 {
		t.Fatalf("death report must not link DB matchId, got %d", rep.MatchID)
	}
	if len(rep.Comments) == 0 {
		t.Fatalf("expected 【Ｅ】/【Ｐ】 comments on death report")
	}
	if rep.NpcKills.Minion != 2 || rep.NpcKills.Hologram != 1 || rep.NpcKills.Artisan != 1 || rep.NpcKills.Boss != 1 || rep.NpcKills.Special != 1 || rep.NpcKills.Total != 6 {
		t.Fatalf("unexpected npc tier breakdown: %+v", rep.NpcKills)
	}
	if len(rep.Timeline) != 3 || !rep.Timeline[len(rep.Timeline)-1].IsFatal {
		t.Fatalf("expected 3 filtered news timeline entries with fatal tail, got %+v", rep.Timeline)
	}
	var hasArm, hasOffhand bool
	for _, eq := range rep.Equipment {
		if eq.Slot == "arm" && eq.Name == "战术护腕" {
			hasArm = true
		}
		if eq.Slot == "offhand" && eq.Name == "副手短匕" {
			hasOffhand = true
		}
	}
	if !hasArm || !hasOffhand {
		t.Fatalf("expected both arm and offhand slots in report equipment: %+v", rep.Equipment)
	}

	// Victory / END #7 dissolve reports must link MatchID, allow winner manifesto, and strictly omit E/P comments.
	p.Alive = true
	w.Match.Phase = MatchPhaseEnded
	w.Match.WinMode = 7
	w.Match.EndingType = "end7_chaos_dissolve"
	w.Match.EndingReason = "三颗光球在祭坛碎裂重组。"
	w.Match.WinnerIDs = []uint64{p.ID}
	w.Match.WinnerUserIDs = []int64{42}
	w.Match.WinnerNames = []string{p.Name}

	ev := w.buildEndingViewForLocked(p)
	if ev == nil || ev.Report == nil {
		t.Fatalf("expected ending view and report")
	}
	if ev.MatchID != 777 || ev.Report.MatchID != 777 {
		t.Fatalf("expected matchId=777 on ending view/report, got %d/%d", ev.MatchID, ev.Report.MatchID)
	}
	if ev.Report.Kind != "dissolve" || !ev.Report.CanEditManifesto {
		t.Fatalf("expected dissolve report with CanEditManifesto=true, got %+v", ev.Report)
	}
	if len(ev.Report.Comments) != 0 {
		t.Fatalf("non-death report must never include 【Ｅ】/【Ｐ】 comments: %+v", ev.Report.Comments)
	}
	winSnap := w.buildWinnerSnapshotLocked(p)
	if winSnap.MaxDamage != 1482 || winSnap.NpcKills.Total != 6 || winSnap.DamageTaken != 1605 || winSnap.PlayerKills != 1 {
		t.Fatalf("winner snapshot missing report stats: %+v", winSnap)
	}
}
