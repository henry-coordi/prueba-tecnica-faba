package service

import (
	"twitter-poc/internal/domain"
	"twitter-poc/internal/utils"
)

// ServiceManager aggregates all service interfaces for dependency injection
type ServiceManager struct {
	TweetService    TweetServiceInterface
	FollowService   FollowServiceInterface
	TimelineService TimelineServiceInterface
}

// NewServiceManager creates a new service manager with all services
func NewServiceManager(
	tweetService TweetServiceInterface,
	followService FollowServiceInterface,
	timelineService TimelineServiceInterface,
) *ServiceManager {
	return &ServiceManager{
		TweetService:    tweetService,
		FollowService:   followService,
		TimelineService: timelineService,
	}
}

// TweetServiceInterface is already defined in tweet_service.go
// Repeated here for clarity and documentation

// TweetServiceInterface defines the interface for tweet business operations
// type TweetServiceInterface interface {
// 	CreateTweet(userID, content string) (*domain.Tweet, error)
// 	GetTweet(tweetID string) (*domain.Tweet, error)
// 	GetUserTweets(userID string, limit int) ([]*domain.Tweet, error)
// }

// FollowServiceInterface is already defined in follow_service.go
// Repeated here for clarity and documentation

// FollowServiceInterface defines the interface for follow business operations
// type FollowServiceInterface interface {
// 	FollowUser(followerID, followingID string) error
// 	UnfollowUser(followerID, followingID string) error
// 	GetFollowing(userID string) ([]string, error)
// 	GetFollowers(userID string) ([]string, error)
// 	IsFollowing(followerID, followingID string) (bool, error)
// 	GetFollowStats(userID string) (following int, followers int, error)
// }

// TimelineServiceInterface is already defined in timeline_service.go
// Repeated here for clarity and documentation

// TimelineServiceInterface defines the interface for timeline business operations
// type TimelineServiceInterface interface {
// 	GetTimeline(userID string, limit int) ([]*domain.Tweet, error)
// 	GetUserTimeline(userID string, limit int) ([]*domain.Tweet, error)
// }

// RepositoryManager aggregates all repository interfaces for dependency injection
type RepositoryManager struct {
	TweetRepository  domain.TweetRepository
	FollowRepository domain.FollowRepository
}

// NewRepositoryManager creates a new repository manager with all repositories
func NewRepositoryManager(
	tweetRepo domain.TweetRepository,
	followRepo domain.FollowRepository,
) *RepositoryManager {
	return &RepositoryManager{
		TweetRepository:  tweetRepo,
		FollowRepository: followRepo,
	}
}

// ServiceFactory provides factory methods for creating services with proper dependencies
type ServiceFactory struct {
	repositories *RepositoryManager
}

// NewServiceFactory creates a new service factory
func NewServiceFactory(repositories *RepositoryManager) *ServiceFactory {
	return &ServiceFactory{
		repositories: repositories,
	}
}

// CreateTweetService creates a tweet service with injected dependencies
func (f *ServiceFactory) CreateTweetService(logger interface{}) TweetServiceInterface {
	// Type assertion for logger - in a real system you might use a logger interface
	return NewTweetService(f.repositories.TweetRepository, logger.(*utils.Logger))
}

// CreateFollowService creates a follow service with injected dependencies
func (f *ServiceFactory) CreateFollowService(logger interface{}) FollowServiceInterface {
	return NewFollowService(f.repositories.FollowRepository, logger.(*utils.Logger))
}

// CreateTimelineService creates a timeline service with injected dependencies
func (f *ServiceFactory) CreateTimelineService(logger interface{}) TimelineServiceInterface {
	return NewTimelineService(
		f.repositories.TweetRepository,
		f.repositories.FollowRepository,
		logger.(*utils.Logger),
	)
}

// CreateAllServices creates all services with proper dependency injection
func (f *ServiceFactory) CreateAllServices(logger interface{}) *ServiceManager {
	return NewServiceManager(
		f.CreateTweetService(logger),
		f.CreateFollowService(logger),
		f.CreateTimelineService(logger),
	)
}