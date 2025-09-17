package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"twitter-poc/internal/handler"
	"twitter-poc/internal/repository/memory"
	"twitter-poc/internal/service"
	"twitter-poc/internal/utils"
)

func main() {
	// Load configuration
	config := utils.LoadConfig()
	
	// Initialize logger
	logger := utils.NewDefaultLogger()
	
	// Initialize performance monitor
	perfMonitor := utils.NewPerformanceMonitor(logger)
	
	logger.Info("Starting Twitter POC API server...")
	logger.Info("Port: %s", config.Port)
	logger.Info("Environment: %s", config.Environment)
	logger.Info("Log Level: %s", config.LogLevel)
	
	// Initialize repositories
	logger.Info("Initializing repositories...")
	tweetRepo := memory.NewMemoryTweetRepository(logger)
	followRepo := memory.NewMemoryFollowRepository(logger)
	
	repositories := service.NewRepositoryManager(tweetRepo, followRepo)
	logger.Info("Repositories initialized successfully")
	
	// Initialize services with dependency injection
	logger.Info("Initializing services...")
	serviceFactory := service.NewServiceFactory(repositories)
	services := serviceFactory.CreateAllServices(logger)
	
	logger.Info("Services initialized successfully")
	logger.Info("- Tweet Service: %T", services.TweetService)
	logger.Info("- Follow Service: %T", services.FollowService)
	logger.Info("- Timeline Service: %T", services.TimelineService)
	
	// Log initial performance stats
	perfMonitor.LogStats()
	
	// Demonstrate basic functionality
	demonstrateSystemFunctionality(services, logger)
	
	// Initialize HTTP router
	logger.Info("Initializing HTTP router...")
	router := handler.NewRouter(services, logger)
	
	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("HTTP server starting on port %s", config.Port)
		serverErrors <- server.ListenAndServe()
	}()
	
	// Wait for interrupt signal to gracefully shutdown the server
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	
	select {
	case err := <-serverErrors:
		logger.Error("Server error: %v", err)
	case sig := <-shutdown:
		logger.Info("Received signal %v, starting graceful shutdown...", sig)
		
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("Graceful shutdown failed: %v", err)
			server.Close()
		}
		
		logger.Info("Server stopped")
	}
}

// demonstrateSystemFunctionality shows that all services work correctly
func demonstrateSystemFunctionality(services *service.ServiceManager, logger *utils.Logger) {
	logger.Info("=== Demonstrating System Functionality ===")
	
	// Create some test users
	user1 := "user_test_1"
	user2 := "user_test_2"
	user3 := "user_test_3"
	
	// Create some tweets
	logger.Info("Creating test tweets...")
	tweet1, err := services.TweetService.CreateTweet(user1, "Hello Twitter! This is my first tweet.")
	if err != nil {
		logger.Error("Failed to create tweet 1: %v", err)
		return
	}
	logger.Info("Created tweet: %s", tweet1.ID)
	
	tweet2, err := services.TweetService.CreateTweet(user2, "Building a Twitter clone in Go is fun!")
	if err != nil {
		logger.Error("Failed to create tweet 2: %v", err)
		return
	}
	logger.Info("Created tweet: %s", tweet2.ID)
	
	tweet3, err := services.TweetService.CreateTweet(user3, "Sprint 2 is almost complete!")
	if err != nil {
		logger.Error("Failed to create tweet 3: %v", err)
		return
	}
	logger.Info("Created tweet: %s", tweet3.ID)
	
	// Test follow relationships
	logger.Info("Testing follow relationships...")
	err = services.FollowService.FollowUser(user1, user2)
	if err != nil {
		logger.Error("Failed to create follow relationship: %v", err)
		return
	}
	logger.Info("User %s now follows %s", user1, user2)
	
	err = services.FollowService.FollowUser(user1, user3)
	if err != nil {
		logger.Error("Failed to create follow relationship: %v", err)
		return
	}
	logger.Info("User %s now follows %s", user1, user3)
	
	// Test timeline generation
	logger.Info("Generating timeline for user %s...", user1)
	timeline, err := services.TimelineService.GetTimeline(user1, 10)
	if err != nil {
		logger.Error("Failed to generate timeline: %v", err)
		return
	}
	logger.Info("Timeline contains %d tweets", len(timeline))
	
	for i, tweet := range timeline {
		content := tweet.Content
		if len(content) > 50 {
			content = content[:50] + "..."
		}
		logger.Info("Timeline[%d]: %s - %s", i+1, tweet.UserID, content)
	}
	
	// Test follow stats
	following, followers, err := services.FollowService.GetFollowStats(user1)
	if err != nil {
		logger.Error("Failed to get follow stats: %v", err)
		return
	}
	logger.Info("User %s: following %d, followers %d", user1, following, followers)
	
	// Test user timeline
	userTweets, err := services.TimelineService.GetUserTimeline(user2, 10)
	if err != nil {
		logger.Error("Failed to get user timeline: %v", err)
		return
	}
	logger.Info("User %s has %d tweets", user2, len(userTweets))
	
	logger.Info("=== System demonstration complete ===")
}