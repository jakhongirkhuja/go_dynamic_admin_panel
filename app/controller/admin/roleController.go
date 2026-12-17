package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	rolesBasePath  = "/admin/roles"
	roleIndexPage  = "admin/pages/roles/index"
	roleCreatePage = "admin/pages/roles/create"
	roleEditPage   = "admin/pages/roles/edit"
)

// roleMenuRow is one line of the permission table on the role form.
type roleMenuRow struct {
	ID       int64
	ParentID int64
	Depth    int
	Title    string
	Perm     models.Permission
}

func IndexRoles(c *gin.Context) {
	renderRoleIndex(c, http.StatusOK, "")
}

func ShowCreateRoleForm(c *gin.Context) {
	renderRoleForm(c, http.StatusOK, roleCreatePage, models.Role{}, nil, "")
}

func CreateRole(c *gin.Context) {
	saveRole(c, 0, roleCreatePage)
}

func ShowEditRoleForm(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	role, err := models.GetRoleByID(id)
	if err != nil {
		handleRowError(c, "ShowEditRoleForm", err)
		return
	}
	perms, err := models.GetRolePermissions(id)
	if err != nil {
		handleRowError(c, "ShowEditRoleForm", err)
		return
	}
	renderRoleForm(c, http.StatusOK, roleEditPage, role, perms, "")
}

func UpdateRole(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	saveRole(c, id, roleEditPage)
}

func DeleteRole(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	if err := models.DeleteRole(id); err != nil {
		if errors.Is(err, models.ErrRoleHasUsers) {
			renderRoleIndex(c, http.StatusConflict, "Нельзя удалить роль: она назначена пользователям")
			return
		}
		handleRowError(c, "DeleteRole", err)
		return
	}
	c.Redirect(http.StatusFound, rolesBasePath)
}

func UpdateRoleStatus(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	status := parseMenuBool(c.PostForm("status"), false)
	if err := models.UpdateRoleStatus(id, status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "status": status})
}

// ---------- Helpers ----------

func saveRole(c *gin.Context, id int64, page string) {
	role := models.Role{ID: id, Name: strings.TrimSpace(c.PostForm("name"))}
	perms := parsePermissions(c)

	if role.Name == "" || len(role.Name) > 255 {
		renderRoleForm(c, http.StatusBadRequest, page, role, perms, "Название обязательно (до 255 символов)")
		return
	}
	exists, err := models.RoleNameExists(role.Name, id)
	if err == nil && exists {
		renderRoleForm(c, http.StatusBadRequest, page, role, perms, "Роль с таким названием уже есть")
		return
	}

	if err == nil {
		err = models.SaveRole(&role, perms)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			handleRowError(c, "saveRole", err)
			return
		}
		log.Printf("saveRole error: %v", err)
		renderRoleForm(c, http.StatusBadRequest, page, role, perms, "Не удалось сохранить роль (проверьте выбранные меню)")
		return
	}
	c.Redirect(http.StatusFound, rolesBasePath)
}

// parsePermissions reads the four checkbox lists of the form: read[], create[], update[], delete[] (menu ids).
func parsePermissions(c *gin.Context) map[int64]models.Permission {
	perms := map[int64]models.Permission{}
	set := func(field string, apply func(p *models.Permission)) {
		for _, raw := range c.PostFormArray(field + "[]") {
			if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
				p := perms[id]
				apply(&p)
				perms[id] = p
			}
		}
	}
	set("read", func(p *models.Permission) { p.Read = true })
	set("create", func(p *models.Permission) { p.Create = true })
	set("update", func(p *models.Permission) { p.Update = true })
	set("delete", func(p *models.Permission) { p.Delete = true })
	return perms
}

// roleMenuRows flattens the menu tree into table rows, children right under their parent.
func roleMenuRows(menus []models.Menu, perms map[int64]models.Permission, parentID int64, depth int) []roleMenuRow {
	rows := []roleMenuRow{}
	for _, m := range menus {
		rows = append(rows, roleMenuRow{ID: m.ID, ParentID: parentID, Depth: depth, Title: menuTitle(m), Perm: perms[m.ID]})
		rows = append(rows, roleMenuRows(m.Children, perms, m.ID, min(depth+1, 5))...)
	}
	return rows
}

func renderRoleIndex(c *gin.Context, status int, errMsg string) {
	roles, err := models.GetAllRoles()
	if err != nil {
		log.Printf("renderRoleIndex error: %v", err)
		status, errMsg = http.StatusInternalServerError, "Failed to load roles"
	}
	controller.RenderPageWithStatus(c, status, roleIndexPage, gin.H{
		"title":      "Роли",
		"Heading":    "Роли",
		"globaltype": "roles",
		"roles":      roles,
		"Error":      errMsg,
	})
}

func renderRoleForm(c *gin.Context, status int, page string, role models.Role, perms map[int64]models.Permission, errMsg string) {
	action := rolesBasePath
	if role.ID > 0 {
		action = rolesBasePath + "/" + strconv.FormatInt(role.ID, 10) + "/update"
	}
	menus, err := models.GetAllMenus()
	if err != nil {
		log.Printf("renderRoleForm menus error: %v", err)
	}
	controller.RenderPageWithStatus(c, status, page, gin.H{
		"title":      "Роли",
		"Heading":    "Роли",
		"globaltype": "roles",
		"Action":     action,
		"Role":       role,
		"Menus":      roleMenuRows(models.BuildMenuTree(menus), perms, 0, 0),
		"Error":      errMsg,
	})
}
