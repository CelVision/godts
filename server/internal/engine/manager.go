package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/store"
)

const (
	MaxActiveRooms                = 16
	MaxSmallRoomsPerUser          = 2
	DefaultBigRoomRestartInterval = 5 * time.Minute
	DefaultSmallRoomDestroyGrace  = 25 * time.Second
)

var (
	ErrRoomNotFound       = errors.New("room not found")
	ErrTooManyRooms       = errors.New("max active rooms reached")
	ErrLastRoomGuard      = errors.New("cannot delete the last active room")
	ErrPermanentRoomGuard = errors.New("cannot delete permanent big room")
	ErrUserRoomLimit      = errors.New("user small room limit reached")
	ErrRoomForbidden      = errors.New("forbidden to close room")
)

type managedRoom struct {
	room   *Room
	cancel context.CancelFunc
}

// RoomManager owns isolated concurrent rooms, admin notices, and SQLite match settlement.
type RoomManager struct {
	ctx                    context.Context
	gd                     *config.GameData
	repo                   store.Repository
	mu                     sync.RWMutex
	rooms                  map[string]*managedRoom
	order                  []string
	adminNotice            string
	seq                    int
	eventSink              func(GameEvent)
	bigRoomRestartInterval time.Duration
	smallRoomDestroyGrace  time.Duration
	archiveVersion         atomic.Uint64
}

// ArchiveVersion increments every time a match archive row is persisted to SQLite.
func (m *RoomManager) ArchiveVersion() uint64 {
	if m == nil {
		return 0
	}
	return m.archiveVersion.Load()
}

// BumpArchiveVersion marks cached overview match summaries stale after in-place winner updates.
func (m *RoomManager) BumpArchiveVersion() {
	if m == nil {
		return
	}
	m.archiveVersion.Add(1)
}

func NewRoomManager(ctx context.Context, gd *config.GameData, repo store.Repository) *RoomManager {
	if ctx == nil {
		ctx = context.Background()
	}
	mgr := &RoomManager{
		ctx:                    ctx,
		gd:                     gd,
		repo:                   repo,
		rooms:                  make(map[string]*managedRoom),
		adminNotice:            "欢迎来到常磐大逃杀 2D！公共大房间常驻 35 图（30 分钟一禁 / 3 禁连斗散队 / 终局后 5 分钟重开）；玩家可自建 11 图快速小房间（局末自动解散销毁）。首个注册的账号将自动成为管理员。",
		bigRoomRestartInterval: DefaultBigRoomRestartInterval,
		smallRoomDestroyGrace:  DefaultSmallRoomDestroyGrace,
	}
	_, _ = mgr.createRoomInternal("room-1", "公共大房间 · 常磐全图模式", "standard", "系统", 0, true)
	go mgr.runLifecycleLoop()
	return mgr
}

// SetBigRoomRestartInterval overrides the inter-match cooldown for permanent big rooms (testing/tuning).
func (m *RoomManager) SetBigRoomRestartInterval(d time.Duration) {
	if d <= 0 {
		return
	}
	m.mu.Lock()
	m.bigRoomRestartInterval = d
	m.mu.Unlock()
}

// SetSmallRoomDestroyGrace overrides how long finished small rooms stay visible before auto-destruction.
func (m *RoomManager) SetSmallRoomDestroyGrace(d time.Duration) {
	if d < 0 {
		return
	}
	m.mu.Lock()
	m.smallRoomDestroyGrace = d
	m.mu.Unlock()
}

func (m *RoomManager) CreateRoom(name, mode, createdBy string) (*Room, error) {
	return m.CreateRoomWithOwner(name, mode, createdBy, 0, true)
}

func (m *RoomManager) CreateRoomWithOwner(name, mode, createdBy string, ownerUserID int64, isAdmin bool) (*Room, error) {
	return m.CreateRoomWithOptions(name, mode, createdBy, ownerUserID, isAdmin, nil)
}

