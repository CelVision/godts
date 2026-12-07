package engine

import (
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestPoemOfRuinLogicTreeAndConsoleSubPanel(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9701, "standard")
	pid := w.AddPlayerWithUser(301, "Breaker", "f_0.gif", 0)
	_ = w.AddPlayerWithUser(302, "Observer", "m_0.gif", 0)

	// 1. Before Poem of Ruin: ConsoleLocked == true & all console commands rejected & modem is no-op without consuming
	snapLocked, _, _ := w.BuildSnapshotFor(1, pid)
	if snapLocked.Self.ConsoleUnlocked || snapLocked.ConsoleAPI != 0 || snapLocked.ConsoleAPIMax != 0 {
		t.Fatalf("expected console locked initially with 0/0 channels, got unlocked=%v api=%d/%d",
			snapLocked.Self.ConsoleUnlocked, snapLocked.ConsoleAPI, snapLocked.ConsoleAPIMax)
	}
	prevW := w.Match.WeatherID
	w.ConsoleChangeWeather(pid, 10)
	if w.Match.WeatherID != prevW {
		t.Fatalf("expected locked ConsoleChangeWeather rejected")
	}
	w.ConsoleAreaControl(pid, "hack")
	if w.Match.Hacked {
		t.Fatalf("expected locked ConsoleAreaControl(hack) rejected")
	}
	w.ConsoleRadar(pid)
	if len(w.actors[pid].Player.RadarMarkers) != 0 {
		t.Fatalf("expected locked ConsoleRadar rejected")
	}
	modemSlot := putBagItem(w.actors[pid], 0, gd.NewItemBySpec(config.ItemSpec{Name: "调制解调器", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, modemSlot, 0, "")
	if w.actors[pid].Inventory[modemSlot-2].Name != "调制解调器" {
		t.Fatalf("expected 调制解调器 before unlock NOT to be consumed")
	}

	// Verify Map 0 starts with ground 煤气罐 in 35-map standard mode
	hasInitialCoal := false
	for _, gi := range w.zones[0].Items {
		if gi != nil && gi.Item.EffectiveOriginName() == "煤气罐" {
			hasInitialCoal = true
			break
		}
	}
	if !hasInitialCoal {
		t.Fatalf("expected Map 0 to spawn 煤气罐 initially")
	}

	// 2. Trigger Poem of Ruin -> check full logic tree
	poemSlot := putBagItem(w.actors[pid], 1, gd.TemplatesByName["破灭之诗"][0].NewInstance())
	w.UseBagSlotWithTarget(pid, poemSlot, 0, "")

	snapEvent, _, _ := w.BuildSnapshotFor(2, pid)
	if snapEvent.EventStory == nil || len(snapEvent.EventStory.Pages) != 6 {
		t.Fatalf("expected 6-page thiphase EventStory delivered in first snapshot, got %+v", snapEvent.EventStory)
	}
	if !snapEvent.Self.ConsoleUnlocked || snapEvent.ConsoleAPI != 3 || snapEvent.ConsoleAPIMax != 3 {
		t.Fatalf("expected console unlocked with 3/3 channels, got unlocked=%v %d/%d",
			snapEvent.Self.ConsoleUnlocked, snapEvent.ConsoleAPI, snapEvent.ConsoleAPIMax)
	}
	if snapEvent.WeatherID != 17 {
		t.Fatalf("expected weather 17 (极光), got %d", snapEvent.WeatherID)
	}
	// Second snapshot must clear one-shot EventStory
	snapNext, _, _ := w.BuildSnapshotFor(3, pid)
	if snapNext.EventStory != nil {
		t.Fatalf("expected EventStory cleared after one delivery")
	}

	// Ensure nocoal prevents 煤气罐 from re-spawning when stage advances
	w.AdminAdvanceRestriction()
	for _, gi := range w.zones[0].Items {
		if gi != nil && gi.Item.EffectiveOriginName() == "煤气罐" {
			t.Fatalf("expected nocoal flag to prevent Map 0 煤气罐 respawn on restriction advance")
		}
	}

	// 3. Weather control spends 1 channel; missing search spends 0; hitting search spends 1; radar spends 0
	w.ConsoleChangeWeather(pid, 6) // 雷雨
	if w.Match.WeatherID != 6 || w.Match.ConsoleAPI != 2 {
		t.Fatalf("expected weather=6 and ConsoleAPI=2, got weather=%d api=%d", w.Match.WeatherID, w.Match.ConsoleAPI)
	}
	w.ConsoleSearch(pid, 2, "不存在的目标名字XYZ", -1)
	if w.Match.ConsoleAPI != 2 {
		t.Fatalf("expected missed search not to consume channel, api=%d", w.Match.ConsoleAPI)
	}
	w.ConsoleSearch(pid, 2, "■", 4)
	if w.Match.ConsoleAPI != 1 || !strings.Contains(w.actors[pid].Player.ConsoleLastResult, "雏菊之丘") {
		t.Fatalf("expected hitting search for ■ to find 雏菊之丘 & spend 1 channel, api=%d res=%q",
			w.Match.ConsoleAPI, w.actors[pid].Player.ConsoleLastResult)
	}
	w.ConsoleRadar(pid)
	if w.Match.ConsoleAPI != 1 || len(w.actors[pid].Player.RadarMarkers) == 0 {
		t.Fatalf("expected ConsoleRadar free (api stays 1) and populates markers, api=%d len=%d",
			w.Match.ConsoleAPI, len(w.actors[pid].Player.RadarMarkers))
	}

	// 4. ConsoleAreaControl: hack (0 cost) after restriction cleared Hacked, addarea sets RestrictSec=5 (-1 cost)
	if w.Match.Hacked {
		t.Fatalf("expected restriction advance to reset Hacked to false")
	}
	w.ConsoleAreaControl(pid, "hack")
	if !w.Match.Hacked || w.Match.ConsoleAPI != 1 {
		t.Fatalf("expected ConsoleAreaControl(hack) free & sets Hacked=true, hacked=%v api=%d", w.Match.Hacked, w.Match.ConsoleAPI)
	}
	w.ConsoleAreaControl(pid, "addarea")
	if w.Match.RestrictSec != 5.0 || w.Match.ConsoleAPI != 0 {
		t.Fatalf("expected addarea to set RestrictSec=5 and api=0, sec=%v api=%d", w.Match.RestrictSec, w.Match.ConsoleAPI)
	}

	// 5. 0 channels blocks paid actions; 调制解调器 restores +1 channel; AdminAdvanceRestriction recovers +1 channel
	w.ConsoleChangeWeather(pid, 0)
	if w.Match.WeatherID != 6 {
		t.Fatalf("expected 0 channels to block ConsoleChangeWeather")
	}
	w.UseBagSlotWithTarget(pid, modemSlot, 0, "")
	if w.Match.ConsoleAPI != 1 || w.actors[pid].Inventory[modemSlot-2].Name != "" {
		t.Fatalf("expected 调制解调器 to restore api to 1 and consume itself, api=%d bag0=%+v",
			w.Match.ConsoleAPI, w.actors[pid].Inventory[modemSlot-2])
	}
	w.AdminAdvanceRestriction()
	if w.Match.ConsoleAPI != 2 {
		t.Fatalf("expected restriction advance to restore +1 channel (1 -> 2), got %d", w.Match.ConsoleAPI)
	}

	// 6. Extreme weather (14..18) preserves current weather when Poem of Ruin is cast
	w2 := NewSimWorldWithMode(gd, 9702, "standard")
	pid2 := w2.AddPlayerWithUser(303, "ExtWeather", "m_0.gif", 0)
	w2.Match.WeatherID = 14 // 离子暴
	p2Slot := putBagItem(w2.actors[pid2], 0, gd.TemplatesByName["破灭之诗"][0].NewInstance())
	w2.UseBagSlotWithTarget(pid2, p2Slot, 0, "")
	if w2.Match.WeatherID != 14 {
		t.Fatalf("expected 破灭之诗 to preserve pre-existing extreme weather 14, got %d", w2.Match.WeatherID)
	}
	// Terminal weather 18 guard on ConsoleChangeWeather
	w2.Match.WeatherID = 18
	apiBefore := w2.Match.ConsoleAPI
	w2.ConsoleChangeWeather(pid2, 0)
	if w2.Match.WeatherID != 18 || w2.Match.ConsoleAPI != apiBefore {
		t.Fatalf("expected weather 18 terminal freeze not to change weather or spend channel")
	}
}
