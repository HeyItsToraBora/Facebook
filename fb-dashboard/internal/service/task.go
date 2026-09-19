package service

import (
	"context"
	"errors"
	"time"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/repository"

	"github.com/google/uuid"
)

type TaskService struct {
	taskRepo      *repository.TaskRepository
	accountRepo   *repository.AccountRepository
	postRepo      *repository.PostRepository
	reactionRepo  *repository.ReactionRepository
}

func NewTaskService(
	taskRepo *repository.TaskRepository,
	accountRepo *repository.AccountRepository,
	postRepo *repository.PostRepository,
	reactionRepo *repository.ReactionRepository,
) *TaskService {
	return &TaskService{
		taskRepo:     taskRepo,
		accountRepo:  accountRepo,
		postRepo:     postRepo,
		reactionRepo: reactionRepo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, req *model.CreateTaskRequest) (*model.Task, error) {
	// Verify post exists
	post, err := s.postRepo.GetByID(ctx, req.PostID)
	if err != nil {
		return nil, errors.New("post not found")
	}

	// Verify accounts exist and are active
	for _, accountID := range req.AccountIDs {
		account, err := s.accountRepo.GetByID(ctx, accountID)
		if err != nil {
			return nil, errors.New("account not found: " + accountID.String())
		}
		if account.Status != "active" {
			return nil, errors.New("account not active: " + account.Email)
		}
	}

	// Calculate total reactions from configs
	totalFromConfigs := 0
	for _, config := range req.Configs {
		totalFromConfigs += config.Count
	}

	if totalFromConfigs != req.TotalReactions {
		return nil, errors.New("sum of reaction counts must equal total reactions")
	}

	task := &model.Task{
		Name:             req.Name,
		PostID:           req.PostID,
		TotalReactions:   req.TotalReactions,
		Status:           "pending",
		Progress:         0,
		SuccessfulReactions: 0,
		FailedReactions:  0,
	}

	err = s.taskRepo.Create(ctx, task)
	if err != nil {
		return nil, err
	}

	// Save reaction configs
	configs := make([]*model.ReactionConfig, len(req.Configs))
	for i, config := range req.Configs {
		configs[i] = &model.ReactionConfig{
			TaskID:       task.ID,
			ReactionType: config.ReactionType,
			Percentage:   config.Percentage,
			Count:        config.Count,
		}
	}
	err = s.reactionRepo.CreateConfigs(ctx, configs)
	if err != nil {
		return nil, err
	}

	// Assign accounts to task
	err = s.taskRepo.AddTaskAccounts(ctx, task.ID, req.AccountIDs)
	if err != nil {
		return nil, err
	}

	task.Post = post
	task.Configs = configs

	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Configs, _ = s.reactionRepo.GetConfigsByTaskID(ctx, id)
	task.Accounts, _ = s.taskRepo.GetTaskAccounts(ctx, id)
	task.Post, _ = s.postRepo.GetByID(ctx, task.PostID)

	return task, nil
}

func (s *TaskService) GetTasks(ctx context.Context, page, limit int, status string) ([]*model.Task, int64, error) {
	return s.taskRepo.GetAll(ctx, page, limit, status)
}

func (s *TaskService) StartTask(ctx context.Context, id uuid.UUID) error {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if task.Status != "pending" && task.Status != "stopped" {
		return errors.New("task cannot be started in current status: " + task.Status)
	}

	now := time.Now()
	task.Status = "running"
	task.StartedAt = &now
	task.Progress = 0

	err = s.taskRepo.Update(ctx, task)
	if err != nil {
		return err
	}

	// Log task start
	s.taskRepo.CreateLog(ctx, &model.TaskLog{
		TaskID:  id,
		Level:   "info",
		Message: "Task started",
	})

	// Start reaction process in background
	go s.processReactions(task)

	return nil
}

func (s *TaskService) StopTask(ctx context.Context, id uuid.UUID) error {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if task.Status != "running" {
		return errors.New("task is not running")
	}

	task.Status = "stopped"
	err = s.taskRepo.Update(ctx, task)
	if err != nil {
		return err
	}

	s.taskRepo.CreateLog(ctx, &model.TaskLog{
		TaskID:  id,
		Level:   "warning",
		Message: "Task stopped by user",
	})

	return nil
}

func (s *TaskService) processReactions(task *model.Task) {
	// This would be implemented with actual Facebook automation
	// For now, we simulate the process
	
	ctx := context.Background()
	
	accounts, _ := s.taskRepo.GetTaskAccounts(ctx, task.ID)
	configs, _ := s.reactionRepo.GetConfigsByTaskID(ctx, task.ID)
	
	totalAccounts := len(accounts)
	if totalAccounts == 0 {
		s.taskRepo.CreateLog(ctx, &model.TaskLog{
			TaskID:  task.ID,
			Level:   "error",
			Message: "No accounts assigned to task",
		})
		s.taskRepo.UpdateStatus(ctx, task.ID, "failed")
		return
	}

	// Distribute reactions among accounts
	reactionsPerAccount := task.TotalReactions / totalAccounts
	remainder := task.TotalReactions % totalAccounts

	successful := 0
	failed := 0

	for i, account := range accounts {
		assigned := reactionsPerAccount
		if i < remainder {
			assigned++
		}

		account.AssignedReactions = assigned
		account.Status = "running"
		s.taskRepo.UpdateTaskAccount(ctx, account)

		s.taskRepo.CreateLog(ctx, &model.TaskLog{
			TaskID:    task.ID,
			AccountID: &account.AccountID,
			Level:     "info",
			Message:   "Account started processing reactions",
			Metadata:  map[string]interface{}{"assigned": assigned},
		})

		// Simulate reaction processing
		// In production, this would use browser automation to actually react
		account.SuccessfulReactions = assigned
		account.FailedReactions = 0
		account.Status = "completed"
		s.taskRepo.UpdateTaskAccount(ctx, account)

		successful += assigned

		s.taskRepo.CreateLog(ctx, &model.TaskLog{
			TaskID:    task.ID,
			AccountID: &account.AccountID,
			Level:     "success",
			Message:   "Account completed reactions",
			Metadata:  map[string]interface{}{"successful": assigned},
		})

		// Update progress
		progress := int(float64(i+1) / float64(totalAccounts) * 100)
		s.taskRepo.UpdateProgress(ctx, task.ID, progress, successful, failed)
	}

	// Complete task
	now := time.Now()
	task.Status = "completed"
	task.Progress = 100
	task.SuccessfulReactions = successful
	task.FailedReactions = failed
	task.CompletedAt = &now
	s.taskRepo.Update(ctx, task)

	s.taskRepo.CreateLog(ctx, &model.TaskLog{
		TaskID:  task.ID,
		Level:   "success",
		Message: "Task completed successfully",
		Metadata: map[string]interface{}{
			"successful": successful,
			"failed":     failed,
		},
	})
}

func (s *TaskService) GetTaskLogs(ctx context.Context, taskID uuid.UUID, page, limit int) ([]*model.TaskLog, int64, error) {
	return s.taskRepo.GetLogs(ctx, taskID, page, limit)
}