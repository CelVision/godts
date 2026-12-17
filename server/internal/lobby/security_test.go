package lobby_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func newSecurityTestServer(t *testing.T, withChallenge bool) (*lobby.Server, http.Handler) {
	t.Helper()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	dbPath := filepath.Join(t.TempDir(), "sec.db")
	repo, err := store.OpenSQLite(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	t.Cleanup(srv.Close)
	srv.Security.SetRequireRegisterChallenge(withChallenge)
	return srv, srv.Routes()
}

func doJSONReqWithHeaders(
	t *testing.T,
	handler http.Handler,
	method, path, token, remoteAddr string,
	extraHeaders map[string]string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		switch v := body.(type) {
		case []byte:
			buf.Write(v)
		case string:
			buf.WriteString(v)
		default:
			if err := json.NewEncoder(&buf).Encode(v); err != nil {
				t.Fatalf("encode body: %v", err)
			}
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if remoteAddr != "" {
		req.RemoteAddr = remoteAddr
	}
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestSecurityHeadersAndOversizedBodyCap(t *testing.T) {
	_, h := newSecurityTestServer(t, true)

	rec := doJSONReqWithHeaders(t, h, http.MethodGet, "/api/auth/register-challenge", "", "203.0.113.10:4000", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on challenge, got %d (%s)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q", got)
	}
	if got := rec.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
		t.Fatalf("Referrer-Policy = %q", got)
	}
	if got := rec.Header().Get("Permissions-Policy"); got == "" {
		t.Fatalf("expected Permissions-Policy header")
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("expected Cache-Control: no-store on /api/auth/*, got %q", got)
	}

	// Auth body limit is 16 KiB; 24 KiB payload should be rejected with 413 Request Entity Too Large.
	oversized := fmt.Sprintf(`{"username":"spammer","password":"%s"}`, strings.Repeat("A", 24*1024))
	recBig := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "203.0.113.10:4001", nil, oversized)
	if recBig.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for oversized auth payload, got %d (%s)", recBig.Code, recBig.Body.String())
	}
}

