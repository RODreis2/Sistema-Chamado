package routes

import (
	"net/http"

	"backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.Engine, chamadoHandler *handlers.ChamadoHandler) {
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	api := router.Group("/api")
	api.GET("/responsibles", chamadoHandler.ListResponsibles)
	api.POST("/responsibles", chamadoHandler.CreateResponsible)
	api.GET("/tickets", chamadoHandler.ListChamados)
	api.GET("/tickets/stats", chamadoHandler.ChamadoStats)
	api.GET("/tickets/:id", chamadoHandler.GetChamado)
	api.POST("/tickets", chamadoHandler.CreateChamado)
	api.PUT("/tickets/:id", chamadoHandler.UpdateChamado)
	api.DELETE("/tickets/:id", chamadoHandler.DeleteChamado)
}
