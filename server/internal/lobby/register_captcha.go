package lobby

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dts2d/internal/protocol"
)

const (
	captchaAlphabet      = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	captchaLength        = 4
	captchaWidth         = 168
	captchaHeight        = 54
	maxSpentChallengeIDs = 20000
	turnstileActionName  = "signup"
)

type registerChallengeClaims struct {
	ID          string `json:"id"`
	AnsHash     string `json:"ah"`
	IPHash      string `json:"ih"`
	IssuedAtMs  int64  `json:"iat"`
	ExpiresAtMs int64  `json:"exp"`
}

type turnstileVerifyResponse struct {
	Success    bool     `json:"success"`
	Action     string   `json:"action"`
	Hostname   string   `json:"hostname"`
	ErrorCodes []string `json:"error-codes"`
}

var captchaFont5x7 = map[byte][7]uint8{
	'2': {0b01110, 0b10001, 0b00001, 0b00110, 0b01000, 0b10000, 0b11111},
	'3': {0b11110, 0b00001, 0b00001, 0b01110, 0b00001, 0b00001, 0b11110},
	'4': {0b00010, 0b00110, 0b01010, 0b10010, 0b11111, 0b00010, 0b00010},
	'5': {0b11111, 0b10000, 0b11110, 0b00001, 0b00001, 0b10001, 0b01110},
	'6': {0b01110, 0b10000, 0b11110, 0b10001, 0b10001, 0b10001, 0b01110},
	'7': {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b01000, 0b01000},
	'8': {0b01110, 0b10001, 0b10001, 0b01110, 0b10001, 0b10001, 0b01110},
	'9': {0b01110, 0b10001, 0b10001, 0b01111, 0b00001, 0b00001, 0b01110},
	'A': {0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'B': {0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110},
	'C': {0b01110, 0b10001, 0b10000, 0b10000, 0b10000, 0b10001, 0b01110},
	'D': {0b11110, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b11110},
	'E': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b11111},
	'F': {0b11111, 0b10000, 0b10000, 0b11110, 0b10000, 0b10000, 0b10000},
	'G': {0b01110, 0b10001, 0b10000, 0b10111, 0b10001, 0b10001, 0b01110},
	'H': {0b10001, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001},
	'J': {0b00111, 0b00010, 0b00010, 0b00010, 0b10010, 0b10010, 0b01100},
	'K': {0b10001, 0b10010, 0b10100, 0b11000, 0b10100, 0b10010, 0b10001},
	'M': {0b10001, 0b11011, 0b10101, 0b10101, 0b10001, 0b10001, 0b10001},
	'N': {0b10001, 0b11001, 0b10101, 0b10011, 0b10001, 0b10001, 0b10001},
	'P': {0b11110, 0b10001, 0b10001, 0b11110, 0b10000, 0b10000, 0b10000},
	'Q': {0b01110, 0b10001, 0b10001, 0b10001, 0b10101, 0b10010, 0b01101},
	'R': {0b11110, 0b10001, 0b10001, 0b11110, 0b10100, 0b10010, 0b10001},
	'S': {0b01111, 0b10000, 0b10000, 0b01110, 0b00001, 0b00001, 0b11110},
	'T': {0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100},
	'U': {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01110},
	'V': {0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b01010, 0b00100},
	'W': {0b10001, 0b10001, 0b10001, 0b10101, 0b10101, 0b11011, 0b10001},
	'X': {0b10001, 0b10001, 0b01010, 0b00100, 0b01010, 0b10001, 0b10001},
	'Y': {0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100, 0b00100},
	'Z': {0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b10000, 0b11111},
}

func cryptoRandInt(max int) int {
	if max <= 1 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(n.Int64())
}

func cryptoRandFloat(min, max float64) float64 {
	const prec = 10000
	v := float64(cryptoRandInt(prec+1)) / float64(prec)
	return min + v*(max-min)
}

func randomCaptchaCode() string {
	buf := make([]byte, captchaLength)
	for i := range buf {
		buf[i] = captchaAlphabet[cryptoRandInt(len(captchaAlphabet))]
	}
	return string(buf)
}

func randomChallengeID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (g *SecurityGuard) hashAnswer(id, answer string) string {
	normalized := strings.ToUpper(strings.TrimSpace(answer))
	mac := hmac.New(sha256.New, g.signingKey)
	mac.Write([]byte("ans:" + id + ":" + normalized))
	return hex.EncodeToString(mac.Sum(nil))
}

