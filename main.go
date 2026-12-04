package main

import (
	"log"
	"os"

	"FUS/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("failed to load .env: %v", err)
	}

	if err := utils.SetupDB(); err != nil {
		log.Fatalf("database setup failed: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	app := gin.Default()

	log.Printf("starting server on :%s", port)
	if err := app.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
