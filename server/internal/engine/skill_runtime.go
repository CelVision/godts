package engine

import (
	"math"

	"dts2d/internal/config"
)

// ActorSkillInstance holds one owned skill/buff module instance inside Actor.Skills.
type ActorSkillInstance struct {
	ID         string
	Level      int
	Source     SkillSource
	Choice     string
	Active     bool
	CDLeft     float64
	UsesLeft   int
	TimeLeft   float64 // >0 for timed status/buff skills; 0 means permanent/manual
	Params     map[string]any
	AIOverride *config.SkillAITriggerDef
}

// ActorSkillSet provides unified explicit skill ownership and hot-path lookups for players and NPCs.
type ActorSkillSet struct {
	Entries     map[string]*ActorSkillInstance
	ShieldHP    int
	ShieldMaxHP int
	GrantedList []string // sorted non-club skill IDs cached for snapshots (zero per-tick alloc)
}

func ensureActorSkillSet(a *Actor) *ActorSkillSet {
	if a.Skills == nil {
		a.Skills = &ActorSkillSet{
			Entries: make(map[string]*ActorSkillInstance),
		}
	} else if a.Skills.Entries == nil {
		a.Skills.Entries = make(map[string]*ActorSkillInstance)
	}
	return a.Skills
}

// HasSkill reports whether the actor explicitly owns the given skill ID (active or passive).
func (a *Actor) HasSkill(id string) bool {
	if a == nil || a.Skills == nil || len(a.Skills.Entries) == 0 {
		return false
	}
	_, ok := a.Skills.Entries[id]
	return ok
}

// SkillLevel returns the explicit level of a skill (checking Skills first, falling back to legacy SkillLevels map).
func (a *Actor) SkillLevel(id string) int {
	if a == nil {
		return 0
	}
	if a.Skills != nil {
		if inst, ok := a.Skills.Entries[id]; ok {
			return inst.Level
		}
	}
	if a.SkillLevels != nil {
		return a.SkillLevels[id]
	}
	return 0
}

// SkillChoice returns the stored choice string for a switch skill.
func (a *Actor) SkillChoice(id, fallback string) string {
	if a == nil {
		return fallback
	}
	if a.Skills != nil {
		if inst, ok := a.Skills.Entries[id]; ok && inst.Choice != "" {
			return inst.Choice
		}
	}
	if a.SkillChoices != nil {
		if v := a.SkillChoices[id]; v != "" {
			return v
		}
	}
	return fallback
}

// HasActiveBuff reports whether a timed/permanent status buff is active on the actor.
func (a *Actor) HasActiveBuff(id string) bool {
	if a == nil {
		return false
	}
	if a.Skills != nil {
		if inst, ok := a.Skills.Entries[id]; ok && inst.Active {
			return true
		}
	}
	if a.BuffTimers != nil && a.BuffTimers[id] > 0 {
		return true
	}
	return false
}

// ShieldHP returns the actor's current modular energy shield pool.
func (a *Actor) ShieldHP() int {
	if a == nil || a.Skills == nil {
		return 0
	}
	return a.Skills.ShieldHP
}

// SkillCDLeft returns the remaining cooldown for a skill instance.
func (a *Actor) SkillCDLeft(id string) float64 {
	if a == nil || a.Skills == nil {
		return 0
	}
	if inst, ok := a.Skills.Entries[id]; ok {
		return inst.CDLeft
	}
	return 0
}

// actorHasSkill checks explicit ActorSkillSet ownership first.
// Bots NEVER fall back to ClubID (eliminating unintended passive leakage onto weapon-matched bots).
// Human actors fall back to ClubID only when a bare test fixture omitted AttachClubLocked (a.Skills == nil).
func actorHasSkill(a *Actor, skillID string, legacyClubID int) bool {
	if a == nil {
		return false
	}
	if a.IsBot || a.Skills != nil {
		return a.HasSkill(skillID)
	}
	return legacyClubID > 0 && a.ClubID == legacyClubID
}

// isActorEvadingRoll grants brief dodge i-frames during Club 4 wg_roll (E-10 fix).
func isActorEvadingRoll(a *Actor) bool {
	return a != nil && a.RollLeft > 0.04
}

// isActorSuperArmored reports whether wp_brawler_guard prevents stun/stagger interrupts during windup (E-10 fix).
func isActorSuperArmored(a *Actor) bool {
	return a != nil && a.AttackWindup > 0 && actorHasSkill(a, "wp_brawler_guard", 1)
}

