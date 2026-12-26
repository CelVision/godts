package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	mrand "math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

var ErrEntryClosed = errors.New("room entry closed")

const (
	TickRate     = 30
	TickInterval = 33333 * time.Microsecond
)

type Subscriber struct {
	ActorID      uint64
	UserID       int64
	SessionToken string
	Out          chan protocol.WorldSnapshot
	Logs         chan protocol.LogEventPayload
	Closed       chan struct{}
	closeOnce    sync.Once
	snapCursor   SnapshotCursor
}

func (s *Subscriber) closeSignal() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		close(s.Closed)
	})
}

// RoomSummary exposes safe read-only room metadata for lobby & admin views.
type RoomSummary struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	Mode                  string     `json:"mode"`
	Permanent             bool       `json:"permanent"`
	OwnerUserID           int64      `json:"ownerUserId,omitempty"`
	RoundNum              int        `json:"roundNum"`
	Phase                 string     `json:"phase"`
	EntryOpen             bool       `json:"entryOpen"`
	TitlePerksEnabled     bool       `json:"titlePerksEnabled"`
	AutoEscape            bool       `json:"autoEscape"`
	RestrictStage         int        `json:"restrictStage"`
	MaxRestrictStages     int        `json:"maxRestrictStages"`
	RestrictIntervalSec   float64    `json:"restrictIntervalSec"`
	AreaAdd               int        `json:"areaAdd"`
	StopEntryStage        int        `json:"stopEntryStage"`
	ComboStage            int        `json:"comboStage"`
	NextRestrictSec       float64    `json:"nextRestrictSec"`
	ElapsedSec            float64    `json:"elapsedSec"`
	NextStartSec          float64    `json:"nextStartSec,omitempty"`
	AutoCloseSec          float64    `json:"autoCloseSec,omitempty"`
	WeatherID             int        `json:"weatherId"`
	WeatherName           string     `json:"weatherName"`
	Hacked                bool       `json:"hacked,omitempty"`
	RestrictedCount       int        `json:"restrictedCount"`
	TotalMaps             int        `json:"totalMaps"`
	AlivePlayers          int        `json:"alivePlayers"`
	ValidPlayers          int        `json:"validPlayers"`
	DeadPlayers           int        `json:"deadPlayers"`
	TotalDeaths           int        `json:"totalDeaths,omitempty"`
	ComboDeathThreshold   int        `json:"comboDeathThreshold,omitempty"`
	OnlineSubscribers     int        `json:"onlineSubscribers"`
	HighDamage            int        `json:"highDamage"`
	HighPlayer            string     `json:"highPlayer,omitempty"`
	TopPlayerKills        int        `json:"topPlayerKills,omitempty"`
	TopPlayerKiller       string     `json:"topPlayerKiller,omitempty"`
	RedDefeated           bool       `json:"redDefeated,omitempty"`
	RedDefeatedBy         string     `json:"redDefeatedBy,omitempty"`
	RedDefeatedTarget     string     `json:"redDefeatedTarget,omitempty"`
	RedDefeatedMap        string     `json:"redDefeatedMap,omitempty"`
	EndingType            string     `json:"endingType,omitempty"`
	EndingReason          string     `json:"endingReason,omitempty"`
	LastWinMode           int        `json:"lastWinMode,omitempty"`
	LastEndingType        string     `json:"lastEndingType,omitempty"`
	LastEndingTitle       string     `json:"lastEndingTitle,omitempty"`
	LastWinnerName        string     `json:"lastWinnerName,omitempty"`
	LastHighDamage        int        `json:"lastHighDamage,omitempty"`
	LastHighPlayer        string     `json:"lastHighPlayer,omitempty"`
	UpcomingRestrictNames [][]string `json:"upcomingRestrictNames,omitempty"`
	CreatedBy             string     `json:"createdBy"`
	CreatedAt             time.Time  `json:"createdAt"`
}

