package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"dts2d/internal/store"
)

func TestSQLiteWALAndCRUD(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")

	repo, err := store.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	var journalMode string
	if err := repo.DB().QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("expected WAL journal_mode, got %q", journalMode)
	}

	u, err := repo.CreateUser(ctx, "sakuya", "hash123", "十六夜咲夜")
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	cnt, err := repo.CountUsers(ctx)
	if err != nil || cnt != 1 {
		t.Fatalf("CountUsers expected 1, got %d (err=%v)", cnt, err)
	}
	fetched, err := repo.GetUserByUsername(ctx, "sakuya")
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}
	if fetched.ID != u.ID || fetched.DisplayName != "十六夜咲夜" || fetched.Role != "player" || fetched.Avatar != "f_0.gif" {
		t.Fatalf("unexpected user fetched: %+v", fetched)
	}
	adminU, err := repo.CreateUserWithMeta(ctx, "root", "hash456", "红暮", "admin", "f_5.gif")
	if err != nil {
		t.Fatalf("CreateUserWithMeta failed: %v", err)
	}
	byID, err := repo.GetUserByID(ctx, adminU.ID)
	if err != nil || byID.Role != "admin" || byID.Avatar != "f_5.gif" {
		t.Fatalf("GetUserByID failed: %+v (err=%v)", byID, err)
	}
	if err := repo.UpdateUserRole(ctx, u.ID, "admin"); err != nil {
		t.Fatalf("UpdateUserRole failed: %v", err)
	}
	if err := repo.UpdateUserProfile(ctx, u.ID, "咲夜改", "f_3.gif"); err != nil {
		t.Fatalf("UpdateUserProfile failed: %v", err)
	}
	users, err := repo.ListUsers(ctx)
	if err != nil || len(users) != 2 {
		t.Fatalf("ListUsers expected 2, got %d (err=%v)", len(users), err)
	}

	m, err := repo.CreateMatch(ctx, "room-1", "quick")
	if err != nil {
		t.Fatalf("CreateMatch failed: %v", err)
	}
	if err := repo.AddMatchParticipant(ctx, store.MatchParticipant{
		MatchID:     m.ID,
		UserID:      u.ID,
		ClubID:      2,
		Kills:       4,
		DamageDealt: 1850,
		SurvivalSec: 420,
		Placement:   1,
		IsWinner:    true,
	}); err != nil {
		t.Fatalf("AddMatchParticipant failed: %v", err)
	}
	if err := repo.FinishMatch(ctx, m.ID, "last_survivor", &u.ID, `{"kills":4}`); err != nil {
		t.Fatalf("FinishMatch failed: %v", err)
	}
	recent, err := repo.ListRecentMatches(ctx, 10)
	if err != nil || len(recent) != 1 || recent[0].EndingType != "last_survivor" || recent[0].EndedAt == nil {
		t.Fatalf("ListRecentMatches unexpected: %+v (err=%v)", recent, err)
	}

	parts, err := repo.ListMatchParticipants(ctx, m.ID)
	if err != nil {
		t.Fatalf("ListMatchParticipants failed: %v", err)
	}
	if len(parts) != 1 || !parts[0].IsWinner || parts[0].ClubID != 2 {
		t.Fatalf("unexpected participants: %+v", parts)
	}

	// Extended Profile, Career Stats, Titles, Achievements, and Daily JSON
	if err := repo.GrantUserTitle(ctx, u.ID, 5, "ach:4:2"); err != nil {
		t.Fatalf("GrantUserTitle failed: %v", err)
	}
	if err := repo.UpdateUserProfileFull(ctx, u.ID, store.UserProfileUpdate{
		DisplayName:   "十六夜咲夜",
		Avatar:        "f_3.gif",
		Gender:        "f",
		Motto:         "完美女仆",
		KillMsg:       "时停斩杀",
		LastWord:      "失礼了",
		ActiveTitleID: 5,
	}); err != nil {
		t.Fatalf("UpdateUserProfileFull failed: %v", err)
	}
	updatedU, err := repo.GetUserByID(ctx, u.ID)
	if err != nil || updatedU.Motto != "完美女仆" || updatedU.ActiveTitleID != 5 {
		t.Fatalf("expected extended user profile fields, got %+v (err=%v)", updatedU, err)
	}

	stats, err := repo.GetUserCareerStats(ctx, u.ID)
	if err != nil || stats.TotalMatches != 1 || stats.Wins != 1 || stats.TotalKills != 4 || stats.MaxDamage != 1850 || stats.FavoriteClubID != 2 {
		t.Fatalf("unexpected career stats: %+v (err=%v)", stats, err)
	}
	recentU, err := repo.ListUserRecentMatches(ctx, u.ID, 5)
	if err != nil || len(recentU) != 1 || recentU[0].EndingType != "last_survivor" || !recentU[0].IsWinner {
		t.Fatalf("unexpected user recent matches: %+v (err=%v)", recentU, err)
	}

	titles, err := repo.ListUserTitles(ctx, u.ID)
	if err != nil || len(titles) < 2 {
		t.Fatalf("expected default title 0 and granted title 5, got %+v (err=%v)", titles, err)
	}

	if err := repo.UpsertUserAchievement(ctx, store.UserAchievementRecord{
		UserID:      u.ID,
		AchID:       4,
		Stage:       1,
		ProgressNum: 3,
	}); err != nil {
		t.Fatalf("UpsertUserAchievement failed: %v", err)
	}
	achs, err := repo.ListUserAchievements(ctx, u.ID)
	if err != nil || len(achs) != 1 || achs[0].AchID != 4 || achs[0].ProgressNum != 3 {
		t.Fatalf("unexpected user achievements: %+v (err=%v)", achs, err)
	}
	if err := repo.DeleteUserAchievements(ctx, u.ID, []int{4}); err != nil {
		t.Fatalf("DeleteUserAchievements failed: %v", err)
	}
	if err := repo.UpdateUserDailyJSON(ctx, u.ID, `{"refreshedAt":123,"achIds":[601,602,603]}`); err != nil {
		t.Fatalf("UpdateUserDailyJSON failed: %v", err)
	}

	// Test legacy credits <-> 切糕 (credits2) accounting & validation
	c1, c2, err := repo.AddUserCredits(ctx, u.ID, 1000, 1)
	if err != nil || c1 != 1000 || c2 != 1 {
		t.Fatalf("AddUserCredits failed: c1=%d c2=%d err=%v", c1, c2, err)
	}
	if _, _, _, _, err := repo.ExchangeUserCredits(ctx, u.ID, "credits_to_qiegao", 300); !errors.Is(err, store.ErrExchangeValidation) {
		t.Fatalf("expected 30%% credits exchange to fail validation (20%% max), got %v", err)
	}
	if _, _, _, _, err := repo.ExchangeUserCredits(ctx, u.ID, "credits_to_qiegao", 150); !errors.Is(err, store.ErrExchangeValidation) {
		t.Fatalf("expected non-100-multiple exchange to fail validation, got %v", err)
	}
	c1, c2, d1, d2, err := repo.ExchangeUserCredits(ctx, u.ID, "credits_to_qiegao", 200)
	if err != nil || c1 != 800 || c2 != 3 || d1 != -200 || d2 != 2 {
		t.Fatalf("expected 200 credits -> 2 qiegao, got c1=%d c2=%d d1=%d d2=%d err=%v", c1, c2, d1, d2, err)
	}
	c1, c2, d1, d2, err = repo.ExchangeUserCredits(ctx, u.ID, "qiegao_to_credits", 2)
	if err != nil || c1 != 950 || c2 != 1 || d1 != 150 || d2 != -2 {
		t.Fatalf("expected 2 qiegao -> 150 credits, got c1=%d c2=%d d1=%d d2=%d err=%v", c1, c2, d1, d2, err)
	}
	logs, err := repo.ListUserRewardLogs(ctx, u.ID, 10)
	if err != nil || len(logs) != 2 {
		t.Fatalf("expected 2 exchange reward logs, got %d (err=%v)", len(logs), err)
	}
}