func (a *Actor) rebuildGrantedSkillsCache() {
	if a == nil || a.Skills == nil {
		return
	}
	list := make([]string, 0, len(a.Skills.Entries))
	for id, inst := range a.Skills.Entries {
		if inst.Source == SkillSourceClub {
			continue
		}
		list = append(list, id)
	}
	// Small deterministic insertion sort (typically < 12 entries).
	for i := 1; i < len(list); i++ {
		key := list[i]
		j := i - 1
		for j >= 0 && list[j] > key {
			list[j+1] = list[j]
			j--
		}
		list[j+1] = key
	}
	a.Skills.GrantedList = list
}

func paramIntAny(m map[string]any, key string) int {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

// GrantSkillLocked installs a skill instance on an actor and syncs legacy snapshot maps.
func (w *SimWorld) GrantSkillLocked(a *Actor, inst ActorSkillInstance) {
	if a == nil || inst.ID == "" {
		return
	}
	if w != nil && w.gd != nil && len(w.gd.SkillsByID) > 0 {
		if def := w.gd.SkillsByID[inst.ID]; def != nil {
			if !JudgeSkillAvailableForOwner(def, a.IsBot, inst.Source) {
				return
			}
		}
	}
	ss := ensureActorSkillSet(a)
	cp := inst
	if inst.Params != nil {
		cp.Params = make(map[string]any, len(inst.Params))
		for k, v := range inst.Params {
			cp.Params[k] = v
		}
	}
	ss.Entries[cp.ID] = &cp

	if a.SkillLevels == nil {
		a.SkillLevels = make(map[string]int)
	}
	if cp.Level > 0 {
		a.SkillLevels[cp.ID] = cp.Level
	} else if _, exists := a.SkillLevels[cp.ID]; !exists {
		a.SkillLevels[cp.ID] = 0
	}
	if a.SkillChoices == nil {
		a.SkillChoices = make(map[string]string)
	}
	if cp.Choice != "" {
		a.SkillChoices[cp.ID] = cp.Choice
	}
	if cp.Active && cp.Source == SkillSourceNpcKit {
		a.SkillChoices["lock_"+cp.ID] = "1"
	}
	if cp.ID == "buff_shield" && cp.Active {
		svar := paramIntAny(cp.Params, "svar")
		if svar <= 0 && w != nil && w.gd != nil {
			if def := w.gd.SkillsByID["buff_shield"]; def != nil {
				svar = paramIntAny(def.Params, "svar")
			}
		}
		if svar <= 0 {
			svar = 600
		}
		ss.ShieldHP = svar
		ss.ShieldMaxHP = svar
	}
	if (cp.ID == "buff_annihil" || cp.ID == "buff_duel") && cp.Active {
		if a.BuffTimers == nil {
			a.BuffTimers = make(map[string]float64)
		}
		t := cp.TimeLeft
		if t <= 0 {
			t = 9999.0
		}
		if cp.ID == "buff_annihil" {
			a.BuffTimers["c2_annihil"] = math.Max(a.BuffTimers["c2_annihil"], t)
		} else {
			a.BuffTimers["c13_duel"] = math.Max(a.BuffTimers["c13_duel"], t)
		}
	}
	a.rebuildGrantedSkillsCache()
}

// RevokeSkillsBySourceLocked removes all skill instances granted by the given source.
func (w *SimWorld) RevokeSkillsBySourceLocked(a *Actor, src SkillSource) {
	if a == nil || a.Skills == nil {
		return
	}
	for id, inst := range a.Skills.Entries {
		if inst.Source == src {
			delete(a.Skills.Entries, id)
		}
	}
	a.rebuildGrantedSkillsCache()
}

// SyncActorClubSkillsLocked refreshes all SkillSourceClub entries on a human actor from skills.json + clubs_base6.json.
func (w *SimWorld) SyncActorClubSkillsLocked(a *Actor) {
	if a == nil || a.IsBot || w == nil || w.gd == nil {
		return
	}
	w.RevokeSkillsBySourceLocked(a, SkillSourceClub)
	if a.ClubID <= 0 {
		return
	}
	// Grant from skills.json clubGrants first.
	for _, sid := range w.gd.Skills.ClubGrants[a.ClubID] {
		lv := 0
		if a.SkillLevels != nil {
			lv = a.SkillLevels[sid]
		}
		choice := ""
		if a.SkillChoices != nil {
			choice = a.SkillChoices[sid]
		}
		w.GrantSkillLocked(a, ActorSkillInstance{
			ID:     sid,
			Level:  lv,
			Source: SkillSourceClub,
			Choice: choice,
			Active: true,
		})
	}
	// Ensure any skill listed in clubs_base6.json club tree is also registered.
	if club := w.gd.ClubsByID[a.ClubID]; club != nil {
		for _, id := range []string{club.Mobility.ID, club.Passive.ID, club.Active.ID} {
			if id != "" && !a.HasSkill(id) {
				w.GrantSkillLocked(a, ActorSkillInstance{ID: id, Level: a.SkillLevels[id], Source: SkillSourceClub, Active: true})
			}
		}
		for _, sk := range club.SkillTree {
			if sk.ID != "" && !a.HasSkill(sk.ID) {
				w.GrantSkillLocked(a, ActorSkillInstance{ID: sk.ID, Level: a.SkillLevels[sk.ID], Source: SkillSourceClub, Choice: a.SkillChoices[sk.ID], Active: true})
			}
		}
	}
}

// AssembleNpcSkillsLocked populates an NPC's explicit ActorSkillSet from:
// 1. def.Club grants (filtering out player_only / title_only skills),
// 2. merged legacy def.ClubSkills + structured def.Skills (config.ResolveNpcSkills),
// 3. AI blueprint prof.DefaultSkills.
func (w *SimWorld) AssembleNpcSkillsLocked(a *Actor, def *config.NpcDef, prof *CompiledAIProfile) {
	if a == nil || !a.IsBot || w == nil || w.gd == nil {
		return
	}
	w.RevokeSkillsBySourceLocked(a, SkillSourceNpcKit)
	a.SkillLevels = make(map[string]int)
	a.SkillChoices = make(map[string]string)

	// 1. Club-granted non-player skills (honors true def.Club including 98/99/7/8/10/13).
	if def != nil && def.Club > 0 {
		for _, sid := range w.gd.Skills.ClubGrants[def.Club] {
			sdef := w.gd.SkillsByID[sid]
			if sdef == nil || !JudgeSkillAvailableForOwner(sdef, true, SkillSourceNpcKit) {
				continue
			}
			w.GrantSkillLocked(a, ActorSkillInstance{
				ID:     sid,
				Level:  0,
				Source: SkillSourceNpcKit,
				Active: true,
			})
		}
	}

	// 2. Explicit legacy clubSkills + new DIY skills[] grants.
	if def != nil {
		for _, g := range config.ResolveNpcSkills(def) {
			active := true
			if g.Active != nil {
				active = *g.Active
			}
			w.GrantSkillLocked(a, ActorSkillInstance{
				ID:         g.ID,
				Level:      g.Level,
				Source:     SkillSourceNpcKit,
				Choice:     g.Choice,
				Active:     active,
				Params:     g.Params,
				AIOverride: g.AIOverride,
			})
		}
	}

	// 3. Blueprint default NPC-exclusive skills.
	if prof != nil {
		for _, sid := range prof.DefaultSkills {
			if a.HasSkill(sid) {
				continue
			}
			w.GrantSkillLocked(a, ActorSkillInstance{
				ID:     sid,
				Level:  0,
				Source: SkillSourceNpcKit,
				Active: true,
			})
		}
	}
}

// TickActorSkillsLocked decrements cooldowns and timed buff durations for modular skills.
func (w *SimWorld) TickActorSkillsLocked(a *Actor, dt float64) {
	if a == nil || a.Skills == nil || dt <= 0 {
		return
	}
	changed := false
	for id, inst := range a.Skills.Entries {
		if inst.CDLeft > 0 {
			inst.CDLeft = math.Max(0, inst.CDLeft-dt)
		}
		if inst.TimeLeft > 0 {
			inst.TimeLeft -= dt
			if inst.TimeLeft <= 0 {
				inst.TimeLeft = 0
				if inst.Source == SkillSourceBuff {
					delete(a.Skills.Entries, id)
					changed = true
				} else {
					inst.Active = false
				}
			}
		}
	}
	if changed {
		a.rebuildGrantedSkillsCache()
	}
}
