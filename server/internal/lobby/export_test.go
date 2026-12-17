package lobby

import "time"

// MintTestChallengeFor creates a valid signed registration challenge token for white-box/integration tests.
func (g *SecurityGuard) MintTestChallengeFor(ip, id, answer string, issuedAt, expiresAt time.Time) (string, error) {
	claims := registerChallengeClaims{
		ID:          id,
		AnsHash:     g.hashAnswer(id, answer),
		IPHash:      g.hashClientIP(ip),
		IssuedAtMs:  issuedAt.UTC().UnixMilli(),
		ExpiresAtMs: expiresAt.UTC().UnixMilli(),
	}
	return g.signChallengeToken(claims)
}

// ConfigureTurnstileForTest updates Turnstile settings on an active SecurityGuard in tests.
func (g *SecurityGuard) ConfigureTurnstileForTest(siteKey, secretKey, endpoint string, hostnames []string) {
	g.mu.Lock()
	g.cfg.TurnstileSiteKey = siteKey
	g.cfg.TurnstileSecretKey = secretKey
	g.cfg.TurnstileEndpoint = endpoint
	g.cfg.TurnstileHostnames = append([]string(nil), hostnames...)
	g.mu.Unlock()
}
