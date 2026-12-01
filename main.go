package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"kumparan-technical-test/model"
)

const (
	maxTitleRunes = 300
	maxBodyBytes  = 1 << 20 // 1 MB
	defaultLimit  = 20
	maxLimit      = 100
)

type articleHandler struct {
	pool *pgxpool.Pool
}

type createArticleRequest struct {
	AuthorID string `json:"author_id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

func (h *articleHandler) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var in createArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	in.AuthorID = strings.TrimSpace(in.AuthorID)
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)

	if in.AuthorID == "" || in.Title == "" || in.Body == "" {
		writeError(w, http.StatusUnprocessableEntity, "author_id, title, and body are required")
		return
	}
	if utf8.RuneCountInString(in.Title) > maxTitleRunes {
		writeError(w, http.StatusUnprocessableEntity, "title is too long")
		return
	}

	id, err := uuid.NewV7()
	if err != nil {
		log.Printf("generate id: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	const q = `
		INSERT INTO articles (id, author_id, title, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id, author_id, title, body, created_at, updated_at`

	var a model.Article
	err = h.pool.QueryRow(ctx, q, id.String(), in.AuthorID, in.Title, in.Body).
		Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { // foreign_key_violation
			writeError(w, http.StatusUnprocessableEntity, "author_id not found")
			return
		}
		log.Printf("insert article: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, a)
}

func parseLimit(raw string) (int, error) {
	if raw == "" {
		return defaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxLimit {
		return 0, errors.New("limit must be an integer between 1 and 100")
	}
	return n, nil
}

func (h *articleHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	const q = `
		SELECT id, author_id, title, body, created_at, updated_at
		FROM articles
		ORDER BY created_at DESC, id DESC
		LIMIT $1`

	rows, err := h.pool.Query(ctx, q, limit)
	if err != nil {
		log.Printf("list articles: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	articles, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Article])
	if err != nil {
		log.Printf("scan articles: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if articles == nil { // JSON harus [] bukan null
		articles = []model.Article{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": articles})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func main() {
	_ = godotenv.Load() // abaikan error: kalau .env nggak ada, pakai env var sistem
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL belum di-set")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("create pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	h := &articleHandler{pool: pool}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /articles", h.list)
	mux.HandleFunc("POST /articles", h.create)

	log.Println("listening on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}