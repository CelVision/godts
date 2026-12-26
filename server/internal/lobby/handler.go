package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

type Server struct {
	dataMu             sync.RWMutex
	devMu              sync.Mutex
	recentMu           sync.RWMutex
	recentMatchesCache []store.Match
	recentMatchesVer   uint64
	recentMatchesAt    time.Time
	recentMatchesOK    bool
	configVer          atomic.Uint64
	GameData           *config.GameData
	Store              store.Repository
	Rooms              *engine.RoomManager
	Auth               *AuthService
	Security           *SecurityGuard
	Eval               *AchievementEvaluator
	WS                 WSConfig
	ImgDir             string
	WebDir             string
	AdminWebDir        string
	AdminAddrMode      string
	InspectShotsDir    string
	adminLimiter       *adminLoginLimiter
	AliveQiegao        *aliveQiegaoManager
}

func (s *Server) configVersion() uint64 {
	if s == nil {
		return 1
	}
	v := s.configVer.Load()
	if v == 0 {
		return 1
	}
	return v
}

func (s *Server) writeStaticConfigJSON(w http.ResponseWriter, r *http.Request, tag string, payload any) {
	etag := fmt.Sprintf(`W/"cfg-%d-%s"`, s.configVersion(), tag)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=300, must-revalidate")
	if strings.TrimSpace(r.Header.Get("If-None-Match")) == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) currentGameData() *config.GameData {
	s.dataMu.RLock()
	defer s.dataMu.RUnlock()
	return s.GameData
}

func (s *Server) swapGameData(next *config.GameData) {
	if next == nil {
		return
	}
	s.dataMu.Lock()
	s.GameData = next
	s.dataMu.Unlock()
	s.configVer.Add(1)
}

func NewServer(gd *config.GameData, repo store.Repository, rooms *engine.RoomManager, imgDir, webDir string) *Server {
	authSvc := NewAuthService(repo, nil)
	s := &Server{
		GameData:     gd,
		Store:        repo,
		Rooms:        rooms,
		Auth:         authSvc,
		Security:     NewSecurityGuard(LoadSecurityConfigFromEnv(), authSvc.ChallengeSigningKey()),
		WS:           LoadWSConfigFromEnv(),
		ImgDir:       imgDir,
		WebDir:       webDir,
		adminLimiter: newAdminLoginLimiter(),
		AliveQiegao:  newAliveQiegaoManager(repo),
	}
	s.configVer.Store(1)
	if repo != nil {
		s.Eval = NewAchievementEvaluator(s)
		if rooms != nil {
			rooms.SetEventSink(s.Eval.Enqueue)
		}
	}
	return s
}

// SetAdminWebDir configures the static bundle directory served by AdminRoutes().
func (s *Server) SetAdminWebDir(dir string) {
	if s != nil {
		s.AdminWebDir = dir
	}
}

// SetAdminAddrMode records whether the admin plane listens on loopback or remote mode.
func (s *Server) SetAdminAddrMode(mode string) {
	if s != nil {
		s.AdminAddrMode = mode
	}
}

