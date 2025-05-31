package main

import (
	"fmt"
	"log"

	"weatherdojo/src/context"
	"weatherdojo/src/worker"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	godotenv.Load("../.env")
	// Fallback to basic godotenv because the first time seems to not work but
	// if I don't have it the program crashes
	// I should investgate this later
	godotenv.Load()
	context := context.Instance()

	if !context.Healthcheck() {
		log.Fatal("Service context healthcheck failed. Please check your environment variables.")
	}

	fmt.Println("Service URL: ", context.GetPostgresConnectionString())

	w := worker.CreateWorker()

	w.Start()

	return
}
