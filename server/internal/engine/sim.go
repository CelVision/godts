package engine

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func NewSimWorld(gd *config.GameData) *SimWorld {
	return NewSimWorldWithMode(gd, 20261128, "demo")
}

// NewSimWorldWithSeed initializes an authoritative 30Hz demo-mode world with a room-specific PRNG seed.
func NewSimWorldWithSeed(gd *config.GameData, seed int64) *SimWorld {
	return NewSimWorldWithMode(gd, seed, "demo")
}

// NewSimWorldWithMode initializes an authoritative 30Hz match world in "standard" (35-map 30-min), "quick" (11-map 10-min), or "demo" (sandbox) mode.
func NewSimWorldWithMode(gd *config.GameData, seed int64, mode string) *SimWorld {
	rules := QuickModeRules()
	switch mode {
	case "standard":
		rules = StandardModeRules()
	case "demo":
		rules = DemoModeRules()
	default:
		mode = "quick"
	}
	w := &SimWorld{
		Mode:       mode,
		roundNum:   1,
		gd:         gd,
		aiProfiles: compileAITemplateCatalog(&gd.AITemplates),
		rng:        rand.New(rand.NewSource(seed)),
		nextID:     100,
		history:    NewPositionHistory(),
		zones:      make(map[int]*MapZone),
		actors:     make(map[uint64]*Actor),
		logs:       make(map[uint64][]protocol.LogEventPayload),
		Match: MatchState{
			Rules:       rules,
			Phase:       MatchPhaseActive,
			RestrictSec: rules.RestrictIntervalSec,
			Teams:       make(map[string]string),
			Vars:        make(map[string]any),
		},
	}
	w.seedUniverse()
	return w
}

func (w *SimWorld) MatchSnapshot() MatchState {
	w.mu.Lock()
	defer w.mu.Unlock()
	cp := w.Match
	cp.AreaOrder = append([]int(nil), w.Match.AreaOrder...)
	return cp
}

func (w *SimWorld) allocID() uint64 {
	w.nextID++
	return w.nextID
}

func (w *SimWorld) ActiveMapIDs() []int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]int(nil), w.zoneOrder...)
}

func (w *SimWorld) ZoneChestCount(mapID int) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	z := w.zones[mapID]
	if z == nil {
		return 0
	}
	return len(z.Chests)
}

func (w *SimWorld) seedUniverse() {
	var metas []ActiveMapMeta
	if w.Mode == "standard" {
		metas = DrawStandardModeMaps(w.gd, w.rng)
	} else {
		metas = DrawQuickModeMaps(w.gd, w.rng)
	}
	for _, meta := range metas {
		var sp config.MapSpatial
		if w.gd.MapTemplatesLoaded {
			tmpl := w.gd.MapTemplatesByID[meta.TemplateID]
			if tmpl == nil {
				panic(fmt.Sprintf("seedUniverse: missing required map template %q for slot %d (silent ID%%4 fallback retired)", meta.TemplateID, meta.ID))
			}
			sp = tmpl.Spatial
		} else {
			sp = BuildDefaultMapSpatial(meta)
			if mDef := w.gd.MapsByID[meta.ID]; mDef != nil && meta.BranchIdx >= 0 && meta.BranchIdx < len(mDef.Branches) {
				saved := mDef.Branches[meta.BranchIdx].Spatial
				if len(saved.Obstacles) > 0 || len(saved.Scenery) > 0 || len(saved.Bushes) > 0 {
					sp = saved
				} else if len(saved.ChestPoints) > 0 {
					sp.ChestPoints = append([]config.Vec2(nil), saved.ChestPoints...)
				}
			}
		}
		z := &MapZone{
			Meta:         meta,
			Corpses:      make(map[uint64]*Corpse),
			Items:        make(map[uint64]*GroundItem),
			Traps:        make(map[uint64]*Trap),
			Projectiles:  make(map[uint64]*Projectile),
			Mines:        make(map[uint64]*Mine),
			Obstacles:    append([]config.RectObstacle(nil), sp.Obstacles...),
			TerrainZones: append([]config.RectObstacle(nil), sp.TerrainZones...),
			Bushes:       append([]config.RectObstacle(nil), sp.Bushes...),
			Scenery:      append([]config.SceneryProp(nil), sp.Scenery...),
			ChestAnchors: append([]config.Vec2(nil), sp.ChestPoints...),
		}
		if tmpl := w.gd.MapTemplatesByID[meta.TemplateID]; tmpl != nil {
			compileTemplateV2IntoZone(w.gd, z, tmpl)
		}
		z.RebuildStaticCaches()
		w.stockZoneChestsLocked(z)
		if tmpl := w.gd.MapTemplatesByID[meta.TemplateID]; tmpl != nil {
			w.spawnTemplateDevicesLocked(z, tmpl)
		}
		w.zones[meta.ID] = z
		w.zoneOrder = append(w.zoneOrder, meta.ID)
	}
	w.initMatchScheduleLocked()
	w.seedMapPoolsLocked(0)
	w.spawnInitialWave()
}