// Room manages a single game room's authoritative 30Hz simulation loop and AOI broadcast.
type Room struct {
	ID          string
	Name        string
	Mode        string
	Permanent   bool
	OwnerUserID int64
	CreatedBy   string
	CreatedAt   time.Time
	GameData    *config.GameData
	Sim         *SimWorld
	tick        atomic.Uint64

	metaMu          sync.RWMutex
	matchDBID       int64
	roundNum        int
	settled         bool
	settling        bool
	settleDone      chan struct{}
	endedAt         *time.Time
	nextStartAt     *time.Time
	autoCloseAt     *time.Time
	lastWinMode     int
	lastEndingType  string
	lastEndingTitle string
	lastWinnerName  string
	lastHighDamage  int
	lastHighPlayer  string
	onMatchEnded    func(*Room)

	subMu        sync.RWMutex
	subs         map[uint64]*Subscriber
	sessions     map[string]uint64
	actorSession map[uint64]string
	userActors   map[int64]uint64
	sessionSeq   atomic.Uint64

	entryMu      sync.Mutex
	entryTickets map[string]EntryRollTicket
	userTickets  map[int64]string
}

func NewRoom(id string, gd *config.GameData) *Room {
	return NewRoomWithMeta(id, id, "demo", "system", 20261128, gd)
}

func NewRoomWithMeta(id, name, mode, createdBy string, seed int64, gd *config.GameData) *Room {
	return NewRoomFull(id, name, mode, createdBy, 0, false, seed, gd)
}

func NewRoomFull(id, name, mode, createdBy string, ownerUserID int64, permanent bool, seed int64, gd *config.GameData) *Room {
	if name == "" {
		name = id
	}
	if mode != "standard" && mode != "quick" && mode != "demo" {
		mode = "quick"
	}
	if createdBy == "" {
		createdBy = "系统"
	}
	sim := NewSimWorldWithMode(gd, seed, mode)
	sim.SetRoomID(id)
	return &Room{
		ID:           id,
		Name:         name,
		Mode:         mode,
		Permanent:    permanent,
		OwnerUserID:  ownerUserID,
		CreatedBy:    createdBy,
		CreatedAt:    time.Now().UTC(),
		GameData:     gd,
		Sim:          sim,
		roundNum:     1,
		subs:         make(map[uint64]*Subscriber),
		sessions:     make(map[string]uint64),
		actorSession: make(map[uint64]string),
		userActors:   make(map[int64]uint64),
		entryTickets: make(map[string]EntryRollTicket),
		userTickets:  make(map[int64]string),
	}
}

func (r *Room) TickCount() uint64 {
	return r.tick.Load()
}

func (r *Room) SetGameData(gd *config.GameData) {
	if gd == nil {
		return
	}
	r.metaMu.Lock()
	r.GameData = gd
	r.metaMu.Unlock()
	if r.Sim != nil {
		r.Sim.AdminSetGameData(gd)
	}
}

func (r *Room) SubscriberCount() int {
	r.subMu.RLock()
	defer r.subMu.RUnlock()
	return len(r.subs)
}

func (r *Room) SetMatchHook(matchDBID int64, onEnded func(*Room)) {
	r.metaMu.Lock()
	r.matchDBID = matchDBID
	r.settled = false
	r.onMatchEnded = onEnded
	r.metaMu.Unlock()
	if r.Sim != nil {
		r.Sim.SetMatchDBID(matchDBID)
	}
}

func (r *Room) MarkUnsettled(matchDBID int64) {
	r.metaMu.Lock()
	r.matchDBID = matchDBID
	r.settled = false
	r.metaMu.Unlock()
	if r.Sim != nil {
		r.Sim.SetMatchDBID(matchDBID)
	}
}

func (r *Room) MatchDBID() int64 {
	r.metaMu.RLock()
	defer r.metaMu.RUnlock()
	return r.matchDBID
}

// TriggerSettleAsync performs a lock-free fast-path check and settles asynchronously on match end.
func (r *Room) TriggerSettleAsync() {
	if !r.Sim.IsEndedFast() {
		return
	}
	r.metaMu.RLock()
	already := r.settled || r.settling
	r.metaMu.RUnlock()
	if already {
		return
	}
	go r.CheckAndSettle()
}

func (r *Room) CheckAndSettle() {
	ms := r.Sim.MatchSnapshot()
	if !ms.IsEnded() {
		return
	}
	r.metaMu.Lock()
	if r.settled {
		r.metaMu.Unlock()
		return
	}
	if r.settling {
		ch := r.settleDone
		r.metaMu.Unlock()
		if ch != nil {
			<-ch
		}
		return
	}
	r.settling = true
	ch := make(chan struct{})
	r.settleDone = ch
	hook := r.onMatchEnded
	r.metaMu.Unlock()

	if hook != nil {
		hook(r)
	}

	r.metaMu.Lock()
	r.settled = true
	r.settling = false
	r.settleDone = nil
	close(ch)
	r.metaMu.Unlock()
}

