package lobby

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dts2d/internal/engine"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

type winnerTitleBrief struct {
	ActorID  uint64 `json:"actorId"`
	Name     string `json:"name"`
	TitleID  int    `json:"titleId,omitempty"`
	Title    string `json:"title,omitempty"`
	CssClass string `json:"cssClass,omitempty"`
}

type matchArchiveSummary struct {
	ID             int64              `json:"id"`
	RoomID         string             `json:"roomId"`
	RoomName       string             `json:"roomName"`
	RoundNum       int                `json:"roundNum"`
	Mode           string             `json:"mode"`
	EndingType     string             `json:"endingType"`
	EndingTitle    string             `json:"endingTitle"`
	EndingReason   string             `json:"endingReason"`
	WinMode        int                `json:"winMode"`
	WinnerUserID   *int64             `json:"winnerUserId,omitempty"`
	WinnerName     string             `json:"winnerName,omitempty"`
	WinnerNames    []string           `json:"winnerNames,omitempty"`
	WinnerTitleID  int                `json:"winnerTitleId,omitempty"`
	WinnerTitle    string             `json:"winnerTitle,omitempty"`
	WinnerTitleCss string             `json:"winnerTitleCss,omitempty"`
	WinnerTitles   []winnerTitleBrief `json:"winnerTitles,omitempty"`
	WinnerAvatar   string             `json:"winnerAvatar,omitempty"`
	WinnerMotto    string             `json:"winnerMotto,omitempty"`
	WinnerWeapon   string             `json:"winnerWeapon,omitempty"`
	ParticipantCnt int                `json:"participantCnt"`
	DurationSec    int                `json:"durationSec"`
	HighDamage     int                `json:"highDamage"`
	HighPlayer     string             `json:"highPlayer,omitempty"`
	HighKills      int                `json:"highKills"`
	HighKillPlayer string             `json:"highKillPlayer,omitempty"`
	HasWinnerInfo  bool               `json:"hasWinnerInfo"`
	HasNewsLog     bool               `json:"hasNewsLog"`
	StartedAt      time.Time          `json:"startedAt"`
	EndedAt        *time.Time         `json:"endedAt,omitempty"`
}

type parsedMatchSummaryJSON struct {
	RoomID         string   `json:"roomId"`
	RoomName       string   `json:"roomName"`
	RoundNum       int      `json:"roundNum"`
	RestrictStage  int      `json:"restrictStage"`
	EndingReason   string   `json:"endingReason"`
	WinMode        int      `json:"winMode"`
	WinnerName     string   `json:"winnerName"`
	WinnerNames    []string `json:"winnerNames"`
	WinnerMotto    string   `json:"winnerMotto"`
	WinnerWeapon   string   `json:"winnerWeapon"`
	WinnerAvatar   string   `json:"winnerAvatar"`
	WinnerTitleID  int      `json:"winnerTitleId"`
	WinnerTitle    string   `json:"winnerTitle"`
	WinnerTitleCss string   `json:"winnerTitleCss"`
	HasWinnerInfo  bool     `json:"hasWinnerInfo"`
	HasNewsLog     bool     `json:"hasNewsLog"`
	ParticipantCnt int      `json:"participantCnt"`
	DurationSec    int      `json:"durationSec"`
	HighDamage     int      `json:"highDamage"`
	HighPlayer     string   `json:"highPlayer"`
	HighKills      int      `json:"highKills"`
	HighKillPlayer string   `json:"highKillPlayer"`
}

type parsedWinnerEnvelope struct {
	Winners []engine.WinnerActorSnapshot `json:"winners"`
}

func decodeWinnersJSON(raw string) []engine.WinnerActorSnapshot {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{}" || trimmed == "[]" {
		return nil
	}
	var env parsedWinnerEnvelope
	if err := json.Unmarshal([]byte(trimmed), &env); err == nil && len(env.Winners) > 0 {
		return env.Winners
	}
	var arr []engine.WinnerActorSnapshot
	if err := json.Unmarshal([]byte(trimmed), &arr); err == nil && len(arr) > 0 {
		return arr
	}
	return nil
}

