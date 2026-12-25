package engine

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	mrand "math/rand"
	"sort"
	"strings"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

const (
	MaxNaturalTrapsPerSpawn = 16
	MinTrapLootClearanceM   = 3.2
	MinSmallChestSpacingM   = 10.0
	MinGroundLootSpacingM   = 4.2
	LootGridDivs            = 6
	ChestGridDivs           = 4
)

func (w *SimWorld) addGroundItemLocked(z *MapZone, gi *GroundItem) {
	if z == nil || gi == nil {
		return
	}
	_ = gi.Item.Compile()
	if z.Items == nil {
		z.Items = make(map[uint64]*GroundItem)
	}
	z.Items[gi.ID] = gi
	z.ItemGrid.Insert(gi.ID, gi.X, gi.Y)
}

func (w *SimWorld) removeGroundItemLocked(z *MapZone, id uint64) *GroundItem {
	if z == nil || z.Items == nil {
		return nil
	}
	gi, ok := z.Items[id]
	if !ok {
		return nil
	}
	delete(z.Items, id)
	z.ItemGrid.Remove(id, gi.X, gi.Y)
	return gi
}

func newTicketID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	return fmt.Sprintf("tkt-%d", time.Now().UnixNano())
}

// RollEntryStarterLoadout produces an authentic valid.php-derived starter profile:
// 400 HP/SP, Att = 95+r, Def = 105-r, Money = 20, school uniform, random low weapon,
// bread, water, and random food (leaving 3 open bag slots).
func RollEntryStarterLoadout(gd *config.GameData, rng *mrand.Rand, roomID string, userID int64, gender string, restrictStage, areaAdd int) EntryRollTicket {
	if rng == nil {
		rng = mrand.New(mrand.NewSource(time.Now().UnixNano()))
	}
	if gender != "m" && gender != "f" {
		gender = "f"
	}
	r := rng.Intn(16)
	att := 95 + r
	def := 105 - r
	exp := restrictStage * 40

	uniformName := "女生校服"
	if gender == "m" {
		uniformName = "男生校服"
	}
	body := gd.NewItemBySpec(config.ItemSpec{Name: uniformName, Kind: "DB", Effect: 5, Stack: 15})

	var weapon config.ItemSpec
	if tp, ok := gd.LootPools.TieredPools["randomequip"]; ok {
		if pool := tp.Tiers["weaplow"]; len(pool) > 0 {
			for try := 0; try < 10; try++ {
				cand := pool[rng.Intn(len(pool))]
				if cand.Kind != "" && cand.Name != "" {
					weapon = cand.Clone()
					break
				}
			}
		}
	}
	if weapon.Name == "" {
		weapon = gd.NewItemBySpec(config.ItemSpec{Name: "练习用木刀", Kind: "WK", Effect: 55, Stack: 15})
	}
	_ = weapon.Compile()

	var extraFood config.ItemSpec
	if tp, ok := gd.LootPools.TieredPools["randomequip"]; ok {
		if fpool := tp.Tiers["food"]; len(fpool) > 0 {
			for try := 0; try < 10; try++ {
				cand := fpool[rng.Intn(len(fpool))]
				if cand.Kind != "" && cand.Name != "" {
					extraFood = cand.Clone()
					break
				}
			}
		}
	}
	if extraFood.Name == "" {
		extraFood = gd.NewItemBySpec(config.ItemSpec{Name: "杂炊", Kind: "HH", Effect: 100, Stack: 8})
	}
	_ = extraFood.Compile()

	bag := []config.ItemSpec{
		gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 120, Stack: 15}),
		gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 140, Stack: 15}),
		extraFood,
	}
	for i := range bag {
		_ = bag[i].Compile()
	}

	return EntryRollTicket{
		TicketID:  newTicketID(),
		RoomID:    roomID,
		UserID:    userID,
		Gender:    gender,
		BaseAtt:   att,
		BaseDef:   def,
		MaxHP:     400,
		MaxSP:     400,
		Exp:       exp,
		Money:     20,
		Weapon:    weapon,
		Body:      body,
		Bag:       bag,
		ExpiresAt: time.Now().Add(30 * time.Minute).Unix(),
	}
}

