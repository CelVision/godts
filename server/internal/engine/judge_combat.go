package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

const LegacyBaseExp = 9

var injuryNames = map[string]string{
	"h": "头部",
	"b": "胸部",
	"a": "腕部",
	"f": "足部",
}

var ailmentNames = map[string]string{
	"p": "中毒",
	"u": "烧伤",
	"i": "冻结",
	"e": "麻痹",
	"w": "混乱",
}

var armorSlotOrder = []string{"body", "head", "arm", "foot"}

func injuryPartToSlot(part string) string {
	switch part {
	case "b":
		return "body"
	case "h":
		return "head"
	case "a":
		return "arm"
	case "f":
		return "foot"
	default:
		return "body"
	}
}

func mathKeyForWeapon(wepKey string) string {
	switch {
	case strings.HasPrefix(wepKey, "WK"):
		return "K"
	case strings.HasPrefix(wepKey, "WP"):
		return "P"
	case strings.HasPrefix(wepKey, "WN"):
		return "N"
	case strings.HasPrefix(wepKey, "WC"):
		return "C"
	case strings.HasPrefix(wepKey, "WB"):
		return "B"
	case strings.HasPrefix(wepKey, "WG"):
		return "G"
	case strings.HasPrefix(wepKey, "WJ"):
		return "J"
	case strings.HasPrefix(wepKey, "WD"):
		return "D"
	case strings.HasPrefix(wepKey, "WF"):
		return "F"
	default:
		return "N"
	}
}

func profKeyForWeapon(wepKey string) string {
	switch {
	case strings.HasPrefix(wepKey, "WK"):
		return "WK"
	case strings.HasPrefix(wepKey, "WP"), strings.HasPrefix(wepKey, "WN"):
		return "WP"
	case strings.HasPrefix(wepKey, "WC"), strings.HasPrefix(wepKey, "WB"):
		return "WC"
	case strings.HasPrefix(wepKey, "WG"), strings.HasPrefix(wepKey, "WJ"):
		return "WG"
	case strings.HasPrefix(wepKey, "WD"):
		return "WD"
	case strings.HasPrefix(wepKey, "WF"):
		return "WF"
	default:
		return "WP"
	}
}

func hasFlagToken(flags []string, tok string) bool {
	for _, f := range flags {
		if f == tok {
			return true
		}
	}
	return false
}

