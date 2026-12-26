package config

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var iconIDFormatRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// IsNormalSupplyKind reports whether kind is a non-poison consumable food/drink/medicine.
func IsNormalSupplyKind(kind string) bool {
	switch strings.TrimSpace(kind) {
	case "HH", "HS", "HB", "HR", "HM", "HT":
		return true
	default:
		return false
	}
}

// IsPoisonSupplyKind reports whether kind is a poisoned supply variant that must disguise as matching normal food.
func IsPoisonSupplyKind(kind string) bool {
	switch strings.TrimSpace(kind) {
	case "PH", "PS", "PB", "PR", "PM", "PT", "PH2", "PB2", "PS2":
		return true
	default:
		return false
	}
}

// JudgeIsSafeAssetRelPath reports whether rel is a clean forward-slash relative path without traversal.
func JudgeIsSafeAssetRelPath(rel string) bool {
	s := strings.TrimSpace(rel)
	if s == "" || strings.HasPrefix(s, "/") || strings.HasPrefix(s, `\`) || strings.Contains(s, `\`) {
		return false
	}
	if strings.Contains(s, ":") {
		return false
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(s)))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return false
	}
	return true
}

// JudgeValidateItemIconsManifest validates iconId uniqueness, safe asset paths, 1:N template ownership,
// and strict poison-supply disguise parity without mutating state.
func JudgeValidateItemIconsManifest(
	manifest *ItemIconsManifest,
	templatesByID map[string]*ItemTemplate,
	templatesByName map[string][]*ItemTemplate,
) []string {
	if manifest == nil || len(manifest.Items) == 0 {
		return nil
	}
	var errs []string
	seenIconID := make(map[string]bool, len(manifest.Items))
	tidToIcon := make(map[string]string)

	for i, it := range manifest.Items {
		id := strings.TrimSpace(it.IconID)
		if id == "" || !iconIDFormatRe.MatchString(id) {
			errs = append(errs, fmt.Sprintf("item_icons[%d]: invalid iconId %q", i, it.IconID))
			continue
		}
		if seenIconID[id] {
			errs = append(errs, fmt.Sprintf("item_icons[%d]: duplicate iconId %q", i, id))
		}
		seenIconID[id] = true

		if !JudgeIsSafeAssetRelPath(it.Asset) {
			errs = append(errs, fmt.Sprintf("item_icons[%s]: unsafe or empty asset path %q", id, it.Asset))
		}
		if strings.TrimSpace(it.WorldAsset) != "" && !JudgeIsSafeAssetRelPath(it.WorldAsset) {
			errs = append(errs, fmt.Sprintf("item_icons[%s]: unsafe worldAsset path %q", id, it.WorldAsset))
		}
		for _, tid := range it.TemplateIDs {
			t := strings.TrimSpace(tid)
			if t == "" {
				errs = append(errs, fmt.Sprintf("item_icons[%s]: empty templateId entry", id))
				continue
			}
			if templatesByID != nil {
				if _, ok := templatesByID[t]; !ok {
					errs = append(errs, fmt.Sprintf("item_icons[%s]: unknown templateId %q", id, t))
				}
			}
			if prev, dup := tidToIcon[t]; dup {
				errs = append(errs, fmt.Sprintf("templateId %q mapped to multiple iconIds: %q and %q", t, prev, id))
			} else {
				tidToIcon[t] = id
			}
		}
	}

	// Poison-supply disguise parity: every poisoned supply sharing an exact name with a normal supply
	// must share the exact same iconId once either side has custom artwork assigned.
	if templatesByName != nil {
		for name, list := range templatesByName {
			if strings.TrimSpace(name) == "" {
				continue
			}
			var normals, poisons []*ItemTemplate
			for _, tmpl := range list {
				if tmpl == nil {
					continue
				}
				if IsNormalSupplyKind(tmpl.Kind) {
					normals = append(normals, tmpl)
				} else if IsPoisonSupplyKind(tmpl.Kind) {
					poisons = append(poisons, tmpl)
				}
			}
			if len(normals) == 0 || len(poisons) == 0 {
				continue
			}
			iconSet := make(map[string]bool)
			missing := make([]string, 0)
			for _, tmpl := range normals {
				if ico, ok := tidToIcon[tmpl.TemplateID]; ok {
					iconSet[ico] = true
				} else {
					missing = append(missing, tmpl.TemplateID+"("+tmpl.Kind+")")
				}
			}
			for _, tmpl := range poisons {
				if ico, ok := tidToIcon[tmpl.TemplateID]; ok {
					iconSet[ico] = true
				} else {
					missing = append(missing, tmpl.TemplateID+"("+tmpl.Kind+")")
				}
			}
			if len(iconSet) == 0 {
				continue
			}
			if len(iconSet) > 1 {
				errs = append(errs, fmt.Sprintf("poison disguise mismatch for %q: conflicting iconIds %v", name, sortedMapKeys(iconSet)))
			}
			if len(missing) > 0 {
				errs = append(errs, fmt.Sprintf("poison disguise incomplete for %q: unmapped siblings %v", name, missing))
			}
		}
	}
	return errs
}

// JudgeValidateProjectileSpritesManifest validates spriteKey uniqueness, format, and safe paths.
func JudgeValidateProjectileSpritesManifest(manifest *ProjectileSpritesManifest) []string {
	if manifest == nil || len(manifest.Sprites) == 0 {
		return nil
	}
	var errs []string
	seen := make(map[string]bool, len(manifest.Sprites))
	for i, sp := range manifest.Sprites {
		key := strings.TrimSpace(sp.SpriteKey)
		if key == "" || !iconIDFormatRe.MatchString(key) {
			errs = append(errs, fmt.Sprintf("projectile_sprites[%d]: invalid spriteKey %q", i, sp.SpriteKey))
			continue
		}
		if seen[key] {
			errs = append(errs, fmt.Sprintf("projectile_sprites[%d]: duplicate spriteKey %q", i, key))
		}
		seen[key] = true
		if !JudgeIsSafeAssetRelPath(sp.Asset) {
			errs = append(errs, fmt.Sprintf("projectile_sprites[%s]: unsafe or empty asset path %q", key, sp.Asset))
		}
	}
	return errs
}

// JudgeResolveItemIconID resolves the effective iconId in strict priority:
// templateId mapping -> unambiguous safe originName -> unambiguous safe name.
func JudgeResolveItemIconID(
	iconByTID map[string]string,
	iconBySafeName map[string]string,
	templateID, originName, name string,
) string {
	if tid := strings.TrimSpace(templateID); tid != "" && iconByTID != nil {
		if ico := iconByTID[tid]; ico != "" {
			return ico
		}
	}
	if orig := strings.TrimSpace(originName); orig != "" && iconBySafeName != nil {
		if ico := iconBySafeName[orig]; ico != "" {
			return ico
		}
	}
	if nm := strings.TrimSpace(name); nm != "" && iconBySafeName != nil {
		if ico := iconBySafeName[nm]; ico != "" {
			return ico
		}
	}
	return ""
}

func sortedMapKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	// deterministic tiny insertion sort (avoids extra import)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
