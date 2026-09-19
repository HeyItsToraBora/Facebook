package handler

import (
	"net/http"

	"fb-dashboard/internal/model"
	"fb-dashboard/internal/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	accountService *service.AccountService
	pageService    *service.PageService
	postService    *service.PostService
	taskService    *service.TaskService
}

func NewDashboardHandler(
	accountService *service.AccountService,
	pageService *service.PageService,
	postService *service.PostService,
	taskService *service.TaskService,
) *DashboardHandler {
	return &DashboardHandler{
		accountService: accountService,
		pageService:    pageService,
		postService:    postService,
		taskService:    taskService,
	}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	ctx := c.Request.Context()

	totalAccounts, _ := h.accountService.CountByStatus(ctx, "")
	activeAccounts, _ := h.accountService.CountByStatus(ctx, "active")
	totalPages, _ := h.pageService.Count(ctx)
	
	tasks, _, _ := h.taskService.GetTasks(ctx, 1, 1000, "")
	runningTasks := 0
	completedTasks := 0
	totalReactionsDone := int64(0)
	
	for _, task := range tasks {
		if task.Status == "running" {
			runningTasks++
		}
		if task.Status == "completed" {
			completedTasks++
		}
		totalReactionsDone += int64(task.SuccessfulReactions)
	}

	// Get total posts count (simplified)
	// In production, you'd add a Count method to PostService
	totalPosts := int64(0)

	stats := model.DashboardStats{
		TotalAccounts:      int(totalAccounts),
		ActiveAccounts:     int(activeAccounts),
		TotalPages:         int(totalPages),
		TotalPosts:         int(totalPosts),
		TotalTasks:         len(tasks),
		RunningTasks:       runningTasks,
		CompletedTasks:     completedTasks,
		TotalReactionsDone: totalReactionsDone,
	}

	c.JSON(http.StatusOK, stats)
}