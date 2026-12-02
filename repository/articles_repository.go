package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"kumparan-technical-test/model"
)

type ArticleRepository struct {
	db *pgxpool.Pool
}

func NewArticleRepository(db *pgxpool.Pool) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}

// ArticleFilter nampung query params + pagination.
type ArticleFilter struct {
	Query  string // search keyword di title & body
	Author string // filter by nama author
	Limit  int
	Offset int
}

var ErrAuthorNotFound = errors.New("author not found")

// buildWhere dipakai bareng oleh select & count supaya filternya selalu konsisten.
func buildWhere(f ArticleFilter) (string, []any) {
	var (
		conds []string
		args  []any
	)

	if f.Query != "" {
		// full-text search lewat search_tsv (index GIN).
		// immutable_unaccent + config 'simple' HARUS sama dengan yang dipakai saat membuat kolom.
		args = append(args, f.Query)
		conds = append(conds, fmt.Sprintf(
			"a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent($%d))", len(args)))
	}
	if f.Author != "" {
		// semua author dengan nama ini (bisa lebih dari satu id), tanpa JOIN
		args = append(args, f.Author)
		conds = append(conds, fmt.Sprintf(
			"a.author_id IN (SELECT id FROM authors WHERE name_norm = lower($%d))", len(args)))
	}

	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func (r *ArticleRepository) SelectArticlesPaginated(
	ctx context.Context,
	f ArticleFilter,
) ([]model.Article, error) {
	where, args := buildWhere(f)

	args = append(args, f.Limit, f.Offset)
	query := `
		SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
		FROM articles a` + where +
		fmt.Sprintf(" ORDER BY a.created_at DESC, a.id DESC LIMIT $%d OFFSET $%d",
			len(args)-1, len(args))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[model.Article])
}

// CountArticles menghitung total artikel yang cocok dengan filter (tanpa limit/offset).
func (r *ArticleRepository) CountArticles(ctx context.Context, f ArticleFilter) (int, error) {
	where, args := buildWhere(f)

	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM articles a"+where, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("count articles: %w", err)
	}
	return total, nil
}

func (r *ArticleRepository) InsertArticle(ctx context.Context, a model.Article) (model.Article, error) {
	const q = `
		INSERT INTO articles (id, author_id, title, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id, author_id, title, body, created_at, updated_at`

	var out model.Article
	err := r.db.QueryRow(ctx, q, a.ID, a.AuthorID, a.Title, a.Body).
		Scan(&out.ID, &out.AuthorID, &out.Title, &out.Body, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { // foreign_key_violation
			return model.Article{}, ErrAuthorNotFound
		}
		return model.Article{}, fmt.Errorf("insert article: %w", err)
	}
	return out, nil
}