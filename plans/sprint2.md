# Sprint 2: Data Layer & Core Services

**Duration:** Week 2  
**Objective:** Implement in-memory data storage and core business services

## Sprint Goals
- Implement in-memory repositories
- Create core business services with validation logic
- Establish service layer patterns and dependency injection
- Implement ID generation and timestamp management

## Sprint Tasks

### In-Memory Repository Implementation
- [ ] Create `MemoryTweetRepository` struct in `internal/repository/memory/`:
  - `tweets map[string]*Tweet` for primary storage
  - `byUser map[string][]*Tweet` for user-based indexing
- [ ] Implement `TweetRepository` interface methods:
  - [ ] `Create()`: Add tweet to storage
  - [ ] `GetByID()`: Retrieve single tweet
  - [ ] `GetByUserIDs()`: Aggregate tweets from multiple users
  - [ ] `GetByUserID()`: Get user's tweets with pagination
- [ ] Create `MemoryFollowRepository` struct:
  - `following map[string]map[string]bool` for follower->following relationships
- [ ] Implement `FollowRepository` interface methods:
  - [ ] `Follow()`: Create follow relationship with duplicate prevention
  - [ ] `Unfollow()`: Remove follow relationship safely
  - [ ] `GetFollowing()`: Return list of followed user IDs
  - [ ] `IsFollowing()`: Check if follow relationship exists

### Tweet Service Implementation
- [ ] Create `TweetService` struct in `internal/service/`:
  - Depend on `TweetRepository` interface
  - Include ID generator and validator
- [ ] Implement tweet creation logic:
  - [ ] Validate content length (280 character limit)
  - [ ] Sanitize input content (trim whitespace)
  - [ ] Generate unique tweet ID
  - [ ] Set creation timestamp
  - [ ] Persist to repository
- [ ] Add content validation methods:
  - [ ] Check for empty content
  - [ ] Enforce character limits
  - [ ] Basic HTML/script sanitization

### Follow Service Implementation
- [ ] Create `FollowService` struct in `internal/service/`:
  - Depend on `FollowRepository` interface
- [ ] Implement follow logic:
  - [ ] Prevent self-following
  - [ ] Check for existing relationships
  - [ ] Handle follow creation with timestamp
- [ ] Implement unfollow logic:
  - [ ] Verify relationship exists before removal
  - [ ] Handle graceful failures for non-existent relationships
- [ ] Add relationship query methods:
  - [ ] Get following list for user
  - [ ] Check follow status between two users

### Timeline Service Implementation
- [ ] Create `TimelineService` struct in `internal/service/`:
  - Depend on both `TweetRepository` and `FollowRepository`
- [ ] Implement timeline generation:
  - [ ] Get user's following list
  - [ ] Retrieve tweets from all followed users
  - [ ] Sort tweets by creation timestamp (newest first)
  - [ ] Apply pagination limit (default: 100)
- [ ] Add timeline filtering options:
  - [ ] Support custom limits
  - [ ] Handle empty following lists gracefully

### Service Dependencies & DI
- [ ] Create service constructors with dependency injection:
  - [ ] `NewTweetService(repo TweetRepository) *TweetService`
  - [ ] `NewFollowService(repo FollowRepository) *FollowService`
  - [ ] `NewTimelineService(tweetRepo TweetRepository, followRepo FollowRepository) *TimelineService`
- [ ] Add service interfaces for testing:
  - [ ] `TweetServiceInterface`
  - [ ] `FollowServiceInterface` 
  - [ ] `TimelineServiceInterface`

### ID Generation & Utilities
- [ ] Implement ID generation:
  - [ ] Use UUID v4 for tweet IDs
  - [ ] Add ID validation utility
- [ ] Create timestamp utilities:
  - [ ] Consistent time format (RFC3339)
  - [ ] Timezone handling (UTC)
- [ ] Add data validation helpers:
  - [ ] String sanitization
  - [ ] Length validation
  - [ ] Required field validation

### Performance
- [ ] Optimize memory repository operations:
  - [ ] Pre-sort user tweet slices for performance
- [ ] Add basic performance monitoring:
  - [ ] Log operation durations
  - [ ] Track memory usage patterns

## Acceptance Criteria
- ✅ All repository implementations work correctly
- ✅ Services enforce business rules correctly
- ✅ Tweet character limit (280) is enforced
- ✅ Self-following is prevented
- ✅ Timeline aggregates tweets from followed users only
- ✅ All services use dependency injection
- ✅ Data persists correctly in memory structures
- ✅ Operations complete successfully

## Dependencies & Blockers
- **Requires:** Sprint 1 completion (domain entities and interfaces)
- **Blockers:** None identified

## Estimated Effort
- **Total:** 4-5 days
- Memory repositories: 2 days
- Core services: 2 days
- ID generation & utilities: 0.5 day
- Performance optimization: 0.5 day

## Sprint Review Notes
- Focus on simple, working implementations
- Keep services thin - business logic only
- Ensure proper error propagation from repository layer
- Test basic functionality manually
- Memory usage should be reasonable for POC scale