func (w *SimWorld) stockZoneChestsLocked(z *MapZone) {
	if z == nil {
		return
	}
	if w.gd != nil && w.gd.MapTemplatesLoaded {
		if tmpl := w.gd.MapTemplatesByID[z.Meta.TemplateID]; tmpl != nil {
			if len(tmpl.Containers) > 0 {
				w.spawnTemplateContainersLocked(z, tmpl)
				return
			}
			if tmpl.AllowEmptyLoot && len(tmpl.Spatial.ChestPoints) == 0 {
				z.Chests = z.Chests[:0]
				return
			}
		}
	}
	var largePts [][2]float64
	for _, cp := range z.ChestAnchors {
		if !circleHitsAnyObstacle(z, cp.X, cp.Y, 1.3) {
			largePts = append(largePts, [2]float64{cp.X, cp.Y})
			if len(largePts) >= 3 {
				break
			}
		}
	}
	if len(largePts) < 2 {
		for _, pt := range [][2]float64{{22, 22}, {68, 68}} {
			if len(largePts) >= 2 {
				break
			}
			px, py := pt[0], pt[1]
			if circleHitsAnyObstacle(z, px, py, 1.3) {
				px, py = w.findSafeSmallChestPos(z)
			}
			largePts = append(largePts, [2]float64{px, py})
		}
	}
	z.Chests = z.Chests[:0]
	if w.Mode == "quick" || w.Mode == "standard" {
		// In live match modes, spawnStageLootAndTrapsLocked(0) packs authentic Stage-0/99 exclusives & high-tier loot cleanly.
		for _, pt := range largePts {
			z.Chests = append(z.Chests, w.newChestFromPrefabLocked("chest_rare", "large", pt[0], pt[1], nil))
		}
		return
	}

	rarePool, groundPool := SplitMapLootForMeta(w.gd, z.Meta)
	for ci, pt := range largePts {
		var boxLoot []config.ItemSpec
		perChest := 5
		for k := 0; k < perChest; k++ {
			if len(rarePool) > 0 {
				it := rarePool[(ci*perChest+k)%len(rarePool)].Clone()
				_ = it.Compile()
				boxLoot = append(boxLoot, it)
			}
		}
		if len(boxLoot) == 0 {
			boxLoot = []config.ItemSpec{
				w.gd.NewItemBySpec(config.ItemSpec{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "精良长刀", Kind: "WK", Effect: 180, Stack: 35}),
			}
		}
		lc := w.newChestFromPrefabLocked("chest_rare", "large", pt[0], pt[1], nil)
		lc.Items = boxLoot
		z.Chests = append(z.Chests, lc)
	}
	smallPts := [][2]float64{{33, 33}, {57, 33}, {33, 57}, {57, 57}}
	for ci, pt := range smallPts {
		sx, sy := pt[0], pt[1]
		if circleHitsAnyObstacle(z, sx, sy, 1.2) {
			sx, sy = w.findSafeSmallChestPos(z)
		}
		var cacheItems []config.ItemSpec
		for k := 0; k < 4 && len(groundPool) > 0; k++ {
			it := groundPool[(ci*4+k)%len(groundPool)].Clone()
			_ = it.Compile()
			cacheItems = append(cacheItems, it)
		}
		sc := w.newChestFromPrefabLocked("chest_supply", "small", sx, sy, nil)
		sc.Items = cacheItems
		z.Chests = append(z.Chests, sc)
	}
}

