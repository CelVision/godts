package protocol

import (
	"time"

	"dts2d/internal/config"
)

// AdminAuthStatusResponse serves GET /api/admin/auth/status.
type AdminAuthStatusResponse struct {
	AccessKeyRequired bool   `json:"accessKeyRequired"`
	AdminAddrMode     string `json:"adminAddrMode"`
}

// AdminAuthLoginResponse serves POST /api/admin/auth/login.
type AdminAuthLoginResponse[U any] struct {
	Token             string    `json:"token"`
	ExpiresAt         time.Time `json:"expiresAt"`
	User              U         `json:"user"`
	AccessKeyRequired bool      `json:"accessKeyRequired"`
}

// AdminAuthMeResponse serves GET /api/admin/auth/me.
type AdminAuthMeResponse[U any] struct {
	User              U         `json:"user"`
	ExpiresAt         time.Time `json:"expiresAt"`
	AccessKeyRequired bool      `json:"accessKeyRequired"`
}

// AdminLogoutResponse serves POST /api/admin/auth/logout.
type AdminLogoutResponse struct {
	LoggedOut bool `json:"loggedOut"`
}

// AdminUserCreditsResponse serves POST /api/admin/users/{id}/credits.
type AdminUserCreditsResponse[U any] struct {
	User          U   `json:"user"`
	DeltaCredits  int `json:"deltaCredits"`
	DeltaCredits2 int `json:"deltaCredits2"`
}

// AdminUserPasswordResponse serves POST /api/admin/users/{id}/password.
type AdminUserPasswordResponse struct {
	UserID  int64 `json:"userId"`
	Updated bool  `json:"updated"`
}

// AdminDbColumnInfo describes one column in a whitelisted SQLite table.
type AdminDbColumnInfo struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	NotNull    bool   `json:"notNull"`
	PrimaryKey bool   `json:"primaryKey"`
	Redacted   bool   `json:"redacted"`
}

// AdminDbTableSummary describes one whitelisted SQLite table.
type AdminDbTableSummary struct {
	Name     string              `json:"name"`
	RowCount int64               `json:"rowCount"`
	Columns  []AdminDbColumnInfo `json:"columns"`
}

// AdminDbTablesResponse serves GET /api/admin/db/tables.
type AdminDbTablesResponse struct {
	Tables []AdminDbTableSummary `json:"tables"`
}

// AdminDbTableRowsResponse serves GET /api/admin/db/tables/{table}.
type AdminDbTableRowsResponse struct {
	Table   string   `json:"table"`
	Total   int      `json:"total"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
}

// AdminDbQueryResponse serves POST /api/admin/db/query.
type AdminDbQueryResponse struct {
	Columns    []string `json:"columns"`
	Rows       [][]any  `json:"rows"`
	RowCount   int      `json:"rowCount"`
	Truncated  bool     `json:"truncated"`
	DurationMs int64    `json:"durationMs"`
}

// AdminConfigFileSummary describes a whitelisted JSON config file under server/data/.
type AdminConfigFileSummary struct {
	Path       string    `json:"path"`
	Category   string    `json:"category"`
	SizeBytes  int64     `json:"sizeBytes"`
	ModifiedAt time.Time `json:"modifiedAt"`
}

// AdminConfigsListResponse serves GET /api/admin/configs.
type AdminConfigsListResponse struct {
	DataDir string                   `json:"dataDir"`
	Files   []AdminConfigFileSummary `json:"files"`
}

// AdminConfigFileContentResponse serves GET /api/admin/configs/file.
type AdminConfigFileContentResponse struct {
	Path       string    `json:"path"`
	Category   string    `json:"category"`
	Content    string    `json:"content"`
	SHA256     string    `json:"sha256"`
	SizeBytes  int64     `json:"sizeBytes"`
	ModifiedAt time.Time `json:"modifiedAt"`
}

// AdminConfigSaveResponse serves PUT /api/admin/configs/file.
type AdminConfigSaveResponse struct {
	Saved    bool                       `json:"saved"`
	Path     string                     `json:"path"`
	SHA256   string                     `json:"sha256"`
	Reloaded bool                       `json:"reloaded"`
	Health   config.CatalogHealthReport `json:"health"`
}

// AdminConfigRefItem describes one item template entry for config editor reference badges/pickers.
type AdminConfigRefItem struct {
	TemplateID string `json:"templateId"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Effect     int    `json:"effect"`
	Stack      int    `json:"stack"`
}

// AdminConfigRefNpc describes one NPC definition for config editor reference badges.
type AdminConfigRefNpc struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	TypeID int    `json:"typeId"`
	Tier   string `json:"tier"`
}

// AdminConfigRefMap describes one map definition for config editor reference badges.
type AdminConfigRefMap struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// AdminConfigRefSkill describes one unified skill module for DIY NPC skill assembly.
type AdminConfigRefSkill struct {
	ID               string                    `json:"id"`
	Name             string                    `json:"name"`
	Scope            string                    `json:"scope"`
	Kind             string                    `json:"kind"`
	DIYAllowed       bool                      `json:"diyAllowed"`
	MaxLevel         int                       `json:"maxLevel,omitempty"`
	Desc             string                    `json:"desc"`
	DefaultAITrigger *config.SkillAITriggerDef `json:"defaultAiTrigger,omitempty"`
}

// AdminConfigRefsResponse serves GET /api/admin/configs/refs.
type AdminConfigRefsResponse struct {
	Items  map[string]AdminConfigRefItem  `json:"items"`
	NPCs   map[string]AdminConfigRefNpc   `json:"npcs"`
	Maps   map[string]AdminConfigRefMap   `json:"maps"`
	Skills map[string]AdminConfigRefSkill `json:"skills,omitempty"`
}

// AdminAuditListResponse serves GET /api/admin/audit.
type AdminAuditListResponse[L any] struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Items  []L `json:"items"`
}
