package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/helpers"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	formsBasePath = "/admin/forms"
	formIndexPage = "admin/pages/forms/index"
	formShowPage  = "admin/pages/forms/show"
)

// formLabels are the captions of the form fields on the detail page.
var formLabels = map[string]string{
	"job": "Mutaxxasisligi", "name": "Ismi", "family_name": "Familiyasi", "email": "Email",
	"phone": "Telefon raqami", "description": "Batafsil", "address": "Yashash joyi",
	"birthdate": "Tug'ilgan kuni", "extra_info": "Qo'shimcha ma'lumot", "city": "Shahar",
	"gender": "Jinsi", "country": "Davlat", "position": "Lavozimi", "education": "Ma'lumoti",
	"workplace": "Ish joyi", "specialization": "Mutaxxasisligi",
	"image": "Image", "diploma_file": "Diploma", "passport_file": "Passport",
}

type formField struct {
	Label string
	Value string
}

// ---------- Admin ----------

// IndexForms lists the forms of one type: /admin/forms/index/form
func IndexForms(c *gin.Context) {
	list, err := models.GetForms(c.Param("type"))
	if err != nil {
		log.Printf("IndexForms error: %v", err)
		c.String(http.StatusInternalServerError, "Something went wrong")
		return
	}
	controller.RenderPageWithStatus(c, http.StatusOK, formIndexPage, gin.H{
		"title":      "Forms",
		"Heading":    "Forms",
		"globaltype": "forms",
		"forms":      list,
	})
}

func ShowForm(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	form, err := models.GetFormByID(id)
	if err != nil {
		// Laravel sends you back to the list when the form is gone
		c.Redirect(http.StatusFound, formsBasePath+"/index/form")
		return
	}
	if err := models.MarkFormRead(id, 0); err != nil {
		log.Printf("MarkFormRead error: %v", err)
	}

	keys := make([]string, 0, len(form.Data))
	for k := range form.Data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fields := []formField{}
	for _, k := range keys {
		label, ok := formLabels[k]
		if !ok {
			label = strings.ToUpper(k[:1]) + strings.ReplaceAll(k[1:], "_", " ")
		}
		label = helpers.T(c.GetString("admin_locale"), label)
		value := ""
		if v := form.Data[k]; v != nil {
			value = fmt.Sprint(v) // text as it is; numbers and lists in a readable form
		}
		fields = append(fields, formField{Label: label, Value: value})
	}

	controller.RenderPageWithStatus(c, http.StatusOK, formShowPage, gin.H{
		"title":      "Forms",
		"Heading":    "Forms",
		"globaltype": "forms",
		"form":       form,
		"fields":     fields,
	})
}

func DeleteForm(c *gin.Context) {
	id, ok := parseRowID(c)
	if !ok {
		return
	}
	files, err := models.DeleteForm(id)
	if err != nil {
		// a form that is already gone is not an error here (same as Laravel)
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("DeleteForm error: %v", err)
			c.String(http.StatusInternalServerError, "Something went wrong")
			return
		}
	}
	removeStoredFiles(files)
	c.Redirect(http.StatusFound, formsBasePath+"/index/form")
}

// ---------- Public form (the site posts to /form) ----------

// CreateForm saves a contact form. It accepts data[name] or name and answers with JSON.
func CreateForm(c *gin.Context) {
	get := func(key string) string {
		if v, ok := c.GetPostForm("data[" + key + "]"); ok {
			return strings.TrimSpace(v)
		}
		return strings.TrimSpace(c.PostForm(key))
	}
	name, email, phone, description := get("name"), get("email"), get("phone"), get("description")

	errs := gin.H{}
	if name == "" || len([]rune(name)) > 250 {
		errs["name"] = "required, up to 250 characters"
	}
	if _, err := mail.ParseAddress(email); err != nil || len(email) > 500 {
		errs["email"] = "a valid e-mail is required"
	}
	if len([]rune(phone)) > 50 {
		errs["phone"] = "up to 50 characters"
	}
	if description == "" || len([]rune(description)) > 10000 {
		errs["description"] = "required, up to 10000 characters"
	}
	if len(errs) > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "errors": errs})
		return
	}

	data := map[string]any{"name": name, "email": email, "description": description}
	if phone != "" {
		data["phone"] = phone
	}
	if _, err := models.CreateForm("form", data); err != nil {
		log.Printf("CreateForm error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Ваша заявка не принята."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Ваша заявка принята."})
}