// Close gracefully flushes and shuts down background lobby workers.
func (s *Server) Close() {
	if s != nil && s.Eval != nil {
		s.Eval.Close()
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/config/summary", s.handleConfigSummary)
	mux.HandleFunc("/api/config/recipes", s.handleRecipes)
	mux.HandleFunc("/api/config/special-craft", s.handleSpecialCraft)
	mux.HandleFunc("/api/config/shops", s.handleShops)
	mux.HandleFunc("/api/config/clubs", s.handleClubs)
	mux.HandleFunc("/api/config/audio", s.handleAudio)
	mux.HandleFunc("/api/config/titles", s.handleConfigTitles)
	mux.HandleFunc("/api/config/achievements", s.handleConfigAchievements)
	mux.HandleFunc("/api/config/maps", s.handleConfigMaps)
	mux.HandleFunc("/api/config/npcs", s.handleConfigNpcs)
	mux.HandleFunc("/api/config/items", s.handleConfigItems)
	mux.HandleFunc("/api/config/item-icons", s.handleConfigItemIcons)
	mux.HandleFunc("/api/config/combat-math", s.handleConfigCombatMath)
	mux.HandleFunc("/api/rank", s.handleRank)
	mux.HandleFunc("/api/messages", s.handleMessagesList)
	mux.HandleFunc("/api/messages/unread-count", s.handleMessagesUnreadCount)
	mux.HandleFunc("/api/messages/send", s.handleMessagesSend)
	mux.HandleFunc("/api/messages/read", s.handleMessagesRead)
	mux.HandleFunc("/api/messages/claim", s.handleMessagesClaim)
	mux.HandleFunc("/api/messages/delete", s.handleMessagesDelete)
	mux.HandleFunc("/api/messages/recover", s.handleMessagesRecover)

	mux.HandleFunc("/api/auth/register-challenge", s.handleRegisterChallenge)
	mux.HandleFunc("/api/auth/register", s.handleRegister)
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/auth/me", s.handleMe)
	mux.HandleFunc("/api/auth/profile", s.handleUpdateProfile)
	mux.HandleFunc("/api/profile", s.handleProfileRoot)
	mux.HandleFunc("/api/profile/", s.handleProfileDispatch)

	mux.HandleFunc("/api/lobby/overview", s.handleLobbyOverview)
	mux.HandleFunc("/api/matches", s.handleMatchesList)
	mux.HandleFunc("/api/matches/", s.handleMatchDetail)
	mux.HandleFunc("/api/rooms", s.handleRooms)
	mux.HandleFunc("/api/rooms/", s.handleRoomAction)
	mux.HandleFunc("/api/session/status", s.handleSessionStatus)
	mux.HandleFunc("/api/session/my-rooms", s.handleMyRoomSessions)
	mux.HandleFunc("/api/session/leave", s.handleSessionLeave)

	mux.HandleFunc("/ws", s.handleWS)

	if s.ImgDir != "" {
		if info, err := os.Stat(s.ImgDir); err == nil && info.IsDir() {
			mux.Handle("/img/", withCacheControl(
				http.StripPrefix("/img/", http.FileServer(http.Dir(s.ImgDir))),
				"public, max-age=604800",
			))
		}
	}

	if s.WebDir != "" {
		if info, err := os.Stat(s.WebDir); err == nil && info.IsDir() {
			mux.HandleFunc("/", s.handleSPA)
		}
	}

	return s.withPlayerSecurity(withGzip(mux))
}

// AdminRoutes serves the isolated operator/developer plane (typically loopback 127.0.0.1:9090).
func (s *Server) AdminRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/admin/auth/status", s.handleAdminAuthStatus)
	mux.HandleFunc("/api/admin/auth/login", s.handleAdminAuthLogin)
	mux.HandleFunc("/api/admin/auth/me", s.handleAdminAuthMe)
	mux.HandleFunc("/api/admin/auth/logout", s.handleAdminAuthLogout)

	mux.HandleFunc("/api/admin/overview", s.handleAdminOverview)
	mux.HandleFunc("/api/admin/notice", s.handleAdminNotice)
	mux.HandleFunc("/api/admin/rooms", s.handleAdminCreateRoom)
	mux.HandleFunc("/api/admin/rooms/", s.handleAdminRoomDispatch)
	mux.HandleFunc("/api/admin/users/", s.handleAdminUserDispatch)
	mux.HandleFunc("/api/admin/catalog/", s.handleAdminCatalogDispatch)
	mux.HandleFunc("/api/admin/messages/send", s.handleAdminMessagesSend)
	mux.HandleFunc("/api/admin/rewards/settle", s.handleSettleRewards)

	mux.HandleFunc("/api/admin/db/tables", s.handleAdminDbTables)
	mux.HandleFunc("/api/admin/db/tables/", s.handleAdminDbTableRows)
	mux.HandleFunc("/api/admin/db/query", s.handleAdminDbQuery)

	mux.HandleFunc("/api/admin/configs", s.handleAdminConfigsList)
	mux.HandleFunc("/api/admin/configs/refs", s.handleAdminConfigRefs)
	mux.HandleFunc("/api/admin/configs/file", s.handleAdminConfigFile)

	mux.HandleFunc("/api/admin/audit", s.handleAdminAuditLogs)
	mux.HandleFunc("/api/admin/backup/db", s.handleAdminBackupDB)
	mux.HandleFunc("/api/admin/backup/data", s.handleAdminBackupData)

	mux.HandleFunc("/api/dev/maps", s.handleDevMaps)
	mux.HandleFunc("/api/dev/maps/", s.handleDevMapDispatch)
	mux.HandleFunc("/api/dev/templates", s.handleDevTemplates)
	mux.HandleFunc("/api/dev/templates/", s.handleDevTemplateDispatch)
	mux.HandleFunc("/api/dev/prefabs", s.handleDevPrefabs)
	mux.HandleFunc("/api/dev/room-shells", s.handleDevRoomShells)
	mux.HandleFunc("/api/dev/room-shells/", s.handleDevRoomShellDispatch)
	mux.HandleFunc("/api/dev/assets/list", s.handleDevAssetsList)
	mux.HandleFunc("/api/dev/inspect/maps", s.handleDevInspectMaps)
	mux.HandleFunc("/api/dev/inspect/map/", s.handleDevInspectMapDispatch)
	mux.HandleFunc("/api/dev/npcs", s.handleDevNpcs)
	mux.HandleFunc("/api/dev/npcs/", s.handleDevNpcDispatch)
	mux.HandleFunc("/api/dev/items", s.handleDevItems)
	mux.HandleFunc("/api/dev/items/", s.handleDevItemDispatch)

	if s.ImgDir != "" {
		if info, err := os.Stat(s.ImgDir); err == nil && info.IsDir() {
			mux.Handle("/img/", withCacheControl(
				http.StripPrefix("/img/", http.FileServer(http.Dir(s.ImgDir))),
				"public, max-age=604800",
			))
		}
	}

	if s.AdminWebDir != "" {
		if info, err := os.Stat(s.AdminWebDir); err == nil && info.IsDir() {
			mux.HandleFunc("/", s.handleAdminSPA)
		}
	}

	return withAdminSecurityHeaders(withGzip(mux))
}

