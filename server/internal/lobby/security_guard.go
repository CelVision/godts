package lobby

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultChallengeTTL          = 5 * time.Minute
	defaultMinChallengeFillDelay = 1200 * time.Millisecond
	defaultTurnstileEndpoint     = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	defaultLimiterMaxKeys        = 10000
	defaultAuthMaxBodyBytes      = 16 << 10
	defaultAPIMaxBodyBytes       = 64 << 10
)

// SecurityConfig controls anti-spam registration, rate limiting, trusted proxy headers, and payload caps.
type SecurityConfig struct {
	TrustedProxies           []netip.Prefix
	TrustCloudflare          bool
	CloudflareCIDRs          []netip.Prefix
	RequireRegisterChallenge bool
	ChallengeTTL             time.Duration
	MinChallengeFillDuration time.Duration

	TurnstileSiteKey   string
	TurnstileSecretKey string
	TurnstileHostnames []string
	TurnstileEndpoint  string

	RegChallengeIPLimit  int
	RegAttemptIPLimit    int
	RegSuccessIPLimit10m int
	RegSuccessIPLimit24h int
	RegGlobalLimit10m    int

	LoginFailIPLimit   int
	LoginFailUserLimit int
	RoomCreateLimit    int
	MailSendLimit      int
	MaxWSConnPerIP     int
}

// LoadSecurityConfigFromEnv constructs SecurityConfig from environment variables with safe defaults.
// Note: RequireRegisterChallenge defaults to false in library/test construction and is enabled by cmd/server.
func LoadSecurityConfigFromEnv() SecurityConfig {
	cfg := SecurityConfig{
		TrustedProxies:           parseTrustedProxiesEnv(),
		TrustCloudflare:          envBoolStrict("DTS2D_TRUST_CLOUDFLARE"),
		CloudflareCIDRs:          parseCloudflareCIDRsEnv(),
		RequireRegisterChallenge: envBoolStrict("DTS2D_REG_CHALLENGE"),
		ChallengeTTL:             defaultChallengeTTL,
		MinChallengeFillDuration: time.Duration(envIntDefault("DTS2D_REG_MIN_FILL_MS", int(defaultMinChallengeFillDelay/time.Millisecond), 0, 30000)) * time.Millisecond,
		TurnstileSiteKey:         strings.TrimSpace(os.Getenv("DTS2D_TURNSTILE_SITE_KEY")),
		TurnstileSecretKey:       strings.TrimSpace(os.Getenv("DTS2D_TURNSTILE_SECRET_KEY")),
		TurnstileHostnames:       splitCSV(os.Getenv("DTS2D_TURNSTILE_HOSTNAMES")),
		TurnstileEndpoint:        envStringDefault("DTS2D_TURNSTILE_ENDPOINT", defaultTurnstileEndpoint),
		RegChallengeIPLimit:      envIntDefault("DTS2D_REG_CHALLENGE_IP_LIMIT_5M", 20, 1, 10000),
		RegAttemptIPLimit:        envIntDefault("DTS2D_REG_ATTEMPT_IP_LIMIT_10M", 10, 1, 10000),
		RegSuccessIPLimit10m:     envIntDefault("DTS2D_REG_IP_LIMIT_10M", 3, 1, 10000),
		RegSuccessIPLimit24h:     envIntDefault("DTS2D_REG_IP_LIMIT_24H", 6, 1, 10000),
		RegGlobalLimit10m:        envIntDefault("DTS2D_REG_GLOBAL_LIMIT_10M", 30, 1, 100000),
		LoginFailIPLimit:         envIntDefault("DTS2D_LOGIN_FAIL_IP_LIMIT_10M", 10, 1, 10000),
		LoginFailUserLimit:       envIntDefault("DTS2D_LOGIN_FAIL_USER_LIMIT_10M", 8, 1, 10000),
		RoomCreateLimit:          envIntDefault("DTS2D_ROOM_CREATE_LIMIT_10M", 6, 1, 10000),
		MailSendLimit:            envIntDefault("DTS2D_MAIL_SEND_LIMIT_5M", 15, 1, 10000),
		MaxWSConnPerIP:           envIntDefault("DTS2D_WS_MAX_CONN_PER_IP", 16, 1, 1000),
	}
	return cfg
}

func envBoolStrict(key string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return v == "1" || v == "true" || v == "yes"
}

func envStringDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envIntDefault(key string, fallback, minVal, maxVal int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	if n < minVal {
		return minVal
	}
	if n > maxVal {
		return maxVal
	}
	return n
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

var defaultCloudflareCIDRList = []string{
	"173.245.48.0/20",
	"103.21.244.0/22",
	"103.22.200.0/22",
	"103.31.4.0/22",
	"141.101.64.0/18",
	"108.162.192.0/18",
	"190.93.240.0/20",
	"188.114.96.0/20",
	"197.234.240.0/22",
	"198.41.128.0/17",
	"162.158.0.0/15",
	"104.16.0.0/13",
	"104.24.0.0/14",
	"172.64.0.0/13",
	"131.0.72.0/22",
	"2400:cb00::/32",
	"2606:4700::/32",
	"2803:f800::/32",
	"2405:b500::/32",
	"2405:8100::/32",
	"2a06:98c0::/29",
	"2c0f:f248::/32",
}

func parsePrefixTokens(tokens []string) []netip.Prefix {
	var prefixes []netip.Prefix
	for _, token := range tokens {
		if p, err := netip.ParsePrefix(token); err == nil {
			prefixes = append(prefixes, p.Masked())
			continue
		}
		if addr, err := netip.ParseAddr(token); err == nil {
			unmapped := addr.Unmap()
			prefixes = append(prefixes, netip.PrefixFrom(unmapped, unmapped.BitLen()))
		}
	}
	return prefixes
}

func defaultCloudflareCIDRs() []netip.Prefix {
	return parsePrefixTokens(defaultCloudflareCIDRList)
}

func parseCloudflareCIDRsEnv() []netip.Prefix {
	if raw := strings.TrimSpace(os.Getenv("DTS2D_CLOUDFLARE_CIDRS")); raw != "" {
		return parsePrefixTokens(splitCSV(raw))
	}
	return defaultCloudflareCIDRs()
}

func parseTrustedProxiesEnv() []netip.Prefix {
	raw := strings.TrimSpace(os.Getenv("DTS2D_TRUSTED_PROXIES"))
	if raw == "" {
		if !envBoolStrict("DTS2D_TRUST_PROXY") {
			return nil
		}
		raw = "127.0.0.1/8,::1/128"
	}
	return parsePrefixTokens(splitCSV(raw))
}

type slidingWindowLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	maxKeys int
	buckets map[string][]time.Time
	nowFn   func() time.Time
}

