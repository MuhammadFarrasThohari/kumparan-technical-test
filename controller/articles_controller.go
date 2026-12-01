package controller

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"kumparan-technical-test/model"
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
	q := r.URL.Query()

	limit, err := utils.ParseLimit(q.Get("limit"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	// page mulai dari 1, default 1
	page := 1
	if p := q.Get("page"); p != "" {
		page, err = strconv.Atoi(p)
		if err != nil || page < 1 {
			utils.WriteError(w, http.StatusBadRequest, "invalid page")
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	articles, err := c.articleRepo.SelectArticlesPaginated(ctx, repository.ArticleFilter{
		Query:  q.Get("query"),
		Author: q.Get("author"),
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to get articles")
		return
	}

	// biar JSON-nya [] bukan null kalau kosong
	if articles == nil {
		articles = []model.Article{}
	}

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