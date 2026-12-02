package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"kumparan-technical-test/model"
	"kumparan-technical-test/repository"
	"kumparan-technical-test/utils"
)

const (
	maxBodyBytes  = 1 << 20 // 1 MB
	maxTitleRunes = 300
)

type createArticleRequest struct {
	AuthorID string `json:"author_id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

type paginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

type getArticlesResponse struct {
	Data       []model.Article `json:"data"`
	Pagination paginationMeta  `json:"pagination"`
}

type articleRepository interface {
	SelectArticlesPaginated(context.Context, repository.ArticleFilter) ([]model.Article, error)
	CountArticles(context.Context, repository.ArticleFilter) (int, error)
	InsertArticle(context.Context, model.Article) (model.Article, error)
}

type ArticlesController struct {
	articleRepo articleRepository
}

func NewArticlesController(
	articleRepo articleRepository,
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

	filter := repository.ArticleFilter{
		Query:  q.Get("query"),
		Author: q.Get("author"),
		Limit:  limit,
		Offset: (page - 1) * limit,
	}

	articles, err := c.articleRepo.SelectArticlesPaginated(ctx, filter)
	if err != nil {
		log.Printf("get articles: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "failed to get articles")
		return
	}

	total, err := c.articleRepo.CountArticles(ctx, filter)
	if err != nil {
		log.Printf("count articles: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "failed to get articles")
		return
	}

	// biar JSON-nya [] bukan null kalau kosong
	if articles == nil {
		articles = []model.Article{}
	}

	utils.WriteJSON(w, http.StatusOK, getArticlesResponse{
		Data: articles,
		Pagination: paginationMeta{
			Page:       page,
			Limit:      limit,
			TotalItems: total,
			TotalPages: (total + limit - 1) / limit,
		},
	})
}

func (c *ArticlesController) CreateArticle(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var in createArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	in.AuthorID = strings.TrimSpace(in.AuthorID)
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)

	if in.AuthorID == "" || in.Title == "" || in.Body == "" {
		utils.WriteError(w, http.StatusUnprocessableEntity, "author_id, title, and body are required")
		return
	}
	if utf8.RuneCountInString(in.Title) > maxTitleRunes {
		utils.WriteError(w, http.StatusUnprocessableEntity, "title is too long")
		return
	}

	id, err := uuid.NewV7()
	if err != nil {
		log.Printf("generate id: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "failed to create article")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	created, err := c.articleRepo.InsertArticle(ctx, model.Article{
		ID:       id.String(),
		AuthorID: in.AuthorID,
		Title:    in.Title,
		Body:     in.Body,
	})
	if err != nil {
		if errors.Is(err, repository.ErrAuthorNotFound) {
			utils.WriteError(w, http.StatusUnprocessableEntity, "author_id not found")
			return
		}
		log.Printf("create article: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "failed to create article")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, created)
}