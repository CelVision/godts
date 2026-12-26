package engine

import (
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// SetMatchDBID stores the SQLite matches.id for the active match so ending reports can link manifesto edits.
func (w *SimWorld) SetMatchDBID(id int64) {
	w.mu.Lock()
	w.Match.MatchDBID = id
	w.mu.Unlock()
}

func parseDeathStateCode(code string) int {
	trimmed := strings.TrimPrefix(strings.TrimSpace(code), "death")
	n, err := strconv.Atoi(trimmed)
	if err != nil || n < 10 {
		return 10
	}
	return n
}

func (w *SimWorld) freezeDeathRecordLocked(a *Actor, stateCode int, cause, killerName, lastWord string) {
	if a == nil || a.IsBot || a.Player == nil {
		return
	}
	if stateCode < 10 {
		stateCode = 10
	}
	p := a.Player
	p.DeathStateCode = stateCode
	if cause == "" && w.gd != nil {
		if spec := w.gd.DeathReportsByID[stateCode]; spec != nil && spec.Title != "" {
			cause = spec.Title
		}
	}
	if cause == "" {
		cause = "莫名身亡"
	}
	p.DeathCause = cause
	p.KillerName = killerName
	p.DeathLastWord = lastWord
	p.FinalMapID = a.MapID
	if z := w.zones[a.MapID]; z != nil {
		p.FinalMapName = z.Meta.Name
	}
	p.FinalWeatherName = WeatherName(w.Match.WeatherID)
}

func (w *SimWorld) recordNpcKillTierLocked(killer *Actor, tier string) {
	if killer == nil || killer.IsBot || killer.Player == nil {
		return
	}
	nk := &killer.Player.NpcKills
	switch tier {
	case "minion":
		nk.Minion++
	case "hologram":
		nk.Hologram++
	case "artisan":
		nk.Artisan++
	case "boss":
		nk.Boss++
	default:
		nk.Special++
	}
	nk.Total++
}

// extractPlayerTimelineLocked filters existing w.newsFeed entries involving playerName
// so we reuse the match news feed directly instead of maintaining a separate ring buffer.
func (w *SimWorld) extractPlayerTimelineLocked(playerName string, maxItems int) []protocol.ReportTimelineEntry {
	if playerName == "" || len(w.newsFeed) == 0 {
		return nil
	}
	if maxItems <= 0 {
		maxItems = 8
	}
	quoted := "「" + playerName + "」"
	matched := make([]protocol.ReportTimelineEntry, 0, maxItems)
	for _, ev := range w.newsFeed {
		if !strings.Contains(ev.Text, quoted) && ev.Sender != playerName {
			continue
		}
		isFatal := strings.HasPrefix(ev.NewsType, "death")
		matched = append(matched, protocol.ReportTimelineEntry{
			ElapsedSec: ev.ElapsedSec,
			NewsType:   ev.NewsType,
			Text:       ev.Text,
			IsFatal:    isFatal,
		})
	}
	if len(matched) <= maxItems {
		return matched
	}
	// Preserve first event (entry) and latest (maxItems-1) events including fatal/ending line.
	out := make([]protocol.ReportTimelineEntry, 0, maxItems)
	out = append(out, matched[0])
	out = append(out, matched[len(matched)-(maxItems-1):]...)
	return out
}

func (w *SimWorld) snapshotActorEquipViewsLocked(a *Actor) []protocol.EquipSlotView {
	slots := []string{"weapon", "offhand", "body", "head", "arm", "foot", "accessory"}
	out := make([]protocol.EquipSlotView, 0, len(slots))
	for _, slot := range slots {
		if it := a.Equipment[slot]; it != nil && it.Name != "" {
			cp := it.Clone()
			_ = cp.Compile()
			out = append(out, protocol.EquipSlotView{
				Slot:        slot,
				TemplateID:  cp.TemplateID,
				ItemID:      cp.ItemID,
				OriginName:  cp.OriginName,
				EnhanceLv:   cp.EnhanceLv,
				BehaviorID:  cp.BehaviorID,
				WeaponClass: cp.WeaponClass,
				Name:        cp.Name,
				Kind:        cp.Kind,
				Effect:      cp.Effect,
				Stack:       cp.Stack,
				MaxStack:    cp.MaxStack,
				Flags:       append([]string(nil), cp.Flags...),
			})
		} else {
			out = append(out, protocol.EquipSlotView{Slot: slot})
		}
	}
	return out
}

func (w *SimWorld) snapshotActorBagViewsLocked(a *Actor) []protocol.BagItemView {
	out := make([]protocol.BagItemView, 0, 6)
	for hotbar := 2; hotbar <= 7; hotbar++ {
		if it, ok := w.bagSlotPtrLocked(a, hotbar); ok && it != nil && it.Name != "" {
			cp := it.Clone()
			_ = cp.Compile()
			out = append(out, protocol.BagItemView{
				Slot:        hotbar,
				TemplateID:  cp.TemplateID,
				ItemID:      cp.ItemID,
				OriginName:  cp.OriginName,
				EnhanceLv:   cp.EnhanceLv,
				BehaviorID:  cp.BehaviorID,
				WeaponClass: cp.WeaponClass,
				Name:        cp.Name,
				Kind:        cp.Kind,
				Effect:      cp.Effect,
				Stack:       cp.Stack,
				MaxStack:    cp.MaxStack,
				Flags:       append([]string(nil), cp.Flags...),
				IsEquipment: IsEquipmentKind(cp.Kind),
				IsAmmo:      strings.HasPrefix(cp.Kind, "GB"),
			})
		}
	}
	return out
}

func (w *SimWorld) buildInvestigationReportLocked(viewer *Actor, isDeath bool, endingType string) *protocol.InvestigationReportView {
	if viewer == nil || viewer.IsBot {
		return nil
	}
	clubName := "未选社团"
	if w.gd != nil {
		if cs := w.gd.ClubsByID[viewer.ClubID]; cs != nil && cs.Name != "" {
			clubName = cs.Name
		}
	}
	mapName := ""
	if z := w.zones[viewer.MapID]; z != nil {
		mapName = z.Meta.Name
	}
	weatherName := WeatherName(w.Match.WeatherID)

	kind := "death"
	if !isDeath {
		if endingType == "end7_chaos_dissolve" {
			kind = "dissolve"
		} else {
			kind = "victory"
		}
	}

	rep := &protocol.InvestigationReportView{
		Kind:         kind,
		EndingType:   endingType,
		RoomMode:     w.Mode,
		ActorName:    viewer.Name,
		Avatar:       viewer.Avatar,
		ClubName:     clubName,
		Level:        viewer.Level,
		FinalMapName: mapName,
		WeatherName:  weatherName,
		Money:        viewer.Money,
		Equipment:    w.snapshotActorEquipViewsLocked(viewer),
		Bag:          w.snapshotActorBagViewsLocked(viewer),
		Timeline:     w.extractPlayerTimelineLocked(viewer.Name, 7),
	}
	if p := viewer.Player; p != nil {
		rep.ActiveTitleID = p.ActiveTitleID
		rep.ActiveTitle = p.ActiveTitle
		rep.ActiveTitleCss = p.ActiveTitleCss
		rep.SurvivalSec = int(p.SurvivalSec)
		rep.MaxDamage = p.MaxDamage
		rep.DamageDealt = p.DamageDealt
		rep.DamageTaken = p.DamageTaken
		rep.PlayerKills = p.PlayerKills
		rep.NpcKills = p.NpcKills
		rep.Manifesto = p.Manifesto
		if p.FinalMapName != "" {
			rep.FinalMapName = p.FinalMapName
		}
		if p.FinalWeatherName != "" {
			rep.WeatherName = p.FinalWeatherName
		}
		if isDeath {
			if p.Escaped {
				rep.Kind = "escape"
				rep.StateCode = 0
				rep.Headline = "独自逃脱 · 【E.S.C.A.P.E】"
				rep.Narrative = "万事俱备，只欠逃离！你已孤身一人成功脱离虚拟幻境。"
				rep.Comments = nil
				return rep
			}
			code := p.DeathStateCode
			if code < 10 {
				code = 10
			}
			rep.StateCode = code
			rep.KillerName = p.KillerName
			rep.LastWord = p.DeathLastWord
			if rep.LastWord == "" {
				rep.LastWord = p.LastWord
			}
			if w.gd != nil {
				if spec := w.gd.DeathReportsByID[code]; spec != nil {
					if p.DeathStateCode >= 10 || p.DeathCause == "" {
						rep.Headline = spec.Title
					}
					rep.Narrative = spec.Narrative
					if len(spec.Comments) > 0 {
						rep.Comments = make([]protocol.ReportCommentLine, len(spec.Comments))
						for i, c := range spec.Comments {
							rep.Comments[i] = protocol.ReportCommentLine{Who: c.Who, Text: c.Text}
						}
					}
				}
			}
			if rep.Headline == "" {
				rep.Headline = p.DeathCause
			}
			if rep.Headline == "" {
				rep.Headline = "莫名身亡"
			}
			return rep
		}
	}

	// Non-death (victory / dissolve): strictly NO 【Ｅ】/【Ｐ】 commentary!
	rep.MatchID = w.Match.MatchDBID
	rep.Headline = EndingTitle(endingType)
	rep.Narrative = w.Match.EndingReason
	rep.CanEditManifesto = w.isActorWinnerLocked(viewer) && viewer.Player != nil && viewer.Player.UserID > 0
	return rep
}

// FindHumanActorByUserID returns the live/recorded human actor bound to userID in this match round.
func (w *SimWorld) FindHumanActorByUserID(userID int64) (uint64, bool) {
	if w == nil || userID <= 0 {
		return 0, false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for id, a := range w.actors {
		if a != nil && !a.IsBot && a.Player != nil && a.Player.UserID == userID {
			return id, true
		}
	}
	return 0, false
}

// BuildPlayerReportFor returns the archival investigation report for an eliminated, escaped, or ended actor.
func (w *SimWorld) BuildPlayerReportFor(actorID uint64) (*PlayerRoomReport, bool) {
	if w == nil || actorID == 0 {
		return nil, false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || a == nil || a.IsBot || a.Player == nil {
		return nil, false
	}
	status := JudgeRoomParticipation(true, a.Alive, a.Player.Eliminated, a.Player.Escaped, w.Match.IsEnded())
	if status == ParticipationNone || status == ParticipationAlive {
		return nil, false
	}
	out := &PlayerRoomReport{
		Status: status,
	}
	switch {
	case w.Match.IsEnded():
		endView := w.buildEndingViewForLocked(a)
		out.Ending = endView
		if endView != nil && endView.Report != nil {
			out.Report = endView.Report
		} else {
			out.Report = w.buildInvestigationReportLocked(a, false, w.Match.EndingType)
		}
	case a.Player.Escaped:
		out.Report = w.buildInvestigationReportLocked(a, true, "")
	default:
		deathView := w.buildDeathViewForLocked(a)
		out.Death = deathView
		if deathView != nil && deathView.Report != nil {
			out.Report = deathView.Report
		} else {
			out.Report = w.buildInvestigationReportLocked(a, true, "")
		}
	}
	return out, out.Report != nil
}

// Helper kept exported internally for tests verifying legacy death lookup.
func lookupDeathSpec(gd *config.GameData, code int) *config.DeathReportSpec {
	if gd == nil {
		return nil
	}
	return gd.DeathReportsByID[code]
}
