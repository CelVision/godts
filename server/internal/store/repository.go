package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// ErrExchangeValidation marks user-input validation errors on currency exchange.
var ErrExchangeValidation = errors.New("exchange validation")

// ErrInsufficientQiegao marks insufficient qiegao (credits2) balance for paid operations such as mail recovery.
var ErrInsufficientQiegao = errors.New("insufficient qiegao")

// ErrMessageValidation marks malformed or disallowed message input.
var ErrMessageValidation = errors.New("message validation")

//go:embed schema.sql
var schemaSQL string

type User struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	PasswordHash  string    `json:"-"`
	DisplayName   string    `json:"displayName"`
	Role          string    `json:"role"`
	Avatar        string    `json:"avatar"`
	Gender        string    `json:"gender"`
	Motto         string    `json:"motto"`
	KillMsg       string    `json:"killMsg"`
	LastWord      string    `json:"lastWord"`
	ActiveTitleID int       `json:"activeTitleId"`
	Credits       int       `json:"credits"`
	Credits2      int       `json:"credits2"`
	DailyJSON     string    `json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}

type UserProfileUpdate struct {
	DisplayName   string
	Avatar        string
	Gender        string
	Motto         string
	KillMsg       string
	LastWord      string
	ActiveTitleID int
	PasswordHash  string
}

type UserCareerStats struct {
	TotalMatches     int     `json:"totalMatches"`
	Wins             int     `json:"wins"`
	WinRate          float64 `json:"winRate"`
	TotalKills       int     `json:"totalKills"`
	TotalDamage      int     `json:"totalDamage"`
	MaxDamage        int     `json:"maxDamage"`
	TotalSurvivalSec int     `json:"totalSurvivalSec"`
	FavoriteClubID   int     `json:"favoriteClubId"`
}

type UserMatchRecord struct {
	MatchID     int64      `json:"matchId"`
	RoomID      string     `json:"roomId"`
	Mode        string     `json:"mode"`
	EndingType  string     `json:"endingType"`
	ClubID      int        `json:"clubId"`
	Kills       int        `json:"kills"`
	DamageDealt int        `json:"damageDealt"`
	SurvivalSec int        `json:"survivalSec"`
	Placement   int        `json:"placement"`
	IsWinner    bool       `json:"isWinner"`
	StartedAt   time.Time  `json:"startedAt"`
	EndedAt     *time.Time `json:"endedAt,omitempty"`
}

type UserAchievementRecord struct {
	UserID       int64      `json:"userId"`
	AchID        int        `json:"achId"`
	Stage        int        `json:"stage"`
	ProgressNum  int        `json:"progressNum"`
	ProgressJSON string     `json:"progressJson,omitempty"`
	CompletedAt  *time.Time `json:"completedAt,omitempty"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type UserTitleRecord struct {
	UserID     int64     `json:"userId"`
	TitleID    int       `json:"titleId"`
	Source     string    `json:"source"`
	UnlockedAt time.Time `json:"unlockedAt"`
}

