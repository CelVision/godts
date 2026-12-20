package engine

import (
	"fmt"
	"math"
	"strconv"

	"dts2d/internal/config"
)

func compileAITemplateCatalog(cat *config.AITemplateCatalog) map[string]*CompiledAIProfile {
	if cat == nil || len(cat.Templates) == 0 {
		return nil
	}
	out := make(map[string]*CompiledAIProfile, len(cat.Templates))
	for id := range cat.Templates {
		prof := compileSingleAITemplate(id, cat.Templates)
		out[id] = prof
	}
	return out
}

func compileSingleAITemplate(id string, defs map[string]config.AITemplateDef) *CompiledAIProfile {
	// Walk inheritance chain root-first (validated acyclic by config.Validate).
	var chain []config.AITemplateDef
	seen := make(map[string]bool)
	cur := id
	for cur != "" && !seen[cur] {
		d, ok := defs[cur]
		if !ok {
			break
		}
		seen[cur] = true
		chain = append(chain, d)
		cur = d.Extends
	}
	// Seed sensible base defaults so partial JSON blueprints stay safe.
	p := placeholderProfilePatrol
	p.ID = id
	p.Interactive = false
	p.PassiveSightM = 0
	p.AggroLeashM = 0
	p.SpecialHook = ""
	p.DefaultSkills = nil
	p.Patrol.RepelSameTierRadiusM = 0
	p.Patrol.OrbitRadiusM = 0
	p.Patrol.BroadcastIntervalSec = 0
	p.Patrol.BroadcastLines = nil
	p.Combat.RetreatSpeedScale = 1.0
	p.Combat.VanishDropOnHit = false
	p.Combat.IgnoreAggroOnHit = false
	p.Sequences = nil

	for i := len(chain) - 1; i >= 0; i-- {
		d := chain[i]
		if d.Archetype != "" {
			p.Archetype = d.Archetype
		}
		if d.Faction != "" {
			p.Faction = d.Faction
		}
		if d.Disposition != "" {
			p.Disposition = d.Disposition
		}
		if d.Interactive != nil {
			p.Interactive = *d.Interactive
		}
		if d.PassiveSightM != nil {
			p.PassiveSightM = *d.PassiveSightM
		}
		if d.AggroLeashM != nil {
			p.AggroLeashM = *d.AggroLeashM
		}
		if d.SpecialHook != "" {
			p.SpecialHook = d.SpecialHook
		}
		if len(d.DefaultSkills) > 0 {
			seen := make(map[string]bool, len(p.DefaultSkills)+len(d.DefaultSkills))
			for _, sid := range p.DefaultSkills {
				seen[sid] = true
			}
			for _, sid := range d.DefaultSkills {
				if sid != "" && !seen[sid] {
					seen[sid] = true
					p.DefaultSkills = append(p.DefaultSkills, sid)
				}
			}
		}
		if d.Perception != nil {
			applyTemplatePerception(&p.Perception, d.Perception)
		}
		if d.Patrol != nil {
			applyTemplatePatrol(&p.Patrol, d.Patrol)
		}
		if d.Combat != nil {
			applyTemplateCombat(&p.Combat, d.Combat)
		}
		if len(d.Sequences) > 0 {
			p.Sequences = append([]config.AISequenceDef(nil), d.Sequences...)
		}
	}
	return &p
}

func applyTemplatePerception(dst *AIPerceptionSpec, src *config.AITemplatePerception) {
	if src.FovDeg != nil {
		dst.FovDeg = *src.FovDeg
	}
	if src.WeatherScaled != nil {
		dst.WeatherScaled = *src.WeatherScaled
	}
	if src.AlertMemorySec != nil {
		dst.AlertMemorySec = *src.AlertMemorySec
	}
	if src.ProvokeLeashMult != nil {
		dst.ProvokeLeashMult = *src.ProvokeLeashMult
	}
	if src.ProvokeChaseSec != nil {
		dst.ProvokeChaseSec = *src.ProvokeChaseSec
	}
	if src.DecisionStepSec != nil {
		dst.DecisionStepSec = *src.DecisionStepSec
	}
}

