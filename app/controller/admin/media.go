package admin

import (
	"DynamicAdmin/app/models"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Image upload shared by menus and page sections.
// The media modal (admin/components/modal) talks to these handlers; each owner type
// (menu, section) only supplies an imageStore with its own table functions.

const (
	mediaMaxUpload = 50 << 20 // 50 MB per file
	mediaMaxCount  = 20
)

// allowed upload extensions -> mime types (also sent to the media modal)
var mediaTypes = map[string][]string{
	"jpg":  {"image/jpeg"},
	"jpeg": {"image/jpeg"},
	"png":  {"image/png"},
	"gif":  {"image/gif"},
	"webp": {"image/webp"},
	"svg":  {"image/svg+xml"},
	"mp4":  {"video/mp4"},
	"webm": {"video/webm"},
	"pdf":  {"application/pdf"},
}

// mediaFile is one stored image, whatever table it lives in.
type mediaFile struct {
	ID   int64
	Path string // inside ./storage, e.g. menu_images/abc.jpg
	Main bool
}

// imageStore describes where the images of one owner type are kept.
type imageStore struct {
	Dir      string // folder inside ./storage
	IDParam  string // URL param holding the owner id
	Add      func(ownerID int64, path, mime string, size int64, main bool) (int64, error)
	SetMain  func(ownerID, imageID int64) error
	Reorder  func(ownerID int64, items []models.MenuSortItem) error
	Delete   func(ownerID int64, ids []int64) ([]int64, []string, error)
	ModalKey string // value of the modal's "slug" setting
}

var MenuImageStore = imageStore{
	Dir: "menu_images", IDParam: "id", ModalKey: "menu",
	Add: models.AddMenuImage, SetMain: models.SetMainMenuImage,
	Reorder: models.ReorderMenuImages, Delete: models.DeleteMenuImages,
}

var SectionImageStore = imageStore{
	Dir: "page_section_images", IDParam: "section_id", ModalKey: "section",
	Add: models.AddPageSectionImage, SetMain: models.SetMainPageSectionImage,
	Reorder: models.ReorderPageSectionImages, Delete: models.DeletePageSectionImages,
}

func (s imageStore) ownerID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(s.IDParam), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid ID")
		return 0, false
	}
	return id, true
}

// ---------- Handlers (called by the media modal in edit mode) ----------

func (s imageStore) UploadHandler(c *gin.Context) {
	id, ok := s.ownerID(c)
	if !ok {
		return
	}

	file, err := c.FormFile("files[]")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "No file uploaded"})
		return
	}

	path, mime, size, err := s.store(c, file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	imageID, err := s.Add(id, path, mime, size, false)
	if err != nil {
		log.Printf("upload image error: %v", err)
		removeStoredFiles([]string{path})
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to save image"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": []int64{imageID}})
}