type UserRewardLog struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"userId"`
	Kind          string    `json:"kind"`
	DeltaCredits  int       `json:"deltaCredits"`
	DeltaCredits2 int       `json:"deltaCredits2"`
	TitleID       int       `json:"titleId"`
	AchID         int       `json:"achId"`
	AchStage      int       `json:"achStage"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Match struct {
	ID           int64      `json:"id"`
	RoomID       string     `json:"roomId"`
	Mode         string     `json:"mode"`
	EndingType   string     `json:"endingType"`
	WinnerUserID *int64     `json:"winnerUserId,omitempty"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      *time.Time `json:"endedAt,omitempty"`
	SummaryJSON  string     `json:"summaryJson"`
	WinnerJSON   string     `json:"winnerJson,omitempty"`
	NewsJSON     string     `json:"newsJson,omitempty"`
	HasNewsLog   bool       `json:"hasNewsLog,omitempty"`
}

type MatchParticipant struct {
	MatchID     int64 `json:"matchId"`
	UserID      int64 `json:"userId"`
	ClubID      int   `json:"clubId"`
	Kills       int   `json:"kills"`
	DamageDealt int   `json:"damageDealt"`
	SurvivalSec int   `json:"survivalSec"`
	Placement   int   `json:"placement"`
	IsWinner    bool  `json:"isWinner"`
}

type UserCareerBrief struct {
	UserID        int64   `json:"userId"`
	Username      string  `json:"username"`
	DisplayName   string  `json:"displayName"`
	ActiveTitleID int     `json:"activeTitleId"`
	ValidGames    int     `json:"validGames"`
	WinGames      int     `json:"winGames"`
	WinRatePct    float64 `json:"winRatePct"`
}

type LeaderboardEntry struct {
	Rank          int     `json:"rank"`
	UserID        int64   `json:"userId"`
	Username      string  `json:"username"`
	DisplayName   string  `json:"displayName"`
	Gender        string  `json:"gender"`
	Avatar        string  `json:"avatar"`
	ActiveTitleID int     `json:"activeTitleId"`
	Motto         string  `json:"motto"`
	Credits       int     `json:"credits"`
	Credits2      int     `json:"credits2"`
	ValidGames    int     `json:"validGames"`
	WinGames      int     `json:"winGames"`
	WinRatePct    float64 `json:"winRatePct"`
	TotalKills    int     `json:"totalKills"`
	MaxDamage     int     `json:"maxDamage"`
	LastMatchID   int64   `json:"lastMatchId"`
}

type MessageRecord struct {
	ID         int64      `json:"id"`
	OrigID     int64      `json:"origId,omitempty"`
	SenderUID  int64      `json:"senderUid"`
	SenderName string     `json:"senderName"`
	ReceiverID int64      `json:"receiverId"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	Enclosure  string     `json:"enclosure"`
	IsRead     bool       `json:"isRead"`
	IsClaimed  bool       `json:"isClaimed"`
	CreatedAt  time.Time  `json:"createdAt"`
	DeletedAt  *time.Time `json:"deletedAt,omitempty"`
}