func (w *SimWorld) findSafeLootSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	const margin = 4.0
	span := MapSize - margin*2.0
	cellSize := span / float64(LootGridDivs)
	counts := make([]int, LootGridDivs*LootGridDivs)
	for _, gi := range z.Items {
		sx := int(math.Floor((gi.X - margin) / cellSize))
		sy := int(math.Floor((gi.Y - margin) / cellSize))
		if sx < 0 {
			sx = 0
		} else if sx >= LootGridDivs {
			sx = LootGridDivs - 1
		}
		if sy < 0 {
			sy = 0
		} else if sy >= LootGridDivs {
			sy = LootGridDivs - 1
		}
		counts[sy*LootGridDivs+sx]++
	}

	minSpace := MinGroundLootSpacingM
	if len(z.Items) > 150 {
		minSpace = 2.2
	} else if len(z.Items) > 90 {
		minSpace = 3.0
	}
	minSpaceSq := minSpace * minSpace

	type sectorSlot struct {
		sx, sy int
		cnt    int
		tie    int
	}
	sectors := make([]sectorSlot, 0, LootGridDivs*LootGridDivs)
	for sy := 0; sy < LootGridDivs; sy++ {
		for sx := 0; sx < LootGridDivs; sx++ {
			sectors = append(sectors, sectorSlot{sx: sx, sy: sy, cnt: counts[sy*LootGridDivs+sx], tie: w.rng.Int()})
		}
	}
	sort.Slice(sectors, func(i, j int) bool {
		if sectors[i].cnt != sectors[j].cnt {
			return sectors[i].cnt < sectors[j].cnt
		}
		return sectors[i].tie < sectors[j].tie
	})

	isValidSpot := func(x, y float64) (bool, float64) {
		if circleHitsAnyObstacle(z, x, y, 0.75) || pointNearNoSpawnTerrain(z, x, y, 1.2) || JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, false) {
			return false, 0
		}
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < MinTrapLootClearanceM*MinTrapLootClearanceM {
				return false, 0
			}
		}
		for _, ch := range z.Chests {
			if TorusDistSq(x, y, ch.X, ch.Y, MapSize) < 2.2*2.2 {
				return false, 0
			}
		}
		nearestSq := 1e12
		nearby := z.ItemGrid.QueryRadius(x, y, minSpace)
		for _, iid := range nearby {
			if gi := z.Items[iid]; gi != nil {
				if d2 := TorusDistSq(x, y, gi.X, gi.Y, MapSize); d2 < nearestSq {
					nearestSq = d2
				}
			}
		}
		return true, nearestSq
	}

	bestX, bestY := 0.0, 0.0
	bestDistSq := -1.0
	maxSectors := 6
	if len(sectors) < maxSectors {
		maxSectors = len(sectors)
	}
	for si := 0; si < maxSectors; si++ {
		sec := sectors[si]
		x0 := margin + float64(sec.sx)*cellSize
		y0 := margin + float64(sec.sy)*cellSize
		for attempt := 0; attempt < 16; attempt++ {
			x := x0 + w.rng.Float64()*cellSize
			y := y0 + w.rng.Float64()*cellSize
			ok, d2 := isValidSpot(x, y)
			if !ok {
				continue
			}
			if d2 >= minSpaceSq {
				return x, y
			}
			if d2 > bestDistSq {
				bestDistSq = d2
				bestX, bestY = x, y
			}
		}
	}
	if bestDistSq >= 0 {
		return bestX, bestY
	}
	for attempt := 0; attempt < 64; attempt++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if !circleHitsAnyObstacle(z, x, y, 0.75) && !pointNearNoSpawnTerrain(z, x, y, 1.0) && !JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, false) {
			return x, y
		}
	}
	return MapCenter, MapCenter
}

