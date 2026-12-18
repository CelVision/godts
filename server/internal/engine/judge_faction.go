package engine

const (
	FactionPlayer     = "player"
	FactionNPC        = "npc"
	FactionFriendly   = "friendly"
	FactionNeutral    = "neutral"
	FactionHostileAll = "hostile_all"

	DispositionAggressive = "aggressive"
	DispositionDefensive  = "defensive"
	DispositionPassive    = "passive"

	RelationSelf     = "self"
	RelationAlly     = "ally"
	RelationFriendly = "friendly"
	RelationNeutral  = "neutral"
	RelationHostile  = "hostile"
)

func effectiveFaction(isBot bool, faction string) string {
	if faction != "" {
		return faction
	}
	if isBot {
		return FactionNPC
	}
	return FactionPlayer
}

func effectiveDisposition(isBot bool, disposition string) string {
	if disposition != "" {
		return disposition
	}
	if isBot {
		return DispositionAggressive
	}
	return DispositionAggressive
}

// JudgeAreCombatAllies reports whether two actors should NOT harm each other in combat.
// - Actors sharing a non-empty TeamID (human parties or player-owned summons) are allies.
// - "friendly" actors never take combat damage from or deal damage to players or other friendlies.
// - "neutral" actors remain attackable by players/hostiles (defensive/passive behavior lives in AI disposition).
// - Actors sharing the same non-player, non-neutral, non-hostile_all Faction (default "npc" for bots) are allies.
// - Unaffiliated players remain hostile to each other (FFA).
// - "hostile_all" is hostile to every other actor (reserved for rogue/SCP templates).
// Returns false for nil/self inputs so explicit self-damage rules remain controlled by callers.
// Pure predicate: mutates no state and acquires no locks.
func JudgeAreCombatAllies(
	aID uint64, aIsBot bool, aTeamID, aFaction string,
	bID uint64, bIsBot bool, bTeamID, bFaction string,
) bool {
	if aID != 0 && aID == bID {
		return false
	}
	if aTeamID != "" && aTeamID == bTeamID {
		return true
	}
	fa := effectiveFaction(aIsBot, aFaction)
	fb := effectiveFaction(bIsBot, bFaction)
	if fa == FactionHostileAll || fb == FactionHostileAll {
		return false
	}
	if fa == FactionFriendly && (fb == FactionPlayer || fb == FactionFriendly) {
		return true
	}
	if fb == FactionFriendly && (fa == FactionPlayer || fa == FactionFriendly) {
		return true
	}
	if fa == FactionNeutral || fb == FactionNeutral {
		return false
	}
	if fa == FactionPlayer && fb == FactionPlayer {
		return false
	}
	return fa == fb
}

// JudgeActorRelation classifies target's semantic relation relative to viewer for UI badges and client rendering.
// Pure predicate: mutates no state and acquires no locks.
func JudgeActorRelation(
	viewerID uint64, viewerIsBot bool, viewerTeamID, viewerFaction string,
	targetID uint64, targetIsBot bool, targetTeamID, targetFaction, targetDisposition string,
) string {
	if viewerID != 0 && viewerID == targetID {
		return RelationSelf
	}
	if viewerTeamID != "" && viewerTeamID == targetTeamID {
		return RelationAlly
	}
	ft := effectiveFaction(targetIsBot, targetFaction)
	fv := effectiveFaction(viewerIsBot, viewerFaction)
	if ft == FactionFriendly && (fv == FactionPlayer || fv == FactionFriendly) {
		return RelationFriendly
	}
	if JudgeAreCombatAllies(viewerID, viewerIsBot, viewerTeamID, viewerFaction, targetID, targetIsBot, targetTeamID, targetFaction) {
		return RelationAlly
	}
	if targetIsBot && ft != FactionHostileAll && (ft == FactionNeutral || effectiveDisposition(targetIsBot, targetDisposition) != DispositionAggressive) {
		return RelationNeutral
	}
	return RelationHostile
}

func areCombatAllies(a, b *Actor) bool {
	if a == nil || b == nil {
		return false
	}
	return JudgeAreCombatAllies(a.ID, a.IsBot, a.TeamID, a.Faction, b.ID, b.IsBot, b.TeamID, b.Faction)
}
