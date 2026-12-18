package helpers

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"time"
)

// Like in Laravel: four sign-in attempts an hour for each IP address, browser and username. Every attempt
// counts (also a wrong captcha), and a good sign-in does not reset the counters.
const (
	LoginMaxAttempts = 4
	LoginWindow      = time.Hour
)

var (
	loginHits = map[string][]time.Time{}
	loginMu   sync.Mutex
)

func loginKey(kind, value string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(value))))
	return kind + ":" + hex.EncodeToString(sum[:])
}

// LoginAttempt records an attempt. It returns false (and how long to wait) when one of the budgets is used up;
// then nothing is recorded.
func LoginAttempt(ip, device, username string) (bool, time.Duration) {
	keys := []string{loginKey("ip", ip)}
	if device != "" {
		keys = append(keys, loginKey("device", device))
	}
	if strings.TrimSpace(username) != "" {
		keys = append(keys, loginKey("account", username))
	}

	loginMu.Lock()
	defer loginMu.Unlock()
	now := time.Now()
	for k, hits := range loginHits { // forget old attempts
		kept := hits[:0]
		for _, t := range hits {
			if now.Sub(t) < LoginWindow {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(loginHits, k)
		} else {
			loginHits[k] = kept
		}
	}
	for _, k := range keys {
		if hits := loginHits[k]; len(hits) >= LoginMaxAttempts {
			return false, LoginWindow - now.Sub(hits[0])
		}
	}
	for _, k := range keys {
		loginHits[k] = append(loginHits[k], now)
	}
	return true, 0
}
