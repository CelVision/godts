package lobby

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

const (
	passwordRounds = 10000
	tokenTTL       = 7 * 24 * time.Hour
	adminTokenTTL  = 4 * time.Hour
)

var (
	usernamePattern   = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,24}$`)
	avatarNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,64}$`)
)

type TokenClaims struct {
	UserID   int64  `json:"uid"`
	Username string `json:"usr"`
	Role     string `json:"role"`
	Scope    string `json:"scp,omitempty"`
	TokenID  string `json:"jti,omitempty"`
	Exp      int64  `json:"exp"`
}

type AuthService struct {
	repo          store.Repository
	secret        []byte
	ephemeral     bool
	revokedMu     sync.Mutex
	revokedTokens map[string]int64
}

func NewAuthService(repo store.Repository, secret []byte) *AuthService {
	ephemeral := false
	if len(secret) == 0 {
		if env := strings.TrimSpace(os.Getenv("DTS2D_AUTH_SECRET")); env != "" {
			secret = []byte(env)
		} else {
			secret = make([]byte, 32)
			_, _ = rand.Read(secret)
			ephemeral = true
		}
	}
	return &AuthService{
		repo:          repo,
		secret:        append([]byte(nil), secret...),
		ephemeral:     ephemeral,
		revokedTokens: make(map[string]int64),
	}
}

func (a *AuthService) IsEphemeralSecret() bool {
	if a == nil {
		return true
	}
	return a.ephemeral
}

func (a *AuthService) HasStrongSecret() bool {
	if a == nil || a.ephemeral {
		return false
	}
	return len(a.secret) >= 32
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest := deriveDigest([]byte(password), salt, passwordRounds)
	return fmt.Sprintf("hmac-sha256:%d:%s:%s", passwordRounds, hex.EncodeToString(salt), hex.EncodeToString(digest)), nil
}

func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, ":")
	if len(parts) != 4 || parts[0] != "hmac-sha256" {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	actual := deriveDigest([]byte(password), salt, passwordRounds)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func deriveDigest(password, salt []byte, rounds int) []byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write(password)
	cur := mac.Sum(nil)
	for i := 1; i < rounds; i++ {
		step := hmac.New(sha256.New, salt)
		step.Write(cur)
		cur = step.Sum(nil)
	}
	return cur
}

func (a *AuthService) SignToken(u *store.User) (string, error) {
	claims := TokenClaims{
		UserID:   u.ID,
		Username: u.Username,
		Role:     u.Role,
		Scope:    "player",
		Exp:      time.Now().UTC().Add(tokenTTL).Unix(),
	}
	return a.marshalSignedToken(claims, a.secret)
}

func (a *AuthService) SignAdminToken(u *store.User) (string, time.Time, error) {
	jtiBytes := make([]byte, 16)
	_, _ = rand.Read(jtiBytes)
	expAt := time.Now().UTC().Add(adminTokenTTL)
	claims := TokenClaims{
		UserID:   u.ID,
		Username: u.Username,
		Role:     u.Role,
		Scope:    "admin",
		TokenID:  hex.EncodeToString(jtiBytes),
		Exp:      expAt.Unix(),
	}
	tok, err := a.marshalSignedToken(claims, a.adminHMACKey())
	if err != nil {
		return "", time.Time{}, err
	}
	return tok, expAt, nil
}

func (a *AuthService) adminHMACKey() []byte {
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte("dts2d-admin-token-v1"))
	return mac.Sum(nil)
}

// ChallengeSigningKey derives a domain-separated signing key for single-use registration challenges.
func (a *AuthService) ChallengeSigningKey() []byte {
	if a == nil {
		return nil
	}
	mac := hmac.New(sha256.New, a.secret)
	mac.Write([]byte("dts2d-register-challenge-v1"))
	return mac.Sum(nil)
}

