package handler

import (
	"net/http"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ReactionHandler struct {
	service  *service.ReactionService
	validate *validator.Validate
}

func NewReactionHandler(service *service.ReactionService) *ReactionHandler {
	return &ReactionHandler{
		service:  service,
		validate: validator.New(),
	}
}

func (h *ReactionHandler) CalculateDistribution(c *gin.Context) {
	var req model.CalculateDistributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.CalculateDistribution(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *ReactionHandler) ApplyReactions(c *gin.Context) {
	var req struct {
		TaskID  string                  `json:"task_id" binding:"required"`
		Configs []model.ReactionConfig `json:"configs" binding:"required,min=1,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse task ID
	// In production, you'd parse UUID here

	err := h.service.ApplyReactions(c.Request.Context(), nil, req.Configs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "reactions applied successfully"})
}