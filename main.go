package main

import (
	"api_rest_go/database"
	"api_rest_go/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	database.Connect()
	routes.SetupRoutes(router)
	router.Run(":8080")
}