type AdminAuditLog struct {
	ID          int64     `json:"id"`
	AdminUserID int64     `json:"adminUserId"`
	AdminName   string    `json:"adminName"`
	Action      string    `json:"action"`
	Target      string    `json:"target"`
	DetailJSON  string    `json:"detailJson"`
	RemoteAddr  string    `json:"remoteAddr"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type AdminTableColumn struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	NotNull    bool   `json:"notNull"`
	PrimaryKey bool   `json:"primaryKey"`
	Redacted   bool   `json:"redacted"`
}

type AdminTableMeta struct {
	Name     string             `json:"name"`
	RowCount int64              `json:"rowCount"`
	Columns  []AdminTableColumn `json:"columns"`
}

type AdminTableRowsResult struct {
	Table   string
	Total   int
	Limit   int
	Offset  int
	Columns []string
	Rows    [][]any
}

type AdminSQLQueryResult struct {
	Columns    []string
	Rows       [][]any
	RowCount   int
	Truncated  bool
	DurationMs int64
}

// Repository abstracts persistence so SQLite can be swapped for PostgreSQL later.
type Repository interface {
	CountUsers(ctx context.Context) (int, error)
	CreateUser(ctx context.Context, username, passwordHash, displayName string) (*User, error)
	CreateUserWithMeta(ctx context.Context, username, passwordHash, displayName, role, avatar string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByID(ctx context.Context, id int64) (*User, error)
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUserRole(ctx context.Context, id int64, role string) error
	UpdateUserProfile(ctx context.Context, id int64, displayName, avatar string) error
	UpdateUserProfileFull(ctx context.Context, id int64, upd UserProfileUpdate) error
	GetUserCareerStats(ctx context.Context, userID int64) (UserCareerStats, error)
	ListUserRecentMatches(ctx context.Context, userID int64, limit int) ([]UserMatchRecord, error)
	ListUserAchievements(ctx context.Context, userID int64) ([]UserAchievementRecord, error)
	GetUserAchievement(ctx context.Context, userID int64, achID int) (*UserAchievementRecord, error)
	UpsertUserAchievement(ctx context.Context, rec UserAchievementRecord) error
	DeleteUserAchievements(ctx context.Context, userID int64, achIDs []int) error
	ListUserTitles(ctx context.Context, userID int64) ([]UserTitleRecord, error)
	GrantUserTitle(ctx context.Context, userID int64, titleID int, source string) error
	GrantUserTitleWithResult(ctx context.Context, userID int64, titleID int, source string) (bool, error)
	AddUserCredits(ctx context.Context, userID int64, deltaCredits, deltaCredits2 int) (int, int, error)
	SpendUserQiegao(ctx context.Context, userID int64, amount int, kind, note string) (newCredits2 int, err error)
	GrantUserQiegao(ctx context.Context, userID int64, amount int, kind, note string) (newCredits2 int, err error)
	ExchangeUserCredits(ctx context.Context, userID int64, direction string, amount int) (int, int, int, int, error)
	AddUserRewardLog(ctx context.Context, log UserRewardLog) error
	ListUserRewardLogs(ctx context.Context, userID int64, limit int) ([]UserRewardLog, error)
	UpdateUserDailyJSON(ctx context.Context, userID int64, dailyJSON string) error
	CreateMatch(ctx context.Context, roomID, mode string) (*Match, error)
	FinishMatch(ctx context.Context, matchID int64, endingType string, winnerUserID *int64, summaryJSON string) error
	FinishMatchWithArchive(ctx context.Context, matchID int64, endingType string, winnerUserID *int64, summaryJSON, winnerJSON, newsJSON string) error
	UpdateMatchWinnerPayload(ctx context.Context, matchID int64, summaryJSON, winnerJSON string) error
	ListRecentMatches(ctx context.Context, limit int) ([]Match, error)
	ListMatchesArchive(ctx context.Context, limit, offset int) ([]Match, int, error)
	GetMatchByID(ctx context.Context, matchID int64) (*Match, error)
	AddMatchParticipant(ctx context.Context, p MatchParticipant) error
	ListMatchParticipants(ctx context.Context, matchID int64) ([]MatchParticipant, error)
	GetUsersCareerSummaryByIDs(ctx context.Context, userIDs []int64) (map[int64]UserCareerBrief, error)
	ListLeaderboard(ctx context.Context, tab, query string, minGamesForWinrate, limit, offset int) ([]LeaderboardEntry, int, error)
	CreateMessage(ctx context.Context, msg MessageRecord) (*MessageRecord, error)
	ListMessages(ctx context.Context, userID int64, box string, limit, offset int) ([]MessageRecord, int, error)
	CountUnreadMessages(ctx context.Context, userID int64) (int, error)
	MarkMessagesRead(ctx context.Context, userID int64, ids []int64, markAll bool) (int64, error)
	ListUnclaimedInboxMessageIDs(ctx context.Context, userID int64) ([]int64, error)
	ClaimInboxMessageAtomic(ctx context.Context, userID, msgID int64) (*MessageRecord, bool, error)
	SoftDeleteMessages(ctx context.Context, userID int64, ids []int64) (int64, error)
	HardDeleteMessages(ctx context.Context, userID int64, ids []int64, clearAll bool) (int64, error)
	RecoverDeletedMessages(ctx context.Context, userID int64, ids []int64, costPerMsg int) (recoveredCount int, totalCost int, newCredits2 int, err error)
	AddAdminAuditLog(ctx context.Context, entry AdminAuditLog) error
	ListAdminAuditLogs(ctx context.Context, actionFilter string, limit, offset int) ([]AdminAuditLog, int, error)
	ListAdminTables(ctx context.Context) ([]AdminTableMeta, error)
	QueryAdminTableRows(ctx context.Context, table, search string, limit, offset int) (*AdminTableRowsResult, error)
	RunAdminReadOnlySQL(ctx context.Context, query string, maxRows int) (*AdminSQLQueryResult, error)
	AdminResetUserPassword(ctx context.Context, userID int64, passwordHash string) error
	BackupSQLiteSnapshot(ctx context.Context, destPath string) error
	Close() error
}

// SQLiteStore implements Repository on SQLite using WAL mode.
type SQLiteStore struct {
	db     *sql.DB
	roDB   *sql.DB
	dbPath string
}

func OpenSQLite(ctx context.Context, dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}
	// Single writer connection prevents SQLITE_BUSY under concurrent goroutines.
	db.SetMaxOpenConns(1)

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec %q: %w", pragma, err)
		}
	}

	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	if err := migrateUsersColumns(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate users columns: %w", err)
	}
	if err := migrateMatchesColumns(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate matches columns: %w", err)
	}

	var roDB *sql.DB
	if dbPath != ":memory:" && !strings.Contains(dbPath, "mode=memory") {
		ro, err := sql.Open("sqlite", dbPath)
		if err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("open readonly sqlite %q: %w", dbPath, err)
		}
		ro.SetMaxOpenConns(1)
		for _, pragma := range []string{
			"PRAGMA query_only=ON;",
			"PRAGMA busy_timeout=2000;",
		} {
			if _, err := ro.ExecContext(ctx, pragma); err != nil {
				_ = ro.Close()
				_ = db.Close()
				return nil, fmt.Errorf("exec readonly %q: %w", pragma, err)
			}
		}
		roDB = ro
	}

	return &SQLiteStore{db: db, roDB: roDB, dbPath: dbPath}, nil
}

type columnMigration struct {
	name string
	ddl  string
}

func ensureTableColumns(ctx context.Context, db *sql.DB, tableName string, cols []columnMigration) error {
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info(%s)`, tableName))
	if err != nil {
		return err
	}
	defer rows.Close()

	existing := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return err
		}
		existing[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range cols {
		if existing[c.name] {
			continue
		}
		if _, err := db.ExecContext(ctx, c.ddl); err != nil {
			return err
		}
	}
	return nil
}