func collectFlagsFromSlots(eq map[string]*config.ItemSpec, slots []string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, slot := range slots {
		it := eq[slot]
		if it == nil {
			continue
		}
		for _, f := range it.Flags {
			if f != "" && !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	return out
}

func appendUniqueAilment(cur, add string) (string, bool) {
	if add == "" || strings.Contains(cur, add) {
		return cur, false
	}
	return cur + add, true
}

// JudgeAdditiveStatModifier combines weather, map (pls), and stance percentage modifiers additively
// matching legacy revattr.func.php (base * max(1, 100 + weather + pls + stance) / 100).
func JudgeAdditiveStatModifier(base float64, mapID, weatherMod, stanceMod int, plsMods []int) float64 {
	plsMod := 0
	if mapID >= 0 && mapID < len(plsMods) {
		plsMod = plsMods[mapID]
	}
	pct := 100 + weatherMod + plsMod + stanceMod
	if pct < 1 {
		pct = 1
	}
	return base * (float64(pct) / 100.0)
}

// JudgeWeatherPlsMult computes combined weather + map modifier factor with legacy 1% floor.
func JudgeWeatherPlsMult(base float64, mapID, weatherMod int, plsMods []int) float64 {
	return JudgeAdditiveStatModifier(base, mapID, weatherMod, 0, plsMods)
}

func calcClub1WeaponDef(target *Actor) int {
	if !actorHasSkill(target, "c1_def", 1) {
		return 0
	}
	wep := target.Equipment["weapon"]
	if wep == nil || !strings.HasPrefix(strings.ToUpper(wep.Kind), "WP") || wep.Effect <= 0 {
		return 0
	}
	bonus := (wep.Effect * 40) / 100
	if bonus > 2000 {
		bonus = 2000
	}
	return bonus
}

func calcLegacyKillExp(attLevel, targetLevel int) int {
	expUp := int(math.Round(float64(targetLevel-attLevel) / 3.0))
	if expUp < 1 {
		expUp = 1
	}
	return expUp
}

func clubProfKey(clubID int) string {
	switch clubID {
	case 1:
		return "WP"
	case 2:
		return "WK"
	case 3:
		return "WC"
	case 4:
		return "WG"
	case 5:
		return "WD"
	case 9:
		return "WF"
	default:
		return ""
	}
}

// JudgeSpiritEvadePct returns Club 9 ("灵力") evasion probability percentage [0, 4, 8, 12].
func JudgeSpiritEvadePct(clubID int, weaponMatched bool, spiritLv int) int {
	if clubID != 9 || !weaponMatched {
		return 0
	}
	lv := clampInt(spiritLv, 0, 3)
	return []int{0, 4, 8, 12}[lv]
}

// JudgeLevelUpCount returns how many levels an actor gains at current level/exp, clamped at Lv.255.
func JudgeLevelUpCount(level, exp, expToNext, baseExp int) int {
	if level >= 255 || exp < expToNext || baseExp <= 0 {
		return 0
	}
	lvup := 1 + (exp-expToNext)/(2*baseExp)
	if lvup > 255-level {
		lvup = 255 - level
	}
	if lvup < 0 {
		return 0
	}
	return lvup
}

// JudgeDamageRecordTier returns the global news announcement text when single-hit damage crosses legacy milestones.
func JudgeDamageRecordTier(attName, targetName string, dmg int) string {
	switch {
	case dmg >= 500000:
		return fmt.Sprintf("【奇迹级一击】残虐的攻击已经无法用言语形容！将 %s 击飞出【%d】点伤害的英雄——%s！", targetName, dmg, attName)
	case dmg >= 200000:
		return fmt.Sprintf("【毁灭一击】鬼哭神嚎！风暴既逝，%s 仍然屹立在战场上，而受到【%d】点伤害的 %s 已化为尘埃！", attName, dmg, targetName)
	case dmg >= 50000:
		return fmt.Sprintf("【超神级一击】%s 已然超越了极限！【%d】点疾风怒涛般的伤害令大地崩塌，%s 几乎化为齑粉！", attName, dmg, targetName)
	case dmg >= 10000:
		return fmt.Sprintf("【破万伤害】%s 运转百万匹周天，一道霸气光束直逼 %s，瞬间将其吞没！（%d 点伤害）", attName, targetName, dmg)
	case dmg >= 5000:
		return fmt.Sprintf("【高伤警报】%s 超越了自己的极限爆发出震天动地的力量，将 %s 化作了一颗流星！（%d 点伤害）", attName, targetName, dmg)
	case dmg >= 1000:
		return fmt.Sprintf("【破千伤害】%s 燃烧自己的生命得到了不可思议的力量！%s，你还活着吗？（%d 点伤害）", attName, targetName, dmg)
	case dmg >= 750:
		return fmt.Sprintf("【重创播报】%s 受到天神的加护，打出惊天动地的一击！%s 此刻已不成人形！（%d 点伤害）", attName, targetName, dmg)
	case dmg >= 600:
		return fmt.Sprintf("【重创播报】%s 手中的武器闪耀出七彩光芒！%s 的身躯几乎融化在光芒中！（%d 点伤害）", attName, targetName, dmg)
	case dmg >= 500:
		return fmt.Sprintf("【战况高伤】%s 眼色一变使出绝招！%s 无法抵挡，只能任人宰割！（%d 点伤害）", attName, targetName, dmg)
	default:
		return ""
	}
}

// GunAmmoRule captures firearm ammo and bow quiver classification & reload cap rules.
type GunAmmoRule struct {
	IsGun        bool
	IsBow        bool
	InfiniteAmmo bool
	CanReload    bool
	AllowedKind  string // "GB" | "GBr" | "GBi" | "GBe" | "GBh" | "GA"
	AllowedLabel string
	ReloadCap    int
}

func isAmmoKind(kind string) bool {
	return strings.HasPrefix(kind, "GB") || strings.HasPrefix(kind, "GA")
}

func ammoKindLabel(kind string) string {
	switch kind {
	case "GBr":
		return "机枪弹药 (GBr)"
	case "GBi":
		return "气体弹药 (GBi)"
	case "GBe":
		return "能源弹药 (GBe)"
	case "GBh":
		return "重型弹药 (GBh)"
	case "GB":
		return "手枪弹药 (GB)"
	case "GA":
		return "箭矢 (GA)"
	default:
		return kind
	}
}

// JudgeBowArrowElement resolves the elemental or special flag imbued by a GA arrow item.
// Pure predicate: mutates no state and acquires no locks.
func JudgeBowArrowElement(arrow config.ItemSpec) string {
	for _, tok := range []string{"u", "e", "p", "d", "c"} {
		if hasFlagToken(arrow.Flags, tok) {
			return tok
		}
	}
	switch {
	case strings.Contains(arrow.Name, "火焰"):
		return "u"
	case strings.Contains(arrow.Name, "毒"):
		return "p"
	case strings.Contains(arrow.Name, "爆裂"):
		return "d"
	case strings.Contains(arrow.Name, "蓄能"):
		return "c"
	default:
		return ""
	}
}

// JudgeWeaponSilenced reports whether an equipped weapon suppresses gunshot sound pings ('S' flag).
// Pure predicate: mutates no state and acquires no locks.
func JudgeWeaponSilenced(wep *config.ItemSpec) bool {
	return wep != nil && hasFlagToken(wep.Flags, "S")
}

func gunAmmoRuleForItem(wep *config.ItemSpec) GunAmmoRule {
	if wep == nil || wep.Kind == "" {
		return GunAmmoRule{}
	}
	isWB := strings.HasPrefix(wep.Kind, "WB")
	isWJ := strings.HasPrefix(wep.Kind, "WJ")
	isWG := strings.HasPrefix(wep.Kind, "WG")
	if !isWB && !isWJ && !isWG {
		if p, s, ok := ParseCompoundWeaponKeys(wep.Kind); ok {
			isWB = p == "WB" || s == "WB"
			isWJ = p == "WJ" || s == "WJ"
			isWG = p == "WG" || s == "WG"
		}
	}
	if isWB && !isWJ && !isWG {
		_ = wep.Compile()
		if wep.Stack < 0 {
			return GunAmmoRule{
				IsBow:        true,
				InfiniteAmmo: true,
				CanReload:    false,
				AllowedKind:  "GA",
				AllowedLabel: "无限箭矢",
			}
		}
		return GunAmmoRule{
			IsBow:        true,
			CanReload:    !hasFlagToken(wep.Flags, "o"),
			AllowedKind:  "GA",
			AllowedLabel: ammoKindLabel("GA"),
			ReloadCap:    12,
		}
	}
	if !isWJ && !isWG {
		return GunAmmoRule{}
	}
	_ = wep.Compile()
	if hasFlagToken(wep.Flags, "o") {
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    false,
			AllowedLabel: "不可装填(一发)",
		}
	}
	if isWJ {
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBh",
			AllowedLabel: ammoKindLabel("GBh"),
			ReloadCap:    3,
		}
	}
	switch {
	case hasFlagToken(wep.Flags, "e") || hasFlagToken(wep.Flags, "w"):
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBe",
			AllowedLabel: ammoKindLabel("GBe"),
			ReloadCap:    18,
		}
	case hasFlagToken(wep.Flags, "i") || hasFlagToken(wep.Flags, "u"):
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBi",
			AllowedLabel: ammoKindLabel("GBi"),
			ReloadCap:    18,
		}
	case hasFlagToken(wep.Flags, "r"):
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GBr",
			AllowedLabel: ammoKindLabel("GBr"),
			ReloadCap:    24,
		}
	default:
		return GunAmmoRule{
			IsGun:        true,
			CanReload:    true,
			AllowedKind:  "GB",
			AllowedLabel: ammoKindLabel("GB"),
			ReloadCap:    12,
		}
	}
}

// weaponAmmoCount returns live remaining shots in a firearm or arrows in a finite bow.
// For firearms, Stack <= 0 means empty chamber; for bows, Stack < 0 means infinite arrows.
func weaponAmmoCount(wep *config.ItemSpec) int {
	if wep == nil {
		return 0
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun && !rule.IsBow {
		return 0
	}
	if rule.InfiniteAmmo {
		return 0
	}
	if wep.Stack <= 0 {
		return 0
	}
	return wep.Stack
}

// JudgeMultiHitDecay computes per-hit and cumulative damage multipliers for PHPDTS 'r' multi-hit combos
// based strictly on how many segments actually landed on a given target:
// Hit 1: 1.0x (cum 1.0x), Hit 2: 1.0x (cum 2.0x), Hit 3: 0.8x (cum 2.8x), Hit 4+: 0.6x (cum 2.8 + (n-3)*0.6).
func JudgeMultiHitDecay(landedHit int) (stepMult float64, cumMult float64) {
	switch {
	case landedHit <= 1:
		return 1.0, 1.0
	case landedHit == 2:
		return 1.0, 2.0
	case landedHit == 3:
		return 0.8, 2.8
	default:
		return 0.6, 2.8 + float64(landedHit-3)*0.6
	}
}
