package lobby_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func setupEvalTestServer(t *testing.T) (*lobby.Server, store.Repository, *engine.RoomManager, *store.User) {
	t.Helper()
	ctx := context.Background()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "eval.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	t.Cleanup(srv.Close)

	user, err := repo.CreateUser(ctx, "eval_tester", "hash", "EvalTester")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	return srv, repo, rooms, user
}

func assertAchProgress(t *testing.T, repo store.Repository, userID int64, achID, wantStage, wantProg int) {
	t.Helper()
	rec, err := repo.GetUserAchievement(context.Background(), userID, achID)
	if err != nil {
		t.Fatalf("GetUserAchievement(%d): %v", achID, err)
	}
	if rec == nil {
		t.Fatalf("expected achievement #%d record to exist", achID)
	}
	if rec.Stage != wantStage || rec.ProgressNum != wantProg {
		t.Fatalf("achievement #%d got stage=%d prog=%d, want stage=%d prog=%d", achID, rec.Stage, rec.ProgressNum, wantStage, wantProg)
	}
}

func TestAchievementEvaluatorNPCAndHuntAndPoem67Rules(t *testing.T) {
	srv, repo, _, user := setupEvalTestServer(t)
	ctx := context.Background()

	// Demo mode events must be ignored
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type:     engine.GameEventNPCKill,
		RoomMode: "demo",
		UserID:   user.ID,
	})
	if rec, _ := repo.GetUserAchievement(ctx, user.ID, 3); rec != nil {
		t.Fatalf("demo mode should not grant achievement progress")
	}

	// Quick mode NPC/boss/Valhalla/seed-fire kills
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventNPCKill, RoomMode: "quick", UserID: user.ID,
		TargetName: "✦希望的焰火", TargetNpcType: 92, TargetTier: "minion",
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventNPCKill, RoomMode: "quick", UserID: user.ID,
		TargetName: "✦繁花的烈火", TargetNpcType: 89, TargetTier: "artisan",
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventNPCKill, RoomMode: "quick", UserID: user.ID,
		TargetName: "冴月麟MK-II", TargetNpcType: 22, TargetTier: "boss",
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventNPCKill, RoomMode: "quick", UserID: user.ID,
		TargetName: "星莲船四面BOSS", TargetNpcType: 22, TargetTier: "boss",
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventNPCKill, RoomMode: "quick", UserID: user.ID,
		TargetName: "红暮", TargetNpcType: 1, TargetTier: "boss",
	})

	assertAchProgress(t, repo, user.ID, 3, 0, 5)
	assertAchProgress(t, repo, user.ID, 56, 1, 1) // 种火
	assertAchProgress(t, repo, user.ID, 57, 1, 1) // 残像回声
	assertAchProgress(t, repo, user.ID, 27, 1, 2) // 英灵殿 (type 22)
	assertAchProgress(t, repo, user.ID, 22, 1, 1) // 天神冴月麟
	assertAchProgress(t, repo, user.ID, 23, 1, 1) // 天神四面
	assertAchProgress(t, repo, user.ID, 4, 1, 1)  // 推倒红暮

	// Hunt variants + #67 破灭之诗 (early join -> stage 1 only; late join -> stage 2)
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventPlayerKill, RoomMode: "quick", UserID: user.ID,
		TargetUserID: 999, TargetHasPlayerKill: true, TargetUsedMobilePC: true,
		TargetChangedWeather: true, TargetUsedPoemOfRuin: true,
		KillerJoinSimSec: 10, TargetJoinSimSec: 20, InDuelPhase: true, KillCause: "poison",
	})
	assertAchProgress(t, repo, user.ID, 67, 1, 0)

	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventPlayerKill, RoomMode: "quick", UserID: user.ID,
		TargetUserID: 998, TargetUsedPoemOfRuin: true,
		KillerJoinSimSec: 50, TargetJoinSimSec: 20, KillCause: "trap",
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventPlayerKill, RoomMode: "standard", UserID: user.ID,
		TargetUserID: 997, KillCause: "deathnote",
	})
	assertAchProgress(t, repo, user.ID, 2, 0, 3)
	assertAchProgress(t, repo, user.ID, 60, 1, 1)
	assertAchProgress(t, repo, user.ID, 61, 1, 1)
	assertAchProgress(t, repo, user.ID, 62, 1, 1)
	assertAchProgress(t, repo, user.ID, 63, 1, 1)
	assertAchProgress(t, repo, user.ID, 64, 1, 1)
	assertAchProgress(t, repo, user.ID, 65, 1, 1)
	assertAchProgress(t, repo, user.ID, 66, 1, 1)
	assertAchProgress(t, repo, user.ID, 67, 2, 1)
}

