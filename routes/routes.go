package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas las rutas de la API
func SetupRoutes(router *gin.Engine) {
	// Ruta raíz
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, this is my REST API in Go 😎"})
	})

	// Rutas de usuarios
	router.GET("/users", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Get all users"})
	})

	router.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{"message": "Get user by ID", "id": id})
	})

	router.POST("/users", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"message": "Create user"})
	})

	router.PUT("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{"message": "Update user", "id": id})
	})

	router.DELETE("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(http.StatusOK, gin.H{"message": "Delete user", "id": id})
	})
}
