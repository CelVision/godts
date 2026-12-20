package engine

import (
	"math"

	"dts2d/internal/config"
)

const (
	NPCStateIdle   = "idle"
	NPCStateAlert  = "alert"
	NPCStateCombat = "combat"
	NPCStateReturn = "return"
	NPCStateFlee   = "flee"  // reusable fleeing state (T91, future T99)
	NPCStateLured  = "lured" // reserved for Step 2B stimulus/lure reactions
	NPCStateBusy   = "busy"  // reserved for Step 2B interaction/dialogue locks
)

// AIPerceptionSpec defines sight, hearing/provoke, and alert memory parameters for an immutable AI profile.
type AIPerceptionSpec struct {
	FovDeg           float64
	WeatherScaled    bool
	AlertMemorySec   float64
	ProvokeLeashMult float64
	ProvokeChaseSec  float64
	DecisionStepSec  float64
}

// AIPatrolSpec defines idle/return movement behavior parameters for an immutable AI profile.
type AIPatrolSpec struct {
	Mode                 string // "guard" | "roam_home" | "roam_free" | "roam_sparse" | "orbit_target" | "edge_shadow_follow"
	SpeedScale           float64
	ReturnSpeedScale     float64
	RoamMinM             float64
	RoamMaxM             float64
	HomePullChance       float64
	PauseMinSec          float64
	PauseMaxSec          float64
	IdleTargetTTLSec     float64
	ScanRate             float64
	RepelSameTierRadiusM float64
	OrbitRadiusM         float64
	BroadcastIntervalSec float64
	BroadcastLines       []string
}

// AICombatSpec defines engagement pacing, steering, and capability flags for an immutable AI profile.
type AICombatSpec struct {
	MoveStyle         string // "hold" | "linear" | "strafe" | "kite" | "rush"
	RetreatSpeedScale float64
	CadenceJitterPct  float64
	StrafeFlipMinSec  float64
	StrafeFlipMaxSec  float64
	RequireClearShot  bool
	AllowMobility     bool
	AllowActive       bool
	SeparationRadiusM float64
	IdleTurnRate      float64
	CombatTurnRate    float64
	VanishDropOnHit   bool
	IgnoreAggroOnHit  bool
}

// CompiledAIProfile is an immutable, zero-lock flyweight profile shared across all rooms and NPC instances.
// Populated from server/data/ai_templates.json when loaded, with Go placeholder fallbacks.
type CompiledAIProfile struct {
	ID            string
	Archetype     string // legacy archetype tag: "guard" | "patrol" | "skirmisher" | "hunter"
	Faction       string
	Disposition   string
	Interactive   bool
	PassiveSightM float64 // 0 = inherit JudgeBotAggroRadii
	AggroLeashM   float64 // 0 = inherit JudgeBotAggroRadii
	SpecialHook   string
	DefaultSkills []string
	Perception    AIPerceptionSpec
	Patrol        AIPatrolSpec
	Combat        AICombatSpec
	Sequences     []config.AISequenceDef
}

