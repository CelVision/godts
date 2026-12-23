package engine

import (
	"math"
	"strings"

	"dts2d/internal/config"
)

func (w *SimWorld) applyDamage(att, target *Actor, rawDmg, trueDmg int, src, ailment string) {
	w.ResolveCombatHit(att, target, CombatOpts{
		WeaponKey:   w.equippedWeaponKey(att),
		DmgMult:     1.0,
		TrueDmg:     trueDmg,
		ExtraEx:     ailment,
		SourceLabel: src,
	})
}

func (w *SimWorld) effectiveAtt(a *Actor) int {
	att := a.BaseAtt
	if wep := a.Equipment["weapon"]; wep != nil {
		att += wep.Effect / 6
	}
	if strings.Contains(a.Injuries, "a") {
		att = int(float64(att) * 0.8)
	}
	att = int(math.Round(float64(att) * WeatherAttackFactor(w.gd, w.Match.WeatherID)))
	if att < 1 {
		att = 1
	}
	return att
}

func (w *SimWorld) effectiveDef(a *Actor) int {
	def := a.BaseDef + calcClub1WeaponDef(a)
	for _, slot := range []string{"body", "head", "arm", "foot", "accessory"} {
		if eq := a.Equipment[slot]; eq != nil {
			def += eq.Effect / 8
		}
	}
	if strings.Contains(a.Injuries, "b") {
		def = int(float64(def) * 0.8)
	}
	def = int(math.Round(float64(def) * WeatherDefendFactor(w.gd, w.Match.WeatherID)))
	if def < 0 {
		def = 0
	}
	return def
}

func resolveObstacleOverlap(z *MapZone, cx, cy, r float64) (float64, float64) {
	if z == nil || (len(z.Obstacles) == 0 && len(z.ContainerColliders) == 0 && len(z.DoorColliders) == 0 && len(z.TerrainZones) == 0) || !circleHitsAnyObstacle(z, cx, cy, r) {
		return cx, cy
	}
	pushOut := func(list []config.RectObstacle) bool {
		for _, ob := range list {
			if !JudgeObstacleBlocksMove(ob) {
				continue
			}
			ox := ob.X + ob.W*0.5
			oy := ob.Y + ob.H*0.5
			rx := ox + WrapDelta(cx-ox, MapSize)
			ry := oy + WrapDelta(cy-oy, MapSize)
			closestX := math.Max(ob.X, math.Min(rx, ob.X+ob.W))
			closestY := math.Max(ob.Y, math.Min(ry, ob.Y+ob.H))
			dx := rx - closestX
			dy := ry - closestY
			d2 := dx*dx + dy*dy
			if d2 >= r*r {
				continue
			}
			if d2 > 1e-12 {
				d := math.Sqrt(d2)
				push := (r - d) + 1e-4
				cx = WrapCoord(cx+(dx/d)*push, MapSize)
				cy = WrapCoord(cy+(dy/d)*push, MapSize)
			} else {
				// Circle center is inside the rectangle; push out along the shortest axis to an edge.
				leftDist := rx - ob.X
				rightDist := (ob.X + ob.W) - rx
				topDist := ry - ob.Y
				botDist := (ob.Y + ob.H) - ry
				minDist := leftDist
				px, py := -(leftDist + r + 1e-4), 0.0
				if rightDist < minDist {
					minDist = rightDist
					px, py = rightDist+r+1e-4, 0
				}
				if topDist < minDist {
					minDist = topDist
					px, py = 0, -(topDist + r + 1e-4)
				}
				if botDist < minDist {
					px, py = 0, botDist+r+1e-4
				}
				cx = WrapCoord(cx+px, MapSize)
				cy = WrapCoord(cy+py, MapSize)
			}
			if !circleHitsAnyObstacle(z, cx, cy, r) {
				return true
			}
		}
		return false
	}
	if !pushOut(z.Obstacles) && !pushOut(z.ContainerColliders) && !pushOut(z.DoorColliders) {
		pushOut(z.TerrainZones)
	}
	return cx, cy
}