func (g *SecurityGuard) signChallengeToken(claims registerChallengeClaims) (string, error) {
	raw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, g.signingKey)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload + "." + sig, nil
}

func (g *SecurityGuard) parseChallengeToken(token string) (*registerChallengeClaims, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 {
		return nil, fmt.Errorf("malformed challenge token")
	}
	payload, sigB64 := parts[0], parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, g.signingKey)
	mac.Write([]byte(payload))
	if subtle.ConstantTimeCompare(sig, mac.Sum(nil)) != 1 {
		return nil, fmt.Errorf("invalid challenge signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, err
	}
	var claims registerChallengeClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return nil, err
	}
	return &claims, nil
}

func (g *SecurityGuard) consumeChallengeID(id string, expMs, nowMs int64) bool {
	if id == "" {
		return false
	}
	g.spentMu.Lock()
	defer g.spentMu.Unlock()

	if len(g.spentIDs) >= maxSpentChallengeIDs {
		for k, exp := range g.spentIDs {
			if exp <= nowMs {
				delete(g.spentIDs, k)
			}
		}
		if len(g.spentIDs) >= maxSpentChallengeIDs {
			g.spentIDs = make(map[string]int64)
		}
	}
	if _, seen := g.spentIDs[id]; seen {
		return false
	}
	if expMs <= nowMs {
		expMs = nowMs + int64(g.configSnapshot().ChallengeTTL/time.Millisecond)
	}
	g.spentIDs[id] = expMs
	return true
}

