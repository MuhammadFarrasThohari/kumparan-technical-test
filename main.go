package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /articles", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Hello From GET /articles")
	})
	mux.HandleFunc("POST /articles", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Hello From POST /articles")
	})
	http.ListenAndServe(":3000", mux)
}
