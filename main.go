package main

import (
	"log"
	"os"
	"real-estate/config"
	"real-estate/routes"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// Connect to database (migrations are handled by wait-for-postgres.sh in Docker)
	config.ConnectDatabase()

	// Setup routes
	router := routes.SetupRoutes()

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(router.Run(":" + port))
}
