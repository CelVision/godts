package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestPrefabActorRadiusParity(t *testing.T) {
	if config.PrefabActorRadiusM != ActorRadius {
		t.Fatalf("config.PrefabActorRadiusM (%.3f) != engine.ActorRadius (%.3f)", config.PrefabActorRadiusM, ActorRadius)
	}
	minExpected := ActorRadius*4.0 + 0.40
	if config.PrefabMinDoorClearWidthM < minExpected-1e-6 {
		t.Fatalf("config.PrefabMinDoorClearWidthM (%.3f) < %.3f", config.PrefabMinDoorClearWidthM, minExpected)
	}
}
