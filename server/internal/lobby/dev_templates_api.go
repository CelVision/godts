package lobby

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"sort"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

type devTemplateSummary struct {
	TemplateID      string  `json:"templateId"`
	SlotID          int     `json:"slotId"`
	BranchID        int     `json:"branchId"`
	Name            string  `json:"name"`
	BiomeID         string  `json:"biomeId"`
	IsIndoor        bool    `json:"isIndoor"`
	WeatherExposure float64 `json:"weatherExposure"`
	Obstacles       int     `json:"obstacles"`
	TerrainZones    int     `json:"terrainZones"`
	Devices         int     `json:"devices"`
	Containers      int     `json:"containers"`
	NeedsAuthoring  bool    `json:"needsAuthoring,omitempty"`
	SchemaVersion   int     `json:"schemaVersion,omitempty"`
	RoomFrames      int     `json:"roomFrames,omitempty"`
	Buildings       int     `json:"buildings,omitempty"`
	OutdoorEntities int     `json:"outdoorEntities,omitempty"`
	ZoneRegions     int     `json:"zoneRegions,omitempty"`
}

type devTemplatesListResp struct {
	Templates []devTemplateSummary `json:"templates"`
}

type devTemplateSaveResp struct {
	OK         bool   `json:"ok"`
	TemplateID string `json:"templateId"`
}

func (s *Server) handleDevTemplates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	gd := s.currentGameData()
	list := make([]devTemplateSummary, 0, len(gd.MapTemplates))
	for _, t := range gd.MapTemplates {
		list = append(list, devTemplateSummary{
			TemplateID:      t.TemplateID,
			SlotID:          t.SlotID,
			BranchID:        t.BranchID,
			Name:            t.Name,
			BiomeID:         t.BiomeID,
			IsIndoor:        t.IsIndoor,
			WeatherExposure: t.WeatherExposure,
			Obstacles:       len(t.Spatial.Obstacles),
			TerrainZones:    len(t.Spatial.TerrainZones),
			Devices:         len(t.Devices),
			Containers:      len(t.Containers),
			NeedsAuthoring:  t.NeedsAuthoring,
			SchemaVersion:   t.SchemaVersion,
			RoomFrames:      len(t.RoomFrames),
			Buildings:       len(t.Buildings),
			OutdoorEntities: len(t.OutdoorEntities),
			ZoneRegions:     len(t.ZoneRegions),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].SlotID != list[j].SlotID {
			return list[i].SlotID < list[j].SlotID
		}
		return list[i].BranchID < list[j].BranchID
	})
	writeJSON(w, http.StatusOK, devTemplatesListResp{Templates: list})
}

func (s *Server) handleDevTemplateDispatch(w http.ResponseWriter, r *http.Request) {
	adminUser, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	tid := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/dev/templates/"), "/")
	if tid == "" || strings.Contains(tid, "/") || strings.Contains(tid, "..") {
		writeError(w, http.StatusBadRequest, "非法的 templateId")
		return
	}
	gd := s.currentGameData()
	cur := gd.MapTemplatesByID[tid]

	switch r.Method {
	case http.MethodGet:
		if cur == nil {
			writeError(w, http.StatusNotFound, "模板不存在")
			return
		}
		writeJSON(w, http.StatusOK, cur)
	case http.MethodPut:
		var incoming config.MapTemplate
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			writeError(w, http.StatusBadRequest, "请求 JSON 无效")
			return
		}
		if incoming.TemplateID != tid {
			writeError(w, http.StatusBadRequest, "templateId 与 URL 不一致")
			return
		}
		if err := config.ValidateMapTemplate(&incoming); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		outPath := filepath.Join(gd.DataDir, "map_templates", tid+".json")
		if _, err := s.commitDevDataChange([]string{outPath}, func(cur *config.GameData) error {
			return config.SaveMapTemplate(cur.DataDir, cur, &incoming)
		}); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.recordAdminAudit(r, adminUser, "dev.template.save", tid, nil, "ok")
		writeJSON(w, http.StatusOK, devTemplateSaveResp{OK: true, TemplateID: tid})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
	}
}

func (s *Server) handleDevPrefabs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	gd := s.currentGameData()
	resp := protocol.DevPrefabsResponse{
		Atoms:     []protocol.DevPrefabAtomSummary{},
		Rooms:     []protocol.DevPrefabRoomSummary{},
		Buildings: []protocol.DevPrefabBuildingSummary{},
	}
	if gd != nil && gd.Prefabs != nil {
		for _, a := range gd.Prefabs.Atoms {
			if a == nil {
				continue
			}
			resp.Atoms = append(resp.Atoms, protocol.DevPrefabAtomSummary{
				AtomID:   a.AtomID,
				Name:     a.Name,
				Category: a.Category,
				WorldW:   a.WorldW,
				WorldH:   a.WorldH,
				Layer:    a.Visual.Layer,
				Asset:    a.Visual.Asset,
			})
		}
		sort.Slice(resp.Atoms, func(i, j int) bool { return resp.Atoms[i].AtomID < resp.Atoms[j].AtomID })

		for _, rm := range gd.Prefabs.Rooms {
			if rm == nil {
				continue
			}
			resp.Rooms = append(resp.Rooms, protocol.DevPrefabRoomSummary{
				RoomID: rm.RoomID,
				Name:   rm.Name,
				GridW:  rm.GridW,
				GridH:  rm.GridH,
				Parts:  len(rm.Parts),
			})
		}
		sort.Slice(resp.Rooms, func(i, j int) bool { return resp.Rooms[i].RoomID < resp.Rooms[j].RoomID })

		for _, b := range gd.Prefabs.Buildings {
			if b == nil {
				continue
			}
			resp.Buildings = append(resp.Buildings, protocol.DevPrefabBuildingSummary{
				BuildingID:  b.BuildingID,
				Name:        b.Name,
				WorldW:      b.WorldW,
				WorldH:      b.WorldH,
				Rooms:       len(b.Rooms),
				SkinEnabled: b.BuildingSkin.Enabled,
				SkinAsset:   b.BuildingSkin.Asset,
				IoUScore:    b.BuildingSkin.IoUScore,
			})
		}
		sort.Slice(resp.Buildings, func(i, j int) bool { return resp.Buildings[i].BuildingID < resp.Buildings[j].BuildingID })
	}
	writeJSON(w, http.StatusOK, resp)
}
