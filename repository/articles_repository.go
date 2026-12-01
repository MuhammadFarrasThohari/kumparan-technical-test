package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kumparan-technical-test/model" // sesuaikan dengan module path lu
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

func (r *ArticleRepository) SelectArticlesPaginated(
	ctx context.Context,
	f ArticleFilter,
) ([]model.Article, error) {
	var (
		conds []string
		args  []any
	)

	if f.Query != "" {
		args = append(args, "%"+f.Query+"%")
		n := len(args)
		conds = append(conds, fmt.Sprintf("(a.title ILIKE $%d OR a.body ILIKE $%d)", n, n))
	}
	if f.Author != "" {
		args = append(args, "%"+f.Author+"%")
		conds = append(conds, fmt.Sprintf("au.name ILIKE $%d", len(args)))
	}

	query := `
		SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
		FROM articles a
		JOIN authors au ON au.id = a.author_id`

	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}

	args = append(args, f.Limit, f.Offset)
	query += fmt.Sprintf(" ORDER BY a.created_at DESC, a.id LIMIT $%d OFFSET $%d",
		len(args)-1, len(args))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[model.Article])
}

func (r *ArticleRepository) SelectArticleByAuthor() {
	// TODO: implement query database
}

func (r *ArticleRepository) InsertArticle() {
	// TODO: implement insert database
}