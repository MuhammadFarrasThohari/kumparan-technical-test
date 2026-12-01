package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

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

func TestCreateArticle_Success(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)

	// arrange: bikin author unik, dibersihin setelah test selesai
	authorID := uuid.NewString()
	if _, err := pool.Exec(ctx,
		`INSERT INTO authors (id, name) VALUES ($1, $2)`, authorID, "Budi Test"); err != nil {
		t.Fatalf("seed author: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM articles WHERE author_id = $1`, authorID)
		pool.Exec(context.Background(), `DELETE FROM authors WHERE id = $1`, authorID)
	})

	payload, err := json.Marshal(createArticleRequest{
		AuthorID: authorID,
		Title:    "Belajar Go",
		Body:     "Go itu simpel dan cepat",
	})
	if err != nil {
		t.Fatal(err)
	}

	// act: panggil handler langsung, tanpa server sungguhan
	req := httptest.NewRequest(http.MethodPost, "/articles", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h := &articleHandler{pool: pool}
	h.create(rec, req)

	// assert: response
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

	// assert: baris benar-benar tersimpan di DB
	var title string
	err = pool.QueryRow(ctx, `SELECT title FROM articles WHERE id = $1`, got.ID).Scan(&title)
	if err != nil {
		t.Fatalf("artikel tidak ditemukan di DB: %v", err)
	}
	if title != "Belajar Go" {
		t.Errorf("title di DB = %q", title)
	}
}