func (m *RoomManager) CreateRoomWithOptions(name, mode, createdBy string, ownerUserID int64, isAdmin bool, titlePerksEnabled *bool) (*Room, error) {
	if !isAdmin {
		mode = "quick"
	} else if mode == "standard" {
		// Prevent spawning duplicate 35-map permanent big rooms via generic create endpoints.
		mode = "quick"
	}
	return m.createRoomInternalOpts("", name, mode, createdBy, ownerUserID, false, titlePerksEnabled)
}

// GameData returns the current baseline config snapshot used for newly created rooms.
func (m *RoomManager) GameData() *config.GameData {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.gd
}

// SetGameData updates the baseline config snapshot for subsequent rooms without mutating running matches.
func (m *RoomManager) SetGameData(next *config.GameData) {
	if next == nil {
		return
	}
	m.mu.Lock()
	m.gd = next
	m.mu.Unlock()
}

// SetEventSink registers a global GameEvent consumer across all current and future rooms.
func (m *RoomManager) SetEventSink(fn func(GameEvent)) {
	m.mu.Lock()
	m.eventSink = fn
	rooms := make([]*Room, 0, len(m.rooms))
	for _, mr := range m.rooms {
		rooms = append(rooms, mr.room)
	}
	m.mu.Unlock()
	for _, r := range rooms {
		if r != nil && r.Sim != nil {
			r.Sim.SetEventSink(fn)
		}
	}
}

// PushUserLog sends an out-of-band log/toast event to a user inside a specific room (or all rooms if roomID == "").
func (m *RoomManager) PushUserLog(roomID string, userID int64, channel, text string) {
	if m == nil || userID <= 0 || text == "" {
		return
	}
	if roomID != "" {
		if r, ok := m.GetRoom(roomID); ok && r != nil {
			r.PushUserLog(userID, channel, text)
		}
		return
	}
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.rooms))
	for _, mr := range m.rooms {
		rooms = append(rooms, mr.room)
	}
	m.mu.RUnlock()
	for _, r := range rooms {
		if r != nil {
			r.PushUserLog(userID, channel, text)
		}
	}
}

func (m *RoomManager) createRoomInternal(fixedID, name, mode, createdBy string, ownerUserID int64, permanent bool) (*Room, error) {
	return m.createRoomInternalOpts(fixedID, name, mode, createdBy, ownerUserID, permanent, nil)
}

func (m *RoomManager) createRoomInternalOpts(fixedID, name, mode, createdBy string, ownerUserID int64, permanent bool, titlePerksEnabled *bool) (*Room, error) {
	m.mu.Lock()
	if len(m.rooms) >= MaxActiveRooms {
		m.mu.Unlock()
		return nil, ErrTooManyRooms
	}
	if !permanent && ownerUserID > 0 {
		owned := 0
		for _, mr := range m.rooms {
			if mr != nil && mr.room != nil && !mr.room.Permanent && mr.room.OwnerUserID == ownerUserID {
				owned++
			}
		}
		if owned >= MaxSmallRoomsPerUser {
			m.mu.Unlock()
			return nil, ErrUserRoomLimit
		}
	}
	m.seq++
	id := fixedID
	if id == "" {
		id = fmt.Sprintf("room-%d", m.seq)
	}
	for _, exists := m.rooms[id]; exists; _, exists = m.rooms[id] {
		m.seq++
		id = fmt.Sprintf("room-%d", m.seq)
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		if mode == "standard" {
			cleanName = "公共大房间 · 常磐全图模式"
		} else {
			cleanName = fmt.Sprintf("%d号小房间", m.seq)
		}
	}
	if mode == "" {
		mode = "quick"
	}
	if strings.TrimSpace(createdBy) == "" {
		createdBy = "系统"
	}
	seed := int64(20261128) + int64(m.seq)*7919
	r := NewRoomFull(id, cleanName, mode, createdBy, ownerUserID, permanent, seed, m.gd)
	if titlePerksEnabled != nil && r.Sim != nil {
		r.Sim.mu.Lock()
		r.Sim.Match.Rules.TitlePerksEnabled = *titlePerksEnabled
		r.Sim.mu.Unlock()
	}
	if m.eventSink != nil && r.Sim != nil {
		r.Sim.SetEventSink(m.eventSink)
	}

	var matchDBID int64
	if m.repo != nil {
		if matchRow, err := m.repo.CreateMatch(m.ctx, id, mode); err == nil {
			matchDBID = matchRow.ID
		} else {
			log.Printf("create match record for %s failed: %v", id, err)
		}
	}
	r.SetMatchHook(matchDBID, func(finished *Room) {
		m.settleRoom(finished)
	})

	roomCtx, cancel := context.WithCancel(m.ctx)
	m.rooms[id] = &managedRoom{room: r, cancel: cancel}
	m.order = append(m.order, id)
	m.mu.Unlock()

	go r.Run(roomCtx)
	return r, nil
}

