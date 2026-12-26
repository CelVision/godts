package engine

import (
	"sort"
	"strings"

	"dts2d/internal/protocol"
)

// RoomAlivePlayer holds the sanitized off-field survivor view for GET /api/rooms/{id}/alive.
// Anti-cheat invariant: never add live mapId, mapName, x, y, hp, sp, equipment, or inventory fields.
type RoomAlivePlayer struct {
	ActorID        uint64  `json:"actorId"`
	UserID         int64   `json:"userId,omitempty"`
	Username       string  `json:"username,omitempty"`
	DisplayName    string  `json:"displayName"`
	Gender         string  `json:"gender"`
	Avatar         string  `json:"avatar"`
	ActiveTitleID  int     `json:"activeTitleId,omitempty"`
	ActiveTitle    string  `json:"activeTitle,omitempty"`
	ActiveTitleCss string  `json:"activeTitleCss,omitempty"`
	Level          int     `json:"level"`
	Kills          int     `json:"kills"`
	Money          int     `json:"money"`
	ClubID         int     `json:"clubId"`
	ClubName       string  `json:"clubName"`
	TeamName       string  `json:"teamName,omitempty"`
	Motto          string  `json:"motto,omitempty"`
	AfkState       string  `json:"afkState"` // "online" | "away" | "disconnected"
	SurvivalSec    int     `json:"survivalSec"`
	ValidGames     int     `json:"validGames"`
	WinGames       int     `json:"winGames"`
	WinRatePct     float64 `json:"winRatePct"`
}

// RoomAliveSnapshot exposes the public read-only live survivor list for a room.
type RoomAliveSnapshot struct {
	Room        RoomSummary                 `json:"room"`
	QueryMode   string                      `json:"queryMode"` // "last" | "all"
	TotalAlive  int                         `json:"totalAlive"`
	TeamsHidden bool                        `json:"teamsHidden"`
	Combo       bool                        `json:"combo"`
	Duel        bool                        `json:"duel"`
	SponsorOpen bool                        `json:"sponsorOpen,omitempty"`
	Gamble      *protocol.RoomGambleSummary `json:"gamble,omitempty"`
	Players     []RoomAlivePlayer           `json:"players"`
}

// ExportRoomAlive returns surviving human participants sorted by money DESC, kills DESC, level DESC.
// In combo/duel phases team names are omitted; live locations, HP/SP, and equipment are never exported.
func (w *SimWorld) ExportRoomAlive(summary RoomSummary, queryMode string) RoomAliveSnapshot {
	mode := strings.ToLower(strings.TrimSpace(queryMode))
	if mode != "all" {
		mode = "last"
	}
	if w == nil {
		return RoomAliveSnapshot{
			Room:      summary,
			QueryMode: mode,
			Players:   make([]RoomAlivePlayer, 0),
		}
	}

	w.mu.Lock()
	combo := w.Match.Phase == MatchPhaseCombo
	duel := w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted
	teamsHidden := combo || duel

	players := make([]RoomAlivePlayer, 0, 16)
	for _, a := range w.actors {
		if a == nil || a.IsBot || !a.Alive {
			continue
		}
		gender := "f"
		var userID int64
		var titleID int
		var title, titleCss, motto string
		afkState := "online"
		survivalSec := 0
		if a.Player != nil {
			userID = a.Player.UserID
			if a.Player.Gender == "m" || a.Player.Gender == "f" {
				gender = a.Player.Gender
			}
			titleID = a.Player.ActiveTitleID
			title = strings.TrimSpace(a.Player.ActiveTitle)
			titleCss = strings.TrimSpace(a.Player.ActiveTitleCss)
			motto = strings.TrimSpace(a.Player.Motto)
			if a.Player.AwayInLobby {
				afkState = "away"
			} else if a.Player.Disconnected {
				afkState = "disconnected"
			}
			surv := int(a.Player.SurvivalSec)
			if el := int(w.SimTimeSec - a.Player.JoinSimSec); el > surv {
				surv = el
			}
			if surv > 0 {
				survivalSec = surv
			}
		}
		teamName := ""
		if !teamsHidden {
			teamName = strings.TrimSpace(a.TeamID)
		}
		avatar := strings.TrimSpace(a.Avatar)
		if avatar == "" {
			avatar = gender + "_0.gif"
		}
		var username string
		var validGames, winGames int
		var winRatePct float64
		if a.Player != nil && a.Player.CareerLoaded {
			username = a.Player.Username
			validGames = a.Player.CareerValidGames
			winGames = a.Player.CareerWinGames
			winRatePct = a.Player.CareerWinRatePct
		}
		players = append(players, RoomAlivePlayer{
			ActorID:        a.ID,
			UserID:         userID,
			Username:       username,
			DisplayName:    a.Name,
			Gender:         gender,
			Avatar:         avatar,
			ActiveTitleID:  titleID,
			ActiveTitle:    title,
			ActiveTitleCss: titleCss,
			Level:          a.Level,
			Kills:          a.Kills,
			Money:          a.Money,
			ClubID:         a.ClubID,
			ClubName:       clubDisplayName(a.ClubID),
			TeamName:       teamName,
			Motto:          motto,
			AfkState:       afkState,
			SurvivalSec:    survivalSec,
			ValidGames:     validGames,
			WinGames:       winGames,
			WinRatePct:     winRatePct,
		})
	}
	w.mu.Unlock()

	sort.Slice(players, func(i, j int) bool {
		if players[i].Money != players[j].Money {
			return players[i].Money > players[j].Money
		}
		if players[i].Kills != players[j].Kills {
			return players[i].Kills > players[j].Kills
		}
		if players[i].Level != players[j].Level {
			return players[i].Level > players[j].Level
		}
		return players[i].ActorID < players[j].ActorID
	})

	totalAlive := len(players)
	if mode == "last" && len(players) > 50 {
		players = players[:50]
	}

	return RoomAliveSnapshot{
		Room:        summary,
		QueryMode:   mode,
		TotalAlive:  totalAlive,
		TeamsHidden: teamsHidden,
		Combo:       combo,
		Duel:        duel,
		Players:     players,
	}
}
