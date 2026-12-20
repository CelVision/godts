package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// AITemplateCatalog defines reusable, data-driven NPC behavior blueprints loaded from server/data/ai_templates.json.
type AITemplateCatalog struct {
	Version   string                   `json:"version"`
	Templates map[string]AITemplateDef `json:"templates"`
	Bindings  AITemplateBindings       `json:"bindings"`
}

// AITemplateBindings resolves an NPC's template ID in strict precedence: byName -> byType -> byTier.
type AITemplateBindings struct {
	ByName map[string]string `json:"byName,omitempty"`
	ByType map[string]string `json:"byType,omitempty"`
	ByTier map[string]string `json:"byTier,omitempty"`
}

// AITemplateDef is a single composable AI blueprint (supporting optional single-chain Extends inheritance).
type AITemplateDef struct {
	Extends       string                `json:"extends,omitempty"`
	Archetype     string                `json:"archetype,omitempty"`
	Faction       string                `json:"faction,omitempty"`
	Disposition   string                `json:"disposition,omitempty"`
	Interactive   *bool                 `json:"interactive,omitempty"`
	PassiveSightM *float64              `json:"passiveSightM,omitempty"`
	AggroLeashM   *float64              `json:"aggroLeashM,omitempty"`
	SpecialHook   string                `json:"specialHook,omitempty"`
	DefaultSkills []string              `json:"defaultSkills,omitempty"`
	Perception    *AITemplatePerception `json:"perception,omitempty"`
	Patrol        *AITemplatePatrol     `json:"patrol,omitempty"`
	Combat        *AITemplateCombat     `json:"combat,omitempty"`
	Sequences     []AISequenceDef       `json:"sequences,omitempty"`
}

// AISequenceDef defines a reusable data-driven Boss telegraphed move or multi-phase barrage.
type AISequenceDef struct {
	ID          string  `json:"id"`
	MinPhase    int     `json:"minPhase,omitempty"` // 1 or 2
	CooldownSec float64 `json:"cooldownSec"`
	RangeMinM   float64 `json:"rangeMinM,omitempty"`
	RangeMaxM   float64 `json:"rangeMaxM,omitempty"`
	WindupSec   float64 `json:"windupSec,omitempty"`
	Kind        string  `json:"kind"` // "barrage_fan" | "telegraph_circle" | "telegraph_sector" | "telegraph_laser" | "lobbed_volley" | "pillar_aoe" | "dash_strike"
	RadiusM     float64 `json:"radiusM,omitempty"`
	WidthM      float64 `json:"widthM,omitempty"`
	ArcDeg      float64 `json:"arcDeg,omitempty"`
	Count       int     `json:"count,omitempty"`
	DmgMult     float64 `json:"dmgMult,omitempty"`
	HazardKind  string  `json:"hazardKind,omitempty"` // "" | "fire" | "frost_fire"
	HazardSec   float64 `json:"hazardSec,omitempty"`
	WarnKanji   bool    `json:"warnKanji,omitempty"`
}

type AITemplatePerception struct {
	FovDeg           *float64 `json:"fovDeg,omitempty"`
	WeatherScaled    *bool    `json:"weatherScaled,omitempty"`
	AlertMemorySec   *float64 `json:"alertMemorySec,omitempty"`
	ProvokeLeashMult *float64 `json:"provokeLeashMult,omitempty"`
	ProvokeChaseSec  *float64 `json:"provokeChaseSec,omitempty"`
	DecisionStepSec  *float64 `json:"decisionStepSec,omitempty"`
}

type AITemplatePatrol struct {
	Mode                 string   `json:"mode,omitempty"` // "guard" | "roam_home" | "roam_free" | "roam_sparse" | "orbit_target" | "edge_shadow_follow"
	SpeedScale           *float64 `json:"speedScale,omitempty"`
	ReturnSpeedScale     *float64 `json:"returnSpeedScale,omitempty"`
	RoamMinM             *float64 `json:"roamMinM,omitempty"`
	RoamMaxM             *float64 `json:"roamMaxM,omitempty"`
	HomePullChance       *float64 `json:"homePullChance,omitempty"`
	PauseMinSec          *float64 `json:"pauseMinSec,omitempty"`
	PauseMaxSec          *float64 `json:"pauseMaxSec,omitempty"`
	IdleTargetTTLSec     *float64 `json:"idleTargetTTLSec,omitempty"`
	ScanRate             *float64 `json:"scanRate,omitempty"`
	RepelSameTierRadiusM *float64 `json:"repelSameTierRadiusM,omitempty"`
	OrbitRadiusM         *float64 `json:"orbitRadiusM,omitempty"`
	BroadcastIntervalSec *float64 `json:"broadcastIntervalSec,omitempty"`
	BroadcastLines       []string `json:"broadcastLines,omitempty"`
}