func (w *SimWorld) moveActorWithSlide(z *MapZone, a *Actor, dx, dy float64) {
	if dx == 0 && dy == 0 {
		return
	}
	r := a.RadiusM
	if r <= 0 {
		r = ActorRadius
	}
	a.X, a.Y = resolveObstacleOverlap(z, a.X, a.Y, r)
	if dx != 0 {
		nx := WrapCoord(a.X+dx, MapSize)
		if !circleHitsAnyObstacle(z, nx, a.Y, r) {
			a.X = nx
		} else {
			lo, hi := 0.0, 1.0
			for i := 0; i < 5; i++ {
				mid := 0.5 * (lo + hi)
				tx := WrapCoord(a.X+dx*mid, MapSize)
				if !circleHitsAnyObstacle(z, tx, a.Y, r) {
					lo = mid
				} else {
					hi = mid
				}
			}
			if lo > 0 {
				a.X = WrapCoord(a.X+dx*lo, MapSize)
			}
		}
	}
	if dy != 0 {
		ny := WrapCoord(a.Y+dy, MapSize)
		if !circleHitsAnyObstacle(z, a.X, ny, r) {
			a.Y = ny
		} else {
			lo, hi := 0.0, 1.0
			for i := 0; i < 5; i++ {
				mid := 0.5 * (lo + hi)
				ty := WrapCoord(a.Y+dy*mid, MapSize)
				if !circleHitsAnyObstacle(z, a.X, ty, r) {
					lo = mid
				} else {
					hi = mid
				}
			}
			if lo > 0 {
				a.Y = WrapCoord(a.Y+dy*lo, MapSize)
			}
		}
	}
}

func (w *SimWorld) samplePointInSafeRegions(z *MapZone) (float64, float64, bool) {
	if z == nil || len(z.ZoneRegions) == 0 {
		return 0, 0, false
	}
	var safe []config.ZoneRegion
	for _, zr := range z.ZoneRegions {
		if JudgeRegionHasTag(zr, "player_tp_safe") {
			safe = append(safe, zr)
		}
	}
	if len(safe) == 0 {
		return 0, 0, false
	}
	for try := 0; try < 16; try++ {
		zr := safe[w.rng.Intn(len(safe))]
		switch zr.Shape {
		case "rect":
			if zr.W <= 0 || zr.H <= 0 {
				continue
			}
			x := zr.X + w.rng.Float64()*zr.W
			y := zr.Y + w.rng.Float64()*zr.H
			return WrapCoord(x, MapSize), WrapCoord(y, MapSize), true
		case "circle":
			if zr.R <= 0 {
				continue
			}
			ang := w.rng.Float64() * 2.0 * math.Pi
			rad := math.Sqrt(w.rng.Float64()) * zr.R
			return WrapCoord(zr.CX+math.Cos(ang)*rad, MapSize), WrapCoord(zr.CY+math.Sin(ang)*rad, MapSize), true
		case "polygon":
			if len(zr.Points) < 3 {
				continue
			}
			x0, x1 := zr.Points[0].X, zr.Points[0].X
			y0, y1 := zr.Points[0].Y, zr.Points[0].Y
			for _, pt := range zr.Points[1:] {
				if pt.X < x0 {
					x0 = pt.X
				}
				if pt.X > x1 {
					x1 = pt.X
				}
				if pt.Y < y0 {
					y0 = pt.Y
				}
				if pt.Y > y1 {
					y1 = pt.Y
				}
			}
			for ptTry := 0; ptTry < 12; ptTry++ {
				px := x0 + w.rng.Float64()*(x1-x0)
				py := y0 + w.rng.Float64()*(y1-y0)
				if JudgePointInPolygon(px, py, zr.Points) {
					return WrapCoord(px, MapSize), WrapCoord(py, MapSize), true
				}
			}
		}
	}
	return 0, 0, false
}