var (
	placeholderProfileGuard = CompiledAIProfile{
		ID:          "placeholder_guard",
		Archetype:   "guard",
		Faction:     FactionNPC,
		Disposition: DispositionAggressive,
		Perception: AIPerceptionSpec{
			FovDeg:           360,
			WeatherScaled:    false,
			AlertMemorySec:   2.5,
			ProvokeLeashMult: 1.8,
			ProvokeChaseSec:  6.0,
			DecisionStepSec:  0.10,
		},
		Patrol: AIPatrolSpec{
			Mode:             "guard",
			SpeedScale:       0.65,
			ReturnSpeedScale: 0.65,
			PauseMinSec:      0.5,
			PauseMaxSec:      1.0,
			IdleTargetTTLSec: 10.0,
			ScanRate:         0.40,
		},
		Combat: AICombatSpec{
			MoveStyle:         "hold",
			CadenceJitterPct:  0.12,
			StrafeFlipMinSec:  1.75,
			StrafeFlipMaxSec:  2.35,
			RequireClearShot:  true,
			AllowMobility:     false,
			AllowActive:       false,
			SeparationRadiusM: 1.2,
			IdleTurnRate:      2.8,
			CombatTurnRate:    6.5,
		},
	}

	placeholderProfilePatrol = CompiledAIProfile{
		ID:          "placeholder_patrol",
		Archetype:   "patrol",
		Faction:     FactionNPC,
		Disposition: DispositionAggressive,
		Perception: AIPerceptionSpec{
			FovDeg:           360,
			WeatherScaled:    false,
			AlertMemorySec:   3.0,
			ProvokeLeashMult: 1.9,
			ProvokeChaseSec:  6.0,
			DecisionStepSec:  0.10,
		},
		Patrol: AIPatrolSpec{
			Mode:             "roam_home",
			SpeedScale:       0.55,
			ReturnSpeedScale: 0.65,
			RoamMinM:         5.0,
			RoamMaxM:         12.0,
			HomePullChance:   0.35,
			PauseMinSec:      0.7,
			PauseMaxSec:      1.6,
			IdleTargetTTLSec: 12.0,
			ScanRate:         0.40,
		},
		Combat: AICombatSpec{
			MoveStyle:         "linear",
			CadenceJitterPct:  0.15,
			StrafeFlipMinSec:  1.75,
			StrafeFlipMaxSec:  2.35,
			RequireClearShot:  true,
			AllowMobility:     false,
			AllowActive:       false,
			SeparationRadiusM: 1.4,
			IdleTurnRate:      2.8,
			CombatTurnRate:    6.5,
		},
	}

	placeholderProfileSkirmisher = CompiledAIProfile{
		ID:          "placeholder_skirmisher",
		Archetype:   "skirmisher",
		Faction:     FactionNPC,
		Disposition: DispositionAggressive,
		Perception: AIPerceptionSpec{
			FovDeg:           360,
			WeatherScaled:    false,
			AlertMemorySec:   3.5,
			ProvokeLeashMult: 1.9,
			ProvokeChaseSec:  6.0,
			DecisionStepSec:  0.08,
		},
		Patrol: AIPatrolSpec{
			Mode:             "roam_free",
			SpeedScale:       0.72,
			ReturnSpeedScale: 0.72,
			RoamMinM:         7.0,
			RoamMaxM:         16.0,
			HomePullChance:   0.0,
			PauseMinSec:      0.25,
			PauseMaxSec:      0.70,
			IdleTargetTTLSec: 12.0,
			ScanRate:         0.40,
		},
		Combat: AICombatSpec{
			MoveStyle:         "strafe",
			CadenceJitterPct:  0.15,
			StrafeFlipMinSec:  1.35,
			StrafeFlipMaxSec:  1.95,
			RequireClearShot:  true,
			AllowMobility:     false,
			AllowActive:       true,
			SeparationRadiusM: 1.5,
			IdleTurnRate:      2.8,
			CombatTurnRate:    6.5,
		},
	}

	placeholderProfileHunter = CompiledAIProfile{
		ID:          "placeholder_hunter",
		Archetype:   "hunter",
		Faction:     FactionNPC,
		Disposition: DispositionAggressive,
		Perception: AIPerceptionSpec{
			FovDeg:           360,
			WeatherScaled:    false,
			AlertMemorySec:   4.0,
			ProvokeLeashMult: 2.0,
			ProvokeChaseSec:  6.0,
			DecisionStepSec:  0.06,
		},
		Patrol: AIPatrolSpec{
			Mode:             "roam_free",
			SpeedScale:       0.85,
			ReturnSpeedScale: 0.85,
			RoamMinM:         9.0,
			RoamMaxM:         22.0,
			HomePullChance:   0.0,
			PauseMinSec:      0.25,
			PauseMaxSec:      0.70,
			IdleTargetTTLSec: 14.0,
			ScanRate:         0.40,
		},
		Combat: AICombatSpec{
			MoveStyle:         "kite",
			CadenceJitterPct:  0.12,
			StrafeFlipMinSec:  1.55,
			StrafeFlipMaxSec:  2.30,
			RequireClearShot:  true,
			AllowMobility:     true,
			AllowActive:       true,
			SeparationRadiusM: 1.6,
			IdleTurnRate:      2.8,
			CombatTurnRate:    6.5,
		},
	}
)

func resolvePlaceholderAIProfile(b *Actor) *CompiledAIProfile {
	switch npcAIArchetype(b) {
	case "guard":
		return &placeholderProfileGuard
	case "skirmisher":
		return &placeholderProfileSkirmisher
	case "hunter":
		return &placeholderProfileHunter
	default:
		return &placeholderProfilePatrol
	}
}

func (w *SimWorld) resolveActorAIProfile(b *Actor) *CompiledAIProfile {
	if b != nil && b.NPC != nil && b.NPC.Profile != nil {
		return b.NPC.Profile
	}
	return resolvePlaceholderAIProfile(b)
}

func effectiveActorDisposition(b *Actor, prof *CompiledAIProfile) string {
	if b != nil && b.NPC != nil && b.NPC.Disposition != "" {
		return b.NPC.Disposition
	}
	if prof != nil && prof.Disposition != "" {
		return prof.Disposition
	}
	return DispositionAggressive
}

