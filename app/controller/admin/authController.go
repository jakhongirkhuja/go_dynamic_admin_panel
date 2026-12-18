package admin

import (
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/middleware"
	"DynamicAdmin/app/models"
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	loginPath     = "/admin/login"
	loginTemplate = "admin/auth/login"
	deviceCookie  = "login_device"
)

// dummyHash is compared when the username does not exist, so the answer takes as long as for a real account.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)

// renderLogin shows the login page with a fresh captcha. The login page is a page of its own, outside the app layout.
func renderLogin(c *gin.Context, status int, errors ...string) {
	token, svg := helpers.NewCaptcha()
	setCaptchaCookie(c, token)

	locale := helpers.NormalizeAdminLocale(c.GetString("admin_locale"))
	tmpl, err := template.New("").Funcs(helpers.FuncMap()).Funcs(template.FuncMap{
		"t": func(key string) string { return helpers.T(locale, key) },
	}).ParseFiles("view/admin/auth/login.html")
	if err != nil {
		log.Printf("login template error: %v", err)
		c.String(http.StatusInternalServerError, "login page is not available")
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-store")
	c.Status(status)
	if err := tmpl.ExecuteTemplate(c.Writer, loginTemplate, gin.H{
		"lang": locale, "errors": errors, "captcha": svg, "year": time.Now().Year(),
	}); err != nil {
		log.Printf("login template execute error: %v", err)
	}
}

func setCaptchaCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: helpers.CaptchaCookie, Value: token, Path: "/admin/login", HttpOnly: true,
		Secure: c.Request.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
}

// loginDevice is a random id of the browser (the "device" budget of the attempt limit).
func loginDevice(c *gin.Context) string {
	device, err := c.Cookie(deviceCookie)
	if err != nil || len(device) != 32 {
		raw := make([]byte, 16)
		_, _ = rand.Read(raw)
		device = hex.EncodeToString(raw)
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: deviceCookie, Value: device, Path: "/admin/login", MaxAge: 365 * 24 * 3600, HttpOnly: true,
		Secure: c.Request.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
	return device
}

func hasSession(c *gin.Context) bool {
	token, err := c.Cookie(middleware.AdminSessionCookie)
	if err != nil || token == "" {
		return false
	}
	u, err := models.GetSessionUser(token)
	return err == nil && u.Status && u.RoleActive
}

func ShowLogin(c *gin.Context) {
	if hasSession(c) {
		c.Redirect(http.StatusSeeOther, "/admin")
		return
	}
	loginDevice(c)
	renderLogin(c, http.StatusOK)
}

// LoginCaptcha gives a new captcha image (the "reload" button of the login page).
func LoginCaptcha(c *gin.Context) {
	token, svg := helpers.NewCaptcha()
	setCaptchaCookie(c, token)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"captcha": string(svg)})
}

func Login(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")
	device := loginDevice(c)

	if ok, wait := helpers.LoginAttempt(c.ClientIP(), device, username); !ok {
		c.Header("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		renderLogin(c, http.StatusTooManyRequests, "Too many login attempts. Try again after the hourly limit expires.")
		return
	}

	captchaToken, _ := c.Cookie(helpers.CaptchaCookie)
	captchaOK := helpers.CheckCaptcha(captchaToken, c.PostForm("captcha")) // always checked: it is used up either way
	if username == "" || password == "" {
		renderLogin(c, http.StatusUnprocessableEntity, "Enter the username and the password.")
		return
	}
	if !captchaOK {
		renderLogin(c, http.StatusUnprocessableEntity, "The captcha is incorrect.")
		return
	}

	u, hash, err := models.LoginUser(username)
	if err != nil {
		hash = string(dummyHash) // unknown username: still spend the time of a password check
	}
	passwordOK := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
	if err != nil || !passwordOK {
		renderLogin(c, http.StatusUnprocessableEntity, "These credentials do not match our records.")
		return
	}
	if !u.Status {
		renderLogin(c, http.StatusForbidden, "Your account is inactive.")
		return
	}
	if !u.RoleActive {
		renderLogin(c, http.StatusForbidden, "Your role is inactive.")
		return
	}

	token, err := models.CreateAdminSession(u.ID, c.ClientIP())
	if err != nil {
		log.Printf("Login CreateAdminSession error: %v", err)
		renderLogin(c, http.StatusInternalServerError, "Something went wrong. Please try again.")
		return
	}
	// a login the browser had before is replaced
	if old, err := c.Cookie(middleware.AdminSessionCookie); err == nil && old != "" {
		models.DeleteAdminSession(old)
	}
	middleware.SetAdminSessionCookie(c, token)
	c.Redirect(http.StatusSeeOther, "/admin")
}

func Logout(c *gin.Context) {
	if token, err := c.Cookie(middleware.AdminSessionCookie); err == nil && token != "" {
		models.DeleteAdminSession(token)
	}
	middleware.ClearAdminSessionCookie(c)
	c.Redirect(http.StatusSeeOther, loginPath)
}
