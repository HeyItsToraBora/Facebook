package repository

import (
	"context"
	"fmt"

	"fb-dashboard/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task *model.Task) error {
	query := `
		INSERT INTO tasks (name, post_id, total_reactions, status, progress, successful_reactions, failed_reactions)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		task.Name,
		task.PostID,
		task.TotalReactions,
		task.Status,
		task.Progress,
		task.SuccessfulReactions,
		task.FailedReactions,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)
}

func (r *TaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	query := `
		SELECT id, name, post_id, total_reactions, status, progress, successful_reactions, failed_reactions, started_at, completed_at, error_message, created_at, updated_at
		FROM tasks WHERE id = $1
	`
	
	task := &model.Task{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.Name,
		&task.PostID,
		&task.TotalReactions,
		&task.Status,
		&task.Progress,
		&task.SuccessfulReactions,
		&task.FailedReactions,
		&task.StartedAt,
		&task.CompletedAt,
		&task.ErrorMessage,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) GetAll(ctx context.Context, page, limit int, status string) ([]*model.Task, int64, error) {
	offset := (page - 1) * limit
	
	whereClause := ""
	args := []interface{}{limit, offset}
	argIndex := 3
	
	if status != "" {
		whereClause = "WHERE status = $" + fmt.Sprintf("%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	
	countQuery := "SELECT COUNT(*) FROM tasks " + whereClause
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args[:argIndex-1]...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	
	query := fmt.Sprintf(`
		SELECT id, name, post_id, total_reactions, status, progress, successful_reactions, failed_reactions, started_at, completed_at, error_message, created_at, updated_at
		FROM tasks %s
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, whereClause)
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var tasks []*model.Task
	for rows.Next() {
		task := &model.Task{}
		err := rows.Scan(
			&task.ID,
			&task.Name,
			&task.PostID,
			&task.TotalReactions,
			&task.Status,
			&task.Progress,
			&task.SuccessfulReactions,
			&task.FailedReactions,
			&task.StartedAt,
			&task.CompletedAt,
			&task.ErrorMessage,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, task)
	}
	
	return tasks, total, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *model.Task) error {
	query := `
		UPDATE tasks
		SET name = $2, post_id = $3, total_reactions = $4, status = $5, progress = $6, 
		    successful_reactions = $7, failed_reactions = $8, started_at = $9, completed_at = $10, 
		    error_message = $11, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		task.ID,
		task.Name,
		task.PostID,
		task.TotalReactions,
		task.Status,
		task.Progress,
		task.SuccessfulReactions,
		task.FailedReactions,
		task.StartedAt,
		task.CompletedAt,
		task.ErrorMessage,
	).Scan(&task.UpdatedAt)
}

func (r *TaskRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE tasks SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status)
	return err
}

func (r *TaskRepository) UpdateProgress(ctx context.Context, id uuid.UUID, progress, successful, failed int) error {
	query := `UPDATE tasks SET progress = $2, successful_reactions = $3, failed_reactions = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, progress, successful, failed)
	return err
}

func (r *TaskRepository) AddTaskAccounts(ctx context.Context, taskID uuid.UUID, accountIDs []uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	
	query := `
		INSERT INTO task_accounts (task_id, account_id, assigned_reactions, status)
		VALUES ($1, $2, 0, 'pending')
	`
	
	for _, accountID := range accountIDs {
		_, err := tx.Exec(ctx, query, taskID, accountID)
		if err != nil {
			return err
		}
	}
	
	return tx.Commit(ctx)
}

func (r *TaskRepository) GetTaskAccounts(ctx context.Context, taskID uuid.UUID) ([]*model.TaskAccount, error) {
	query := `
		SELECT ta.id, ta.task_id, ta.account_id, ta.assigned_reactions, ta.successful_reactions, ta.failed_reactions, ta.status, ta.created_at, ta.updated_at,
		       a.id, a.email, a.password_encrypted, a.user_agent, a.proxy, a.cookies, a.status, a.last_login, a.login_count, a.created_at, a.updated_at
		FROM task_accounts ta
		JOIN accounts a ON ta.account_id = a.id
		WHERE ta.task_id = $1
		ORDER BY ta.created_at
	`
	
	rows, err := r.db.Query(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var taskAccounts []*model.TaskAccount
	for rows.Next() {
		ta := &model.TaskAccount{}
		account := &model.Account{}
		err := rows.Scan(
			&ta.ID,
			&ta.TaskID,
			&ta.AccountID,
			&ta.AssignedReactions,
			&ta.SuccessfulReactions,
			&ta.FailedReactions,
			&ta.Status,
			&ta.CreatedAt,
			&ta.UpdatedAt,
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
		ta.Account = account
		taskAccounts = append(taskAccounts, ta)
	}
	
	return taskAccounts, nil
}

func (r *TaskRepository) UpdateTaskAccount(ctx context.Context, taskAccount *model.TaskAccount) error {
	query := `
		UPDATE task_accounts
		SET assigned_reactions = $3, successful_reactions = $4, failed_reactions = $5, status = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND task_id = $2
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		taskAccount.ID,
		taskAccount.TaskID,
		taskAccount.AssignedReactions,
		taskAccount.SuccessfulReactions,
		taskAccount.FailedReactions,
		taskAccount.Status,
	).Scan(&taskAccount.UpdatedAt)
}

func (r *TaskRepository) CreateLog(ctx context.Context, log *model.TaskLog) error {
	query := `
		INSERT INTO task_logs (task_id, account_id, level, message, metadata)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query,
		log.TaskID,
		log.AccountID,
		log.Level,
		log.Message,
		log.Metadata,
	).Scan(&log.ID, &log.CreatedAt)
}

func (r *TaskRepository) GetLogs(ctx context.Context, taskID uuid.UUID, page, limit int) ([]*model.TaskLog, int64, error) {
	offset := (page - 1) * limit
	
	countQuery := `SELECT COUNT(*) FROM task_logs WHERE task_id = $1`
	var total int64
	err := r.db.QueryRow(ctx, countQuery, taskID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	
	query := `
		SELECT id, task_id, account_id, level, message, metadata, created_at
		FROM task_logs
		WHERE task_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.Query(ctx, query, taskID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var logs []*model.TaskLog
	for rows.Next() {
		log := &model.TaskLog{}
		err := rows.Scan(
			&log.ID,
			&log.TaskID,
			&log.AccountID,
			&log.Level,
			&log.Message,
			&log.Metadata,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}
	
	return logs, total, nil
}

func (r *TaskRepository) GetTotalReactionsDone(ctx context.Context) (int64, error) {
	query := `SELECT COALESCE(SUM(successful_reactions), 0) FROM tasks`
	var total int64
	err := r.db.QueryRow(ctx, query).Scan(&total)
	return total, err
}

func (r *TaskRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	query := `SELECT COUNT(*) FROM tasks WHERE status = $1`
	var count int64
	err := r.db.QueryRow(ctx, query, status).Scan(&count)
	return count, err
}