func (w *SimWorld) findSafeSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	isTrapClear := func(x, y float64) bool {
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 2.5*2.5 {
				return false
			}
		}
		return true
	}
	minActorD2 := func(x, y float64) float64 {
		minD2 := math.MaxFloat64
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		return minD2
	}

	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0

	// Pass 1: prefer explicit player_tp_safe regions strictly clear of water/no_player_tp.
	for attempt := 0; attempt < 24; attempt++ {
		x, y, ok := w.samplePointInSafeRegions(z)
		if !ok {
			break
		}
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.25) || pointNearNoSpawnTerrain(z, x, y, 0.6) || JudgePlayerTPForbidden(z.ZoneRegions, x, y) || !isTrapClear(x, y) {
			continue
		}
		d2 := minActorD2(x, y)
		if d2 >= 12.0*12.0 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}

	candidates := [][2]float64{{45, 45}, {16, 45}, {74, 45}, {45, 16}, {45, 74}, {12, 12}, {78, 78}}
	for _, pt := range candidates {
		if minActorD2(pt[0], pt[1]) >= 12.0*12.0 && !circleHitsAnyObstacle(z, pt[0], pt[1], ActorRadius+0.2) && !pointNearNoSpawnTerrain(z, pt[0], pt[1], 0.6) && !JudgePlayerTPForbidden(z.ZoneRegions, pt[0], pt[1]) && isTrapClear(pt[0], pt[1]) {
			return pt[0], pt[1]
		}
	}

	for attempt := 0; attempt < 36; attempt++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.3) || pointNearNoSpawnTerrain(z, x, y, 0.6) || JudgePlayerTPForbidden(z.ZoneRegions, x, y) || !isTrapClear(x, y) {
			continue
		}
		d2 := minActorD2(x, y)
		if d2 >= 12.0*12.0 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return MapCenter, MapCenter
}

