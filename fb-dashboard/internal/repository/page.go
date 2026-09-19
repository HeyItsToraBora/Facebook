package repository

import (
	"context"
	"fmt"

	"fb-dashboard/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PageRepository struct {
	db *pgxpool.Pool
}

func NewPageRepository(db *pgxpool.Pool) *PageRepository {
	return &PageRepository{db: db}
}

func (r *PageRepository) Create(ctx context.Context, page *model.Page) error {
	query := `
		INSERT INTO pages (page_id, name, url, access_token, category, followers_count, is_verified, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		page.PageID,
		page.Name,
		page.URL,
		page.AccessToken,
		page.Category,
		page.FollowersCount,
		page.IsVerified,
		page.Status,
	).Scan(&page.ID, &page.CreatedAt, &page.UpdatedAt)
}

func (r *PageRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Page, error) {
	query := `SELECT id, page_id, name, url, access_token, category, followers_count, is_verified, status, created_at, updated_at FROM pages WHERE id = $1`
	
	page := &model.Page{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&page.ID,
		&page.PageID,
		&page.Name,
		&page.URL,
		&page.AccessToken,
		&page.Category,
		&page.FollowersCount,
		&page.IsVerified,
		&page.Status,
		&page.CreatedAt,
		&page.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("page not found")
		}
		return nil, err
	}
	return page, nil
}

func (r *PageRepository) GetByPageID(ctx context.Context, pageID string) (*model.Page, error) {
	query := `SELECT id, page_id, name, url, access_token, category, followers_count, is_verified, status, created_at, updated_at FROM pages WHERE page_id = $1`
	
	page := &model.Page{}
	err := r.db.QueryRow(ctx, query, pageID).Scan(
		&page.ID,
		&page.PageID,
		&page.Name,
		&page.URL,
		&page.AccessToken,
		&page.Category,
		&page.FollowersCount,
		&page.IsVerified,
		&page.Status,
		&page.CreatedAt,
		&page.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("page not found")
		}
		return nil, err
	}
	return page, nil
}

func (r *PageRepository) GetAll(ctx context.Context, page, limit int, status string) ([]*model.Page, int64, error) {
	offset := (page - 1) * limit
	
	whereClause := ""
	args := []interface{}{limit, offset}
	argIndex := 3
	
	if status != "" {
		whereClause = "WHERE status = $" + fmt.Sprintf("%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	
	countQuery := "SELECT COUNT(*) FROM pages " + whereClause
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args[:argIndex-1]...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	
	query := fmt.Sprintf(`
		SELECT id, page_id, name, url, access_token, category, followers_count, is_verified, status, created_at, updated_at
		FROM pages %s
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, whereClause)
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var pages []*model.Page
	for rows.Next() {
		page := &model.Page{}
		err := rows.Scan(
			&page.ID,
			&page.PageID,
			&page.Name,
			&page.URL,
			&page.AccessToken,
			&page.Category,
			&page.FollowersCount,
			&page.IsVerified,
			&page.Status,
			&page.CreatedAt,
			&page.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		pages = append(pages, page)
	}
	
	return pages, total, nil
}

func (r *PageRepository) Update(ctx context.Context, page *model.Page) error {
	query := `
		UPDATE pages
		SET name = $2, url = $3, access_token = $4, category = $5, followers_count = $6, is_verified = $7, status = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		page.ID,
		page.Name,
		page.URL,
		page.AccessToken,
		page.Category,
		page.FollowersCount,
		page.IsVerified,
		page.Status,
	).Scan(&page.UpdatedAt)
}

func (r *PageRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE pages SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status)
	return err
}

func (r *PageRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM pages WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *PageRepository) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM pages`
	var count int64
	err := r.db.QueryRow(ctx, query).Scan(&count)
	return count, err
}