func (a *AuthService) marshalSignedToken(claims TokenClaims, key []byte) (string, error) {
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadBytes)
	sig := signHMACWithKey(key, []byte(payloadB64))
	return payloadB64 + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func (a *AuthService) ParseToken(token string) (*TokenClaims, error) {
	claims, err := parseSignedToken(token, a.secret)
	if err != nil {
		return nil, err
	}
	if claims.Scope != "" && claims.Scope != "player" {
		return nil, errors.New("invalid token scope")
	}
	return claims, nil
}

func (a *AuthService) ParseAdminToken(token string) (*TokenClaims, error) {
	claims, err := parseSignedToken(token, a.adminHMACKey())
	if err != nil {
		return nil, err
	}
	if claims.Scope != "admin" {
		return nil, errors.New("invalid admin token scope")
	}
	if claims.TokenID != "" && a.isAdminTokenRevoked(claims.TokenID) {
		return nil, errors.New("admin token revoked")
	}
	return claims, nil
}

func (a *AuthService) RevokeAdminToken(token string) {
	if a == nil {
		return
	}
	claims, err := a.ParseAdminToken(token)
	if err != nil || claims.TokenID == "" {
		return
	}
	now := time.Now().UTC().Unix()
	a.revokedMu.Lock()
	if a.revokedTokens == nil {
		a.revokedTokens = make(map[string]int64)
	}
	for k, exp := range a.revokedTokens {
		if exp < now {
			delete(a.revokedTokens, k)
		}
	}
	a.revokedTokens[claims.TokenID] = claims.Exp
	a.revokedMu.Unlock()
}

func (a *AuthService) isAdminTokenRevoked(jti string) bool {
	if a == nil || jti == "" {
		return false
	}
	now := time.Now().UTC().Unix()
	a.revokedMu.Lock()
	defer a.revokedMu.Unlock()
	exp, ok := a.revokedTokens[jti]
	if !ok {
		return false
	}
	if exp < now {
		delete(a.revokedTokens, jti)
		return false
	}
	return true
}

func parseSignedToken(token string, key []byte) (*TokenClaims, error) {
	token = strings.TrimSpace(token)
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid token signature encoding")
	}
	expected := signHMACWithKey(key, []byte(parts[0]))
	if !hmac.Equal(sig, expected) {
		return nil, errors.New("invalid token signature")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("invalid token payload")
	}
	var claims TokenClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("malformed token claims")
	}
	if time.Now().UTC().Unix() > claims.Exp {
		return nil, errors.New("token expired")
	}
	return &claims, nil
}