func (s imageStore) OrderHandler(c *gin.Context) {
	id, ok := s.ownerID(c)
	if !ok {
		return
	}

	var req menuSortRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid order payload"})
		return
	}
	if err := s.Reorder(id, req.Order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to save order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (s imageStore) MainHandler(c *gin.Context) {
	id, ok := s.ownerID(c)
	if !ok {
		return
	}

	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid image ID"})
		return
	}
	if err := s.SetMain(id, req.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to set main image"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (s imageStore) DeleteHandler(c *gin.Context) {
	id, ok := s.ownerID(c)
	if !ok {
		return
	}

	var req struct {
		Img []int64 `json:"img"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Img) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Nothing selected"})
		return
	}

	deleted, files, err := s.Delete(id, req.Img)
	removeStoredFiles(files)
	if err != nil {
		log.Printf("delete images error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to delete images", "deleted": deleted})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "deleted": deleted})
}

// ---------- Create form: files arrive together with the form ----------

// SaveFormImages stores the files sent with the create form (images[]); main_image_input is the main file's name.
func (s imageStore) SaveFormImages(c *gin.Context, ownerID int64) {
	form, err := c.MultipartForm()
	if err != nil {
		return
	}
	mainName := c.PostForm("main_image_input")

	for _, file := range form.File["images[]"] {
		path, mime, size, err := s.store(c, file)
		if err != nil {
			log.Printf("save form image %s: %v", file.Filename, err)
			continue
		}
		if _, err := s.Add(ownerID, path, mime, size, file.Filename == mainName); err != nil {
			log.Printf("save form image error: %v", err)
			removeStoredFiles([]string{path})
		}
	}
}

// ---------- Modal data ----------

type mediaImageView struct {
	ID             int64
	Name           string
	Extension      string
	ExtensionUpper string
	Kind           string // image | video | file
	URL            string
	IsMain         bool
}

// MediaData returns the values admin/components/modal reads (MediaConfig, MediaImages, ...).
// base is the owner's URL prefix, e.g. /admin/menus/5 (edit) — the 4 image routes live under <base>/images/.
// With ownerID == 0 (create form) the files are sent together with the form (images[]).
func (s imageStore) MediaData(base string, ownerID int64, files []mediaFile) gin.H {
	edit := ownerID > 0

	views := []mediaImageView{}
	mainID := int64(0)
	for _, f := range files {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(f.Path)), ".")
		kind := "file"
		if mimes := mediaTypes[ext]; len(mimes) > 0 {
			kind = strings.SplitN(mimes[0], "/", 2)[0]
		}
		if f.Main {
			mainID = f.ID
		}
		views = append(views, mediaImageView{
			ID: f.ID, Name: filepath.Base(f.Path), Extension: ext, ExtensionUpper: strings.ToUpper(ext),
			Kind: kind, URL: "/storage/" + f.Path, IsMain: f.Main,
		})
	}

	exts := []string{}
	accept := []string{}
	for ext := range mediaTypes {
		exts = append(exts, ext)
		accept = append(accept, "."+ext)
	}

	cfg := map[string]any{
		"edit":         edit,
		"slug":         s.ModalKey,
		"types":        mediaTypes,
		"maxBytes":     mediaMaxUpload,
		"requestBytes": mediaMaxUpload,
		"maxCount":     mediaMaxCount,
	}
	if edit {
		cfg["uploadUrl"] = base + "/images/upload"
		cfg["orderUrl"] = base + "/images/order"
		cfg["mainUrl"] = base + "/images/main"
		cfg["deleteUrl"] = base + "/images/delete"
	}
	cfgJSON, _ := json.Marshal(cfg)

	return gin.H{
		"MediaEdit":         edit,
		"MediaID":           ownerID,
		"MediaImages":       views,
		"MediaConfig":       string(cfgJSON),
		"MediaAccept":       strings.Join(accept, ","),
		"MediaFormatsLabel": strings.Join(exts, ", "),
		"MediaMaxLabel":     fmt.Sprintf("%d MB", mediaMaxUpload>>20),
		"MediaMaxCount":     mediaMaxCount,
		"MainImageID":       mainID,
		"Category":          "",
	}
}

// ---------- Files ----------

// store checks the extension and size, saves the file to ./storage/<Dir> and returns its stored path.
func (s imageStore) store(c *gin.Context, file *multipart.FileHeader) (string, string, int64, error) {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(file.Filename)), ".")
	mimes, ok := mediaTypes[ext]
	if !ok {
		return "", "", 0, fmt.Errorf("%s: file type is not allowed", file.Filename)
	}
	if file.Size > mediaMaxUpload {
		return "", "", 0, fmt.Errorf("%s: file is too large", file.Filename)
	}

	if err := os.MkdirAll(filepath.Join("storage", s.Dir), 0o755); err != nil {
		return "", "", 0, err
	}

	path := s.Dir + "/" + randomName() + "." + ext
	if err := c.SaveUploadedFile(file, filepath.Join("storage", filepath.FromSlash(path))); err != nil {
		return "", "", 0, err
	}
	return path, mimes[0], file.Size, nil
}

func removeStoredFiles(paths []string) {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if err := os.Remove(filepath.Join("storage", filepath.FromSlash(p))); err != nil && !os.IsNotExist(err) {
			log.Printf("removeStoredFiles %s: %v", p, err)
		}
	}
}

func randomName() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

var ContentImageStore = imageStore{
	Dir: "contents", IDParam: "id", ModalKey: "content",
	Add: models.AddContentImage, SetMain: models.SetMainContentImage,
	Reorder: models.ReorderContentImages, Delete: models.DeleteContentImages,
}

var SettingImageStore = imageStore{
	Dir: "settings", IDParam: "id", ModalKey: "settings",
	Add: models.AddSettingImage, SetMain: models.SetMainSettingImage,
	Reorder: models.ReorderSettingImages, Delete: models.DeleteSettingImages,
}
