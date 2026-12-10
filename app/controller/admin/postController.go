package admin

import (
	"DynamicAdmin/app/controller"
	"DynamicAdmin/app/models"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const postsBasePath = "/admin/posts"

func IndexPosts(c *gin.Context) {
	posts, err := models.GetAllPosts()
	if err != nil {
		log.Printf("IndexPosts error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/posts/index", gin.H{
			"title":   "Ошибка",
			"Heading": "Latest News",
			"User":    "Admin",
			"Error":   "Failed to load posts",
		})
		return
	}

	controller.RenderPage(c, "admin/pages/posts/index", gin.H{
		"title":    "Latest News",
		"Heading":  "Latest News",
		"User":     "Admin",
		"Articles": posts,
	})
}

func ShowPost(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	post, err := models.GetPostByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			controller.RenderPageWithStatus(c, http.StatusNotFound, "admin/pages/posts/index", gin.H{
				"title":   "Not Found",
				"Heading": "Latest News",
				"Error":   "Post not found",
			})
			return
		}
		log.Printf("ShowPost error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/posts/index", gin.H{
			"title":   "Error",
			"Heading": "Latest News",
			"Error":   "Failed to load post",
		})
		return
	}

	controller.RenderPage(c, "admin/pages/posts/show", gin.H{
		"title": post.Title,
		"Post":  post,
	})
}

func ShowCreatePostForm(c *gin.Context) {
	controller.RenderPage(c, "admin/pages/posts/create", gin.H{
		"title":  "Create Post",
		"Action": postsBasePath,
		"Post":   models.Post{Date: time.Now().Format("2006-01-02")},
	})
}

func CreatePost(c *gin.Context) {
	dateVal := c.PostForm("date")
	if dateVal == "" {
		dateVal = time.Now().Format("2006-01-02")
	}

	post := models.Post{
		Title:   c.PostForm("title"),
		Date:    dateVal,
		Summary: c.PostForm("summary"),
		Content: c.PostForm("content"),
		Poster:  c.PostForm("poster"),
	}

	if post.Title == "" || post.Content == "" {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/posts/create", gin.H{
			"title":  "Create Post",
			"Action": postsBasePath,
			"Post":   post,
			"Error":  "Title and content are required",
		})
		return
	}

	if _, err := models.CreatePost(&post); err != nil {
		log.Printf("CreatePost error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/posts/create", gin.H{
			"title":  "Create Post",
			"Action": postsBasePath,
			"Post":   post,
			"Error":  "Failed to create post",
		})
		return
	}

	c.Redirect(http.StatusFound, postsBasePath)
}

func ShowEditPostForm(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	post, err := models.GetPostByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			controller.RenderPageWithStatus(c, http.StatusNotFound, "admin/pages/posts/index", gin.H{
				"title":   "Not Found",
				"Heading": "Latest News",
				"Error":   "Post not found",
			})
			return
		}
		log.Printf("ShowEditPostForm error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/posts/index", gin.H{
			"title":   "Error",
			"Heading": "Latest News",
			"Error":   "Failed to load post",
		})
		return
	}
	log.Printf("%+v", post)
	controller.RenderPage(c, "admin/pages/posts/edit", gin.H{
		"title":  "Edit Post",
		"Action": postsBasePath + "/" + strconv.Itoa(post.ID) + "/update",
		"Post":   post,
	})
}

func UpdatePost(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	post := models.Post{
		ID:      id,
		Title:   c.PostForm("title"),
		Date:    c.PostForm("date"),
		Summary: c.PostForm("summary"),
		Content: c.PostForm("content"),
		Poster:  c.PostForm("poster"),
	}

	if post.Title == "" || post.Content == "" {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/posts/edit", gin.H{
			"title":  "Edit Post",
			"Action": postsBasePath + "/" + strconv.Itoa(id) + "/update",
			"Post":   post,
			"Error":  "Title and content are required",
		})
		return
	}

	if err := models.UpdatePost(&post); err != nil {
		status := http.StatusInternalServerError
		msg := "Failed to update post"
		if errors.Is(err, sql.ErrNoRows) {
			status = http.StatusNotFound
			msg = "Post not found"
		} else {
			log.Printf("UpdatePost error: %v", err)
		}
		controller.RenderPageWithStatus(c, status, "admin/pages/posts/edit", gin.H{
			"title":  "Edit Post",
			"Action": postsBasePath + "/" + strconv.Itoa(id) + "/update",
			"Post":   post,
			"Error":  msg,
		})
		return
	}

	c.Redirect(http.StatusFound, postsBasePath)
}

func DeletePost(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	if err := models.DeletePost(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			controller.RenderPageWithStatus(c, http.StatusNotFound, "admin/pages/posts/index", gin.H{
				"title":   "Not Found",
				"Heading": "Latest News",
				"Error":   "Post not found",
			})
			return
		}
		log.Printf("DeletePost error: %v", err)
		controller.RenderPageWithStatus(c, http.StatusInternalServerError, "admin/pages/posts/index", gin.H{
			"title":   "Error",
			"Heading": "Latest News",
			"Error":   "Failed to delete post",
		})
		return
	}

	c.Redirect(http.StatusFound, postsBasePath)
}

func parseID(c *gin.Context, param string) (int, bool) {
	id, err := strconv.Atoi(c.Param(param))
	if err != nil || id <= 0 {
		controller.RenderPageWithStatus(c, http.StatusBadRequest, "admin/pages/posts/index", gin.H{
			"title":   "Invalid Request",
			"Heading": "Latest News",
			"Error":   "Invalid ID",
		})
		return 0, false
	}
	return id, true
}
