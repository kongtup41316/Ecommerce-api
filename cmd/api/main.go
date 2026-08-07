package main

import (
	"context"

	"fmt"

	"os"

	"log"

	"github.com/gin-gonic/gin"

	"github.com/joho/godotenv"

	"github.com/jackc/pgx/v5/pgxpool"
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

	// postgres syntax postgres://username:password@host:port/database
	// Sprintf => format value into string
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	fmt.Println(dbURL)

	// creates a new PostgreSQL connection pool.
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	fmt.Printf("this is the pool %v\n", pool)

	// start web server
	router.Run(":" + port)
}