func (w *SimWorld) seedMapPoolsLocked(stage int) {
	if w.Mode == "quick" || w.Mode == "standard" {
		w.spawnStageLootAndTrapsLocked(stage)
		return
	}
	// Demo mode preserves deterministic 14-point training layout centered around (45,45)
	coords := [][2]float64{
		{40, 44}, {50, 44}, {45, 38}, {45, 51},
		{18, 45}, {72, 45}, {45, 16}, {45, 74},
		{22, 68}, {68, 22}, {33, 20}, {58, 70},
		{10, 10}, {80, 80},
	}
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		_, groundPool := SplitMapLootForMeta(w.gd, z.Meta)
		if mid == 0 {
			craftStarters := []config.ItemSpec{
				w.gd.NewItemBySpec(config.ItemSpec{Name: "杂炊", Kind: "HS", Effect: 60, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "松茸", Kind: "HH", Effect: 40, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "咖喱", Kind: "HS", Effect: 70, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 120, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "针筒", Kind: "Y", Effect: 1, Stack: 2}),
				w.gd.NewItemBySpec(config.ItemSpec{Name: "疗伤药", Kind: "HH", Effect: 80, Stack: 2}),
			}
			for i, pt := range coords {
				var it config.ItemSpec
				if i < len(craftStarters) {
					it = craftStarters[i].Clone()
				} else if len(groundPool) > 0 {
					it = groundPool[(i-len(craftStarters))%len(groundPool)].Clone()
				} else {
					it = w.gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2})
				}
				lx, ly := pt[0], pt[1]
				if circleHitsAnyObstacle(z, lx, ly, 0.7) || pointNearNoSpawnTerrain(z, lx, ly, 1.0) || JudgeSpawnBlockedByZone(z.ZoneRegions, lx, ly, false) {
					lx, ly = w.findSafeLootSpawn(z)
				}
				iid := w.allocID()
				w.addGroundItemLocked(z, &GroundItem{ID: iid, Item: it, X: lx, Y: ly, Tier: "ground"})
			}
		} else {
			for i, pt := range coords {
				var it config.ItemSpec
				if len(groundPool) > 0 {
					it = groundPool[(i+mid)%len(groundPool)].Clone()
				} else {
					it = w.gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2})
				}
				lx, ly := pt[0], pt[1]
				if circleHitsAnyObstacle(z, lx, ly, 0.7) || pointNearNoSpawnTerrain(z, lx, ly, 1.0) || JudgeSpawnBlockedByZone(z.ZoneRegions, lx, ly, false) {
					lx, ly = w.findSafeLootSpawn(z)
				}
				iid := w.allocID()
				w.addGroundItemLocked(z, &GroundItem{ID: iid, Item: it, X: lx, Y: ly, Tier: "ground"})
			}
		}
	}
}