func (m *RoomManager) GetRoom(id string) (*Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mr, ok := m.rooms[id]
	if !ok {
		return nil, false
	}
	return mr.room, true
}

func (m *RoomManager) DefaultRoom() *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, id := range m.order {
		if mr, ok := m.rooms[id]; ok {
			return mr.room
		}
	}
	return nil
}

func (m *RoomManager) ListRooms() []RoomSummary {
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.order))
	for _, id := range m.order {
		if mr, ok := m.rooms[id]; ok {
			rooms = append(rooms, mr.room)
		}
	}
	m.mu.RUnlock()

	out := make([]RoomSummary, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, r.Summary())
	}
	return out
}

// ListUserRoomSessions returns all rooms where userID or a room-scoped sessionToken holds a character
// in the current round, plus a preferred primary session (alive first, otherwise reportable permanent/first room).
func (m *RoomManager) ListUserRoomSessions(userID int64, roomTokens map[string]string) ([]SessionStatusInfo, *SessionStatusInfo) {
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.order))
	for _, id := range m.order {
		if mr, ok := m.rooms[id]; ok && mr != nil && mr.room != nil {
			rooms = append(rooms, mr.room)
		}
	}
	m.mu.RUnlock()

	sessions := make([]SessionStatusInfo, 0, 2)
	var alivePrimary *SessionStatusInfo
	var reportPrimary *SessionStatusInfo
	for _, r := range rooms {
		tok := ""
		if roomTokens != nil {
			tok = strings.TrimSpace(roomTokens[r.ID])
		}
		if userID <= 0 && tok == "" {
			continue
		}
		st := r.ResolveSession(userID, tok)
		if !st.Active {
			continue
		}
		sessions = append(sessions, st)
		if st.Status == ParticipationAlive && alivePrimary == nil {
			cp := st
			alivePrimary = &cp
		} else if st.CanViewReport && reportPrimary == nil {
			cp := st
			reportPrimary = &cp
		}
	}
	if alivePrimary != nil {
		return sessions, alivePrimary
	}
	return sessions, reportPrimary
}

func (m *RoomManager) OnlinePlayerCount() int {
	m.mu.RLock()
	rooms := make([]*Room, 0, len(m.rooms))
	for _, mr := range m.rooms {
		rooms = append(rooms, mr.room)
	}
	m.mu.RUnlock()

	total := 0
	for _, r := range rooms {
		total += r.SubscriberCount()
	}
	return total
}