func TestRegisterChallengePNGAndReplayTimingIPBinding(t *testing.T) {
	srv, h := newSecurityTestServer(t, true)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	srv.Security.SetNowFunc(func() time.Time { return now })

	clientIP := "198.51.100.42"
	remote := clientIP + ":50001"

	// 1. Fetch CAPTCHA image and verify valid PNG data URI.
	recChal := doJSONReqWithHeaders(t, h, http.MethodGet, "/api/auth/register-challenge", "", remote, nil, nil)
	if recChal.Code != http.StatusOK {
		t.Fatalf("challenge GET failed: %d %s", recChal.Code, recChal.Body.String())
	}
	var chal protocol.RegisterChallengeResponse
	if err := json.Unmarshal(recChal.Body.Bytes(), &chal); err != nil {
		t.Fatalf("decode challenge: %v", err)
	}
	if !chal.Enabled || chal.Mode != "captcha" || chal.ChallengeToken == "" || chal.ChallengeID == "" {
		t.Fatalf("unexpected challenge payload: %+v", chal)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(chal.ImageDataURI, prefix) {
		t.Fatalf("expected PNG data URI, got %q", chal.ImageDataURI[:min(40, len(chal.ImageDataURI))])
	}
	pngBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(chal.ImageDataURI, prefix))
	if err != nil {
		t.Fatalf("base64 decode captcha png: %v", err)
	}
	imgCfg, err := png.DecodeConfig(bytes.NewReader(pngBytes))
	if err != nil || imgCfg.Width != 168 || imgCfg.Height != 54 {
		t.Fatalf("invalid captcha png (%v, %dx%d)", err, imgCfg.Width, imgCfg.Height)
	}

	// 2. Empty or missing challenge should be rejected cleanly without creating user.
	recEmpty := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", remote, nil, protocol.RegisterRequest{
		Username: "bot_empty",
		Password: "password123",
	})
	if recEmpty.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on missing challenge, got %d", recEmpty.Code)
	}

	// 3. Mint known challenge answer for white-box verification tests.
	knownTok, err := srv.Security.MintTestChallengeFor(clientIP, "chal-1", "AB7K", now, now.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("MintTestChallengeFor: %v", err)
	}

	// Too-fast submission (< MinChallengeFillDuration) is rejected AND burns the challenge.
	recFast := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", remote, nil, protocol.RegisterRequest{
		Username:        "bot_fast",
		Password:        "password123",
		ChallengeID:     "chal-1",
		ChallengeToken:  knownTok,
		ChallengeAnswer: "AB7K",
	})
	if recFast.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on instant submission, got %d (%s)", recFast.Code, recFast.Body.String())
	}

	// Advance clock by 2s and verify valid registration succeeds (case-insensitive answer).
	tokValid, err := srv.Security.MintTestChallengeFor(clientIP, "chal-2", "AB7K", now, now.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("MintTestChallengeFor chal-2: %v", err)
	}
	now = now.Add(2 * time.Second)
	recOK := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", remote, nil, protocol.RegisterRequest{
		Username:        "human_user",
		Password:        "password123",
		ChallengeID:     "chal-2",
		ChallengeToken:  tokValid,
		ChallengeAnswer: "ab7k",
	})
	if recOK.Code != http.StatusCreated {
		t.Fatalf("expected 201 on valid captcha registration, got %d (%s)", recOK.Code, recOK.Body.String())
	}

	// Replaying the same token must fail.
	recReplay := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", remote, nil, protocol.RegisterRequest{
		Username:        "human_replay",
		Password:        "password123",
		ChallengeID:     "chal-2",
		ChallengeToken:  tokValid,
		ChallengeAnswer: "ab7k",
	})
	if recReplay.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on replayed challenge token, got %d", recReplay.Code)
	}

	// Wrong IP binding must fail.
	tokIPMismatch, _ := srv.Security.MintTestChallengeFor(clientIP, "chal-3", "ZX9M", now, now.Add(5*time.Minute))
	now = now.Add(2 * time.Second)
	recOtherIP := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "198.51.100.99:50002", nil, protocol.RegisterRequest{
		Username:        "other_ip_bot",
		Password:        "password123",
		ChallengeID:     "chal-3",
		ChallengeToken:  tokIPMismatch,
		ChallengeAnswer: "ZX9M",
	})
	if recOtherIP.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on IP mismatch, got %d", recOtherIP.Code)
	}

	// Expired challenge must fail.
	tokExpired, _ := srv.Security.MintTestChallengeFor(clientIP, "chal-4", "ZX9M", now, now.Add(1*time.Minute))
	now = now.Add(2 * time.Minute)
	recExpired := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", remote, nil, protocol.RegisterRequest{
		Username:        "late_bot",
		Password:        "password123",
		ChallengeID:     "chal-4",
		ChallengeToken:  tokExpired,
		ChallengeAnswer: "ZX9M",
	})
	if recExpired.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on expired challenge, got %d", recExpired.Code)
	}
}

func TestRegisterHoneypotAndInputSanitization(t *testing.T) {
	_, h := newSecurityTestServer(t, false)

	// Honeypot triggered even when CAPTCHA is off.
	recHoney := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "203.0.113.20:1001", nil, protocol.RegisterRequest{
		Username: "honey_bot",
		Password: "password123",
		Website:  "https://spam.example.com",
	})
	if recHoney.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on honeypot field, got %d", recHoney.Code)
	}

	// Path-traversal avatar rejected.
	recAvatar := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "203.0.113.21:1001", nil, protocol.RegisterRequest{
		Username: "bad_avatar",
		Password: "password123",
		Avatar:   "../../etc/passwd",
	})
	if recAvatar.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid avatar, got %d", recAvatar.Code)
	}

	// Oversized displayName rejected.
	recNick := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "203.0.113.22:1001", nil, protocol.RegisterRequest{
		Username:    "long_nick",
		Password:    "password123",
		DisplayName: strings.Repeat("名", 30),
	})
	if recNick.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on oversized displayName, got %d", recNick.Code)
	}
}

