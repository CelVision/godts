package engine

import (
	"testing"

	"dts2d/internal/protocol"
)

func TestDialoguesLoadAndNpcCombatLastWordIsolation(t *testing.T) {
	gd := loadLOSTestData(t)
	if len(gd.NpcChatByKey) < 30 {
		t.Fatalf("expected >= 30 npcChat profiles in dialogues.json, got %d", len(gd.NpcChatByKey))
	}
	if prof := gd.NpcChatByKey["1:红暮"]; prof == nil || prof.Meet == "" || prof.Death == "" {
		t.Fatalf("expected 红暮 profile with meet and death lines, got %+v", prof)
	}
	if len(gd.Dialogues.EntryStories.LiangliangWelcome) == 0 ||
		len(gd.Dialogues.EntryStories.OpeningClassic) < 5 ||
		len(gd.Dialogues.EntryStories.OpeningModern) < 7 {
		t.Fatalf("expected complete entryStories in dialogues.json, got %+v", gd.Dialogues.EntryStories)
	}

	w := NewSimWorld(gd)
	w.Match.WeatherID = 2

	viewerID := w.AddPlayer("nearTester", "f_0.gif", 4)
	farID := w.AddPlayer("farObserver", "m_0.gif", 2)
	viewer := w.actors[viewerID]
	far := w.actors[farID]
	farMapID := 0
	for _, mid := range w.zoneOrder {
		if mid != 0 && w.zones[mid] != nil {
			farMapID = mid
			break
		}
	}
	if farMapID == 0 {
		t.Fatalf("expected an auxiliary zone in w.zoneOrder, got %v", w.zoneOrder)
	}
	viewer.MapID = 0
	far.MapID = farMapID
	w.zones[0].Obstacles = nil
	w.zones[farMapID].Obstacles = nil
	viewer.X, viewer.Y = 30.0, 30.0
	far.X, far.Y = 30.0, 30.0

	bossDef := gd.NPCsByID[1] // 红暮 (typeId=1)
	if bossDef == nil {
		t.Fatalf("expected NPC id 1 (红暮)")
	}
	boss := w.spawnNpcFromDef(0, bossDef, 31.5, 30.0)

	// 1. First hit triggers meet dialogue for local viewer only (not far player on map 1).
	w.ResolveCombatHit(viewer, boss, CombatOpts{WeaponKey: "WK", DmgMult: 1.0})
	snap1, logs1, ok := w.BuildSnapshotFor(1, viewerID)
	if !ok {
		t.Fatalf("BuildSnapshotFor viewer failed")
	}
	if len(snap1.Speeches) != 1 || snap1.Speeches[0].Kind != "meet" || snap1.Speeches[0].Speaker != "红暮" {
		t.Fatalf("expected 1 meet speech from 红暮, got %+v", snap1.Speeches)
	}
	foundLocalLog := false
	for _, lg := range logs1 {
		if lg.Channel == "dialogue" {
			foundLocalLog = true
		}
	}
	if !foundLocalLog {
		t.Fatalf("expected dialogue entry in local viewer logs, got %+v", logs1)
	}

	snapFar1, _, _ := w.BuildSnapshotFor(1, farID)
	if len(snapFar1.Speeches) != 0 {
		t.Fatalf("expected zero combat speech leaked to far map player, got %+v", snapFar1.Speeches)
	}

	// 2. Rapid follow-up hit within 10s cooldown must NOT spam another regular combat line.
	w.SimTimeSec += 1.0
	w.ResolveCombatHit(viewer, boss, CombatOpts{WeaponKey: "WK", DmgMult: 1.0})
	snap2, _, _ := w.BuildSnapshotFor(2, viewerID)
	if len(snap2.Speeches) != 0 {
		t.Fatalf("expected cooldown to suppress rapid follow-up speech, got %+v", snap2.Speeches)
	}

	// 3. Dropping below 50% HP triggers hurt line once immediately even inside cooldown window.
	boss.HP = boss.MaxHP/2 + 5
	w.ResolveCombatHit(viewer, boss, CombatOpts{WeaponKey: "WK", TrueDmg: 50, DmgMult: 1.0})
	snap3, _, _ := w.BuildSnapshotFor(3, viewerID)
	if len(snap3.Speeches) != 1 || snap3.Speeches[0].Kind != "combat" {
		t.Fatalf("expected half-HP defendHurt speech, got %+v", snap3.Speeches)
	}

	// 4. Lethal blow triggers boss global lastword to BOTH local viewer and far observer!
	boss.HP = 1
	w.ResolveCombatHit(viewer, boss, CombatOpts{WeaponKey: "WK", TrueDmg: 200, DmgMult: 1.0})
	snap4, _, _ := w.BuildSnapshotFor(4, viewerID)
	snapFar4, logsFar4, _ := w.BuildSnapshotFor(4, farID)
	if len(snap4.Speeches) == 0 || snap4.Speeches[0].Kind != "lastword" {
		t.Fatalf("expected lethal lastword speech for killer, got %+v", snap4.Speeches)
	}
	if len(snapFar4.Speeches) != 1 || snapFar4.Speeches[0].Kind != "lastword" || !snapFar4.Speeches[0].Global {
		t.Fatalf("expected global boss lastword speech for far observer, got %+v", snapFar4.Speeches)
	}
	foundGlobalBroadcast := false
	foundChatLastWord := false
	foundStoryChat := false
	for _, lg := range logsFar4 {
		if lg.Channel == "broadcast" && lg.Text != "" {
			foundGlobalBroadcast = true
		}
		if lg.Channel == "chat_lastword" && lg.Sender == "红暮" {
			foundChatLastWord = true
		}
		if lg.Channel == "chat_story" && lg.Text != "" {
			foundStoryChat = true
		}
	}
	if !foundGlobalBroadcast {
		t.Fatalf("expected global broadcast log on boss death, got %+v", logsFar4)
	}
	if !foundChatLastWord {
		t.Fatalf("expected chat_lastword broadcast to far observer on boss death, got %+v", logsFar4)
	}
	if !foundStoryChat {
		t.Fatalf("expected chat_story (rdown) broadcast on boss 红暮 death, got %+v", logsFar4)
	}

	// 5. Player killed with empty lastWord emits legacy "什么都没说就死去了" in chat_lastword.
	victimID := w.AddPlayer("silentVictim", "f_1.gif", 1)
	victim := w.actors[victimID]
	victim.MapID = 0
	victim.X, victim.Y = 30.8, 30.0
	victim.HP = 1
	w.ResolveCombatHit(viewer, victim, CombatOpts{WeaponKey: "WK", TrueDmg: 100, DmgMult: 1.0})
	_, logsFar5, _ := w.BuildSnapshotFor(5, farID)
	foundEmptyPlayerLW := false
	for _, lg := range logsFar5 {
		if lg.Channel == "chat_lastword" && lg.Sender == "silentVictim" && lg.Text != "" {
			foundEmptyPlayerLW = true
		}
	}
	if !foundEmptyPlayerLW {
		t.Fatalf("expected chat_lastword for silentVictim death in far logs, got %+v", logsFar5)
	}

	// 6. Advancing restriction stage emits both chat_system and chat_story.
	w.advanceRestrictionStageLocked(true)
	_, logsFar6, _ := w.BuildSnapshotFor(6, farID)
	hasSysChat, hasStoryChat := false, false
	for _, lg := range logsFar6 {
		if lg.Channel == "chat_system" {
			hasSysChat = true
		}
		if lg.Channel == "chat_story" {
			hasStoryChat = true
		}
	}
	if !hasSysChat || !hasStoryChat {
		t.Fatalf("expected chat_system and chat_story on restriction advance, got %+v", logsFar6)
	}
	_ = protocol.ActionAttack
}
