package engine

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const maxMatchNewsEntries = 2500

// MatchNewsEntry records one timestamped public match progress event or public chat line.
// Private team chat and private solo search logs are never written here.
type MatchNewsEntry struct {
	Seq        uint64 `json:"seq"`
	Timestamp  int64  `json:"timestamp"`
	ElapsedSec int    `json:"elapsedSec"`
	Kind       string `json:"kind"`    // "system" | "entry" | "area" | "kill" | "team" | "item" | "story" | "chat" | "lastword" | "notice" | "ending" | "combat"
	Channel    string `json:"channel"` // "system" | "entry" | "broadcast" | "chat_public" | "chat_lastword" | "chat_story" | "chat_system" | "chat_notice"
	Sender     string `json:"sender,omitempty"`
	MapID      int    `json:"mapId,omitempty"`
	MapName    string `json:"mapName,omitempty"`
	Text       string `json:"text"`
}

// RoomNewsSnapshot serves the public read-only off-field progress monitor (/api/rooms/{id}/news).
type RoomNewsSnapshot struct {
	Room            RoomSummary      `json:"room"`
	QueryMode       string           `json:"queryMode"` // "last" | "all" | "chat"
	RestrictedNames []string         `json:"restrictedNames"`
	Hacked          bool             `json:"hacked"`
	Combo           bool             `json:"combo"`
	Duel            bool             `json:"duel"`
	TotalCount      int              `json:"totalCount"`
	Events          []MatchNewsEntry `json:"events"`
}

// ArchivedItemSnapshot stores a single weapon, armor piece, accessory, or bag item at match end.
type ArchivedItemSnapshot struct {
	Slot      string   `json:"slot"` // "weapon"|"body"|"head"|"arm"|"foot"|"accessory"|"bag1".."bag6"
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	KindLabel string   `json:"kindLabel,omitempty"`
	Effect    int      `json:"effect"`
	Stack     int      `json:"stack"`
	Flags     []string `json:"flags,omitempty"`
}

// WinnerActorSnapshot preserves a complete read-only character profile of a match winner at game end,
// matching legacy MySQL `winners` rows + `profile.htm` display parity.
type WinnerActorSnapshot struct {
	ActorID        uint64                 `json:"actorId"`
	UserID         int64                  `json:"userId,omitempty"`
	Name           string                 `json:"name"`
	Avatar         string                 `json:"avatar"`
	Gender         string                 `json:"gender"` // "m" | "f"
	ActiveTitle    string                 `json:"activeTitle,omitempty"`
	ActiveTitleCss string                 `json:"activeTitleCss,omitempty"`
	ClubID         int                    `json:"clubId"`
	ClubName       string                 `json:"clubName"`
	TeamID         string                 `json:"teamId,omitempty"`
	Level          int                    `json:"level"`
	Exp            int                    `json:"exp"`
	HP             int                    `json:"hp"`
	MaxHP          int                    `json:"maxHp"`
	SP             int                    `json:"sp"`
	MaxSP          int                    `json:"maxSp"`
	SS             int                    `json:"ss"`
	MaxSS          int                    `json:"maxSs"`
	Att            int                    `json:"att"`
	Def            int                    `json:"def"`
	BaseAtt        int                    `json:"baseAtt"`
	BaseDef        int                    `json:"baseDef"`
	Money          int                    `json:"money"`
	Rage           int                    `json:"rage"`
	RP             int                    `json:"rp"`
	Kills          int                    `json:"kills"`
	DamageDealt    int                    `json:"damageDealt"`
	SurvivalSec    int                    `json:"survivalSec"`
	StanceIdx      int                    `json:"stanceIdx"`
	Injuries       string                 `json:"injuries,omitempty"`
	Ailments       string                 `json:"ailments,omitempty"`
	MapID          int                    `json:"mapId"`
	MapName        string                 `json:"mapName"`
	Motto          string                 `json:"motto,omitempty"`
	Proficiencies  map[string]int         `json:"proficiencies"`
	WeaponName     string                 `json:"weaponName"`
	WeaponEffect   int                    `json:"weaponEffect"`
	WeaponStack    int                    `json:"weaponStack"`
	Equipment      []ArchivedItemSnapshot `json:"equipment"`
	Bag            []ArchivedItemSnapshot `json:"bag"`
}

