package repository

import (
	"context"
	"errors"
	"fmt"
	"news-hub/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTabRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresTabRepo(pool *pgxpool.Pool) *PostgresTabRepo {
	return &PostgresTabRepo{pool: pool}
}

func (r *PostgresTabRepo) CreateTab(ctx context.Context, tab domain.Tab) (domain.Tab, error) {
	query := `INSERT INTO tabs (user_id, title, position)
			  VALUES ($1, $2, $3)
			  RETURNING id`
	err := r.pool.QueryRow(ctx, query, tab.UserID, tab.Title, tab.Position).Scan(&tab.ID)
	if err != nil {
		return domain.Tab{}, fmt.Errorf("create tab: %w", err)
	}
	return tab, nil
}

func (r *PostgresTabRepo) GetTabsByUserID(ctx context.Context, userID int64) ([]domain.Tab, error) {
	query := `SELECT id, user_id, title, position 
					  FROM tabs 
					  WHERE user_id = $1 
					  ORDER BY position , id `
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get tabs: %w", err)
	}
	defer rows.Close()
	var tabs []domain.Tab
	for rows.Next() {
		var tab domain.Tab
		err := rows.Scan(&tab.ID, &tab.UserID, &tab.Title, &tab.Position)
		if err != nil {
			return nil, fmt.Errorf("get tabs: %w", err)
		}
		tabs = append(tabs, tab)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("get tabs: %w", err)
	}
	return tabs, nil
}

func (r *PostgresTabRepo) GetTabByID(ctx context.Context, userID int64) (domain.Tab, error) {
	query := `SELECT id, user_id, title, position 
					  FROM tabs 
					  WHERE id = $1`
	var tab domain.Tab
	err := r.pool.QueryRow(ctx, query, userID).Scan(&tab.ID, &tab.UserID, &tab.Title, &tab.Position)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Tab{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Tab{}, fmt.Errorf("get tab: %w", err)
	}
	return tab, nil
}
func (r *PostgresTabRepo) GetSourceByID(ctx context.Context, sourceID int64) (domain.Source, error) {
	query := `SELECT id, tab_id, name, feed_url 
					  FROM sources 
					  WHERE id = $1`
	var source domain.Source
	err := r.pool.QueryRow(ctx, query, sourceID).Scan(&source.ID, &source.TabID, &source.Name, &source.FeedURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Source{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Source{}, fmt.Errorf("get source: %w", err)
	}
	return source, nil
}

func (r *PostgresTabRepo) CreateSource(ctx context.Context, source domain.Source) (domain.Source, error) {
	query := `INSERT INTO sources (tab_id, name, feed_url)
			  VALUES ($1, $2, $3)
			  RETURNING id`
	err := r.pool.QueryRow(ctx, query, source.TabID, source.Name, source.FeedURL).Scan(&source.ID)
	if err != nil {
		return domain.Source{}, fmt.Errorf("create source: %w", err)
	}
	return source, nil
}

func (r *PostgresTabRepo) GetSourcesByTabID(ctx context.Context, tabID int64) ([]domain.Source, error) {
	query := `SELECT id, tab_id, name, feed_url, last_fetched_at
			  FROM sources 
			  WHERE tab_id = $1`
	rows, err := r.pool.Query(ctx, query, tabID)
	if err != nil {
		return nil, fmt.Errorf("get sources: %w", err)
	}
	defer rows.Close()
	var sources []domain.Source
	for rows.Next() {
		var source domain.Source
		err := rows.Scan(&source.ID, &source.TabID, &source.Name, &source.FeedURL, &source.LastFetchedAt)
		if err != nil {
			return nil, fmt.Errorf("get source: %w", err)
		}
		sources = append(sources, source)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("get sources: %w", err)
	}
	return sources, nil
}

func (r *PostgresTabRepo) GetAllSources(ctx context.Context) ([]domain.Source, error) {
	query := `SELECT id, tab_id, name, feed_url, last_fetched_at
			  FROM sources`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get sources: %w", err)
	}
	defer rows.Close()
	var sources []domain.Source
	for rows.Next() {
		var source domain.Source
		err := rows.Scan(&source.ID, &source.TabID, &source.Name, &source.FeedURL, &source.LastFetchedAt)
		if err != nil {
			return nil, fmt.Errorf("get source: %w", err)
		}
		sources = append(sources, source)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("get sources: %w", err)
	}
	return sources, nil
}

func (r *PostgresTabRepo) UpdateSource(ctx context.Context, source domain.Source) (domain.Source, error) {
	query := `UPDATE sources SET name = $1, feed_url = $2 WHERE id = $3
			  RETURNING id,tab_id,name,feed_url`
	var updatedSource domain.Source
	err := r.pool.QueryRow(ctx, query, source.Name, source.FeedURL, source.ID).
		Scan(&updatedSource.ID, &updatedSource.TabID, &updatedSource.Name, &updatedSource.FeedURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Source{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Source{}, fmt.Errorf("update source: %w", err)
	}
	return updatedSource, nil
}

func (r *PostgresTabRepo) DeleteSource(ctx context.Context, sourceID int64) error {
	query := `DELETE FROM sources WHERE id = $1`
	cmdTag, err := r.pool.Exec(ctx, query, sourceID)
	if err != nil {
		return fmt.Errorf("delete source: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (r *PostgresTabRepo) DeleteTab(ctx context.Context, tabID int64) error {
	query := `DELETE FROM tabs WHERE id = $1`
	cmdTag, err := r.pool.Exec(ctx, query, tabID)
	if err != nil {
		return fmt.Errorf("delete tab: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