func mixSeed64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func npcNextUint64(st *NPCRuntime, fallbackID uint64) uint64 {
	if st == nil {
		return mixSeed64(fallbackID)
	}
	if st.RngState == 0 {
		st.RngState = mixSeed64(fallbackID ^ (uint64(st.DefID) << 16) ^ 0x517cc1b727220a95)
	}
	st.RngState += 0x9e3779b97f4a7c15
	z := st.RngState
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func npcRandFloat(st *NPCRuntime, fallbackID uint64) float64 {
	return float64(npcNextUint64(st, fallbackID)>>11) * (1.0 / (1 << 53))
}

func npcRandRange(st *NPCRuntime, fallbackID uint64, minV, maxV float64) float64 {
	if maxV <= minV {
		return minV
	}
	return minV + npcRandFloat(st, fallbackID)*(maxV-minV)
}

// JudgeInFovCone tests whether target lies within viewer's forward cone fovDeg (centered on viewerYaw).
// Returns true for full 360-degree vision or point-blank overlap.
// Pure predicate: mutates no state and acquires no locks.
func JudgeInFovCone(viewerX, viewerY, viewerYaw, targetX, targetY, fovDeg float64) bool {
	if fovDeg <= 0 || fovDeg >= 360 {
		return true
	}
	dx := WrapDelta(targetX-viewerX, MapSize)
	dy := WrapDelta(targetY-viewerY, MapSize)
	if dx*dx+dy*dy < 0.25 {
		return true
	}
	ang := math.Atan2(dy, dx)
	halfRad := (fovDeg * 0.5) * (math.Pi / 180.0)
	return math.Abs(normalizeAngle(ang-viewerYaw)) <= halfRad
}

// JudgeEffectiveVisionRadii applies target stealth scaling and optional weather visibility scaling.
// Pure predicate: mutates no state and acquires no locks.
func JudgeEffectiveVisionRadii(passiveR, leashR, weatherMult, stealthScale float64, weatherScaled bool) (float64, float64) {
	wm := 1.0
	if weatherScaled {
		wm = weatherMult
		if wm < 0.45 {
			wm = 0.45
		}
	}
	ss := stealthScale
	if ss <= 0 {
		ss = 1.0
	}
	eff := wm * ss
	return passiveR * eff, leashR * eff
}

// provokeNpcLocked transitions an attacked/trap-hit NPC into alert/combat toward attacker,
// expanding leash range via ProvokeBonusLeft so out-of-range snipes are investigated rather than ignored.
func (w *SimWorld) provokeNpcLocked(target, attacker *Actor) {
	if target == nil || !target.IsBot || target.NPC == nil || attacker == nil || attacker.ID == target.ID {
		return
	}
	prof := w.resolveActorAIProfile(target)
	if (target.HasSkill("npc_courier_smoke_drop") || prof.Combat.VanishDropOnHit) && target.Alive {
		w.handleCourierSmokeDropOnHitLocked(target, attacker)
		return
	}
	// npc_stealth_mine_trail: release a defensive smoke cloud on 10s CD when damaged.
	if target.Alive && target.HasSkill("npc_stealth_mine_trail") && target.SkillCDLeft("npc_stealth_mine_trail_smoke") == 0 {
		if tz := w.zones[target.MapID]; tz != nil {
			tz.Smokes = append(tz.Smokes, SmokeCloud{
				ID: w.allocID(), X: target.X, Y: target.Y, RadiusM: 3.4, TTL: 4.5,
			})
			w.GrantSkillLocked(target, ActorSkillInstance{
				ID: "npc_stealth_mine_trail_smoke", Source: SkillSourceBuff, Active: true, CDLeft: 10.0, TimeLeft: 10.0,
			})
		}
	}
	if areCombatAllies(attacker, target) || isActorPhasedOrGhost(attacker) {
		return
	}
	if prof.Combat.IgnoreAggroOnHit || effectiveActorDisposition(target, prof) == DispositionPassive {
		return
	}
	if w.onNpcProvokedSpecialLocked(target, attacker) {
		return
	}
	chaseSec := prof.Perception.ProvokeChaseSec
	if chaseSec <= 0 {
		chaseSec = 6.0
	}
	target.NPC.AggroTargetID = attacker.ID
	target.NPC.AggroTimer = math.Max(target.NPC.AggroTimer, chaseSec)
	target.NPC.ProvokeBonusLeft = math.Max(target.NPC.ProvokeBonusLeft, chaseSec)
	target.NPC.DecisionCooldown = 0
	if attacker.MapID == target.MapID {
		target.NPC.LastSeenX = attacker.X
		target.NPC.LastSeenY = attacker.Y
		target.NPC.HasLastSeen = true
		memSec := prof.Perception.AlertMemorySec
		if memSec <= 0 {
			memSec = 3.0
		}
		target.NPC.AlertLeft = math.Max(target.NPC.AlertLeft, memSec)
		if target.NPC.State == "" || target.NPC.State == NPCStateIdle || target.NPC.State == NPCStateReturn {
			target.NPC.State = NPCStateAlert
		}
	}
}
