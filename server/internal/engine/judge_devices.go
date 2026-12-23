package engine

import "strings"

// VendingSpec describes the pure economy and cooldown contract of a vending machine device.
type VendingSpec struct {
	CostMoney int
	CooldownS float64
	IsSCP294  bool
}

// JudgeVendingOffer returns the price and cooldown for a vending machine deviceID.
func JudgeVendingOffer(deviceID string) VendingSpec {
	if deviceID == "landmark_m32_scp294_main_machine" {
		return VendingSpec{CostMoney: 100, CooldownS: 5.0, IsSCP294: true}
	}
	return VendingSpec{CostMoney: 50, CooldownS: 3.0, IsSCP294: false}
}

// JudgeDeviceCooldownReady reports whether a device with NextReadySec may be activated at nowSec.
func JudgeDeviceCooldownReady(nowSec, nextReadySec float64) bool {
	return nextReadySec <= 0 || nowSec >= nextReadySec
}

// JudgeItemIsDaisy reports whether an item name counts as a colored daisy or Theory of Life for Kagari's event.
func JudgeItemIsDaisy(name string) bool {
	if name == "" {
		return false
	}
	return strings.Contains(name, "雏菊") || strings.Contains(name, "生命理论")
}

// JudgeKagariNextState evaluates the pure 3-state FSM for m33 Kagari's Phantom:
// idle -> echoed (gives rare daisy blessing if holding a daisy, otherwise lore hint)
// echoed -> dormant (gives calm resonance heal)
// dormant / banished -> unchanged.
func JudgeKagariNextState(curState string, hasDaisy bool) (nextState string, outcome string) {
	switch curState {
	case "banished":
		return "banished", "none"
	case "dormant":
		return "dormant", "already_dormant"
	case "echoed":
		return "dormant", "resonance_heal"
	default: // "" | "idle"
		if hasDaisy {
			return "echoed", "daisy_blessing"
		}
		return "echoed", "lore_hint"
	}
}