func (r *Room) RecordEndedMeta(now time.Time, ms MatchState, nextStartAt, autoCloseAt *time.Time) {
	r.metaMu.Lock()
	defer r.metaMu.Unlock()
	t := now.UTC()
	r.endedAt = &t
	if nextStartAt != nil {
		nt := nextStartAt.UTC()
		r.nextStartAt = &nt
	} else {
		r.nextStartAt = nil
	}
	if autoCloseAt != nil {
		ct := autoCloseAt.UTC()
		r.autoCloseAt = &ct
	} else {
		r.autoCloseAt = nil
	}
	r.lastWinMode = ms.WinMode
	r.lastEndingType = ms.EndingType
	r.lastEndingTitle = EndingTitle(ms.EndingType)
	winnerName := ms.WinnerName
	if winnerName == "" && len(ms.WinnerNames) > 0 {
		winnerName = strings.Join(ms.WinnerNames, "、")
	}
	r.lastWinnerName = winnerName
	r.lastHighDamage = ms.HighDamage
	r.lastHighPlayer = ms.HighPlayer
}

func (r *Room) ClearRestartTimers(incrementRound bool) int {
	r.metaMu.Lock()
	defer r.metaMu.Unlock()
	r.endedAt = nil
	r.nextStartAt = nil
	r.autoCloseAt = nil
	if incrementRound {
		r.roundNum++
	}
	return r.roundNum
}

func (r *Room) LifecycleTimestamps() (nextStartAt, autoCloseAt *time.Time) {
	r.metaMu.RLock()
	defer r.metaMu.RUnlock()
	return r.nextStartAt, r.autoCloseAt
}

func (r *Room) CanAcceptNewEntry() (bool, string) {
	ms := r.Sim.MatchSnapshot()
	if ms.EntryOpen() {
		return true, ""
	}
	if ms.IsEnded() {
		return false, "本局游戏已结束，请等待下局倒计时开启或选择其他房间"
	}
	if ms.Phase == MatchPhaseDuel {
		return false, "当前房间处于死斗模式，已停止新玩家激活入场"
	}
	if ms.Phase == MatchPhaseCombo || ms.Phase == MatchPhaseStopEntry || (ms.Rules.StopEntryStage > 0 && ms.RestrictStage >= ms.Rules.StopEntryStage) {
		return false, fmt.Sprintf("第 %d 禁已停止新玩家激活进场（连斗进行中）", ms.RestrictStage)
	}
	return false, "当前房间暂不允许新玩家激活入场"
}

func (r *Room) HasActiveSession(sessionToken string) bool {
	if sessionToken == "" {
		return false
	}
	r.subMu.RLock()
	actorID, exists := r.sessions[sessionToken]
	r.subMu.RUnlock()
	return exists && r.Sim.HasActor(actorID)
}

func (r *Room) CloseAllSubscribers() {
	r.subMu.Lock()
	subs := make([]*Subscriber, 0, len(r.subs))
	for _, s := range r.subs {
		if s != nil {
			subs = append(subs, s)
		}
	}
	r.subs = make(map[uint64]*Subscriber)
	r.sessions = make(map[string]uint64)
	r.actorSession = make(map[uint64]string)
	r.userActors = make(map[int64]uint64)
	r.subMu.Unlock()
	for _, s := range subs {
		s.closeSignal()
	}
}

