package service

import (
	"context"
	"errors"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(ctx context.Context, req *model.CreateAccountRequest) (*model.Account, error) {
	existing, _ := s.repo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, errors.New("account with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	account := &model.Account{
		Email:        req.Email,
		Password:     string(hashedPassword),
		UserAgent:    req.UserAgent,
		Proxy:        req.Proxy,
		Status:       "active",
		LoginCount:   0,
	}

	err = s.repo.Create(ctx, account)
	if err != nil {
		return nil, err
	}

	account.Password = ""
	return account, nil
}

func (s *AccountService) GetAccount(ctx context.Context, id uuid.UUID) (*model.Account, error) {
	account, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	account.Password = ""
	return account, nil
}

func (s *AccountService) GetAccounts(ctx context.Context, page, limit int, status string) ([]*model.Account, int64, error) {
	accounts, total, err := s.repo.GetAll(ctx, page, limit, status)
	for _, account := range accounts {
		account.Password = ""
	}
	return accounts, total, err
}

func (s *AccountService) UpdateAccount(ctx context.Context, id uuid.UUID, req *model.UpdateAccountRequest) (*model.Account, error) {
	account, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Email != "" {
		existing, _ := s.repo.GetByEmail(ctx, req.Email)
		if existing != nil && existing.ID != id {
			return nil, errors.New("email already in use")
		}
		account.Email = req.Email
	}
	if req.UserAgent != "" {
		account.UserAgent = req.UserAgent
	}
	if req.Proxy != "" {
		account.Proxy = req.Proxy
	}
	if req.Status != "" {
		account.Status = req.Status
	}

	err = s.repo.Update(ctx, account)
	if err != nil {
		return nil, err
	}

	account.Password = ""
	return account, nil
}

func (s *AccountService) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *AccountService) ValidateAccount(ctx context.Context, id uuid.UUID) error {
	account, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Here you would implement actual Facebook login validation
	// For now, we'll simulate validation
	// In production, use a browser automation tool like chromedp or playwright

	err = s.repo.UpdateLastLogin(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *AccountService) GetActiveAccounts(ctx context.Context, limit int) ([]*model.Account, error) {
	return s.repo.GetActiveAccounts(ctx, limit)
}

func (s *AccountService) CountByStatus(ctx context.Context, status string) (int64, error) {
	return s.repo.CountByStatus(ctx, status)
}