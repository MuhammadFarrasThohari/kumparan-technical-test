package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"kumparan-technical-test/config"
	"kumparan-technical-test/routes"
)

const (
	maxTitleRunes = 300
	maxBodyBytes  = 1 << 20 // 1 MB
	defaultLimit  = 20
	maxLimit      = 100
)

func main() {
	_ = godotenv.Load()

	pool, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	articlesRouter := routes.RegisterArticlesRoutes()

	mux := http.NewServeMux()
	mux.Handle("/articles/", http.StripPrefix("/articles", articlesRouter))

	log.Println("listening on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}