func (s *Server) serveSPABundle(w http.ResponseWriter, r *http.Request, webDir string, entryFiles ...string) {
	if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/img/") || r.URL.Path == "/ws" {
		http.NotFound(w, r)
		return
	}
	resolveEntry := func() string {
		for _, candidate := range entryFiles {
			p := filepath.Join(webDir, candidate)
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
		return filepath.Join(webDir, "index.html")
	}
	cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if cleanPath == "." || cleanPath == "" {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, resolveEntry())
		return
	}
	full := filepath.Join(webDir, cleanPath)
	if info, err := os.Stat(full); err == nil && !info.IsDir() {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			w.Header().Set("Cache-Control", cacheControlForWebPath(cleanPath))
		}
		http.ServeFile(w, r, full)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, resolveEntry())
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	s.serveSPABundle(w, r, s.WebDir, "index.html")
}

func (s *Server) handleAdminSPA(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/img/") && r.URL.Path != "/ws" {
		cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		slashed := filepath.ToSlash(cleanPath)
		if strings.HasPrefix(slashed, "assets/") && s.WebDir != "" && !strings.Contains(slashed, "..") {
			// Check AdminWebDir first so admin-*.js/css are never shadowed; fall back to player WebDir
			// so the full-lit map inspector can load /assets/tiles/*, /assets/props/*, and /assets/scene_layouts/*.
			adminFull := filepath.Join(s.AdminWebDir, cleanPath)
			if _, err := os.Stat(adminFull); err != nil {
				webFull := filepath.Join(s.WebDir, cleanPath)
				if info, err2 := os.Stat(webFull); err2 == nil && !info.IsDir() {
					if r.Method == http.MethodGet || r.Method == http.MethodHead {
						w.Header().Set("Cache-Control", cacheControlForWebPath(cleanPath))
					}
					http.ServeFile(w, r, webFull)
					return
				}
			}
		}
	}
	s.serveSPABundle(w, r, s.AdminWebDir, "admin.html", "index.html")
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	var tick uint64
	roomCount := 0
	if s.Rooms != nil {
		rooms := s.Rooms.ListRooms()
		roomCount = len(rooms)
		if def := s.Rooms.DefaultRoom(); def != nil {
			tick = def.TickCount()
		}
	}
	writeJSON(w, http.StatusOK, protocol.HealthzResponse{
		Status:    "ok",
		TickRate:  engine.TickRate,
		Tick:      tick,
		MapSize:   engine.MapSize,
		RoomCount: roomCount,
	})
}

func (s *Server) cachedRecentMatches(ctx context.Context) []store.Match {
	if s.Store == nil {
		return nil
	}
	ver := s.Rooms.ArchiveVersion()
	s.recentMu.RLock()
	if s.recentMatchesOK && s.recentMatchesVer == ver && time.Since(s.recentMatchesAt) < 30*time.Second {
		cp := append([]store.Match(nil), s.recentMatchesCache...)
		s.recentMu.RUnlock()
		return cp
	}
	s.recentMu.RUnlock()

	list, err := s.Store.ListRecentMatches(ctx, 12)
	if err != nil {
		s.recentMu.RLock()
		cp := append([]store.Match(nil), s.recentMatchesCache...)
		s.recentMu.RUnlock()
		return cp
	}
	s.recentMu.Lock()
	s.recentMatchesCache = append([]store.Match(nil), list...)
	s.recentMatchesVer = ver
	s.recentMatchesAt = time.Now()
	s.recentMatchesOK = true
	s.recentMu.Unlock()
	return list
}

