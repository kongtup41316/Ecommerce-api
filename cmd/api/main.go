package main

import (
	"fmt"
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

	fmt.Println(router)
	port := os.Getenv("PORT")

	fmt.Println(port)
}
