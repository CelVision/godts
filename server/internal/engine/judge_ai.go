package engine

// BotCombatRanges defines engagement distances for NPC AI movement and attack decisions.
type BotCombatRanges struct {
	AtkRange     float64
	IdealMin     float64
	IdealMax     float64
	IsCloseMelee bool
}

// NpcTypeName maps legacy PHPDTS $typeinfo numeric codes to display titles.
func NpcTypeName(typeID int) string {
	switch typeID {
	case 0:
		return "参战者"
	case 1:
		return "红杀将军"
	case 2:
		return "全息幻象"
	case 4:
		return "拟似意识"
	case 5:
		return "杏仁豆腐"
	case 6:
		return "黑幕"
	case 7:
		return "幻影执行官"
	case 8:
		return "管理员"
	case 9:
		return "红杀菁英（？）"
	case 11:
		return "真职人"
	case 12:
		return "未名存在"
	case 13:
		return "循环使者"
	case 14:
		return "数据碎片"
	case 15:
		return "抹杀使徒"
	case 19:
		return "参战者"
	case 20:
		return "英雄"
	case 21:
		return "武神"
	case 22:
		return "天神"
	case 24:
		return "制作组"
	case 25:
		return "佣兵"
	case 26:
		return "歌神"
	case 88:
		return "■■"
	case 89:
		return "残像回声"
	case 90, 91:
		return "各路党派"
	case 92:
		return "种火"
	case 99:
		return "迷之搬运工"
	default:
		return "战场 NPC"
	}
}

func isSentinelNpcType(typeID int) bool {
	switch typeID {
	case 1, 4, 7, 9, 13, 19, 20, 21, 22, 26, 88, 92:
		return true
	default:
		return false
	}
}

func isHiddingNpcType(typeID int) bool {
	switch typeID {
	case 2, 5, 6, 11, 12, 14, 15, 25, 89, 90, 91, 99:
		return true
	default:
		return false
	}
}

