package engine

import (
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestItemPromptIsDeliveredOnce(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9911, "standard")
	pid := w.AddPlayer("prompt", "f_0.gif", 2)
	w.mu.Lock()
	w.queueItemPromptLocked(w.actors[pid], "hint", "提示纸条A", "测试内容", "")
	w.mu.Unlock()
	snap, _, ok := w.BuildSnapshotFor(1, pid)
	if !ok || snap.ItemPrompt == nil || snap.ItemPrompt.Title != "提示纸条A" {
		t.Fatalf("expected item prompt in first snapshot, got ok=%v prompt=%+v", ok, snap.ItemPrompt)
	}
	snap2, _, ok := w.BuildSnapshotFor(2, pid)
	if !ok || snap2.ItemPrompt != nil {
		t.Fatalf("expected one-shot prompt to be consumed, got ok=%v prompt=%+v", ok, snap2.ItemPrompt)
	}
}

func TestHintNoteUseQueuesForegroundPrompt(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9912, "standard")
	pid := w.AddPlayer("prompt-note", "f_0.gif", 2)
	slot := putBagItem(w.actors[pid], 0, gd.NewItemBySpec(config.ItemSpec{Name: "提示纸条A", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlot(pid, slot)
	snap, logs, ok := w.BuildSnapshotFor(1, pid)
	if !ok || snap.ItemPrompt == nil || snap.ItemPrompt.Kind != "hint" || !strings.Contains(snap.ItemPrompt.Body, "执") {
		t.Fatalf("expected hint prompt from item use, got ok=%v prompt=%+v", ok, snap.ItemPrompt)
	}
	if len(logs) == 0 {
		t.Fatal("expected hint use to remain visible in the status log")
	}
}
