package engine

import (
	"slices"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// JudgeLootUnchanged compares a player's selection with the latest item in a
// mutable list. Missing preconditions retain the original command semantics.
func JudgeLootUnchanged(source, destination *config.ItemSpec, p protocol.LootPayload) bool {
	matches := func(it *config.ItemSpec, want *protocol.LootExpectation) bool {
		return want == nil || (it != nil && it.Name == want.Name && it.Kind == want.Kind &&
			it.Effect == want.Effect && it.Stack == want.Stack && it.TemplateID == want.TemplateID &&
			it.EnhanceLv == want.EnhanceLv && slices.Equal(it.Flags, want.Flags))
	}
	return matches(source, p.Source) && matches(destination, p.Destination) &&
		(!p.RequireEmpty || destination == nil)
}
