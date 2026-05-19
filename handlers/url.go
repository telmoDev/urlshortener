package handlers

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/telmoDev/urlshortener/services"
)

type ShortenInput struct {
	URL string `json:"url" binding:"required,url"`
}

func Shorten(c *gin.Context) {
	var input ShortenInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url invalida"})
		return
	}

	url, err := services.Shorten(input.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":      url.Code,
		"short_url": os.Getenv("BASE_URL") + "/" + url.Code,
		"original":  url.OriginalURL,
	})
}

func Redirect(c *gin.Context) {
	code := c.Param("code")

	originalURL, err := services.Resolve(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url no encontrada"})
	}

	// 301 = permanente (navegador cachea), 302 = temporal (mejor para stats)
	c.Redirect(http.StatusFound, originalURL)
}

func Stats(c *gin.Context) {
	code := c.Param("code")

	url, err := services.Stats(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url no encontrada"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":       url.Code,
		"original":   url.OriginalURL,
		"clicks":     url.Clicks,
		"created_at": url.CreatedAt,
	})
}

func Delete(c *gin.Context) {
	code := c.Param("code")

	if err := services.Delete(code); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url no encontrada"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "eliminada"})
}
