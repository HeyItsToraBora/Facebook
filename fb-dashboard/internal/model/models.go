package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Account struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email" validate:"required,email"`
	Password     string    `json:"-" validate:"required,min=6"`
	UserAgent    string    `json:"user_agent"`
	Proxy        string    `json:"proxy"`
	Cookies      pgtype.JSONB `json:"cookies"`
	Status       string    `json:"status" validate:"oneof=active inactive blocked error"`
	LastLogin    *time.Time `json:"last_login"`
	LoginCount   int       `json:"login_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateAccountRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=6"`
	UserAgent string `json:"user_agent"`
	Proxy     string `json:"proxy"`
}

type UpdateAccountRequest struct {
	Email     string `json:"email" validate:"omitempty,email"`
	UserAgent string `json:"user_agent"`
	Proxy     string `json:"proxy"`
	Status    string `json:"status" validate:"omitempty,oneof=active inactive blocked error"`
}

type Page struct {
	ID              uuid.UUID `json:"id"`
	PageID          string    `json:"page_id" validate:"required"`
	Name            string    `json:"name" validate:"required"`
	URL             string    `json:"url" validate:"required,url"`
	AccessToken     string    `json:"access_token"`
	Category        string    `json:"category"`
	FollowersCount  int64     `json:"followers_count"`
	IsVerified      bool      `json:"is_verified"`
	Status          string    `json:"status" validate:"oneof=active inactive error"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreatePageRequest struct {
	PageID      string `json:"page_id" validate:"required"`
	Name        string `json:"name" validate:"required"`
	URL         string `json:"url" validate:"required,url"`
	AccessToken string `json:"access_token"`
	Category    string `json:"category"`
}

type Post struct {
	ID             uuid.UUID `json:"id"`
	PostID         string    `json:"post_id" validate:"required"`
	PageID         uuid.UUID `json:"page_id"`
	Message        string    `json:"message"`
	Story          string    `json:"story"`
	Type           string    `json:"type"`
	PermalinkURL   string    `json:"permalink_url"`
	ReactionsCount ReactionCount `json:"reactions_count"`
	CommentsCount  int       `json:"comments_count"`
	SharesCount    int       `json:"shares_count"`
	CreatedTime    time.Time `json:"created_time"`
	FetchedAt      time.Time `json:"fetched_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ReactionCount struct {
	Like  int `json:"like"`
	Love  int `json:"love"`
	Care  int `json:"care"`
	Haha  int `json:"haha"`
	Wow   int `json:"wow"`
	Sad   int `json:"sad"`
	Angry int `json:"angry"`
	Total int `json:"total"`
}

type ReactionType string

const (
	ReactionLike ReactionType = "like"
	ReactionLove ReactionType = "love"
	ReactionCare ReactionType = "care"
	ReactionHaha ReactionType = "haha"
	ReactionWow  ReactionType = "wow"
	ReactionSad  ReactionType = "sad"
	ReactionAngry ReactionType = "angry"
)

var AllReactionTypes = []ReactionType{
	ReactionLike, ReactionLove, ReactionCare, ReactionHaha, ReactionWow, ReactionSad, ReactionAngry,
}

type ReactionConfig struct {
	ID            uuid.UUID    `json:"id"`
	TaskID        uuid.UUID    `json:"task_id"`
	ReactionType  ReactionType `json:"reaction_type" validate:"required"`
	Percentage    float64      `json:"percentage" validate:"required,min=0,max=100"`
	Count         int          `json:"count" validate:"required,min=0"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

type ReactionConfigRequest struct {
	ReactionType ReactionType `json:"reaction_type" validate:"required"`
	Percentage   float64      `json:"percentage" validate:"required,min=0,max=100"`
	Count        int          `json:"count" validate:"required,min=0"`
}

type CalculateDistributionRequest struct {
	TotalReactions int                    `json:"total_reactions" validate:"required,min=1"`
	Configs        []ReactionConfigRequest `json:"configs" validate:"required,min=1,dive"`
}

type CalculateDistributionResponse struct {
	Configs []ReactionConfig `json:"configs"`
	Total   int              `json:"total"`
}

type Task struct {
	ID                   uuid.UUID `json:"id"`
	Name                 string    `json:"name" validate:"required"`
	PostID               uuid.UUID `json:"post_id" validate:"required"`
	TotalReactions       int       `json:"total_reactions" validate:"required,min=1"`
	Status               string    `json:"status" validate:"oneof=pending running completed failed stopped"`
	Progress             int       `json:"progress"`
	SuccessfulReactions  int       `json:"successful_reactions"`
	FailedReactions      int       `json:"failed_reactions"`
	StartedAt            *time.Time `json:"started_at"`
	CompletedAt          *time.Time `json:"completed_at"`
	ErrorMessage         string    `json:"error_message"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
	
	// Relations
	Post        *Post              `json:"post,omitempty"`
	Configs     []ReactionConfig   `json:"configs,omitempty"`
	Accounts    []TaskAccount      `json:"accounts,omitempty"`
}

type CreateTaskRequest struct {
	Name           string                 `json:"name" validate:"required"`
	PostID         uuid.UUID              `json:"post_id" validate:"required"`
	TotalReactions int                    `json:"total_reactions" validate:"required,min=1"`
	Configs        []ReactionConfigRequest `json:"configs" validate:"required,min=1,dive"`
	AccountIDs     []uuid.UUID            `json:"account_ids" validate:"required,min=1,dive"`
}

type TaskAccount struct {
	ID                  uuid.UUID `json:"id"`
	TaskID              uuid.UUID `json:"task_id"`
	AccountID           uuid.UUID `json:"account_id"`
	AssignedReactions   int       `json:"assigned_reactions"`
	SuccessfulReactions int       `json:"successful_reactions"`
	FailedReactions     int       `json:"failed_reactions"`
	Status              string    `json:"status" validate:"oneof=pending running completed failed"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	
	Account *Account `json:"account,omitempty"`
}

type TaskLog struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	AccountID *uuid.UUID `json:"account_id"`
	Level     string    `json:"level" validate:"oneof=info warning error success"`
	Message   string    `json:"message"`
	Metadata  pgtype.JSONB `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
}

type DashboardStats struct {
	TotalAccounts      int `json:"total_accounts"`
	ActiveAccounts     int `json:"active_accounts"`
	TotalPages         int `json:"total_pages"`
	TotalPosts         int `json:"total_posts"`
	TotalTasks         int `json:"total_tasks"`
	RunningTasks       int `json:"running_tasks"`
	CompletedTasks     int `json:"completed_tasks"`
	TotalReactionsDone int64 `json:"total_reactions_done"`
}

type PaginationParams struct {
	Page  int `form:"page,default=1" validate:"min=1"`
	Limit int `form:"limit,default=20" validate:"min=1,max=100"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}