func applyTemplatePatrol(dst *AIPatrolSpec, src *config.AITemplatePatrol) {
	if src.Mode != "" {
		dst.Mode = src.Mode
	}
	if src.SpeedScale != nil {
		dst.SpeedScale = *src.SpeedScale
	}
	if src.ReturnSpeedScale != nil {
		dst.ReturnSpeedScale = *src.ReturnSpeedScale
	}
	if src.RoamMinM != nil {
		dst.RoamMinM = *src.RoamMinM
	}
	if src.RoamMaxM != nil {
		dst.RoamMaxM = *src.RoamMaxM
	}
	if src.HomePullChance != nil {
		dst.HomePullChance = *src.HomePullChance
	}
	if src.PauseMinSec != nil {
		dst.PauseMinSec = *src.PauseMinSec
	}
	if src.PauseMaxSec != nil {
		dst.PauseMaxSec = *src.PauseMaxSec
	}
	if src.IdleTargetTTLSec != nil {
		dst.IdleTargetTTLSec = *src.IdleTargetTTLSec
	}
	if src.ScanRate != nil {
		dst.ScanRate = *src.ScanRate
	}
	if src.RepelSameTierRadiusM != nil {
		dst.RepelSameTierRadiusM = *src.RepelSameTierRadiusM
	}
	if src.OrbitRadiusM != nil {
		dst.OrbitRadiusM = *src.OrbitRadiusM
	}
	if src.BroadcastIntervalSec != nil {
		dst.BroadcastIntervalSec = *src.BroadcastIntervalSec
	}
	if len(src.BroadcastLines) > 0 {
		dst.BroadcastLines = append([]string(nil), src.BroadcastLines...)
	}
}

func applyTemplateCombat(dst *AICombatSpec, src *config.AITemplateCombat) {
	if src.MoveStyle != "" {
		dst.MoveStyle = src.MoveStyle
	}
	if src.RetreatSpeedScale != nil {
		dst.RetreatSpeedScale = *src.RetreatSpeedScale
	}
	if src.CadenceJitterPct != nil {
		dst.CadenceJitterPct = *src.CadenceJitterPct
	}
	if src.StrafeFlipMinSec != nil {
		dst.StrafeFlipMinSec = *src.StrafeFlipMinSec
	}
	if src.StrafeFlipMaxSec != nil {
		dst.StrafeFlipMaxSec = *src.StrafeFlipMaxSec
	}
	if src.RequireClearShot != nil {
		dst.RequireClearShot = *src.RequireClearShot
	}
	if src.AllowMobility != nil {
		dst.AllowMobility = *src.AllowMobility
	}
	if src.AllowActive != nil {
		dst.AllowActive = *src.AllowActive
	}
	if src.SeparationRadiusM != nil {
		dst.SeparationRadiusM = *src.SeparationRadiusM
	}
	if src.IdleTurnRate != nil {
		dst.IdleTurnRate = *src.IdleTurnRate
	}
	if src.CombatTurnRate != nil {
		dst.CombatTurnRate = *src.CombatTurnRate
	}
	if src.VanishDropOnHit != nil {
		dst.VanishDropOnHit = *src.VanishDropOnHit
	}
	if src.IgnoreAggroOnHit != nil {
		dst.IgnoreAggroOnHit = *src.IgnoreAggroOnHit
	}
}

func (w *SimWorld) resolveBlueprintProfile(b *Actor) *CompiledAIProfile {
	if w != nil && w.gd != nil && len(w.gd.AITemplates.Templates) > 0 {
		if w.aiProfiles == nil {
			w.aiProfiles = compileAITemplateCatalog(&w.gd.AITemplates)
		}
		bind := w.gd.AITemplates.Bindings
		lookup := func(id string) *CompiledAIProfile {
			if id == "" {
				return nil
			}
			return w.aiProfiles[id]
		}
		key := strconv.Itoa(b.NpcType) + ":" + b.Name
		if p := lookup(bind.ByName[key]); p != nil {
			return p
		}
		if p := lookup(bind.ByName[b.Name]); p != nil {
			return p
		}
		if p := lookup(bind.ByType[strconv.Itoa(b.NpcType)]); p != nil {
			return p
		}
		if p := lookup(bind.ByTier[b.Tier]); p != nil {
			return p
		}
	}
	return resolvePlaceholderAIProfile(b)
}

func (w *SimWorld) applyProfileToNpcLocked(a *Actor, prof *CompiledAIProfile) {
	if a == nil || a.NPC == nil || prof == nil {
		return
	}
	a.NPC.ProfileID = prof.ID
	a.NPC.Profile = prof
	a.NPC.Faction = prof.Faction
	a.NPC.Disposition = prof.Disposition
	a.NPC.Interactive = prof.Interactive
	a.Faction = prof.Faction
}

