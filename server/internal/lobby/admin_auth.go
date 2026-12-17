package lobby

import (
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

const (
	adminMaxFailures   = 5
	adminFailureWindow = 10 * time.Minute
	adminAccessKeyEnv  = "DTS2D_ADMIN_ACCESS_KEY"
)

type failBucket struct {
	failures []time.Time
}

type adminLoginLimiter struct {
	mu      sync.Mutex
	buckets map[string]*failBucket
	nowFn   func() time.Time
}

func newAdminLoginLimiter() *adminLoginLimiter {
	return &adminLoginLimiter{
		buckets: make(map[string]*failBucket),
		nowFn:   time.Now,
	}
}

func (l *adminLoginLimiter) allow(keys ...string) (bool, time.Duration) {
	if l == nil {
		return true, 0
	}
	now := l.nowFn()
	cutoff := now.Add(-adminFailureWindow)
	l.mu.Lock()
	defer l.mu.Unlock()

	var maxRetry time.Duration
	for _, key := range keys {
		if key == "" {
			continue
		}
		b, ok := l.buckets[key]
		if !ok {
			continue
		}
		pruned := b.failures[:0]
		for _, ts := range b.failures {
			if ts.After(cutoff) {
				pruned = append(pruned, ts)
			}
		}
		b.failures = pruned
		if len(b.failures) == 0 {
			delete(l.buckets, key)
			continue
		}
		if len(b.failures) >= adminMaxFailures {
			retry := b.failures[0].Add(adminFailureWindow).Sub(now)
			if retry < time.Second {
				retry = time.Second
			}
			if retry > maxRetry {
				maxRetry = retry
			}
		}
	}
	if maxRetry > 0 {
		return false, maxRetry
	}
	return true, 0
}

func (l *adminLoginLimiter) recordFailure(keys ...string) {
	if l == nil {
		return
	}
	now := l.nowFn()
	cutoff := now.Add(-adminFailureWindow)
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range keys {
		if key == "" {
			continue
		}
		b, ok := l.buckets[key]
		if !ok {
			b = &failBucket{}
			l.buckets[key] = b
		}
		pruned := b.failures[:0]
		for _, ts := range b.failures {
			if ts.After(cutoff) {
				pruned = append(pruned, ts)
			}
		}
		b.failures = append(pruned, now)
	}
}

func (l *adminLoginLimiter) reset(keys ...string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range keys {
		delete(l.buckets, key)
	}
}

func configuredAdminAccessKey() string {
	return strings.TrimSpace(os.Getenv(adminAccessKeyEnv))
}

func remoteClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func withAdminSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}

		// Block cross-origin browser requests / CSRF on mutating admin calls.
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if sfs := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))); sfs != "" && sfs != "same-origin" && sfs != "none" {
				writeError(w, http.StatusForbidden, "跨站请求已被安全策略拦截")
				return
			}
			if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
				parsed, err := url.Parse(origin)
				if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
					writeError(w, http.StatusForbidden, "来源域名校验失败（Origin mismatch）")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) recordAdminAudit(r *http.Request, admin *store.User, action, target string, detailObj any, status string) {
	if s == nil || s.Store == nil || r == nil {
		return
	}
	var uid int64
	var uname string
	if admin != nil {
		uid = admin.ID
		uname = admin.Username
	}
	detailJSON := "{}"
	if detailObj != nil {
		if b, err := json.Marshal(detailObj); err == nil && len(b) > 0 {
			detailJSON = string(b)
		}
	}
	_ = s.Store.AddAdminAuditLog(r.Context(), store.AdminAuditLog{
		AdminUserID: uid,
		AdminName:   uname,
		Action:      action,
		Target:      target,
		DetailJSON:  detailJSON,
		RemoteAddr:  s.clientIP(r),
		Status:      status,
	})
}

func (s *Server) handleAdminAuthStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	mode := s.AdminAddrMode
	if mode == "" {
		mode = "loopback"
	}
	writeJSON(w, http.StatusOK, protocol.AdminAuthStatusResponse{
		AccessKeyRequired: configuredAdminAccessKey() != "",
		AdminAddrMode:     mode,
	})
}