func migrateUsersColumns(ctx context.Context, db *sql.DB) error {
	return ensureTableColumns(ctx, db, "users", []columnMigration{
		{"role", `ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'player'`},
		{"avatar", `ALTER TABLE users ADD COLUMN avatar TEXT NOT NULL DEFAULT 'f_0.gif'`},
		{"gender", `ALTER TABLE users ADD COLUMN gender TEXT NOT NULL DEFAULT 'f'`},
		{"motto", `ALTER TABLE users ADD COLUMN motto TEXT NOT NULL DEFAULT ''`},
		{"kill_msg", `ALTER TABLE users ADD COLUMN kill_msg TEXT NOT NULL DEFAULT ''`},
		{"last_word", `ALTER TABLE users ADD COLUMN last_word TEXT NOT NULL DEFAULT ''`},
		{"active_title_id", `ALTER TABLE users ADD COLUMN active_title_id INTEGER NOT NULL DEFAULT 0`},
		{"credits", `ALTER TABLE users ADD COLUMN credits INTEGER NOT NULL DEFAULT 0`},
		{"credits2", `ALTER TABLE users ADD COLUMN credits2 INTEGER NOT NULL DEFAULT 0`},
		{"daily_json", `ALTER TABLE users ADD COLUMN daily_json TEXT NOT NULL DEFAULT ''`},
	})
}

func migrateMatchesColumns(ctx context.Context, db *sql.DB) error {
	return ensureTableColumns(ctx, db, "matches", []columnMigration{
		{"winner_json", `ALTER TABLE matches ADD COLUMN winner_json TEXT NOT NULL DEFAULT '{}'`},
		{"news_json", `ALTER TABLE matches ADD COLUMN news_json TEXT NOT NULL DEFAULT '[]'`},
	})
}

func (s *SQLiteStore) DB() *sql.DB {
	return s.db
}

func (s *SQLiteStore) Close() error {
	var firstErr error
	if s.roDB != nil {
		if err := s.roDB.Close(); err != nil {
			firstErr = err
		}
	}
	if s.db != nil {
		if err := s.db.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s *SQLiteStore) CountUsers(ctx context.Context) (int, error) {
	var cnt int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&cnt); err != nil {
		return 0, err
	}
	return cnt, nil
}

func (s *SQLiteStore) CreateUser(ctx context.Context, username, passwordHash, displayName string) (*User, error) {
	return s.CreateUserWithMeta(ctx, username, passwordHash, displayName, "player", "f_0.gif")
}

func (s *SQLiteStore) CreateUserWithMeta(ctx context.Context, username, passwordHash, displayName, role, avatar string) (*User, error) {
	if role != "admin" {
		role = "player"
	}
	if avatar == "" {
		avatar = "f_0.gif"
	}
	gender := "f"
	if strings.HasPrefix(avatar, "m_") {
		gender = "m"
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, display_name, role, avatar, gender) VALUES (?, ?, ?, ?, ?, ?)`,
		username, passwordHash, displayName, role, avatar, gender,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	_ = s.GrantUserTitle(ctx, id, 0, "default")
	return &User{
		ID:            id,
		Username:      username,
		PasswordHash:  passwordHash,
		DisplayName:   displayName,
		Role:          role,
		Avatar:        avatar,
		Gender:        gender,
		ActiveTitleID: 0,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

const userSelectCols = `id, username, password_hash, display_name, role, avatar, gender, motto, kill_msg, last_word, active_title_id, credits, credits2, daily_json, created_at`

func scanUserRow(scanner interface{ Scan(...any) error }) (*User, error) {
	var u User
	if err := scanner.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Role, &u.Avatar,
		&u.Gender, &u.Motto, &u.KillMsg, &u.LastWord, &u.ActiveTitleID,
		&u.Credits, &u.Credits2, &u.DailyJSON, &u.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *SQLiteStore) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+userSelectCols+` FROM users WHERE username = ?`, username)
	return scanUserRow(row)
}

func (s *SQLiteStore) GetUserByID(ctx context.Context, id int64) (*User, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+userSelectCols+` FROM users WHERE id = ?`, id)
	return scanUserRow(row)
}

func (s *SQLiteStore) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+userSelectCols+` FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) UpdateUserRole(ctx context.Context, id int64, role string) error {
	if role != "admin" {
		role = "player"
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET role = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		role, id,
	)
	return err
}