func TestAchievementEvaluatorCraftKeyFlagsAndRoomSettlementCredits(t *testing.T) {
	srv, repo, rooms, user := setupEvalTestServer(t)
	ctx := context.Background()

	// Seed active daily pool containing 608, 609, 610
	dailyRaw, _ := json.Marshal(map[string]any{
		"refreshedAt": time.Now().Unix(),
		"achIds":      []int{608, 609, 610},
	})
	if err := repo.UpdateUserDailyJSON(ctx, user.ID, string(dailyRaw)); err != nil {
		t.Fatalf("UpdateUserDailyJSON: %v", err)
	}

	// #49 stage order guard: 1 craft -> must stay stage 1
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventCraftItem, RoomMode: "quick", UserID: user.ID,
		ItemName: "【春雨夏海，秋叶冬雪】", ElapsedFromStart: 120,
	})
	assertAchProgress(t, repo, user.ID, 49, 1, 1)

	// KEY teargas within 300s triggers #0, #1 speedrun, AND active daily #609 -> cascades into #600
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventCraftItem, RoomMode: "quick", UserID: user.ID,
		ItemName: "【KEY系催泪弹】", ElapsedFromStart: 200,
	})
	assertAchProgress(t, repo, user.ID, 0, 1, 1)
	assertAchProgress(t, repo, user.ID, 1, 1, 1)
	assertAchProgress(t, repo, user.ID, 609, 1, 1)
	assertAchProgress(t, repo, user.ID, 600, 1, 1)

	// Daily 608 & 610 cascade into 600 (total 3)
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventMobilePCHack, RoomMode: "quick", UserID: user.ID})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventSing, RoomMode: "quick", UserID: user.ID})
	assertAchProgress(t, repo, user.ID, 608, 1, 1)
	assertAchProgress(t, repo, user.ID, 610, 1, 1)
	assertAchProgress(t, repo, user.ID, 600, 1, 3)

	// Food, poison >= 30, and weapon/armor enhancements (#53/#54/#55)
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventConsumeFood, RoomMode: "quick", UserID: user.ID, Effect: 150, IsPoisoned: false})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventConsumeFood, RoomMode: "quick", UserID: user.ID, Effect: 20, IsPoisoned: true})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventConsumeFood, RoomMode: "quick", UserID: user.ID, Effect: 45, IsPoisoned: true})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventEnhanceItem, RoomMode: "quick", UserID: user.ID, EnhanceKind: "nail", DeltaEffect: 777})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventEnhanceItem, RoomMode: "quick", UserID: user.ID, EnhanceKind: "whetstone", DeltaEffect: 777})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{Type: engine.GameEventEnhanceItem, RoomMode: "quick", UserID: user.ID, EnhanceKind: "needle", DeltaEffect: 1777})
	assertAchProgress(t, repo, user.ID, 29, 0, 150)
	assertAchProgress(t, repo, user.ID, 30, 0, 1)
	assertAchProgress(t, repo, user.ID, 53, 2, 777)
	assertAchProgress(t, repo, user.ID, 54, 2, 777)
	assertAchProgress(t, repo, user.ID, 55, 3, 1777)

	// Duplicate title fallback conversion (+50 qiegao)
	_, err := srv.GrantTitleWithLegacyFallback(ctx, user.ID, 1, "test")
	if err != nil {
		t.Fatalf("GrantTitleWithLegacyFallback initial: %v", err)
	}
	beforeUser, _ := repo.GetUserByID(ctx, user.ID)
	dupRes, err := srv.GrantTitleWithLegacyFallback(ctx, user.ID, 1, "test_dup")
	if err != nil {
		t.Fatalf("GrantTitleWithLegacyFallback dup: %v", err)
	}
	afterUser, _ := repo.GetUserByID(ctx, user.ID)
	if !dupRes.DuplicateConverted || dupRes.ConvertedQiegao != 50 || afterUser.Credits2-beforeUser.Credits2 != 50 {
		t.Fatalf("expected duplicate title -> +50 qiegao, got %+v delta=%d", dupRes, afterUser.Credits2-beforeUser.Credits2)
	}

	// #100 (Enforcers key flag "v"), #101 (Red&Blue key flag "Z"), #102 (DF key flag "x")
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventMatchEnd, RoomMode: "quick", EndingType: "end3_key_unlock",
		ItemFlags: []string{"v"}, ElapsedFromStart: 600,
		Participants: []engine.MatchEndParticipant{{
			UserID: user.ID, Name: "EvalTester", TeamID: "", Alive: true, IsWinner: true,
			UsedCraft: false, UsedTeam: false, KilledMinionOrSeed: false,
		}},
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventMatchEnd, RoomMode: "quick", EndingType: "end3_key_unlock",
		ItemFlags: []string{"Z", "v"}, ElapsedFromStart: 1800,
		Participants: []engine.MatchEndParticipant{{
			UserID: user.ID, Name: "EvalTester", TeamID: "T1", Alive: true, IsWinner: true,
		}},
	})
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type: engine.GameEventMatchEnd, RoomMode: "quick", EndingType: "end3_key_unlock",
		ItemFlags: []string{"x"}, ElapsedFromStart: 1800,
		Participants: []engine.MatchEndParticipant{{
			UserID: user.ID, Name: "EvalTester", TeamID: "T1", Alive: true, IsWinner: true,
		}},
	})
	assertAchProgress(t, repo, user.ID, 18, 1, 3)
	assertAchProgress(t, repo, user.ID, 100, 1, 1)
	assertAchProgress(t, repo, user.ID, 101, 1, 1)
	assertAchProgress(t, repo, user.ID, 102, 1, 1)
	assertAchProgress(t, repo, user.ID, 34, 1, 1)
	assertAchProgress(t, repo, user.ID, 202, 1, 1)
	assertAchProgress(t, repo, user.ID, 206, 1, 1)
	assertAchProgress(t, repo, user.ID, 207, 1, 1)

	// Verify real room settlement awards legacy end3 +500 credits to both shared teammates
	rm := rooms.DefaultRoom()
	u2, err := repo.CreateUser(ctx, "eval_teammate", "hash", "Teammate")
	if err != nil {
		t.Fatalf("CreateUser u2: %v", err)
	}
	u1Before, _ := repo.GetUserByID(ctx, user.ID)
	u2Before, _ := repo.GetUserByID(ctx, u2.ID)
	sub1, _ := rm.JoinOrResume("", user.ID, "EvalTester", "f_0.gif", 0)
	sub2, _ := rm.JoinOrResume("", u2.ID, "Teammate", "m_0.gif", 0)
	rm.Sim.CreateTeam(sub1.ActorID, "WinTeam", "pass")
	rm.Sim.JoinTeam(sub2.ActorID, "WinTeam", "pass")

	var keyTID string
	if list := srv.GameData.TemplatesByName["游戏解除钥匙"]; len(list) > 0 {
		keyTID = list[0].TemplateID
	}
	if keyTID == "" {
		t.Fatalf("expected 游戏解除钥匙 in catalog")
	}
	if _, _, err := rm.Sim.AdminGrantItem(sub1.ActorID, keyTID, nil, nil, nil); err != nil {
		t.Fatalf("AdminGrantItem key: %v", err)
	}
	snap, _, okSnap := rm.Sim.BuildSnapshotFor(1, sub1.ActorID)
	if !okSnap {
		t.Fatalf("BuildSnapshotFor failed")
	}
	keySlot := 0
	for _, bagIt := range snap.Inventory {
		if bagIt.Name == "游戏解除钥匙" {
			keySlot = bagIt.Slot
			break
		}
	}
	if keySlot == 0 {
		t.Fatalf("expected 游戏解除钥匙 in player inventory")
	}
	rm.Sim.UseBagSlot(sub1.ActorID, keySlot)
	rm.CheckAndSettle()

	var u1After, u2After *store.User
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		u1After, _ = repo.GetUserByID(ctx, user.ID)
		u2After, _ = repo.GetUserByID(ctx, u2.ID)
		mRecs, err := repo.ListUserRecentMatches(ctx, u2.ID, 5)
		if u1After != nil && u2After != nil &&
			u1After.Credits-u1Before.Credits == 500 &&
			u2After.Credits-u2Before.Credits == 500 &&
			err == nil && len(mRecs) > 0 && mRecs[0].IsWinner {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if u1After.Credits-u1Before.Credits != 500 || u2After.Credits-u2Before.Credits != 500 {
		t.Fatalf("expected +500 ending credits for both teammates, got u1=%d u2=%d (match=%+v)",
			u1After.Credits-u1Before.Credits, u2After.Credits-u2Before.Credits, rm.Sim.MatchSnapshot())
	}
	mRecs, err := repo.ListUserRecentMatches(ctx, u2.ID, 5)
	if err != nil || len(mRecs) == 0 || !mRecs[0].IsWinner || mRecs[0].EndingType != "end3_key_unlock" {
		t.Fatalf("expected u2 match participant recorded as team-shared winner, got %+v err=%v", mRecs, err)
	}

	// Verify solo escape event awards +20 credits & advances Achievement #34 (Escape)
	u3, err := repo.CreateUser(ctx, "solo_escaper", "hash", "Escaper")
	if err != nil {
		t.Fatalf("CreateUser u3: %v", err)
	}
	srv.Eval.ProcessEvent(ctx, engine.GameEvent{
		Type:     engine.GameEventSoloEscape,
		RoomMode: "standard",
		UserID:   u3.ID,
		Name:     "Escaper",
		ItemName: "【E.S.C.A.P.E】",
	})
	u3After, _ := repo.GetUserByID(ctx, u3.ID)
	if u3After.Credits != 20 {
		t.Fatalf("expected +20 credits for solo escape, got %d", u3After.Credits)
	}
	assertAchProgress(t, repo, u3.ID, 34, 1, 1)
}
