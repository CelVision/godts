package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"dts2d/internal/store"
)

func TestLeaderboardAndCareerSummaryQueries(t *testing.T) {
	ctx := context.Background()
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "rank_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	u1, _ := repo.CreateUser(ctx, "alice", "h", "爱丽丝")
	u2, _ := repo.CreateUser(ctx, "bob", "h", "鲍勃")
	u3, _ := repo.CreateUser(ctx, "charlie", "h", "查理")

	_, _, _ = repo.AddUserCredits(ctx, u1.ID, 500, 20)
	_, _, _ = repo.AddUserCredits(ctx, u2.ID, 1200, 5)
	_, _, _ = repo.AddUserCredits(ctx, u3.ID, 200, 99)

	// Record matches: alice has 3 matches (2 wins -> 66.7%), bob has 3 matches (1 win -> 33.3%, high damage), charlie has 1 match (1 win -> 100%, excluded from winrate minGames=3)
	for i := 0; i < 3; i++ {
		m, _ := repo.CreateMatch(ctx, "big-room", "standard")
		_ = repo.AddMatchParticipant(ctx, store.MatchParticipant{
			MatchID: m.ID, UserID: u1.ID, ClubID: 1, Kills: 2, DamageDealt: 300, SurvivalSec: 100, Placement: 1, IsWinner: i < 2,
		})
		_ = repo.AddMatchParticipant(ctx, store.MatchParticipant{
			MatchID: m.ID, UserID: u2.ID, ClubID: 2, Kills: 5, DamageDealt: 1800, SurvivalSec: 90, Placement: 2, IsWinner: i == 0,
		})
		if i == 0 {
			_ = repo.AddMatchParticipant(ctx, store.MatchParticipant{
				MatchID: m.ID, UserID: u3.ID, ClubID: 3, Kills: 1, DamageDealt: 120, SurvivalSec: 80, Placement: 1, IsWinner: true,
			})
		}
		_ = repo.FinishMatch(ctx, m.ID, "last_survivor", &u1.ID, `{}`)
	}

	briefs, err := repo.GetUsersCareerSummaryByIDs(ctx, []int64{u1.ID, u3.ID, u1.ID, -5})
	if err != nil {
		t.Fatalf("GetUsersCareerSummaryByIDs failed: %v", err)
	}
	if len(briefs) != 2 || briefs[u1.ID].ValidGames != 3 || briefs[u1.ID].WinGames != 2 || briefs[u1.ID].WinRatePct != 66.7 {
		t.Fatalf("unexpected career briefs: %+v", briefs)
	}

	// Credits tab: bob (#1) -> alice (#2) -> charlie (#3)
	entries, total, err := repo.ListLeaderboard(ctx, "credits", "", 3, 50, 0)
	if err != nil || total != 3 || entries[0].Username != "bob" || entries[1].Username != "alice" || entries[2].Username != "charlie" {
		t.Fatalf("unexpected credits ranking: err=%v total=%d entries=%+v", err, total, entries)
	}

	// Query preserving global rank: search "charlie" on credits tab should have Rank == 3
	filtered, totalF, err := repo.ListLeaderboard(ctx, "credits", "CHAR", 3, 50, 0)
	if err != nil || totalF != 1 || len(filtered) != 1 || filtered[0].Rank != 3 || filtered[0].Username != "charlie" {
		t.Fatalf("expected global rank #3 preserved for charlie search, got err=%v total=%d entries=%+v", err, totalF, filtered)
	}

	// Credits2 tab: charlie (#1)
	c2, _, err := repo.ListLeaderboard(ctx, "credits2", "", 3, 50, 0)
	if err != nil || c2[0].Username != "charlie" {
		t.Fatalf("unexpected credits2 ranking: err=%v entries=%+v", err, c2)
	}

	// Winrate tab with minGames=3 excludes charlie (only 1 game)
	wr, totalWr, err := repo.ListLeaderboard(ctx, "winrate", "", 3, 50, 0)
	if err != nil || totalWr != 2 || wr[0].Username != "alice" || wr[1].Username != "bob" {
		t.Fatalf("unexpected winrate ranking: err=%v total=%d entries=%+v", err, totalWr, wr)
	}

	// Kills & Damage tabs: bob (#1)
	kl, _, _ := repo.ListLeaderboard(ctx, "kills", "", 3, 50, 0)
	dm, _, _ := repo.ListLeaderboard(ctx, "damage", "", 3, 50, 0)
	if kl[0].Username != "bob" || kl[0].TotalKills != 15 || dm[0].Username != "bob" || dm[0].MaxDamage != 1800 {
		t.Fatalf("unexpected kills/damage ranking: kl=%+v dm=%+v", kl, dm)
	}
}