func (w *SimWorld) initMatchScheduleLocked() {
	var others []int
	hasMap0, hasMap33 := false, false
	anchor33 := w.Mode != "standard"
	for _, mid := range w.zoneOrder {
		if mid == 0 {
			hasMap0 = true
		} else if anchor33 && mid == 33 {
			hasMap33 = true
		} else {
			others = append(others, mid)
		}
	}
	w.rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })

	order := make([]int, 0, len(w.zoneOrder))
	if hasMap0 {
		order = append(order, 0)
	}
	if anchor33 && hasMap33 {
		order = append(order, 33)
	}
	order = append(order, others...)

	w.Match.Phase = MatchPhaseActive
	w.Match.RestrictStage = 0
	w.Match.RestrictSec = w.Match.Rules.RestrictIntervalSec
	w.Match.AreaOrder = order
	initClosed := w.Match.Rules.InitialRestricted
	if initClosed > len(order) {
		initClosed = len(order)
	}
	w.Match.RestrictedCount = initClosed
	w.Match.HighDamage = 0
	w.Match.HighPlayer = ""
	w.Match.TopPlayerKills = 0
	w.Match.TopPlayerKiller = ""
	w.Match.RedDefeated = false
	w.Match.RedDefeatedBy = ""
	w.Match.RedDefeatedTarget = ""
	w.Match.RedDefeatedMap = ""
	w.Match.EndingType = ""
	w.Match.EndingReason = ""
	w.Match.WinMode = 0
	w.Match.WinnerName = ""
	w.Match.WinnerIDs = nil
	w.Match.WinnerNames = nil
	w.Match.WinnerUserIDs = nil
	w.Match.DuelStarted = false
	w.Match.ValidPlayers = 0
	w.Match.AlivePlayers = 0
	w.Match.DeadPlayers = 0
	w.Match.PeakPlayers = 0
	w.Match.TotalDeaths = 0
	w.Match.ComboDeathThreshold = w.Match.Rules.DeathLimit
	w.Match.ShopStock = make(map[int]int, len(w.gd.Shops.Items))
	for i, it := range w.gd.Shops.Items {
		if it.Num > 0 {
			w.Match.ShopStock[i] = it.Num
		} else {
			w.Match.ShopStock[i] = -1
		}
	}
	w.Match.ShopStockVer++
	w.Match.StartedAtSimSec = w.SimTimeSec
	w.Match.Hacked = false
	w.Match.HackLeftSec = 0
	w.Match.ConsoleAPI = 0
	w.Match.ConsoleAPIMax = 0
	w.Match.WeatherID = starterWeatherPool[w.rng.Intn(len(starterWeatherPool))]
	w.Match.Teams = make(map[string]string)
	if w.Match.Vars == nil {
		w.Match.Vars = make(map[string]any)
	}
	for i, mid := range order {
		if z := w.zones[mid]; z != nil {
			z.Meta.Restricted = i < initClosed
		}
	}
	w.resetNewsLocked()
}

func (w *SimWorld) wgMagSize() int {
	if p, ok := w.gd.Weapons.Profiles["WG"]; ok && p.MagazineSize > 0 {
		return p.MagazineSize
	}
	return 12
}

func (w *SimWorld) equippedWeaponKey(a *Actor) string {
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "" {
		return "WN"
	}
	k := wep.Kind
	if p, s, ok := ParseCompoundWeaponKeys(k); ok {
		if a.WeaponModeIdx == 1 {
			return s
		}
		return p
	}
	switch {
	case strings.HasPrefix(k, "WK"):
		return "WK"
	case strings.HasPrefix(k, "WP"):
		return "WP"
	case strings.HasPrefix(k, "WN"):
		return "WN"
	case strings.HasPrefix(k, "WB"):
		return "WB"
	case strings.HasPrefix(k, "WC"):
		return "WC"
	case strings.HasPrefix(k, "WJ"):
		return "WJ"
	case strings.HasPrefix(k, "WG"):
		return "WG"
	case strings.HasPrefix(k, "WD"):
		return "WD"
	case strings.HasPrefix(k, "WF"):
		return "WF"
	default:
		return "WN"
	}
}

func (w *SimWorld) isClubWeaponMatched(a *Actor) bool {
	if w.gd.ClubsByID[a.ClubID] == nil {
		return false
	}
	wepKey := w.equippedWeaponKey(a)
	wepClubID, ok := ClubIDForWeaponKind(wepKey)
	return ok && wepClubID == a.ClubID
}

func (w *SimWorld) magSizeForWeapon(wepKey string) int {
	if p, ok := w.gd.Weapons.Profiles[wepKey]; ok && p.MagazineSize > 0 {
		return p.MagazineSize
	}
	return w.wgMagSize()
}

func (w *SimWorld) maxDeployedMines(a *Actor) int {
	base := 1
	if p, ok := w.gd.Weapons.Profiles["WD"]; ok && p.BaseMaxMines > 0 {
		base = p.BaseMaxMines
	}
	if !w.isClubWeaponMatched(a) {
		return base
	}
	return base + a.SkillLevels["wd_multi_mine"]
}

