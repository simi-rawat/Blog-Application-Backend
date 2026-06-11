package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"blog-go-backend/database"
	"blog-go-backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("[1/4] Loading environment variables...")
	if err := godotenv.Load(); err != nil {
		fmt.Println("      .env file not found, using system environment variables")
	} else {
		fmt.Println("      .env loaded successfully")
	}

	fmt.Println("[2/4] Connecting to MongoDB...")
	database.Connect()

	fmt.Println("[3/4] Setting up routes...")
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		MaxAge:           12 * time.Hour,
	}))
	routes.Setup(r)
	fmt.Println("      Routes registered successfully")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	fmt.Println("[4/4] Starting server...")
	fmt.Printf("      Server is running on http://localhost:%s\n", port)
	fmt.Println("      Press Ctrl+C to stop")
	fmt.Println("----------------------------------------")
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
