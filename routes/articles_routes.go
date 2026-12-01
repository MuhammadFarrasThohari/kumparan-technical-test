package routes

import (
    "net/http"

    "kumparan-technical-test/controller"
)

func RegisterArticlesRoutes(
    articlesController *controller.ArticlesController,
) http.Handler {
    mux := http.NewServeMux()

    mux.HandleFunc("GET /", articlesController.GetArticles)
    mux.HandleFunc("POST /", articlesController.CreateArticle)

    return mux
}