package main

import (
	"fmt"
	"os"
	// "github.com/gin-gonic/gin"
)

func main() {
	// router := gin.Default()

	// fmt.Println(router)
	port := os.Getenv("PORT")

	fmt.Println(port)
}