func TestRegisterTurnstileSiteverifyContract(t *testing.T) {
	var mockMode string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch mockMode {
		case "ok":
			_, _ = w.Write([]byte(`{"success":true,"action":"signup","hostname":"play.example.com"}`))
		case "wrong-action":
			_, _ = w.Write([]byte(`{"success":true,"action":"login","hostname":"play.example.com"}`))
		case "wrong-host":
			_, _ = w.Write([]byte(`{"success":true,"action":"signup","hostname":"evil.example.net"}`))
		case "server-error":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
		}
	}))
	defer ts.Close()

	srv, h := newSecurityTestServer(t, true)
	srv.Security.ConfigureTurnstileForTest("site-key-123", "secret-key-456", ts.URL, []string{"play.example.com"})

	// Challenge response should switch to turnstile mode cleanly.
	recChal := doJSONReqWithHeaders(t, h, http.MethodGet, "/api/auth/register-challenge", "", "203.0.113.30:2000", nil, nil)
	var chal protocol.RegisterChallengeResponse
	_ = json.Unmarshal(recChal.Body.Bytes(), &chal)
	if chal.Mode != "turnstile" || chal.TurnstileSiteKey != "site-key-123" {
		t.Fatalf("expected turnstile mode challenge, got %+v", chal)
	}

	mockMode = "ok"
	recOK := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "203.0.113.30:2001", nil, protocol.RegisterRequest{
		Username:       "ts_user_ok",
		Password:       "password123",
		TurnstileToken: "valid.token.abc",
	})
	if recOK.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid turnstile verification, got %d (%s)", recOK.Code, recOK.Body.String())
	}

	for _, badMode := range []string{"wrong-action", "wrong-host", "server-error", "fail"} {
		mockMode = badMode
		recBad := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "203.0.113.31:2002", nil, protocol.RegisterRequest{
			Username:       "ts_bad_" + strings.ReplaceAll(badMode, "-", "_"),
			Password:       "password123",
			TurnstileToken: "some.token",
		})
		if recBad.Code != http.StatusBadRequest {
			t.Fatalf("mode %s should fail closed with 400, got %d (%s)", badMode, recBad.Code, recBad.Body.String())
		}
	}
}

func TestRegisterRateLimitGlobalAndTrustedProxyIP(t *testing.T) {
	srv, h := newSecurityTestServer(t, false)

	// Configure trusted loopback proxy and verify untrusted X-Forwarded-For spoofing is ignored.
	cfg := lobby.LoadSecurityConfigFromEnv()
	cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/8")}
	cfg.RegSuccessIPLimit10m = 2
	cfg.RegGlobalLimit10m = 3
	srv.Security = lobby.NewSecurityGuard(cfg, srv.Auth.ChallengeSigningKey())

	// Untrusted peer 198.51.100.5 tries to rotate X-Forwarded-For per request; should still be rate-limited at 2!
	for i := 1; i <= 2; i++ {
		rec := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "198.51.100.5:3000", map[string]string{
			"X-Forwarded-For": fmt.Sprintf("10.0.0.%d", i),
		}, protocol.RegisterRequest{
			Username: fmt.Sprintf("spoof_%d", i),
			Password: "password123",
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("spoof_%d expected 201, got %d", i, rec.Code)
		}
	}
	recSpoofBlocked := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "198.51.100.5:3000", map[string]string{
		"X-Forwarded-For": "10.0.0.99",
	}, protocol.RegisterRequest{
		Username: "spoof_3",
		Password: "password123",
	})
	if recSpoofBlocked.Code != http.StatusTooManyRequests || recSpoofBlocked.Header().Get("Retry-After") == "" {
		t.Fatalf("expected 429 with Retry-After when untrusted peer spoofs XFF, got %d", recSpoofBlocked.Code)
	}

	// Trusted loopback proxy passes spoofed leftmost + real client IP rightmost before proxy:
	// first request (real client 203.0.113.70) succeeds, hitting RegGlobalLimit10m=3.
	recProxyOK := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "127.0.0.1:4100", map[string]string{
		"X-Forwarded-For": "1.1.1.1, 203.0.113.70",
	}, protocol.RegisterRequest{
		Username: "proxied_user",
		Password: "password123",
	})
	if recProxyOK.Code != http.StatusCreated {
		t.Fatalf("expected 201 from trusted proxy, got %d (%s)", recProxyOK.Code, recProxyOK.Body.String())
	}

	// Next request from a completely different IP (via trusted Cloudflare proxy hop) should hit RegGlobalLimit10m=3!
	recGlobal := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", "127.0.0.1:4101", map[string]string{
		"X-Forwarded-For": "203.0.113.71",
	}, protocol.RegisterRequest{
		Username: "global_cap_user",
		Password: "password123",
	})
	if recGlobal.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 from global register cap, got %d (%s)", recGlobal.Code, recGlobal.Body.String())
	}
}

