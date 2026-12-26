package engine

// RoomParticipationState summarizes a player's current participation status within a single room round.
type RoomParticipationState string

const (
	ParticipationNone       RoomParticipationState = "none"
	ParticipationAlive      RoomParticipationState = "alive"
	ParticipationEliminated RoomParticipationState = "eliminated"
	ParticipationEscaped    RoomParticipationState = "escaped"
	ParticipationEnded      RoomParticipationState = "ended"
)

// JudgeRoomParticipation maps raw actor/match lifecycle flags into a canonical participation state.
// Pure predicate: mutates no state and acquires no locks.
func JudgeRoomParticipation(hasActor, alive, eliminated, escaped, matchEnded bool) RoomParticipationState {
	if !hasActor {
		return ParticipationNone
	}
	if matchEnded {
		return ParticipationEnded
	}
	if escaped {
		return ParticipationEscaped
	}
	if !alive || eliminated {
		return ParticipationEliminated
	}
	return ParticipationAlive
}

// JudgeAllowNewEntry determines whether a player may enter a room via the registration (valid) flow.
// Pure predicate: mutates no state and acquires no locks.
func JudgeAllowNewEntry(mode string, participation RoomParticipationState, entryOpen bool) (allowed bool, code string, reason string) {
	if mode == "demo" {
		if participation == ParticipationAlive {
			return false, "already_in_match", "你已在该练习房内，请直接返回战场"
		}
		return true, "", ""
	}
	switch participation {
	case ParticipationAlive:
		return false, "already_in_match", "你已加入本局游戏，请直接返回战场，不可重复入场"
	case ParticipationEliminated:
		return false, "already_eliminated", "你在本局已出局，同一角色不可重复入场，可查看本局调查报告"
	case ParticipationEscaped:
		return false, "already_escaped", "你已在本局独自逃脱，同一角色不可重复入场，可查看本局调查报告"
	case ParticipationEnded:
		return false, "match_ended", "本局游戏已结束，可查看本局调查报告或等待下局开启"
	}
	if !entryOpen {
		return false, "entry_closed", "当前房间已停止新玩家入场"
	}
	return true, "", ""
}
