package repository

import (
	"context"
	"errors"
	"fmt"
	"news-hub/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresArticleRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresArticleRepo(pool *pgxpool.Pool) *PostgresArticleRepo {
	return &PostgresArticleRepo{pool: pool}
}

func (r *PostgresArticleRepo) SaveIfNew(ctx context.Context, article domain.Article) (bool, error) {
	query := `INSERT INTO articles (source_id,title,summary,content,original_url,published_at,is_read)
		      VALUES ($1, $2, $3, $4, $5, $6, $7)
			  ON CONFLICT (original_url) DO NOTHING`
	cmdTag, err := r.pool.Exec(ctx, query,
		article.SourceID, article.Title, article.Summary, article.Content, article.OriginalURL, article.PublishedAt, article.IsRead)
	if err != nil {
		return false, fmt.Errorf("insert article: %w", err)
	}

	return cmdTag.RowsAffected() > 0, nil
}

func (r *PostgresArticleRepo) GetByTabID(ctx context.Context, tabID int64, limit int) ([]domain.Article, error) {
	query := `
           SELECT a.id, source_id, title, summary, original_url, published_at, is_read
           FROM articles a
           JOIN sources s ON a.source_id = s.id WHERE s.tab_id = $1
           ORDER BY a.published_at DESC 
           LIMIT $2`
	rows, err := r.pool.Query(ctx, query, tabID, limit)
	if err != nil {
		return nil, fmt.Errorf("query article by source: %w", err)
	}
	defer rows.Close()

	var articles []domain.Article
	for rows.Next() {
		var article domain.Article
		err := rows.Scan(&article.ID, &article.SourceID, &article.Title, &article.Summary,
			&article.OriginalURL, &article.PublishedAt, &article.IsRead)
		if err != nil {
			return nil, fmt.Errorf("scan articles: %w", err)
		}
		articles = append(articles, article)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("iterate on articles rows: %w", err)
	}
	return articles, nil
}

func (r *PostgresArticleRepo) GetByID(ctx context.Context, id int64) (domain.Article, error) {
	query := `SELECT id,source_id, title, summary,content, original_url, published_at, is_read
			  FROM articles a
			  WHERE id = $1`
	var article domain.Article
	err := r.pool.QueryRow(ctx, query, id).Scan(&article.ID, &article.SourceID, &article.Title, &article.Summary,
		&article.Content, &article.OriginalURL, &article.PublishedAt, &article.IsRead)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Article{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Article{}, fmt.Errorf("get article by id: %w", err)
	}
	return article, err

}