func (r *Room) Summary() RoomSummary {
	ms := r.Sim.MatchSnapshot()
	r.Sim.mu.Lock()
	elapsedSec := r.Sim.SimTimeSec - ms.StartedAtSimSec
	if elapsedSec < 0 {
		elapsedSec = 0
	}
	waves := ms.NextRestrictWaves(3)
	upcomingNames := make([][]string, 0, len(waves))
	for _, batch := range waves {
		names := make([]string, 0, len(batch))
		for _, mid := range batch {
			if z := r.Sim.zones[mid]; z != nil {
				names = append(names, z.Meta.Name)
			}
		}
		upcomingNames = append(upcomingNames, names)
	}
	r.Sim.mu.Unlock()

	now := time.Now().UTC()
	r.metaMu.RLock()
	roundNum := r.roundNum
	if roundNum <= 0 {
		roundNum = 1
	}
	var nextStartSec, autoCloseSec float64
	if r.nextStartAt != nil {
		if d := r.nextStartAt.Sub(now).Seconds(); d > 0 {
			nextStartSec = d
		}
	}
	if r.autoCloseAt != nil {
		if d := r.autoCloseAt.Sub(now).Seconds(); d > 0 {
			autoCloseSec = d
		}
	}
	lastWinMode := r.lastWinMode
	lastEndingType := r.lastEndingType
	lastEndingTitle := r.lastEndingTitle
	lastWinnerName := r.lastWinnerName
	lastHighDmg := r.lastHighDamage
	lastHighPlayer := r.lastHighPlayer
	r.metaMu.RUnlock()

	return RoomSummary{
		ID:                    r.ID,
		Name:                  r.Name,
		Mode:                  r.Mode,
		Permanent:             r.Permanent,
		OwnerUserID:           r.OwnerUserID,
		RoundNum:              roundNum,
		Phase:                 string(ms.Phase),
		EntryOpen:             ms.EntryOpen(),
		TitlePerksEnabled:     ms.Rules.TitlePerksEnabled,
		AutoEscape:            ms.AutoEscapeEnabled(),
		RestrictStage:         ms.RestrictStage,
		MaxRestrictStages:     ms.Rules.MaxRestrictStages,
		RestrictIntervalSec:   ms.Rules.RestrictIntervalSec,
		AreaAdd:               ms.Rules.AreaAdd,
		StopEntryStage:        ms.Rules.StopEntryStage,
		ComboStage:            ms.Rules.ComboStage,
		NextRestrictSec:       ms.RestrictSec,
		ElapsedSec:            elapsedSec,
		NextStartSec:          nextStartSec,
		AutoCloseSec:          autoCloseSec,
		WeatherID:             ms.WeatherID,
		WeatherName:           WeatherName(ms.WeatherID),
		Hacked:                ms.Hacked || ms.HackLeftSec > 0,
		RestrictedCount:       ms.RestrictedCount,
		TotalMaps:             len(ms.AreaOrder),
		AlivePlayers:          ms.AlivePlayers,
		ValidPlayers:          ms.ValidPlayers,
		DeadPlayers:           ms.DeadPlayers,
		TotalDeaths:           ms.TotalDeaths,
		ComboDeathThreshold:   ms.ComboDeathThreshold,
		OnlineSubscribers:     r.SubscriberCount(),
		HighDamage:            ms.HighDamage,
		HighPlayer:            ms.HighPlayer,
		TopPlayerKills:        ms.TopPlayerKills,
		TopPlayerKiller:       ms.TopPlayerKiller,
		RedDefeated:           ms.RedDefeated,
		RedDefeatedBy:         ms.RedDefeatedBy,
		RedDefeatedTarget:     ms.RedDefeatedTarget,
		RedDefeatedMap:        ms.RedDefeatedMap,
		EndingType:            ms.EndingType,
		EndingReason:          ms.EndingReason,
		LastWinMode:           lastWinMode,
		LastEndingType:        lastEndingType,
		LastEndingTitle:       lastEndingTitle,
		LastWinnerName:        lastWinnerName,
		LastHighDamage:        lastHighDmg,
		LastHighPlayer:        lastHighPlayer,
		UpcomingRestrictNames: upcomingNames,
		CreatedBy:             r.CreatedBy,
		CreatedAt:             r.CreatedAt,
	}
}

func (r *Room) newSessionToken() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err == nil {
		return hex.EncodeToString(b)
	}
	n := r.sessionSeq.Add(1)
	return fmt.Sprintf("sess-%d-%d", time.Now().UnixNano(), n)
}

func (r *Room) Join(name, avatar string, clubID int) *Subscriber {
	sub, _ := r.JoinOrResume("", 0, name, avatar, clubID)
	return sub
}

func (r *Room) JoinWithUser(userID int64, name, avatar string, clubID int) *Subscriber {
	sub, _ := r.JoinOrResume("", userID, name, avatar, clubID)
	return sub
}