func TestCloudflareClientIPSpoofProtection(t *testing.T) {
	cfg := lobby.LoadSecurityConfigFromEnv()
	cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/8")}
	cfg.TrustCloudflare = true
	guard := lobby.NewSecurityGuard(cfg, []byte("0123456789abcdef0123456789abcdef"))

	makeReq := func(remoteAddr string, headers map[string]string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.RemoteAddr = remoteAddr
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		return req
	}

	// 1. Caddy (127.0.0.1) forwards an official Cloudflare IP hop -> trust CF-Connecting-IP.
	gotCF := guard.ClientIP(makeReq("127.0.0.1:5000", map[string]string{
		"X-Forwarded-For":  "1.1.1.1, 104.16.10.20",
		"CF-Connecting-IP": "203.0.113.71",
	}))
	if gotCF != "203.0.113.71" {
		t.Fatalf("expected verified Cloudflare CF-Connecting-IP 203.0.113.71, got %q", gotCF)
	}

	// 2. Caddy forwards a direct / origin-bypass visitor spoofing CF-Connecting-IP -> ignore CF-Connecting-IP!
	gotSpoofBehindCaddy := guard.ClientIP(makeReq("127.0.0.1:5001", map[string]string{
		"X-Forwarded-For":  "104.16.10.20, 198.51.100.77",
		"CF-Connecting-IP": "1.2.3.4",
	}))
	if gotSpoofBehindCaddy != "198.51.100.77" {
		t.Fatalf("expected real direct hop 198.51.100.77 instead of forged CF-Connecting-IP, got %q", gotSpoofBehindCaddy)
	}

	// 3. Direct Cloudflare edge connection -> trust CF-Connecting-IP.
	gotDirectCF := guard.ClientIP(makeReq("172.64.1.5:443", map[string]string{
		"CF-Connecting-IP": "203.0.113.88",
	}))
	if gotDirectCF != "203.0.113.88" {
		t.Fatalf("expected direct Cloudflare edge CF-Connecting-IP 203.0.113.88, got %q", gotDirectCF)
	}

	// 4. Untrusted peer spoofing forwarding headers directly -> ignore all headers.
	gotUntrusted := guard.ClientIP(makeReq("198.51.100.55:443", map[string]string{
		"X-Forwarded-For":  "203.0.113.99",
		"CF-Connecting-IP": "8.8.8.8",
	}))
	if gotUntrusted != "198.51.100.55" {
		t.Fatalf("expected untrusted peer IP 198.51.100.55, got %q", gotUntrusted)
	}
}

