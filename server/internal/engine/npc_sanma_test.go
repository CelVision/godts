package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestT91DisguiseRevealFleeAndSummonsSanmaTK(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(951, "t91_hunter", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	p := w.actors[pID]
	p.MapID = 0
	p.X, p.Y = 40.0, 40.0
	p.StanceIdx = 1
	p.IsStealthing = false

	defs91 := w.npcDefsByType(91)
	if len(defs91) == 0 {
		t.Fatalf("expected type 91 NPC definition in npcs.json")
	}
	t91 := w.spawnNpcFromDef(0, defs91[0], 42.0, 40.0)

	// 1. Before being hit, T91 hides its real name behind a regular 数据残影-A/B/C/D disguise.
	vBefore := w.toActorViewFor(p, t91, false)
	if vBefore.Name == t91.Name || !strings.HasPrefix(vBefore.Name, "数据残影-") {
		t.Fatalf("expected T91 name to be disguised before hit, got %q (real=%q)", vBefore.Name, t91.Name)
	}

	// 2. Hit reveals true name, sets flee state at 60% player move speed, and clears aggro.
	w.provokeNpcLocked(t91, p)
	vAfter := w.toActorViewFor(p, t91, false)
	if vAfter.Name != "数据残影-？？？" {
		t.Fatalf("expected T91 real name revealed after hit, got %q", vAfter.Name)
	}
	if t91.NPC.State != NPCStateFlee || t91.NPC.AggroTargetID != 0 {
		t.Fatalf("expected T91 to enter flee without aggroing, got state=%q target=%d", t91.NPC.State, t91.NPC.AggroTargetID)
	}
	if math.Abs(t91.SpeedMult-0.60) > 1e-6 {
		t.Fatalf("expected T91 flee SpeedMult=0.60, got %v", t91.SpeedMult)
	}

	w.driveBot(t91)
	if t91.LastInput.MoveX <= 0 {
		t.Fatalf("expected T91 to flee away (+X) from attacker to its west, got move=(%v,%v)", t91.LastInput.MoveX, t91.LastInput.MoveY)
	}

	// 3. Killing T91 summons 【SANMA_TK】 (type 15) in standby and sets sanmaact=true.
	t91.HP = 0
	w.resolveActorFatalLocked(ActorFatalRequest{
		Target:    t91,
		Killer:    p,
		Cause:     "combat",
		DeathCode: "death20",
		NewsBody:  "击杀了伪装体",
		GrantKill: true,
	})
	if act, _ := w.Match.Vars["sanmaact"].(bool); !act {
		t.Fatalf("expected Match.Vars[sanmaact]=true after killing T91")
	}
	sanma := w.findLiveSanmaLocked()
	if sanma == nil {
		t.Fatalf("expected live 【SANMA_TK】 spawned after killing T91")
	}
	if sanma.NPC.State != NPCStateIdle {
		t.Fatalf("expected freshly summoned 【SANMA_TK】 to start in idle standby, got %q", sanma.NPC.State)
	}

	// 4. Standby blocks immediate chase; once elapsed, high-RP player triggers relocation & combat.
	sanma.NPC.CustomVars["sanmaStandby"] = 0.0
	sanma.NPC.CustomVars["sanmaTimer"] = 0.0
	sanma.NPC.CustomVars["sanmaRelocateCD"] = 0.0
	p.RP = 120
	p.Kills = 2
	p.Player.SurvivalSec = 30.0
	targetMap := p.MapID
	if targetMap == sanma.MapID || w.zones[targetMap] == nil || w.zones[targetMap].Meta.Restricted {
		for _, mid := range w.zoneOrder {
			if z := w.zones[mid]; z != nil && !z.Meta.Restricted && mid != sanma.MapID {
				p.MapID = mid
				targetMap = mid
				break
			}
		}
	}
	w.stepSanmaAILocked(sanma, Dt)
	if sanma.MapID != targetMap {
		t.Fatalf("expected 【SANMA_TK】 to relocate to high-RP target map %d (restricted=%v), stayed on %d", targetMap, w.zones[targetMap].Meta.Restricted, sanma.MapID)
	}
	if sanma.NPC.State != NPCStateAlert {
		t.Fatalf("expected 【SANMA_TK】 to enter alert toward target coord after relocate, got %q", sanma.NPC.State)
	}

	// 5. Self-cure triggers below 75% HP.
	sanma.HP = sanma.MaxHP / 2
	sanma.NPC.CustomVars["sanmaCureCD"] = 0.0
	w.stepSanmaAILocked(sanma, Dt)
	if sanma.HP < sanma.MaxHP {
		t.Fatalf("expected 【SANMA_TK】 to heal back to full HP when <=75%%, got %d/%d", sanma.HP, sanma.MaxHP)
	}

	// 6. Innocent low-RP player triggers avoidance when alone nearby.
	sanma.NPC.AggroTargetID = 0
	sanma.NPC.CustomVars["sanmaTimer"] = 0.0
	sanma.NPC.CustomVars["sanmaRelocateCD"] = 0.0
	p.RP = 5
	p.Kills = 0
	p.X, p.Y = sanma.X+2.0, sanma.Y
	oldMap := sanma.MapID
	w.stepSanmaAILocked(sanma, Dt)
	if sanma.MapID == oldMap {
		t.Fatalf("expected 【SANMA_TK】 to relocate away from low-RP innocent player on map %d", oldMap)
	}

	// 7. Chat keyword query reports ground item location.
	queryMap := w.zoneOrder[0]
	w.zones[queryMap].Items[99001] = &GroundItem{
		ID:   99001,
		X:    10,
		Y:    10,
		Item: config.ItemSpec{Name: "《小黄的草帽》", Kind: "DH"},
	}
	prevLogs := len(w.logs[pID])
	w.handleSanmaChatQueryLocked("请问静流小黄的草帽在哪里？")
	foundReply := false
	for _, ev := range w.logs[pID][prevLogs:] {
		if ev.Sender == "【SANMA_TK】" && strings.Contains(ev.Text, "《小黄的草帽》") && strings.Contains(ev.Text, w.zones[queryMap].Meta.Name) {
			foundReply = true
			break
		}
	}
	if !foundReply {
		t.Fatalf("expected 【SANMA_TK】 chat reply with 《小黄的草帽》 map location, logs=%+v", w.logs[pID][prevLogs:])
	}

	// 8. Killing 【SANMA_TK】 sets sanmadead=true.
	sanma.HP = 0
	w.resolveActorFatalLocked(ActorFatalRequest{
		Target:    sanma,
		Killer:    p,
		Cause:     "combat",
		DeathCode: "death20",
		NewsBody:  "击杀静流",
		GrantKill: true,
	})
	if dead, _ := w.Match.Vars["sanmadead"].(bool); !dead {
		t.Fatalf("expected Match.Vars[sanmadead]=true after killing 【SANMA_TK】")
	}
}
