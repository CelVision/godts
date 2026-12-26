package protocol

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func parseTSInterfaces(t *testing.T, src string) map[string]map[string]bool {
	t.Helper()
	out := make(map[string]map[string]bool)
	lines := strings.Split(src, "\n")
	ifaceStart := regexp.MustCompile(`^export\s+interface\s+([A-Za-z0-9_]+)\s*\{`)
	fieldLine := regexp.MustCompile(`^\s*([A-Za-z0-9_]+)\??\s*:`)

	var curName string
	var curFields map[string]bool
	depth := 0
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if curName == "" {
			if m := ifaceStart.FindStringSubmatch(line); len(m) == 2 {
				curName = m[1]
				curFields = make(map[string]bool)
				depth = strings.Count(line, "{") - strings.Count(line, "}")
				if depth <= 0 {
					out[curName] = curFields
					curName = ""
					curFields = nil
					depth = 0
				}
			}
			continue
		}

		// Collect top-level interface properties (depth == 1) before adjusting brace depth
		if depth == 1 {
			if fm := fieldLine.FindStringSubmatch(line); len(fm) == 2 {
				curFields[fm[1]] = true
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			out[curName] = curFields
			curName = ""
			curFields = nil
			depth = 0
		}
	}
	return out
}

func goJSONFields(t *testing.T, sample any) []string {
	t.Helper()
	rt := reflect.TypeOf(sample)
	if rt.Kind() == reflect.Ptr {
		rt = rt.Elem()
	}
	var fields []string
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			fields = append(fields, goJSONFields(t, reflect.New(sf.Type).Interface())...)
			continue
		}
		tag := sf.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}

func TestProtocolGoTSContract(t *testing.T) {
	tsPath := filepath.Join("..", "..", "..", "client", "src", "game", "types.ts")
	raw, err := os.ReadFile(tsPath)
	if err != nil {
		t.Fatalf("read %s: %v", tsPath, err)
	}
	tsInterfaces := parseTSInterfaces(t, string(raw))

	pairs := []struct {
		goType any
		tsName string
	}{
		{EquipSlotView{}, "EquipSlotView"},
		{ActorView{}, "ActorView"},
		{MapListEntry{}, "MapListEntry"},
		{GroundItemView{}, "GroundItemView"},
		{TrapView{}, "TrapView"},
		{RadarMarkerView{}, "RadarMarkerView"},
		{RadarColumnView{}, "RadarColumnView"},
		{RadarMapRowView{}, "RadarMapRowView"},
		{RadarReportView{}, "RadarReportView"},
		{ChestView{}, "ChestView"},
		{CorpseView{}, "CorpseView"},
		{ObstacleView{}, "ObstacleView"},
		{SceneryView{}, "SceneryView"},
		{ProjectileView{}, "ProjectileView"},
		{MineView{}, "MineView"},
		{SlashView{}, "SlashView"},
		{SmokeView{}, "SmokeView"},
		{SoundPingView{}, "SoundPingView"},
		{CombatFloatView{}, "CombatFloatView"},
		{SpeechEvent{}, "SpeechEvent"},
		{BagItemView{}, "BagItemView"},
		{MatchEndingView{}, "MatchEndingView"},
		{EventStoryView{}, "EventStoryView"},
		{ItemPromptView{}, "ItemPromptView"},
		{WorldSnapshot{}, "WorldSnapshot"},
		{TeammateView{}, "TeammateView"},
		{LogEventPayload{}, "LogEntry"},
		{BuyItemPayload{}, "BuyItemPayload"},
		{LeaderboardEntryView{}, "LeaderboardEntry"},
		{LeaderboardResponse{}, "RankResponse"},
		{CombatMathConstants{}, "CombatMathConstants"},
		{RegisterChallengeResponse{}, "RegisterChallengeResponse"},
		{RoomGambleTargetStat{}, "RoomGambleTargetStat"},
		{RoomGambleSummary{}, "RoomGambleSummary"},
		{RoomGambleRequest{}, "RoomGambleRequest"},
		{RoomGambleResponse{}, "RoomGambleResponse"},
		{RoomSponsorRequest{}, "RoomSponsorRequest"},
		{RoomSponsorResponse{}, "RoomSponsorResponse"},
	}

	for _, pair := range pairs {
		tsFields, ok := tsInterfaces[pair.tsName]
		if !ok {
			t.Fatalf("missing TypeScript interface %q in client/src/game/types.ts", pair.tsName)
		}
		for _, fieldName := range goJSONFields(t, pair.goType) {
			if !tsFields[fieldName] {
				t.Errorf("contract drift: Go %T json field %q missing from TypeScript interface %s", pair.goType, fieldName, pair.tsName)
			}
		}
	}
}