func TestChallengeIssueLoginLockoutRoomMailAndWSCaps(t *testing.T) {
	srv, h := newSecurityTestServer(t, true)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	srv.Security.SetNowFunc(func() time.Time { return now })

	// 1. Challenge endpoint rate limit (20 / 5m).
	for i := 0; i < 20; i++ {
		rec := doJSONReqWithHeaders(t, h, http.MethodGet, "/api/auth/register-challenge", "", "203.0.113.50:1200", nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("challenge #%d expected 200, got %d", i+1, rec.Code)
		}
	}
	recChalLimited := doJSONReqWithHeaders(t, h, http.MethodGet, "/api/auth/register-challenge", "", "203.0.113.50:1200", nil, nil)
	if recChalLimited.Code != http.StatusTooManyRequests {
		t.Fatalf("21st challenge expected 429, got %d", recChalLimited.Code)
	}

	// Register two valid users via minted tokens so we can test login lockout, room creation, and mail limits.
	registerViaMint := func(uname, ip string) string {
		tok, _ := srv.Security.MintTestChallengeFor(ip, "id-"+uname, "ABCD", now, now.Add(5*time.Minute))
		now = now.Add(2 * time.Second)
		rec := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/register", "", ip+":1000", nil, protocol.RegisterRequest{
			Username:        uname,
			Password:        "secret123",
			ChallengeID:     "id-" + uname,
			ChallengeToken:  tok,
			ChallengeAnswer: "ABCD",
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("register %s failed: %d %s", uname, rec.Code, rec.Body.String())
		}
		var out protocol.RegisterResponse[store.User]
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.Token
	}

	tokenAlice := registerViaMint("sec_alice", "203.0.113.60")
	_ = registerViaMint("sec_bob", "203.0.113.61")

	// 2. Player login brute-force lockout (LoginFailUserLimit = 8).
	for i := 0; i < 8; i++ {
		rec := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/login", "", "203.0.113.62:2000", nil, map[string]string{
			"username": "sec_alice",
			"password": "wrong-password",
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("bad login #%d expected 401, got %d", i+1, rec.Code)
		}
	}
	recLocked := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/auth/login", "", "203.0.113.62:2000", nil, map[string]string{
		"username": "sec_alice",
		"password": "secret123",
	})
	if recLocked.Code != http.StatusTooManyRequests || recLocked.Header().Get("Retry-After") == "" {
		t.Fatalf("expected 429 login lockout even on right password, got %d", recLocked.Code)
	}

	// 3. Room creation rate limit (6 / 10m): create & close 6 small rooms, 7th create returns 429.
	for i := 0; i < 6; i++ {
		recCreate := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/rooms", tokenAlice, "203.0.113.60:2000", nil, map[string]string{
			"name": fmt.Sprintf("r-%d", i),
		})
		if recCreate.Code != http.StatusCreated {
			t.Fatalf("create room #%d expected 201, got %d (%s)", i+1, recCreate.Code, recCreate.Body.String())
		}
		var env protocol.RoomEnvelope[engine.RoomSummary]
		_ = json.Unmarshal(recCreate.Body.Bytes(), &env)
		recClose := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/rooms/"+env.Room.ID+"/close", tokenAlice, "203.0.113.60:2000", nil, nil)
		if recClose.Code != http.StatusOK {
			t.Fatalf("close room #%d failed: %d", i+1, recClose.Code)
		}
	}
	recRoomRate := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/rooms", tokenAlice, "203.0.113.60:2000", nil, map[string]string{
		"name": "r-excess",
	})
	if recRoomRate.Code != http.StatusTooManyRequests {
		t.Fatalf("7th room create expected 429, got %d (%s)", recRoomRate.Code, recRoomRate.Body.String())
	}

	// 4. Mail send rate limit (15 / 5m).
	for i := 0; i < 15; i++ {
		recMail := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/messages/send", tokenAlice, "203.0.113.60:2000", nil, map[string]string{
			"toUsername": "sec_bob",
			"title":      fmt.Sprintf("msg-%d", i),
			"content":    "hello",
		})
		if recMail.Code != http.StatusCreated {
			t.Fatalf("send mail #%d expected 201, got %d (%s)", i+1, recMail.Code, recMail.Body.String())
		}
	}
	recMailLimited := doJSONReqWithHeaders(t, h, http.MethodPost, "/api/messages/send", tokenAlice, "203.0.113.60:2000", nil, map[string]string{
		"toUsername": "sec_bob",
		"title":      "msg-excess",
		"content":    "spam",
	})
	if recMailLimited.Code != http.StatusTooManyRequests {
		t.Fatalf("16th mail expected 429, got %d", recMailLimited.Code)
	}

	// 5. Per-IP concurrent WS connection cap (MaxWSConnPerIP = 16).
	releases := make([]func(), 0, 16)
	for i := 0; i < 16; i++ {
		rel, ok := srv.Security.AcquireWSConn("203.0.113.80")
		if !ok {
			t.Fatalf("WS slot %d should be allowed", i+1)
		}
		releases = append(releases, rel)
	}
	if _, ok := srv.Security.AcquireWSConn("203.0.113.80"); ok {
		t.Fatalf("17th concurrent WS slot from same IP should be denied")
	}
	releases[0]()
	releases[0]() // verify idempotent release does not double-decrement
	relReacquired, ok := srv.Security.AcquireWSConn("203.0.113.80")
	if !ok {
		t.Fatalf("expected WS slot to reopen after release")
	}
	relReacquired()
}