func (m *RoomManager) DeleteRoom(id string) error {
	m.mu.Lock()
	mr, ok := m.rooms[id]
	if !ok {
		m.mu.Unlock()
		return ErrRoomNotFound
	}
	if mr.room != nil && mr.room.Permanent {
		m.mu.Unlock()
		return ErrPermanentRoomGuard
	}
	if len(m.rooms) <= 1 {
		m.mu.Unlock()
		return ErrLastRoomGuard
	}
	delete(m.rooms, id)
	nextOrder := make([]string, 0, len(m.order)-1)
	for _, oid := range m.order {
		if oid != id {
			nextOrder = append(nextOrder, oid)
		}
	}
	m.order = nextOrder
	m.mu.Unlock()

	if mr.room != nil {
		mr.room.CloseAllSubscribers()
	}
	mr.cancel()
	return nil
}

// CloseSmallRoom lets a room owner or admin explicitly dissolve and destroy a non-permanent small room.
func (m *RoomManager) CloseSmallRoom(id string, actorUserID int64, isAdmin bool) error {
	r, ok := m.GetRoom(id)
	if !ok || r == nil {
		return ErrRoomNotFound
	}
	if r.Permanent {
		return ErrPermanentRoomGuard
	}
	if !isAdmin && (actorUserID <= 0 || r.OwnerUserID != actorUserID) {
		return ErrRoomForbidden
	}
	return m.DeleteRoom(id)
}

func (m *RoomManager) autoRestartPermanentRoom(r *Room) {
	if r == nil {
		return
	}
	r.CloseAllSubscribers()
	r.SetGameData(m.GameData())
	round := r.ClearRestartTimers(true)
	r.Sim.SetRoundNum(round)
	r.Sim.AdminResetMatchFresh()
	r.ClearEntryTickets()

	var matchDBID int64
	if m.repo != nil {
		if matchRow, err := m.repo.CreateMatch(m.ctx, r.ID, r.Mode); err == nil {
			matchDBID = matchRow.ID
		} else {
			log.Printf("create auto-restart match record for %s failed: %v", r.ID, err)
		}
	}
	r.MarkUnsettled(matchDBID)
	log.Printf("permanent big room %s automatically restarted -> Round #%d", r.ID, round)
}

func (m *RoomManager) runLifecycleLoop() {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.mu.RLock()
			rooms := make([]*Room, 0, len(m.rooms))
			for _, mr := range m.rooms {
				if mr != nil && mr.room != nil {
					rooms = append(rooms, mr.room)
				}
			}
			m.mu.RUnlock()

			now := time.Now().UTC()
			for _, r := range rooms {
				nextStart, autoClose := r.LifecycleTimestamps()
				if r.Permanent && nextStart != nil && !now.Before(*nextStart) {
					m.autoRestartPermanentRoom(r)
					continue
				}
				if !r.Permanent && r.Mode == "quick" && autoClose != nil && !now.Before(*autoClose) {
					_ = m.DeleteRoom(r.ID)
				}
			}
		}
	}
}

func (m *RoomManager) AdvanceRoom(id string) error {
	r, ok := m.GetRoom(id)
	if !ok {
		return ErrRoomNotFound
	}
	r.Sim.AdminAdvanceRestriction()
	r.CheckAndSettle()
	return nil
}

func (m *RoomManager) AbortRoom(id, reason string) error {
	r, ok := m.GetRoom(id)
	if !ok {
		return ErrRoomNotFound
	}
	r.Sim.AdminAbortMatch(reason)
	r.CheckAndSettle()
	return nil
}

func (m *RoomManager) ResetRoom(id string) error {
	r, ok := m.GetRoom(id)
	if !ok {
		return ErrRoomNotFound
	}
	r.SetGameData(m.GameData())
	round := r.ClearRestartTimers(r.Permanent)
	r.Sim.SetRoundNum(round)
	r.Sim.AdminResetMatch()
	r.ClearEntryTickets()
	var matchDBID int64
	if m.repo != nil {
		if matchRow, err := m.repo.CreateMatch(m.ctx, r.ID, r.Mode); err == nil {
			matchDBID = matchRow.ID
		} else {
			log.Printf("create reset match record for %s failed: %v", r.ID, err)
		}
	}
	r.MarkUnsettled(matchDBID)
	return nil
}

