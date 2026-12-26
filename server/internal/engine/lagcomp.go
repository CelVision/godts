package engine

const (
	DisconnectGraceSec = 60.0
	LobbyAfkKillSec    = 1200.0
	HistoryRingSize    = 18
	MaxRewindTicks     = 8
)

// ActorHistoryPos captures an authoritative actor position snapshot at a specific tick.
type ActorHistoryPos struct {
	MapID   int
	X, Y    float64
	RadiusM float64
	Alive   bool
}

type historyFrame struct {
	tick   uint64
	actors map[uint64]ActorHistoryPos
}

// PositionHistory maintains a sliding ring buffer of past actor positions for lag compensation.
type PositionHistory struct {
	frames [HistoryRingSize]historyFrame
}

func NewPositionHistory() *PositionHistory {
	return &PositionHistory{}
}

func (h *PositionHistory) Record(tick uint64, actors map[uint64]*Actor) {
	if h == nil || tick == 0 {
		return
	}
	idx := int(tick % HistoryRingSize)
	snap := h.frames[idx].actors
	if snap == nil {
		snap = make(map[uint64]ActorHistoryPos, len(actors))
	} else {
		clear(snap)
	}
	for id, a := range actors {
		r := a.RadiusM
		if r <= 0 {
			r = ActorRadius
		}
		snap[id] = ActorHistoryPos{
			MapID:   a.MapID,
			X:       a.X,
			Y:       a.Y,
			RadiusM: r,
			Alive:   a.Alive,
		}
	}
	h.frames[idx].tick = tick
	h.frames[idx].actors = snap
}

// RecordZones records alive actor positions only in active zones (zones with human players),
// reusing the underlying ring-buffer map to prevent per-tick heap allocations.
func (h *PositionHistory) RecordZones(tick uint64, zones map[int]*MapZone, isActive func(int) bool) {
	if h == nil || tick == 0 {
		return
	}
	idx := int(tick % HistoryRingSize)
	snap := h.frames[idx].actors
	if snap == nil {
		snap = make(map[uint64]ActorHistoryPos, 32)
	} else {
		clear(snap)
	}
	for mid, z := range zones {
		if z == nil || (isActive != nil && !isActive(mid)) {
			continue
		}
		for _, a := range z.Actors {
			if a == nil || !a.Alive {
				continue
			}
			r := a.RadiusM
			if r <= 0 {
				r = ActorRadius
			}
			snap[a.ID] = ActorHistoryPos{
				MapID:   a.MapID,
				X:       a.X,
				Y:       a.Y,
				RadiusM: r,
				Alive:   a.Alive,
			}
		}
	}
	h.frames[idx].tick = tick
	h.frames[idx].actors = snap
}

func (h *PositionHistory) Lookup(tick uint64, actorID uint64) (ActorHistoryPos, bool) {
	if h == nil || tick == 0 {
		return ActorHistoryPos{}, false
	}
	idx := int(tick % HistoryRingSize)
	frame := h.frames[idx]
	if frame.tick != tick || frame.actors == nil {
		return ActorHistoryPos{}, false
	}
	pos, ok := frame.actors[actorID]
	return pos, ok
}

// segmentCircleHitTorus checks closest point on directed torus ray segment from (sx, sy) with direction (dx, dy) and length dist.
func segmentCircleHitTorus(sx, sy, dirX, dirY, segLen, cx, cy, r float64) (float64, bool) {
	if segLen <= 0 {
		return 0, false
	}
	relX := WrapDelta(cx-sx, MapSize)
	relY := WrapDelta(cy-sy, MapSize)
	proj := relX*dirX + relY*dirY
	if proj < 0 || proj > segLen+r {
		return 0, false
	}
	clamped := proj
	if clamped > segLen {
		clamped = segLen
	}
	perpX := relX - dirX*clamped
	perpY := relY - dirY*clamped
	if perpX*perpX+perpY*perpY <= r*r {
		return proj, true
	}
	return 0, false
}

// segmentObstacleHitDist returns the earliest distance in [0, dist] where a directed torus
// bullet/projectile ray from (sx, sy) along unit vector (dirX, dirY) hits any bullet-blocking obstacle.
// Low covers ("cover"), deep barrier water ("water_deep"), and open doors do NOT block bullets.
func segmentObstacleHitDist(z *MapZone, sx, sy, dirX, dirY, dist float64) (float64, bool) {
	if z == nil || dist <= 0 {
		return 0, false
	}
	walls := z.bulletWalls()
	if len(walls) == 0 {
		return 0, false
	}
	dx := dirX * dist
	dy := dirY * dist
	bestT := 2.0
	hit := false
	for _, ob := range walls {
		if t, ok := segmentHitRectDistTorus(sx, sy, dx, dy, ob, 0.0, 1.0); ok && t < bestT {
			bestT = t
			hit = true
		}
	}
	if !hit {
		return 0, false
	}
	return bestT * dist, true
}

// segmentBlockedByObstacle tests a directed torus bullet/projectile ray analytically against bullet-blocking obstacles.
// Low covers ("cover"), deep barrier water ("water_deep"), and open doors let shots pass through.
func segmentBlockedByObstacle(z *MapZone, sx, sy, dirX, dirY, dist float64) bool {
	if z == nil || dist <= 0 {
		return false
	}
	walls := z.bulletWalls()
	if len(walls) == 0 {
		return false
	}
	dx := dirX * dist
	dy := dirY * dist
	for _, ob := range walls {
		if segmentHitsRectTorus(sx, sy, dx, dy, ob, 0.001, 0.999) {
			return true
		}
	}
	return false
}

// segmentBlockedByMoveObstacle tests whether a directed movement ray hits any move-blocking obstacle
// (including low covers, deep pools, high containers, and closed doors; skipping open doors).
func segmentBlockedByMoveObstacle(z *MapZone, sx, sy, dirX, dirY, dist float64) bool {
	if z == nil || dist <= 0 || (len(z.Obstacles) == 0 && len(z.ContainerColliders) == 0 && len(z.DoorColliders) == 0 && len(z.TerrainZones) == 0) {
		return false
	}
	dx := dirX * dist
	dy := dirY * dist
	for _, ob := range z.Obstacles {
		if JudgeObstacleBlocksMove(ob) && segmentHitsRectTorus(sx, sy, dx, dy, ob, 0.001, 0.999) {
			return true
		}
	}
	for _, ob := range z.ContainerColliders {
		if JudgeObstacleBlocksMove(ob) && segmentHitsRectTorus(sx, sy, dx, dy, ob, 0.001, 0.999) {
			return true
		}
	}
	for _, ob := range z.DoorColliders {
		if JudgeObstacleBlocksMove(ob) && segmentHitsRectTorus(sx, sy, dx, dy, ob, 0.001, 0.999) {
			return true
		}
	}
	for _, ob := range z.TerrainZones {
		if JudgeObstacleBlocksMove(ob) && segmentHitsRectTorus(sx, sy, dx, dy, ob, 0.001, 0.999) {
			return true
		}
	}
	return false
}
