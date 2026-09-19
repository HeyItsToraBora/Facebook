package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fb-dashboard/internal/database"
	"fb-dashboard/internal/handler"
	"fb-dashboard/internal/repository"
	"fb-dashboard/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db, err := database.NewConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	accountRepo := repository.NewAccountRepository(db)
	pageRepo := repository.NewPageRepository(db)
	postRepo := repository.NewPostRepository(db)
	reactionRepo := repository.NewReactionRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// Initialize services
	accountService := service.NewAccountService(accountRepo)
	pageService := service.NewPageService(pageRepo)
	postService := service.NewPostService(postRepo)
	reactionService := service.NewReactionService(reactionRepo)
	taskService := service.NewTaskService(taskRepo, accountRepo, postRepo, reactionRepo)

	// Initialize handlers
	accountHandler := handler.NewAccountHandler(accountService)
	pageHandler := handler.NewPageHandler(pageService)
	postHandler := handler.NewPostHandler(postService)
	reactionHandler := handler.NewReactionHandler(reactionService)
	taskHandler := handler.NewTaskHandler(taskService)

	// Setup router
	router := gin.Default()
	router.LoadHTMLGlob("frontend/*.html")
	router.Static("/static", "./frontend")

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API routes
	api := router.Group("/api")
	{
		// Account routes
		accounts := api.Group("/accounts")
		{
			accounts.POST("", accountHandler.CreateAccount)
			accounts.GET("", accountHandler.GetAccounts)
			accounts.GET("/:id", accountHandler.GetAccount)
			accounts.PUT("/:id", accountHandler.UpdateAccount)
			accounts.DELETE("/:id", accountHandler.DeleteAccount)
			accounts.POST("/:id/validate", accountHandler.ValidateAccount)
		}

		// Page routes
		pages := api.Group("/pages")
		{
			pages.POST("", pageHandler.CreatePage)
			pages.GET("", pageHandler.GetPages)
			pages.GET("/:id", pageHandler.GetPage)
			pages.POST("/:id/fetch-posts", pageHandler.FetchPosts)
			pages.DELETE("/:id", pageHandler.DeletePage)
		}

		// Post routes
		posts := api.Group("/posts")
		{
			posts.GET("", postHandler.GetPosts)
			posts.GET("/:id", postHandler.GetPost)
			posts.GET("/page/:pageId", postHandler.GetPostsByPage)
		}

		// Reaction routes
		reactions := api.Group("/reactions")
		{
			reactions.POST("/calculate", reactionHandler.CalculateDistribution)
			reactions.POST("/apply", reactionHandler.ApplyReactions)
		}

		// Task routes
		tasks := api.Group("/tasks")
		{
			tasks.POST("", taskHandler.CreateTask)
			tasks.GET("", taskHandler.GetTasks)
			tasks.GET("/:id", taskHandler.GetTask)
			tasks.POST("/:id/start", taskHandler.StartTask)
			tasks.POST("/:id/stop", taskHandler.StopTask)
			tasks.GET("/:id/logs", taskHandler.GetTaskLogs)
		}

		// Dashboard stats
		api.GET("/dashboard/stats", handler.NewDashboardHandler(accountService, pageService, postService, taskService).GetStats)
	}

	// Frontend routes
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// Start server
	srv := &http.Server{
		Addr:    ":" + getEnv("PORT", "8080"),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on port %s", getEnv("PORT", "8080"))

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	log.Println("Server exited")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}