// PrepareEntry issues (or reuses an active unconsumed) server-rolled starter loadout ticket
// together with live map restriction state and club choices for the valid registration page.
func (r *Room) PrepareEntry(userID int64, ticketHint, gender string) EntryRoomPreviewDTO {
	if gender != "m" && gender != "f" {
		gender = "f"
	}
	nowUnix := time.Now().Unix()
	ms := r.Sim.MatchSnapshot()

	r.entryMu.Lock()
	var ticket EntryRollTicket
	var found bool
	if userID > 0 {
		if tid, ok := r.userTickets[userID]; ok {
			if existing, exists := r.entryTickets[tid]; exists && existing.ExpiresAt > nowUnix {
				ticket = existing
				found = true
			}
		}
	}
	if !found && ticketHint != "" {
		if existing, exists := r.entryTickets[ticketHint]; exists && existing.ExpiresAt > nowUnix {
			if existing.UserID == 0 || existing.UserID == userID {
				ticket = existing
				found = true
			}
		}
	}
	if found {
		if ticket.Gender != gender {
			ticket.Gender = gender
			if gender == "m" {
				ticket.Body.Name = "男生校服"
			} else {
				ticket.Body.Name = "女生校服"
			}
			_ = ticket.Body.Compile()
			r.entryTickets[ticket.TicketID] = ticket
		}
	} else {
		rng := mrand.New(mrand.NewSource(time.Now().UnixNano() ^ userID*104729))
		ticket = RollEntryStarterLoadout(r.GameData, rng, r.ID, userID, gender, ms.RestrictStage, ms.Rules.AreaAdd)
		r.entryTickets[ticket.TicketID] = ticket
		if userID > 0 {
			r.userTickets[userID] = ticket.TicketID
		}
	}
	r.entryMu.Unlock()

	stories := r.GameData.Dialogues.EntryStories
	return EntryRoomPreviewDTO{
		Room:         r.Summary(),
		Ticket:       ticket,
		Maps:         r.Sim.MapsStatusSnapshot(),
		Clubs:        r.GameData.Clubs.Clubs,
		StoryLines:   r.Sim.StoryOpeningLines(),
		EntryStories: &stories,
	}
}

func clampEntryDeclText(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if s == "" || maxRunes <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) > maxRunes {
		return string(rs[:maxRunes])
	}
	return s
}

// SetEntryDeclarations stores/updates the player's motto, kill message, and last word on an active entry ticket.
func (r *Room) SetEntryDeclarations(userID int64, ticketID string, motto, killMsg, lastWord *string) (EntryRollTicket, bool) {
	if ticketID == "" {
		return EntryRollTicket{}, false
	}
	r.entryMu.Lock()
	defer r.entryMu.Unlock()
	tkt, ok := r.entryTickets[ticketID]
	if !ok {
		return EntryRollTicket{}, false
	}
	if tkt.UserID > 0 && userID > 0 && tkt.UserID != userID {
		return EntryRollTicket{}, false
	}
	if motto != nil {
		tkt.Motto = clampEntryDeclText(*motto, 80)
	}
	if killMsg != nil {
		tkt.KillMsg = clampEntryDeclText(*killMsg, 80)
	}
	if lastWord != nil {
		tkt.LastWord = clampEntryDeclText(*lastWord, 80)
	}
	r.entryTickets[ticketID] = tkt
	return tkt, true
}

// ClearEntryTickets removes unconsumed pre-roll tickets (e.g. on match reset).
func (r *Room) ClearEntryTickets() {
	r.entryMu.Lock()
	r.entryTickets = make(map[string]EntryRollTicket)
	r.userTickets = make(map[int64]string)
	r.entryMu.Unlock()
}

// JoinOrResume resumes a disconnected actor when sessionToken matches an active session in this room,
// or creates a fresh player actor and assigns a new sessionToken.
func (r *Room) JoinOrResume(sessionToken string, userID int64, name, avatar string, clubID int) (*Subscriber, bool) {
	return r.JoinOrResumeWithEntry(sessionToken, userID, name, avatar, clubID, "", 0)
}

// JoinOrResumeWithEntry validates & consumes an optional EntryRollTicket + chosen open spawn map
// on initial player entry, or resumes an active disconnected/AFK session seamlessly.
func (r *Room) JoinOrResumeWithEntry(sessionToken string, userID int64, name, avatar string, clubID int, ticketID string, spawnMapID int) (*Subscriber, bool) {
	sub, resumed, _ := r.TryJoinOrResumeWithEntry(sessionToken, userID, name, avatar, clubID, ticketID, spawnMapID)
	return sub, resumed
}