func newSlidingWindowLimiter(limit int, window time.Duration, maxKeys int, nowFn func() time.Time) *slidingWindowLimiter {
	if maxKeys <= 0 {
		maxKeys = defaultLimiterMaxKeys
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &slidingWindowLimiter{
		limit:   limit,
		window:  window,
		maxKeys: maxKeys,
		buckets: make(map[string][]time.Time),
		nowFn:   nowFn,
	}
}

func (l *slidingWindowLimiter) setNowFn(fn func() time.Time) {
	if l == nil || fn == nil {
		return
	}
	l.mu.Lock()
	l.nowFn = fn
	l.mu.Unlock()
}

func (l *slidingWindowLimiter) pruneLocked(key string, cutoff time.Time) []time.Time {
	hits := l.buckets[key]
	if len(hits) == 0 {
		delete(l.buckets, key)
		return nil
	}
	pruned := hits[:0]
	for _, ts := range hits {
		if ts.After(cutoff) {
			pruned = append(pruned, ts)
		}
	}
	if len(pruned) == 0 {
		delete(l.buckets, key)
		return nil
	}
	l.buckets[key] = pruned
	return pruned
}

func (l *slidingWindowLimiter) evictIfFullLocked(cutoff time.Time) {
	if len(l.buckets) < l.maxKeys {
		return
	}
	for k := range l.buckets {
		l.pruneLocked(k, cutoff)
	}
	if len(l.buckets) < l.maxKeys {
		return
	}
	var oldestKey string
	var oldestLast time.Time
	first := true
	for k, hits := range l.buckets {
		last := hits[len(hits)-1]
		if first || last.Before(oldestLast) {
			oldestKey = k
			oldestLast = last
			first = false
		}
	}
	if oldestKey != "" {
		delete(l.buckets, oldestKey)
	}
}

func (l *slidingWindowLimiter) Check(key string) (bool, time.Duration) {
	if l == nil || l.limit <= 0 || key == "" {
		return true, 0
	}
	now := l.nowFn()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	hits := l.pruneLocked(key, cutoff)
	if len(hits) >= l.limit {
		retry := hits[0].Add(l.window).Sub(now)
		if retry < time.Second {
			retry = time.Second
		}
		return false, retry
	}
	return true, 0
}

func (l *slidingWindowLimiter) Record(key string) {
	if l == nil || l.limit <= 0 || key == "" {
		return
	}
	now := l.nowFn()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	hits := l.pruneLocked(key, cutoff)
	if len(hits) == 0 {
		l.evictIfFullLocked(cutoff)
	}
	l.buckets[key] = append(hits, now)
}

func (l *slidingWindowLimiter) AllowAndRecord(key string) (bool, time.Duration) {
	if l == nil || l.limit <= 0 || key == "" {
		return true, 0
	}
	now := l.nowFn()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	hits := l.pruneLocked(key, cutoff)
	if len(hits) >= l.limit {
		retry := hits[0].Add(l.window).Sub(now)
		if retry < time.Second {
			retry = time.Second
		}
		return false, retry
	}
	if len(hits) == 0 {
		l.evictIfFullLocked(cutoff)
	}
	l.buckets[key] = append(hits, now)
	return true, 0
}

func (l *slidingWindowLimiter) Reset(key string) {
	if l == nil || key == "" {
		return
	}
	l.mu.Lock()
	delete(l.buckets, key)
	l.mu.Unlock()
}

// SecurityGuard centralizes rate limiting, trusted-proxy IP parsing, registration CAPTCHA/Turnstile, and WS concurrency caps.
type SecurityGuard struct {
	mu         sync.RWMutex
	cfg        SecurityConfig
	signingKey []byte
	httpClient *http.Client
	nowFn      func() time.Time

	regChallengeIP  *slidingWindowLimiter
	regAttemptIP    *slidingWindowLimiter
	regSuccessIP10m *slidingWindowLimiter
	regSuccessIP24h *slidingWindowLimiter
	regGlobal10m    *slidingWindowLimiter

	loginFailIP   *slidingWindowLimiter
	loginFailUser *slidingWindowLimiter
	roomCreate    *slidingWindowLimiter
	mailSend      *slidingWindowLimiter

	spentMu  sync.Mutex
	spentIDs map[string]int64

	wsMu        sync.Mutex
	wsConnsByIP map[string]int
}

// NewSecurityGuard initializes all player-plane security limiters and challenge verification state.
func NewSecurityGuard(cfg SecurityConfig, signingKey []byte) *SecurityGuard {
	if cfg.ChallengeTTL <= 0 {
		cfg.ChallengeTTL = defaultChallengeTTL
	}
	if cfg.TurnstileEndpoint == "" {
		cfg.TurnstileEndpoint = defaultTurnstileEndpoint
	}
	if cfg.TrustCloudflare && len(cfg.CloudflareCIDRs) == 0 {
		cfg.CloudflareCIDRs = defaultCloudflareCIDRs()
	}
	keyCopy := append([]byte(nil), signingKey...)
	if len(keyCopy) == 0 {
		keyCopy = make([]byte, 32)
		_, _ = rand.Read(keyCopy)
	}
	nowFn := time.Now
	return &SecurityGuard{
		cfg:             cfg,
		signingKey:      keyCopy,
		httpClient:      &http.Client{Timeout: 10 * time.Second},
		nowFn:           nowFn,
		regChallengeIP:  newSlidingWindowLimiter(cfg.RegChallengeIPLimit, 5*time.Minute, defaultLimiterMaxKeys, nowFn),
		regAttemptIP:    newSlidingWindowLimiter(cfg.RegAttemptIPLimit, 10*time.Minute, defaultLimiterMaxKeys, nowFn),
		regSuccessIP10m: newSlidingWindowLimiter(cfg.RegSuccessIPLimit10m, 10*time.Minute, defaultLimiterMaxKeys, nowFn),
		regSuccessIP24h: newSlidingWindowLimiter(cfg.RegSuccessIPLimit24h, 24*time.Hour, defaultLimiterMaxKeys, nowFn),
		regGlobal10m:    newSlidingWindowLimiter(cfg.RegGlobalLimit10m, 10*time.Minute, 16, nowFn),
		loginFailIP:     newSlidingWindowLimiter(cfg.LoginFailIPLimit, 10*time.Minute, defaultLimiterMaxKeys, nowFn),
		loginFailUser:   newSlidingWindowLimiter(cfg.LoginFailUserLimit, 10*time.Minute, defaultLimiterMaxKeys, nowFn),
		roomCreate:      newSlidingWindowLimiter(cfg.RoomCreateLimit, 10*time.Minute, defaultLimiterMaxKeys, nowFn),
		mailSend:        newSlidingWindowLimiter(cfg.MailSendLimit, 5*time.Minute, defaultLimiterMaxKeys, nowFn),
		spentIDs:        make(map[string]int64),
		wsConnsByIP:     make(map[string]int),
	}
}

// SetRequireRegisterChallenge toggles CAPTCHA/Turnstile requirement for registration at runtime.
func (g *SecurityGuard) SetRequireRegisterChallenge(enabled bool) {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.cfg.RequireRegisterChallenge = enabled
	g.mu.Unlock()
}

// SetNowFunc overrides the clock across SecurityGuard and its limiters (used in unit tests).
func (g *SecurityGuard) SetNowFunc(fn func() time.Time) {
	if g == nil || fn == nil {
		return
	}
	g.mu.Lock()
	g.nowFn = fn
	g.mu.Unlock()
	for _, lim := range []*slidingWindowLimiter{
		g.regChallengeIP,
		g.regAttemptIP,
		g.regSuccessIP10m,
		g.regSuccessIP24h,
		g.regGlobal10m,
		g.loginFailIP,
		g.loginFailUser,
		g.roomCreate,
		g.mailSend,
	} {
		lim.setNowFn(fn)
	}
}

func (g *SecurityGuard) now() time.Time {
	if g == nil {
		return time.Now()
	}
	g.mu.RLock()
	fn := g.nowFn
	g.mu.RUnlock()
	if fn == nil {
		return time.Now()
	}
	return fn()
}

func (g *SecurityGuard) configSnapshot() SecurityConfig {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.cfg
}

func (g *SecurityGuard) useTurnstile(cfg SecurityConfig) bool {
	return cfg.TurnstileSiteKey != "" && cfg.TurnstileSecretKey != ""
}

// Summary formats a secret-free startup security configuration line for logs.
func (g *SecurityGuard) Summary() string {
	if g == nil {
		return "security=disabled"
	}
	cfg := g.configSnapshot()
	mode := "off"
	if cfg.RequireRegisterChallenge {
		if g.useTurnstile(cfg) {
			mode = "turnstile"
		} else {
			mode = "captcha-png"
		}
	}
	return fmt.Sprintf("regChallenge=%s regIP=%d/10m,%d/24h regGlobal=%d/10m trustedProxies=%d trustCF=%t maxWSPerIP=%d",
		mode, cfg.RegSuccessIPLimit10m, cfg.RegSuccessIPLimit24h, cfg.RegGlobalLimit10m, len(cfg.TrustedProxies), cfg.TrustCloudflare, cfg.MaxWSConnPerIP)
}

func isAddrTrusted(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func parsePeerAddr(raw string) (netip.Addr, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return netip.Addr{}, "unknown"
	}
	host, _, err := net.SplitHostPort(raw)
	if err != nil {
		host = raw
	}
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if zone := strings.IndexByte(host, '%'); zone > 0 {
		host = host[:zone]
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		unmapped := addr.Unmap()
		return unmapped, unmapped.String()
	}
	if host == "" {
		return netip.Addr{}, "unknown"
	}
	return netip.Addr{}, host
}

func parseHeaderAddr(raw string) (netip.Addr, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

func resolveXFFHop(xff string, isTrusted func(netip.Addr) bool) (rightmostUntrusted, leftmost netip.Addr) {
	if strings.TrimSpace(xff) == "" {
		return netip.Addr{}, netip.Addr{}
	}
	parts := strings.Split(xff, ",")
	for _, part := range parts {
		if u, ok := parseHeaderAddr(part); ok {
			leftmost = u
			break
		}
	}
	// Walk right-to-left so client-prepended entries cannot forge the connecting hop.
	for i := len(parts) - 1; i >= 0; i-- {
		if u, ok := parseHeaderAddr(parts[i]); ok {
			if !isTrusted(u) {
				rightmostUntrusted = u
				break
			}
		}
	}
	return rightmostUntrusted, leftmost
}

// ClientIP extracts the caller IP address while validating proxy/Cloudflare hops against trusted CIDRs.
func (g *SecurityGuard) ClientIP(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	peerAddr, peerStr := parsePeerAddr(r.RemoteAddr)
	if g == nil || !peerAddr.IsValid() {
		return peerStr
	}
	cfg := g.configSnapshot()
	peerIsTrustedProxy := len(cfg.TrustedProxies) > 0 && isAddrTrusted(peerAddr, cfg.TrustedProxies)
	peerIsCloudflare := cfg.TrustCloudflare && isAddrTrusted(peerAddr, cfg.CloudflareCIDRs)

	if !peerIsTrustedProxy && !peerIsCloudflare {
		return peerStr
	}

	if peerIsCloudflare {
		if cfAddr, ok := parseHeaderAddr(r.Header.Get("CF-Connecting-IP")); ok {
			return cfAddr.String()
		}
		if untrusted, leftmost := resolveXFFHop(r.Header.Get("X-Forwarded-For"), func(a netip.Addr) bool {
			return isAddrTrusted(a, cfg.CloudflareCIDRs)
		}); untrusted.IsValid() {
			return untrusted.String()
		} else if leftmost.IsValid() {
			return leftmost.String()
		}
		return peerStr
	}

	// Local/configured reverse proxy hop (e.g. Caddy on 127.0.0.1 -> Go): find the real peer before the proxy.
	hopAddr, leftmost := resolveXFFHop(r.Header.Get("X-Forwarded-For"), func(a netip.Addr) bool {
		return isAddrTrusted(a, cfg.TrustedProxies)
	})
	if !hopAddr.IsValid() {
		if xriAddr, ok := parseHeaderAddr(r.Header.Get("X-Real-IP")); ok {
			hopAddr = xriAddr
		}
	}

	// Only accept CF-Connecting-IP if the upstream hop entering the proxy actually came from Cloudflare's IP ranges.
	if cfg.TrustCloudflare && hopAddr.IsValid() && isAddrTrusted(hopAddr, cfg.CloudflareCIDRs) {
		if cfAddr, ok := parseHeaderAddr(r.Header.Get("CF-Connecting-IP")); ok {
			return cfAddr.String()
		}
		if clientAddr, _ := resolveXFFHop(r.Header.Get("X-Forwarded-For"), func(a netip.Addr) bool {
			return isAddrTrusted(a, cfg.TrustedProxies) || isAddrTrusted(a, cfg.CloudflareCIDRs)
		}); clientAddr.IsValid() {
			return clientAddr.String()
		}
	}

	if hopAddr.IsValid() {
		return hopAddr.String()
	}
	if leftmost.IsValid() {
		return leftmost.String()
	}
	return peerStr
}

func (g *SecurityGuard) hashClientIP(ip string) string {
	mac := hmac.New(sha256.New, g.signingKey)
	mac.Write([]byte("ip:" + ip))
	sum := mac.Sum(nil)
	return fmt.Sprintf("%x", sum[:8])
}

// CheckRegisterQuota verifies per-IP and global registration rate limits before doing expensive hashing or DB work.
func (g *SecurityGuard) CheckRegisterQuota(ip string) (bool, time.Duration, string) {
	if g == nil {
		return true, 0, ""
	}
	if ok, retry := g.regGlobal10m.Check("global"); !ok {
		return false, retry, "当前服务器注册人数较多，请稍后再试"
	}
	if ok, retry := g.regAttemptIP.Check(ip); !ok {
		return false, retry, "注册尝试过于频繁，请稍后再试"
	}
	if ok, retry := g.regSuccessIP10m.Check(ip); !ok {
		return false, retry, "同一网络短时间内注册账号过多，请稍后再试"
	}
	if ok, retry := g.regSuccessIP24h.Check(ip); !ok {
		return false, retry, "同一网络 24 小时内注册账号数已达上限"
	}
	return true, 0, ""
}

// RecordRegisterAttempt counts a registration submission attempt against the per-IP attempt bucket.
func (g *SecurityGuard) RecordRegisterAttempt(ip string) {
	if g == nil {
		return
	}
	g.regAttemptIP.Record(ip)
}

// RecordRegisterSuccess counts a completed account registration against IP and global quotas.
func (g *SecurityGuard) RecordRegisterSuccess(ip string) {
	if g == nil {
		return
	}
	g.regSuccessIP10m.Record(ip)
	g.regSuccessIP24h.Record(ip)
	g.regGlobal10m.Record("global")
}

// AllowPlayerLogin checks whether login is currently locked out for the IP or target username.
func (g *SecurityGuard) AllowPlayerLogin(ip, username string) (bool, time.Duration) {
	if g == nil {
		return true, 0
	}
	userKey := "u:" + strings.ToLower(strings.TrimSpace(username))
	ipKey := "ip:" + ip
	okIP, retryIP := g.loginFailIP.Check(ipKey)
	okUser, retryUser := g.loginFailUser.Check(userKey)
	if !okIP || !okUser {
		if retryIP > retryUser {
			return false, retryIP
		}
		return false, retryUser
	}
	return true, 0
}

// RecordPlayerLoginFailure increments failure counters for both caller IP and username.
func (g *SecurityGuard) RecordPlayerLoginFailure(ip, username string) {
	if g == nil {
		return
	}
	g.loginFailIP.Record("ip:" + ip)
	if u := strings.ToLower(strings.TrimSpace(username)); u != "" {
		g.loginFailUser.Record("u:" + u)
	}
}

// ResetPlayerLoginFailures clears login failure counters after a verified sign-in.
func (g *SecurityGuard) ResetPlayerLoginFailures(ip, username string) {
	if g == nil {
		return
	}
	g.loginFailIP.Reset("ip:" + ip)
	if u := strings.ToLower(strings.TrimSpace(username)); u != "" {
		g.loginFailUser.Reset("u:" + u)
	}
}

func allowDualKeyAndRecord(lim *slidingWindowLimiter, keyA, keyB string) (bool, time.Duration) {
	if lim == nil {
		return true, 0
	}
	if ok, retry := lim.Check(keyA); !ok {
		return false, retry
	}
	if ok, retry := lim.Check(keyB); !ok {
		return false, retry
	}
	lim.Record(keyA)
	lim.Record(keyB)
	return true, 0
}

// AllowRoomCreate enforces per-user and per-IP burst limits on creating quick small rooms.
func (g *SecurityGuard) AllowRoomCreate(userID int64, ip string) (bool, time.Duration) {
	if g == nil {
		return true, 0
	}
	return allowDualKeyAndRecord(g.roomCreate, fmt.Sprintf("u:%d", userID), "ip:"+ip)
}

// AllowMailSend enforces per-user and per-IP burst limits on sending private mail.
func (g *SecurityGuard) AllowMailSend(userID int64, ip string) (bool, time.Duration) {
	if g == nil {
		return true, 0
	}
	return allowDualKeyAndRecord(g.mailSend, fmt.Sprintf("u:%d", userID), "ip:"+ip)
}

// AcquireWSConn enforces MaxWSConnPerIP and returns an idempotent release function.
func (g *SecurityGuard) AcquireWSConn(ip string) (func(), bool) {
	if g == nil {
		return func() {}, true
	}
	cfg := g.configSnapshot()
	if cfg.MaxWSConnPerIP <= 0 {
		return func() {}, true
	}
	g.wsMu.Lock()
	cur := g.wsConnsByIP[ip]
	if cur >= cfg.MaxWSConnPerIP {
		g.wsMu.Unlock()
		return func() {}, false
	}
	g.wsConnsByIP[ip] = cur + 1
	g.wsMu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			g.wsMu.Lock()
			if next := g.wsConnsByIP[ip] - 1; next <= 0 {
				delete(g.wsConnsByIP, ip)
			} else {
				g.wsConnsByIP[ip] = next
			}
			g.wsMu.Unlock()
		})
	}, true
}

func (s *Server) clientIP(r *http.Request) string {
	if s != nil && s.Security != nil {
		return s.Security.ClientIP(r)
	}
	return remoteClientIP(r)
}

func (s *Server) withPlayerSecurity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		p := r.URL.Path
		if strings.HasPrefix(p, "/api/auth/") || strings.HasPrefix(p, "/api/messages/") {
			h.Set("Cache-Control", "no-store")
		}

		isMutating := r.Method == http.MethodPost || r.Method == http.MethodPut ||
			r.Method == http.MethodPatch || r.Method == http.MethodDelete
		if isMutating && strings.HasPrefix(p, "/api/") && p != "/ws" && r.Header.Get("Upgrade") == "" && r.Body != nil {
			maxBytes := int64(defaultAPIMaxBodyBytes)
			if strings.HasPrefix(p, "/api/auth/") {
				maxBytes = int64(defaultAuthMaxBodyBytes)
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}

		next.ServeHTTP(w, r)
	})
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "请求体过大")
			return false
		}
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return false
	}
	return true
}

func writeTooManyRequests(w http.ResponseWriter, retryAfter time.Duration, msg string) {
	secs := int(math.Ceil(retryAfter.Seconds()))
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	writeError(w, http.StatusTooManyRequests, msg)
}