func (s *Server) handleLobbyOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	recent := s.cachedRecentMatches(r.Context())
	writeJSON(w, http.StatusOK, protocol.LobbyOverviewResponse[engine.RoomSummary, store.Match]{
		Version:       "ACFUN大逃杀2D v0.2.0-beta.8",
		AdminNotice:   s.Rooms.AdminNotice(),
		Rooms:         s.Rooms.ListRooms(),
		RecentMatches: recent,
		OnlinePlayers: s.Rooms.OnlinePlayerCount(),
		MaxSmallRooms: engine.MaxActiveRooms - 1,
	})
}

func (s *Server) handleRooms(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, protocol.RoomsListResponse[engine.RoomSummary]{
			Rooms: s.Rooms.ListRooms(),
		})
	case http.MethodPost:
		user, err := s.Auth.ExtractUser(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "请先登录账号后再新建房间")
			return
		}
		if s.Security != nil {
			if ok, retryAfter := s.Security.AllowRoomCreate(user.ID, s.clientIP(r)); !ok {
				writeTooManyRequests(w, retryAfter, "创建房间过于频繁，请稍后再试")
				return
			}
		}
		var req struct {
			Name              string `json:"name"`
			Mode              string `json:"mode"`
			TitlePerksEnabled *bool  `json:"titlePerksEnabled,omitempty"`
		}
		if !decodeJSONBody(w, r, &req) {
			return
		}
		// Player plane always creates non-privileged quick small rooms.
		room, err := s.Rooms.CreateRoomWithOptions(req.Name, "quick", user.DisplayName, user.ID, false, req.TitlePerksEnabled)
		if errors.Is(err, engine.ErrUserRoomLimit) {
			writeError(w, http.StatusBadRequest, "每位玩家同时最多可创建 2 个小房间")
			return
		}
		if errors.Is(err, engine.ErrTooManyRooms) {
			writeError(w, http.StatusBadRequest, "已达到最大同时开启房间数上限")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "创建房间失败")
			return
		}
		writeJSON(w, http.StatusCreated, protocol.RoomEnvelope[engine.RoomSummary]{
			Room: room.Summary(),
		})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleConfigSummary(w http.ResponseWriter, r *http.Request) {
	gd := s.currentGameData()
	s.writeStaticConfigJSON(w, r, "summary", protocol.ConfigSummaryResponse{
		MapCount:       len(gd.Maps),
		NpcCount:       len(gd.NPCs.NPCs),
		RecipeCount:    len(gd.Recipes.Recipes),
		ShopItemCount:  len(gd.Shops.Items),
		ShopCategories: len(gd.Shops.Categories),
		ClubCount:      len(gd.Clubs.Clubs),
		WeaponProfiles: len(gd.Weapons.Profiles),
		TemplateCount:  len(gd.Templates),
		MapSizeMeters:  gd.Clubs.MapSizeMeters,
		BaseSpeedMps:   gd.Clubs.BaseMoveSpeedMps,
	})
}

func (s *Server) handleRecipes(w http.ResponseWriter, r *http.Request) {
	s.writeStaticConfigJSON(w, r, "recipes", s.currentGameData().Recipes)
}

func (s *Server) handleSpecialCraft(w http.ResponseWriter, r *http.Request) {
	s.writeStaticConfigJSON(w, r, "special-craft", s.currentGameData().SpecialCraft)
}

func (s *Server) handleShops(w http.ResponseWriter, r *http.Request) {
	s.writeStaticConfigJSON(w, r, "shops", s.currentGameData().Shops)
}

func (s *Server) handleClubs(w http.ResponseWriter, r *http.Request) {
	s.writeStaticConfigJSON(w, r, "clubs", s.currentGameData().Clubs)
}

func (s *Server) handleAudio(w http.ResponseWriter, r *http.Request) {
	s.writeStaticConfigJSON(w, r, "audio", s.currentGameData().Audio)
}

