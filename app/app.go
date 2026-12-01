package app

import (
    "net/http"

    "github.com/jackc/pgx/v5/pgxpool"

    "kumparan-technical-test/config"
    "kumparan-technical-test/controller"
    "kumparan-technical-test/repository"
    "kumparan-technical-test/routes"
)

type App struct {
    DB      *pgxpool.Pool
    Handler http.Handler
}

func New() (*App, error) {
    // 1. Initialize database
    db, err := config.ConnectDB()
    if err != nil {
        return nil, err
    }

    // 2. Initialize repository
    articleRepo := repository.NewArticleRepository(db)

    // 3. Initialize controller
    articlesController := controller.NewArticlesController(articleRepo)

    // 4. Initialize routes
    articlesRouter := routes.RegisterArticlesRoutes(articlesController)

    // 5. Register main router
    mux := http.NewServeMux()
    mux.Handle(
        "/articles/",
        http.StripPrefix("/articles", articlesRouter),
    )

    return &App{
        DB:      db,
        Handler: mux,
    }, nil
}

func (a *App) Close() {
    a.DB.Close()
}