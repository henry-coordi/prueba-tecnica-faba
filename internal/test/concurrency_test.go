package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
	"twitter-poc/internal/domain"
	"twitter-poc/internal/repository/memory"
	"twitter-poc/internal/service"
	"twitter-poc/internal/utils"
)

// TestConcurrentTweetCreation tests thread safety of tweet creation
func TestConcurrentTweetCreation(t *testing.T) {
	logger := utils.NewDefaultLogger()
	tweetRepo := memory.NewMemoryTweetRepository(logger)
	followRepo := memory.NewMemoryFollowRepository(logger)
	
	repositories := service.NewRepositoryManager(tweetRepo, followRepo)
	serviceFactory := service.NewServiceFactory(repositories)
	services := serviceFactory.CreateAllServices(logger)
	
	const numGoroutines = 100
	const tweetsPerGoroutine = 10
	
	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	
	startTime := time.Now()
	
	// Launch concurrent tweet creation goroutines
	for i := 0; i < numGoroutines; i++ {
		go func(workerID int) {
			defer wg.Done()
			userID := fmt.Sprintf("user_%d", workerID)
			
			for j := 0; j < tweetsPerGoroutine; j++ {
				content := fmt.Sprintf("Tweet %d from worker %d", j, workerID)
				_, err := services.TweetService.CreateTweet(userID, content)
				if err != nil {
					t.Errorf("Worker %d failed to create tweet %d: %v", workerID, j, err)
					return
				}
			}
		}(i)
	}
	
	wg.Wait()
	duration := time.Since(startTime)
	
	// Verify total tweet count
	expectedTweets := numGoroutines * tweetsPerGoroutine
	actualTweets := tweetRepo.GetTweetCount()
	
	if actualTweets != expectedTweets {
		t.Errorf("Expected %d tweets, got %d", expectedTweets, actualTweets)
	}
	
	t.Logf("Created %d tweets with %d concurrent goroutines in %v", 
		actualTweets, numGoroutines, duration)
}

// TestConcurrentFollowOperations tests thread safety of follow operations
func TestConcurrentFollowOperations(t *testing.T) {
	logger := utils.NewDefaultLogger()
	tweetRepo := memory.NewMemoryTweetRepository(logger)
	followRepo := memory.NewMemoryFollowRepository(logger)
	
	repositories := service.NewRepositoryManager(tweetRepo, followRepo)
	serviceFactory := service.NewServiceFactory(repositories)
	services := serviceFactory.CreateAllServices(logger)
	
	const numUsers = 50
	const followsPerUser = 20
	
	var wg sync.WaitGroup
	wg.Add(numUsers)
	
	startTime := time.Now()
	
	// Launch concurrent follow operation goroutines
	for i := 0; i < numUsers; i++ {
		go func(userID int) {
			defer wg.Done()
			followerID := fmt.Sprintf("user_%d", userID)
			
			for j := 0; j < followsPerUser; j++ {
				// Follow different users
				followingID := fmt.Sprintf("target_user_%d", (userID+j)%100)
				
				// Skip self-follow attempts
				if followerID == followingID {
					continue
				}
				
				err := services.FollowService.FollowUser(followerID, followingID)
				if err != nil && err != domain.ErrAlreadyFollowing {
					t.Errorf("Worker %d failed to follow user %s: %v", userID, followingID, err)
					return
				}
			}
		}(i)
	}
	
	wg.Wait()
	duration := time.Since(startTime)
	
	// Verify some follow relationships exist
	totalRelationships := followRepo.GetAllFollowRelationships()
	
	if totalRelationships == 0 {
		t.Error("No follow relationships were created")
	}
	
	t.Logf("Created %d follow relationships with %d concurrent goroutines in %v", 
		totalRelationships, numUsers, duration)
}