func (s *Server) handleRoomAction(w http.ResponseWriter, r *http.Request) {
	if s.Rooms == nil {
		writeError(w, http.StatusServiceUnavailable, "room manager unavailable")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/rooms/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 3 && parts[1] == "alive" {
		roomID := parts[0]
		switch parts[2] {
		case "gamble":
			s.handleRoomGamble(w, r, roomID)
		case "sponsor":
			s.handleRoomSponsor(w, r, roomID)
		default:
			writeError(w, http.StatusNotFound, "未知房间接口")
		}
		return
	}
	if len(parts) != 2 {
		writeError(w, http.StatusNotFound, "未知房间接口")
		return
	}
	roomID := parts[0]
	action := parts[1]

	if action == "maps" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		room, ok := s.Rooms.GetRoom(roomID)
		if !ok || room == nil {
			writeError(w, http.StatusNotFound, "房间不存在")
			return
		}
		writeJSON(w, http.StatusOK, protocol.RoomMapsResponse[engine.RoomSummary]{
			Room: room.Summary(),
			Maps: room.Sim.MapsStatusSnapshot(),
		})
		return
	}

	if action == "news" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		room, ok := s.Rooms.GetRoom(roomID)
		if !ok || room == nil {
			writeError(w, http.StatusNotFound, "房间不存在")
			return
		}
		q := r.URL.Query()
		queryMode := strings.TrimSpace(q.Get("mode"))
		kindFilter := strings.TrimSpace(q.Get("kind"))
		limit := 0
		if rawLim := strings.TrimSpace(q.Get("limit")); rawLim != "" {
			if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
				limit = n
			}
		}
		var afterSeq uint64
		if rawAfter := strings.TrimSpace(q.Get("afterSeq")); rawAfter != "" {
			if n, err := strconv.ParseUint(rawAfter, 10, 64); err == nil && n > 0 {
				afterSeq = n
			}
		}
		writeJSON(w, http.StatusOK, room.Sim.ExportRoomNewsFiltered(room.Summary(), engine.RoomNewsQuery{
			Mode:     queryMode,
			Kind:     kindFilter,
			Limit:    limit,
			AfterSeq: afterSeq,
		}))
		return
	}

	if action == "alive" {
		s.handleRoomAlive(w, r, roomID)
		return
	}

	if action == "my-report" {
		s.handleRoomMyReport(w, r, roomID)
		return
	}

	if action == "close" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if s.Auth == nil {
			writeError(w, http.StatusServiceUnavailable, "auth unavailable")
			return
		}
		user, err := s.Auth.ExtractUser(r)
		if err != nil || user == nil {
			writeError(w, http.StatusUnauthorized, "请先登录账号")
			return
		}
		// Player plane only permits the room owner to close their small room.
		err = s.Rooms.CloseSmallRoom(roomID, user.ID, false)
		switch {
		case errors.Is(err, engine.ErrRoomNotFound):
			writeError(w, http.StatusNotFound, "房间不存在或已解散")
		case errors.Is(err, engine.ErrPermanentRoomGuard):
			writeError(w, http.StatusBadRequest, "常驻公共大房间不可关闭或解散")
		case errors.Is(err, engine.ErrRoomForbidden):
			writeError(w, http.StatusForbidden, "仅房主可解散此小房间")
		case err != nil:
			writeError(w, http.StatusInternalServerError, "解散小房间失败")
		default:
			writeJSON(w, http.StatusOK, protocol.ClosedResponse{Closed: roomID})
		}
		return
	}

	if action != "entry-prepare" {
		writeError(w, http.StatusNotFound, "未知房间接口")
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeError(w, http.StatusNotFound, "房间不存在")
		return
	}
	var userID int64
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
		}
	}
	var req struct {
		TicketID     string  `json:"ticketId"`
		SessionToken string  `json:"sessionToken"`
		Gender       string  `json:"gender"`
		Motto        *string `json:"motto"`
		KillMsg      *string `json:"killMsg"`
		LastWord     *string `json:"lastWord"`
	}
	if r.Method == http.MethodPost {
		_ = json.NewDecoder(r.Body).Decode(&req)
	} else {
		q := r.URL.Query()
		req.TicketID = strings.TrimSpace(q.Get("ticketId"))
		req.SessionToken = strings.TrimSpace(q.Get("sessionToken"))
		req.Gender = strings.TrimSpace(q.Get("gender"))
	}
	st := room.ResolveSession(userID, strings.TrimSpace(req.SessionToken))
	open, openReason := room.CanAcceptNewEntry()
	if allowed, code, reason := engine.JudgeAllowNewEntry(room.Mode, st.Status, open); !allowed {
		if code == "entry_closed" && openReason != "" {
			reason = openReason
		}
		summary := room.Summary()
		writeJSON(w, http.StatusConflict, protocol.EntryClosedResponse[engine.RoomSummary]{
			Error:         reason,
			EntryClosed:   true,
			Code:          code,
			Status:        string(st.Status),
			SessionToken:  st.SessionToken,
			CanRejoin:     st.CanRejoin,
			CanViewReport: st.CanViewReport,
			Room:          &summary,
		})
		return
	}
	preview := room.PrepareEntry(userID, strings.TrimSpace(req.TicketID), strings.TrimSpace(req.Gender))
	if req.Motto != nil || req.KillMsg != nil || req.LastWord != nil {
		if updated, ok := room.SetEntryDeclarations(userID, preview.Ticket.TicketID, req.Motto, req.KillMsg, req.LastWord); ok {
			preview.Ticket = updated
		}
	}
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) handleRoomMyReport(w http.ResponseWriter, r *http.Request, roomID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeError(w, http.StatusNotFound, "房间不存在")
		return
	}
	var userID int64
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
		}
	}
	sessionToken := strings.TrimSpace(r.URL.Query().Get("sessionToken"))
	rep, found := room.BuildPlayerReport(userID, sessionToken)
	if !found || rep == nil {
		writeError(w, http.StatusNotFound, "暂未找到可查阅的本局调查报告")
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func parseRoomTokensQuery(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	out := make(map[string]string)
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		idx := strings.IndexByte(pair, ':')
		if idx <= 0 || idx >= len(pair)-1 {
			continue
		}
		rid := strings.TrimSpace(pair[:idx])
		tok := strings.TrimSpace(pair[idx+1:])
		if rid != "" && tok != "" {
			out[rid] = tok
		}
	}
	return out
}