func signHMACWithKey(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

func extractRawToken(r *http.Request) string {
	authHdr := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authHdr) > 7 && strings.EqualFold(authHdr[:7], "Bearer ") {
		return strings.TrimSpace(authHdr[7:])
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

func (a *AuthService) ExtractUser(r *http.Request) (*store.User, error) {
	if a == nil || a.repo == nil {
		return nil, errors.New("auth service unavailable")
	}
	raw := extractRawToken(r)
	if raw == "" {
		return nil, errors.New("missing token")
	}
	claims, err := a.ParseToken(raw)
	if err != nil {
		return nil, err
	}
	u, err := a.repo.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (a *AuthService) ExtractAdminUser(r *http.Request) (*store.User, *TokenClaims, error) {
	if a == nil || a.repo == nil {
		return nil, nil, errors.New("auth service unavailable")
	}
	raw := extractRawToken(r)
	if raw == "" {
		return nil, nil, errors.New("missing admin token")
	}
	claims, err := a.ParseAdminToken(raw)
	if err != nil {
		return nil, nil, err
	}
	u, err := a.repo.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		return nil, nil, err
	}
	if u.Role != "admin" {
		return nil, nil, errors.New("admin role required")
	}
	return u, claims, nil
}

func (s *Server) handleRegisterChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if s.Security == nil {
		writeJSON(w, http.StatusOK, protocol.RegisterChallengeResponse{
			Enabled: false,
			Mode:    "none",
		})
		return
	}
	res, status, retryAfter, errMsg := s.Security.IssueRegisterChallenge(r)
	if status == http.StatusTooManyRequests {
		writeTooManyRequests(w, retryAfter, errMsg)
		return
	}
	if status != http.StatusOK {
		writeError(w, status, errMsg)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	ip := s.clientIP(r)
	if s.Security != nil {
		if ok, retryAfter, msg := s.Security.CheckRegisterQuota(ip); !ok {
			writeTooManyRequests(w, retryAfter, msg)
			return
		}
	}

	var req protocol.RegisterRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}
	if s.Security != nil {
		s.Security.RecordRegisterAttempt(ip)
		if status, errMsg := s.Security.VerifyRegisterChallenge(r.Context(), r, req); status != http.StatusOK {
			writeError(w, status, errMsg)
			return
		}
	}

	req.Username = strings.TrimSpace(req.Username)
	if !usernamePattern.MatchString(req.Username) {
		writeError(w, http.StatusBadRequest, "用户名需为 3~24 位字母、数字、下划线或连字符")
		return
	}
	if len(req.Password) < 4 || len(req.Password) > 72 {
		writeError(w, http.StatusBadRequest, "密码长度需在 4~72 位之间")
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = req.Username
	} else if utf8.RuneCountInString(displayName) > 24 {
		writeError(w, http.StatusBadRequest, "参战昵称长度不能超过 24 个字符")
		return
	}
	avatar := strings.TrimSpace(req.Avatar)
	if avatar == "" {
		avatar = "f_0.gif"
	} else if strings.Contains(avatar, "..") || !avatarNamePattern.MatchString(avatar) {
		writeError(w, http.StatusBadRequest, "头像文件名格式无效")
		return
	}

	if _, err := s.Store.GetUserByUsername(r.Context(), req.Username); err == nil {
		writeError(w, http.StatusConflict, "该用户名已被注册")
		return
	} else if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "查询账号失败")
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "密码加密失败")
		return
	}

	role := "player"
	if cnt, err := s.Store.CountUsers(r.Context()); err == nil && cnt == 0 {
		role = "admin"
	}

	user, err := s.Store.CreateUserWithMeta(r.Context(), req.Username, hash, displayName, role, avatar)
	if err != nil {
		writeError(w, http.StatusConflict, "创建账号失败")
		return
	}
	if s.Security != nil {
		s.Security.RecordRegisterSuccess(ip)
	}
	token, err := s.Auth.SignToken(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "签发会话令牌失败")
		return
	}
	writeJSON(w, http.StatusCreated, protocol.RegisterResponse[*store.User]{
		Token: token,
		User:  user,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSONBody(w, r, &req) {
		return
	}
	ip := s.clientIP(r)
	uname := strings.TrimSpace(req.Username)
	if s.Security != nil {
		if allowed, retryAfter := s.Security.AllowPlayerLogin(ip, uname); !allowed {
			writeTooManyRequests(w, retryAfter, "登录失败次数过多，请稍后再试")
			return
		}
	}
	user, err := s.Store.GetUserByUsername(r.Context(), uname)
	if err != nil || !VerifyPassword(req.Password, user.PasswordHash) {
		if s.Security != nil {
			s.Security.RecordPlayerLoginFailure(ip, uname)
		}
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if s.Security != nil {
		s.Security.ResetPlayerLoginFailures(ip, uname)
	}
	token, err := s.Auth.SignToken(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "签发会话令牌失败")
		return
	}
	unread := 0
	if s.Store != nil {
		if cnt, err := s.Store.CountUnreadMessages(r.Context(), user.ID); err == nil {
			unread = cnt
		}
	}
	writeJSON(w, http.StatusOK, protocol.LoginResponse[*store.User]{
		Token:          token,
		User:           user,
		UnreadMessages: unread,
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "未登录或令牌已失效")
		return
	}
	unread := 0
	if s.Store != nil {
		if cnt, err := s.Store.CountUnreadMessages(r.Context(), user.ID); err == nil {
			unread = cnt
		}
	}
	writeJSON(w, http.StatusOK, protocol.AuthMeResponse[*store.User]{
		User:           user,
		UnreadMessages: unread,
	})
}

// handleUpdateProfile is a legacy compatibility alias for PUT /api/profile.
func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	s.saveProfileFromRequest(w, r)
}
