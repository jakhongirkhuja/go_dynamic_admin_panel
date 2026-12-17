package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	usersBasePath  = "/admin/users"
	userIndexPage  = "admin/pages/users/index"
	userCreatePage = "admin/pages/users/create"
	userEditPage   = "admin/pages/users/edit"
)

var (
	passwordUpper   = regexp.MustCompile(`[A-Z]`)
	passwordSpecial = regexp.MustCompile(`[\W_]`)
)

func IndexUsers(c *gin.Context) {
	renderUserIndex(c, http.StatusOK, "")
}

func ShowCreateUserForm(c *gin.Context) {
	renderUserForm(c, http.StatusOK, userCreatePage, models.User{Status: true}, "")
}

func CreateUser(c *gin.Context) {
	user, password := bindUser(c, 0)
	msg := validateUser(user, password, true)
	if msg != "" {
		renderUserForm(c, http.StatusBadRequest, userCreatePage, user, msg)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err == nil {
		err = models.CreateUser(&user, string(hash))
	}
	if err != nil {
		log.Printf("CreateUser error: %v", err)
		user.ID = 0
		renderUserForm(c, http.StatusInternalServerError, userCreatePage, user, "Failed to create user")
		return
	}
	c.Redirect(http.StatusFound, usersBasePath)
}

func ShowEditUserForm(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	user, err := models.GetUserByID(id)
	if err != nil {
		handleRowError(c, "ShowEditUserForm", err)
		return
	}
	renderUserForm(c, http.StatusOK, userEditPage, user, "")
}

func UpdateUser(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	user, password := bindUser(c, id)
	if msg := validateUser(user, password, false); msg != "" {
		renderUserForm(c, http.StatusBadRequest, userEditPage, user, msg)
		return
	}

	hash := []byte{}
	var err error
	if password != "" { // empty = keep the current password
		hash, err = bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	}
	if err == nil {
		err = models.UpdateUser(&user, string(hash))
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			handleRowError(c, "UpdateUser", err)
			return
		}
		log.Printf("UpdateUser error: %v", err)
		renderUserForm(c, http.StatusInternalServerError, userEditPage, user, "Failed to update user")
		return
	}
	c.Redirect(http.StatusFound, usersBasePath)
}

func DeleteUser(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	if err := models.DeleteUser(id); err != nil {
		handleRowError(c, "DeleteUser", err)
		return
	}
	c.Redirect(http.StatusFound, usersBasePath)
}

func UpdateUserStatus(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	status := parseMenuBool(c.PostForm("status"), false)
	if err := models.UpdateUserStatus(id, status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "status": status})
}

// ---------- Helpers ----------

func renderUserIndex(c *gin.Context, status int, errMsg string) {
	users, err := models.GetAllUsers()
	if err != nil {
		log.Printf("renderUserIndex error: %v", err)
		status, errMsg = http.StatusInternalServerError, "Failed to load users"
	}
	controller.RenderPageWithStatus(c, status, userIndexPage, gin.H{
		"title":      "Пользователи",
		"Heading":    "Пользователи",
		"globaltype": "users",
		"users":      users,
		"Error":      errMsg,
	})
}

func renderUserForm(c *gin.Context, status int, page string, user models.User, errMsg string) {
	action := usersBasePath
	if user.ID > 0 {
		action = usersBasePath + "/" + strconv.FormatInt(user.ID, 10) + "/update"
	}
	roles, err := models.GetAllRoles()
	if err != nil {
		log.Printf("renderUserForm roles error: %v", err)
	}
	controller.RenderPageWithStatus(c, status, page, gin.H{
		"title":      "Пользователи",
		"Heading":    "Пользователи",
		"globaltype": "users",
		"Action":     action,
		"User":       user,
		"Roles":      roles,
		"Error":      errMsg,
	})
}

func bindUser(c *gin.Context, id int64) (models.User, string) {
	roleID, _ := strconv.ParseInt(c.PostForm("role_id"), 10, 64)
	return models.User{
		ID:       id,
		Name:     strings.TrimSpace(c.PostForm("name")),
		Username: strings.TrimSpace(c.PostForm("username")),
		Status:   parseMenuBool(c.PostForm("status"), false),
		RoleID:   roleID,
	}, c.PostForm("password")
}

// validateUser returns an error message, or "" when the form is valid (same rules as the Laravel requests).
func validateUser(u models.User, password string, isNew bool) string {
	switch {
	case u.Name == "" || len(u.Name) > 255:
		return "Имя обязательно (до 255 символов)"
	case len(u.Username) < 2 || len(u.Username) > 100:
		return "Логин: от 2 до 100 символов"
	case (isNew || password != "") && (len(password) < 8 || len(password) > 72 ||
		!passwordUpper.MatchString(password) || !passwordSpecial.MatchString(password)):
		return "Пароль: 8–72 символа, хотя бы одна заглавная буква и один спецсимвол"
	}
	if _, err := models.GetRoleByID(u.RoleID); err != nil {
		return "Выберите роль"
	}
	exists, err := models.UsernameExists(u.Username, u.ID)
	if err != nil {
		log.Printf("validateUser error: %v", err)
		return "Failed to check the username"
	}
	if exists {
		return "Такой логин уже занят"
	}
	return ""
}

// parseRowID and handleRowError are shared by users and roles.
func parseRowID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid ID")
		return 0, false
	}
	return id, true
}

func handleRowError(c *gin.Context, where string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		c.String(http.StatusNotFound, "Not found")
		return
	}
	log.Printf("%s error: %v", where, err)
	c.String(http.StatusInternalServerError, "Something went wrong")
}
