package lobby

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	if s.Auth == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return nil, false
	}
	user, _, err := s.Auth.ExtractAdminUser(r)
	if err != nil {
		if strings.Contains(err.Error(), "admin role required") {
			writeError(w, http.StatusForbidden, "权限不足：仅管理员可执行此操作")
			return nil, false
		}
		writeError(w, http.StatusUnauthorized, "需要登录管理后台令牌后访问管理员接口")
		return nil, false
	}
	return user, true
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	users, err := s.Store.ListUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取用户列表失败")
		return
	}
	matches, err := s.Store.ListRecentMatches(r.Context(), 20)
	if err != nil {
		matches = nil
	}
	writeJSON(w, http.StatusOK, protocol.AdminOverviewResponse[engine.RoomSummary, store.User, store.Match]{
		AdminNotice:   s.Rooms.AdminNotice(),
		Rooms:         s.Rooms.ListRooms(),
		Users:         users,
		RecentMatches: matches,
	})
}

func (s *Server) handleAdminNotice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	notice := s.Rooms.SetAdminNotice(req.Text)
	s.recordAdminAudit(r, admin, "notice.update", "global", struct {
		Text string `json:"text"`
	}{Text: notice}, "ok")
	writeJSON(w, http.StatusOK, protocol.AdminNoticeResponse{AdminNotice: notice})
}

