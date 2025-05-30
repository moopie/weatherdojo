package main

import (
	"fmt"
	"log"

	"weatherdojo/src/batch"
	"weatherdojo/src/context"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Couldn't load the .env file, trying to load it from the current directory")
	}
	// Fallback to basic godotenv because the first time seems to not work but
	// if I don't have it the program crashes
	// I should investgate this later
	err = godotenv.Load()
	if err == nil {
		log.Fatal("Couldn't find the .env file, did you create it?\n")
	}

	context := context.Instance()

	if !context.Healthcheck() {
		log.Fatal("Service context healthcheck failed. Please check your environment variables.")
	}

	fmt.Println("Service URL: ", context.GetPostgresConnectionString())

	// TODO: Use async here
	batches := batch.GetBatches()

	data := batch.GetBatchData(batches)

	fmt.Println("Batches: ", data)

	return
}
