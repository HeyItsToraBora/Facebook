package service

import (
	"context"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/repository"

	"github.com/google/uuid"
)

type PostService struct {
	repo *repository.PostRepository
}

func NewPostService(repo *repository.PostRepository) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) GetPost(ctx context.Context, id uuid.UUID) (*model.Post, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PostService) GetPosts(ctx context.Context, page, limit int) ([]*model.Post, int64, error) {
	return s.repo.GetAll(ctx, page, limit)
}

func (s *PostService) GetPostsByPage(ctx context.Context, pageID uuid.UUID, page, limit int) ([]*model.Post, int64, error) {
	return s.repo.GetByPageID(ctx, pageID, page, limit)
}

func (s *PostService) SavePosts(ctx context.Context, posts []*model.Post) error {
	for _, post := range posts {
		err := s.repo.Create(ctx, post)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *PostService) CountByPageID(ctx context.Context, pageID uuid.UUID) (int64, error) {
	return s.repo.CountByPageID(ctx, pageID)
}