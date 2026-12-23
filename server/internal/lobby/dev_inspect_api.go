package lobby

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"dts2d/internal/engine"
	"dts2d/internal/protocol"
)

var (
	inspectTemplateIDPattern = regexp.MustCompile(`^[a-z0-9_]+$`)
	inspectPNGMagic          = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
)

const inspectMaxScreenshotBytes = 12 << 20 // 12 MiB JSON body cap

func (s *Server) inspectShotsDir() string {
	if s != nil && strings.TrimSpace(s.InspectShotsDir) != "" {
		return filepath.Clean(s.InspectShotsDir)
	}
	gd := s.currentGameData()
	if gd != nil && gd.DataDir != "" {
		if absData, err := filepath.Abs(gd.DataDir); err == nil {
			// <repo>/server/data -> <repo>/scratch/inspect_shots
			return filepath.Join(filepath.Dir(filepath.Dir(absData)), "scratch", "inspect_shots")
		}
	}
	return filepath.Join("scratch", "inspect_shots")
}

func (s *Server) inspectShotPath(templateID, variant string) string {
	base := s.inspectShotsDir()
	return filepath.Join(base, fmt.Sprintf("%s_%s.png", templateID, variant))
}

func (s *Server) resolveInspectRoom(r *http.Request) *engine.Room {
	if s == nil || s.Rooms == nil {
		return nil
	}
	roomID := strings.TrimSpace(r.URL.Query().Get("room"))
	if roomID != "" {
		if rm, ok := s.Rooms.GetRoom(roomID); ok && rm != nil {
			return rm
		}
		return nil
	}
	return s.Rooms.DefaultRoom()
}

func toProtocolAuditSummary(rep engine.InspectAuditReport) protocol.DevInspectAuditSummary {
	issues := make([]protocol.DevInspectAuditIssue, 0, len(rep.Issues))
	for _, is := range rep.Issues {
		issues = append(issues, protocol.DevInspectAuditIssue{
			Severity: is.Severity,
			Code:     is.Code,
			EntityID: is.EntityID,
			Message:  is.Message,
			X:        is.X,
			Y:        is.Y,
		})
	}
	return protocol.DevInspectAuditSummary{
		Walls:        rep.Walls,
		BakedWalls:   rep.BakedWalls,
		Covers:       rep.Covers,
		Pillars:      rep.Pillars,
		Trees:        rep.Trees,
		Bushes:       rep.Bushes,
		Canopies:     rep.Canopies,
		TerrainZones: rep.TerrainZones,
		Containers:   rep.Containers,
		Doors:        rep.Doors,
		Devices:      rep.Devices,
		GroundItems:  rep.GroundItems,
		HiddenItems:  rep.HiddenItems,
		NPCs:         rep.NPCs,
		Issues:       issues,
	}
}

func (s *Server) handleDevInspectMaps(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rm := s.resolveInspectRoom(r)
	if rm == nil {
		writeError(w, http.StatusNotFound, "目标房间不存在")
		return
	}
	gd := s.currentGameData()
	list := make([]protocol.DevInspectMapSummary, 0, len(gd.MapTemplates))
	for _, tmpl := range gd.MapTemplates {
		if tmpl == nil {
			continue
		}
		snap, audit, _, liveInRoom, ok := rm.BuildFullZoneInspectSnapshot(tmpl.TemplateID)
		if !ok {
			continue
		}
		list = append(list, protocol.DevInspectMapSummary{
			TemplateID:      tmpl.TemplateID,
			SlotID:          tmpl.SlotID,
			BranchID:        tmpl.BranchID,
			Name:            tmpl.Name,
			BiomeID:         tmpl.BiomeID,
			IsIndoor:        tmpl.IsIndoor,
			WeatherExposure: tmpl.WeatherExposure,
			LiveInRoom:      liveInRoom,
			Obstacles:       len(snap.Obstacles),
			BakedWalls:      audit.BakedWalls,
			TerrainZones:    audit.TerrainZones,
			Containers:      audit.Containers,
			Doors:           audit.Doors,
			Devices:         audit.Devices,
			IssueCount:      len(audit.Issues),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].SlotID != list[j].SlotID {
			return list[i].SlotID < list[j].SlotID
		}
		return list[i].BranchID < list[j].BranchID
	})
	writeJSON(w, http.StatusOK, protocol.DevInspectMapsResponse{
		RoomID: rm.ID,
		Maps:   list,
	})
}

func (s *Server) handleDevInspectMapDispatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/dev/inspect/map/"), "/")
	if rest == "" || strings.Contains(rest, "..") {
		writeError(w, http.StatusBadRequest, "非法的 templateId")
		return
	}
	parts := strings.Split(rest, "/")
	tid := parts[0]
	if !inspectTemplateIDPattern.MatchString(tid) {
		writeError(w, http.StatusBadRequest, "非法的 templateId")
		return
	}
	if len(parts) == 2 && parts[1] == "screenshot" {
		s.handleDevInspectScreenshot(w, r, tid)
		return
	}
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	rm := s.resolveInspectRoom(r)
	if rm == nil {
		writeError(w, http.StatusNotFound, "目标房间不存在")
		return
	}
	snap, audit, tmpl, _, ok := rm.BuildFullZoneInspectSnapshot(tid)
	if !ok {
		writeError(w, http.StatusNotFound, "地图模板不存在")
		return
	}
	_, errClean := os.Stat(s.inspectShotPath(tid, "clean"))
	_, errOverlay := os.Stat(s.inspectShotPath(tid, "overlay"))
	writeJSON(w, http.StatusOK, protocol.DevInspectMapResponse{
		RoomID:          rm.ID,
		Template:        tmpl,
		Snapshot:        snap,
		Audit:           toProtocolAuditSummary(audit),
		HasSavedClean:   errClean == nil,
		HasSavedOverlay: errOverlay == nil,
	})
}

func (s *Server) handleDevInspectScreenshot(w http.ResponseWriter, r *http.Request, tid string) {
	gd := s.currentGameData()
	if gd == nil || gd.MapTemplatesByID[tid] == nil {
		writeError(w, http.StatusNotFound, "地图模板不存在")
		return
	}
	switch r.Method {
	case http.MethodGet:
		variant := strings.TrimSpace(r.URL.Query().Get("variant"))
		if variant == "" {
			variant = "overlay"
		}
		if variant != "clean" && variant != "overlay" {
			writeError(w, http.StatusBadRequest, "variant 必须为 clean 或 overlay")
			return
		}
		p := s.inspectShotPath(tid, variant)
		raw, err := os.ReadFile(p)
		if err != nil {
			writeError(w, http.StatusNotFound, "截图尚未生成")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(raw)
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, inspectMaxScreenshotBytes)
		var req protocol.DevInspectScreenshotRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "截图请求体无效或超过 12MB 限制")
			return
		}
		variant := strings.TrimSpace(req.Variant)
		if variant != "clean" && variant != "overlay" {
			writeError(w, http.StatusBadRequest, "variant 必须为 clean 或 overlay")
			return
		}
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(req.DataURL, prefix) {
			writeError(w, http.StatusBadRequest, "dataUrl 必须以 data:image/png;base64, 开头")
			return
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(req.DataURL, prefix))
		if err != nil || len(raw) < len(inspectPNGMagic) || !bytes.Equal(raw[:len(inspectPNGMagic)], inspectPNGMagic) {
			writeError(w, http.StatusBadRequest, "非法的 PNG 图像数据")
			return
		}
		baseDir := s.inspectShotsDir()
		if err := os.MkdirAll(baseDir, 0o755); err != nil {
			writeError(w, http.StatusInternalServerError, "创建截图目录失败")
			return
		}
		dest := s.inspectShotPath(tid, variant)
		tmp := dest + ".tmp"
		if err := os.WriteFile(tmp, raw, 0o644); err != nil {
			writeError(w, http.StatusInternalServerError, "写入临时截图失败")
			return
		}
		if err := os.Rename(tmp, dest); err != nil {
			_ = os.Remove(tmp)
			writeError(w, http.StatusInternalServerError, "保存截图失败")
			return
		}
		writeJSON(w, http.StatusOK, protocol.DevInspectScreenshotResponse{
			OK:         true,
			TemplateID: tid,
			Variant:    variant,
			Path:       filepath.ToSlash(filepath.Join("scratch", "inspect_shots", fmt.Sprintf("%s_%s.png", tid, variant))),
			Bytes:      len(raw),
		})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}