func npcSkillInt(v any) int {
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case bool:
		if val {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// npcAttackSpeedMult returns the tier-based attack rate ratio relative to player baseline (1.0).
// Small minions: 20%, Phase-1 Heroines: 25% (-50% vs Phase-2), Hologram/Artisan/Cycle/Porter: 33%, Tofu/Acg_Xilin: 40%, Evolved Heroines/Bosses: 50%.
func npcAttackSpeedMult(a *Actor) float64 {
	if a == nil || !a.IsBot {
		return 1.0
	}
	switch a.NpcType {
	case 14: // 数据碎片·三女主（一阶段弱小形态攻速降低 50% 至 0.25，二阶段觉醒恢复 0.50）
		if !a.Evolved {
			return 0.25
		}
		return 0.50
	case 5, 6: // 杏仁豆腐, 黑幕 Acg_Xilin
		return 0.40
	case 2, 11, 13, 99: // 全息幻象, 真职人, 循环使者, 搬运工
		return 0.33
	case 90, 91, 92: // 各路党派, 数据残影, 种火
		return 0.20
	}
	switch a.Tier {
	case "boss":
		return 0.50
	case "artisan", "hologram":
		return 0.33
	default:
		return 0.20
	}
}

// npcAIArchetype maps an NPC to one of 4 lightweight shared stateless AI archetypes
// ("guard", "patrol", "skirmisher", "hunter") without extra per-NPC allocations.
func npcAIArchetype(b *Actor) string {
	if b == nil {
		return "patrol"
	}
	if b.NpcType == 92 || (b.NpcType == 11 && b.Name == "便当盒") {
		return "guard"
	}
	switch b.NpcType {
	case 5, 6, 14, 1, 88:
		return "hunter"
	case 2, 11, 13, 99:
		return "skirmisher"
	}
	switch b.Tier {
	case "boss":
		return "hunter"
	case "hologram", "artisan":
		return "skirmisher"
	default:
		return "patrol"
	}
}

// JudgeBotAggroRadii computes passive sight radius and provoked leash radius for an NPC tier/type.
// Pure predicate: mutates no state and acquires no locks.
func JudgeBotAggroRadii(tier string, npcType int, evolved bool) (passiveR, aggroR float64) {
	passiveR = 4.0 // neutral minions only aggro when very close
	aggroR = 8.5   // minion leash radius after provoked
	switch tier {
	case "hologram":
		return 7.5, 13.5
	case "artisan":
		if npcType == 5 { // 杏仁豆腐 active hunter
			return 18.0, 18.0
		}
		return 13.5, 15.0
	case "boss":
		if npcType == 14 && !evolved { // Neutral Phase-1 Data-Fragment heroine (-30% aggro radius)
			return 3.85, 9.8
		}
		if npcType == 1 { // 无月之影 红暮
			return 11.0, 18.0
		}
		return 18.0, 18.0
	default:
		return passiveR, aggroR
	}
}

// JudgeBotAggroScale computes the stealth aggro multiplier (>= 0.4) applied by a target player's Club 5 perks.
func JudgeBotAggroScale(clubID, sneakLv, level int, focusChoice string) float64 {
	m := 1.0
	if clubID == 5 {
		if slv := clampInt(sneakLv, 0, 5); slv > 0 {
			m -= 0.08 * float64(slv)
		}
		if level >= 3 && focusChoice == "2" {
			m -= 0.15
		}
		if m < 0.4 {
			m = 0.4
		}
	}
	return m
}

// JudgeBotWeaponRanges determines preferred combat distances and close-melee classification for a weapon key.
func JudgeBotWeaponRanges(wepKey string) BotCombatRanges {
	isCloseMelee := wepKey == "WK" || wepKey == "WP" || wepKey == "WN"
	switch {
	case isCloseMelee:
		return BotCombatRanges{AtkRange: 2.3, IdealMin: 0.9, IdealMax: 1.9, IsCloseMelee: true}
	case wepKey == "WF":
		return BotCombatRanges{AtkRange: 3.44, IdealMin: 1.6, IdealMax: 3.04}
	case wepKey == "WD":
		return BotCombatRanges{AtkRange: 4.5, IdealMin: 2.2, IdealMax: 4.0}
	default:
		return BotCombatRanges{AtkRange: 11.5, IdealMin: 5.5, IdealMax: 9.5}
	}
}

// JudgeBotCombatMoveMode resolves hysteresis movement state: 1=advance, 0=strafe, -1=retreat.
func JudgeBotCombatMoveMode(curMode int, dist float64, arch string, ranges BotCombatRanges) int {
	enterAdv := ranges.IdealMax + 0.45
	exitAdv := ranges.IdealMax - 0.35
	enterRet := ranges.IdealMin - 0.35
	exitRet := ranges.IdealMin + 0.35
	if arch == "guard" {
		enterAdv = ranges.AtkRange*0.95 + 0.35
		exitAdv = ranges.AtkRange*0.95 - 0.35
		enterRet = ranges.IdealMin*0.65 - 0.25
		exitRet = ranges.IdealMin*0.65 + 0.25
	} else if arch == "patrol" {
		enterRet = ranges.IdealMin*0.75 - 0.25
		exitRet = ranges.IdealMin*0.75 + 0.25
	}

	switch curMode {
	case 1:
		if dist <= exitAdv {
			return 0
		}
	case -1:
		if dist >= exitRet {
			return 0
		}
	default:
		if dist > enterAdv {
			return 1
		}
		if dist < enterRet {
			return -1
		}
	}
	return curMode
}

// JudgeBotDesiredStrafe computes unsmoothed desired movement vector from forward/strafe basis vectors.
func JudgeBotDesiredStrafe(arch string, mode int, fx, fy, sx, sy float64) (float64, float64) {
	switch arch {
	case "guard":
		switch mode {
		case 1:
			return fx * 0.65, fy * 0.65
		case -1:
			return -fx * 0.6, -fy * 0.6
		}
		return 0, 0
	case "patrol":
		switch mode {
		case 1:
			return fx, fy
		case -1:
			return -fx, -fy
		}
		return 0, 0
	case "skirmisher":
		switch mode {
		case 1:
			return fx*0.85 + sx*0.42, fy*0.85 + sy*0.42
		case -1:
			return -fx*0.82 + sx*0.52, -fy*0.82 + sy*0.52
		default:
			return sx * 0.85, sy * 0.85
		}
	default: // "hunter"
		switch mode {
		case 1:
			return fx*0.85 + sx*0.5, fy*0.85 + sy*0.5
		case -1:
			return -fx*0.7 + sx*0.7, -fy*0.7 + sy*0.7
		default:
			return sx, sy
		}
	}
}

// JudgeBotAttackCadence returns base think interval seconds for an NPC tier.
func JudgeBotAttackCadence(tier string) float64 {
	switch tier {
	case "hologram":
		return 0.95
	case "artisan":
		return 0.72
	case "boss":
		return 0.62
	default:
		return 1.35
	}
}
