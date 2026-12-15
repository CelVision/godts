package store

import (
	"context"
	"fmt"
	"math"
	"strings"
)

func roundRatePct(wins, valid int) float64 {
	if valid <= 0 {
		return 0
	}
	return math.Round(float64(wins)*1000.0/float64(valid)) / 10.0
}

// GetUsersCareerSummaryByIDs fetches username, active title ID, and career win-rate totals in one batch query.
func (s *SQLiteStore) GetUsersCareerSummaryByIDs(ctx context.Context, userIDs []int64) (map[int64]UserCareerBrief, error) {
	out := make(map[int64]UserCareerBrief)
	seen := make(map[int64]bool, len(userIDs))
	args := make([]any, 0, len(userIDs))
	placeholders := make([]string, 0, len(userIDs))
	for _, id := range userIDs {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		args = append(args, id)
		placeholders = append(placeholders, "?")
	}
	if len(args) == 0 {
		return out, nil
	}

	query := fmt.Sprintf(`
		SELECT
			u.id,
			u.username,
			u.display_name,
			u.active_title_id,
			COALESCE(mp.valid_games, 0),
			COALESCE(mp.win_games, 0)
		FROM users u
		LEFT JOIN (
			SELECT
				user_id,
				COUNT(*) AS valid_games,
				COALESCE(SUM(is_winner), 0) AS win_games
			FROM match_participants
			GROUP BY user_id
		) mp ON mp.user_id = u.id
		WHERE u.id IN (%s)`, strings.Join(placeholders, ","))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var b UserCareerBrief
		if err := rows.Scan(&b.UserID, &b.Username, &b.DisplayName, &b.ActiveTitleID, &b.ValidGames, &b.WinGames); err != nil {
			return nil, err
		}
		b.WinRatePct = roundRatePct(b.WinGames, b.ValidGames)
		out[b.UserID] = b
	}
	return out, rows.Err()
}

// ListLeaderboard returns multi-dimensional global rankings while preserving true rank across search queries.
func (s *SQLiteStore) ListLeaderboard(ctx context.Context, tab, query string, minGamesForWinrate, limit, offset int) ([]LeaderboardEntry, int, error) {
	normTab := strings.ToLower(strings.TrimSpace(tab))
	orderExpr := ""
	baseWhere := ""
	baseArgs := make([]any, 0, 4)

	if minGamesForWinrate <= 0 {
		minGamesForWinrate = 3
	}
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	switch normTab {
	case "credits2":
		orderExpr = "credits2 DESC, credits DESC, valid_games DESC, id ASC"
	case "winrate":
		baseWhere = "WHERE valid_games >= ?"
		baseArgs = append(baseArgs, minGamesForWinrate)
		orderExpr = "win_rate DESC, win_games DESC, valid_games DESC, credits DESC, id ASC"
	case "kills":
		orderExpr = "total_kills DESC, win_games DESC, valid_games DESC, id ASC"
	case "damage":
		orderExpr = "max_damage DESC, total_kills DESC, valid_games DESC, id ASC"
	default:
		normTab = "credits"
		orderExpr = "credits DESC, credits2 DESC, win_games DESC, id ASC"
	}

	cte := fmt.Sprintf(`
		WITH agg AS (
			SELECT
				user_id,
				COUNT(*) AS valid_games,
				COALESCE(SUM(is_winner), 0) AS win_games,
				COALESCE(SUM(kills), 0) AS total_kills,
				COALESCE(MAX(damage_dealt), 0) AS max_damage,
				COALESCE(MAX(match_id), 0) AS last_match_id
			FROM match_participants
			GROUP BY user_id
		),
		base AS (
			SELECT
				u.id,
				u.username,
				u.display_name,
				u.gender,
				u.avatar,
				u.active_title_id,
				u.motto,
				u.credits,
				u.credits2,
				COALESCE(a.valid_games, 0) AS valid_games,
				COALESCE(a.win_games, 0) AS win_games,
				CASE
					WHEN COALESCE(a.valid_games, 0) > 0
					THEN (100.0 * COALESCE(a.win_games, 0)) / a.valid_games
					ELSE 0.0
				END AS win_rate,
				COALESCE(a.total_kills, 0) AS total_kills,
				COALESCE(a.max_damage, 0) AS max_damage,
				COALESCE(a.last_match_id, 0) AS last_match_id
			FROM users u
			LEFT JOIN agg a ON a.user_id = u.id
		),
		filtered_base AS (
			SELECT * FROM base %s
		),
		ranked AS (
			SELECT
				ROW_NUMBER() OVER (ORDER BY %s) AS rk,
				*
			FROM filtered_base
		)
	`, baseWhere, orderExpr)

	searchWhere := ""
	searchArgs := make([]any, 0, len(baseArgs)+2)
	searchArgs = append(searchArgs, baseArgs...)
	trimmedQ := strings.ToLower(strings.TrimSpace(query))
	if trimmedQ != "" {
		like := "%" + trimmedQ + "%"
		searchWhere = "WHERE LOWER(username) LIKE ? OR LOWER(display_name) LIKE ?"
		searchArgs = append(searchArgs, like, like)
	}

	var total int
	countSQL := cte + fmt.Sprintf(`SELECT COUNT(*) FROM ranked %s`, searchWhere)
	if err := s.db.QueryRowContext(ctx, countSQL, searchArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	dataArgs := make([]any, 0, len(searchArgs)+2)
	dataArgs = append(dataArgs, searchArgs...)
	dataArgs = append(dataArgs, limit, offset)

	dataSQL := cte + fmt.Sprintf(`
		SELECT
			rk, id, username, display_name, gender, avatar, active_title_id, motto,
			credits, credits2, valid_games, win_games, total_kills, max_damage, last_match_id
		FROM ranked
		%s
		ORDER BY rk ASC
		LIMIT ? OFFSET ?`, searchWhere)

	rows, err := s.db.QueryContext(ctx, dataSQL, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]LeaderboardEntry, 0, limit)
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(
			&e.Rank,
			&e.UserID,
			&e.Username,
			&e.DisplayName,
			&e.Gender,
			&e.Avatar,
			&e.ActiveTitleID,
			&e.Motto,
			&e.Credits,
			&e.Credits2,
			&e.ValidGames,
			&e.WinGames,
			&e.TotalKills,
			&e.MaxDamage,
			&e.LastMatchID,
		); err != nil {
			return nil, 0, err
		}
		e.WinRatePct = roundRatePct(e.WinGames, e.ValidGames)
		out = append(out, e)
	}
	return out, total, rows.Err()
}