func renderCaptchaPNG(code string) (string, error) {
	img := image.NewRGBA(image.Rect(0, 0, captchaWidth, captchaHeight))

	// Warm archival paper tone works cleanly across both Classic dark cards and Neo dossier surfaces.
	for y := 0; y < captchaHeight; y++ {
		for x := 0; x < captchaWidth; x++ {
			jitter := cryptoRandInt(10) - 5
			r := clampByte(241 - (x*8)/captchaWidth + jitter)
			g := clampByte(236 - (y*8)/captchaHeight + jitter)
			b := clampByte(223 - ((x+y)*7)/(captchaWidth+captchaHeight) + jitter)
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	bgLineColors := []color.RGBA{
		{R: 175, G: 162, B: 142, A: 255},
		{R: 158, G: 168, B: 178, A: 255},
		{R: 185, G: 150, B: 148, A: 255},
	}
	for i := 0; i < 3; i++ {
		drawLine(
			img,
			cryptoRandInt(captchaWidth/4), cryptoRandInt(captchaHeight),
			captchaWidth-1-cryptoRandInt(captchaWidth/4), cryptoRandInt(captchaHeight),
			bgLineColors[i%len(bgLineColors)],
		)
	}

	inkPalette := []color.RGBA{
		{R: 28, G: 44, B: 68, A: 255},
		{R: 112, G: 28, B: 34, A: 255},
		{R: 30, G: 76, B: 52, A: 255},
		{R: 78, G: 48, B: 26, A: 255},
	}

	stepX := float64(captchaWidth-28) / float64(len(code))
	for i := 0; i < len(code); i++ {
		glyph, ok := captchaFont5x7[code[i]]
		if !ok {
			continue
		}
		cx := 24.0 + stepX*float64(i) + stepX*0.35 + cryptoRandFloat(-3.0, 3.0)
		cy := float64(captchaHeight)/2.0 + cryptoRandFloat(-4.0, 4.0)
		scale := cryptoRandFloat(4.2, 4.9)
		angle := cryptoRandFloat(-0.24, 0.24)
		shear := cryptoRandFloat(-0.14, 0.14)
		ink := inkPalette[(i+cryptoRandInt(len(inkPalette)))%len(inkPalette)]
		drawTransformedGlyph(img, glyph, cx, cy, scale, angle, shear, ink)
	}

	warped := applyWaveWarp(img, cryptoRandFloat(1.3, 2.2), cryptoRandFloat(0.08, 0.13), cryptoRandFloat(0, 6.28))

	for i := 0; i < 2; i++ {
		drawLine(
			warped,
			cryptoRandInt(24), cryptoRandInt(captchaHeight),
			captchaWidth-1-cryptoRandInt(24), cryptoRandInt(captchaHeight),
			color.RGBA{R: 88, G: 78, B: 66, A: 255},
		)
	}
	for i := 0; i < 42; i++ {
		px := cryptoRandInt(captchaWidth)
		py := cryptoRandInt(captchaHeight)
		warped.SetRGBA(px, py, color.RGBA{
			R: uint8(70 + cryptoRandInt(90)),
			G: uint8(65 + cryptoRandInt(90)),
			B: uint8(58 + cryptoRandInt(90)),
			A: 255,
		})
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, warped); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func drawTransformedGlyph(img *image.RGBA, glyph [7]uint8, cx, cy, scale, angle, shear float64, ink color.RGBA) {
	cosA := math.Cos(-angle)
	sinA := math.Sin(-angle)
	halfW := 2.5
	halfH := 3.5
	radius := int(math.Ceil(scale*5.0)) + 2
	minX := maxInt(0, int(math.Floor(cx))-radius)
	maxX := minInt(captchaWidth-1, int(math.Ceil(cx))+radius)
	minY := maxInt(0, int(math.Floor(cy))-radius)
	maxY := minInt(captchaHeight-1, int(math.Ceil(cy))+radius)

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			rx := (dx*cosA - dy*sinA) / scale
			ry := (dx*sinA + dy*cosA) / scale
			rx -= shear * ry
			gx := int(math.Floor(rx + halfW))
			gy := int(math.Floor(ry + halfH))
			if gx >= 0 && gx < 5 && gy >= 0 && gy < 7 {
				if (glyph[gy]>>(4-uint(gx)))&1 == 1 {
					img.SetRGBA(x, y, ink)
				}
			}
		}
	}
}

func applyWaveWarp(src *image.RGBA, ampY, freq, phase float64) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	for y := 0; y < captchaHeight; y++ {
		for x := 0; x < captchaWidth; x++ {
			sy := int(math.Round(float64(y) + ampY*math.Sin(float64(x)*freq+phase)))
			if sy < 0 {
				sy = 0
			} else if sy >= captchaHeight {
				sy = captchaHeight - 1
			}
			dst.SetRGBA(x, y, src.RGBAAt(x, sy))
		}
	}
	return dst
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	for {
		if x0 >= 0 && x0 < captchaWidth && y0 >= 0 && y0 < captchaHeight {
			img.SetRGBA(x0, y0, c)
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// IssueRegisterChallenge issues either a Turnstile prompt or a fresh raster PNG CAPTCHA challenge for registration.
func (g *SecurityGuard) IssueRegisterChallenge(r *http.Request) (protocol.RegisterChallengeResponse, int, time.Duration, string) {
	cfg := g.configSnapshot()
	if !cfg.RequireRegisterChallenge {
		return protocol.RegisterChallengeResponse{
			Enabled: false,
			Mode:    "none",
		}, http.StatusOK, 0, ""
	}
	ip := g.ClientIP(r)
	if ok, retry := g.regChallengeIP.AllowAndRecord(ip); !ok {
		return protocol.RegisterChallengeResponse{}, http.StatusTooManyRequests, retry, "获取验证码过于频繁，请稍后再试"
	}
	if g.useTurnstile(cfg) {
		return protocol.RegisterChallengeResponse{
			Enabled:          true,
			Mode:             "turnstile",
			TurnstileSiteKey: cfg.TurnstileSiteKey,
			Prompt:           "请完成 Cloudflare Turnstile 人机验证",
		}, http.StatusOK, 0, ""
	}

	code := randomCaptchaCode()
	id := randomChallengeID()
	nowMs := g.now().UTC().UnixMilli()
	expMs := nowMs + int64(cfg.ChallengeTTL/time.Millisecond)
	claims := registerChallengeClaims{
		ID:          id,
		AnsHash:     g.hashAnswer(id, code),
		IPHash:      g.hashClientIP(ip),
		IssuedAtMs:  nowMs,
		ExpiresAtMs: expMs,
	}
	token, err := g.signChallengeToken(claims)
	if err != nil {
		return protocol.RegisterChallengeResponse{}, http.StatusInternalServerError, 0, "签发注册验证码失败"
	}
	dataURI, err := renderCaptchaPNG(code)
	if err != nil {
		return protocol.RegisterChallengeResponse{}, http.StatusInternalServerError, 0, "生成注册验证码失败"
	}
	return protocol.RegisterChallengeResponse{
		Enabled:        true,
		Mode:           "captcha",
		ChallengeID:    id,
		ChallengeToken: token,
		ImageDataURI:   dataURI,
		Prompt:         "请输入图片中的 4 位字符（不区分大小写）",
		ExpiresInSec:   int(cfg.ChallengeTTL.Seconds()),
	}, http.StatusOK, 0, ""
}

// VerifyRegisterChallenge validates honeypot, minimum human-fill timing, single-use CAPTCHA or Turnstile siteverify.
func (g *SecurityGuard) VerifyRegisterChallenge(ctx context.Context, r *http.Request, req protocol.RegisterRequest) (int, string) {
	if strings.TrimSpace(req.Website) != "" {
		return http.StatusBadRequest, "注册校验未通过，请刷新页面重试"
	}
	if g == nil {
		return http.StatusOK, ""
	}
	cfg := g.configSnapshot()
	if !cfg.RequireRegisterChallenge {
		return http.StatusOK, ""
	}
	ip := g.ClientIP(r)
	if g.useTurnstile(cfg) {
		if err := g.verifyTurnstileToken(ctx, cfg, req.TurnstileToken, ip); err != nil {
			return http.StatusBadRequest, "人机验证未通过，请重新完成验证"
		}
		return http.StatusOK, ""
	}

	token := strings.TrimSpace(req.ChallengeToken)
	answer := strings.TrimSpace(req.ChallengeAnswer)
	if token == "" || answer == "" {
		return http.StatusBadRequest, "请填写注册验证码"
	}
	claims, err := g.parseChallengeToken(token)
	if err != nil {
		return http.StatusBadRequest, "验证码无效，请刷新后重试"
	}
	if reqID := strings.TrimSpace(req.ChallengeID); reqID != "" && reqID != claims.ID {
		return http.StatusBadRequest, "验证码编号不匹配，请刷新后重试"
	}
	nowMs := g.now().UTC().UnixMilli()
	if claims.ExpiresAtMs <= nowMs {
		return http.StatusBadRequest, "验证码已过期，请刷新后重试"
	}
	if cfg.MinChallengeFillDuration > 0 && nowMs-claims.IssuedAtMs < cfg.MinChallengeFillDuration.Milliseconds() {
		return http.StatusBadRequest, "提交过快，请确认验证码后重试"
	}
	if !g.consumeChallengeID(claims.ID, claims.ExpiresAtMs, nowMs) {
		return http.StatusBadRequest, "验证码已失效，请刷新后重试"
	}
	if subtle.ConstantTimeCompare([]byte(claims.IPHash), []byte(g.hashClientIP(ip))) != 1 {
		return http.StatusBadRequest, "网络环境发生变化，请刷新验证码后重试"
	}
	expectedHash := g.hashAnswer(claims.ID, answer)
	if subtle.ConstantTimeCompare([]byte(claims.AnsHash), []byte(expectedHash)) != 1 {
		return http.StatusBadRequest, "验证码错误，请刷新后重试"
	}
	return http.StatusOK, ""
}

func (g *SecurityGuard) verifyTurnstileToken(ctx context.Context, cfg SecurityConfig, token, clientIP string) error {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 2048 {
		return fmt.Errorf("missing or invalid turnstile token")
	}
	if len(cfg.TurnstileHostnames) == 0 {
		return fmt.Errorf("turnstile hostnames allowlist is empty")
	}
	form := url.Values{}
	form.Set("secret", cfg.TurnstileSecretKey)
	form.Set("response", token)
	if clientIP != "" && clientIP != "unknown" {
		form.Set("remoteip", clientIP)
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(verifyCtx, http.MethodPost, cfg.TurnstileEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := g.httpClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("turnstile siteverify status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		return err
	}
	var res turnstileVerifyResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return err
	}
	if !res.Success {
		return fmt.Errorf("turnstile rejected: %v", res.ErrorCodes)
	}
	if res.Action != turnstileActionName {
		return fmt.Errorf("turnstile action mismatch: %q", res.Action)
	}
	matchedHost := false
	for _, allowed := range cfg.TurnstileHostnames {
		if strings.EqualFold(strings.TrimSpace(res.Hostname), allowed) {
			matchedHost = true
			break
		}
	}
	if !matchedHost {
		return fmt.Errorf("turnstile hostname mismatch: %q", res.Hostname)
	}
	return nil
}