func (w *SimWorld) findSafeSmallChestPos(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	const margin = 6.0
	span := MapSize - margin*2.0
	cellSize := span / float64(ChestGridDivs)
	counts := make([]int, ChestGridDivs*ChestGridDivs)
	for _, ch := range z.Chests {
		sx := int(math.Floor((ch.X - margin) / cellSize))
		sy := int(math.Floor((ch.Y - margin) / cellSize))
		if sx < 0 {
			sx = 0
		} else if sx >= ChestGridDivs {
			sx = ChestGridDivs - 1
		}
		if sy < 0 {
			sy = 0
		} else if sy >= ChestGridDivs {
			sy = ChestGridDivs - 1
		}
		counts[sy*ChestGridDivs+sx]++
	}
	type cSlot struct {
		sx, sy int
		cnt    int
		tie    int
	}
	sectors := make([]cSlot, 0, ChestGridDivs*ChestGridDivs)
	for sy := 0; sy < ChestGridDivs; sy++ {
		for sx := 0; sx < ChestGridDivs; sx++ {
			sectors = append(sectors, cSlot{sx: sx, sy: sy, cnt: counts[sy*ChestGridDivs+sx], tie: w.rng.Int()})
		}
	}
	sort.Slice(sectors, func(i, j int) bool {
		if sectors[i].cnt != sectors[j].cnt {
			return sectors[i].cnt < sectors[j].cnt
		}
		return sectors[i].tie < sectors[j].tie
	})

	chestClearSq := MinSmallChestSpacingM * MinSmallChestSpacingM
	bestX, bestY := 0.0, 0.0
	bestMinSq := -1.0
	for si := 0; si < len(sectors) && si < 8; si++ {
		sec := sectors[si]
		x0 := margin + float64(sec.sx)*cellSize
		y0 := margin + float64(sec.sy)*cellSize
		for attempt := 0; attempt < 12; attempt++ {
			x := x0 + w.rng.Float64()*cellSize
			y := y0 + w.rng.Float64()*cellSize
			if circleHitsAnyObstacle(z, x, y, 1.4) || pointNearNoSpawnTerrain(z, x, y, 1.4) || JudgeSmallChestBlockedByZone(z.ZoneRegions, x, y) || TorusDistSq(x, y, MapCenter, MapCenter, MapSize) < 5.5*5.5 {
				continue
			}
			minSq := 1e12
			for _, ch := range z.Chests {
				if d2 := TorusDistSq(x, y, ch.X, ch.Y, MapSize); d2 < minSq {
					minSq = d2
				}
			}
			if minSq >= chestClearSq {
				return x, y
			}
			if minSq > bestMinSq {
				bestMinSq = minSq
				bestX, bestY = x, y
			}
		}
	}
	if bestMinSq >= 6.5*6.5 {
		return bestX, bestY
	}
	// Fallback relaxed clearance (5.5m)
	for attempt := 0; attempt < 48; attempt++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if !circleHitsAnyObstacle(z, x, y, 1.2) && !pointNearNoSpawnTerrain(z, x, y, 1.2) && !JudgeSmallChestBlockedByZone(z.ZoneRegions, x, y) && TorusDistSq(x, y, MapCenter, MapCenter, MapSize) >= 5.0*5.0 {
			return x, y
		}
	}
	if bestMinSq >= 0 {
		return bestX, bestY
	}
	return MapCenter, MapCenter
}

// findSafeTrapSpawn places natural map traps exclusively in areas free of supplies, chests, and obstacles.
func (w *SimWorld) findSafeTrapSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return 18, MapCenter
	}
	clearanceSq := MinTrapLootClearanceM * MinTrapLootClearanceM
	for attempt := 0; attempt < 64; attempt++ {
		x := 3.5 + w.rng.Float64()*(MapSize-7.0)
		y := 3.5 + w.rng.Float64()*(MapSize-7.0)
		if circleHitsAnyObstacle(z, x, y, 0.8) || pointNearNoSpawnTerrain(z, x, y, 0.9) || JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, true) {
			continue
		}
		blocked := false
		for _, ch := range z.Chests {
			if TorusDistSq(x, y, ch.X, ch.Y, MapSize) < clearanceSq {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		nearbyItems := z.ItemGrid.QueryRadius(x, y, MinTrapLootClearanceM)
		for _, iid := range nearbyItems {
			if gi := z.Items[iid]; gi != nil {
				if TorusDistSq(x, y, gi.X, gi.Y, MapSize) < clearanceSq {
					blocked = true
					break
				}
			}
		}
		if blocked {
			continue
		}
		return x, y
	}
	// Fallback pass with relaxed 1.8m clearance so trap still avoids direct overlap
	for attempt := 0; attempt < 24; attempt++ {
		x := 4.0 + w.rng.Float64()*(MapSize-8.0)
		y := 4.0 + w.rng.Float64()*(MapSize-8.0)
		if !circleHitsAnyObstacle(z, x, y, 0.7) && !pointNearNoSpawnTerrain(z, x, y, 0.8) && !JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, true) {
			return x, y
		}
	}
	return 10.0 + w.rng.Float64()*(MapSize-20.0), 10.0 + w.rng.Float64()*(MapSize-20.0)
}

func sameFlagSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func addStackedChestItem(ch *Chest, it config.ItemSpec) {
	if ch == nil {
		return
	}
	it = it.Clone()
	_ = it.Compile()
	if !IsEquipmentKind(it.Kind) && it.Stack > 0 && it.Meta == "" {
		for i := range ch.Items {
			ex := &ch.Items[i]
			if ex.Name == it.Name && ex.Kind == it.Kind && ex.Effect == it.Effect &&
				ex.Meta == "" && ex.Stack > 0 && ex.Stack+it.Stack <= 15 &&
				sameFlagSlice(ex.Flags, it.Flags) {
				ex.Stack += it.Stack
				if ex.MaxStack >= 0 && ex.Stack > ex.MaxStack {
					ex.MaxStack = ex.Stack
				}
				return
			}
		}
	}
	ch.Items = append(ch.Items, it)
}

func isDirectMapSpawn(sp config.MapItemSpawn) bool {
	if sp.SpawnTier == "ground_forced" || sp.SpawnTier == "ground_hidden" {
		return true
	}
	kind := strings.ToUpper(strings.TrimSpace(sp.Item.Kind))
	return strings.HasPrefix(kind, "TO") || strings.HasPrefix(strings.ToLower(sp.Item.TemplateID), "trp_to_")
}

