package lobby

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

var devRoomShellIDRe = regexp.MustCompile(`^[a-z0-9_]+$`)

var allowedDevAssetCategories = []string{
	"tiles",
	"terrains",
	"room_shells",
	"props",
	"containers",
	"devices",
}

func isAllowedAssetCategory(cat string) bool {
	for _, c := range allowedDevAssetCategories {
		if c == cat {
			return true
		}
	}
	return false
}

func (s *Server) handleDevRoomShells(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	gd := s.currentGameData()
	shells := make([]config.RoomShellDef, 0, len(gd.RoomShells))
	for _, sh := range gd.RoomShells {
		if sh != nil {
			shells = append(shells, *sh)
		}
	}
	sort.Slice(shells, func(i, j int) bool {
		return shells[i].ShellID < shells[j].ShellID
	})
	writeJSON(w, http.StatusOK, protocol.DevRoomShellsListResponse{Shells: shells})
}

func (s *Server) handleDevRoomShellDispatch(w http.ResponseWriter, r *http.Request) {
	adminUser, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	shellID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/dev/room-shells/"), "/")
	if shellID == "" || strings.Contains(shellID, "/") || strings.Contains(shellID, `\`) || strings.Contains(shellID, "..") || !devRoomShellIDRe.MatchString(shellID) {
		writeError(w, http.StatusBadRequest, "非法的 shellId（仅允许小写字母、数字与下划线）")
		return
	}

	gd := s.currentGameData()
	targetPath := filepath.Join(gd.DataDir, "room_shells", shellID+".json")

	switch r.Method {
	case http.MethodGet:
		sh := gd.RoomShellsByID[shellID]
		if sh == nil {
			writeError(w, http.StatusNotFound, "房间壳不存在")
			return
		}
		writeJSON(w, http.StatusOK, sh)

	case http.MethodPut:
		var incoming config.RoomShellDef
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			writeError(w, http.StatusBadRequest, "请求 JSON 无效")
			return
		}
		if incoming.ShellID != shellID {
			writeError(w, http.StatusBadRequest, "shellId 与 URL 不一致")
			return
		}
		if err := config.ValidateRoomShell(&incoming); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		next, err := s.commitDevDataChange([]string{targetPath}, func(cur *config.GameData) error {
			return config.SaveRoomShell(cur.DataDir, &incoming)
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		saved := next.RoomShellsByID[shellID]
		if saved == nil {
			saved = &incoming
		}
		s.recordAdminAudit(r, adminUser, "dev.room_shell.save", shellID, nil, "ok")
		writeJSON(w, http.StatusOK, protocol.DevRoomShellSaveResponse{
			OK:      true,
			ShellID: shellID,
			Shell:   saved,
		})

	case http.MethodDelete:
		if gd.RoomShellsByID[shellID] == nil {
			writeError(w, http.StatusNotFound, "房间壳不存在")
			return
		}
		var refs []string
		for _, tmpl := range gd.MapTemplates {
			for _, rf := range tmpl.RoomFrames {
				if rf.ShellID == shellID {
					refs = append(refs, tmpl.TemplateID+":"+rf.ID)
				}
			}
		}
		sort.Strings(refs)
		if len(refs) > 0 {
			writeJSON(w, http.StatusConflict, protocol.DevRoomShellDeleteConflictResponse{
				Error:        "该房间壳已被地图模板引用，无法删除",
				ReferencedBy: refs,
			})
			return
		}
		if _, err := s.commitDevDataChange([]string{targetPath}, func(cur *config.GameData) error {
			if err := os.Remove(filepath.Join(cur.DataDir, "room_shells", shellID+".json")); err != nil {
				return err
			}
			return nil
		}); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.recordAdminAudit(r, adminUser, "dev.room_shell.delete", shellID, nil, "ok")
		writeJSON(w, http.StatusOK, protocol.DevRoomShellDeleteResponse{Deleted: shellID})

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}

func (s *Server) handleDevAssetsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	filterCat := strings.TrimSpace(r.URL.Query().Get("category"))
	cats := allowedDevAssetCategories
	if filterCat != "" {
		if !isAllowedAssetCategory(filterCat) {
			writeError(w, http.StatusBadRequest, "不支持的资产分类")
			return
		}
		cats = []string{filterCat}
	}

	assets := make([]protocol.DevAssetEntry, 0, 128)
	if s.WebDir != "" {
		for _, cat := range cats {
			dir := filepath.Join(s.WebDir, "assets", cat)
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, ent := range entries {
				if ent.IsDir() {
					continue
				}
				name := ent.Name()
				if !strings.HasSuffix(strings.ToLower(name), ".png") {
					continue
				}
				info, err := ent.Info()
				if err != nil {
					continue
				}
				assets = append(assets, protocol.DevAssetEntry{
					Path:      "/assets/" + cat + "/" + name,
					Category:  cat,
					Name:      name,
					SizeBytes: info.Size(),
				})
			}
		}
	}
	sort.Slice(assets, func(i, j int) bool {
		if assets[i].Category != assets[j].Category {
			return assets[i].Category < assets[j].Category
		}
		return assets[i].Name < assets[j].Name
	})
	writeJSON(w, http.StatusOK, protocol.DevAssetsListResponse{Assets: assets})
}
