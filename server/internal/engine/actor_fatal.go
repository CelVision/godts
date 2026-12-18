package engine

import (
	"fmt"
	"strings"
)

// ActorFatalRequest describes a lethal event handled by the unified death/evolution pipeline.
type ActorFatalRequest struct {
	Target          *Actor
	Killer          *Actor
	Cause           string // "combat" | "trap"
	DeathCode       string // "death20".."death29", "death27", "death13"
	NewsBody        string // formatted message before killer KillMsg and victim LastWord suffix
	NoKillerNews    string // optional message when Killer is nil (before LastWord suffix)
	KillLogText     string // optional combat log pushed to Killer (if human)
	VictimLog       string // optional combat log pushed to Target (if human and not demo-respawned)
	GrantKill       bool
	TrapName        string // if set with Cause == "trap", awards legacy kill EXP and logs it
	SkipDemoRespawn bool
}

// resolveActorFatalLocked runs the single authoritative fatal transition:
// evolution interception BEFORE corpse/kill accounting -> death mark -> corpse -> news/EXP/RP/events ->
// kill & last-word speech -> story hooks (rdown/bdown) -> demo respawn or actor removal.
// Returns evolved=true when Target transformed into a new phase instead of dying.
func (w *SimWorld) resolveActorFatalLocked(req ActorFatalRequest) (evolved bool) {
	target := req.Target
	if target == nil {
		return false
	}
	killer := req.Killer
	killerName := ""
	if killer != nil {
		killerName = killer.Name
	}

	// 0. Courier vanish-drop NPCs (T99) turn into white smoke without corpse/kill accounting.
	if target.IsBot && target.NPC != nil && w.resolveActorAIProfile(target).Combat.VanishDropOnHit {
		w.handleCourierSmokeDropOnHitLocked(target, killer)
		return false
	}

	// 1. Phase/evolution interception MUST happen before corpse spawn, kill credit, news, or deletion.
	if target.IsBot && w.tryEvolveHeroineWithKiller(target, killerName) {
		w.provokeNpcLocked(target, killer)
		return true
	}

	// 2. Mark dead and spawn corpse with equipment/inventory/money.
	target.HP = 0
	target.Alive = false
	if target.Player != nil {
		target.Player.Eliminated = true
	}
	w.zoneIndexDirty = true
	w.spawnCorpseLocked(target)
	w.clearAllNpcAggroLocked(target.ID)

	lw, lwSuffix := w.actorLastWordLocked(target)

	// 3. Kill credit, EXP/RP, news broadcast, logs, and achievement events.
	if killer != nil && req.GrantKill {
		killer.Kills++
		if req.Cause == "trap" && !killer.IsBot {
			expGain := calcLegacyKillExp(killer.Level, target.Level)
			killer.Exp += expGain
			w.checkLevelUpLocked(killer)
			w.pushLog(killer.ID, "combat", fmt.Sprintf("你的陷阱「%s」击杀了「%s」（+%d 经验）！", req.TrapName, target.Name, expGain))
		}
		msg := req.NewsBody
		if killer.Player != nil && killer.Player.KillMsg != "" {
			msg += fmt.Sprintf(" —— %s：「%s」", killer.Name, killer.Player.KillMsg)
		} else if killer.IsBot {
			if npcKill := w.lookupNpcKillMsgLocked(killer); npcKill != "" {
				msg += fmt.Sprintf(" —— %s：「%s」", killer.Name, npcKill)
			}
		}
		w.broadcastTypedNewsLocked(req.DeathCode, "kill", msg+lwSuffix, lw)
		if req.KillLogText != "" && !killer.IsBot {
			w.pushLog(killer.ID, "combat", req.KillLogText)
		}
		if !killer.IsBot && killer.Player != nil {
			w.applyKillRPLocked(killer, target)
			if target.IsBot {
				w.recordRedDefeatLocked(killer, target)
				if target.NpcType == 90 || target.NpcType == 91 || target.NpcType == 92 {
					killer.Player.KilledMinionOrSeed = true
				}
				w.emitGameEventLocked(GameEvent{
					Type:          GameEventNPCKill,
					UserID:        killer.Player.UserID,
					ActorID:       killer.ID,
					Name:          killer.Name,
					TeamID:        killer.TeamID,
					TargetName:    target.Name,
					TargetNpcType: target.NpcType,
					TargetTier:    target.Tier,
					KillCause:     req.Cause,
				})
			} else if target.ID != killer.ID {
				w.recordPlayerPvPKillLocked(killer)
				var tgtUID int64
				var tgtPK, tgtPC, tgtW, tgtPoem bool
				var tgtJoin float64
				if target.Player != nil {
					tgtUID = target.Player.UserID
					tgtPK = target.Player.HasPlayerKill
					tgtPC = target.Player.UsedMobilePC
					tgtW = target.Player.ChangedWeather
					tgtPoem = target.Player.UsedPoemOfRuin
					tgtJoin = target.Player.JoinSimSec
				}
				killer.Player.HasPlayerKill = true
				w.emitGameEventLocked(GameEvent{
					Type:                 GameEventPlayerKill,
					UserID:               killer.Player.UserID,
					ActorID:              killer.ID,
					Name:                 killer.Name,
					TeamID:               killer.TeamID,
					TargetUserID:         tgtUID,
					TargetName:           target.Name,
					TargetHasPlayerKill:  tgtPK,
					TargetUsedMobilePC:   tgtPC,
					TargetChangedWeather: tgtW,
					TargetUsedPoemOfRuin: tgtPoem,
					KillerJoinSimSec:     killer.Player.JoinSimSec,
					TargetJoinSimSec:     tgtJoin,
					InDuelPhase:          w.Match.Phase == MatchPhaseDuel,
					KillCause:            req.Cause,
				})
			}
		}
	} else {
		msg := req.NoKillerNews
		if msg == "" {
			msg = req.NewsBody
		}
		if msg == "" {
			msg = fmt.Sprintf("【阵亡播报】%s 因意外事故倒在了战场中。", target.Name)
		}
		w.broadcastTypedNewsLocked(req.DeathCode, "kill", msg+lwSuffix, lw)
	}

	// 4. Dialogue & boss defeat story triggers (shared across combat and trap kills).
	w.triggerKillAndLastWordSpeechLocked(killer, target)
	if target.IsBot {
		w.onNpcKilledSpecialLocked(target, killer)
		if killer != nil && !killer.IsBot && target.Tier != "minion" {
			w.recordSanmaIntelLocked(killer, target.MapID, target.X, target.Y)
		}
		if strings.Contains(target.Name, "红暮") {
			w.Match.SetVar("rdown", true)
			w.storyPutChatLocked("rdown")
		} else if strings.Contains(target.Name, "蓝凝") {
			w.Match.SetVar("bdown", true)
			w.storyPutChatLocked("bdown")
		}
		delete(w.actors, target.ID)
		w.zoneIndexDirty = true
		w.recountPlayersLocked()
		return false
	}
	if killer != nil && !killer.IsBot {
		w.recordSanmaIntelLocked(killer, target.MapID, target.X, target.Y)
	}

	// 5. Human death: demo sandbox respawns; live matches conclude survival check.
	if w.Mode == "demo" && !req.SkipDemoRespawn {
		target.HP = target.MaxHP
		target.SP = target.MaxSP
		target.Injuries = ""
		target.Ailments = ""
		target.ShieldFlashLeft = 0
		target.X, target.Y = MapCenter, MapCenter
		target.Alive = true
		if target.Player != nil {
			target.Player.Eliminated = false
		}
		w.pushLog(target.ID, "combat", "生命归零，测试沙盒模式已在广场中心复活重置。")
		w.recountPlayersLocked()
		return false
	}

	if req.VictimLog != "" {
		w.pushLog(target.ID, "combat", req.VictimLog)
	}
	w.recountPlayersLocked()
	w.checkSurvivalEndingLocked()
	return false
}
