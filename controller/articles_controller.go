package controller

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"kumparan-technical-test/repository"
	"kumparan-technical-test/utils"
)

type ArticlesController struct {
	articleRepo *repository.ArticleRepository
}

func NewArticlesController(
	articleRepo *repository.ArticleRepository,
) *ArticlesController {
	return &ArticlesController{
		articleRepo: articleRepo,
	}
}

func (c *ArticlesController) GetArticles(w http.ResponseWriter, r *http.Request) {
	limit, err := utils.ParseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	articles := c.articleRepo.SelectArticlesPaginated(ctx, limit, "",)

	utils.WriteJSON(w, http.StatusOK, map[string]any{"data": articles})
}

func (c *ArticlesController) GetArticleByAuthor(w http.ResponseWriter, r *http.Request) {
	// Logic
	fmt.Println("Get Article by Author")
}

func (c *ArticlesController) CreateArticle(w http.ResponseWriter, r *http.Request) {
	// Logic
	fmt.Println("Create Article")
}
