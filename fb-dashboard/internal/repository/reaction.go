package repository

import (
	"context"
	"fmt"

	"fb-dashboard/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReactionRepository struct {
	db *pgxpool.Pool
}

func NewReactionRepository(db *pgxpool.Pool) *ReactionRepository {
	return &ReactionRepository{db: db}
}

func (r *ReactionRepository) CreateConfigs(ctx context.Context, configs []*model.ReactionConfig) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	
	query := `
		INSERT INTO reaction_configs (task_id, reaction_type, percentage, count)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	
	for _, config := range configs {
		err := tx.QueryRow(ctx, query,
			config.TaskID,
			config.ReactionType,
			config.Percentage,
			config.Count,
		).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
		if err != nil {
			return err
		}
	}
	
	return tx.Commit(ctx)
}

func (r *ReactionRepository) GetConfigsByTaskID(ctx context.Context, taskID uuid.UUID) ([]*model.ReactionConfig, error) {
	query := `
		SELECT id, task_id, reaction_type, percentage, count, created_at, updated_at
		FROM reaction_configs
		WHERE task_id = $1
		ORDER BY reaction_type
	`
	
	rows, err := r.db.Query(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var configs []*model.ReactionConfig
	for rows.Next() {
		config := &model.ReactionConfig{}
		err := rows.Scan(
			&config.ID,
			&config.TaskID,
			&config.ReactionType,
			&config.Percentage,
			&config.Count,
			&config.CreatedAt,
			&config.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}
	
	return configs, nil
}

func (r *ReactionRepository) UpdateConfig(ctx context.Context, config *model.ReactionConfig) error {
	query := `
		UPDATE reaction_configs
		SET percentage = $3, count = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND task_id = $2
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, query,
		config.ID,
		config.TaskID,
		config.Percentage,
		config.Count,
	).Scan(&config.UpdatedAt)
}

func (r *ReactionRepository) DeleteConfigsByTaskID(ctx context.Context, taskID uuid.UUID) error {
	query := `DELETE FROM reaction_configs WHERE task_id = $1`
	_, err := r.db.Exec(ctx, query, taskID)
	return err
}