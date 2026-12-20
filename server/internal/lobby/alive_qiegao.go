package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"sync"

	"dts2d/internal/engine"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

type gambleBet struct {
	UserID        int64
	TargetActorID uint64
	TargetUserID  int64
	TargetName    string
	Amount        int
	Odds          float64
}

type roomGambleLedger struct {
	roundNum    int
	bets        []gambleBet
	reserved    map[int64]int
	userTargets map[int64]uint64
}

func newRoomGambleLedger(roundNum int) *roomGambleLedger {
	return &roomGambleLedger{
		roundNum:    roundNum,
		reserved:    make(map[int64]int),
		userTargets: make(map[int64]uint64),
	}
}

func (l *roomGambleLedger) totalsLocked() (poolTotal int, userStake map[int64]int, userTarget map[int64]uint64, userLockedOdds map[int64]float64) {
	userStake = make(map[int64]int)
	userTarget = make(map[int64]uint64)
	userLockedOdds = make(map[int64]float64)
	for _, b := range l.bets {
		poolTotal += b.Amount
		userStake[b.UserID] += b.Amount
		userTarget[b.UserID] = b.TargetActorID
		if userLockedOdds[b.UserID] == 0 {
			userLockedOdds[b.UserID] = b.Odds
		}
	}
	for uid, amt := range l.reserved {
		poolTotal += amt
		userStake[uid] += amt
	}
	for uid, tid := range l.userTargets {
		if userTarget[uid] == 0 {
			userTarget[uid] = tid
		}
	}
	return poolTotal, userStake, userTarget, userLockedOdds
}

type aliveQiegaoManager struct {
	mu     sync.Mutex
	rooms  map[string]*roomGambleLedger
	store  store.Repository
	logger func(string, ...any)
}

func newAliveQiegaoManager(repo store.Repository) *aliveQiegaoManager {
	return &aliveQiegaoManager{
		rooms:  make(map[string]*roomGambleLedger),
		store:  repo,
		logger: log.Printf,
	}
}

func (m *aliveQiegaoManager) ledgerLocked(roomID string, roundNum int) *roomGambleLedger {
	l := m.rooms[roomID]
	if l == nil || (roundNum > 0 && l.roundNum != roundNum) {
		l = newRoomGambleLedger(roundNum)
		m.rooms[roomID] = l
	}
	return l
}

func (m *aliveQiegaoManager) buildSummaryLocked(summary engine.RoomSummary, viewerUserID int64, viewerCredits2 int) protocol.RoomGambleSummary {
	allowed, reason := JudgeAliveQiegaoAllowed(summary)
	ended := summary.Phase == string(engine.MatchPhaseEnded)
	open := allowed && !ended && summary.EntryOpen
	if allowed && !open && reason == "" {
		reason = "本局已停止入场或已结束，切糕刚不灵已封盘。"
	}

	l := m.rooms[summary.ID]
	if l != nil && summary.RoundNum > 0 && l.roundNum != summary.RoundNum {
		l = nil
	}

	totalPool := 0
	myStake := 0
	var myTargetID uint64
	myTargetName := ""
	myLockedOdds := 0.0
	targetAgg := make(map[uint64]*protocol.RoomGambleTargetStat)
	targetBettors := make(map[uint64]map[int64]bool)

	if l != nil {
		for _, b := range l.bets {
			totalPool += b.Amount
			if b.UserID == viewerUserID && viewerUserID > 0 {
				myStake += b.Amount
				myTargetID = b.TargetActorID
				myTargetName = b.TargetName
				if myLockedOdds == 0 {
					myLockedOdds = b.Odds
				}
			}
			st := targetAgg[b.TargetActorID]
			if st == nil {
				st = &protocol.RoomGambleTargetStat{
					ActorID:     b.TargetActorID,
					UserID:      b.TargetUserID,
					DisplayName: b.TargetName,
				}
				targetAgg[b.TargetActorID] = st
				targetBettors[b.TargetActorID] = make(map[int64]bool)
			}
			st.TotalStake += b.Amount
			if !targetBettors[b.TargetActorID][b.UserID] {
				targetBettors[b.TargetActorID][b.UserID] = true
				st.BettorCount++
			}
		}
		for uid, amt := range l.reserved {
			totalPool += amt
			if uid == viewerUserID && viewerUserID > 0 {
				myStake += amt
			}
		}
	}

	targets := make([]protocol.RoomGambleTargetStat, 0, len(targetAgg))
	for _, st := range targetAgg {
		targets = append(targets, *st)
	}
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].TotalStake != targets[j].TotalStake {
			return targets[i].TotalStake > targets[j].TotalStake
		}
		return targets[i].ActorID < targets[j].ActorID
	})

	return protocol.RoomGambleSummary{
		Allowed:         allowed,
		Open:            open,
		Reason:          reason,
		CurrentOdds:     JudgeGambleOdds(summary.ElapsedSec),
		TotalPool:       totalPool,
		PerBetCap:       JudgeGamblePerBetCap(totalPool),
		UserStakeCap:    GambleUserStakeCap,
		MyCredits2:      viewerCredits2,
		MyTotalStake:    myStake,
		MyTargetActorID: myTargetID,
		MyTargetName:    myTargetName,
		MyLockedOdds:    myLockedOdds,
		Targets:         targets,
	}
}

