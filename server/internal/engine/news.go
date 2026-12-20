package engine

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"dts2d/internal/protocol"
)

const (
	maxMatchNewsEntries     = 2500
	legacyCrimzonNewsNotice = "“各位仍在努力奋战，真不错啊。就继续为了「我们」和「你们自己」战斗吧！以下是到现在为止的游戏状况。请各位再接再厉。”"
)

// MatchNewsEntry records one timestamped public match progress event or public chat line.
// Private team chat and private solo search logs are never written here.
type MatchNewsEntry struct {
	Seq        uint64 `json:"seq"`
	Timestamp  int64  `json:"timestamp"`
	ElapsedSec int    `json:"elapsedSec"`
	Kind       string `json:"kind"`               // "system" | "entry" | "area" | "kill" | "team" | "item" | "story" | "chat" | "lastword" | "notice" | "ending" | "combat"
	NewsType   string `json:"newsType,omitempty"` // legacy addnews code e.g. "newgame","newpc","addarea","death22","damage","itemmix",...
	Channel    string `json:"channel"`            // "system" | "entry" | "broadcast" | "chat_public" | "chat_lastword" | "chat_story" | "chat_system" | "chat_notice"
	Sender     string `json:"sender,omitempty"`
	MapID      int    `json:"mapId,omitempty"`
	MapName    string `json:"mapName,omitempty"`
	Text       string `json:"text"`
	LastWord   string `json:"lastWord,omitempty"`
}

// RoomNewsQuery configures server-side filtering and cursor pagination for /api/rooms/{id}/news.
type RoomNewsQuery struct {
	Mode     string
	Kind     string
	Limit    int
	AfterSeq uint64
}

// RoomExtraHeadline provides the authoritative front-page extra stamp, copy, focus landmark,
// weather telemetry, and deterministic seed computed directly from the room's news & match state.
type RoomExtraHeadline struct {
	Stamp             string `json:"stamp"`     // "预告" | "简报" | "号外" | "急报" | "震惊" | "重磅" | "终局"
	StampTone         string `json:"stampTone"` // "preview" | "brief" | "extra" | "urgent" | "shock" | "bombshell" | "ended"
	Headline          string `json:"headline"`
	Lead              string `json:"lead"`
	Caption           string `json:"caption"`
	SeedInt           uint32 `json:"seedInt"`
	SeedCode          string `json:"seedCode"`
	WeatherID         int    `json:"weatherId"`
	WeatherName       string `json:"weatherName"`
	FocusMapID        int    `json:"focusMapId"`
	FocusMapName      string `json:"focusMapName"`
	RestrictStage     int    `json:"restrictStage"`
	RestrictedCount   int    `json:"restrictedCount"`
	TotalMaps         int    `json:"totalMaps"`
	Hacked            bool   `json:"hacked,omitempty"`
	Phase             string `json:"phase"`
	Kills             int    `json:"kills"`
	AlivePlayers      int    `json:"alivePlayers"`
	ValidPlayers      int    `json:"validPlayers"`
	TopPlayerKills    int    `json:"topPlayerKills,omitempty"`
	TopPlayerKiller   string `json:"topPlayerKiller,omitempty"`
	RedDefeated       bool   `json:"redDefeated,omitempty"`
	RedDefeatedBy     string `json:"redDefeatedBy,omitempty"`
	RedDefeatedTarget string `json:"redDefeatedTarget,omitempty"`
	RedDefeatedMap    string `json:"redDefeatedMap,omitempty"`
	LatestEventKind   string `json:"latestEventKind,omitempty"`
}

