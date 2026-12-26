package engine

import (
	"math"
	"testing"
)

func TestJudgeSoftSeparationTable(t *testing.T) {
	tests := []struct {
		name           string
		ax, ay, bx, by float64
		minDist        float64
		wantOverlapped bool
		wantSignX      float64
	}{
		{"separated", 10, 10, 12, 10, 1.0, false, 0},
		{"direct overlap", 10, 10, 10, 10, 1.0, true, 1},
		{"push right", 10.2, 10, 10, 10, 1.0, true, 1},
		{"push left across torus seam", 0.1, 10, 89.9, 10, 1.0, true, 1},
		{"invalid minDist", 10, 10, 10, 10, 0, false, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dx, dy, ov := JudgeSoftSeparation(tc.ax, tc.ay, tc.bx, tc.by, tc.minDist, MapSize)
			if ov != tc.wantOverlapped {
				t.Fatalf("overlapped=%v want=%v (dx=%f dy=%f)", ov, tc.wantOverlapped, dx, dy)
			}
			if ov && tc.wantSignX != 0 && math.Copysign(1, dx) != math.Copysign(1, tc.wantSignX) {
				t.Fatalf("dx=%f unexpected sign, want sign=%f", dx, tc.wantSignX)
			}
		})
	}
}

func TestJudgeKnockbackImpulseTable(t *testing.T) {
	tests := []struct {
		name       string
		wepKey     string
		wepClass   string
		dmgRatio   float64
		superArmor bool
		isBoss     bool
		wantZero   bool
		minSpeed   float64
	}{
		{"super armor immune", "WP", "wp_heavy_club", 0.5, true, false, true, 0},
		{"blast strongest", "WD", "wd_mine", 0.2, false, false, false, 6.0},
		{"heavy club stronger than blade", "WP", "wp_heavy_club", 0.1, false, false, false, 5.0},
		{"bow moderate", "WB", "wb_default", 0.1, false, false, false, 2.5},
		{"boss damped", "WD", "wd_mine", 0.2, false, true, false, 1.5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spd, dur := JudgeKnockbackImpulse(tc.wepKey, tc.wepClass, tc.dmgRatio, tc.superArmor, tc.isBoss)
			if tc.wantZero {
				if spd != 0 || dur != 0 {
					t.Fatalf("expected zero knockback, got spd=%f dur=%f", spd, dur)
				}
				return
			}
			if spd < tc.minSpeed || dur <= 0 {
				t.Fatalf("unexpected knockback: spd=%f dur=%f (min=%f)", spd, dur, tc.minSpeed)
			}
		})
	}
	bladeSpd, _ := JudgeKnockbackImpulse("WK", "wk_blade", 0.1, false, false)
	clubSpd, _ := JudgeKnockbackImpulse("WP", "wp_heavy_club", 0.1, false, false)
	bossSpd, _ := JudgeKnockbackImpulse("WD", "wd_mine", 0.2, false, true)
	normSpd, _ := JudgeKnockbackImpulse("WD", "wd_mine", 0.2, false, false)
	if clubSpd <= bladeSpd {
		t.Fatalf("expected heavy club (%f) > blade (%f)", clubSpd, bladeSpd)
	}
	if bossSpd >= normSpd*0.5 {
		t.Fatalf("expected boss knockback (%f) damped < 50%% of normal (%f)", bossSpd, normSpd)
	}
}