// MatchArchiveSnapshot bundles end-of-match winner profiles, match honors, and full event history.
type MatchArchiveSnapshot struct {
	DurationSec    int                   `json:"durationSec"`
	ValidPlayers   int                   `json:"validPlayers"`
	HighDamage     int                   `json:"highDamage"`
	HighPlayer     string                `json:"highPlayer,omitempty"`
	HighKills      int                   `json:"highKills"`
	HighKillPlayer string                `json:"highKillPlayer,omitempty"`
	Winners        []WinnerActorSnapshot `json:"winners,omitempty"`
	News           []MatchNewsEntry      `json:"news,omitempty"`
}

func clubDisplayName(clubID int) string {
	switch clubID {
	case 1:
		return "街头霸王 (WP)"
	case 2:
		return "见敌必斩 (WK)"
	case 3:
		return "灌篮高手 (WC)"
	case 4:
		return "狙击鹰眼 (WG)"
	case 5:
		return "拆弹专家 (WD)"
	case 9:
		return "超能力者 (WF)"
	default:
		if clubID > 0 {
			return fmt.Sprintf("社团 #%d", clubID)
		}
		return "无社团"
	}
}

func itemKindShortLabel(kind string) string {
	k := strings.TrimSpace(kind)
	switch {
	case strings.HasPrefix(k, "WP"):
		return "殴器"
	case strings.HasPrefix(k, "WK"):
		return "斩器"
	case strings.HasPrefix(k, "WG"):
		return "射器"
	case strings.HasPrefix(k, "WJ"):
		return "重枪"
	case strings.HasPrefix(k, "WC"):
		return "投器"
	case strings.HasPrefix(k, "WD"):
		return "爆物"
	case strings.HasPrefix(k, "WF"):
		return "灵器"
	case k == "WN":
		return "空手"
	case k == "DB":
		return "身体"
	case k == "DH":
		return "头部"
	case k == "DA":
		return "手臂"
	case k == "DF":
		return "足部"
	case strings.HasPrefix(k, "A"):
		return "饰物"
	case strings.HasPrefix(k, "H"):
		return "补给"
	case strings.HasPrefix(k, "P"):
		return "毒物"
	case strings.HasPrefix(k, "G"):
		return "弹药"
	case strings.HasPrefix(k, "T"):
		return "陷阱"
	case strings.HasPrefix(k, "Y"), strings.HasPrefix(k, "Z"), strings.HasPrefix(k, "X"):
		return "特殊"
	default:
		return k
	}
}

