package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"deployment-api/internal/api"
)

func main() {
	router := gin.Default()

	api.RegisterRoutes(router)

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