func buildMatchArchiveSummary(m store.Match, winners []engine.WinnerActorSnapshot) matchArchiveSummary {
	var sj parsedMatchSummaryJSON
	_ = json.Unmarshal([]byte(m.SummaryJSON), &sj)

	winMode := sj.WinMode
	if winMode == 0 && len(m.EndingType) >= 4 && m.EndingType[:3] == "end" && m.EndingType[3] >= '0' && m.EndingType[3] <= '9' {
		winMode = int(m.EndingType[3] - '0')
	}

	roomName := sj.RoomName
	if roomName == "" {
		roomName = m.RoomID
	}
	dur := sj.DurationSec
	if dur <= 0 && m.EndedAt != nil {
		if diff := int(m.EndedAt.Sub(m.StartedAt).Seconds()); diff > 0 {
			dur = diff
		}
	}

	winnerName := sj.WinnerName
	winnerNames := sj.WinnerNames
	winnerMotto := sj.WinnerMotto
	winnerWeapon := sj.WinnerWeapon
	winnerAvatar := sj.WinnerAvatar
	winnerTitleID := sj.WinnerTitleID
	winnerTitle := sj.WinnerTitle
	winnerTitleCss := sj.WinnerTitleCss

	var winnerTitles []winnerTitleBrief
	if len(winners) > 0 {
		pw := winners[0]
		winnerTitles = make([]winnerTitleBrief, 0, len(winners))
		for _, wItem := range winners {
			winnerTitles = append(winnerTitles, winnerTitleBrief{
				ActorID:  wItem.ActorID,
				Name:     wItem.Name,
				TitleID:  wItem.ActiveTitleID,
				Title:    wItem.ActiveTitle,
				CssClass: wItem.ActiveTitleCss,
			})
		}
		if winnerMotto == "" {
			winnerMotto = pw.Motto
		}
		if winnerWeapon == "" {
			winnerWeapon = pw.WeaponName
		}
		if winnerAvatar == "" {
			winnerAvatar = pw.Avatar
		}
		if winnerTitle == "" {
			winnerTitleID = pw.ActiveTitleID
			winnerTitle = pw.ActiveTitle
			winnerTitleCss = pw.ActiveTitleCss
		}
		if winnerName == "" {
			names := make([]string, 0, len(winners))
			for _, w := range winners {
				names = append(names, w.Name)
			}
			winnerNames = names
			winnerName = strings.Join(names, "、")
		}
	}

	hasWinnerInfo := sj.HasWinnerInfo || len(winners) > 0
	hasNewsLog := sj.HasNewsLog || m.HasNewsLog

	return matchArchiveSummary{
		ID:             m.ID,
		RoomID:         m.RoomID,
		RoomName:       roomName,
		RoundNum:       sj.RoundNum,
		Mode:           m.Mode,
		EndingType:     m.EndingType,
		EndingTitle:    engine.EndingTitle(m.EndingType),
		EndingReason:   sj.EndingReason,
		WinMode:        winMode,
		WinnerUserID:   m.WinnerUserID,
		WinnerName:     winnerName,
		WinnerNames:    winnerNames,
		WinnerTitleID:  winnerTitleID,
		WinnerTitle:    winnerTitle,
		WinnerTitleCss: winnerTitleCss,
		WinnerTitles:   winnerTitles,
		WinnerAvatar:   winnerAvatar,
		WinnerMotto:    winnerMotto,
		WinnerWeapon:   winnerWeapon,
		ParticipantCnt: sj.ParticipantCnt,
		DurationSec:    dur,
		HighDamage:     sj.HighDamage,
		HighPlayer:     sj.HighPlayer,
		HighKills:      sj.HighKills,
		HighKillPlayer: sj.HighKillPlayer,
		HasWinnerInfo:  hasWinnerInfo,
		HasNewsLog:     hasNewsLog,
		StartedAt:      m.StartedAt,
		EndedAt:        m.EndedAt,
	}
}

func (s *Server) handleMatchesList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Store == nil {
		writeJSON(w, http.StatusOK, protocol.MatchesArchiveResponse[matchArchiveSummary]{
			Matches: []matchArchiveSummary{},
			Total:   0,
			Limit:   15,
			Offset:  0,
		})
		return
	}
	q := r.URL.Query()
	limit := 15
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	offset := 0
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			offset = n
		}
	}

	rows, total, err := s.Store.ListMatchesArchive(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取历史优胜档案失败")
		return
	}
	items := make([]matchArchiveSummary, 0, len(rows))
	for _, m := range rows {
		items = append(items, buildMatchArchiveSummary(m, decodeWinnersJSON(m.WinnerJSON)))
	}
	writeJSON(w, http.StatusOK, protocol.MatchesArchiveResponse[matchArchiveSummary]{
		Matches: items,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	})
}