// spawnStageLootAndTrapsLocked replicates PHPDTS rs_game(16) map loot & map_99 distribution
// with clear container vs ground separation:
//   - Per-map fixed items (map_XX) are stacked inside Large Chests (rare gear) & Small Chests (map supplies),
//     preserving ground anchors such as Map 0 煤气罐 on the floor.
//   - Global random pool items (map_99) scatter directly on open ground across non-norandom_drop maps.
func (w *SimWorld) spawnStageLootAndTrapsLocked(stage int) {
	noCoal := w.Match.GetFlag("nocoal")

	type trapOrder struct {
		zone *MapZone
		item config.ItemSpec
	}
	var pendingTraps []trapOrder

	mapRareByMap := make(map[int][]config.ItemSpec, len(w.zoneOrder))
	mapRegularByMap := make(map[int][]config.ItemSpec, len(w.zoneOrder))
	groundAnchorByMap := make(map[int][]config.ItemSpec)
	hiddenAnchorByMap := make(map[int][]config.ItemSpec)

	enqueueMapFixedItem := func(mid int, sp config.MapItemSpawn) {
		cnt := sp.Count
		if cnt <= 0 {
			return
		}
		if strings.HasPrefix(sp.Item.Kind, "TO") {
			if cnt > MaxNaturalTrapsPerSpawn {
				cnt = MaxNaturalTrapsPerSpawn
			}
			z := w.zones[mid]
			for j := 0; j < cnt; j++ {
				pendingTraps = append(pendingTraps, trapOrder{zone: z, item: sp.Item})
			}
			return
		}
		for j := 0; j < cnt; j++ {
			itCopy := sp.Item.Clone()
			_ = itCopy.Compile()
			if mid == 0 && itCopy.EffectiveOriginName() == "煤气罐" {
				groundAnchorByMap[mid] = append(groundAnchorByMap[mid], itCopy)
				continue
			}
			switch classifyMapSpawnTier(sp) {
			case "ground_hidden":
				hiddenAnchorByMap[mid] = append(hiddenAnchorByMap[mid], itCopy)
			case "ground_forced":
				groundAnchorByMap[mid] = append(groundAnchorByMap[mid], itCopy)
			case "large_chest":
				mapRareByMap[mid] = append(mapRareByMap[mid], itCopy)
			default:
				mapRegularByMap[mid] = append(mapRegularByMap[mid], itCopy)
			}
		}
	}

	// 0. Broadcast-driven dormant awakening & authored multi-pool allocation (L1/L2).
	handledAuthored := w.awakenDormantContainersAndRunPoolsLocked(stage)

	// 1. Collect per-map fixed items directly from the bound MapTemplate (smooth migration onto chest_rare / chest_supply).
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || (stage > 0 && mid != 0 && z.Meta.Restricted) {
			continue
		}
		var spawns []config.MapItemSpawn
		if w.gd.MapTemplatesLoaded {
			tmpl := w.gd.MapTemplatesByID[z.Meta.TemplateID]
			if tmpl == nil {
				continue
			}
			spawns = tmpl.ItemSpawns
		} else {
			mDef := w.gd.MapsByID[mid]
			if mDef == nil || z.Meta.BranchIdx < 0 || z.Meta.BranchIdx >= len(mDef.Branches) {
				continue
			}
			spawns = mDef.Branches[z.Meta.BranchIdx].ItemSpawns
			if len(spawns) == 0 && len(mDef.Branches) > 0 {
				spawns = mDef.Branches[0].ItemSpawns
			}
		}
		for _, sp := range spawns {
			if sp.AreaStage != stage && sp.AreaStage != 99 {
				continue
			}
			if handledAuthored[mid] && !isDirectMapSpawn(sp) {
				continue
			}
			if mid == 0 && sp.Item.EffectiveOriginName() == "煤气罐" && noCoal {
				continue
			}
			enqueueMapFixedItem(mid, sp)
		}
	}

	// 2. Pack map-fixed items strictly inside each zone's Large Chests (rare) & Small Chests (regular).
	const maxLargeChestSlots = 12
	var highFallbackPool []config.ItemSpec
	if stage == 0 {
		if re, ok := w.gd.LootPools.TieredPools["randomequip"]; ok {
			highFallbackPool = re.Tiers["itemhigh"]
		}
	}
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || (stage > 0 && mid != 0 && z.Meta.Restricted) {
			continue
		}

		for _, it := range groundAnchorByMap[mid] {
			lx, ly := w.findSafeLootSpawn(z)
			w.addGroundItemLocked(z, &GroundItem{ID: w.allocID(), Item: it, X: lx, Y: ly, Tier: "ground"})
		}
		for _, it := range hiddenAnchorByMap[mid] {
			lx, ly := w.findHiddenLootSpawnLocked(z, it)
			w.addGroundItemLocked(z, &GroundItem{ID: w.allocID(), Item: it, X: lx, Y: ly, Tier: "ground_hidden"})
		}
		if handledAuthored[mid] {
			continue
		}

		var largeChests []*Chest
		var activeAuthored []*Chest
		for _, ch := range z.Chests {
			if ch == nil || ch.Opened || JudgeContainerDormant(ch.Dormant, ch.UnlockStage, stage) {
				continue
			}
			if ch.ContainerID != "" && ch.ContainerID != "chest_rare" && ch.ContainerID != "chest_supply" {
				activeAuthored = append(activeAuthored, ch)
			}
			if ch.Tier == "large" && len(ch.Items) < maxLargeChestSlots {
				largeChests = append(largeChests, ch)
			}
		}
		rareList := mapRareByMap[mid]
		if stage > 0 && len(largeChests) == 0 && len(rareList) >= 3 && len(activeAuthored) == 0 {
			lx, ly := w.findSafeSmallChestPos(z)
			lc := w.newChestFromPrefabLocked("chest_rare", "large", lx, ly, nil)
			z.Chests = append(z.Chests, lc)
			largeChests = append(largeChests, lc)
		}

		largeCaps := make([]int, len(largeChests))
		for i, lc := range largeChests {
			largeCaps[i] = remainingChestCapacity(lc)
		}
		priRare, _, overflowRare := AllocateDeckToContainers(rareList, largeCaps, nil)
		for i, items := range priRare {
			for _, it := range items {
				addStackedChestItem(largeChests[i], it)
			}
		}
		if len(overflowRare) > 0 {
			mapRegularByMap[mid] = append(mapRegularByMap[mid], overflowRare...)
		}
		if stage == 0 && len(highFallbackPool) > 0 {
			for ci, lc := range largeChests {
				for k := 0; len(lc.Items) < 3 && k < len(highFallbackPool); k++ {
					cand := highFallbackPool[(ci*3+k+mid)%len(highFallbackPool)]
					addStackedChestItem(lc, cand)
				}
			}
		}

		regList := mapRegularByMap[mid]
		if len(regList) == 0 {
			continue
		}
		var smallChests []*Chest
		var smallCaps []int
		// First reuse existing authored small/regular containers on the template so opening them yields real loot.
		// On stage > 0, prioritize containers newly awakened at this restriction stage.
		for pass := 0; pass < 2; pass++ {
			for _, ch := range z.Chests {
				if ch == nil || ch.Tier == "large" || ch.Opened || JudgeContainerDormant(ch.Dormant, ch.UnlockStage, stage) {
					continue
				}
				isNewlyAwakened := stage > 0 && ch.UnlockStage == stage
				if (pass == 0 && !isNewlyAwakened) || (pass == 1 && isNewlyAwakened) {
					continue
				}
				if rem := remainingChestCapacity(ch); rem > 0 {
					smallChests = append(smallChests, ch)
					smallCaps = append(smallCaps, rem)
				}
			}
		}
		if len(smallChests) == 0 && len(activeAuthored) == 0 {
			wantChests := len(regList) / 8
			if stage == 0 {
				if wantChests < 2 {
					wantChests = 2
				}
				if wantChests > 12 {
					wantChests = 12
				}
			} else {
				if wantChests < 1 {
					wantChests = 1
				}
				if wantChests > 4 {
					wantChests = 4
				}
			}
			if wantChests > len(regList) {
				wantChests = len(regList)
			}
			smallChests = make([]*Chest, 0, wantChests)
			smallCaps = make([]int, 0, wantChests)
			perSmallCap := 8
			if needed := (len(regList) + wantChests - 1) / wantChests; needed > perSmallCap {
				perSmallCap = needed
			}
			for ci := 0; ci < wantChests; ci++ {
				sx, sy := w.findSafeSmallChestPos(z)
				sc := w.newChestFromPrefabLocked("chest_supply", "small", sx, sy, nil)
				if sc.Capacity < perSmallCap {
					sc.Capacity = perSmallCap
				}
				z.Chests = append(z.Chests, sc)
				smallChests = append(smallChests, sc)
				smallCaps = append(smallCaps, sc.Capacity)
			}
		}
		smallAlloc, _, groundSmallOv := AllocateDeckToContainers(regList, smallCaps, nil)
		for i, items := range smallAlloc {
			for _, it := range items {
				addStackedChestItem(smallChests[i], it)
			}
		}
		// Per governance rule, overflow on authored maps expands existing bespoke container capacity
		// instead of scattering generic chest_supply placeholder boxes at random coordinates.
		if len(groundSmallOv) > 0 && len(activeAuthored) > 0 {
			expandTargets := make([]*Chest, 0, len(activeAuthored))
			for pass := 0; pass < 2; pass++ {
				for _, ch := range activeAuthored {
					isNewlyAwakened := stage > 0 && ch.UnlockStage == stage
					if (pass == 0 && !isNewlyAwakened) || (pass == 1 && isNewlyAwakened) {
						continue
					}
					expandTargets = append(expandTargets, ch)
				}
			}
			for i, it := range groundSmallOv {
				target := expandTargets[i%len(expandTargets)]
				addStackedChestItem(target, it)
				if len(target.Items) > target.Capacity {
					target.Capacity = len(target.Items)
				}
			}
			groundSmallOv = nil
		}
		// Fallback solely for unauthored templates (b1 DLC branches with zero bespoke containers).
		for len(groundSmallOv) > 0 {
			sx, sy := w.findSafeSmallChestPos(z)
			sc := w.newChestFromPrefabLocked("chest_supply", "small", sx, sy, nil)
			take := sc.Capacity
			if take <= 0 {
				take = 8
			}
			if take > len(groundSmallOv) {
				take = len(groundSmallOv)
			}
			for _, it := range groundSmallOv[:take] {
				addStackedChestItem(sc, it)
			}
			groundSmallOv = groundSmallOv[take:]
			z.Chests = append(z.Chests, sc)
		}
	}

	// 3. Scatter map_99 global random pool evenly across non-norandom_drop maps via stratified round-robin.
	var dropPool []*MapZone
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || z.Meta.NoRandomDrop {
			continue
		}
		if stage > 0 && z.Meta.Restricted {
			continue
		}
		dropPool = append(dropPool, z)
	}
	if len(dropPool) > 0 {
		w.rng.Shuffle(len(dropPool), func(i, j int) { dropPool[i], dropPool[j] = dropPool[j], dropPool[i] })
		if m99 := w.gd.MapsByID[99]; m99 != nil && len(m99.Branches) > 0 {
			buckets := make([][]config.ItemSpec, 5) // weapon, armor, heal, ammo, other
			bucketFor := func(kind string) int {
				switch {
				case strings.HasPrefix(kind, "W"):
					return 0
				case strings.HasPrefix(kind, "D") || strings.HasPrefix(kind, "A") || strings.HasPrefix(kind, "ss"):
					return 1
				case strings.HasPrefix(kind, "H") || strings.HasPrefix(kind, "P"):
					return 2
				case strings.HasPrefix(kind, "G"):
					return 3
				default:
					return 4
				}
			}
			densityScale := JudgeModeDensityScale(w.Mode, len(w.zones))
			trapCursor := 0
			for _, sp := range m99.Branches[0].ItemSpawns {
				if sp.AreaStage != stage && sp.AreaStage != 99 {
					continue
				}
				cnt := sp.Count
				if cnt <= 0 {
					continue
				}
				if densityScale < 1.0 && !strings.HasPrefix(sp.Item.Kind, "TO") {
					scaled := int(math.Round(float64(cnt) * densityScale))
					if scaled < 1 {
						scaled = 1
					}
					cnt = scaled
				}
				if strings.HasPrefix(sp.Item.Kind, "TO") {
					if cnt > len(dropPool) {
						cnt = len(dropPool)
					}
					for j := 0; j < cnt; j++ {
						rz := dropPool[trapCursor%len(dropPool)]
						trapCursor++
						pendingTraps = append(pendingTraps, trapOrder{zone: rz, item: sp.Item})
					}
					continue
				}
				bi := bucketFor(sp.Item.Kind)
				for j := 0; j < cnt; j++ {
					itCopy := sp.Item.Clone()
					_ = itCopy.Compile()
					buckets[bi] = append(buckets[bi], itCopy)
				}
			}
			for bi := range buckets {
				b := buckets[bi]
				w.rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
			}
			var allGlobal []config.ItemSpec
			idx := make([]int, len(buckets))
			for {
				progressed := false
				for bi := range buckets {
					if idx[bi] < len(buckets[bi]) {
						allGlobal = append(allGlobal, buckets[bi][idx[bi]])
						idx[bi]++
						progressed = true
					}
				}
				if !progressed {
					break
				}
			}
			allGlobal = w.packGlobalRandomContainersLocked(dropPool, allGlobal, stage)
			for i, itCopy := range allGlobal {
				rz := dropPool[i%len(dropPool)]
				lx, ly := w.findSafeLootSpawn(rz)
				w.addGroundItemLocked(rz, &GroundItem{
					ID:   w.allocID(),
					Item: itCopy,
					X:    lx,
					Y:    ly,
					Tier: "ground",
				})
			}
		}
	}

	// 4. Place all natural traps AFTER chests & ground items so clearance stays wide.
	for _, ord := range pendingTraps {
		if ord.zone == nil {
			continue
		}
		if ord.zone.Traps == nil {
			ord.zone.Traps = make(map[uint64]*Trap)
		}
		tx, ty := w.findSafeTrapSpawn(ord.zone)
		tid := w.allocID()
		ord.zone.Traps[tid] = &Trap{
			ID:      tid,
			OwnerID: 0, // natural trap: NPCs never trigger!
			Name:    ord.item.Name,
			Kind:    ord.item.Kind,
			Effect:  ord.item.Effect,
			X:       tx,
			Y:       ty,
			RadiusM: TrapTriggerRadiusM,
			Flags:   append([]string(nil), ord.item.Flags...),
		}
	}
}