func classifyNewsKind(explicitKind, channel, text string) string {
	if explicitKind != "" {
		return explicitKind
	}
	switch channel {
	case "entry":
		return "entry"
	case "system":
		return "system"
	case "chat_public":
		return "chat"
	case "chat_lastword":
		return "lastword"
	case "chat_story":
		return "story"
	case "chat_notice":
		return "notice"
	case "chat_system":
		if strings.Contains(text, "增加禁区") || strings.Contains(text, "禁区") || strings.Contains(text, "连斗") || strings.Contains(text, "死斗") {
			return "area"
		}
		return "system"
	}
	switch {
	case strings.HasPrefix(text, "【终局"):
		return "ending"
	case strings.Contains(text, "禁推进") || strings.Contains(text, "禁区") || strings.Contains(text, "连斗") || strings.Contains(text, "死斗") || strings.Contains(text, "控制模块"):
		return "area"
	case strings.Contains(text, "【击杀播报】") || strings.Contains(text, "【阵亡播报】") || strings.Contains(text, "毒发身亡") || strings.Contains(text, "身亡") || strings.Contains(text, "挂机斩杀") || strings.Contains(text, "炸得粉身碎骨"):
		return "kill"
	case strings.HasPrefix(text, "【组队】"):
		return "team"
	case strings.HasPrefix(text, "【临终遗言"):
		return "lastword"
	case strings.HasPrefix(text, "【全服管理员公告】") || strings.HasPrefix(text, "【管理员重置】"):
		return "notice"
	case strings.Contains(text, "伤害】") || strings.Contains(text, "一击】") || strings.Contains(text, "重创播报") || strings.Contains(text, "高伤"):
		return "combat"
	case strings.HasPrefix(text, "【歌声回响") || strings.HasPrefix(text, "【种火") || strings.HasPrefix(text, "【增援") || strings.HasPrefix(text, "【一阶段") || strings.HasPrefix(text, "【二阶段") || strings.HasPrefix(text, "【电掣") || strings.HasPrefix(text, "【多面体") || strings.HasPrefix(text, "【数据碎片"):
		return "item"
	default:
		return "system"
	}
}

func (w *SimWorld) resetNewsLocked() {
	if w == nil {
		return
	}
	w.newsSeq = 0
	w.newsFeed = make([]MatchNewsEntry, 0, 64)
	msg := fmt.Sprintf("本回战局正式开启（初始 %d 禁｜初始天气：%s）。", w.Match.RestrictedCount, WeatherName(w.Match.WeatherID))
	w.recordNewsLocked("system", "system", "", 0, "", msg)
}

func (w *SimWorld) recordNewsLocked(kind, channel, sender string, mapID int, mapName, text string) {
	if w == nil {
		return
	}
	cleanText := strings.TrimSpace(text)
	if cleanText == "" || channel == "chat_team" {
		return
	}
	w.newsSeq++
	elapsed := int(w.SimTimeSec - w.Match.StartedAtSimSec)
	if elapsed < 0 {
		elapsed = 0
	}
	entry := MatchNewsEntry{
		Seq:        w.newsSeq,
		Timestamp:  time.Now().Unix(),
		ElapsedSec: elapsed,
		Kind:       classifyNewsKind(kind, channel, cleanText),
		Channel:    channel,
		Sender:     sender,
		MapID:      mapID,
		MapName:    mapName,
		Text:       cleanText,
	}
	if len(w.newsFeed) >= maxMatchNewsEntries {
		if len(w.newsFeed) > 1 {
			copy(w.newsFeed[1:], w.newsFeed[2:])
			w.newsFeed[len(w.newsFeed)-1] = entry
		} else {
			w.newsFeed = append(w.newsFeed[:0], entry)
		}
		return
	}
	w.newsFeed = append(w.newsFeed, entry)
}

func isNewsTimelineEntry(e MatchNewsEntry) bool {
	switch e.Channel {
	case "broadcast", "entry", "system":
		return true
	default:
		return false
	}
}

func isPublicChatEntry(e MatchNewsEntry) bool {
	switch e.Channel {
	case "chat_public", "chat_lastword", "chat_story", "chat_system", "chat_notice":
		return true
	default:
		return false
	}
}

