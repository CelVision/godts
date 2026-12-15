package lobby

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

type dailyPersist struct {
	RefreshedAt int64 `json:"refreshedAt"`
	AchIDs      []int `json:"achIds"`
}

type DailyChallengeState struct {
	ActiveIDs     []int `json:"activeIds"`
	RefreshedAt   int64 `json:"refreshedAt"`
	NextRefreshAt int64 `json:"nextRefreshAt"`
	CooldownSec   int64 `json:"cooldownSec"`
	CanRefresh    bool  `json:"canRefresh"`
}

func truncateRunes(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxRunes])
}

func (s *Server) handleConfigTitles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	s.writeStaticConfigJSON(w, r, "titles", gd.Titles)
}

func (s *Server) handleConfigAchievements(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	unlockedHidden := make(map[int]bool)
	hasAuth := false
	if s.Store != nil && s.Auth != nil {
		if u, err := s.Auth.ExtractUser(r); err == nil && u != nil {
			hasAuth = true
			if recs, err := s.Store.ListUserAchievements(r.Context(), u.ID); err == nil {
				for _, rec := range recs {
					if rec.Stage > 0 {
						unlockedHidden[rec.AchID] = true
					}
				}
			}
		}
	}
	resp := gd.Achievements
	filtered := make([]config.AchievementSpec, 0, len(gd.Achievements.Achievements))
	for _, a := range gd.Achievements.Achievements {
		if a.Hidden && !unlockedHidden[a.ID] {
			continue
		}
		filtered = append(filtered, a)
	}
	resp.Achievements = filtered
	if !hasAuth {
		s.writeStaticConfigJSON(w, r, "achievements-anon", resp)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleProfileRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleProfileMe(w, r)
	case http.MethodPut, http.MethodPost:
		s.saveProfileFromRequest(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleProfileDispatch(w http.ResponseWriter, r *http.Request) {
	sub := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/profile/"), "/")
	switch sub {
	case "", "me":
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			s.saveProfileFromRequest(w, r)
			return
		}
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleProfileMe(w, r)
	case "daily/refresh":
		s.handleRefreshDaily(w, r)
	case "credits/exchange":
		s.handleExchangeCredits(w, r)
	case "rewards/settle":
		s.handleSettleRewards(w, r)
	default:
		if strings.Contains(sub, "/") {
			writeError(w, http.StatusNotFound, "未知档案接口")
			return
		}
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if s.Store == nil {
			writeError(w, http.StatusServiceUnavailable, "store unavailable")
			return
		}
		target, err := s.Store.GetUserByUsername(r.Context(), sub)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusNotFound, "找不到该玩家账号")
				return
			}
			writeError(w, http.StatusInternalServerError, "查询玩家档案失败")
			return
		}
		isSelf := false
		if s.Auth != nil {
			if me, err := s.Auth.ExtractUser(r); err == nil && me != nil && me.ID == target.ID {
				isSelf = true
			}
		}
		payload, err := s.buildProfilePayload(r.Context(), target, isSelf)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "读取玩家档案失败")
			return
		}
		writeJSON(w, http.StatusOK, payload)
	}
}

