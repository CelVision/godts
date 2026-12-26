package protocol

// LootExpectation contains only the properties visible in an inventory or loot row.
// It is a precondition, never the source of the item awarded by the simulation.
type LootExpectation struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Stack      int      `json:"stack"`
	Effect     int      `json:"effect"`
	TemplateID string   `json:"templateId,omitempty"`
	EnhanceLv  int      `json:"enhanceLv,omitempty"`
	Flags      []string `json:"flags,omitempty"`
}

// LootPayload is shared by pickup_item, loot_chest and loot_corpse.
// Legacy clients may omit the preconditions.
type LootPayload struct {
	ItemID       uint64           `json:"itemId,omitempty"`
	ChestID      uint64           `json:"chestId,omitempty"`
	CorpseID     uint64           `json:"corpseId,omitempty"`
	ItemIdx      int              `json:"itemIdx"`
	TargetSlot   int              `json:"targetSlot"`
	Source       *LootExpectation `json:"source,omitempty"`
	Destination  *LootExpectation `json:"destination,omitempty"`
	RequireMerge bool             `json:"requireMerge,omitempty"`
	RequireEmpty bool             `json:"requireEmpty,omitempty"`
}