// ExportRoomNews returns a read-only view of the current room's restriction metadata and public event log.
// Supported queryMode values mirror legacy news.php: "last" (default 50), "all", "chat".
func (w *SimWorld) ExportRoomNews(summary RoomSummary, queryMode string, limit int) RoomNewsSnapshot {
	mode := strings.ToLower(strings.TrimSpace(queryMode))
	if mode != "all" && mode != "chat" {
		mode = "last"
	}
	if limit <= 0 {
		if mode == "last" {
			limit = 50
		} else if mode == "chat" {
			limit = 80
		} else {
			limit = 1000
		}
	}
	if limit > maxMatchNewsEntries {
		limit = maxMatchNewsEntries
	}

	w.mu.Lock()
	restricted := make([]string, 0, w.Match.RestrictedCount)
	limitIdx := w.Match.RestrictedCount
	if limitIdx > len(w.Match.AreaOrder) {
		limitIdx = len(w.Match.AreaOrder)
	}
	for i := 0; i < limitIdx; i++ {
		mid := w.Match.AreaOrder[i]
		if z := w.zones[mid]; z != nil {
			restricted = append(restricted, z.Meta.Name)
		}
	}
	hacked := w.Match.Hacked || w.Match.HackLeftSec > 0
	combo := w.Match.Phase == MatchPhaseCombo || w.Match.Phase == MatchPhaseStopEntry
	duel := w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted

	filtered := make([]MatchNewsEntry, 0, len(w.newsFeed))
	for i := len(w.newsFeed) - 1; i >= 0; i-- {
		e := w.newsFeed[i]
		if mode == "chat" {
			if !isPublicChatEntry(e) {
				continue
			}
		} else {
			if !isNewsTimelineEntry(e) {
				continue
			}
		}
		filtered = append(filtered, e)
	}
	w.mu.Unlock()

	total := len(filtered)
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}

	return RoomNewsSnapshot{
		Room:            summary,
		QueryMode:       mode,
		RestrictedNames: restricted,
		Hacked:          hacked,
		Combo:           combo,
		Duel:            duel,
		TotalCount:      total,
		Events:          filtered,
	}
}

func (w *SimWorld) buildWinnerSnapshotLocked(a *Actor) WinnerActorSnapshot {
	var uid int64
	var gender, motto, title, titleCss string
	var survSec, dmgDealt int
	if a.Player != nil {
		uid = a.Player.UserID
		gender = a.Player.Gender
		motto = a.Player.Motto
		title = a.Player.ActiveTitle
		titleCss = a.Player.ActiveTitleCss
		survSec = int(a.Player.SurvivalSec)
		dmgDealt = a.Player.DamageDealt
	}
	if gender != "m" && gender != "f" {
		gender = "f"
	}
	if title == "" {
		title = "参展者"
		titleCss = "tgrey"
	}
	mapName := "常磐市"
	if z := w.zones[a.MapID]; z != nil && z.Meta.Name != "" {
		mapName = z.Meta.Name
	}
	profs := make(map[string]int, len(a.Proficiencies))
	for k, v := range a.Proficiencies {
		profs[k] = v
	}

	slots := []string{"weapon", "body", "head", "arm", "foot", "accessory"}
	eqSnap := make([]ArchivedItemSnapshot, 0, len(slots))
	var wepName string
	var wepEff, wepStk int
	for _, sl := range slots {
		if it := a.Equipment[sl]; it != nil && it.Name != "" {
			eqSnap = append(eqSnap, ArchivedItemSnapshot{
				Slot:      sl,
				Name:      it.Name,
				Kind:      it.Kind,
				KindLabel: itemKindShortLabel(it.Kind),
				Effect:    it.Effect,
				Stack:     it.Stack,
				Flags:     append([]string(nil), it.Flags...),
			})
			if sl == "weapon" {
				wepName = it.Name
				wepEff = it.Effect
				wepStk = it.Stack
			}
		}
	}
	if wepName == "" {
		wepName = "空手"
	}

	bagSnap := make([]ArchivedItemSnapshot, 0, len(a.Inventory))
	for idx, it := range a.Inventory {
		if idx >= 6 {
			break
		}
		if it.Name == "" {
			continue
		}
		bagSnap = append(bagSnap, ArchivedItemSnapshot{
			Slot:      fmt.Sprintf("bag%d", idx+1),
			Name:      it.Name,
			Kind:      it.Kind,
			KindLabel: itemKindShortLabel(it.Kind),
			Effect:    it.Effect,
			Stack:     it.Stack,
			Flags:     append([]string(nil), it.Flags...),
		})
	}

	return WinnerActorSnapshot{
		ActorID:        a.ID,
		UserID:         uid,
		Name:           a.Name,
		Avatar:         a.Avatar,
		Gender:         gender,
		ActiveTitle:    title,
		ActiveTitleCss: titleCss,
		ClubID:         a.ClubID,
		ClubName:       clubDisplayName(a.ClubID),
		TeamID:         a.TeamID,
		Level:          a.Level,
		Exp:            a.Exp,
		HP:             a.HP,
		MaxHP:          a.MaxHP,
		SP:             a.SP,
		MaxSP:          a.MaxSP,
		SS:             a.SS,
		MaxSS:          a.MaxSS,
		Att:            w.effectiveAtt(a),
		Def:            w.effectiveDef(a),
		BaseAtt:        a.BaseAtt,
		BaseDef:        a.BaseDef,
		Money:          a.Money,
		Rage:           a.Rage,
		RP:             a.RP,
		Kills:          a.Kills,
		DamageDealt:    dmgDealt,
		SurvivalSec:    survSec,
		StanceIdx:      a.StanceIdx,
		Injuries:       a.Injuries,
		Ailments:       a.Ailments,
		MapID:          a.MapID,
		MapName:        mapName,
		Motto:          motto,
		Proficiencies:  profs,
		WeaponName:     wepName,
		WeaponEffect:   wepEff,
		WeaponStack:    wepStk,
		Equipment:      eqSnap,
		Bag:            bagSnap,
	}
}

