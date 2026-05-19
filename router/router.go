package router

import (
	"github.com/gin-gonic/gin"
	"github.com/telmoDev/urlshortener/handlers"
)

func Setup() *gin.Engine {
	r := gin.Default()

	r.POST("/shorten", handlers.Shorten)
	r.GET("/:code", handlers.Redirect)
	r.GET("/stats/:code", handlers.Stats)
	r.DELETE("/delete/:code", handlers.Delete)

	return r
}
