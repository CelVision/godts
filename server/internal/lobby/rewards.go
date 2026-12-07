package lobby

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"dts2d/internal/store"
)

type TitleGrantResult struct {
	TitleID            int    `json:"titleId"`
	TitleName          string `json:"titleName"`
	NewlyGranted       bool   `json:"newlyGranted"`
	DuplicateConverted bool   `json:"duplicateConverted"`
	ConvertedQiegao    int    `json:"convertedQiegao,omitempty"`
}

type AchievementSettleResult struct {
	AchID              int                `json:"achId"`
	PrevStage          int                `json:"prevStage"`
	NewStage           int                `json:"newStage"`
	ProgressNum        int                `json:"progressNum"`
	CompletedNow       bool               `json:"completedNow"`
	GrantedCredits     int                `json:"grantedCredits"`
	GrantedCredits2    int                `json:"grantedCredits2"`
	GrantedTitles      []TitleGrantResult `json:"grantedTitles,omitempty"`
	DailyCascadeResult *AchievementSettleResult `json:"dailyCascadeResult,omitempty"`
}

func (s *Server) GrantTitleWithLegacyFallback(ctx context.Context, userID int64, titleID int, source string) (*TitleGrantResult, error) {
	if s.Store == nil {
		return nil, errors.New("store unavailable")
	}
	gd := s.currentGameData()
	tSpec := gd.TitlesByID[titleID]
	if tSpec == nil {
		return nil, fmt.Errorf("未知头衔 ID: %d", titleID)
	}
	if strings.TrimSpace(source) == "" {
		source = "manual"
	}

	newly, err := s.Store.GrantUserTitleWithResult(ctx, userID, titleID, source)
	if err != nil {
		return nil, err
	}

	res := &TitleGrantResult{
		TitleID:      titleID,
		TitleName:    tSpec.Name,
		NewlyGranted: newly,
	}

	if newly {
		_ = s.Store.AddUserRewardLog(ctx, store.UserRewardLog{
			UserID:  userID,
			Kind:    "title_grant",
			TitleID: titleID,
			Note:    fmt.Sprintf("获得了头衔「%s」", tSpec.Name),
		})
		return res, nil
	}

	if titleID != 0 {
		qiegao := gd.Titles.Title2Qiegao
		if qiegao <= 0 {
			qiegao = 50
		}
		if _, _, err := s.Store.AddUserCredits(ctx, userID, 0, qiegao); err != nil {
			return nil, err
		}
		res.DuplicateConverted = true
		res.ConvertedQiegao = qiegao
		_ = s.Store.AddUserRewardLog(ctx, store.UserRewardLog{
			UserID:        userID,
			Kind:          "title_dup_qiegao",
			DeltaCredits2: qiegao,
			TitleID:       titleID,
			Note:          fmt.Sprintf("已有头衔「%s」，转化为 %d 切糕", tSpec.Name, qiegao),
		})
	}
	return res, nil
}

func (s *Server) SettleAchievementProgress(ctx context.Context, userID int64, achID int, newProgress int, targetStage int) (*AchievementSettleResult, error) {
	if s.Store == nil {
		return nil, errors.New("store unavailable")
	}
	gd := s.currentGameData()
	spec := gd.AchievementsByID[achID]
	if spec == nil {
		return nil, fmt.Errorf("未知成就 ID: %d", achID)
	}
	maxStage := spec.MaxStage
	if maxStage <= 0 {
		maxStage = len(spec.Stages)
	}
	if newProgress < 0 {
		newProgress = 0
	} else if newProgress > 99999999 {
		newProgress = 99999999
	}
	if targetStage < 0 {
		targetStage = 0
	} else if targetStage > maxStage {
		targetStage = maxStage
	}

	prev, err := s.Store.GetUserAchievement(ctx, userID, achID)
	if err != nil {
		return nil, err
	}
	prevStage := 0
	if prev != nil {
		prevStage = prev.Stage
		if newProgress < prev.ProgressNum && spec.ID != 1 && spec.ID != 200 && spec.ID != 201 {
			newProgress = prev.ProgressNum
		}
	}
	finalStage := prevStage
	if targetStage > finalStage {
		finalStage = targetStage
	}

	res := &AchievementSettleResult{
		AchID:        achID,
		PrevStage:    prevStage,
		NewStage:     finalStage,
		ProgressNum:  newProgress,
		CompletedNow: prevStage < maxStage && finalStage >= maxStage,
	}

	var completedAt *time.Time
	if prev != nil && prev.CompletedAt != nil {
		completedAt = prev.CompletedAt
	} else if finalStage >= maxStage && maxStage > 0 {
		now := time.Now().UTC()
		completedAt = &now
	}

	var accCredits, accCredits2 int
	for st := prevStage + 1; st <= finalStage; st++ {
		var stageSpec *struct {
			credits   int
			credits2  int
			titleID   int
			titleName string
		}
		for i := range spec.Stages {
			if spec.Stages[i].Stage == st {
				stageSpec = &struct {
					credits   int
					credits2  int
					titleID   int
					titleName string
				}{
					credits:   spec.Stages[i].RewardCredits,
					credits2:  spec.Stages[i].RewardCredits2,
					titleID:   spec.Stages[i].RewardTitleID,
					titleName: spec.Stages[i].RewardTitleName,
				}
				break
			}
		}
		if stageSpec == nil {
			continue
		}
		accCredits += stageSpec.credits
		accCredits2 += stageSpec.credits2

		tid := stageSpec.titleID
		if tid <= 0 && strings.TrimSpace(stageSpec.titleName) != "" {
			if t := gd.TitlesByName[strings.TrimSpace(stageSpec.titleName)]; t != nil {
				tid = t.ID
			}
		}
		if tid > 0 {
			tr, err := s.GrantTitleWithLegacyFallback(ctx, userID, tid, fmt.Sprintf("ach:%d:%d", achID, st))
			if err != nil {
				return nil, err
			}
			res.GrantedTitles = append(res.GrantedTitles, *tr)
		}
	}

	if err := s.Store.UpsertUserAchievement(ctx, store.UserAchievementRecord{
		UserID:      userID,
		AchID:       achID,
		Stage:       finalStage,
		ProgressNum: newProgress,
		CompletedAt: completedAt,
	}); err != nil {
		return nil, err
	}

	if accCredits != 0 || accCredits2 != 0 {
		if _, _, err := s.Store.AddUserCredits(ctx, userID, accCredits, accCredits2); err != nil {
			return nil, err
		}
		res.GrantedCredits = accCredits
		res.GrantedCredits2 = accCredits2
		_ = s.Store.AddUserRewardLog(ctx, store.UserRewardLog{
			UserID:        userID,
			Kind:          "achievement",
			DeltaCredits:  accCredits,
			DeltaCredits2: accCredits2,
			AchID:         achID,
			AchStage:      finalStage,
			Note:          fmt.Sprintf("完成成就「%s」阶段 %d/%d", spec.Name, finalStage, maxStage),
		})
	} else if finalStage > prevStage {
		_ = s.Store.AddUserRewardLog(ctx, store.UserRewardLog{
			UserID:   userID,
			Kind:     "achievement",
			AchID:    achID,
			AchStage: finalStage,
			Note:     fmt.Sprintf("达成成就「%s」阶段 %d/%d", spec.Name, finalStage, maxStage),
		})
	}

	// Legacy daily challenge completion cascades +1 into achievement 600 (日常任务累计).
	if (spec.Daily || spec.Category == "daily") && prevStage == 0 && finalStage >= 1 && achID != 600 {
		if a600Spec := gd.AchievementsByID[600]; a600Spec != nil {
			prev600, err := s.Store.GetUserAchievement(ctx, userID, 600)
			if err == nil {
				curProg := 0
				curStage := 0
				if prev600 != nil {
					curProg = prev600.ProgressNum
					curStage = prev600.Stage
				}
				nextProg := curProg + 1
				nextStage := curStage
				for _, st := range a600Spec.Stages {
					if st.Target > 0 && nextProg >= st.Target && st.Stage > nextStage {
						nextStage = st.Stage
					}
				}
				if cascadeRes, err := s.SettleAchievementProgress(ctx, userID, 600, nextProg, nextStage); err == nil {
					res.DailyCascadeResult = cascadeRes
				}
			}
		}
	}

	return res, nil
}