// computeNpcSparseRoamTargetLocked picks a clear waypoint biased toward directions with fewest allied NPCs.
func (w *SimWorld) computeNpcSparseRoamTargetLocked(z *MapZone, b *Actor, anchorX, anchorY, roamMin, roamMax, clearR float64) (float64, float64, bool) {
	var bestX, bestY float64
	bestScore := math.MaxInt
	found := false
	var qBuf [32]uint64
	for attempt := 0; attempt < 8; attempt++ {
		ang := npcRandFloat(b.NPC, b.ID) * math.Pi * 2
		dist := roamMin + npcRandFloat(b.NPC, b.ID)*(roamMax-roamMin)
		candX := WrapCoord(anchorX+math.Cos(ang)*dist, MapSize)
		candY := WrapCoord(anchorY+math.Sin(ang)*dist, MapSize)
		if z != nil && circleHitsAnyObstacle(z, candX, candY, clearR) {
			continue
		}
		crowd := 0
		if z != nil {
			for _, oid := range z.Grid.QueryRadiusInto(candX, candY, 12.0, qBuf[:0]) {
				if oid == b.ID {
					continue
				}
				other := w.actors[oid]
				if other != nil && other.Alive && other.IsBot && other.MapID == b.MapID && areCombatAllies(b, other) {
					crowd++
				}
			}
		}
		if !found || crowd < bestScore {
			bestScore = crowd
			bestX, bestY = candX, candY
			found = true
			if crowd == 0 {
				break
			}
		}
	}
	return bestX, bestY, found
}

