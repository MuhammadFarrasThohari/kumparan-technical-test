package repository

import (
    "context"

    "github.com/jackc/pgx/v5/pgxpool"
)

type ArticleRepository struct {
    db *pgxpool.Pool
}

func NewArticleRepository(db *pgxpool.Pool) *ArticleRepository {
    return &ArticleRepository{
        db: db,
    }
}

func (r *ArticleRepository) SelectArticlesPaginated(
    ctx context.Context,
    limit int,
    filter string,
) error {
    // TODO: implement query database
    return nil
}

func (r *ArticleRepository) SelectArticleByAuthor() {
    // TODO: implement query database
}

func (r *ArticleRepository) InsertArticle() {
    // TODO: implement insert database
}