func (w *SimWorld) Step(tickNum uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.currentTick = tickNum
	w.SimTimeSec += Dt

	if w.Match.IsEnded() {
		return
	}

	// Process disconnect grace (demo sandbox) or universal 20-min no-input AFK execution (live matches).
	if w.Mode == "demo" {
		var expiredIDs []uint64
		for id, a := range w.actors {
			if a.IsBot || a.Player == nil || !a.Player.Disconnected {
				continue
			}
			a.Player.DisconnectLeftSec -= Dt
			if a.Player.DisconnectLeftSec <= 0 {
				expiredIDs = append(expiredIDs, id)
			}
		}
		for _, eid := range expiredIDs {
			if a, ok := w.actors[eid]; ok && a.Player != nil && a.Player.AwayInLobby {
				if a.Alive {
					a.HP = 0
					a.Alive = false
					a.Player.Eliminated = true
					w.spawnCorpseLocked(a)
					lw, lwSuffix := w.actorLastWordLocked(a)
					w.broadcastTypedNewsLocked("death32", "kill", fmt.Sprintf("【挂机斩杀】「%s」长时间离线挂机（20分钟），已被系统强制处决！%s", a.Name, lwSuffix), lw)
					w.triggerKillAndLastWordSpeechLocked(nil, a)
				}
			}
			w.removePlayerLocked(eid)
			w.expiredActors = append(w.expiredActors, eid)
			if w.Match.IsEnded() {
				return
			}
		}
	} else {
		var afkKillIDs []uint64
		for id, a := range w.actors {
			if a == nil || a.IsBot || a.Player == nil || !a.Alive || a.Player.Eliminated {
				continue
			}
			idleSec := math.Max(0, w.SimTimeSec-a.Player.LastInputSimSec)
			if a.Player.Disconnected {
				a.Player.DisconnectLeftSec = math.Max(0, InactivityAfkKillSec-idleSec)
			}
			if JudgePlayerAFKKill(w.Mode, w.Match.IsEnded(), a.IsBot, a.Alive, a.Player.Eliminated, idleSec, InactivityAfkKillSec) {
				afkKillIDs = append(afkKillIDs, id)
			}
		}
		if len(afkKillIDs) > 0 {
			sort.Slice(afkKillIDs, func(i, j int) bool { return afkKillIDs[i] < afkKillIDs[j] })
			for _, kid := range afkKillIDs {
				w.executeAfkPlayerLocked(w.actors[kid])
			}
			w.evaluateMatchLifecycleLocked()
			if w.Match.IsEnded() {
				return
			}
		}
	}

	if w.Match.HackLeftSec > 0 {
		w.Match.HackLeftSec -= Dt
		if w.Match.HackLeftSec < 0 {
			w.Match.HackLeftSec = 0
		}
	}

	if w.Match.RestrictSec > 0 {
		w.Match.RestrictSec -= Dt
		if w.Match.RestrictSec <= 0 {
			w.advanceRestrictionStageLocked(true)
			if w.Match.IsEnded() {
				return
			}
		}
	}

	throttleIdleZones := len(w.zones) > 15
	w.syncZoneIndexLocked(true)
	w.zoneIndexTick = tickNum
	w.zoneIndexDirty = false

	for _, a := range w.actors {
		w.tickCooldowns(a)
		if a.Player != nil {
			if a.Player.BgmEventLeft > 0 {
				a.Player.BgmEventLeft = math.Max(0, a.Player.BgmEventLeft-Dt)
				if a.Player.BgmEventLeft == 0 {
					a.Player.BgmEventBook = nil
					a.Player.BgmEventReason = ""
				}
			}
			if a.Player.BgmCombatLeft > 0 {
				a.Player.BgmCombatLeft = math.Max(0, a.Player.BgmCombatLeft-Dt)
				if a.Player.BgmCombatLeft == 0 || a.MapID != a.Player.BgmCombatMapID {
					a.Player.BgmCombatLeft = 0
					a.Player.BgmCombatTag = ""
				}
			}
		}
		if !a.Alive {
			continue
		}
		if a.Player != nil {
			a.Player.SurvivalSec += Dt
		}
		if a.IsBot {
			if throttleIdleZones && !w.isZoneActiveLocked(a.MapID) {
				if (tickNum % 10) != (a.ID % 10) {
					continue
				}
				w.driveBotWithDt(a, Dt*10)
				continue
			}
			w.driveBot(a)
		}
	}

	for _, a := range w.actors {
		if !a.Alive {
			continue
		}
		if a.IsBot && throttleIdleZones && !w.isZoneActiveLocked(a.MapID) {
			if (tickNum % 10) != (a.ID % 10) {
				continue
			}
			w.stepActorWithDt(a, Dt*10)
			a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack
			continue
		}
		if !a.IsBot && (len(a.InputQueue) > 0 || a.LastQueuedSeq > 0) {
			if len(a.InputQueue) > 0 {
				in := a.InputQueue[0]
				a.InputQueue = a.InputQueue[1:]
				in.ActionBit |= a.LastInput.ActionBit & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
				a.LastInput = in
				w.stepActor(a)
				a.ProcessedInputSeq = in.Seq
				a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack

				// Controlled catch-up when a >133ms TCP burst leaves >=4 queued ticks:
				// apply 1 extra movement step without double-ticking cooldowns/DoTs.
				if len(a.InputQueue) >= 4 {
					in2 := a.InputQueue[0]
					a.InputQueue = a.InputQueue[1:]
					w.stepCatchupMoveLocked(a, in2)
				}
			} else {
				holdIn := protocol.InputFrame{
					Seq:        a.LastInput.Seq,
					ClientTick: a.LastInput.ClientTick,
					AimYaw:     a.LastInput.AimYaw,
					AimDistM:   a.LastInput.AimDistM,
					ActionBit:  a.LastInput.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack),
				}
				a.LastInput = holdIn
				w.stepActor(a)
				a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack
			}
			continue
		}
		w.stepActor(a)
		a.LastInput.ActionBit &= protocol.ActionHoldMobility | protocol.ActionHoldAttack
	}

	w.syncZoneIndexLocked(true)
	w.zoneIndexTick = tickNum
	w.zoneIndexDirty = false

	for _, z := range w.zones {
		w.stepProjectiles(z)
		for _, m := range z.Mines {
			if m.ArmLeft > 0 {
				m.ArmLeft -= Dt
				if m.ArmLeft < 0 {
					m.ArmLeft = 0
				}
			}
		}
		w.stepPendingBlastsLocked(z)
		w.stepPendingBarragesLocked(z)
		w.stepGroundHazardsLocked(z)
		w.stepZoneDevicesAndEventsLocked(z)
		if w.isZoneActiveLocked(z.Meta.ID) {
			w.stepMagneticOrbsLocked(z)
		}
		w.decayFX(z)
	}
	if w.aliveHumanCount > 0 {
		w.history.RecordZones(tickNum, w.zones, w.isZoneActiveLocked)
	}
	w.evaluateMatchLifecycleLocked()
}