// computeNpcOrbitMoveLocked steers a harmless courier (T99) toward its target player and orbits gently.
func (w *SimWorld) computeNpcOrbitMoveLocked(z *MapZone, b *Actor, orbitR, speedScale float64) (float64, float64, float64, bool) {
	if orbitR <= 0 {
		orbitR = 3.0
	}
	if speedScale <= 0 {
		speedScale = 0.85
	}
	var target *Actor
	if b.NPC != nil && b.NPC.CustomVars != nil {
		if tid, ok := b.NPC.CustomVars["courierTargetID"].(uint64); ok && tid != 0 {
			if cand := w.actors[tid]; cand != nil && !cand.IsBot && cand.Alive && cand.MapID == b.MapID {
				target = cand
			}
		}
	}
	if target == nil {
		bestD2 := math.MaxFloat64
		for _, h := range w.humanActors {
			if h == nil || !h.Alive || h.MapID != b.MapID {
				continue
			}
			if d2 := TorusDistSq(b.X, b.Y, h.X, h.Y, MapSize); d2 < bestD2 {
				bestD2 = d2
				target = h
			}
		}
	}
	if target == nil {
		return 0, 0, b.AimYaw, false
	}
	dx := WrapDelta(target.X-b.X, MapSize)
	dy := WrapDelta(target.Y-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1e-4 {
		return 0, 0, b.AimYaw, true
	}
	fx, fy := dx/dist, dy/dist
	if dist > orbitR+1.2 {
		return fx * speedScale, fy * speedScale, math.Atan2(dy, dx), true
	}
	dir := b.BotStrafeDir
	if dir == 0 {
		dir = 1
	}
	tx, ty := -fy*dir, fx*dir
	radial := (dist - orbitR) / math.Max(1.0, orbitR)
	mx, my := normalizeVec(tx+fx*radial*0.85, ty+fy*radial*0.85)
	_ = z
	return mx * speedScale * 0.85, my * speedScale * 0.85, math.Atan2(my, mx), true
}

// computeNpcSameTierRepelLocked keeps same-type Valhalla bosses (T21 武神) spaced apart to avoid multi-boss dogpiles.
func (w *SimWorld) computeNpcSameTierRepelLocked(z *MapZone, b *Actor, repelR float64) (float64, float64) {
	if z == nil || repelR <= 0 || len(z.Actors) <= 1 {
		return 0, 0
	}
	var buf [16]uint64
	var rx, ry float64
	repelR2 := repelR * repelR
	for _, oid := range z.Grid.QueryRadiusInto(b.X, b.Y, repelR, buf[:0]) {
		if oid == b.ID {
			continue
		}
		other := w.actors[oid]
		if other == nil || !other.Alive || !other.IsBot || other.MapID != b.MapID || other.NpcType != b.NpcType {
			continue
		}
		dx := WrapDelta(b.X-other.X, MapSize)
		dy := WrapDelta(b.Y-other.Y, MapSize)
		d2 := dx*dx + dy*dy
		if d2 <= 1e-6 || d2 >= repelR2 {
			continue
		}
		d := math.Sqrt(d2)
		weight := (repelR - d) / repelR
		rx += (dx / d) * weight
		ry += (dy / d) * weight
	}
	mag := math.Hypot(rx, ry)
	if mag > 0.75 {
		rx = rx / mag * 0.75
		ry = ry / mag * 0.75
	}
	return rx, ry
}

// handleCourierSmokeDropOnHitLocked turns a courier NPC (T99) into white smoke and drops carried items on first hit.
func (w *SimWorld) handleCourierSmokeDropOnHitLocked(target, attacker *Actor) {
	if target == nil || target.NPC == nil {
		return
	}
	if target.NPC.CustomVars == nil {
		target.NPC.CustomVars = make(map[string]any)
	}
	if done, _ := target.NPC.CustomVars["vanishDone"].(bool); done {
		return
	}
	target.NPC.CustomVars["vanishDone"] = true
	target.Alive = false

	z := w.zones[target.MapID]
	if z != nil {
		z.Smokes = append(z.Smokes, SmokeCloud{
			ID:      w.allocID(),
			X:       target.X,
			Y:       target.Y,
			RadiusM: 3.2,
			TTL:     4.0,
		})
		dropItem := func(spec config.ItemSpec, idx int) {
			if spec.Name == "" || spec.Kind == "" || spec.Kind == "N" {
				return
			}
			ang := float64(idx) * 1.15
			r := 0.45 + float64(idx%3)*0.30
			gi := &GroundItem{
				ID:   w.allocID(),
				Item: spec.Clone(),
				X:    WrapCoord(target.X+math.Cos(ang)*r, MapSize),
				Y:    WrapCoord(target.Y+math.Sin(ang)*r, MapSize),
				Tier: "supply",
			}
			w.addGroundItemLocked(z, gi)
		}
		idx := 0
		for _, it := range target.Inventory {
			dropItem(it, idx)
			idx++
		}
		for _, slot := range []string{"weapon", "body", "head", "arm", "foot", "accessory"} {
			if eq := target.Equipment[slot]; eq != nil {
				dropItem(*eq, idx)
				idx++
			}
		}
	}
	if attacker != nil && !attacker.IsBot {
		w.pushLog(attacker.ID, "loot", fmt.Sprintf("「%s」受惊化作一阵白烟消失了，原地留下了包裹里的物品！", target.Name))
	}
	w.clearAllNpcAggroLocked(target.ID)
	delete(w.actors, target.ID)
	w.zoneIndexDirty = true
	w.recountPlayersLocked()
}

func (w *SimWorld) stepNpcWanderBroadcastLocked(b *Actor, prof *CompiledAIProfile, stepDt float64) {
	if b == nil || b.NPC == nil || prof == nil || prof.Patrol.BroadcastIntervalSec <= 0 || len(prof.Patrol.BroadcastLines) == 0 {
		return
	}
	if b.NPC.CustomVars == nil {
		b.NPC.CustomVars = make(map[string]any)
	}
	cd, ok := b.NPC.CustomVars["broadcastCD"].(float64)
	if !ok {
		b.NPC.CustomVars["broadcastCD"] = npcRandRange(b.NPC, b.ID, prof.Patrol.BroadcastIntervalSec*0.5, prof.Patrol.BroadcastIntervalSec)
		return
	}
	cd -= stepDt
	if cd > 0 {
		b.NPC.CustomVars["broadcastCD"] = cd
		return
	}
	b.NPC.CustomVars["broadcastCD"] = prof.Patrol.BroadcastIntervalSec * npcRandRange(b.NPC, b.ID, 0.85, 1.15)
	idx := int(npcNextUint64(b.NPC, b.ID) % uint64(len(prof.Patrol.BroadcastLines)))
	w.broadcastChatEventLocked("chat_story", b.Name, "", prof.Patrol.BroadcastLines[idx])
}
