package main

import (
	"os"

	"log"

	"github.com/gin-gonic/gin"

	"github.com/joho/godotenv"
)

func main() {
	// godotenv only return success or err
	err := godotenv.Load()
	if err != nil {
		log.Println("no .env file found")
	}
	router := gin.Default()

	port := os.Getenv("PORT")
	log.Println(port)

	// define simple GET endpoint
	router.GET("/ping", func(c *gin.Context) {
		// send the json response to the client
		// .H mean Hash => a map (this is a shortcut)
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// start web server
	router.Run(":" + port)
}