// ExportMatchArchiveSnapshot captures full end-of-match honors, winning actor snapshots,
// and deduplicated public news + chat history for persistent storage in SQLite.
func (w *SimWorld) ExportMatchArchiveSnapshot() MatchArchiveSnapshot {
	w.mu.Lock()
	defer w.mu.Unlock()

	durSec := int(w.SimTimeSec - w.Match.StartedAtSimSec)
	if durSec < 0 {
		durSec = 0
	}

	var humans []*Actor
	for _, a := range w.actors {
		if a == nil || a.IsBot {
			continue
		}
		humans = append(humans, a)
	}
	sort.Slice(humans, func(i, j int) bool {
		if humans[i].Kills != humans[j].Kills {
			return humans[i].Kills > humans[j].Kills
		}
		if humans[i].Level != humans[j].Level {
			return humans[i].Level > humans[j].Level
		}
		return humans[i].ID < humans[j].ID
	})

	highKills := 0
	highKillPlayer := ""
	if len(humans) > 0 && humans[0].Kills > 0 {
		highKills = humans[0].Kills
		highKillPlayer = humans[0].Name
	}

	var winners []WinnerActorSnapshot
	if w.Match.WinMode != 0 && w.Match.WinMode != 1 && w.Match.WinMode != 4 && w.Match.WinMode != 6 {
		seen := make(map[uint64]bool, len(w.Match.WinnerIDs))
		for _, wid := range w.Match.WinnerIDs {
			if wid == 0 || seen[wid] {
				continue
			}
			if a := w.actors[wid]; a != nil && !a.IsBot {
				seen[wid] = true
				winners = append(winners, w.buildWinnerSnapshotLocked(a))
			}
		}
	}

	// Copy chronological news archive (newest-first display handled by API/frontend).
	newsCopy := make([]MatchNewsEntry, 0, len(w.newsFeed))
	for _, e := range w.newsFeed {
		newsCopy = append(newsCopy, e)
	}

	return MatchArchiveSnapshot{
		DurationSec:    durSec,
		ValidPlayers:   w.Match.ValidPlayers,
		HighDamage:     w.Match.HighDamage,
		HighPlayer:     w.Match.HighPlayer,
		HighKills:      highKills,
		HighKillPlayer: highKillPlayer,
		Winners:        winners,
		News:           newsCopy,
	}
}