func (m *RoomManager) AdminNotice() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.adminNotice
}

func (m *RoomManager) SetAdminNotice(text string) string {
	clean := strings.TrimSpace(text)
	if clean == "" {
		clean = "暂无管理员公告。"
	}
	m.mu.Lock()
	m.adminNotice = clean
	rooms := make([]*Room, 0, len(m.rooms))
	for _, mr := range m.rooms {
		rooms = append(rooms, mr.room)
	}
	m.mu.Unlock()

	for _, r := range rooms {
		r.Sim.BroadcastAdminNotice(clean)
	}
	return clean
}

func endingCreditBonus(endingType string) int {
	switch endingType {
	case "end2_last_survivor":
		return 200
	case "end3_key_unlock":
		return 500
	case "end5_nuke_detonate":
		return 100
	case "end7_chaos_dissolve":
		return 10000
	default:
		return 0
	}
}

func (m *RoomManager) settleRoom(r *Room) {
	if r == nil {
		return
	}
	ms := r.Sim.MatchSnapshot()
	archive := r.Sim.ExportMatchArchiveSnapshot()
	r.metaMu.RLock()
	roundNum := r.roundNum
	r.metaMu.RUnlock()
	if roundNum <= 0 {
		roundNum = 1
	}

	matchID := r.MatchDBID()
	if m.repo != nil && matchID > 0 {
		parts := r.Sim.ExportParticipants()

		winnerUserSet := make(map[int64]bool, len(ms.WinnerUserIDs))
		var primaryWinnerUID *int64
		for _, uid := range ms.WinnerUserIDs {
			if uid > 0 {
				winnerUserSet[uid] = true
				if primaryWinnerUID == nil {
					u := uid
					primaryWinnerUID = &u
				}
			}
		}
		winnerName := ms.WinnerName
		if winnerName == "" && len(ms.WinnerNames) > 0 {
			winnerName = strings.Join(ms.WinnerNames, "、")
		}

		// Enrich winner motto & equipped title metadata from user record if missing on actor runtime.
		gdSnap := m.GameData()
		for wi := range archive.Winners {
			ws := &archive.Winners[wi]
			if ws.UserID <= 0 {
				continue
			}
			if u, err := m.repo.GetUserByID(context.Background(), ws.UserID); err == nil && u != nil {
				if ws.Motto == "" {
					ws.Motto = strings.TrimSpace(u.Motto)
				}
				if (ws.ActiveTitle == "" || ws.ActiveTitle == "参展者") && u.ActiveTitleID > 0 && gdSnap != nil {
					if ts := gdSnap.TitlesByID[u.ActiveTitleID]; ts != nil && ts.Name != "" {
						ws.ActiveTitleID = u.ActiveTitleID
						ws.ActiveTitle = ts.Name
						ws.ActiveTitleCss = ts.CSSClass
					}
				}
			}
		}

		seenUsers := make(map[int64]bool)
		for i, p := range parts {
			if p.UserID <= 0 || seenUsers[p.UserID] {
				continue
			}
			seenUsers[p.UserID] = true
			_ = m.repo.AddMatchParticipant(context.Background(), store.MatchParticipant{
				MatchID:     matchID,
				UserID:      p.UserID,
				ClubID:      p.ClubID,
				Kills:       p.Kills,
				DamageDealt: p.DamageDealt,
				SurvivalSec: p.SurvivalSec,
				Placement:   i + 1,
				IsWinner:    winnerUserSet[p.UserID],
			})
		}

		endingType := ms.EndingType
		if endingType == "" {
			endingType = "ended"
		}
		if r.Mode != "demo" {
			if bonus := endingCreditBonus(endingType); bonus > 0 {
				for uid := range winnerUserSet {
					if _, _, err := m.repo.AddUserCredits(context.Background(), uid, bonus, 0); err == nil {
						_ = m.repo.AddUserRewardLog(context.Background(), store.UserRewardLog{
							UserID:       uid,
							Kind:         "match_win",
							DeltaCredits: bonus,
							Note:         fmt.Sprintf("达成结局「%s」获得 %d 积分奖励", EndingTitle(endingType), bonus),
						})
					}
				}
			}
		}

		var winnerMotto, winnerWeapon, winnerAvatar, winnerTitle, winnerTitleCss string
		var winnerTitleID int
		if len(archive.Winners) > 0 {
			pw := archive.Winners[0]
			winnerMotto = pw.Motto
			winnerWeapon = pw.WeaponName
			winnerAvatar = pw.Avatar
			winnerTitleID = pw.ActiveTitleID
			winnerTitle = pw.ActiveTitle
			winnerTitleCss = pw.ActiveTitleCss
		}

		summaryMap := map[string]any{
			"roomId":          r.ID,
			"roomName":        r.Name,
			"roundNum":        roundNum,
			"restrictStage":   ms.RestrictStage,
			"restrictedCount": ms.RestrictedCount,
			"endingReason":    ms.EndingReason,
			"winMode":         ms.WinMode,
			"winnerName":      winnerName,
			"winnerNames":     ms.WinnerNames,
			"winnerUserIds":   ms.WinnerUserIDs,
			"winnerMotto":     winnerMotto,
			"winnerWeapon":    winnerWeapon,
			"winnerAvatar":    winnerAvatar,
			"winnerTitleId":   winnerTitleID,
			"winnerTitle":     winnerTitle,
			"winnerTitleCss":  winnerTitleCss,
			"hasWinnerInfo":   len(archive.Winners) > 0,
			"hasNewsLog":      len(archive.News) > 0,
			"participantCnt":  len(parts),
			"durationSec":     archive.DurationSec,
			"highDamage":      archive.HighDamage,
			"highPlayer":      archive.HighPlayer,
			"highKills":       archive.HighKills,
			"highKillPlayer":  archive.HighKillPlayer,
			"endedAt":         time.Now().UTC().Format(time.RFC3339),
		}
		summaryBytes, _ := json.Marshal(summaryMap)
		winnerBytes, _ := json.Marshal(map[string]any{"winners": archive.Winners})
		newsBytes, _ := json.Marshal(archive.News)
		if err := m.repo.FinishMatchWithArchive(
			context.Background(),
			matchID,
			endingType,
			primaryWinnerUID,
			string(summaryBytes),
			string(winnerBytes),
			string(newsBytes),
		); err != nil {
			log.Printf("finish match %d for room %s failed: %v", matchID, r.ID, err)
		} else {
			m.archiveVersion.Add(1)
		}
	}

	endingType := ms.EndingType
	if endingType == "" {
		endingType = "ended"
	}
	m.mu.RLock()
	restartDelay := m.bigRoomRestartInterval
	destroyGrace := m.smallRoomDestroyGrace
	m.mu.RUnlock()

	now := time.Now().UTC()
	if r.Permanent {
		nextStart := now.Add(restartDelay)
		r.RecordEndedMeta(now, ms, &nextStart, nil)
		r.Sim.BroadcastAdminNotice(fmt.Sprintf("本回大房间已结束（%s），下一回将于 %d 分 %02d 秒后自动开启！",
			EndingTitle(endingType), int(restartDelay.Minutes()), int(restartDelay.Seconds())%60))
	} else if r.Mode == "quick" {
		closeAt := now.Add(destroyGrace)
		r.RecordEndedMeta(now, ms, nil, &closeAt)
		r.Sim.BroadcastAdminNotice(fmt.Sprintf("本小房间对局已结束（%s），将于 %d 秒后自动解散并销毁。",
			EndingTitle(endingType), int(destroyGrace.Seconds())))
	} else {
		r.RecordEndedMeta(now, ms, nil, nil)
	}
}
