package repository

import (
	"context"
	"fmt"

	"fb-dashboard/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(ctx context.Context, account *model.Account) error {
	query := `
		INSERT INTO accounts (email, password_encrypted, user_agent, proxy, cookies, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		account.Email,
		account.Password,
		account.UserAgent,
		account.Proxy,
		account.Cookies,
		account.Status,
	).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt)
}

func (r *AccountRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Account, error) {
	query := `SELECT id, email, password_encrypted, user_agent, proxy, cookies, status, last_login, login_count, created_at, updated_at FROM accounts WHERE id = $1`
	
	account := &model.Account{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&account.ID,
		&account.Email,
		&account.Password,
		&account.UserAgent,
		&account.Proxy,
		&account.Cookies,
		&account.Status,
		&account.LastLogin,
		&account.LoginCount,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, err
	}
	return account, nil
}

func (r *AccountRepository) GetByEmail(ctx context.Context, email string) (*model.Account, error) {
	query := `SELECT id, email, password_encrypted, user_agent, proxy, cookies, status, last_login, login_count, created_at, updated_at FROM accounts WHERE email = $1`
	
	account := &model.Account{}
	err := r.db.QueryRow(ctx, query, email).Scan(
		&account.ID,
		&account.Email,
		&account.Password,
		&account.UserAgent,
		&account.Proxy,
		&account.Cookies,
		&account.Status,
		&account.LastLogin,
		&account.LoginCount,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, err
	}
	return account, nil
}

func (r *AccountRepository) GetAll(ctx context.Context, page, limit int, status string) ([]*model.Account, int64, error) {
	offset := (page - 1) * limit
	
	whereClause := ""
	args := []interface{}{limit, offset}
	argIndex := 3
	
	if status != "" {
		whereClause = "WHERE status = $" + fmt.Sprintf("%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	
	countQuery := "SELECT COUNT(*) FROM accounts " + whereClause
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args[:argIndex-1]...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	
	query := fmt.Sprintf(`
		SELECT id, email, password_encrypted, user_agent, proxy, cookies, status, last_login, login_count, created_at, updated_at
		FROM accounts %s
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, whereClause)
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var accounts []*model.Account
	for rows.Next() {
		account := &model.Account{}
		err := rows.Scan(
			&account.ID,
			&account.Email,
			&account.Password,
			&account.UserAgent,
			&account.Proxy,
			&account.Cookies,
			&account.Status,
			&account.LastLogin,
			&account.LoginCount,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, account)
	}
	
	return accounts, total, nil
}

func (r *AccountRepository) Update(ctx context.Context, account *model.Account) error {
	query := `
		UPDATE accounts
		SET email = $2, user_agent = $3, proxy = $4, cookies = $5, status = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		account.ID,
		account.Email,
		account.UserAgent,
		account.Proxy,
		account.Cookies,
		account.Status,
	).Scan(&account.UpdatedAt)
}

func (r *AccountRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE accounts SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status)
	return err
}

func (r *AccountRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE accounts SET last_login = CURRENT_TIMESTAMP, login_count = login_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *AccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM accounts WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *AccountRepository) GetActiveAccounts(ctx context.Context, limit int) ([]*model.Account, error) {
	query := `
		SELECT id, email, password_encrypted, user_agent, proxy, cookies, status, last_login, login_count, created_at, updated_at
		FROM accounts
		WHERE status = 'active'
		ORDER BY last_login ASC NULLS FIRST
		LIMIT $1
	`
	
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var accounts []*model.Account
	for rows.Next() {
		account := &model.Account{}
		err := rows.Scan(
			&account.ID,
			&account.Email,
			&account.Password,
			&account.UserAgent,
			&account.Proxy,
			&account.Cookies,
			&account.Status,
			&account.LastLogin,
			&account.LoginCount,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	
	return accounts, nil
}

func (r *AccountRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	query := `SELECT COUNT(*) FROM accounts WHERE status = $1`
	var count int64
	err := r.db.QueryRow(ctx, query, status).Scan(&count)
	return count, err
}