func isTeleportInvuln(a *Actor) bool {
	return a != nil && a.TeleportActive && a.TeleportLeft <= 2.0
}

func isActorPhasedOrGhost(a *Actor) bool {
	return a != nil && (a.PhaseLeft > 0 || isTeleportInvuln(a))
}

func (w *SimWorld) clearAllNpcAggroLocked(targetID uint64) {
	if targetID == 0 {
		return
	}
	for _, a := range w.actors {
		if a.IsBot && a.NPC != nil && a.NPC.AggroTargetID == targetID {
			a.NPC.AggroTargetID = 0
			a.NPC.AggroTimer = 0
			a.NPC.ProvokeBonusLeft = 0
			a.NPC.HasLastSeen = false
			a.NPC.AlertLeft = 0
			if a.NPC.State == NPCStateCombat || a.NPC.State == NPCStateAlert {
				prof := w.resolveActorAIProfile(a)
				if prof.Patrol.Mode == "guard" {
					a.NPC.State = NPCStateReturn
				} else {
					a.NPC.State = NPCStateIdle
				}
			}
		}
	}
}

func (w *SimWorld) pushLog(id uint64, channel, text string) {
	w.logs[id] = append(w.logs[id], protocol.LogEventPayload{Channel: channel, Text: text})
}

func normalizeVec(x, y float64) (float64, float64) {
	l := math.Hypot(x, y)
	if l < 1e-6 {
		return 0, 0
	}
	return x / l, y / l
}

func normalizeAngle(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a <= -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