func (s *Server) handleAdminAuthLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.Auth == nil || s.Store == nil {
		writeError(w, http.StatusServiceUnavailable, "auth unavailable")
		return
	}
	var req struct {
		Username  string `json:"username"`
		Password  string `json:"password"`
		AccessKey string `json:"accessKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	uname := strings.TrimSpace(req.Username)
	ipKey := "ip:" + s.clientIP(r)
	userKey := "usr:" + strings.ToLower(uname)

	if allowed, retryAfter := s.adminLimiter.allow(ipKey, userKey); !allowed {
		sec := int(retryAfter.Seconds())
		if sec < 1 {
			sec = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(sec))
		s.recordAdminAudit(r, nil, "auth.login", uname, struct {
			Reason string `json:"reason"`
		}{Reason: "rate_limited"}, "rejected")
		writeError(w, http.StatusTooManyRequests, "失败次数过多，请稍后再试")
		return
	}

	requiredKey := configuredAdminAccessKey()
	if requiredKey != "" {
		if len(req.AccessKey) != len(requiredKey) ||
			subtle.ConstantTimeCompare([]byte(req.AccessKey), []byte(requiredKey)) != 1 {
			s.adminLimiter.recordFailure(ipKey, userKey)
			s.recordAdminAudit(r, nil, "auth.login", uname, struct {
				Reason string `json:"reason"`
			}{Reason: "invalid_access_key"}, "rejected")
			writeError(w, http.StatusUnauthorized, "管理员用户名、密码或二次访问口令错误")
			return
		}
	}

	user, err := s.Store.GetUserByUsername(r.Context(), uname)
	if err != nil || !VerifyPassword(req.Password, user.PasswordHash) {
		s.adminLimiter.recordFailure(ipKey, userKey)
		s.recordAdminAudit(r, nil, "auth.login", uname, struct {
			Reason string `json:"reason"`
		}{Reason: "invalid_credentials"}, "rejected")
		writeError(w, http.StatusUnauthorized, "管理员用户名、密码或二次访问口令错误")
		return
	}
	if user.Role != "admin" {
		s.adminLimiter.recordFailure(ipKey, userKey)
		s.recordAdminAudit(r, user, "auth.login", uname, struct {
			Reason string `json:"reason"`
		}{Reason: "not_admin"}, "forbidden")
		writeError(w, http.StatusForbidden, "该账号不是管理员（admin），禁止登录管理台")
		return
	}

	token, expAt, err := s.Auth.SignAdminToken(user)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "签发管理令牌失败")
		return
	}
	s.adminLimiter.reset(userKey)
	s.recordAdminAudit(r, user, "auth.login", user.Username, struct {
		ExpiresAt time.Time `json:"expiresAt"`
	}{ExpiresAt: expAt}, "ok")
	writeJSON(w, http.StatusOK, protocol.AdminAuthLoginResponse[*store.User]{
		Token:             token,
		ExpiresAt:         expAt,
		User:              user,
		AccessKeyRequired: requiredKey != "",
	})
}

func (s *Server) handleAdminAuthMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, claims, err := s.Auth.ExtractAdminUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "管理会话未登录或已过期")
		return
	}
	writeJSON(w, http.StatusOK, protocol.AdminAuthMeResponse[*store.User]{
		User:              user,
		ExpiresAt:         time.Unix(claims.Exp, 0).UTC(),
		AccessKeyRequired: configuredAdminAccessKey() != "",
	})
}

func (s *Server) handleAdminAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, _, err := s.Auth.ExtractAdminUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "管理会话未登录或已过期")
		return
	}
	s.Auth.RevokeAdminToken(extractRawToken(r))
	s.recordAdminAudit(r, user, "auth.logout", user.Username, nil, "ok")
	writeJSON(w, http.StatusOK, protocol.AdminLogoutResponse{LoggedOut: true})
}
