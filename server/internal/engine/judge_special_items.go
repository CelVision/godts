package engine

import (
	"strconv"
	"strings"
)

const MinActorRP = -100

// DeathNoteCandidate represents a live human participant inspected by DeathNote matching.
type DeathNoteCandidate struct {
	ActorID    uint64
	UserID     int64
	Name       string
	Gender     string
	Avatar     string
	TeamID     string
	Alive      bool
	Eliminated bool
}

// DeathNoteJudgeInput captures all stateless inputs for JudgeDeathNote.
type DeathNoteJudgeInput struct {
	NoteOriginName string
	ActorID        uint64
	ActorName      string
	ActorTeamID    string
	TargetName     string
	TargetGender   string
	TargetAvatar   string
	DeathCause     string
	Candidates     []DeathNoteCandidate
}

// DeathNoteJudgeResult holds the outcome of JudgeDeathNote.
type DeathNoteJudgeResult struct {
	ConsumeNote   bool
	Outcome       string // "rejected" | "backfire" | "kill" | "fizzle"
	TargetActorID uint64
	DeathCause    string
	RejectMessage string
}

// NormalizeAvatarKey canonicalizes avatar descriptors (e.g. "3", "f_3.gif", "/img/f_3.gif") to "<gender>_<n>.gif".
func NormalizeAvatarKey(gender, rawAvatar string) string {
	g := strings.ToLower(strings.TrimSpace(gender))
	if g != "m" && g != "f" {
		g = "f"
	}
	av := strings.TrimSpace(rawAvatar)
	av = strings.TrimPrefix(av, "/img/")
	av = strings.ToLower(av)
	if av == "" {
		return g + "_0.gif"
	}
	if _, err := strconv.Atoi(av); err == nil {
		return g + "_" + av + ".gif"
	}
	if strings.HasPrefix(av, "m_") || strings.HasPrefix(av, "f_") || strings.HasPrefix(av, "n_") {
		if !strings.HasSuffix(av, ".gif") && !strings.HasSuffix(av, ".png") {
			return av + ".gif"
		}
		return av
	}
	return av
}

// JudgeDeathNote evaluates a DeathNote activation without side effects.
func JudgeDeathNote(in DeathNoteJudgeInput) DeathNoteJudgeResult {
	targetName := strings.TrimSpace(in.TargetName)
	if targetName == "" {
		return DeathNoteJudgeResult{
			Outcome:       "rejected",
			RejectMessage: "请填写要写入 ■DeathNote■ 的目标角色名字。",
		}
	}

	isFake := in.NoteOriginName == "四面亲手制作的■DeathNote■"
	if !isFake && targetName == in.ActorName {
		return DeathNoteJudgeResult{
			Outcome:       "rejected",
			RejectMessage: "你不能在 ■DeathNote■ 上写下自己的名字自杀。",
		}
	}

	if isFake {
		return DeathNoteJudgeResult{
			ConsumeNote: true,
			Outcome:     "backfire",
			DeathCause:  "使用了天然呆四面的假冒伪劣■DeathNote■",
		}
	}

	wantGender := strings.ToLower(strings.TrimSpace(in.TargetGender))
	if wantGender != "m" && wantGender != "f" {
		return DeathNoteJudgeResult{
			ConsumeNote: true,
			Outcome:     "fizzle",
		}
	}
	wantAvatar := NormalizeAvatarKey(wantGender, in.TargetAvatar)

	cause := strings.TrimSpace(in.DeathCause)
	if cause == "" {
		cause = "心脏麻痹"
	} else {
		runes := []rune(cause)
		if len(runes) > 32 {
			cause = string(runes[:32])
		}
	}

	for _, cand := range in.Candidates {
		if !cand.Alive || cand.Eliminated || cand.Name != targetName {
			continue
		}
		if in.ActorTeamID != "" && cand.TeamID != "" && cand.TeamID == in.ActorTeamID {
			return DeathNoteJudgeResult{
				Outcome:       "rejected",
				RejectMessage: "不能在 ■DeathNote■ 上写下同队队友的名字。",
			}
		}
		candGender := strings.ToLower(strings.TrimSpace(cand.Gender))
		if candGender != "m" && candGender != "f" {
			candGender = "f"
		}
		candAvatar := NormalizeAvatarKey(candGender, cand.Avatar)
		if candGender == wantGender && candAvatar == wantAvatar {
			return DeathNoteJudgeResult{
				ConsumeNote:   true,
				Outcome:       "kill",
				TargetActorID: cand.ActorID,
				DeathCause:    cause,
			}
		}
	}

	return DeathNoteJudgeResult{
		ConsumeNote: true,
		Outcome:     "fizzle",
	}
}

// JudgeKillRPDelta computes the RP karma increase for killing an NPC (+20) or player (max(80, targetRP)).
func JudgeKillRPDelta(targetIsBot bool, targetRP int) int {
	if targetIsBot {
		return 20
	}
	if targetRP > 80 {
		return targetRP
	}
	return 80
}

// ApplyRPDelta applies a signed RP karma adjustment clamped to MinActorRP.
func ApplyRPDelta(curRP, delta int) int {
	next := curRP + delta
	if next < MinActorRP {
		return MinActorRP
	}
	return next
}

// ChaosEvalInput captures actor metrics evaluated when using 『C.H.A.O.S』.
type ChaosEvalInput struct {
	SS              int
	Kills           int
	RP              int
	BaseAtt         int
	BaseDef         int
	ClubID          int
	HasBlackHairpin bool
}

// ChaosEvalResult describes the three illusion-dissolve trial outcomes and karma score.
type ChaosEvalResult struct {
	Karma          int
	Terra          bool
	Aqua           bool
	Ventus         bool
	AnyPassed      bool
	DirectGameOver bool
}

// JudgeChaosEval evaluates 『T.E.R.R.A』, 『A.Q.U.A』, and 『V.E.N.T.U.S』 conditions for 『C.H.A.O.S』.
func JudgeChaosEval(in ChaosEvalInput) ChaosEvalResult {
	karma := in.RP*in.Kills - in.BaseDef + in.BaseAtt
	terra := in.SS >= 600 && in.Kills <= 15
	aqua := karma <= 2000
	ventus := in.HasBlackHairpin
	return ChaosEvalResult{
		Karma:          karma,
		Terra:          terra,
		Aqua:           aqua,
		Ventus:         ventus,
		AnyPassed:      terra || aqua || ventus,
		DirectGameOver: in.ClubID == 20 && terra && aqua && ventus,
	}
}

// JudgeGameOverEndingAllowed enforces legacy end7 exclusion in quick (11-map) rooms.
func JudgeGameOverEndingAllowed(mode string) bool {
	return strings.ToLower(strings.TrimSpace(mode)) != "quick"
}