func (s *Server) handleMyRoomSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Rooms == nil {
		writeJSON(w, http.StatusOK, protocol.MyRoomSessionsResponse[engine.SessionStatusInfo]{
			Sessions: []engine.SessionStatusInfo{},
		})
		return
	}
	var userID int64
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
		}
	}
	roomTokens := parseRoomTokensQuery(r.URL.Query().Get("roomTokens"))
	sessions, primary := s.Rooms.ListUserRoomSessions(userID, roomTokens)
	writeJSON(w, http.StatusOK, protocol.MyRoomSessionsResponse[engine.SessionStatusInfo]{
		Sessions: sessions,
		Primary:  primary,
	})
}

func (s *Server) handleSessionStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Rooms == nil {
		writeJSON(w, http.StatusOK, engine.SessionStatusInfo{Active: false, Status: engine.ParticipationNone})
		return
	}
	var userID int64
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
		}
	}
	q := r.URL.Query()
	roomID := strings.TrimSpace(q.Get("roomId"))
	sessionToken := strings.TrimSpace(q.Get("sessionToken"))
	if roomID == "" || (userID <= 0 && sessionToken == "") {
		writeJSON(w, http.StatusOK, engine.SessionStatusInfo{Active: false, Status: engine.ParticipationNone})
		return
	}
	room, ok := s.Rooms.GetRoom(roomID)
	if !ok || room == nil {
		writeJSON(w, http.StatusOK, engine.SessionStatusInfo{Active: false, Status: engine.ParticipationNone})
		return
	}
	writeJSON(w, http.StatusOK, room.ResolveSession(userID, sessionToken))
}

func (s *Server) handleSessionLeave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		RoomID       string `json:"roomId"`
		SessionToken string `json:"sessionToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if s.Rooms == nil {
		writeJSON(w, http.StatusOK, protocol.LeftResponse{Left: false})
		return
	}
	var userID int64
	if s.Auth != nil {
		if user, err := s.Auth.ExtractUser(r); err == nil && user != nil {
			userID = user.ID
		}
	}
	room, ok := s.Rooms.GetRoom(strings.TrimSpace(req.RoomID))
	if !ok || room == nil {
		writeJSON(w, http.StatusOK, protocol.LeftResponse{Left: false})
		return
	}
	if room.Mode != "demo" {
		detached := room.DetachToLobbyByToken(userID, strings.TrimSpace(req.SessionToken))
		writeJSON(w, http.StatusOK, protocol.LeftResponse{Left: false, Detached: detached})
		return
	}
	left := room.LeaveByToken(strings.TrimSpace(req.SessionToken))
	writeJSON(w, http.StatusOK, protocol.LeftResponse{Left: left})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, protocol.ErrorResponse{Error: msg})
}