func (w *SimWorld) pickDefaultOpenSpawnMapLocked(preferID int) int {
	if preferID > 0 {
		if z := w.zones[preferID]; z != nil && !z.Meta.Restricted && !z.Meta.NoEscTP {
			return preferID
		}
	}
	var candidates []int
	for _, mid := range w.zoneOrder {
		if mid == 0 {
			continue
		}
		if z := w.zones[mid]; z != nil && !z.Meta.Restricted && !z.Meta.NoEscTP {
			candidates = append(candidates, mid)
		}
	}
	if len(candidates) > 0 {
		return candidates[w.rng.Intn(len(candidates))]
	}
	var fallback []int
	for _, mid := range w.zoneOrder {
		if z := w.zones[mid]; z != nil && !z.Meta.Restricted {
			fallback = append(fallback, mid)
		}
	}
	if len(fallback) > 0 {
		return fallback[w.rng.Intn(len(fallback))]
	}
	return 0
}

// FindOpenActorSpawn returns an obstacle-free, trap-free, well-separated randomized spawn inside target zone
// so initial NPCs and evacuated actors scatter evenly without camping fixed map anchors.
func (w *SimWorld) FindOpenActorSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0
	for attempt := 0; attempt < 48; attempt++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.3) || pointNearNoSpawnTerrain(z, x, y, 0.6) || JudgeNpcForbidden(z.ZoneRegions, x, y) {
			continue
		}
		trapNear := false
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 2.5*2.5 {
				trapNear = true
				break
			}
		}
		if trapNear {
			continue
		}
		minD2 := 1e12
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		if minD2 >= 10.0*10.0 {
			return x, y
		}
		if minD2 > bestMinD2 {
			bestMinD2 = minD2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return w.findSafeSpawn(z)
}

