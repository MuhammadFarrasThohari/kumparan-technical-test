package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"kumparan-technical-test/app"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()

	application, err := app.New()
	if err != nil {
		return err
	}
	defer application.Close()

	log.Println("Server listening on :3000")

	return http.ListenAndServe(":3000", application.Handler)
}
