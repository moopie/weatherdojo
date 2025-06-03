package main

import (
	"log"

	"weatherdojo/src/context"
	"weatherdojo/src/db"
	"weatherdojo/src/api"
	"weatherdojo/src/worker"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	godotenv.Load("../.env")
	// Fallback to basic godotenv because the first time seems to not work but
	// if I don't have it the program crashes
	// I should investigate this later
	godotenv.Load()
	context := context.Instance()

	if !context.Healthcheck() {
		panic("Service context healthcheck failed. Please check your environment variables.")
	}

	db.InitDb()

	log.Println("Database URL: ", context.GetPostgresConnectionString())

	w := worker.CreateWorker()

	go w.Start()
	api.Listen("8080")

	return
}
