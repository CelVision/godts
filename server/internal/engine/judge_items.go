package engine

import "dts2d/internal/config"

const MaxBatchUseQty = 99

// BatchUsePolicy describes whether an item supports right-click batch consumption/enhancement.
type BatchUsePolicy struct {
	Eligible bool
	MaxQty   int
	Risky    bool // true when failure can downgrade/destroy the target equipment (stop on first failure)
	Mode     string
}

// JudgeBatchUsePolicy classifies instant maintenance/enhancement items eligible for batch use.
// Pure predicate: mutates no state and acquires no locks.
func JudgeBatchUsePolicy(it config.ItemSpec) BatchUsePolicy {
	if it.Stack <= 0 {
		return BatchUsePolicy{}
	}
	maxQty := it.Stack
	if maxQty > MaxBatchUseQty {
		maxQty = MaxBatchUseQty
	}
	switch it.BehaviorID {
	case config.BehaviorModWhetstone, config.BehaviorModWhetDark, config.BehaviorModWhetSilence:
		return BatchUsePolicy{Eligible: true, MaxQty: maxQty, Risky: true, Mode: "whetstone"}
	case config.BehaviorModNail:
		return BatchUsePolicy{Eligible: true, MaxQty: maxQty, Risky: true, Mode: "nail"}
	case config.BehaviorModNeedle:
		return BatchUsePolicy{Eligible: true, MaxQty: maxQty, Risky: false, Mode: "needle"}
	case config.BehaviorModButton:
		return BatchUsePolicy{Eligible: true, MaxQty: maxQty, Risky: false, Mode: "button"}
	default:
		return BatchUsePolicy{}
	}
}
