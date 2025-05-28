package main

import (
	"fmt"
	"log"
	"os"

	"weatherdojo/src/batch"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	err := godotenv.Load("../.env")
	// Fallback to basic godotenv because the first time seems to not work but
	// if I don't have it the program crashes
	// I should investgate this later
	godotenv.Load()

	if err == nil {
		log.Fatal("Couldn't find the .env file, did you create it?\n")
	}

	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")
	dbName := os.Getenv("POSTGRES_DB")

	dir, _ := os.Getwd()
	fmt.Printf("Current path %s\n", dir)
	fmt.Printf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable\n",
		host, user, password, dbName, port)

	// TODO: Use async here
	batches := batch.GetBatches()

	data := batch.GetBatchData(batches)

	fmt.Println("Batches: ", data)

	return
	/*
		r := gin.Default()

		r.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Welcome to Weather Dojo!",
				"status":  "success",
			})
		})

		r.GET("/weather/data", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "TODO",
				"status":  "success",
			})
		})

		r.GET("/weather/summarize", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "TODO",
				"status":  "success",
			})
		})

		r.GET("/batches/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "TODO",
				"status":  "success",
			})
		})

		r.Run(":8000")
	*/
}
