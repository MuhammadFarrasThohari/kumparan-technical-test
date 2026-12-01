package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"kumparan-technical-test/model"
)

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	_ = godotenv.Load()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL belum di-set")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	return pool
}

// seedAuthor bikin author unik dan membersihkannya (beserta artikelnya) setelah test selesai.
func seedAuthor(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO authors (id, name) VALUES ($1, $2)`, id, name); err != nil {
		t.Fatalf("seed author: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM articles WHERE author_id = $1`, id)
		pool.Exec(context.Background(), `DELETE FROM authors WHERE id = $1`, id)
	})
	return id
}

func TestCreateArticle_Success(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	authorID := seedAuthor(t, pool, "Budi Test")

	payload, err := json.Marshal(createArticleRequest{
		AuthorID: authorID,
		Title:    "Belajar Go",
		Body:     "Go itu simpel dan cepat",
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/articles", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	(&articleHandler{pool: pool}).create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var got model.Article
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID == "" {
		t.Error("id kosong")
	}
	if got.AuthorID != authorID {
		t.Errorf("author_id = %q, want %q", got.AuthorID, authorID)
	}
	if got.Title != "Belajar Go" {
		t.Errorf("title = %q", got.Title)
	}
	if got.Body != "Go itu simpel dan cepat" {
		t.Errorf("body = %q", got.Body)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Error("created_at/updated_at belum terisi")
	}

	// baris benar-benar tersimpan di DB
	var title string
	err = pool.QueryRow(ctx, `SELECT title FROM articles WHERE id = $1`, got.ID).Scan(&title)
	if err != nil {
		t.Fatalf("artikel tidak ditemukan di DB: %v", err)
	}
	if title != "Belajar Go" {
		t.Errorf("title di DB = %q", title)
	}
}

func TestListArticles_NewestFirst(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	authorID := seedAuthor(t, pool, "List Test")

	// created_at di tahun 2100 supaya pasti di urutan teratas,
	// jadi hasil test nggak terganggu data lain di DB test
	base := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, title := range []string{"oldest", "middle", "newest"} {
		_, err := pool.Exec(ctx,
			`INSERT INTO articles (id, author_id, title, body, created_at)
			 VALUES ($1, $2, $3, $4, $5)`,
			uuid.NewString(), authorID, title, "isi", base.Add(time.Duration(i)*time.Hour))
		if err != nil {
			t.Fatalf("seed article: %v", err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/articles?limit=3", nil)
	rec := httptest.NewRecorder()
	(&articleHandler{pool: pool}).list(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data []model.Article `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("len = %d, want 3", len(resp.Data))
	}
	for i, want := range []string{"newest", "middle", "oldest"} {
		if resp.Data[i].Title != want {
			t.Errorf("data[%d].Title = %q, want %q", i, resp.Data[i].Title, want)
		}
	}
}

func TestListArticles_InvalidLimit(t *testing.T) {
	pool := newTestPool(t)
	h := &articleHandler{pool: pool}

	for _, limit := range []string{"abc", "0", "-1", "101"} {
		t.Run(limit, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/articles?limit="+limit, nil)
			rec := httptest.NewRecorder()
			h.list(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("limit=%s: status = %d, want 400", limit, rec.Code)
			}
		})
	}
}