func (r *Room) roundNumber() int {
	r.metaMu.RLock()
	round := r.roundNum
	r.metaMu.RUnlock()
	if round <= 0 {
		return 1
	}
	return round
}

func (r *Room) deleteUserActorByActorLocked(actorID uint64) {
	for uid, aid := range r.userActors {
		if aid == actorID {
			delete(r.userActors, uid)
		}
	}
}

// resolveActorLocked resolves a participant strictly by authenticated userID first, then by sessionToken
// (rejecting cross-account reuse when a logged-in user holds a different user's token).
// Caller MUST hold r.subMu.Lock().
func (r *Room) resolveActorLocked(userID int64, sessionToken string) (actorID uint64, canonicalToken string) {
	if userID > 0 {
		if aid, ok := r.userActors[userID]; ok {
			if r.Sim.HasActor(aid) {
				tok := r.actorSession[aid]
				if tok == "" {
					tok = r.newSessionToken()
					r.actorSession[aid] = tok
					r.sessions[tok] = aid
					r.Sim.SetPlayerSessionToken(aid, tok)
				}
				return aid, tok
			}
			delete(r.userActors, userID)
		}
		if aid, found := r.Sim.FindHumanActorByUserID(userID); found {
			r.userActors[userID] = aid
			tok := r.actorSession[aid]
			if tok == "" {
				tok = r.newSessionToken()
				r.actorSession[aid] = tok
				r.sessions[tok] = aid
				r.Sim.SetPlayerSessionToken(aid, tok)
			}
			return aid, tok
		}
	}
	if sessionToken != "" {
		if aid, exists := r.sessions[sessionToken]; exists {
			if r.Sim.HasActor(aid) {
				ownerUID := r.Sim.ActorUserID(aid)
				if userID > 0 && ownerUID > 0 && ownerUID != userID {
					return 0, ""
				}
				return aid, sessionToken
			}
			delete(r.sessions, sessionToken)
			delete(r.actorSession, aid)
			r.deleteUserActorByActorLocked(aid)
		}
	}
	return 0, ""
}

// ResolveSession looks up a player's participation status by authenticated account ID or session token.
func (r *Room) ResolveSession(userID int64, sessionToken string) SessionStatusInfo {
	r.subMu.Lock()
	actorID, tok := r.resolveActorLocked(userID, sessionToken)
	r.subMu.Unlock()
	if actorID == 0 {
		return SessionStatusInfo{Active: false, Status: ParticipationNone}
	}
	st, found := r.Sim.GetPlayerSessionStatus(actorID)
	if !found {
		return SessionStatusInfo{Active: false, Status: ParticipationNone}
	}
	st.RoomID = r.ID
	st.RoomName = r.Name
	st.RoundNum = r.roundNumber()
	if tok != "" {
		st.SessionToken = tok
	}
	return st
}

// HasExistingParticipant reports whether userID or sessionToken already owns a character in this round.
func (r *Room) HasExistingParticipant(userID int64, sessionToken string) bool {
	r.subMu.Lock()
	actorID, _ := r.resolveActorLocked(userID, sessionToken)
	r.subMu.Unlock()
	return actorID > 0
}

// DetachToLobbyByToken moves an existing alive player into lobby AFK mode without deleting the character.
func (r *Room) DetachToLobbyByToken(userID int64, sessionToken string) bool {
	r.subMu.Lock()
	actorID, _ := r.resolveActorLocked(userID, sessionToken)
	if actorID == 0 {
		r.subMu.Unlock()
		return false
	}
	sub := r.subs[actorID]
	delete(r.subs, actorID)
	r.subMu.Unlock()
	if sub != nil {
		sub.closeSignal()
	}
	r.Sim.MarkPlayerAwayInLobby(actorID)
	return true
}

// BuildPlayerReport returns the player's archival investigation report when eliminated, escaped, or ended.
func (r *Room) BuildPlayerReport(userID int64, sessionToken string) (*PlayerRoomReport, bool) {
	r.subMu.Lock()
	actorID, _ := r.resolveActorLocked(userID, sessionToken)
	r.subMu.Unlock()
	if actorID == 0 {
		return nil, false
	}
	rep, ok := r.Sim.BuildPlayerReportFor(actorID)
	if !ok || rep == nil {
		return nil, false
	}
	rep.RoomID = r.ID
	rep.RoomName = r.Name
	rep.RoundNum = r.roundNumber()
	return rep, true
}

