package controller

import (
	"DynamicAdmin/app/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetIndex(c *gin.Context) {
	posts, err := models.GetAllPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "front/pages/index.html", gin.H{
		"title": "Главная страница — Новости",
		"posts": posts,
	})
}
