package engine

import "dts2d/internal/protocol"

// queueItemPromptLocked stores a one-shot foreground prompt for the next
// snapshot of the player who used an item. A later prompt replaces an older
// unread prompt so the client never receives a stale modal after a burst of
// actions.
func (w *SimWorld) queueItemPromptLocked(a *Actor, kind, title, body, deviceName string) {
	if a == nil || a.Player == nil {
		return
	}
	a.Player.PromptSeq++
	a.Player.PendingItemPrompt = &protocol.ItemPromptView{
		PromptSeq:  a.Player.PromptSeq,
		Kind:       kind,
		Title:      title,
		Body:       body,
		DeviceName: deviceName,
	}
}
