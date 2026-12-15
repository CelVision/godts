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

type matchArchiveSummary struct {
	ID             int64      `json:"id"`
	RoomID         string     `json:"roomId"`
	RoomName       string     `json:"roomName"`
	RoundNum       int        `json:"roundNum"`
	Mode           string     `json:"mode"`
	EndingType     string     `json:"endingType"`
	EndingTitle    string     `json:"endingTitle"`
	EndingReason   string     `json:"endingReason"`
	WinMode        int        `json:"winMode"`
	WinnerUserID   *int64     `json:"winnerUserId,omitempty"`
	WinnerName     string     `json:"winnerName,omitempty"`
	WinnerNames    []string   `json:"winnerNames,omitempty"`
	WinnerTitle    string     `json:"winnerTitle,omitempty"`
	WinnerTitleCss string     `json:"winnerTitleCss,omitempty"`
	WinnerAvatar   string     `json:"winnerAvatar,omitempty"`
	WinnerMotto    string     `json:"winnerMotto,omitempty"`
	WinnerWeapon   string     `json:"winnerWeapon,omitempty"`
	ParticipantCnt int        `json:"participantCnt"`
	DurationSec    int        `json:"durationSec"`
	HighDamage     int        `json:"highDamage"`
	HighPlayer     string     `json:"highPlayer,omitempty"`
	HighKills      int        `json:"highKills"`
	HighKillPlayer string     `json:"highKillPlayer,omitempty"`
	HasWinnerInfo  bool       `json:"hasWinnerInfo"`
	HasNewsLog     bool       `json:"hasNewsLog"`
	StartedAt      time.Time  `json:"startedAt"`
	EndedAt        *time.Time `json:"endedAt,omitempty"`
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
	winnerTitle := sj.WinnerTitle
	winnerTitleCss := sj.WinnerTitleCss

	if len(winners) > 0 {
		pw := winners[0]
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
		WinnerTitle:    winnerTitle,
		WinnerTitleCss: winnerTitleCss,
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
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Store == nil {
		writeError(w, http.StatusNotFound, "档案存储未就绪")
		return
	}
	rawID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/matches/"), "/")
	matchID, err := strconv.ParseInt(rawID, 10, 64)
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
