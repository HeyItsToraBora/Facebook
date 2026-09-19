package service

import (
	"context"
	"errors"
	"regexp"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/repository"

	"github.com/google/uuid"
)

type PageService struct {
	repo *repository.PageRepository
}

func NewPageService(repo *repository.PageRepository) *PageService {
	return &PageService{repo: repo}
}

func (s *PageService) CreatePage(ctx context.Context, req *model.CreatePageRequest) (*model.Page, error) {
	existing, _ := s.repo.GetByPageID(ctx, req.PageID)
	if existing != nil {
		return nil, errors.New("page with this ID already exists")
	}

	page := &model.Page{
		PageID:      req.PageID,
		Name:        req.Name,
		URL:         req.URL,
		AccessToken: req.AccessToken,
		Category:    req.Category,
		Status:      "active",
	}

	err := s.repo.Create(ctx, page)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (s *PageService) GetPage(ctx context.Context, id uuid.UUID) (*model.Page, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PageService) GetPages(ctx context.Context, page, limit int, status string) ([]*model.Page, int64, error) {
	return s.repo.GetAll(ctx, page, limit, status)
}

func (s *PageService) UpdatePage(ctx context.Context, id uuid.UUID, req *model.CreatePageRequest) (*model.Page, error) {
	page, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	page.Name = req.Name
	page.URL = req.URL
	page.AccessToken = req.AccessToken
	page.Category = req.Category

	err = s.repo.Update(ctx, page)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (s *PageService) DeletePage(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *PageService) FetchPosts(ctx context.Context, pageID uuid.UUID) ([]*model.Post, error) {
	page, err := s.repo.GetByID(ctx, pageID)
	if err != nil {
		return nil, err
	}

	// Extract page ID from URL if not already set
	if page.PageID == "" {
		page.PageID = extractPageIDFromURL(page.URL)
		if page.PageID == "" {
			return nil, errors.New("could not extract page ID from URL")
		}
		// Update page with extracted ID
		err = s.repo.Update(ctx, page)
		if err != nil {
			return nil, err
		}
	}

	// Here you would call Facebook Graph API to fetch posts
	// For now, we return empty - the actual implementation would be in a separate service
	return []*model.Post{}, nil
}

func (s *PageService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func extractPageIDFromURL(url string) string {
	// Try to extract page ID from various Facebook URL formats
	patterns := []string{
		`facebook\.com/([^/?]+)`,
		`fb\.com/([^/?]+)`,
		`facebook\.com/profile\.php\?id=(\d+)`,
		`facebook\.com/pages/[^/]+/(\d+)`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(url)
		if len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}