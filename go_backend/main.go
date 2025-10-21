package main

import (
	"log"
	router "uits_swe/cmd"
	"uits_swe/configs"
	"uits_swe/internal/database"
)

func main() {
	// load .env
	port := configs.EnvConfig("PORT")

	// connect MongoDB
	database.ConnectDB()

	r := router.SetupRouter()

	log.Printf("Starting server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