func (s *Server) handleExchangeCredits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "auth unavailable"})
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "未登录或令牌已失效"})
		return
	}

	var req struct {
		Direction string `json:"direction"`
		Amount    int    `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}

	next1, next2, d1, d2, err := s.Store.ExchangeUserCredits(r.Context(), user.ID, req.Direction, req.Amount)
	if err != nil {
		if errors.Is(err, store.ErrExchangeValidation) {
			msg := strings.TrimPrefix(err.Error(), store.ErrExchangeValidation.Error()+": ")
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": msg})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "货币兑换失败"})
		return
	}

	updated, _ := s.Store.GetUserByID(r.Context(), user.ID)
	logs, _ := s.Store.ListUserRewardLogs(r.Context(), user.ID, 20)
	msg := fmt.Sprintf("兑换成功：积分 %+d，切糕 %+d", d1, d2)
	writeJSON(w, http.StatusOK, map[string]any{
		"user":          updated,
		"credits":       next1,
		"credits2":      next2,
		"deltaCredits":  d1,
		"deltaCredits2": d2,
		"message":       msg,
		"rewardLogs":    logs,
	})
}

func (s *Server) handleSettleRewards(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "auth unavailable"})
		return
	}
	actor, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "未登录或令牌已失效"})
		return
	}
	if actor.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "仅管理员可手动结算成就或头衔奖励"})
		return
	}

	var req struct {
		Username string `json:"username"`
		AchID    *int   `json:"achId"`
		Progress int    `json:"progress"`
		Stage    int    `json:"stage"`
		TitleID  *int   `json:"titleId"`
		Source   string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}

	target := actor
	if uname := strings.TrimSpace(req.Username); uname != "" && uname != actor.Username {
		u, err := s.Store.GetUserByUsername(r.Context(), uname)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "找不到目标玩家"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "查询目标玩家失败"})
			return
		}
		target = u
	}

	var titleRes *TitleGrantResult
	var achRes *AchievementSettleResult
	if req.TitleID != nil {
		src := strings.TrimSpace(req.Source)
		if src == "" {
			src = "admin:" + actor.Username
		}
		tr, err := s.GrantTitleWithLegacyFallback(r.Context(), target.ID, *req.TitleID, src)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		titleRes = tr
	}
	if req.AchID != nil {
		ar, err := s.SettleAchievementProgress(r.Context(), target.ID, *req.AchID, req.Progress, req.Stage)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		achRes = ar
	}
	if titleRes == nil && achRes == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请提供 titleId 或 achId"})
		return
	}

	updated, _ := s.Store.GetUserByID(r.Context(), target.ID)
	titles, _ := s.Store.ListUserTitles(r.Context(), target.ID)
	logs, _ := s.Store.ListUserRewardLogs(r.Context(), target.ID, 20)
	writeJSON(w, http.StatusOK, map[string]any{
		"user":           updated,
		"unlockedTitles": titles,
		"rewardLogs":     logs,
		"titleResult":    titleRes,
		"achResult":      achRes,
	})
}