func (s *SQLiteStore) UpdateUserProfile(ctx context.Context, id int64, displayName, avatar string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET display_name = ?, avatar = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		displayName, avatar, id,
	)
	return err
}

func (s *SQLiteStore) UpdateUserProfileFull(ctx context.Context, id int64, upd UserProfileUpdate) error {
	if upd.Gender != "m" {
		upd.Gender = "f"
	}
	if upd.PasswordHash != "" {
		_, err := s.db.ExecContext(ctx,
			`UPDATE users SET display_name = ?, avatar = ?, gender = ?, motto = ?, kill_msg = ?, last_word = ?, active_title_id = ?, password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			upd.DisplayName, upd.Avatar, upd.Gender, upd.Motto, upd.KillMsg, upd.LastWord, upd.ActiveTitleID, upd.PasswordHash, id,
		)
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET display_name = ?, avatar = ?, gender = ?, motto = ?, kill_msg = ?, last_word = ?, active_title_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		upd.DisplayName, upd.Avatar, upd.Gender, upd.Motto, upd.KillMsg, upd.LastWord, upd.ActiveTitleID, id,
	)
	return err
}

func (s *SQLiteStore) GetUserCareerStats(ctx context.Context, userID int64) (UserCareerStats, error) {
	var st UserCareerStats
	row := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN is_winner != 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(kills), 0),
			COALESCE(SUM(damage_dealt), 0),
			COALESCE(MAX(damage_dealt), 0),
			COALESCE(SUM(survival_sec), 0)
		FROM match_participants
		WHERE user_id = ?`, userID)
	if err := row.Scan(&st.TotalMatches, &st.Wins, &st.TotalKills, &st.TotalDamage, &st.MaxDamage, &st.TotalSurvivalSec); err != nil {
		return st, err
	}
	if st.TotalMatches > 0 {
		st.WinRate = float64(st.Wins) * 100.0 / float64(st.TotalMatches)
		var favClub int
		err := s.db.QueryRowContext(ctx, `
			SELECT club_id FROM match_participants
			WHERE user_id = ?
			GROUP BY club_id
			ORDER BY COUNT(*) DESC, SUM(kills) DESC
			LIMIT 1`, userID).Scan(&favClub)
		if err == nil {
			st.FavoriteClubID = favClub
		}
	}
	return st, nil
}

func (s *SQLiteStore) ListUserRecentMatches(ctx context.Context, userID int64, limit int) ([]UserMatchRecord, error) {
	if limit <= 0 {
		limit = 15
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT mp.match_id, m.room_id, m.mode, m.ending_type, mp.club_id, mp.kills, mp.damage_dealt, mp.survival_sec, mp.placement, mp.is_winner, m.started_at, m.ended_at
		FROM match_participants mp
		JOIN matches m ON m.id = mp.match_id
		WHERE mp.user_id = ?
		ORDER BY mp.match_id DESC
		LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []UserMatchRecord
	for rows.Next() {
		var r UserMatchRecord
		var w int
		var ended sql.NullTime
		if err := rows.Scan(
			&r.MatchID, &r.RoomID, &r.Mode, &r.EndingType, &r.ClubID,
			&r.Kills, &r.DamageDealt, &r.SurvivalSec, &r.Placement, &w,
			&r.StartedAt, &ended,
		); err != nil {
			return nil, err
		}
		r.IsWinner = w != 0
		if ended.Valid {
			t := ended.Time
			r.EndedAt = &t
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ListUserAchievements(ctx context.Context, userID int64) ([]UserAchievementRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT user_id, ach_id, stage, progress_num, progress_json, completed_at, updated_at
		FROM user_achievements
		WHERE user_id = ?
		ORDER BY ach_id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []UserAchievementRecord
	for rows.Next() {
		var r UserAchievementRecord
		var completed sql.NullTime
		if err := rows.Scan(&r.UserID, &r.AchID, &r.Stage, &r.ProgressNum, &r.ProgressJSON, &completed, &r.UpdatedAt); err != nil {
			return nil, err
		}
		if completed.Valid {
			t := completed.Time
			r.CompletedAt = &t
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) UpsertUserAchievement(ctx context.Context, rec UserAchievementRecord) error {
	var compVal any
	if rec.CompletedAt != nil {
		compVal = rec.CompletedAt.UTC()
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_achievements (user_id, ach_id, stage, progress_num, progress_json, completed_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(user_id, ach_id) DO UPDATE SET
			stage = excluded.stage,
			progress_num = excluded.progress_num,
			progress_json = excluded.progress_json,
			completed_at = COALESCE(user_achievements.completed_at, excluded.completed_at),
			updated_at = CURRENT_TIMESTAMP`,
		rec.UserID, rec.AchID, rec.Stage, rec.ProgressNum, rec.ProgressJSON, compVal,
	)
	return err
}

func (s *SQLiteStore) DeleteUserAchievements(ctx context.Context, userID int64, achIDs []int) error {
	if len(achIDs) == 0 {
		return nil
	}
	placeholders := make([]string, len(achIDs))
	args := make([]any, 0, len(achIDs)+1)
	args = append(args, userID)
	for i, aid := range achIDs {
		placeholders[i] = "?"
		args = append(args, aid)
	}
	q := `DELETE FROM user_achievements WHERE user_id = ? AND ach_id IN (` + strings.Join(placeholders, ",") + `)`
	_, err := s.db.ExecContext(ctx, q, args...)
	return err
}

func (s *SQLiteStore) ListUserTitles(ctx context.Context, userID int64) ([]UserTitleRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT user_id, title_id, source, unlocked_at
		FROM user_titles
		WHERE user_id = ?
		ORDER BY title_id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []UserTitleRecord
	for rows.Next() {
		var r UserTitleRecord
		if err := rows.Scan(&r.UserID, &r.TitleID, &r.Source, &r.UnlockedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GrantUserTitle(ctx context.Context, userID int64, titleID int, source string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO user_titles (user_id, title_id, source) VALUES (?, ?, ?)`,
		userID, titleID, source,
	)
	return err
}

func (s *SQLiteStore) UpdateUserDailyJSON(ctx context.Context, userID int64, dailyJSON string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE users SET daily_json = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		dailyJSON, userID,
	)
	return err
}

func (s *SQLiteStore) CreateMatch(ctx context.Context, roomID, mode string) (*Match, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO matches (room_id, mode) VALUES (?, ?)`,
		roomID, mode,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Match{
		ID:          id,
		RoomID:      roomID,
		Mode:        mode,
		StartedAt:   time.Now().UTC(),
		SummaryJSON: "{}",
	}, nil
}

func (s *SQLiteStore) FinishMatch(ctx context.Context, matchID int64, endingType string, winnerUserID *int64, summaryJSON string) error {
	return s.FinishMatchWithArchive(ctx, matchID, endingType, winnerUserID, summaryJSON, "{}", "[]")
}

func (s *SQLiteStore) FinishMatchWithArchive(ctx context.Context, matchID int64, endingType string, winnerUserID *int64, summaryJSON, winnerJSON, newsJSON string) error {
	if summaryJSON == "" {
		summaryJSON = "{}"
	}
	if winnerJSON == "" {
		winnerJSON = "{}"
	}
	if newsJSON == "" {
		newsJSON = "[]"
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE matches
		 SET ending_type = ?, winner_user_id = ?, ended_at = CURRENT_TIMESTAMP, summary_json = ?, winner_json = ?, news_json = ?
		 WHERE id = ?`,
		endingType, winnerUserID, summaryJSON, winnerJSON, newsJSON, matchID,
	)
	return err
}

func (s *SQLiteStore) UpdateMatchWinnerPayload(ctx context.Context, matchID int64, summaryJSON, winnerJSON string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE matches SET summary_json = ?, winner_json = ? WHERE id = ?`,
		summaryJSON, winnerJSON, matchID,
	)
	return err
}

func (s *SQLiteStore) ListRecentMatches(ctx context.Context, limit int) ([]Match, error) {
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_id, mode, ending_type, winner_user_id, started_at, ended_at, summary_json
		 FROM matches
		 WHERE ending_type != '' OR ended_at IS NOT NULL
		 ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Match
	for rows.Next() {
		var m Match
		var winner sql.NullInt64
		var ended sql.NullTime
		if err := rows.Scan(&m.ID, &m.RoomID, &m.Mode, &m.EndingType, &winner, &m.StartedAt, &ended, &m.SummaryJSON); err != nil {
			return nil, err
		}
		if winner.Valid {
			v := winner.Int64
			m.WinnerUserID = &v
		}
		if ended.Valid {
			t := ended.Time
			m.EndedAt = &t
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) ListMatchesArchive(ctx context.Context, limit, offset int) ([]Match, int, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM matches WHERE ending_type != '' OR ended_at IS NOT NULL`,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_id, mode, ending_type, winner_user_id, started_at, ended_at, summary_json, winner_json,
		        CASE WHEN length(trim(news_json)) > 2 THEN 1 ELSE 0 END AS has_news
		 FROM matches
		 WHERE ending_type != '' OR ended_at IS NOT NULL
		 ORDER BY id DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []Match
	for rows.Next() {
		var m Match
		var winner sql.NullInt64
		var ended sql.NullTime
		var hasNews int
		if err := rows.Scan(&m.ID, &m.RoomID, &m.Mode, &m.EndingType, &winner, &m.StartedAt, &ended, &m.SummaryJSON, &m.WinnerJSON, &hasNews); err != nil {
			return nil, 0, err
		}
		if winner.Valid {
			v := winner.Int64
			m.WinnerUserID = &v
		}
		if ended.Valid {
			t := ended.Time
			m.EndedAt = &t
		}
		m.HasNewsLog = hasNews != 0
		out = append(out, m)
	}
	return out, total, rows.Err()
}

func (s *SQLiteStore) GetMatchByID(ctx context.Context, matchID int64) (*Match, error) {
	var m Match
	var winner sql.NullInt64
	var ended sql.NullTime
	err := s.db.QueryRowContext(ctx,
		`SELECT id, room_id, mode, ending_type, winner_user_id, started_at, ended_at, summary_json, winner_json, news_json
		 FROM matches WHERE id = ?`,
		matchID,
	).Scan(&m.ID, &m.RoomID, &m.Mode, &m.EndingType, &winner, &m.StartedAt, &ended, &m.SummaryJSON, &m.WinnerJSON, &m.NewsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if winner.Valid {
		v := winner.Int64
		m.WinnerUserID = &v
	}
	if ended.Valid {
		t := ended.Time
		m.EndedAt = &t
	}
	m.HasNewsLog = len(strings.TrimSpace(m.NewsJSON)) > 2
	return &m, nil
}

func (s *SQLiteStore) AddMatchParticipant(ctx context.Context, p MatchParticipant) error {
	winnerInt := 0
	if p.IsWinner {
		winnerInt = 1
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO match_participants (match_id, user_id, club_id, kills, damage_dealt, survival_sec, placement, is_winner)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.MatchID, p.UserID, p.ClubID, p.Kills, p.DamageDealt, p.SurvivalSec, p.Placement, winnerInt,
	)
	return err
}

func (s *SQLiteStore) ListMatchParticipants(ctx context.Context, matchID int64) ([]MatchParticipant, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT match_id, user_id, club_id, kills, damage_dealt, survival_sec, placement, is_winner
		 FROM match_participants WHERE match_id = ? ORDER BY placement ASC, user_id ASC`,
		matchID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MatchParticipant
	for rows.Next() {
		var p MatchParticipant
		var w int
		if err := rows.Scan(&p.MatchID, &p.UserID, &p.ClubID, &p.Kills, &p.DamageDealt, &p.SurvivalSec, &p.Placement, &w); err != nil {
			return nil, err
		}
		p.IsWinner = w != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetUserAchievement(ctx context.Context, userID int64, achID int) (*UserAchievementRecord, error) {
	var r UserAchievementRecord
	var completed sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT user_id, ach_id, stage, progress_num, progress_json, completed_at, updated_at
		FROM user_achievements
		WHERE user_id = ? AND ach_id = ?`,
		userID, achID,
	).Scan(&r.UserID, &r.AchID, &r.Stage, &r.ProgressNum, &r.ProgressJSON, &completed, &r.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if completed.Valid {
		t := completed.Time
		r.CompletedAt = &t
	}
	return &r, nil
}

func (s *SQLiteStore) GrantUserTitleWithResult(ctx context.Context, userID int64, titleID int, source string) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO user_titles (user_id, title_id, source) VALUES (?, ?, ?)`,
		userID, titleID, source,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *SQLiteStore) AddUserCredits(ctx context.Context, userID int64, deltaCredits, deltaCredits2 int) (int, int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var c1, c2 int
	if err := tx.QueryRowContext(ctx, `SELECT credits, credits2 FROM users WHERE id = ?`, userID).Scan(&c1, &c2); err != nil {
		return 0, 0, err
	}
	next1 := c1 + deltaCredits
	if next1 < 0 {
		next1 = 0
	}
	next2 := c2 + deltaCredits2
	if next2 < 0 {
		next2 = 0
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET credits = ?, credits2 = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		next1, next2, userID,
	); err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return next1, next2, nil
}

func (s *SQLiteStore) ExchangeUserCredits(ctx context.Context, userID int64, direction string, amount int) (int, int, int, int, error) {
	if amount <= 0 {
		return 0, 0, 0, 0, fmt.Errorf("%w: 兑换数量必须大于 0", ErrExchangeValidation)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var c1, c2 int
	if err := tx.QueryRowContext(ctx, `SELECT credits, credits2 FROM users WHERE id = ?`, userID).Scan(&c1, &c2); err != nil {
		return 0, 0, 0, 0, err
	}

	var d1, d2 int
	var note string
	switch direction {
	case "credits_to_qiegao":
		if amount%100 != 0 {
			return 0, 0, 0, 0, fmt.Errorf("%w: 积分兑换切糕必须为 100 的整数倍", ErrExchangeValidation)
		}
		maxAllowed := c1 / 5
		if amount > c1 || amount > maxAllowed {
			return 0, 0, 0, 0, fmt.Errorf("%w: 单次最多可兑换当前积分的 20%%（%d 积分）", ErrExchangeValidation, maxAllowed)
		}
		d1 = -amount
		d2 = amount / 100
		note = fmt.Sprintf("兑换：%d 积分 -> %d 切糕", amount, d2)
	case "qiegao_to_credits":
		if amount > c2 {
			return 0, 0, 0, 0, fmt.Errorf("%w: 切糕余额不足", ErrExchangeValidation)
		}
		d1 = amount * 75
		d2 = -amount
		note = fmt.Sprintf("兑换：%d 切糕 -> %d 积分", amount, d1)
	default:
		return 0, 0, 0, 0, fmt.Errorf("%w: 不支持的兑换方向 %q", ErrExchangeValidation, direction)
	}

	next1 := c1 + d1
	next2 := c2 + d2
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET credits = ?, credits2 = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		next1, next2, userID,
	); err != nil {
		return 0, 0, 0, 0, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO user_reward_logs (user_id, kind, delta_credits, delta_credits2, title_id, ach_id, ach_stage, note)
		 VALUES (?, ?, ?, ?, 0, 0, 0, ?)`,
		userID, "exchange", d1, d2, note,
	); err != nil {
		return 0, 0, 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, 0, 0, err
	}
	return next1, next2, d1, d2, nil
}

func (s *SQLiteStore) AddUserRewardLog(ctx context.Context, log UserRewardLog) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO user_reward_logs (user_id, kind, delta_credits, delta_credits2, title_id, ach_id, ach_stage, note)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		log.UserID, log.Kind, log.DeltaCredits, log.DeltaCredits2, log.TitleID, log.AchID, log.AchStage, log.Note,
	)
	return err
}

func (s *SQLiteStore) ListUserRewardLogs(ctx context.Context, userID int64, limit int) ([]UserRewardLog, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, kind, delta_credits, delta_credits2, title_id, ach_id, ach_stage, note, created_at
		FROM user_reward_logs
		WHERE user_id = ?
		ORDER BY id DESC
		LIMIT ?`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []UserRewardLog
	for rows.Next() {
		var r UserRewardLog
		if err := rows.Scan(&r.ID, &r.UserID, &r.Kind, &r.DeltaCredits, &r.DeltaCredits2, &r.TitleID, &r.AchID, &r.AchStage, &r.Note, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
