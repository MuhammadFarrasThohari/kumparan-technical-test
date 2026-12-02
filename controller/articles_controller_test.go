package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kumparan-technical-test/model"
	"kumparan-technical-test/repository"
)

type stubArticleRepository struct {
	articles    []model.Article
	created     model.Article
	total       int
	selectErr   error
	countErr    error
	insertErr   error
	gotFilter   repository.ArticleFilter
	gotInsert   model.Article
	selectCalls int
	countCalls  int
	insertCalls int
}

func (s *stubArticleRepository) CountArticles(_ context.Context, filter repository.ArticleFilter) (int, error) {
	s.countCalls++
	s.gotFilter = filter
	return s.total, s.countErr
}

func (s *stubArticleRepository) SelectArticlesPaginated(_ context.Context, filter repository.ArticleFilter) ([]model.Article, error) {
	s.selectCalls++
	s.gotFilter = filter
	return s.articles, s.selectErr
}

func (s *stubArticleRepository) InsertArticle(_ context.Context, article model.Article) (model.Article, error) {
	s.insertCalls++
	s.gotInsert = article
	if s.created.ID == "" && s.insertErr == nil {
		article.CreatedAt = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
		article.UpdatedAt = article.CreatedAt
		return article, nil
	}
	return s.created, s.insertErr
}

func TestGetArticles(t *testing.T) {
	createdAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	want := model.Article{ID: "article-1", AuthorID: "author-1", Title: "Title", Body: "Body", CreatedAt: createdAt, UpdatedAt: createdAt}
	repo := &stubArticleRepository{articles: []model.Article{want}, total: 11}
	handler := NewArticlesController(repo)
	request := httptest.NewRequest(http.MethodGet, "/?query=golang&author=Ayas&limit=5&page=3", nil)
	response := httptest.NewRecorder()

	handler.GetArticles(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	if repo.gotFilter != (repository.ArticleFilter{Query: "golang", Author: "Ayas", Limit: 5, Offset: 10}) {
		t.Fatalf("filter = %+v, want query/author/limit/offset as requested", repo.gotFilter)
	}
	var body struct {
		Data       []model.Article `json:"data"`
		Pagination paginationMeta  `json:"pagination"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].ID != want.ID {
		t.Fatalf("data = %+v, want article %q", body.Data, want.ID)
	}
	if body.Pagination != (paginationMeta{Page: 3, Limit: 5, TotalItems: 11, TotalPages: 3}) {
		t.Fatalf("pagination = %+v, want page 3, limit 5, 11 items, 3 pages", body.Pagination)
	}
	if repo.countCalls != 1 {
		t.Fatalf("CountArticles called %d times, want 1", repo.countCalls)
	}
}

func TestGetArticlesValidationAndRepositoryError(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		err      error
		countErr error
		want     int
	}{
		{name: "invalid limit", path: "/?limit=0", want: http.StatusBadRequest},
		{name: "invalid page", path: "/?page=0", want: http.StatusBadRequest},
		{name: "article query error", path: "/", err: errors.New("database unavailable"), want: http.StatusInternalServerError},
		{name: "count query error", path: "/", countErr: errors.New("count unavailable"), want: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubArticleRepository{selectErr: tt.err, countErr: tt.countErr}
			response := httptest.NewRecorder()
			NewArticlesController(repo).GetArticles(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, tt.want, response.Body)
			}
			if tt.want == http.StatusBadRequest && (repo.selectCalls != 0 || repo.countCalls != 0) {
				t.Fatal("repository called for invalid query parameters")
			}
		})
	}
}

func TestGetArticlesReturnsEmptyArray(t *testing.T) {
	response := httptest.NewRecorder()
	NewArticlesController(&stubArticleRepository{}).GetArticles(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), `"data":[]`) {
		t.Fatalf("body = %s, want empty data array", response.Body)
	}
}

func TestCreateArticle(t *testing.T) {
	repo := &stubArticleRepository{}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"author_id":" author-1 ","title":"  A title  ","body":"  Article body  "}`))
	NewArticlesController(repo).CreateArticle(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body)
	}
	if repo.insertCalls != 1 || repo.gotInsert.AuthorID != "author-1" || repo.gotInsert.Title != "A title" || repo.gotInsert.Body != "Article body" {
		t.Fatalf("inserted article = %+v, calls = %d", repo.gotInsert, repo.insertCalls)
	}
	if repo.gotInsert.ID == "" {
		t.Fatal("repository received article without generated ID")
	}
	var created model.Article
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.ID == "" || created.Title != "A title" {
		t.Fatalf("created response = %+v", created)
	}
}

func TestCreateArticleValidation(t *testing.T) {
	longTitle := strings.Repeat("a", maxTitleRunes+1)
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{`},
		{name: "required field", body: `{"author_id":"author-1","title":" ","body":"body"}`},
		{name: "title too long", body: `{"author_id":"author-1","title":"` + longTitle + `","body":"body"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubArticleRepository{}
			response := httptest.NewRecorder()
			NewArticlesController(repo).CreateArticle(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))
			if response.Code != http.StatusBadRequest && response.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 400 or 422; body: %s", response.Code, response.Body)
			}
			if repo.insertCalls != 0 {
				t.Fatal("repository called for invalid request")
			}
		})
	}
}

func TestCreateArticleRepositoryErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "author not found", err: repository.ErrAuthorNotFound, want: http.StatusUnprocessableEntity},
		{name: "database error", err: errors.New("database unavailable"), want: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubArticleRepository{insertErr: tt.err}
			response := httptest.NewRecorder()
			body := `{"author_id":"author-1","title":"Title","body":"Body"}`
			NewArticlesController(repo).CreateArticle(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, tt.want, response.Body)
			}
		})
	}
}
