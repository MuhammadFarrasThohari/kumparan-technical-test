package routes

import (
    "net/http"

    "kumparan-technical-test/controller"
)

func RegisterArticlesRoutes() *http.ServeMux {
    articlesController := &controller.ArticlesController{}

    r := http.NewServeMux()

    r.HandleFunc("GET /", articlesController.GetArticles)
    r.HandleFunc("POST /", articlesController.CreateArticle)

    return r
}