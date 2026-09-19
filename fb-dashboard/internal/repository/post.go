package repository

import (
	"context"
	"fmt"

	"fb-dashboard/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostRepository struct {
	db *pgxpool.Pool
}

func NewPostRepository(db *pgxpool.Pool) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(ctx context.Context, post *model.Post) error {
	query := `
		INSERT INTO posts (post_id, page_id, message, story, type, permalink_url, reactions_count, comments_count, shares_count, created_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (post_id) DO UPDATE SET
			message = EXCLUDED.message,
			story = EXCLUDED.story,
			type = EXCLUDED.type,
			permalink_url = EXCLUDED.permalink_url,
			reactions_count = EXCLUDED.reactions_count,
			comments_count = EXCLUDED.comments_count,
			shares_count = EXCLUDED.shares_count,
			created_time = EXCLUDED.created_time,
			fetched_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		post.PostID,
		post.PageID,
		post.Message,
		post.Story,
		post.Type,
		post.PermalinkURL,
		post.ReactionsCount,
		post.CommentsCount,
		post.SharesCount,
		post.CreatedTime,
	).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)
}

func (r *PostRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Post, error) {
	query := `
		SELECT id, post_id, page_id, message, story, type, permalink_url, reactions_count, comments_count, shares_count, created_time, fetched_at, created_at, updated_at
		FROM posts WHERE id = $1
	`
	
	post := &model.Post{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&post.ID,
		&post.PostID,
		&post.PageID,
		&post.Message,
		&post.Story,
		&post.Type,
		&post.PermalinkURL,
		&post.ReactionsCount,
		&post.CommentsCount,
		&post.SharesCount,
		&post.CreatedTime,
		&post.FetchedAt,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("post not found")
		}
		return nil, err
	}
	return post, nil
}

func (r *PostRepository) GetByPostID(ctx context.Context, postID string) (*model.Post, error) {
	query := `
		SELECT id, post_id, page_id, message, story, type, permalink_url, reactions_count, comments_count, shares_count, created_time, fetched_at, created_at, updated_at
		FROM posts WHERE post_id = $1
	`
	
	post := &model.Post{}
	err := r.db.QueryRow(ctx, query, postID).Scan(
		&post.ID,
		&post.PostID,
		&post.PageID,
		&post.Message,
		&post.Story,
		&post.Type,
		&post.PermalinkURL,
		&post.ReactionsCount,
		&post.CommentsCount,
		&post.SharesCount,
		&post.CreatedTime,
		&post.FetchedAt,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("post not found")
		}
		return nil, err
	}
	return post, nil
}

func (r *PostRepository) GetByPageID(ctx context.Context, pageID uuid.UUID, page, limit int) ([]*model.Post, int64, error) {
	offset := (page - 1) * limit
	
	countQuery := `SELECT COUNT(*) FROM posts WHERE page_id = $1`
	var total int64
	err := r.db.QueryRow(ctx, countQuery, pageID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	
	query := `
		SELECT id, post_id, page_id, message, story, type, permalink_url, reactions_count, comments_count, shares_count, created_time, fetched_at, created_at, updated_at
		FROM posts
		WHERE page_id = $1
		ORDER BY created_time DESC NULLS LAST
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.Query(ctx, query, pageID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var posts []*model.Post
	for rows.Next() {
		post := &model.Post{}
		err := rows.Scan(
			&post.ID,
			&post.PostID,
			&post.PageID,
			&post.Message,
			&post.Story,
			&post.Type,
			&post.PermalinkURL,
			&post.ReactionsCount,
			&post.CommentsCount,
			&post.SharesCount,
			&post.CreatedTime,
			&post.FetchedAt,
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, post)
	}
	
	return posts, total, nil
}

func (r *PostRepository) GetAll(ctx context.Context, page, limit int) ([]*model.Post, int64, error) {
	offset := (page - 1) * limit
	
	countQuery := `SELECT COUNT(*) FROM posts`
	var total int64
	err := r.db.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	
	query := `
		SELECT id, post_id, page_id, message, story, type, permalink_url, reactions_count, comments_count, shares_count, created_time, fetched_at, created_at, updated_at
		FROM posts
		ORDER BY created_time DESC NULLS LAST
		LIMIT $1 OFFSET $2
	`
	
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var posts []*model.Post
	for rows.Next() {
		post := &model.Post{}
		err := rows.Scan(
			&post.ID,
			&post.PostID,
			&post.PageID,
			&post.Message,
			&post.Story,
			&post.Type,
			&post.PermalinkURL,
			&post.ReactionsCount,
			&post.CommentsCount,
			&post.SharesCount,
			&post.CreatedTime,
			&post.FetchedAt,
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, post)
	}
	
	return posts, total, nil
}

func (r *PostRepository) CountByPageID(ctx context.Context, pageID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM posts WHERE page_id = $1`
	var count int64
	err := r.db.QueryRow(ctx, query, pageID).Scan(&count)
	return count, err
}