// BuildSummary returns the current 切糕刚不灵 view for GET /api/rooms/{id}/alive.
func (m *aliveQiegaoManager) BuildSummary(summary engine.RoomSummary, viewerUserID int64, viewerCredits2 int) *protocol.RoomGambleSummary {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.buildSummaryLocked(summary, viewerUserID, viewerCredits2)
	return &s
}

func (m *aliveQiegaoManager) reserveBet(summary engine.RoomSummary, userID int64, target engine.AliveTargetBrief, amount int) (lockedOdds float64, errMsg string) {
	allowed, reason := JudgeAliveQiegaoAllowed(summary)
	if !allowed {
		return 0, reason
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.ledgerLocked(summary.ID, summary.RoundNum)
	poolTotal, userStake, userTarget, _ := l.totalsLocked()
	_, errMsg = JudgeGambleBet(GambleBetJudgeInput{
		Allowed:        allowed,
		EntryOpen:      summary.EntryOpen,
		Ended:          summary.Phase == string(engine.MatchPhaseEnded),
		BettorUserID:   userID,
		TargetUserID:   target.UserID,
		TargetActorID:  target.ActorID,
		ExistingTarget: userTarget[userID],
		UserTotalStake: userStake[userID],
		PoolTotal:      poolTotal,
		Amount:         amount,
	})
	if errMsg != "" {
		return 0, errMsg
	}
	l.reserved[userID] += amount
	l.userTargets[userID] = target.ActorID
	return JudgeGambleOdds(summary.ElapsedSec), ""
}

func (m *aliveQiegaoManager) releaseReservation(roomID string, roundNum int, userID int64, amount int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.rooms[roomID]
	if l == nil || (roundNum > 0 && l.roundNum != roundNum) {
		return
	}
	if next := l.reserved[userID] - amount; next > 0 {
		l.reserved[userID] = next
	} else {
		delete(l.reserved, userID)
	}
	hasCommitted := false
	for _, b := range l.bets {
		if b.UserID == userID {
			hasCommitted = true
			break
		}
	}
	if !hasCommitted && l.reserved[userID] == 0 {
		delete(l.userTargets, userID)
	}
}

func (m *aliveQiegaoManager) commitBet(summary engine.RoomSummary, bet gambleBet, viewerCredits2 int) protocol.RoomGambleSummary {
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.ledgerLocked(summary.ID, summary.RoundNum)
	if next := l.reserved[bet.UserID] - bet.Amount; next > 0 {
		l.reserved[bet.UserID] = next
	} else {
		delete(l.reserved, bet.UserID)
	}
	l.userTargets[bet.UserID] = bet.TargetActorID
	l.bets = append(l.bets, bet)
	return m.buildSummaryLocked(summary, bet.UserID, viewerCredits2)
}

// SettleMatchGamble atomically pops and settles all bets for a concluded room match.
// Calling twice for the same match is a guaranteed no-op.
func (m *aliveQiegaoManager) SettleMatchGamble(ctx context.Context, ev engine.GameEvent) {
	if m == nil || m.store == nil || ev.RoomID == "" {
		return
	}
	m.mu.Lock()
	l := m.rooms[ev.RoomID]
	delete(m.rooms, ev.RoomID)
	m.mu.Unlock()
	if l == nil || len(l.bets) == 0 {
		return
	}

	refundAll := ev.EndingType == "end6_gm_abort" || ev.EndingType == "end4_no_participants"
	winnerActors := make(map[uint64]bool)
	winnerUsers := make(map[int64]bool)
	for _, p := range ev.Participants {
		if !p.IsWinner {
			continue
		}
		if p.ActorID > 0 {
			winnerActors[p.ActorID] = true
		}
		if p.UserID > 0 {
			winnerUsers[p.UserID] = true
		}
	}

	type payoutEntry struct {
		amount int
		kind   string
		note   string
	}
	payouts := make(map[int64]*payoutEntry)
	for _, b := range l.bets {
		if b.UserID <= 0 || b.Amount <= 0 {
			continue
		}
		if refundAll {
			pe := payouts[b.UserID]
			if pe == nil {
				pe = &payoutEntry{kind: "alive_gamble_refund", note: fmt.Sprintf("对局中止/无参战者，退还切糕刚不灵本金（房间 %s）", ev.RoomID)}
				payouts[b.UserID] = pe
			}
			pe.amount += b.Amount
			continue
		}
		won := winnerActors[b.TargetActorID] || (b.TargetUserID > 0 && winnerUsers[b.TargetUserID])
		if !won {
			continue
		}
		winAmt := int(math.Floor(float64(b.Amount) * b.Odds))
		if winAmt < b.Amount {
			winAmt = b.Amount
		}
		pe := payouts[b.UserID]
		if pe == nil {
			pe = &payoutEntry{kind: "alive_gamble_payout", note: fmt.Sprintf("切糕刚不灵命中优胜者「%s」派奖（房间 %s）", b.TargetName, ev.RoomID)}
			payouts[b.UserID] = pe
		}
		pe.amount += winAmt
	}

	for uid, pe := range payouts {
		if pe.amount <= 0 {
			continue
		}
		if _, err := m.store.GrantUserQiegao(ctx, uid, pe.amount, pe.kind, pe.note); err != nil {
			m.logger("[alive_qiegao] settle grant failed room=%s uid=%d amt=%d err=%v", ev.RoomID, uid, pe.amount, err)
		}
	}
}

func (s *Server) handleRoomGamble(w http.ResponseWriter, r *http.Request, roomID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil || s.Rooms == nil || s.AliveQiegao == nil {
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil || user == nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号后再参与切糕刚不灵")
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeError(w, http.StatusNotFound, "房间不存在")
		return
	}

	var req protocol.RoomGambleRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	target, found := room.Sim.GetAliveTargetBrief(req.TargetActorID)
	if !found || !target.Alive {
		writeError(w, http.StatusBadRequest, "目标参战者已阵亡或不在场")
		return
	}

	summary := room.Summary()
	lockedOdds, errMsg := s.AliveQiegao.reserveBet(summary, user.ID, target, req.Amount)
	if errMsg != "" {
		writeError(w, http.StatusBadRequest, errMsg)
		return
	}

	note := fmt.Sprintf("切糕刚不灵押注「%s」（赔率 %.2fx，房间 %s）", target.Name, lockedOdds, roomID)
	newCredits2, err := s.Store.SpendUserQiegao(r.Context(), user.ID, req.Amount, "alive_gamble_bet", note)
	if err != nil {
		s.AliveQiegao.releaseReservation(summary.ID, summary.RoundNum, user.ID, req.Amount)
		if errors.Is(err, store.ErrInsufficientQiegao) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "扣除切糕失败，请稍后重试")
		return
	}

	updatedSummary := s.AliveQiegao.commitBet(summary, gambleBet{
		UserID:        user.ID,
		TargetActorID: target.ActorID,
		TargetUserID:  target.UserID,
		TargetName:    target.Name,
		Amount:        req.Amount,
		Odds:          lockedOdds,
	}, newCredits2)

	writeJSON(w, http.StatusOK, protocol.RoomGambleResponse{
		TargetActorID: target.ActorID,
		TargetName:    target.Name,
		Amount:        req.Amount,
		LockedOdds:    lockedOdds,
		NewCredits2:   newCredits2,
		Summary:       updatedSummary,
	})
}