func TestMessagesLifecycleClaimSoftDeleteAndQiegaoRecover(t *testing.T) {
	ctx := context.Background()
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "mail_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	u, _ := repo.CreateUser(ctx, "mailuser", "h", "收信人")
	m1, err := repo.CreateMessage(ctx, store.MessageRecord{
		SenderUID:  0,
		SenderName: "系统",
		ReceiverID: u.ID,
		Title:      "测试奖励信",
		Content:    "内含切糕与头衔",
		Enclosure:  `{"qiegao":120,"titleIds":[5]}`,
	})
	if err != nil {
		t.Fatalf("CreateMessage 1 failed: %v", err)
	}
	m2, err := repo.CreateMessage(ctx, store.MessageRecord{
		SenderUID:  0,
		SenderName: "系统",
		ReceiverID: u.ID,
		Title:      "纯通知信",
		Content:    "无附件",
	})
	if err != nil {
		t.Fatalf("CreateMessage 2 failed: %v", err)
	}

	unread, err := repo.CountUnreadMessages(ctx, u.ID)
	if err != nil || unread != 2 {
		t.Fatalf("expected unread=2, got %d (err=%v)", unread, err)
	}

	if _, err := repo.MarkMessagesRead(ctx, u.ID, []int64{m2.ID}, false); err != nil {
		t.Fatalf("MarkMessagesRead failed: %v", err)
	}
	unread, _ = repo.CountUnreadMessages(ctx, u.ID)
	if unread != 1 {
		t.Fatalf("expected unread=1 after marking m2 read, got %d", unread)
	}

	// Claim m1 atomically once; second attempt must report claimed=false
	claimedRec, claimed, err := repo.ClaimInboxMessageAtomic(ctx, u.ID, m1.ID)
	if err != nil || !claimed || claimedRec == nil || !claimedRec.IsClaimed || !claimedRec.IsRead {
		t.Fatalf("expected atomic claim true, got claimed=%v rec=%+v err=%v", claimed, claimedRec, err)
	}
	_, claimedAgain, err := repo.ClaimInboxMessageAtomic(ctx, u.ID, m1.ID)
	if err != nil || claimedAgain {
		t.Fatalf("expected second atomic claim to be idempotent false, got claimed=%v err=%v", claimedAgain, err)
	}

	// Soft delete m1 -> moves to del_messages
	moved, err := repo.SoftDeleteMessages(ctx, u.ID, []int64{m1.ID})
	if err != nil || moved != 1 {
		t.Fatalf("expected moved=1, got %d (err=%v)", moved, err)
	}
	inbox, inboxTot, _ := repo.ListMessages(ctx, u.ID, "inbox", 20, 0)
	trash, trashTot, _ := repo.ListMessages(ctx, u.ID, "trash", 20, 0)
	if inboxTot != 1 || len(inbox) != 1 || trashTot != 1 || len(trash) != 1 {
		t.Fatalf("expected inbox=1 trash=1, got inbox=%d trash=%d", inboxTot, trashTot)
	}

	// Attempt recover with 0 qiegao -> ErrInsufficientQiegao
	_, _, _, err = repo.RecoverDeletedMessages(ctx, u.ID, []int64{trash[0].ID}, 100)
	if !errors.Is(err, store.ErrInsufficientQiegao) {
		t.Fatalf("expected ErrInsufficientQiegao, got %v", err)
	}

	// Grant 150 qiegao -> recover succeeds, costs 100, leaves 50, moves back to inbox
	_, _, _ = repo.AddUserCredits(ctx, u.ID, 0, 150)
	recCnt, cost, leftC2, err := repo.RecoverDeletedMessages(ctx, u.ID, []int64{trash[0].ID}, 100)
	if err != nil || recCnt != 1 || cost != 100 || leftC2 != 50 {
		t.Fatalf("expected recover 1 for cost 100 leaving 50, got cnt=%d cost=%d left=%d err=%v", recCnt, cost, leftC2, err)
	}
	inboxAfter, inboxAfterTot, _ := repo.ListMessages(ctx, u.ID, "inbox", 20, 0)
	_, trashAfterTot, _ := repo.ListMessages(ctx, u.ID, "trash", 20, 0)
	if inboxAfterTot != 2 || trashAfterTot != 0 || len(inboxAfter) != 2 {
		t.Fatalf("expected inbox=2 trash=0 after recover, got inbox=%d trash=%d", inboxAfterTot, trashAfterTot)
	}

	// Soft delete m2 and hard delete from trash
	_, _ = repo.SoftDeleteMessages(ctx, u.ID, []int64{m2.ID})
	hardDel, err := repo.HardDeleteMessages(ctx, u.ID, nil, true)
	if err != nil || hardDel != 1 {
		t.Fatalf("expected hard deleted=1, got %d (err=%v)", hardDel, err)
	}
}
