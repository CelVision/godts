package protocol

// RegisterRequest captures POST /api/auth/register payloads including anti-spam verification fields.
type RegisterRequest struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	DisplayName     string `json:"displayName,omitempty"`
	Avatar          string `json:"avatar,omitempty"`
	ChallengeID     string `json:"challengeId,omitempty"`
	ChallengeToken  string `json:"challengeToken,omitempty"`
	ChallengeAnswer string `json:"challengeAnswer,omitempty"`
	TurnstileToken  string `json:"turnstileToken,omitempty"`
	Website         string `json:"website,omitempty"`
}

// RegisterChallengeResponse serves GET /api/auth/register-challenge.
type RegisterChallengeResponse struct {
	Enabled          bool   `json:"enabled"`
	Mode             string `json:"mode"`
	ChallengeID      string `json:"challengeId,omitempty"`
	ChallengeToken   string `json:"challengeToken,omitempty"`
	ImageDataURI     string `json:"imageDataUri,omitempty"`
	Prompt           string `json:"prompt,omitempty"`
	ExpiresInSec     int    `json:"expiresInSec,omitempty"`
	TurnstileSiteKey string `json:"turnstileSiteKey,omitempty"`
}

// RegisterResponse serves POST /api/auth/register.
type RegisterResponse[U any] struct {
	Token string `json:"token"`
	User  U      `json:"user"`
}

// LoginResponse serves POST /api/auth/login.
type LoginResponse[U any] struct {
	Token          string `json:"token"`
	User           U      `json:"user"`
	UnreadMessages int    `json:"unreadMessages"`
}

// AuthMeResponse serves GET /api/auth/me.
type AuthMeResponse[U any] struct {
	User           U   `json:"user"`
	UnreadMessages int `json:"unreadMessages"`
}

// ProfileResponse serves GET /api/profile/me and /api/profile/{username}.
type ProfileResponse[U any, S any, M any, T any, AT any, A any, D any, L any] struct {
	User           U    `json:"user"`
	IsSelf         bool `json:"isSelf"`
	Stats          S    `json:"stats"`
	RecentMatches  []M  `json:"recentMatches"`
	ActiveTitle    AT   `json:"activeTitle"`
	UnlockedTitles []T  `json:"unlockedTitles"`
	Achievements   []A  `json:"achievements"`
	Daily          D    `json:"daily"`
	Title2Qiegao   int  `json:"title2qiegao"`
	RewardLogs     *[]L `json:"rewardLogs,omitempty"`
}

// ProfileUpdateResponse serves PUT/POST /api/profile updates.
type ProfileUpdateResponse[U any, AT any] struct {
	User        U  `json:"user"`
	ActiveTitle AT `json:"activeTitle"`
}

// DailyRefreshErrorResponse serves 429 cooldown errors on POST /api/profile/daily/refresh.
type DailyRefreshErrorResponse[D any] struct {
	Error string `json:"error"`
	Daily D      `json:"daily"`
}

// DailyResponse serves POST /api/profile/daily/refresh.
type DailyResponse[D any] struct {
	Daily D `json:"daily"`
}

// MessagesListResponse serves GET /api/messages.
type MessagesListResponse[I any] struct {
	Box               string `json:"box"`
	Total             int    `json:"total"`
	UnreadCount       int    `json:"unreadCount"`
	RecoverCostQiegao int    `json:"recoverCostQiegao"`
	Items             []I    `json:"items"`
}

// UnreadCountResponse serves GET /api/messages/unread-count.
type UnreadCountResponse struct {
	UnreadCount int `json:"unreadCount"`
}

// MessagesSendBroadcastResponse serves admin broadcast send responses.
type MessagesSendBroadcastResponse struct {
	SentCount    int  `json:"sentCount"`
	BroadcastAll bool `json:"broadcastAll"`
}

// MessagesSendSingleResponse serves single-recipient mail send responses.
type MessagesSendSingleResponse[V any] struct {
	SentCount int `json:"sentCount"`
	Message   V   `json:"message"`
}

// MessagesReadResponse serves POST /api/messages/read.
type MessagesReadResponse struct {
	UpdatedCount int64 `json:"updatedCount"`
	UnreadCount  int   `json:"unreadCount"`
}

// MessagesClaimResponse serves POST /api/messages/claim.
type MessagesClaimResponse[G any] struct {
	ClaimedCount  int `json:"claimedCount"`
	TotalCredits  int `json:"totalCredits"`
	TotalQiegao   int `json:"totalQiegao"`
	GrantedTitles []G `json:"grantedTitles"`
	UserCredits   int `json:"userCredits"`
	UserCredits2  int `json:"userCredits2"`
	UnreadCount   int `json:"unreadCount"`
}

// MessagesDeleteResponse serves POST /api/messages/delete.
type MessagesDeleteResponse struct {
	DeletedCount int64 `json:"deletedCount"`
	UnreadCount  int   `json:"unreadCount"`
}

// MessagesRecoverResponse serves POST /api/messages/recover.
type MessagesRecoverResponse struct {
	RecoveredCount int `json:"recoveredCount"`
	CostQiegao     int `json:"costQiegao"`
	UserCredits2   int `json:"userCredits2"`
	UnreadCount    int `json:"unreadCount"`
}

// CreditsExchangeResponse serves POST /api/profile/credits/exchange.
type CreditsExchangeResponse[U any, L any] struct {
	User          U      `json:"user"`
	Credits       int    `json:"credits"`
	Credits2      int    `json:"credits2"`
	DeltaCredits  int    `json:"deltaCredits"`
	DeltaCredits2 int    `json:"deltaCredits2"`
	Message       string `json:"message"`
	RewardLogs    []L    `json:"rewardLogs"`
}

// RewardsSettleResponse serves POST /api/profile/rewards/settle.
type RewardsSettleResponse[U any, T any, L any, TR any, AR any] struct {
	User           U   `json:"user"`
	UnlockedTitles []T `json:"unlockedTitles"`
	RewardLogs     []L `json:"rewardLogs"`
	TitleResult    TR  `json:"titleResult"`
	AchResult      AR  `json:"achResult"`
}