func TestAdminProtocolGoTSContract(t *testing.T) {
	tsPath := filepath.Join("..", "..", "..", "client", "src", "admin", "types.ts")
	raw, err := os.ReadFile(tsPath)
	if err != nil {
		t.Fatalf("read %s: %v", tsPath, err)
	}
	tsInterfaces := parseTSInterfaces(t, string(raw))

	pairs := []struct {
		goType any
		tsName string
	}{
		{AdminAuthStatusResponse{}, "AdminAuthStatusResponse"},
		{AdminAuthLoginResponse[any]{}, "AdminAuthLoginResponse"},
		{AdminAuthMeResponse[any]{}, "AdminAuthMeResponse"},
		{AdminDbColumnInfo{}, "AdminDbColumnInfo"},
		{AdminDbTableSummary{}, "AdminDbTableSummary"},
		{AdminDbTablesResponse{}, "AdminDbTablesResponse"},
		{AdminDbTableRowsResponse{}, "AdminDbTableRowsResponse"},
		{AdminDbQueryResponse{}, "AdminDbQueryResponse"},
		{AdminConfigFileSummary{}, "AdminConfigFileSummary"},
		{AdminConfigsListResponse{}, "AdminConfigsListResponse"},
		{AdminConfigFileContentResponse{}, "AdminConfigFileContentResponse"},
		{AdminConfigSaveResponse{}, "AdminConfigSaveResponse"},
		{AdminConfigRefItem{}, "AdminConfigRefItem"},
		{AdminConfigRefNpc{}, "AdminConfigRefNpc"},
		{AdminConfigRefMap{}, "AdminConfigRefMap"},
		{AdminConfigRefSkill{}, "AdminConfigRefSkill"},
		{AdminConfigRefsResponse{}, "AdminConfigRefsResponse"},
		{AdminAuditListResponse[any]{}, "AdminAuditListResponse"},
		{AdminUserCreditsResponse[any]{}, "AdminUserCreditsResponse"},
		{DevInspectMapSummary{}, "DevInspectMapSummary"},
		{DevInspectMapsResponse{}, "DevInspectMapsResponse"},
		{DevInspectAuditIssue{}, "DevInspectAuditIssue"},
		{DevInspectAuditSummary{}, "DevInspectAuditSummary"},
		{DevInspectMapResponse{}, "DevInspectMapResponse"},
		{DevInspectScreenshotRequest{}, "DevInspectScreenshotRequest"},
		{DevInspectScreenshotResponse{}, "DevInspectScreenshotResponse"},
		{DevRoomShellsListResponse{}, "DevRoomShellsListResponse"},
		{DevRoomShellSaveResponse{}, "DevRoomShellSaveResponse"},
		{DevRoomShellDeleteResponse{}, "DevRoomShellDeleteResponse"},
		{DevRoomShellDeleteConflictResponse{}, "DevRoomShellDeleteConflictResponse"},
		{DevAssetEntry{}, "DevAssetEntry"},
		{DevAssetsListResponse{}, "DevAssetsListResponse"},
		{DevPrefabAtomSummary{}, "DevPrefabAtomSummary"},
		{DevPrefabRoomSummary{}, "DevPrefabRoomSummary"},
		{DevPrefabBuildingSummary{}, "DevPrefabBuildingSummary"},
		{DevPrefabsResponse{}, "DevPrefabsResponse"},
	}

	for _, pair := range pairs {
		tsFields, ok := tsInterfaces[pair.tsName]
		if !ok {
			t.Fatalf("missing TypeScript interface %q in client/src/admin/types.ts", pair.tsName)
		}
		for _, fieldName := range goJSONFields(t, pair.goType) {
			if !tsFields[fieldName] {
				t.Errorf("admin contract drift: Go %T json field %q missing from TypeScript interface %s", pair.goType, fieldName, pair.tsName)
			}
		}
	}
}