// findSafeTeleportSpawn selects an obstacle-free, water-free, no_player_tp-free, trap-free arrival spot
// prioritizing player_tp_safe regions while keeping maximal separation from existing NPCs and rival players.
func (w *SimWorld) findSafeTeleportSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	isClear := func(x, y float64) bool {
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.4) || pointNearNoSpawnTerrain(z, x, y, 0.8) || JudgePlayerTPForbidden(z.ZoneRegions, x, y) {
			return false
		}
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 3.0*3.0 {
				return false
			}
		}
		return true
	}
	minHostileD2 := func(x, y float64) float64 {
		minD2 := math.MaxFloat64
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		return minD2
	}

	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0

	// Pass 1: sample inside explicit player_tp_safe regions (up to 36 attempts).
	for attempt := 0; attempt < 36; attempt++ {
		x, y, ok := w.samplePointInSafeRegions(z)
		if !ok {
			break
		}
		if !isClear(x, y) {
			continue
		}
		d2 := minHostileD2(x, y)
		if d2 >= 14.0*14.0 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 10.0*10.0 {
		return bestX, bestY
	}

	// Pass 2: wider full-map anti-camp scatter strictly rejecting water and no_player_tp regions.
	for attempt := 0; attempt < 64; attempt++ {
		x := 7.0 + w.rng.Float64()*(MapSize-14.0)
		y := 7.0 + w.rng.Float64()*(MapSize-14.0)
		if !isClear(x, y) {
			continue
		}
		d2 := minHostileD2(x, y)
		if d2 >= 18.5*18.5 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return w.findSafeSpawn(z)
}

func circleHitsRectList(list []config.RectObstacle, cx, cy, r float64) bool {
	r2 := r * r
	for _, ob := range list {
		if !JudgeObstacleBlocksMove(ob) {
			continue
		}
		ox := ob.X + ob.W*0.5
		oy := ob.Y + ob.H*0.5
		rx := ox + WrapDelta(cx-ox, MapSize)
		ry := oy + WrapDelta(cy-oy, MapSize)
		closestX := math.Max(ob.X, math.Min(rx, ob.X+ob.W))
		closestY := math.Max(ob.Y, math.Min(ry, ob.Y+ob.H))
		dx := rx - closestX
		dy := ry - closestY
		if dx*dx+dy*dy < r2 {
			return true
		}
	}
	return false
}

func circleHitsAnyObstacle(z *MapZone, cx, cy, r float64) bool {
	if z == nil {
		return false
	}
	return circleHitsRectList(z.Obstacles, cx, cy, r) ||
		circleHitsRectList(z.ContainerColliders, cx, cy, r) ||
		circleHitsRectList(z.DoorColliders, cx, cy, r) ||
		circleHitsRectList(z.TerrainZones, cx, cy, r)
}

func pointInsideObstacle(z *MapZone, px, py float64) bool {
	if z == nil {
		return false
	}
	for _, ob := range z.Obstacles {
		if JudgeObstacleBlocksMove(ob) && px >= ob.X && px <= ob.X+ob.W && py >= ob.Y && py <= ob.Y+ob.H {
			return true
		}
	}
	for _, ob := range z.ContainerColliders {
		if JudgeObstacleBlocksMove(ob) && px >= ob.X && px <= ob.X+ob.W && py >= ob.Y && py <= ob.Y+ob.H {
			return true
		}
	}
	for _, ob := range z.DoorColliders {
		if JudgeObstacleBlocksMove(ob) && px >= ob.X && px <= ob.X+ob.W && py >= ob.Y && py <= ob.Y+ob.H {
			return true
		}
	}
	for _, ob := range z.TerrainZones {
		if JudgeObstacleBlocksMove(ob) && px >= ob.X && px <= ob.X+ob.W && py >= ob.Y && py <= ob.Y+ob.H {
			return true
		}
	}
	return false
}

func (w *SimWorld) decayFX(z *MapZone) {
	keepSlashes := z.Slashes[:0]
	for i := range z.Slashes {
		s := &z.Slashes[i]
		if owner := w.actors[s.OwnerID]; owner != nil && owner.Alive && owner.MapID == z.Meta.ID && !isStaticSlashKind(s.Kind) {
			s.X = owner.X
			s.Y = owner.Y
			if s.Kind == "deflect" {
				s.Yaw = owner.AimYaw
			}
		}
		s.TTL -= Dt
		if s.TTL > 0 {
			keepSlashes = append(keepSlashes, *s)
		}
	}
	z.Slashes = keepSlashes

	keepSmokes := z.Smokes[:0]
	for i := range z.Smokes {
		z.Smokes[i].TTL -= Dt
		if z.Smokes[i].TTL > 0 {
			keepSmokes = append(keepSmokes, z.Smokes[i])
		}
	}
	z.Smokes = keepSmokes

	keepPings := z.SoundPings[:0]
	for i := range z.SoundPings {
		z.SoundPings[i].TTL -= Dt
		if z.SoundPings[i].TTL > 0 {
			keepPings = append(keepPings, z.SoundPings[i])
		}
	}
	z.SoundPings = keepPings

	keepFloats := z.Floats[:0]
	for i := range z.Floats {
		z.Floats[i].TTL -= Dt
		if z.Floats[i].TTL > 0 {
			keepFloats = append(keepFloats, z.Floats[i])
		}
	}
	z.Floats = keepFloats

	for cid, cp := range z.Corpses {
		cp.TTL -= Dt
		if cp.TTL <= 0 || (cp.Money <= 0 && len(cp.Items) == 0) {
			delete(z.Corpses, cid)
		}
	}
}

// BuildSnapshotFor produces an AOI-filtered 30Hz snapshot with zero numeric leaks for enemies.