func (s *Server) handleProfileMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "未登录或令牌已失效")
		return
	}
	payload, err := s.buildProfilePayload(r.Context(), user, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取玩家档案失败")
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

type lobbyProfileResponse = protocol.ProfileResponse[*store.User, store.UserCareerStats, store.UserMatchRecord, store.UserTitleRecord, *config.TitleSpec, store.UserAchievementRecord, DailyChallengeState, store.UserRewardLog]

func (s *Server) buildProfilePayload(ctx context.Context, user *store.User, isSelf bool) (*lobbyProfileResponse, error) {
	gd := s.currentGameData()
	stats, err := s.Store.GetUserCareerStats(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	recent, err := s.Store.ListUserRecentMatches(ctx, user.ID, 15)
	if err != nil {
		return nil, err
	}
	titles, err := s.Store.ListUserTitles(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	hasDefaultZero := false
	for _, t := range titles {
		if t.TitleID == 0 {
			hasDefaultZero = true
			break
		}
	}
	if !hasDefaultZero {
		_ = s.Store.GrantUserTitle(ctx, user.ID, 0, "default")
		titles = append([]store.UserTitleRecord{{
			UserID:  user.ID,
			TitleID: 0,
			Source:  "default",
		}}, titles...)
	}

	achs, err := s.Store.ListUserAchievements(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	visibleAchs := make([]store.UserAchievementRecord, 0, len(achs))
	for _, rec := range achs {
		spec := gd.AchievementsByID[rec.AchID]
		if spec != nil && spec.Hidden && rec.Stage <= 0 && !isSelf {
			continue
		}
		visibleAchs = append(visibleAchs, rec)
	}

	activeTitle := gd.TitlesByID[user.ActiveTitleID]
	if activeTitle == nil {
		activeTitle = gd.TitlesByID[0]
	}

	dailyState := computeDailyState(user.DailyJSON, gd.Achievements.DailyRefreshHours, time.Now().Unix())
	title2qiegao := gd.Titles.Title2Qiegao
	if title2qiegao <= 0 {
		title2qiegao = 50
	}

	payload := &lobbyProfileResponse{
		User:           user,
		IsSelf:         isSelf,
		Stats:          stats,
		RecentMatches:  recent,
		ActiveTitle:    activeTitle,
		UnlockedTitles: titles,
		Achievements:   visibleAchs,
		Daily:          dailyState,
		Title2Qiegao:   title2qiegao,
	}
	if isSelf {
		logs, err := s.Store.ListUserRewardLogs(ctx, user.ID, 20)
		if err == nil {
			payload.RewardLogs = &logs
		} else {
			empty := []store.UserRewardLog{}
			payload.RewardLogs = &empty
		}
	}
	return payload, nil
}

func computeDailyState(rawJSON string, refreshHours int, nowUnix int64) DailyChallengeState {
	if refreshHours <= 0 {
		refreshHours = 6
	}
	cdSec := int64(refreshHours) * 3600
	var p dailyPersist
	if strings.TrimSpace(rawJSON) != "" {
		_ = json.Unmarshal([]byte(rawJSON), &p)
	}
	if p.AchIDs == nil {
		p.AchIDs = []int{}
	}
	nextAt := p.RefreshedAt + cdSec
	if p.RefreshedAt <= 0 {
		nextAt = 0
	}
	canRefresh := p.RefreshedAt <= 0 || nowUnix >= nextAt
	return DailyChallengeState{
		ActiveIDs:     p.AchIDs,
		RefreshedAt:   p.RefreshedAt,
		NextRefreshAt: nextAt,
		CooldownSec:   cdSec,
		CanRefresh:    canRefresh,
	}
}

func (s *Server) saveProfileFromRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "未登录或令牌已失效")
		return
	}
	var req struct {
		DisplayName   *string `json:"displayName"`
		Avatar        *string `json:"avatar"`
		Gender        *string `json:"gender"`
		Motto         *string `json:"motto"`
		KillMsg       *string `json:"killMsg"`
		LastWord      *string `json:"lastWord"`
		ActiveTitleID *int    `json:"activeTitleId"`
		OldPassword   string  `json:"oldPassword"`
		NewPassword   string  `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	upd := store.UserProfileUpdate{
		DisplayName:   user.DisplayName,
		Avatar:        user.Avatar,
		Gender:        user.Gender,
		Motto:         user.Motto,
		KillMsg:       user.KillMsg,
		LastWord:      user.LastWord,
		ActiveTitleID: user.ActiveTitleID,
	}
	if upd.Gender != "m" && upd.Gender != "f" {
		if strings.HasPrefix(upd.Avatar, "m_") {
			upd.Gender = "m"
		} else {
			upd.Gender = "f"
		}
	}

	if req.DisplayName != nil {
		if dn := truncateRunes(*req.DisplayName, 20); dn != "" {
			upd.DisplayName = dn
		}
	}
	if req.Avatar != nil {
		if av := strings.TrimSpace(*req.Avatar); av != "" {
			upd.Avatar = av
		}
	}
	if req.Gender != nil {
		g := strings.ToLower(strings.TrimSpace(*req.Gender))
		if g == "m" || g == "f" {
			upd.Gender = g
		}
	}
	if req.Motto != nil {
		upd.Motto = truncateRunes(*req.Motto, 60)
	}
	if req.KillMsg != nil {
		upd.KillMsg = truncateRunes(*req.KillMsg, 60)
	}
	if req.LastWord != nil {
		upd.LastWord = truncateRunes(*req.LastWord, 60)
	}
	if req.ActiveTitleID != nil {
		tid := *req.ActiveTitleID
		if tid != 0 {
			unlocked, err := s.Store.ListUserTitles(r.Context(), user.ID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "校验头衔权限失败")
				return
			}
			owned := false
			for _, t := range unlocked {
				if t.TitleID == tid {
					owned = true
					break
				}
			}
			if !owned {
				writeError(w, http.StatusForbidden, "尚未解锁该头衔，无法佩戴")
				return
			}
		}
		upd.ActiveTitleID = tid
	}

	if req.NewPassword != "" {
		if !VerifyPassword(req.OldPassword, user.PasswordHash) {
			writeError(w, http.StatusBadRequest, "原密码校验失败")
			return
		}
		if len(req.NewPassword) < 4 || len(req.NewPassword) > 72 {
			writeError(w, http.StatusBadRequest, "新密码长度需在 4~72 位之间")
			return
		}
		hash, err := HashPassword(req.NewPassword)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "新密码加密失败")
			return
		}
		upd.PasswordHash = hash
	}

	if err := s.Store.UpdateUserProfileFull(r.Context(), user.ID, upd); err != nil {
		writeError(w, http.StatusInternalServerError, "保存资料失败")
		return
	}
	updated, err := s.Store.GetUserByID(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取更新资料失败")
		return
	}
	activeTitle := s.currentGameData().TitlesByID[updated.ActiveTitleID]
	if activeTitle == nil {
		activeTitle = s.currentGameData().TitlesByID[0]
	}
	writeJSON(w, http.StatusOK, protocol.ProfileUpdateResponse[*store.User, *config.TitleSpec]{
		User:        updated,
		ActiveTitle: activeTitle,
	})
}

func (s *Server) handleRefreshDaily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "未登录或令牌已失效")
		return
	}
	gd := s.currentGameData()
	nowUnix := time.Now().Unix()
	curDaily := computeDailyState(user.DailyJSON, gd.Achievements.DailyRefreshHours, nowUnix)
	if !curDaily.CanRefresh {
		writeJSON(w, http.StatusTooManyRequests, protocol.DailyRefreshErrorResponse[DailyChallengeState]{
			Error: "每日挑战刷新尚在冷却中，请稍后再试",
			Daily: curDaily,
		})
		return
	}

	var dailyPool []int
	for _, a := range gd.Achievements.Achievements {
		if a.Daily || a.Category == "daily" {
			dailyPool = append(dailyPool, a.ID)
		}
	}
	if len(dailyPool) == 0 {
		writeError(w, http.StatusInternalServerError, "每日挑战目录未配置")
		return
	}
	// Clear prior daily achievement rows cleanly before drawing a new set.
	_ = s.Store.DeleteUserAchievements(r.Context(), user.ID, dailyPool)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	rng.Shuffle(len(dailyPool), func(i, j int) {
		dailyPool[i], dailyPool[j] = dailyPool[j], dailyPool[i]
	})
	pickCount := 3
	if len(dailyPool) < pickCount {
		pickCount = len(dailyPool)
	}
	picked := append([]int(nil), dailyPool[:pickCount]...)
	rawBytes, _ := json.Marshal(dailyPersist{
		RefreshedAt: nowUnix,
		AchIDs:      picked,
	})
	if err := s.Store.UpdateUserDailyJSON(r.Context(), user.ID, string(rawBytes)); err != nil {
		writeError(w, http.StatusInternalServerError, "刷新每日挑战失败")
		return
	}
	nextDaily := computeDailyState(string(rawBytes), gd.Achievements.DailyRefreshHours, nowUnix)
	writeJSON(w, http.StatusOK, protocol.DailyResponse[DailyChallengeState]{
		Daily: nextDaily,
	})
}
