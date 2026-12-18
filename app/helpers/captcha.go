package helpers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html/template"
	mrand "math/rand"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CaptchaCookie keeps the signed proof of the shown captcha. The answer itself is never sent to the browser as text.
const CaptchaCookie = "admin_captcha"

const captchaTTL = 10 * time.Minute

var (
	captchaSecret = randomBytes(32)
	captchaUsed   = map[string]time.Time{}
	captchaMu     sync.Mutex
)

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func captchaSign(payload string) string {
	m := hmac.New(sha256.New, captchaSecret)
	m.Write([]byte(payload))
	return hex.EncodeToString(m.Sum(nil))
}

// NewCaptcha makes a code and returns the cookie value to remember it by and the SVG image to show.
func NewCaptcha() (token string, svg template.HTML) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 5)
	for i, b := range randomBytes(len(code)) {
		code[i] = alphabet[int(b)%len(alphabet)]
	}
	nonce := hex.EncodeToString(randomBytes(8))
	exp := strconv.FormatInt(time.Now().Add(captchaTTL).Unix(), 10)
	payload := exp + "." + nonce
	token = base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + captchaSign(payload+"."+string(code))
	return token, captchaSVG(string(code))
}

// CheckCaptcha verifies the answer against the cookie. A captcha works once, whatever the answer was.
func CheckCaptcha(token, answer string) bool {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	payload := string(raw)
	fields := strings.SplitN(payload, ".", 2)
	if len(fields) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}

	captchaMu.Lock()
	now := time.Now()
	for k, t := range captchaUsed {
		if now.After(t) {
			delete(captchaUsed, k)
		}
	}
	_, used := captchaUsed[fields[1]]
	captchaUsed[fields[1]] = now.Add(captchaTTL + time.Minute)
	captchaMu.Unlock()
	if used {
		return false
	}

	want := captchaSign(payload + "." + strings.ToUpper(strings.TrimSpace(answer)))
	return hmac.Equal([]byte(want), []byte(parts[1]))
}

func captchaSVG(code string) template.HTML {
	r := mrand.New(mrand.NewSource(time.Now().UnixNano()))
	colors := []string{"#1e293b", "#0f766e", "#1d4ed8", "#7c2d12", "#581c87"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="160" height="50" viewBox="0 0 160 50" role="img">`)
	b.WriteString(`<rect width="160" height="50" fill="#f1f5f9"/>`)
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1" opacity="0.5"/>`,
			r.Intn(160), r.Intn(50), r.Intn(160), r.Intn(50), colors[r.Intn(len(colors))])
	}
	for i, ch := range code {
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="%d" font-weight="bold" fill="%s" transform="rotate(%d %d 25)">%c</text>`,
			14+i*28, 33+r.Intn(8)-4, 28+r.Intn(6), colors[r.Intn(len(colors))], r.Intn(41)-20, 14+i*28, ch)
	}
	for i := 0; i < 25; i++ {
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="1" fill="%s"/>`, r.Intn(160), r.Intn(50), colors[r.Intn(len(colors))])
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}
