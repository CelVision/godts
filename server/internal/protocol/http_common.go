package protocol

import "dts2d/internal/config"

// ErrorResponse is the standard HTTP error payload returned by lobby endpoints.
type ErrorResponse struct {
	Error string `json:"error"`
}

// EntryClosedResponse reports that entry into a room is closed or forbidden.
type EntryClosedResponse[R any] struct {
	Error       string `json:"error"`
	EntryClosed bool   `json:"entryClosed"`
	Room        *R     `json:"room,omitempty"`
}

// HealthzResponse reports live server health and tick telemetry.
type HealthzResponse struct {
	Status    string  `json:"status"`
	TickRate  int     `json:"tickRate"`
	Tick      uint64  `json:"tick"`
	MapSize   float64 `json:"mapSize"`
	RoomCount int     `json:"roomCount"`
}

// ClosedResponse confirms that a small room was closed.
type ClosedResponse struct {
	Closed string `json:"closed"`
}

// DeletedResponse confirms deletion of an identified entity.
type DeletedResponse[ID any] struct {
	Deleted ID `json:"deleted"`
}

// LeftResponse confirms whether a player session left a room.
type LeftResponse struct {
	Left bool `json:"left"`
}

// WelcomePayload is the initial WebSocket handshake payload after connection acceptance.
type WelcomePayload struct {
	ActorID      uint64                   `json:"actorId"`
	RoomID       string                   `json:"roomId"`
	RoomName     string                   `json:"roomName"`
	RoomMode     string                   `json:"roomMode"`
	SessionToken string                   `json:"sessionToken"`
	Resumed      bool                     `json:"resumed"`
	Clubs        config.ClubsBase6Catalog `json:"clubs"`
	Audio        config.AudioCatalog      `json:"audio"`
}

// PongPayload is the WebSocket latency ping reply.
type PongPayload struct {
	ClientTimeMs int64  `json:"clientTimeMs"`
	ServerTick   uint64 `json:"serverTick"`
	ServerTimeMs int64  `json:"serverTimeMs"`
}
