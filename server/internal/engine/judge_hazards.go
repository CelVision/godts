package engine

// JudgeArrivalInHazard excludes fixed trap plates and defense nodes from
// player arrivals. A cooldown or a closed door can end just after arrival.
func JudgeArrivalInHazard(mapID int, devices []*DeviceRuntime, x, y float64) bool {
	for _, dev := range devices {
		if dev == nil || (dev.DeviceKind == "defense_node" && mapID == 0) {
			continue
		}
		spec := JudgeHazardDeviceEffect(dev.DeviceID, dev.DeviceKind)
		if !spec.Active {
			continue
		}
		cx, cy := deviceCenter(dev)
		if TorusDistSq(x, y, cx, cy, MapSize) <= spec.TriggerRadiusM*spec.TriggerRadiusM {
			return true
		}
	}
	return false
}

// HazardEffectSpec describes the pure runtime effect of a trap_hazard or defense_node device.
type HazardEffectSpec struct {
	Active         bool
	Damage         int
	SlowSec        float64
	StunSec        float64
	TriggerRadiusM float64
	CooldownS      float64
	Label          string
}

// JudgeHazardDeviceEffect returns the pure hazard contract for trap_hazard and defense_node devices.
func JudgeHazardDeviceEffect(deviceID, deviceKind string) HazardEffectSpec {
	switch deviceKind {
	case "trap_hazard":
		switch deviceID {
		case "prop_m09_pitfall_rune_tile":
			return HazardEffectSpec{Active: true, Damage: 65, StunSec: 1.0, TriggerRadiusM: 1.8, CooldownS: 8.0, Label: "落穴陷阱"}
		case "prop_m11_booby_trap_plate":
			return HazardEffectSpec{Active: true, Damage: 55, SlowSec: 2.0, StunSec: 0.6, TriggerRadiusM: 1.7, CooldownS: 7.0, Label: "弹簧铁锤踏板"}
		case "prop_m16_bear_trap":
			return HazardEffectSpec{Active: true, Damage: 50, SlowSec: 2.5, StunSec: 0.8, TriggerRadiusM: 1.5, CooldownS: 8.0, Label: "捕兽器"}
		default:
			return HazardEffectSpec{Active: true, Damage: 40, SlowSec: 1.5, TriggerRadiusM: 1.5, CooldownS: 6.0, Label: "地面陷阱"}
		}
	case "defense_node":
		switch deviceID {
		case "prop_m01_pulse_pylon":
			return HazardEffectSpec{Active: true, Damage: 35, SlowSec: 1.2, TriggerRadiusM: 4.0, CooldownS: 6.0, Label: "脉冲电弧桩"}
		case "prop_m06_youkai_ward_node":
			return HazardEffectSpec{Active: true, Damage: 30, SlowSec: 1.5, TriggerRadiusM: 4.2, CooldownS: 6.0, Label: "妖怪结界符阵"}
		default:
			return HazardEffectSpec{Active: true, Damage: 40, SlowSec: 0.8, TriggerRadiusM: 4.5, CooldownS: 5.5, Label: "自动防御炮塔"}
		}
	default:
		return HazardEffectSpec{}
	}
}

// MapEventEffectSpec describes the pure outcome of a periodic map environmental event.
type MapEventEffectSpec struct {
	Valid      bool
	Damage     int
	SPDelta    int
	MoneyDelta int
	SlowSec    float64
	StunSec    float64
	LogText    string
}

// JudgeMapEventEffect maps the 8 canonical template events[] keys onto deterministic gameplay outcomes.
func JudgeMapEventEffect(eventID string) MapEventEffectSpec {
	switch eventID {
	case "slip_pool":
		return MapEventEffectSpec{Valid: true, Damage: 12, SlowSec: 1.5, LogText: "池边青苔湿滑，你踉跄滑倒！（生命 -12，短暂减速）"}
	case "angel_barrage":
		return MapEventEffectSpec{Valid: true, Damage: 28, StunSec: 0.4, LogText: "校园上空掠过一阵零星弹幕压制！（生命 -28）"}
	case "mask_stranger":
		return MapEventEffectSpec{Valid: true, MoneyDelta: 30, SPDelta: -10, LogText: "面具怪客与你擦肩而过，留下一枚硬币。（金钱 +30，体力 -10）"}
	case "crash_girl":
		return MapEventEffectSpec{Valid: true, Damage: 10, SPDelta: 15, LogText: "雪道转角撞见奔跑的少女，彼此稳住身形。（生命 -10，体力 +15）"}
	case "youkai":
		return MapEventEffectSpec{Valid: true, Damage: 18, SlowSec: 1.0, LogText: "参道林间掠过一阵妖气寒风！（生命 -18）"}
	case "pikachu":
		return MapEventEffectSpec{Valid: true, Damage: 20, StunSec: 0.5, LogText: "草丛窜出一道金色电弧！（生命 -20，短暂麻痹）"}
	case "crows":
		return MapEventEffectSpec{Valid: true, Damage: 14, LogText: "头顶乌鸦群低空俯冲惊扰！（生命 -14）"}
	case "hammer":
		return MapEventEffectSpec{Valid: true, Damage: 22, StunSec: 0.6, LogText: "走廊上方忽然坠落一只弹簧铁锤！（生命 -22，短暂眩晕）"}
	default:
		return MapEventEffectSpec{}
	}
}