func (s *Server) handleRoomSponsor(w http.ResponseWriter, r *http.Request, roomID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil || s.Rooms == nil {
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil || user == nil {
		writeError(w, http.StatusUnauthorized, "请先登录账号后再使用切糕点外卖")
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeError(w, http.StatusNotFound, "房间不存在")
		return
	}

	summary := room.Summary()
	if allowed, reason := JudgeAliveQiegaoAllowed(summary); !allowed {
		writeError(w, http.StatusBadRequest, reason)
		return
	}
	if !summary.EntryOpen || summary.Phase == string(engine.MatchPhaseEnded) {
		writeError(w, http.StatusBadRequest, "当前房间已停止入场或本局已结束，外卖空投通道已关闭")
		return
	}

	var req protocol.RoomSponsorRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	target, found := room.Sim.GetAliveTargetBrief(req.TargetActorID)
	if !found || !target.Alive {
		writeError(w, http.StatusBadRequest, "目标参战者已阵亡或不在场")
		return
	}
	if target.UserID > 0 && target.UserID == user.ID {
		writeError(w, http.StatusBadRequest, "不能给自己点外卖空投补给")
		return
	}

	gd := s.currentGameData()
	if gd == nil || req.ShopIndex < 0 || req.ShopIndex >= len(gd.Shops.Items) {
		writeError(w, http.StatusBadRequest, "指定的商店商品不存在")
		return
	}
	entry := gd.Shops.Items[req.ShopIndex]
	if entry.Price <= 0 {
		writeError(w, http.StatusBadRequest, "该商品暂不支持切糕外卖空投")
		return
	}
	if availErr := engine.JudgeShopAvailability(entry.Area, summary.RestrictStage, summary.Mode, -1, 1); availErr != "" {
		writeError(w, http.StatusBadRequest, availErr)
		return
	}

	cost := JudgeSponsorQiegaoCost(entry.Price)
	spendNote := fmt.Sprintf("切糕点外卖为「%s」空投「%s」（房间 %s）", target.Name, entry.Item.Name, roomID)
	newCredits2, err := s.Store.SpendUserQiegao(r.Context(), user.ID, cost, "alive_sponsor", spendNote)
	if err != nil {
		if errors.Is(err, store.ErrInsufficientQiegao) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "扣除切糕失败，请稍后重试")
		return
	}

	sponsorName := user.DisplayName
	if sponsorName == "" {
		sponsorName = user.Username
	}
	itemName, _, spawnErr := room.Sim.SpawnSponsoredCourier(target.ActorID, sponsorName, req.ShopIndex)
	if spawnErr != "" {
		refundNote := fmt.Sprintf("切糕点外卖派遣失败退款（%s，房间 %s）", entry.Item.Name, roomID)
		if refunded, rerr := s.Store.GrantUserQiegao(r.Context(), user.ID, cost, "alive_sponsor_refund", refundNote); rerr == nil {
			newCredits2 = refunded
		} else {
			log.Printf("[alive_qiegao] sponsor refund failed uid=%d cost=%d err=%v", user.ID, cost, rerr)
		}
		writeError(w, http.StatusBadRequest, spawnErr)
		return
	}

	writeJSON(w, http.StatusOK, protocol.RoomSponsorResponse{
		TargetActorID: target.ActorID,
		TargetName:    target.Name,
		ItemName:      itemName,
		CostQiegao:    cost,
		NewCredits2:   newCredits2,
	})
}