func (s *Server) handleMatchDetail(w http.ResponseWriter, r *http.Request) {
	if s.Store == nil {
		writeError(w, http.StatusNotFound, "档案存储未就绪")
		return
	}
	trimmed := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/matches/"), "/")
	if strings.HasSuffix(trimmed, "/manifesto") {
		rawID := strings.TrimSuffix(trimmed, "/manifesto")
		rawID = strings.Trim(rawID, "/")
		s.handleUpdateMatchManifesto(w, r, rawID)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	matchID, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || matchID <= 0 {
		writeError(w, http.StatusBadRequest, "无效的局号")
		return
	}

	m, err := s.Store.GetMatchByID(r.Context(), matchID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取对局详情失败")
		return
	}
	if m == nil {
		writeError(w, http.StatusNotFound, "未找到该局游戏档案")
		return
	}

	winners := decodeWinnersJSON(m.WinnerJSON)
	summary := buildMatchArchiveSummary(*m, winners)

	var news []engine.MatchNewsEntry
	if trimmed := strings.TrimSpace(m.NewsJSON); trimmed != "" && trimmed != "[]" {
		_ = json.Unmarshal([]byte(trimmed), &news)
	}
	if news == nil {
		news = []engine.MatchNewsEntry{}
	}
	if winners == nil {
		winners = []engine.WinnerActorSnapshot{}
	}

	writeJSON(w, http.StatusOK, protocol.MatchDetailResponse[matchArchiveSummary, engine.WinnerActorSnapshot, engine.MatchNewsEntry]{
		Match:   summary,
		Winners: winners,
		News:    news,
	})
}

type matchManifestoResp struct {
	MatchID   int64  `json:"matchId"`
	Manifesto string `json:"manifesto"`
}

func (s *Server) handleUpdateMatchManifesto(w http.ResponseWriter, r *http.Request, rawID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "请先登录后再填写胜者宣言")
		return
	}
	matchID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || matchID <= 0 {
		writeError(w, http.StatusBadRequest, "无效的局号")
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if !decodeJSONBody(w, r, &req) {
		return
	}
	manifesto := truncateRunes(strings.TrimSpace(req.Text), 120)
	m, err := s.Store.GetMatchByID(r.Context(), matchID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取对局档案失败")
		return
	}
	if m == nil {
		writeError(w, http.StatusNotFound, "未找到该局游戏档案")
		return
	}
	winners := decodeWinnersJSON(m.WinnerJSON)
	matchedIdx := -1
	for i := range winners {
		if winners[i].UserID == user.ID {
			matchedIdx = i
			break
		}
	}
	if matchedIdx < 0 {
		writeError(w, http.StatusForbidden, "仅本局优胜玩家可编辑胜者宣言")
		return
	}
	winners[matchedIdx].Manifesto = manifesto
	if winners[matchedIdx].Motto == "" {
		winners[matchedIdx].Motto = manifesto
	}
	rawWinners, err := json.Marshal(parsedWinnerEnvelope{Winners: winners})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "序列化胜者档案失败")
		return
	}
	summaryJSON := m.SummaryJSON
	if matchedIdx == 0 {
		var sj parsedMatchSummaryJSON
		if strings.TrimSpace(summaryJSON) != "" {
			_ = json.Unmarshal([]byte(summaryJSON), &sj)
		}
		sj.WinnerMotto = manifesto
		if rawSum, err := json.Marshal(sj); err == nil {
			summaryJSON = string(rawSum)
		}
	}
	if err := s.Store.UpdateMatchWinnerPayload(r.Context(), matchID, summaryJSON, string(rawWinners)); err != nil {
		writeError(w, http.StatusInternalServerError, "保存胜者宣言失败")
		return
	}
	if s.Rooms != nil {
		s.Rooms.BumpArchiveVersion()
	}
	writeJSON(w, http.StatusOK, matchManifestoResp{MatchID: matchID, Manifesto: manifesto})
}
