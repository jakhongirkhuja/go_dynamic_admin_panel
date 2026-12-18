package helpers

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"time"
)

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
	for k, hits := range loginHits {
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