func (w *SimWorld) StoryOpeningLines() []string {
	if w != nil && w.gd != nil && len(w.gd.Dialogues.EntryStories.LiangliangWelcome) > 0 {
		return append([]string(nil), w.gd.Dialogues.EntryStories.LiangliangWelcome...)
	}
	return []string{
		"“欢迎参加本次ACFUN动漫祭。”",
		"“我是本次ACFUN动漫祭的工作人员，你可以叫我「亮亮」。”",
		"“本次动漫祭不同于以往，各项活动将采用虚拟现实系统进行。”",
		"“请参加者如实填写身份资料，以便领取神经接入装置。身份资料请填写在下面。”",
	}
}

// MapsStatusSnapshot returns read-only live map states for the valid entry registration view.
func (w *SimWorld) MapsStatusSnapshot() []protocol.MapListEntry {
	w.mu.Lock()
	defer w.mu.Unlock()
	nextMapIDs := w.Match.NextRestrictMapIDs()
	nextSet := make(map[int]bool, len(nextMapIDs))
	for _, nid := range nextMapIDs {
		nextSet[nid] = true
	}
	out := make([]protocol.MapListEntry, 0, len(w.zoneOrder))
	for _, mid := range w.zoneOrder {
		mz := w.zones[mid]
		if mz == nil {
			continue
		}
		nCnt := 0
		for _, a := range w.actors {
			if a.Alive && a.MapID == mid && a.IsBot {
				nCnt++
			}
		}
		out = append(out, protocol.MapListEntry{
			ID:             mz.Meta.ID,
			Name:           mz.Meta.Name,
			TemplateID:     mz.Meta.TemplateID,
			BiomeID:        mz.Meta.BiomeID,
			Thumbnail:      mz.Meta.Thumbnail,
			Tag:            mz.Meta.Tag,
			Description:    mz.Meta.Description,
			GridCoord:      mz.Meta.GridCoord,
			IsDeepZone:     mz.Meta.IsDeepZone,
			Restricted:     mz.Meta.Restricted,
			NextRestricted: nextSet[mz.Meta.ID],
			IsShop:         mz.Meta.IsShop,
			NpcCount:       nCnt,
		})
	}
	return out
}