type AITemplateCombat struct {
	MoveStyle         string   `json:"moveStyle,omitempty"` // "hold" | "linear" | "strafe" | "kite" | "rush"
	RetreatSpeedScale *float64 `json:"retreatSpeedScale,omitempty"`
	CadenceJitterPct  *float64 `json:"cadenceJitterPct,omitempty"`
	StrafeFlipMinSec  *float64 `json:"strafeFlipMinSec,omitempty"`
	StrafeFlipMaxSec  *float64 `json:"strafeFlipMaxSec,omitempty"`
	RequireClearShot  *bool    `json:"requireClearShot,omitempty"`
	AllowMobility     *bool    `json:"allowMobility,omitempty"`
	AllowActive       *bool    `json:"allowActive,omitempty"`
	SeparationRadiusM *float64 `json:"separationRadiusM,omitempty"`
	IdleTurnRate      *float64 `json:"idleTurnRate,omitempty"`
	CombatTurnRate    *float64 `json:"combatTurnRate,omitempty"`
	VanishDropOnHit   *bool    `json:"vanishDropOnHit,omitempty"`
	IgnoreAggroOnHit  *bool    `json:"ignoreAggroOnHit,omitempty"`
}

var (
	validAIFactions = map[string]bool{
		"": true, "npc": true, "friendly": true, "neutral": true, "hostile_all": true,
	}
	validAIDispositions = map[string]bool{
		"": true, "aggressive": true, "defensive": true, "passive": true,
	}
	validAIArchetypes = map[string]bool{
		"": true, "guard": true, "patrol": true, "skirmisher": true, "hunter": true,
	}
	validAIPatrolModes = map[string]bool{
		"": true, "guard": true, "roam_home": true, "roam_free": true,
		"roam_sparse": true, "orbit_target": true, "edge_shadow_follow": true,
	}
	validAIMoveStyles = map[string]bool{
		"": true, "hold": true, "linear": true, "strafe": true, "kite": true, "rush": true,
	}
	validAISeqKinds = map[string]bool{
		"barrage_fan": true, "telegraph_circle": true, "telegraph_sector": true,
		"telegraph_laser": true, "lobbed_volley": true, "pillar_aoe": true, "dash_strike": true,
	}
)

func loadAITemplates(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "ai_templates.json")
	if err := readJSON(path, &gd.AITemplates); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load ai_templates.json: %w", err)
	}
	return gd.AITemplates.Validate()
}

// Validate checks enum domains, inheritance cycles, and binding references.
func (c *AITemplateCatalog) Validate() error {
	if c == nil || len(c.Templates) == 0 {
		return nil
	}
	for id, def := range c.Templates {
		if !validAIArchetypes[def.Archetype] {
			return fmt.Errorf("ai_templates %q invalid archetype %q", id, def.Archetype)
		}
		if !validAIFactions[def.Faction] {
			return fmt.Errorf("ai_templates %q invalid faction %q", id, def.Faction)
		}
		if !validAIDispositions[def.Disposition] {
			return fmt.Errorf("ai_templates %q invalid disposition %q", id, def.Disposition)
		}
		if def.Patrol != nil && !validAIPatrolModes[def.Patrol.Mode] {
			return fmt.Errorf("ai_templates %q invalid patrol.mode %q", id, def.Patrol.Mode)
		}
		if def.Combat != nil && !validAIMoveStyles[def.Combat.MoveStyle] {
			return fmt.Errorf("ai_templates %q invalid combat.moveStyle %q", id, def.Combat.MoveStyle)
		}
		for si, sq := range def.Sequences {
			if !validAISeqKinds[sq.Kind] {
				return fmt.Errorf("ai_templates %q sequences[%d] invalid kind %q", id, si, sq.Kind)
			}
		}
		// Detect unknown parents or cycles in Extends chain.
		seen := map[string]bool{id: true}
		parent := def.Extends
		for parent != "" {
			if seen[parent] {
				return fmt.Errorf("ai_templates %q has cyclic extends chain at %q", id, parent)
			}
			pDef, ok := c.Templates[parent]
			if !ok {
				return fmt.Errorf("ai_templates %q extends unknown template %q", id, parent)
			}
			seen[parent] = true
			parent = pDef.Extends
		}
	}
	checkMap := func(label string, m map[string]string) error {
		for k, tid := range m {
			if _, ok := c.Templates[tid]; !ok {
				return fmt.Errorf("ai_templates bindings.%s[%q] references unknown template %q", label, k, tid)
			}
		}
		return nil
	}
	if err := checkMap("byName", c.Bindings.ByName); err != nil {
		return err
	}
	if err := checkMap("byType", c.Bindings.ByType); err != nil {
		return err
	}
	return checkMap("byTier", c.Bindings.ByTier)
}