func (s *Server) handleAdminCreateRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		Name              string `json:"name"`
		Mode              string `json:"mode"`
		TitlePerksEnabled *bool  `json:"titlePerksEnabled,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	mode := strings.TrimSpace(req.Mode)
	if mode != "demo" {
		mode = "quick"
	}
	room, err := s.Rooms.CreateRoomWithOptions(req.Name, mode, admin.DisplayName, admin.ID, true, req.TitlePerksEnabled)
	if errors.Is(err, engine.ErrTooManyRooms) {
		writeError(w, http.StatusBadRequest, "已达到最大同时开启房间数上限")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "创建房间失败")
		return
	}
	sum := room.Summary()
	s.recordAdminAudit(r, admin, "room.create", sum.ID, struct {
		Name string `json:"name"`
		Mode string `json:"mode"`
	}{Name: sum.Name, Mode: sum.Mode}, "ok")
	writeJSON(w, http.StatusCreated, protocol.RoomEnvelope[engine.RoomSummary]{Room: sum})
}

// handleAdminRoomDispatch routes /api/admin/rooms/{id}/advance, /reset, and DELETE /api/admin/rooms/{id}.
func (s *Server) handleAdminRoomDispatch(w http.ResponseWriter, r *http.Request) {
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/rooms/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusBadRequest, "缺少房间 ID")
		return
	}
	roomID := parts[0]

	if len(parts) == 1 && r.Method == http.MethodDelete {
		err := s.Rooms.DeleteRoom(roomID)
		switch {
		case errors.Is(err, engine.ErrRoomNotFound):
			writeError(w, http.StatusNotFound, "房间不存在")
		case errors.Is(err, engine.ErrPermanentRoomGuard):
			writeError(w, http.StatusBadRequest, "常驻公共大房间不可销毁，请使用重置功能")
		case errors.Is(err, engine.ErrLastRoomGuard):
			writeError(w, http.StatusBadRequest, "至少保留 1 个运行中的房间")
		case err != nil:
			writeError(w, http.StatusInternalServerError, err.Error())
		default:
			s.recordAdminAudit(r, admin, "room.delete", roomID, nil, "ok")
			writeJSON(w, http.StatusOK, protocol.DeletedResponse[string]{Deleted: roomID})
		}
		return
	}

	if len(parts) == 2 && r.Method == http.MethodGet && parts[1] == "actors" {
		rm, ok := s.Rooms.GetRoom(roomID)
		if !ok || rm == nil {
			writeError(w, http.StatusNotFound, "房间不存在")
			return
		}
		writeJSON(w, http.StatusOK, protocol.AdminRoomActorsResponse[engine.AdminActorSummary]{
			RoomID: roomID,
			Mode:   rm.Mode,
			Actors: rm.Sim.ListPlayerActors(),
		})
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		action := parts[1]
		if action == "grant-item" {
			rm, ok := s.Rooms.GetRoom(roomID)
			if !ok || rm == nil {
				writeError(w, http.StatusNotFound, "房间不存在")
				return
			}
			var req struct {
				ActorID    uint64   `json:"actorId"`
				TemplateID string   `json:"templateId"`
				Effect     *int     `json:"effect"`
				Stack      *int     `json:"stack"`
				Flags      []string `json:"flags"`
				AllowQuick bool     `json:"allowQuick"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "请求格式错误")
				return
			}
			if rm.Mode != "demo" && !req.AllowQuick {
				writeError(w, http.StatusBadRequest, "安全保护：非 Demo 沙盒房间发放物品需明确确认 allowQuick=true")
				return
			}
			granted, delivery, err := rm.Sim.AdminGrantItem(req.ActorID, req.TemplateID, req.Effect, req.Stack, req.Flags)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			s.recordAdminAudit(r, admin, "room.grant_item", roomID, struct {
				ActorID    uint64 `json:"actorId"`
				TemplateID string `json:"templateId"`
				Delivery   string `json:"delivery"`
			}{ActorID: req.ActorID, TemplateID: granted.TemplateID, Delivery: delivery}, "ok")
			writeJSON(w, http.StatusOK, protocol.AdminGrantItemResponse{
				Granted:  granted,
				Delivery: delivery,
			})
			return
		}
		var err error
		switch action {
		case "advance":
			err = s.Rooms.AdvanceRoom(roomID)
		case "reset":
			err = s.Rooms.ResetRoom(roomID)
		case "abort":
			err = s.Rooms.AbortRoom(roomID, "")
		default:
			writeError(w, http.StatusNotFound, "未知房间操作")
			return
		}
		if errors.Is(err, engine.ErrRoomNotFound) {
			writeError(w, http.StatusNotFound, "房间不存在")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.recordAdminAudit(r, admin, "room."+action, roomID, nil, "ok")
		rm, _ := s.Rooms.GetRoom(roomID)
		writeJSON(w, http.StatusOK, protocol.RoomEnvelope[engine.RoomSummary]{Room: rm.Summary()})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// handleAdminUserDispatch handles POST /api/admin/users/{id}/{role,credits,password}.
func (s *Server) handleAdminUserDispatch(w http.ResponseWriter, r *http.Request) {
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/admin/users/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) != 2 || r.Method != http.MethodPost {
		writeError(w, http.StatusNotFound, "未知用户管理路由")
		return
	}
	targetID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || targetID <= 0 {
		writeError(w, http.StatusBadRequest, "无效用户 ID")
		return
	}

	switch parts[1] {
	case "role":
		var req struct {
			Role string `json:"role"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式错误")
			return
		}
		if req.Role != "admin" && req.Role != "player" {
			writeError(w, http.StatusBadRequest, "role 必须为 admin 或 player")
			return
		}

		if req.Role == "player" {
			users, err := s.Store.ListUsers(r.Context())
			if err == nil {
				adminCnt := 0
				targetIsAdmin := false
				for _, u := range users {
					if u.Role == "admin" {
						adminCnt++
						if u.ID == targetID {
							targetIsAdmin = true
						}
					}
				}
				if targetIsAdmin && adminCnt <= 1 {
					writeError(w, http.StatusBadRequest, "不能降级最后一位管理员")
					return
				}
			}
		}

		if err := s.Store.UpdateUserRole(r.Context(), targetID, req.Role); err != nil {
			writeError(w, http.StatusInternalServerError, "更新角色失败")
			return
		}
		updated, err := s.Store.GetUserByID(r.Context(), targetID)
		if err != nil {
			writeError(w, http.StatusNotFound, "用户不存在")
			return
		}
		s.recordAdminAudit(r, admin, "user.role", updated.Username, struct {
			UserID int64  `json:"userId"`
			Role   string `json:"role"`
		}{UserID: targetID, Role: req.Role}, "ok")
		writeJSON(w, http.StatusOK, protocol.AdminUserResponse[*store.User]{User: updated})

	case "credits":
		var req struct {
			DeltaCredits  int    `json:"deltaCredits"`
			DeltaCredits2 int    `json:"deltaCredits2"`
			Note          string `json:"note"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式错误")
			return
		}
		if req.DeltaCredits == 0 && req.DeltaCredits2 == 0 {
			writeError(w, http.StatusBadRequest, "积分或切糕变动值不能全为 0")
			return
		}
		if _, err := s.Store.GetUserByID(r.Context(), targetID); err != nil {
			writeError(w, http.StatusNotFound, "用户不存在")
			return
		}
		if _, _, err := s.Store.AddUserCredits(r.Context(), targetID, req.DeltaCredits, req.DeltaCredits2); err != nil {
			writeError(w, http.StatusInternalServerError, "调整余额失败")
			return
		}
		note := strings.TrimSpace(req.Note)
		if note == "" {
			note = "admin:" + admin.Username
		}
		_ = s.Store.AddUserRewardLog(r.Context(), store.UserRewardLog{
			UserID:        targetID,
			Kind:          "admin_adjust",
			DeltaCredits:  req.DeltaCredits,
			DeltaCredits2: req.DeltaCredits2,
			Note:          note,
		})
		updated, err := s.Store.GetUserByID(r.Context(), targetID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "读取用户失败")
			return
		}
		s.recordAdminAudit(r, admin, "user.credits", updated.Username, req, "ok")
		writeJSON(w, http.StatusOK, protocol.AdminUserCreditsResponse[*store.User]{
			User:          updated,
			DeltaCredits:  req.DeltaCredits,
			DeltaCredits2: req.DeltaCredits2,
		})

	case "password":
		var req struct {
			NewPassword string `json:"newPassword"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "请求格式错误")
			return
		}
		if len(req.NewPassword) < 6 || len(req.NewPassword) > 72 {
			writeError(w, http.StatusBadRequest, "新密码长度需在 6~72 位之间")
			return
		}
		hash, err := HashPassword(req.NewPassword)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "密码加密失败")
			return
		}
		if err := s.Store.AdminResetUserPassword(r.Context(), targetID, hash); err != nil {
			writeError(w, http.StatusNotFound, "用户不存在或重置失败")
			return
		}
		s.recordAdminAudit(r, admin, "user.password_reset", strconv.FormatInt(targetID, 10), nil, "ok")
		writeJSON(w, http.StatusOK, protocol.AdminUserPasswordResponse{
			UserID:  targetID,
			Updated: true,
		})

	default:
		writeError(w, http.StatusNotFound, "未知用户管理路由")
	}
}

type adminCatalogItemEntry struct {
	Template       *config.ItemTemplate  `json:"template"`
	WhereUsedCount int                   `json:"whereUsedCount"`
	WhereUsed      []config.ItemUsageRef `json:"whereUsed,omitempty"`
}

// handleAdminCatalogDispatch handles /api/admin/catalog/{items,health,validate,reload}.
func (s *Server) handleAdminCatalogDispatch(w http.ResponseWriter, r *http.Request) {
	admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	action := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/catalog/"), "/")
	gd := s.currentGameData()

	switch action {
	case "health":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, protocol.AdminCatalogHealthResponse{Health: gd.Health})

	case "items":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		qp := r.URL.Query()
		q := strings.ToLower(strings.TrimSpace(qp.Get("q")))
		cat := strings.TrimSpace(qp.Get("category"))
		beh := strings.TrimSpace(qp.Get("behavior"))
		depOnly := qp.Get("deprecatedOnly") == "true" || qp.Get("deprecatedOnly") == "1"
		limit := 50
		if lv, err := strconv.Atoi(qp.Get("limit")); err == nil && lv > 0 {
			if lv > 200 {
				lv = 200
			}
			limit = lv
		}
		offset := 0
		if ov, err := strconv.Atoi(qp.Get("offset")); err == nil && ov >= 0 {
			offset = ov
		}

		var matched []*config.ItemTemplate
		if exact, ok := gd.TemplatesByID[strings.TrimSpace(qp.Get("q"))]; ok && exact != nil {
			matched = []*config.ItemTemplate{exact}
		} else {
			for _, tmpl := range gd.Templates {
				if cat != "" {
					dom, _ := config.CatalogDomainForKind(tmpl.Kind)
					if dom != cat {
						continue
					}
				}
				if beh != "" && tmpl.BehaviorID != beh {
					continue
				}
				if depOnly && !tmpl.Deprecated {
					continue
				}
				if q != "" {
					if !strings.Contains(strings.ToLower(tmpl.TemplateID), q) &&
						!strings.Contains(strings.ToLower(tmpl.Name), q) &&
						!strings.Contains(strings.ToLower(tmpl.Kind), q) &&
						!strings.Contains(strings.ToLower(tmpl.BehaviorID), q) {
						continue
					}
				}
				matched = append(matched, tmpl)
			}
			sort.Slice(matched, func(i, j int) bool {
				return matched[i].TemplateID < matched[j].TemplateID
			})
		}

		total := len(matched)
		if offset > total {
			offset = total
		}
		end := offset + limit
		if end > total {
			end = total
		}
		slice := matched[offset:end]
		entries := make([]adminCatalogItemEntry, len(slice))
		for i, t := range slice {
			refs := gd.WhereUsed[t.TemplateID]
			shownRefs := refs
			if len(shownRefs) > 40 && len(slice) > 1 {
				shownRefs = refs[:40]
			}
			entries[i] = adminCatalogItemEntry{
				Template:       t,
				WhereUsedCount: len(refs),
				WhereUsed:      shownRefs,
			}
		}
		writeJSON(w, http.StatusOK, protocol.AdminCatalogItemsResponse[adminCatalogItemEntry]{
			Total:  total,
			Offset: offset,
			Limit:  limit,
			Items:  entries,
		})

	case "validate":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if gd == nil || gd.DataDir == "" {
			writeJSON(w, http.StatusBadRequest, protocol.AdminCatalogValidateResponse{Ok: false, Error: "服务端未配置 DataDir 路径"})
			return
		}
		cand, err := config.LoadAll(gd.DataDir)
		if err != nil {
			writeJSON(w, http.StatusOK, protocol.AdminCatalogValidateResponse{Ok: false, Error: err.Error()})
			return
		}
		if err := cand.ValidateCatalogStrict(); err != nil {
			writeJSON(w, http.StatusOK, protocol.AdminCatalogValidateResponse{Ok: false, Health: &cand.Health, Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, protocol.AdminCatalogValidateResponse{Ok: true, Health: &cand.Health})

	case "reload":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if gd == nil || gd.DataDir == "" {
			writeError(w, http.StatusBadRequest, "服务端未配置 DataDir 路径")
			return
		}
		next, err := config.LoadAll(gd.DataDir)
		if err != nil {
			writeError(w, http.StatusBadRequest, "重载失败: "+err.Error())
			return
		}
		if err := next.ValidateCatalogStrict(); err != nil {
			writeJSON(w, http.StatusBadRequest, protocol.AdminCatalogReloadErrorResponse{Error: "严格完整性校验未通过: " + err.Error(), Health: next.Health})
			return
		}
		s.swapGameData(next)
		if s.Rooms != nil {
			s.Rooms.SetGameData(next)
		}
		s.recordAdminAudit(r, admin, "catalog.reload", "server/data", next.Health, "ok")
		writeJSON(w, http.StatusOK, protocol.AdminCatalogReloadResponse{Reloaded: true, Health: next.Health})

	default:
		writeError(w, http.StatusNotFound, "未知图鉴管理接口")
	}
}
