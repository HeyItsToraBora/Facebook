package service

import (
	"context"
	"math"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/repository"

	"github.com/google/uuid"
)

type ReactionService struct {
	repo *repository.ReactionRepository
}

func NewReactionService(repo *repository.ReactionRepository) *ReactionService {
	return &ReactionService{repo: repo}
}

func (s *ReactionService) CalculateDistribution(ctx context.Context, req *model.CalculateDistributionRequest) (*model.CalculateDistributionResponse, error) {
	totalPercentage := 0.0
	for _, config := range req.Configs {
		totalPercentage += config.Percentage
	}

	if totalPercentage == 0 {
		// Equal distribution
		equalPercentage := 100.0 / float64(len(req.Configs))
		for i := range req.Configs {
			req.Configs[i].Percentage = equalPercentage
		}
		totalPercentage = 100.0
	}

	// Normalize percentages to sum to 100
	if math.Abs(totalPercentage-100.0) > 0.01 {
		factor := 100.0 / totalPercentage
		for i := range req.Configs {
			req.Configs[i].Percentage = req.Configs[i].Percentage * factor
		}
	}

	// Calculate counts based on percentages
	var configs []*model.ReactionConfig
	remainingTotal := req.TotalReactions
	
	for i, config := range req.Configs {
		count := int(math.Round(float64(req.TotalReactions) * config.Percentage / 100.0))
		
		// Adjust last item to match total exactly
		if i == len(req.Configs)-1 {
			count = remainingTotal
		}
		
		if count < 0 {
			count = 0
		}
		
		if count > remainingTotal {
			count = remainingTotal
		}
		
		remainingTotal -= count
		
		reactConfig := &model.ReactionConfig{
			TaskID:       uuid.Nil, // Will be set when task is created
			ReactionType: config.ReactionType,
			Percentage:   config.Percentage,
			Count:        count,
		}
		configs = append(configs, reactConfig)
	}

	return &model.CalculateDistributionResponse{
		Configs: configs,
		Total:   req.TotalReactions,
	}, nil
}

func (s *ReactionService) SaveConfigs(ctx context.Context, taskID uuid.UUID, configs []*model.ReactionConfig) error {
	for _, config := range configs {
		config.TaskID = taskID
	}
	return s.repo.CreateConfigs(ctx, configs)
}

func (s *ReactionService) GetConfigs(ctx context.Context, taskID uuid.UUID) ([]*model.ReactionConfig, error) {
	return s.repo.GetConfigsByTaskID(ctx, taskID)
}

func (s *ReactionService) UpdateConfig(ctx context.Context, config *model.ReactionConfig) error {
	return s.repo.UpdateConfig(ctx, config)
}

func (s *ReactionService) ApplyReactions(ctx context.Context, taskID uuid.UUID, configs []*model.ReactionConfig) error {
	// Delete existing configs and create new ones
	err := s.repo.DeleteConfigsByTaskID(ctx, taskID)
	if err != nil {
		return err
	}
	
	for _, config := range configs {
		config.TaskID = taskID
	}
	
	return s.repo.CreateConfigs(ctx, configs)
}