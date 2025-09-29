package main

import (
	"crud/config"
	"crud/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// gin.SetMode(gin.ReleaseMode)
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	port := os.Getenv("PORT")
	//connect to db
	config.ConnectDB()
	//setup routes USING GIN
	r := gin.Default()
	routes.SetupRoutes(r)
	///start the server using gin
	r.Run(":" + port)
	log.Println("Server started on port " + port)
}