// RoomNewsSnapshot serves the public read-only off-field progress monitor (/api/rooms/{id}/news).
type RoomNewsSnapshot struct {
	Room            RoomSummary        `json:"room"`
	QueryMode       string             `json:"queryMode"` // "last" | "all" | "chat"
	KindFilter      string             `json:"kindFilter,omitempty"`
	LatestSeq       uint64             `json:"latestSeq"`
	Counts          map[string]int     `json:"counts,omitempty"`
	NewsNotice      string             `json:"newsNotice,omitempty"`
	RestrictedNames []string           `json:"restrictedNames"`
	Hacked          bool               `json:"hacked"`
	Combo           bool               `json:"combo"`
	Duel            bool               `json:"duel"`
	Extra           *RoomExtraHeadline `json:"extra,omitempty"`
	TotalCount      int                `json:"totalCount"`
	Events          []MatchNewsEntry   `json:"events"`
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
	ActorID        uint64                    `json:"actorId"`
	UserID         int64                     `json:"userId,omitempty"`
	Name           string                    `json:"name"`
	Avatar         string                    `json:"avatar"`
	Gender         string                    `json:"gender"` // "m" | "f"
	ActiveTitleID  int                       `json:"activeTitleId,omitempty"`
	ActiveTitle    string                    `json:"activeTitle,omitempty"`
	ActiveTitleCss string                    `json:"activeTitleCss,omitempty"`
	ClubID         int                       `json:"clubId"`
	ClubName       string                    `json:"clubName"`
	TeamID         string                    `json:"teamId,omitempty"`
	Level          int                       `json:"level"`
	Exp            int                       `json:"exp"`
	HP             int                       `json:"hp"`
	MaxHP          int                       `json:"maxHp"`
	SP             int                       `json:"sp"`
	MaxSP          int                       `json:"maxSp"`
	SS             int                       `json:"ss"`
	MaxSS          int                       `json:"maxSs"`
	Att            int                       `json:"att"`
	Def            int                       `json:"def"`
	BaseAtt        int                       `json:"baseAtt"`
	BaseDef        int                       `json:"baseDef"`
	Money          int                       `json:"money"`
	Rage           int                       `json:"rage"`
	RP             int                       `json:"rp"`
	Kills          int                       `json:"kills"`
	PlayerKills    int                       `json:"playerKills,omitempty"`
	NpcKills       protocol.NpcTierKillsView `json:"npcKills"`
	DamageDealt    int                       `json:"damageDealt"`
	DamageTaken    int                       `json:"damageTaken,omitempty"`
	MaxDamage      int                       `json:"maxDamage,omitempty"`
	SurvivalSec    int                       `json:"survivalSec"`
	StanceIdx      int                       `json:"stanceIdx"`
	Injuries       string                    `json:"injuries,omitempty"`
	Ailments       string                    `json:"ailments,omitempty"`
	MapID          int                       `json:"mapId"`
	MapName        string                    `json:"mapName"`
	WeatherName    string                    `json:"weatherName,omitempty"`
	Motto          string                    `json:"motto,omitempty"`
	Manifesto      string                    `json:"manifesto,omitempty"`
	Proficiencies  map[string]int            `json:"proficiencies"`
	WeaponName     string                    `json:"weaponName"`
	WeaponEffect   int                       `json:"weaponEffect"`
	WeaponStack    int                       `json:"weaponStack"`
	Equipment      []ArchivedItemSnapshot    `json:"equipment"`
	Bag            []ArchivedItemSnapshot    `json:"bag"`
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

// ClubDisplayName exposes the canonical display label for a base/advanced club ID.
func ClubDisplayName(clubID int) string {
	return clubDisplayName(clubID)
}

// ItemKindShortLabel exposes the concise Chinese category label for an item kind code.
func ItemKindShortLabel(kind string) string {
	return itemKindShortLabel(kind)
}

func classifyNewsTypeKind(newsType string) string {
	nt := strings.TrimSpace(newsType)
	if nt == "" {
		return ""
	}
	if strings.HasPrefix(nt, "death") {
		return "kill"
	}
	if strings.HasPrefix(nt, "end") {
		return "ending"
	}
	switch nt {
	case "gameover", "roomgameover":
		return "ending"
	case "newgame", "newroomgame":
		return "system"
	case "newpc", "newgm":
		return "entry"
	case "teammake", "teamjoin", "teamquit":
		return "team"
	case "addarea", "combo", "comboupdate", "duel", "duelkey", "hack", "hack2", "csl_hack", "csl_addarea", "sysaddarea", "syshackchg", "sysgschg":
		return "area"
	case "damage", "poison", "trap", "trapmiss", "trapdef":
		return "combat"
	case "itemmix", "syncmix", "overmix", "mixfail", "newwep", "newwep2", "present", "corpseclear",
		"wthchange", "wthfail", "csl_wthchange", "song", "getsk", "key0", "key1", "key2", "key3",
		"fsmove", "keyuu", "npcmove":
		return "item"
	case "secphase", "thiphase", "dfphase", "evonpc", "addnpc", "addnpcs":
		return "story"
	case "chat_public":
		return "chat"
	case "chat_lastword":
		return "lastword"
	case "chat_story":
		return "story"
	case "chat_notice":
		return "notice"
	default:
		return ""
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
	case strings.Contains(text, "【击杀播报】") || strings.Contains(text, "【阵亡播报】") || strings.Contains(text, "毒发身亡") || strings.Contains(text, "身亡") || strings.Contains(text, "挂机斩杀") || strings.Contains(text, "炸得粉身碎骨") || strings.Contains(text, "抹消意识"):
		return "kill"
	case strings.HasPrefix(text, "【组队】"):
		return "team"
	case strings.HasPrefix(text, "【临终遗言"):
		return "lastword"
	case strings.HasPrefix(text, "【全服管理员公告】") || strings.HasPrefix(text, "【管理员重置】"):
		return "notice"
	case strings.Contains(text, "伤害】") || strings.Contains(text, "一击】") || strings.Contains(text, "重创播报") || strings.Contains(text, "高伤") || strings.Contains(text, "陷阱") || strings.Contains(text, "毒物"):
		return "combat"
	case strings.HasPrefix(text, "【歌声回响") || strings.HasPrefix(text, "【种火") || strings.HasPrefix(text, "【增援") || strings.HasPrefix(text, "【一阶段") || strings.HasPrefix(text, "【二阶段") || strings.HasPrefix(text, "【电掣") || strings.HasPrefix(text, "【多面体") || strings.HasPrefix(text, "【数据碎片") || strings.HasPrefix(text, "【道具合成") || strings.HasPrefix(text, "【同调合成") || strings.HasPrefix(text, "【超量合成") || strings.HasPrefix(text, "【礼盒开启") || strings.HasPrefix(text, "【武器改造") || strings.HasPrefix(text, "【宝石强化") || strings.HasPrefix(text, "【清理战场") || strings.HasPrefix(text, "【气象") || strings.HasPrefix(text, "【技能研读"):
		return "item"
	default:
		return "system"
	}
}

func (w *SimWorld) openingNewsSpecLocked() (newsType, msg string) {
	rn := w.roundNum
	if rn <= 0 {
		rn = 1
	}
	if w.Mode == "standard" {
		return "newgame", fmt.Sprintf("第 %d 回 ACFUN 大逃杀开始了（初始 %d 禁｜初始天气：%s）。", rn, w.Match.RestrictedCount, WeatherName(w.Match.WeatherID))
	}
	return "newroomgame", fmt.Sprintf("第 %d 回 ACFUN 大逃杀（快速房）开始了（初始 %d 禁｜初始天气：%s）。", rn, w.Match.RestrictedCount, WeatherName(w.Match.WeatherID))
}

func (w *SimWorld) SetRoundNum(n int) {
	if w == nil || n <= 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.roundNum = n
	if len(w.newsFeed) == 1 && (w.newsFeed[0].NewsType == "newgame" || w.newsFeed[0].NewsType == "newroomgame") {
		nt, msg := w.openingNewsSpecLocked()
		w.newsFeed[0].NewsType = nt
		w.newsFeed[0].Text = msg
	}
}

func (w *SimWorld) resetNewsLocked() {
	if w == nil {
		return
	}
	w.newsSeq = 0
	w.newsFeed = make([]MatchNewsEntry, 0, 64)
	nt, msg := w.openingNewsSpecLocked()
	w.recordTypedNewsLocked(nt, "system", "system", "", 0, "", msg, "")
}

func (w *SimWorld) actorLastWordLocked(target *Actor) (lw string, suffix string) {
	if target == nil {
		return "", ""
	}
	if !target.IsBot {
		if target.Player != nil {
			lw = strings.TrimSpace(target.Player.LastWord)
		}
		if lw == "" {
			return "", fmt.Sprintf(" 【%s 什么都没说就死去了】", target.Name)
		}
		return lw, fmt.Sprintf(" 【%s：“%s”】", target.Name, lw)
	}
	lw = strings.TrimSpace(w.lookupNpcLastWordLocked(target))
	if lw == "" {
		return "", ""
	}
	return lw, fmt.Sprintf(" 【%s：“%s”】", target.Name, lw)
}

func (w *SimWorld) recordNewsLocked(kind, channel, sender string, mapID int, mapName, text string) {
	w.recordTypedNewsLocked("", kind, channel, sender, mapID, mapName, text, "")
}

func (w *SimWorld) recordTypedNewsLocked(newsType, kind, channel, sender string, mapID int, mapName, text, lastWord string) {
	if w == nil {
		return
	}
	cleanText := strings.TrimSpace(text)
	if cleanText == "" || channel == "chat_team" {
		return
	}
	resolvedKind := strings.TrimSpace(kind)
	if resolvedKind == "" {
		resolvedKind = classifyNewsTypeKind(newsType)
	}
	resolvedKind = classifyNewsKind(resolvedKind, channel, cleanText)
	w.newsSeq++
	elapsed := int(w.SimTimeSec - w.Match.StartedAtSimSec)
	if elapsed < 0 {
		elapsed = 0
	}
	entry := MatchNewsEntry{
		Seq:        w.newsSeq,
		Timestamp:  time.Now().Unix(),
		ElapsedSec: elapsed,
		Kind:       resolvedKind,
		NewsType:   strings.TrimSpace(newsType),
		Channel:    channel,
		Sender:     sender,
		MapID:      mapID,
		MapName:    mapName,
		Text:       cleanText,
		LastWord:   strings.TrimSpace(lastWord),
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

func (w *SimWorld) broadcastTypedNewsLocked(newsType, kind, text, lastWord string) {
	w.recordTypedNewsLocked(newsType, kind, "broadcast", "", 0, "", text, lastWord)
	for _, a := range w.actors {
		if !a.IsBot && a.Player != nil && !a.Player.Disconnected {
			w.pushLog(a.ID, "broadcast", text)
		}
	}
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

func newsKindFilterGroup(kindFilter string) func(MatchNewsEntry) bool {
	k := strings.ToLower(strings.TrimSpace(kindFilter))
	switch k {
	case "", "all":
		return nil
	case "entry":
		return func(e MatchNewsEntry) bool { return e.Kind == "entry" || e.Kind == "team" }
	case "item":
		return func(e MatchNewsEntry) bool { return e.Kind == "item" || e.Kind == "story" || e.Kind == "notice" }
	case "kill":
		return func(e MatchNewsEntry) bool { return e.Kind == "kill" || e.Kind == "combat" || e.Kind == "ending" }
	default:
		return func(e MatchNewsEntry) bool { return e.Kind == k }
	}
}

func (w *SimWorld) resolveFocusMapLocked() (int, string) {
	if w.Match.RedDefeated && strings.TrimSpace(w.Match.RedDefeatedMap) != "" {
		targetName := strings.TrimSpace(w.Match.RedDefeatedMap)
		for mid, z := range w.zones {
			if z != nil && strings.TrimSpace(z.Meta.Name) == targetName {
				return mid, targetName
			}
		}
		return 0, targetName
	}

	for i := len(w.newsFeed) - 1; i >= 0; i-- {
		e := w.newsFeed[i]
		if !isNewsTimelineEntry(e) {
			continue
		}
		if e.MapName != "" {
			if e.MapID >= 0 && w.zones[e.MapID] != nil {
				return e.MapID, w.zones[e.MapID].Meta.Name
			}
			for mid, z := range w.zones {
				if z != nil && z.Meta.Name == e.MapName {
					return mid, e.MapName
				}
			}
		}
		if e.MapID > 0 {
			if z := w.zones[e.MapID]; z != nil && z.Meta.Name != "" {
				return e.MapID, z.Meta.Name
			}
		}
	}

	if nextIDs := w.Match.NextRestrictMapIDs(); len(nextIDs) > 0 {
		if z := w.zones[nextIDs[0]]; z != nil && z.Meta.Name != "" {
			return nextIDs[0], z.Meta.Name
		}
	}

	if len(w.zoneOrder) > 0 {
		rn := w.roundNum
		if rn < 0 {
			rn = -rn
		}
		mid := w.zoneOrder[rn%len(w.zoneOrder)]
		if z := w.zones[mid]; z != nil && z.Meta.Name != "" {
			return mid, z.Meta.Name
		}
	}

	if z := w.zones[0]; z != nil && z.Meta.Name != "" {
		return 0, z.Meta.Name
	}
	return 0, "无月之影"
}

func (w *SimWorld) buildExtraHeadlineLocked(summary RoomSummary) *RoomExtraHeadline {
	roundNum := summary.RoundNum
	if roundNum <= 0 {
		roundNum = w.roundNum
	}
	if roundNum <= 0 {
		roundNum = 1
	}

	phase := string(w.Match.Phase)
	if summary.Phase != "" {
		phase = summary.Phase
	}

	weatherID := w.Match.WeatherID
	weatherName := WeatherName(weatherID)
	focusMapID, focusMapName := w.resolveFocusMapLocked()

	restrictStage := w.Match.RestrictStage
	restrictedCount := w.Match.RestrictedCount
	totalMaps := len(w.Match.AreaOrder)
	if totalMaps <= 0 {
		totalMaps = len(w.zones)
	}
	hacked := w.Match.Hacked || w.Match.HackLeftSec > 0
	kills := w.Match.DeadPlayers
	alivePlayers := w.Match.AlivePlayers
	validPlayers := w.Match.ValidPlayers
	topPK := w.Match.TopPlayerKills
	topPKName := strings.TrimSpace(w.Match.TopPlayerKiller)
	redDefeated := w.Match.RedDefeated
	redBy := strings.TrimSpace(w.Match.RedDefeatedBy)
	redTarget := strings.TrimSpace(w.Match.RedDefeatedTarget)
	if redTarget == "" {
		redTarget = "红暮"
	}
	redMap := strings.TrimSpace(w.Match.RedDefeatedMap)
	if redMap == "" {
		redMap = "无月之影"
	}

	latestEventKind := ""
	for i := len(w.newsFeed) - 1; i >= 0; i-- {
		if isNewsTimelineEntry(w.newsFeed[i]) {
			latestEventKind = w.newsFeed[i].Kind
			break
		}
	}

	roomLabel := "大房间"
	if w.Mode == "quick" {
		if summary.Name != "" {
			roomLabel = fmt.Sprintf("快速房「%s」", summary.Name)
		} else {
			roomLabel = "快速房间"
		}
	} else if w.Mode == "demo" {
		roomLabel = "演习房"
	}

	nextStr := focusMapName
	if len(summary.UpcomingRestrictNames) > 0 && len(summary.UpcomingRestrictNames[0]) > 0 {
		lim := len(summary.UpcomingRestrictNames[0])
		if lim > 3 {
			lim = 3
		}
		nextStr = strings.Join(summary.UpcomingRestrictNames[0][:lim], "、")
	}

	isPreview := phase == "waiting" || phase == "preparing" || (phase == string(MatchPhaseEnded) && summary.NextStartSec > 0)
	isEnded := phase == string(MatchPhaseEnded) && !isPreview
	comboStage := w.Match.Rules.ComboStage
	isComboActive := !isPreview && !isEnded &&
		(phase == string(MatchPhaseCombo) || phase == string(MatchPhaseDuel) || phase == string(MatchPhaseStopEntry) || (comboStage > 0 && restrictStage >= comboStage)) &&
		alivePlayers > 0

	var stamp, stampTone, headline, lead, caption string
	switch {
	case isPreview:
		stamp = "预告"
		stampTone = "preview"
		nextRound := roundNum
		if phase == string(MatchPhaseEnded) {
			nextRound = roundNum + 1
		}
		headline = fmt.Sprintf("第 %d 回虚拟幻境行动预告\n%s 气象与外围通道校验中", nextRound, focusMapName)
		prevHint := ""
		if summary.LastWinnerName != "" {
			prevHint = fmt.Sprintf("上回优胜者「%s」已归档，", summary.LastWinnerName)
		} else if summary.LastEndingTitle != "" {
			prevHint = fmt.Sprintf("上回以「%s」收束，", summary.LastEndingTitle)
		}
		lead = fmt.Sprintf("%s%s正待下一回倒计时开启，当前预报气象为「%s」。请各调查员提前整备资料并留意入场通道。", prevHint, roomLabel, weatherName)
		caption = fmt.Sprintf("%s · %s · 开局预告", focusMapName, weatherName)

	case isEnded:
		stamp = "终局"
		stampTone = "ended"
		headline = fmt.Sprintf("第 %d 回调查行动已收束\n虚拟幻境封存本局卷宗", roundNum)
		if w.Match.WinnerName != "" {
			lead = fmt.Sprintf("%s本回行动结束，优胜者「%s」记录已写入历史优胜档案。", roomLabel, w.Match.WinnerName)
		} else if w.Match.HighPlayer != "" {
			lead = fmt.Sprintf("%s本回行动结束，最高伤害由「%s」(%d) 保持，详情已归入终局档案。", roomLabel, w.Match.HighPlayer, w.Match.HighDamage)
		} else {
			lead = fmt.Sprintf("%s本回行动已结束，可查阅战况归档或整备开启下一回。", roomLabel)
		}
		caption = fmt.Sprintf("%s · %s · 行动归档", focusMapName, weatherName)

	case redDefeated:
		stamp = "重磅"
		stampTone = "bombshell"
		headline = fmt.Sprintf("号外重磅！「%s」于 %s 击破\n「%s」改写红杀防线态势", redTarget, redMap, redBy)
		lead = fmt.Sprintf("%s（%s）迎来决定性突破！调查员「%s」正面推倒了「%s」，%s周边时空波动剧烈震荡。", roomLabel, weatherName, redBy, redTarget, redMap)
		caption = fmt.Sprintf("%s · %s · 红暮击破", redMap, weatherName)

	case topPK > 3:
		stamp = "震惊"
		stampTone = "shock"
		killerLabel := topPKName
		if killerLabel == "" {
			killerLabel = "匿名猎杀者"
		}
		headline = fmt.Sprintf("「%s」单局连斩 %d 名参战者\n虚拟幻境发出高危交火通告", killerLabel, topPK)
		lead = fmt.Sprintf("在「%s」天气下的%s中，「%s」已连续击倒 %d 名参战者（当前场内存活 %d 人），各安全区警戒等级骤升。", weatherName, roomLabel, killerLabel, topPK, alivePlayers)
		caption = fmt.Sprintf("%s · %s · 连斩 %d 人", focusMapName, weatherName, topPK)

	case isComboActive:
		stamp = "急报"
		stampTone = "urgent"
		stageLabel := "连斗阶段"
		if phase == string(MatchPhaseDuel) {
			stageLabel = "死斗阶段"
		}
		highNote := "场上正迎来最终决战收敛。"
		if w.Match.HighPlayer != "" {
			highNote = fmt.Sprintf("当前最高伤害由「%s」保持。", w.Match.HighPlayer)
		}
		headline = fmt.Sprintf("%s进入%s\n%s 周边决战仍在持续", roomLabel, stageLabel, focusMapName)
		lead = fmt.Sprintf("在「%s」之下第 %d 禁外围通道逐步收紧，现存 %d 名参战者仍在场内对抗，%s", weatherName, restrictStage, alivePlayers, highNote)
		caption = fmt.Sprintf("%s · %s · %s", focusMapName, weatherName, stageLabel)

	case restrictStage >= 1:
		stamp = "号外"
		stampTone = "extra"
		headline = fmt.Sprintf("第 %d 禁封锁线向前推进\n禁区正向 %s 一带合拢", restrictStage, nextStr)
		highPart := ""
		if w.Match.HighPlayer != "" {
			highPart = fmt.Sprintf("「%s」暂居当前伤害榜首，", w.Match.HighPlayer)
		}
		lead = fmt.Sprintf("%s当前气象「%s」，已封锁 %d/%d 处区域，场上现存 %d 人。%s请留意下批 %s 禁区通告。", roomLabel, weatherName, restrictedCount, totalMaps, alivePlayers, highPart, nextStr)
		caption = fmt.Sprintf("%s · %s · 第 %d 禁", focusMapName, weatherName, restrictStage)

	default:
		stamp = "简报"
		stampTone = "brief"
		if validPlayers == 0 {
			headline = fmt.Sprintf("第 %d 回行动窗口已开启\n%s 外围暂呈静默态势", roundNum, focusMapName)
			lead = fmt.Sprintf("%s当前维持「%s」气象（%d 禁，已开放 %d/%d 处安全区），各街区暂未记录激烈交火，随时可切入现场。", roomLabel, weatherName, restrictStage, totalMaps-restrictedCount, totalMaps)
		} else {
			headline = fmt.Sprintf("%s 一带记录初期动向\n%s 列入下批禁区观察", focusMapName, nextStr)
			lead = fmt.Sprintf("%s当前为「%s」天气（%d 禁），已有 %d 名参战者投入探索，其中 %d 人仍在场内活动。", roomLabel, weatherName, restrictStage, validPlayers, alivePlayers)
		}
		caption = fmt.Sprintf("%s · %s · 初期简报", focusMapName, weatherName)
	}

	seedVal := uint32(roundNum*977 + kills*131 + topPK*223 + restrictedCount*37 + restrictStage*53 + weatherID*19 + focusMapID*11)
	if redDefeated {
		seedVal += 4099
	}
	if hacked {
		seedVal += 2027
	}
	suffix := ""
	if redDefeated {
		suffix = "-RD"
	} else if topPK > 3 {
		suffix = fmt.Sprintf("-PK%d", topPK)
	}
	seedCode := fmt.Sprintf("SEED #%d-Z%d-W%02d-M%02d%s", roundNum, restrictStage, weatherID, focusMapID, suffix)

	return &RoomExtraHeadline{
		Stamp:             stamp,
		StampTone:         stampTone,
		Headline:          headline,
		Lead:              lead,
		Caption:           caption,
		SeedInt:           seedVal,
		SeedCode:          seedCode,
		WeatherID:         weatherID,
		WeatherName:       weatherName,
		FocusMapID:        focusMapID,
		FocusMapName:      focusMapName,
		RestrictStage:     restrictStage,
		RestrictedCount:   restrictedCount,
		TotalMaps:         totalMaps,
		Hacked:            hacked,
		Phase:             phase,
		Kills:             kills,
		AlivePlayers:      alivePlayers,
		ValidPlayers:      validPlayers,
		TopPlayerKills:    topPK,
		TopPlayerKiller:   topPKName,
		RedDefeated:       redDefeated,
		RedDefeatedBy:     redBy,
		RedDefeatedTarget: redTarget,
		RedDefeatedMap:    redMap,
		LatestEventKind:   latestEventKind,
	}
}

// ExportRoomNews returns a read-only view of the current room's restriction metadata and public event log.
// Supported queryMode values mirror legacy news.php: "last" (default 50), "all", "chat".
func (w *SimWorld) ExportRoomNews(summary RoomSummary, queryMode string, limit int) RoomNewsSnapshot {
	return w.ExportRoomNewsFiltered(summary, RoomNewsQuery{
		Mode:  queryMode,
		Limit: limit,
	})
}

// ExportRoomNewsFiltered returns a read-only view supporting mode, kind category filter, category counts, and afterSeq cursor.
func (w *SimWorld) ExportRoomNewsFiltered(summary RoomSummary, q RoomNewsQuery) RoomNewsSnapshot {
	mode := strings.ToLower(strings.TrimSpace(q.Mode))
	if mode != "all" && mode != "chat" {
		mode = "last"
	}
	limit := q.Limit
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
	kindFilter := strings.ToLower(strings.TrimSpace(q.Kind))
	if kindFilter == "" || mode == "chat" {
		kindFilter = "all"
	}
	kindMatch := newsKindFilterGroup(kindFilter)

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
	latestSeq := w.newsSeq
	extra := w.buildExtraHeadlineLocked(summary)

	counts := map[string]int{
		"news":  0,
		"chat":  0,
		"area":  0,
		"kill":  0,
		"item":  0,
		"entry": 0,
	}
	filtered := make([]MatchNewsEntry, 0, len(w.newsFeed))
	for i := len(w.newsFeed) - 1; i >= 0; i-- {
		e := w.newsFeed[i]
		if isPublicChatEntry(e) {
			counts["chat"]++
		}
		if isNewsTimelineEntry(e) {
			counts["news"]++
			switch e.Kind {
			case "area":
				counts["area"]++
			case "kill", "combat", "ending":
				counts["kill"]++
			case "item", "story", "notice":
				counts["item"]++
			case "entry", "team":
				counts["entry"]++
			}
		}

		if q.AfterSeq > 0 && e.Seq <= q.AfterSeq {
			continue
		}
		if mode == "chat" {
			if !isPublicChatEntry(e) {
				continue
			}
		} else {
			if !isNewsTimelineEntry(e) {
				continue
			}
			if kindMatch != nil && !kindMatch(e) {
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
		KindFilter:      kindFilter,
		LatestSeq:       latestSeq,
		Counts:          counts,
		NewsNotice:      legacyCrimzonNewsNotice,
		RestrictedNames: restricted,
		Hacked:          hacked,
		Combo:           combo,
		Duel:            duel,
		Extra:           extra,
		TotalCount:      total,
		Events:          filtered,
	}
}

func (w *SimWorld) buildWinnerSnapshotLocked(a *Actor) WinnerActorSnapshot {
	var uid int64
	var titleID int
	var gender, motto, manifesto, title, titleCss string
	var survSec, dmgDealt, dmgTaken, maxDmg, playerKills int
	var npcKills protocol.NpcTierKillsView
	if a.Player != nil {
		uid = a.Player.UserID
		gender = a.Player.Gender
		motto = a.Player.Motto
		manifesto = a.Player.Manifesto
		titleID = a.Player.ActiveTitleID
		title = a.Player.ActiveTitle
		titleCss = a.Player.ActiveTitleCss
		survSec = int(a.Player.SurvivalSec)
		dmgDealt = a.Player.DamageDealt
		dmgTaken = a.Player.DamageTaken
		maxDmg = a.Player.MaxDamage
		playerKills = a.Player.PlayerKills
		npcKills = a.Player.NpcKills
	}
	if gender != "m" && gender != "f" {
		gender = "f"
	}
	if title == "" {
		title = "参展者"
		titleCss = "tgrey"
	}
	mapName := "虚拟幻境"
	if z := w.zones[a.MapID]; z != nil && z.Meta.Name != "" {
		mapName = z.Meta.Name
	}
	profs := make(map[string]int, len(a.Proficiencies))
	for k, v := range a.Proficiencies {
		profs[k] = v
	}

	slots := []string{"weapon", "offhand", "body", "head", "arm", "foot", "accessory"}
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
		ActiveTitleID:  titleID,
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
		PlayerKills:    playerKills,
		NpcKills:       npcKills,
		DamageDealt:    dmgDealt,
		DamageTaken:    dmgTaken,
		MaxDamage:      maxDmg,
		SurvivalSec:    survSec,
		StanceIdx:      a.StanceIdx,
		Injuries:       a.Injuries,
		Ailments:       a.Ailments,
		MapID:          a.MapID,
		MapName:        mapName,
		WeatherName:    WeatherName(w.Match.WeatherID),
		Motto:          motto,
		Manifesto:      manifesto,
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