// TestConcurrentTimelineGeneration tests thread safety of timeline operations
func TestConcurrentTimelineGeneration(t *testing.T) {
	logger := utils.NewDefaultLogger()
	tweetRepo := memory.NewMemoryTweetRepository(logger)
	followRepo := memory.NewMemoryFollowRepository(logger)
	
	repositories := service.NewRepositoryManager(tweetRepo, followRepo)
	serviceFactory := service.NewServiceFactory(repositories)
	services := serviceFactory.CreateAllServices(logger)
	
	// Setup test data
	mainUser := "timeline_user"
	
	// Create some users and tweets
	for i := 0; i < 10; i++ {
		userID := fmt.Sprintf("content_user_%d", i)
		
		// Create tweets for each user
		for j := 0; j < 5; j++ {
			content := fmt.Sprintf("Tweet %d from user %d", j, i)
			_, err := services.TweetService.CreateTweet(userID, content)
			if err != nil {
				t.Fatalf("Failed to create test tweet: %v", err)
			}
		}
		
		// Make main user follow this user
		err := services.FollowService.FollowUser(mainUser, userID)
		if err != nil {
			t.Fatalf("Failed to create follow relationship: %v", err)
		}
	}
	
	const numGoroutines = 50
	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	
	startTime := time.Now()
	
	// Launch concurrent timeline generation goroutines
	for i := 0; i < numGoroutines; i++ {
		go func(workerID int) {
			defer wg.Done()
			
			timeline, err := services.TimelineService.GetTimeline(mainUser, 20)
			if err != nil {
				t.Errorf("Worker %d failed to get timeline: %v", workerID, err)
				return
			}
			
			if len(timeline) == 0 {
				t.Errorf("Worker %d got empty timeline", workerID)
			}
		}(i)
	}
	
	wg.Wait()
	duration := time.Since(startTime)
	
	t.Logf("Generated %d timelines concurrently in %v", numGoroutines, duration)
}

// BenchmarkTweetCreation benchmarks tweet creation performance
func BenchmarkTweetCreation(b *testing.B) {
	logger := utils.NewDefaultLogger()
	tweetRepo := memory.NewMemoryTweetRepository(logger)
	followRepo := memory.NewMemoryFollowRepository(logger)
	
	repositories := service.NewRepositoryManager(tweetRepo, followRepo)
	serviceFactory := service.NewServiceFactory(repositories)
	services := serviceFactory.CreateAllServices(logger)
	
	userID := "benchmark_user"
	content := "This is a benchmark tweet to test performance"
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := services.TweetService.CreateTweet(userID, content)
		if err != nil {
			b.Fatalf("Failed to create tweet: %v", err)
		}
	}
}

// BenchmarkTimelineGeneration benchmarks timeline generation performance
func BenchmarkTimelineGeneration(b *testing.B) {
	logger := utils.NewDefaultLogger()
	tweetRepo := memory.NewMemoryTweetRepository(logger)
	followRepo := memory.NewMemoryFollowRepository(logger)
	
	repositories := service.NewRepositoryManager(tweetRepo, followRepo)
	serviceFactory := service.NewServiceFactory(repositories)
	services := serviceFactory.CreateAllServices(logger)
	
	// Setup test data
	mainUser := "benchmark_timeline_user"
	
	// Create users, tweets, and follows
	for i := 0; i < 100; i++ {
		userID := fmt.Sprintf("bench_user_%d", i)
		
		// Create tweets
		for j := 0; j < 10; j++ {
			content := fmt.Sprintf("Benchmark tweet %d from user %d", j, i)
			_, err := services.TweetService.CreateTweet(userID, content)
			if err != nil {
				b.Fatalf("Failed to create test tweet: %v", err)
			}
		}
		
		// Create follow relationship
		err := services.FollowService.FollowUser(mainUser, userID)
		if err != nil {
			b.Fatalf("Failed to create follow relationship: %v", err)
		}
	}
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_, err := services.TimelineService.GetTimeline(mainUser, 50)
		if err != nil {
			b.Fatalf("Failed to generate timeline: %v", err)
		}
	}
}