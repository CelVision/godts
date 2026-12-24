package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
)

func TestNormalQuickModeIsolationAndEntryPreRollFlow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rooms := engine.NewRoomManager(ctx, gd, nil)
	srv := lobby.NewServer(gd, nil, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	// 1. room-1 defaults to permanent 35-map standard big room (30-min restriction)
	rm1, _ := rooms.GetRoom("room-1")
	if !rm1.Permanent || rm1.Mode != "standard" || rm1.Sim.MatchSnapshot().Rules.RestrictIntervalSec != 1800.0 || len(rm1.Sim.ActiveMapIDs()) != 35 {
		t.Fatalf("expected room-1 permanent 35-map standard mode 1800s, got perm=%v mode=%q maps=%d interval=%v",
			rm1.Permanent, rm1.Mode, len(rm1.Sim.ActiveMapIDs()), rm1.Sim.MatchSnapshot().Rules.RestrictIntervalSec)
	}

	// Verify player/quick small room still runs 11 maps with Map 0 & Map 33 initially restricted
	rmQuick, err := rooms.CreateRoom("小房间测试", "quick", "tester")
	if err != nil {
		t.Fatalf("CreateRoom quick failed: %v", err)
	}
	quickPrevRec := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/rooms/"+rmQuick.ID+"/entry-prepare", "", map[string]any{"gender": "f"})
	if quickPrevRec.Code != http.StatusOK {
		t.Fatalf("quick entry-prepare expected 200, got %d", quickPrevRec.Code)
	}
	var quickPrev engine.EntryRoomPreviewDTO
	_ = json.Unmarshal(quickPrevRec.Body.Bytes(), &quickPrev)
	if len(quickPrev.Maps) != 11 {
		t.Fatalf("expected quick small room to have 11 maps, got %d", len(quickPrev.Maps))
	}
	for _, m := range quickPrev.Maps {
		if (m.ID == 0 || m.ID == 33) && !m.Restricted {
			t.Fatalf("expected quick small room Map %d to start restricted", m.ID)
		}
	}

	// 2. Standard room entry prepare returns server pre-rolled weapon + starter gear + 35-map list with Map 0 restricted
	prepRec := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/rooms/room-1/entry-prepare", "", map[string]any{
		"gender": "m",
	})
	if prepRec.Code != http.StatusOK {
		t.Fatalf("entry-prepare expected 200, got %d: %s", prepRec.Code, prepRec.Body.String())
	}
	var preview engine.EntryRoomPreviewDTO
	if err := json.Unmarshal(prepRec.Body.Bytes(), &preview); err != nil {
		t.Fatalf("decode preview failed: %v", err)
	}
	if preview.Ticket.TicketID == "" || preview.Ticket.Weapon.Name == "" || preview.Ticket.Body.Name != "男生校服" || len(preview.Ticket.Bag) != 3 {
		t.Fatalf("unexpected pre-rolled ticket: %+v", preview.Ticket)
	}

	var openMapID int
	foundRestrictedMap0 := false
	foundOpenMap33 := false
	for _, m := range preview.Maps {
		if m.ID == 0 {
			if !m.Restricted {
				t.Fatalf("expected Map 0 (无月之影) to start restricted")
			}
			foundRestrictedMap0 = true
		} else if m.ID == 33 {
			if m.Restricted {
				t.Fatalf("expected Map 33 (雏菊之丘) to start open in 35-map standard mode")
			}
			foundOpenMap33 = true
		} else if !m.Restricted && m.ID != 34 && openMapID == 0 {
			openMapID = m.ID
		}
	}
	if !foundRestrictedMap0 || !foundOpenMap33 || openMapID == 0 {
		t.Fatalf("expected restricted Map 0, open Map 33, and open spawn map in standard mode, got %d maps", len(preview.Maps))
	}

	// 3. Connect via WS with &club=3 in standard mode -> pre-selected club MUST be ignored, spawning ClubID == 0 ("无社团")
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=validTester&avatar=m_2.gif&club=3&ticketId=" + preview.Ticket.TicketID + "&spawnMapId=" + strconv.Itoa(openMapID)
	c1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	defer c1.CloseNow()
	c1.SetReadLimit(testSnapshotLimit)

	// Verify welcome includes roomMode=standard and initial snapshot places actor in an open non-0 map with ClubID=0
	var snap protocol.WorldSnapshot
	gotSnap := false
	for i := 0; i < 16; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			t.Fatalf("ws read failed: %v", err)
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) != nil {
			continue
		}
		if env.Type == "snapshot" {
			_ = json.Unmarshal(env.Payload, &snap)
			gotSnap = true
			break
		}
	}
	if !gotSnap || snap.MapID != openMapID || snap.RoomMode != "standard" || snap.Self.ClubID != 0 || snap.Self.ClubName != "无社团" {
		t.Fatalf("expected standard mode open spawn map=%d with club 0 (无社团), got map=%d mode=%q club=%d name=%q", openMapID, snap.MapID, snap.RoomMode, snap.Self.ClubID, snap.Self.ClubName)
	}
	if snap.Self.WeaponName != preview.Ticket.Weapon.Name {
		t.Fatalf("expected pre-rolled starter weapon %q applied on join, got %q", preview.Ticket.Weapon.Name, snap.Self.WeaponName)
	}

	// 4. Attach base club 3 via in-game "select_club" WS command -> succeeds and adds +50 WC proficiency
	selCmd, _ := json.Marshal(map[string]any{"type": "select_club", "payload": map[string]any{"clubId": 3}})
	_ = c1.Write(ctx, websocket.MessageText, selCmd)
	time.Sleep(120 * time.Millisecond)

	var snapSelected protocol.WorldSnapshot
	for i := 0; i < 10; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			break
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) == nil && env.Type == "snapshot" {
			_ = json.Unmarshal(env.Payload, &snapSelected)
		}
	}
	if snapSelected.Self.ClubID != 3 || snapSelected.Self.ClubName != "灌篮高手" || snapSelected.Self.Proficiencies["WC"] != 50 {
		t.Fatalf("expected select_club(3) -> club=3 (灌篮高手) with WC=50, got club=%d name=%q WC=%d",
			snapSelected.Self.ClubID, snapSelected.Self.ClubName, snapSelected.Self.Proficiencies["WC"])
	}

	// 5. Repeat select_club(1) AND developer cheats (switch_club etc.) in quick room -> verify server rejects/ignores them
	for _, devCmd := range []map[string]any{
		{"type": "select_club", "payload": map[string]any{"clubId": 1}},
		{"type": "switch_club", "payload": map[string]any{"clubId": 1}},
		{"type": "toggle_talent"},
		{"type": "demo_inflict"},
		{"type": "advance_restrict"},
		{"type": "respawn_bots"},
	} {
		b, _ := json.Marshal(devCmd)
		_ = c1.Write(ctx, websocket.MessageText, b)
	}
	time.Sleep(120 * time.Millisecond)

	var snapAfter protocol.WorldSnapshot
	for i := 0; i < 10; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			break
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) == nil && env.Type == "snapshot" {
			_ = json.Unmarshal(env.Payload, &snapAfter)
		}
	}
	if snapAfter.Self.ClubID != 3 || snapAfter.Self.UnbrokenTalent || snapAfter.Self.Injuries != "" || snapAfter.RestrictStage != 0 {
		t.Fatalf("expected dev cheats & duplicate select_club ignored in normal quick room, got club=%d talent=%v inj=%q stage=%d",
			snapAfter.Self.ClubID, snapAfter.Self.UnbrokenTalent, snapAfter.Self.Injuries, snapAfter.RestrictStage)
	}

	// 5. Audio catalog config endpoint exposes bgmlist/bgmbook/defaultVolume
	audioRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/config/audio", "", nil)
	if audioRec.Code != http.StatusOK {
		t.Fatalf("expected /api/config/audio 200, got %d", audioRec.Code)
	}
	var audioCfg config.AudioCatalog
	if err := json.Unmarshal(audioRec.Body.Bytes(), &audioCfg); err != nil {
		t.Fatalf("decode audio config failed: %v", err)
	}
	if audioCfg.DefaultVolume != 20 || len(audioCfg.BGMList) < 20 || len(audioCfg.BGMBook["besynthed"]) == 0 {
		t.Fatalf("unexpected audio catalog: %+v", audioCfg)
	}

	// 6. Live room maps endpoint exposes 35 maps with gridCoord, restricted Map 0, and nextRestricted batch
	mapsRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/rooms/room-1/maps", "", nil)
	if mapsRec.Code != http.StatusOK {
		t.Fatalf("expected /api/rooms/room-1/maps 200, got %d: %s", mapsRec.Code, mapsRec.Body.String())
	}
	if strings.Contains(mapsRec.Body.String(), "playerCount") {
		t.Fatalf("public /api/rooms/room-1/maps must not expose per-map playerCount: %s", mapsRec.Body.String())
	}
	var mapsResp struct {
		Maps []protocol.MapListEntry `json:"maps"`
	}
	if err := json.Unmarshal(mapsRec.Body.Bytes(), &mapsResp); err != nil {
		t.Fatalf("decode /api/rooms/room-1/maps failed: %v", err)
	}
	if len(mapsResp.Maps) != 35 {
		t.Fatalf("expected 35 maps from /api/rooms/room-1/maps, got %d", len(mapsResp.Maps))
	}
	nextCnt := 0
	for _, m := range mapsResp.Maps {
		if m.GridCoord == "" {
			t.Fatalf("map %d (%s) missing gridCoord", m.ID, m.Name)
		}
		if m.ID == 0 && !m.Restricted {
			t.Fatalf("expected Map 0 restricted")
		}
		if m.NextRestricted {
			nextCnt++
		}
	}
	if nextCnt != 3 {
		t.Fatalf("expected 3 nextRestricted maps for room-1 standard mode, got %d", nextCnt)
	}
}
