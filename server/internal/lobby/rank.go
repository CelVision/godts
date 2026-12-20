package lobby

import (
	"net/http"
	"strconv"
	"strings"

	"dts2d/internal/protocol"
)

const rankMinGamesForWinrate = 3

func (s *Server) handleRoomAlive(w http.ResponseWriter, r *http.Request, roomID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Rooms == nil {
		writeError(w, http.StatusServiceUnavailable, "room manager unavailable")
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeError(w, http.StatusNotFound, "房间不存在")
		return
	}

	summary := room.Summary()
	snap := room.Sim.ExportRoomAlive(summary, r.URL.Query().Get("mode"))
	var viewerUserID int64
	var viewerCredits2 int
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			viewerUserID = user.ID
			viewerCredits2 = user.Credits2
		}
	}
	if s.AliveQiegao != nil {
		snap.Gamble = s.AliveQiegao.BuildSummary(summary, viewerUserID, viewerCredits2)
	}
	allowed, _ := JudgeAliveQiegaoAllowed(summary)
	snap.SponsorOpen = allowed && summary.EntryOpen && summary.Phase != "ended"
	if s.Store != nil && len(snap.Players) > 0 {
		missingIDs := make([]int64, 0, len(snap.Players))
		seenMissing := make(map[int64]bool)
		for _, p := range snap.Players {
			if p.UserID > 0 && p.Username == "" && !seenMissing[p.UserID] {
				seenMissing[p.UserID] = true
				missingIDs = append(missingIDs, p.UserID)
			}
		}
		if len(missingIDs) > 0 {
			if briefs, err := s.Store.GetUsersCareerSummaryByIDs(r.Context(), missingIDs); err == nil {
				gd := s.currentGameData()
				for i := range snap.Players {
					uid := snap.Players[i].UserID
					if uid <= 0 || snap.Players[i].Username != "" {
						continue
					}
					if b, found := briefs[uid]; found {
						snap.Players[i].Username = b.Username
						snap.Players[i].ValidGames = b.ValidGames
						snap.Players[i].WinGames = b.WinGames
						snap.Players[i].WinRatePct = b.WinRatePct
						room.Sim.SetPlayerCareerBrief(snap.Players[i].ActorID, b.Username, b.ValidGames, b.WinGames, b.WinRatePct)
						if snap.Players[i].ActiveTitle == "" && gd != nil && gd.TitlesByID != nil {
							if ts := gd.TitlesByID[b.ActiveTitleID]; ts != nil {
								snap.Players[i].ActiveTitle = ts.Name
								snap.Players[i].ActiveTitleCss = ts.CSSClass
							}
						}
					}
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, snap)
}

type LeaderboardEntryView = protocol.LeaderboardEntryView

func (s *Server) handleRank(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "store unavailable")
		return
	}

	q := r.URL.Query()
	tab := strings.ToLower(strings.TrimSpace(q.Get("tab")))
	switch tab {
	case "credits2", "winrate", "kills", "damage":
	default:
		tab = "credits"
	}
	search := strings.TrimSpace(q.Get("q"))
	limit := 50
	if rawLim := strings.TrimSpace(q.Get("limit")); rawLim != "" {
		if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
			if n > 100 {
				n = 100
			}
			limit = n
		}
	}
	offset := 0
	if rawOff := strings.TrimSpace(q.Get("offset")); rawOff != "" {
		if n, err := strconv.Atoi(rawOff); err == nil && n >= 0 {
			offset = n
		}
	}

	entries, total, err := s.Store.ListLeaderboard(r.Context(), tab, search, rankMinGamesForWinrate, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询排行榜失败")
		return
	}

	gd := s.currentGameData()
	items := make([]LeaderboardEntryView, 0, len(entries))
	for _, e := range entries {
		titleName := "参展者"
		titleCss := ""
		if gd != nil && gd.TitlesByID != nil {
			if ts := gd.TitlesByID[e.ActiveTitleID]; ts != nil {
				titleName = ts.Name
				titleCss = ts.CSSClass
			} else if ts := gd.TitlesByID[0]; ts != nil {
				titleName = ts.Name
				titleCss = ts.CSSClass
			}
		}
		items = append(items, LeaderboardEntryView{
			Rank:           e.Rank,
			UserID:         e.UserID,
			Username:       e.Username,
			DisplayName:    e.DisplayName,
			Gender:         e.Gender,
			Avatar:         e.Avatar,
			ActiveTitleID:  e.ActiveTitleID,
			ActiveTitle:    titleName,
			ActiveTitleCss: titleCss,
			Motto:          e.Motto,
			Credits:        e.Credits,
			Credits2:       e.Credits2,
			ValidGames:     e.ValidGames,
			WinGames:       e.WinGames,
			WinRatePct:     e.WinRatePct,
			TotalKills:     e.TotalKills,
			MaxDamage:      e.MaxDamage,
			LastMatchID:    e.LastMatchID,
		})
	}

	writeJSON(w, http.StatusOK, protocol.LeaderboardResponse{
		Tab:                tab,
		Query:              search,
		Total:              total,
		Limit:              limit,
		Offset:             offset,
		MinGamesForWinrate: rankMinGamesForWinrate,
		Items:              items,
	})
}
