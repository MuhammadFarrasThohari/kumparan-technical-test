package main

import (
	"context"
	"fmt"
	"net/http"
	"github.com/jackc/pgx/v5"
)

func main() {
	conn, err := pgx.Connect(context.Background(), "postgres://postgres:1234@localhost:5432/article")
	if err != nil {
		fmt.Println("Error connecting to the database:", err)
		return
	}
	defer conn.Close(context.Background())

	mux := http.NewServeMux()
	mux.HandleFunc("GET /articles", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Hello From GET /articles")
	})
	mux.HandleFunc("POST /articles", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Hello From POST /articles")
	})
	http.ListenAndServe(":3000", mux)
}