// TryJoinOrResumeWithEntry binds at most one character per account/session in live matches
// (always resuming the existing actor instead of spawning duplicates) while guarding new arrivals.
func (r *Room) TryJoinOrResumeWithEntry(sessionToken string, userID int64, name, avatar string, clubID int, ticketID string, spawnMapID int) (*Subscriber, bool, error) {
	r.subMu.Lock()
	actorID, canonicalTok := r.resolveActorLocked(userID, sessionToken)
	if actorID > 0 {
		st, found := r.Sim.GetPlayerSessionStatus(actorID)
		if found && (r.Mode != "demo" || st.Alive) {
			prevSub := r.subs[actorID]
			sub := &Subscriber{
				ActorID:      actorID,
				UserID:       userID,
				SessionToken: canonicalTok,
				Out:          make(chan protocol.WorldSnapshot, 4),
				Logs:         make(chan protocol.LogEventPayload, 16),
				Closed:       make(chan struct{}),
			}
			r.subs[actorID] = sub
			if userID > 0 {
				r.userActors[userID] = actorID
			}
			r.subMu.Unlock()

			if prevSub != nil {
				prevSub.closeSignal()
			}
			if st.Alive {
				r.Sim.MarkPlayerReconnected(actorID)
			}
			return sub, true, nil
		}
	}
	r.subMu.Unlock()

	if okOpen, reason := r.CanAcceptNewEntry(); !okOpen {
		return nil, false, fmt.Errorf("%w: %s", ErrEntryClosed, reason)
	}

	var ticketPtr *EntryRollTicket
	if ticketID != "" || userID > 0 {
		r.entryMu.Lock()
		lookupID := ticketID
		if lookupID == "" && userID > 0 {
			lookupID = r.userTickets[userID]
		}
		if lookupID != "" {
			if tkt, ok := r.entryTickets[lookupID]; ok && tkt.ExpiresAt > time.Now().Unix() {
				if tkt.UserID == 0 || userID == 0 || tkt.UserID == userID {
					cp := tkt
					ticketPtr = &cp
					delete(r.entryTickets, lookupID)
					if tkt.UserID > 0 {
						delete(r.userTickets, tkt.UserID)
					}
				}
			}
		}
		r.entryMu.Unlock()
	}

	newActorID := r.Sim.AddPlayerWithEntrySpec(userID, name, avatar, clubID, ticketPtr, spawnMapID)
	tok := r.newSessionToken()
	r.Sim.SetPlayerSessionToken(newActorID, tok)
	sub := &Subscriber{
		ActorID:      newActorID,
		UserID:       userID,
		SessionToken: tok,
		Out:          make(chan protocol.WorldSnapshot, 4),
		Logs:         make(chan protocol.LogEventPayload, 16),
		Closed:       make(chan struct{}),
	}
	r.subMu.Lock()
	r.subs[newActorID] = sub
	r.sessions[tok] = newActorID
	r.actorSession[newActorID] = tok
	if userID > 0 {
		r.userActors[userID] = newActorID
	}
	r.subMu.Unlock()
	return sub, false, nil
}

// PushUserLog delivers an out-of-band log/toast event to all active subscribers owned by userID.
func (r *Room) PushUserLog(userID int64, channel, text string) {
	if r == nil || userID <= 0 || text == "" {
		return
	}
	r.subMu.RLock()
	var targets []*Subscriber
	for _, s := range r.subs {
		if s != nil && s.UserID == userID {
			targets = append(targets, s)
		}
	}
	r.subMu.RUnlock()
	if len(targets) == 0 {
		return
	}
	ev := protocol.LogEventPayload{
		Channel: channel,
		Text:    text,
	}
	for _, s := range targets {
		select {
		case s.Logs <- ev:
		default:
		}
	}
}

// Disconnect detaches a dropped WebSocket client while keeping its actor alive for DisconnectGraceSec.
func (r *Room) Disconnect(sub *Subscriber) {
	if sub == nil {
		return
	}
	r.subMu.Lock()
	cur, ok := r.subs[sub.ActorID]
	if !ok || cur != sub {
		// Superseded by a newer reconnected subscriber; do not mark disconnected.
		r.subMu.Unlock()
		return
	}
	delete(r.subs, sub.ActorID)
	r.subMu.Unlock()
	sub.closeSignal()
	r.Sim.MarkPlayerDisconnected(sub.ActorID)
}

// DetachToLobby moves a connected player into AFK state in the lobby with a 15-minute execution timer.
func (r *Room) DetachToLobby(sub *Subscriber) {
	if sub == nil {
		return
	}
	r.subMu.Lock()
	cur, ok := r.subs[sub.ActorID]
	if !ok || cur != sub {
		r.subMu.Unlock()
		return
	}
	delete(r.subs, sub.ActorID)
	r.subMu.Unlock()
	sub.closeSignal()
	r.Sim.MarkPlayerAwayInLobby(sub.ActorID)
}

// SessionStatus returns the live actor & match status for a session token in this room.
func (r *Room) SessionStatus(sessionToken string) SessionStatusInfo {
	if sessionToken == "" {
		return SessionStatusInfo{Active: false}
	}
	r.subMu.RLock()
	actorID, ok := r.sessions[sessionToken]
	r.subMu.RUnlock()
	if !ok {
		return SessionStatusInfo{Active: false}
	}
	st, found := r.Sim.GetPlayerSessionStatus(actorID)
	if !found {
		return SessionStatusInfo{Active: false}
	}
	st.RoomID = r.ID
	st.RoomName = r.Name
	return st
}

// LeaveByToken removes a player associated with sessionToken directly (e.g. forfeiting from the lobby).
func (r *Room) LeaveByToken(sessionToken string) bool {
	if sessionToken == "" {
		return false
	}
	r.subMu.Lock()
	actorID, ok := r.sessions[sessionToken]
	if !ok {
		r.subMu.Unlock()
		return false
	}
	sub := r.subs[actorID]
	delete(r.subs, actorID)
	delete(r.sessions, sessionToken)
	delete(r.actorSession, actorID)
	r.deleteUserActorByActorLocked(actorID)
	r.subMu.Unlock()
	if sub != nil {
		sub.closeSignal()
	}
	has := r.Sim.HasActor(actorID)
	r.Sim.RemovePlayer(actorID)
	r.CheckAndSettle()
	return has
}

// Leave explicitly removes a player and invalidates their reconnect session token.
func (r *Room) Leave(sub *Subscriber) {
	if sub == nil {
		return
	}
	r.subMu.Lock()
	if cur, ok := r.subs[sub.ActorID]; ok && cur == sub {
		delete(r.subs, sub.ActorID)
	}
	if tok, ok := r.actorSession[sub.ActorID]; ok {
		delete(r.sessions, tok)
		delete(r.actorSession, sub.ActorID)
	}
	r.deleteUserActorByActorLocked(sub.ActorID)
	r.subMu.Unlock()
	sub.closeSignal()
	r.Sim.RemovePlayer(sub.ActorID)
	r.CheckAndSettle()
}

// Run executes the 30Hz simulation loop until ctx is cancelled.
func (r *Room) Run(ctx context.Context) {
	ticker := time.NewTicker(TickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Step()
		}
	}
}

// Step advances simulation state by one tick (1/30s) and fan-outs per-viewer AOI snapshots.
func (r *Room) Step() {
	tickNum := r.tick.Add(1)
	r.Sim.Step(tickNum)
	r.TriggerSettleAsync()

	if expired := r.Sim.DrainExpiredActors(); len(expired) > 0 {
		r.subMu.Lock()
		for _, aid := range expired {
			if tok, ok := r.actorSession[aid]; ok {
				delete(r.sessions, tok)
				delete(r.actorSession, aid)
			}
			r.deleteUserActorByActorLocked(aid)
			delete(r.subs, aid)
		}
		r.subMu.Unlock()
	}

	r.subMu.RLock()
	subs := make([]*Subscriber, 0, len(r.subs))
	for _, s := range r.subs {
		subs = append(subs, s)
	}
	r.subMu.RUnlock()

	batch := r.Sim.BuildSnapshotsForSubscribers(tickNum, subs)
	for _, item := range batch {
		for _, lg := range item.Logs {
			select {
			case item.Sub.Logs <- lg:
			default:
			}
		}
		// Drop oldest unread snapshot if client temporarily stalls so 30Hz loop never blocks.
		select {
		case item.Sub.Out <- item.Snap:
		default:
			select {
			case <-item.Sub.Out:
			default:
			}
			select {
			case item.Sub.Out <- item.Snap:
			default:
			}
		}
	}
}
