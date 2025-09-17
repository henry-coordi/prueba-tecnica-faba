# Sprint 1: Foundation & Core Domain

**Duration:** Week 1  
**Objective:** Establish project foundation with clean architecture and define core domain models

## Sprint Goals
- Set up Go project with proper module structure
- Define core domain entities following SOLID principles
- Create repository interfaces for data abstraction
- Establish clean architecture pattern with clear layer separation

## Sprint Tasks

### Project Setup & Infrastructure
- [ ] Initialize Go module with proper naming (`go mod init twitter-poc`)
- [ ] Create directory structure following clean architecture:
  ```
  cmd/api/          # Application entry point
  internal/domain/  # Core entities and interfaces
  internal/repository/ # Data access layer
  internal/service/    # Business logic layer
  internal/handler/    # HTTP layer
  ```
- [ ] Set up `go.mod` and `go.sum` files
- [ ] Create `.gitignore` file for Go projects
- [ ] Add basic environment configuration handling

### Domain Layer Implementation
- [ ] Define `Tweet` entity with required fields:
  - ID (string)
  - UserID (string) 
  - Content (string)
  - CreatedAt (time.Time)
- [ ] Define `Follow` entity with required fields:
  - FollowerID (string)
  - FollowingID (string)
  - CreatedAt (time.Time)
- [ ] Add domain validation methods to entities
- [ ] Create domain errors for business rule violations

### Repository Interface Design
- [ ] Create `TweetRepository` interface in `internal/domain/`:
  - `Create(tweet *Tweet) error`
  - `GetByID(id string) (*Tweet, error)`
  - `GetByUserIDs(userIDs []string, limit int) ([]*Tweet, error)`
  - `GetByUserID(userID string, limit int) ([]*Tweet, error)`
- [ ] Create `FollowRepository` interface in `internal/domain/`:
  - `Follow(followerID, followingID string) error`
  - `Unfollow(followerID, followingID string) error`
  - `GetFollowing(userID string) ([]string, error)`
  - `IsFollowing(followerID, followingID string) (bool, error)`

### Core Utilities & Helpers
- [ ] Create ID generation utility (UUID or similar)
- [ ] Add timestamp utility functions
- [ ] Create basic error types and error handling patterns
- [ ] Set up logging infrastructure

### Code Quality Setup
- [ ] Add Go formatting configuration
- [ ] Set up basic linting rules
- [ ] Create Makefile with common commands:
  - `make build`
  - `make test`
  - `make fmt`
  - `make lint`

## Acceptance Criteria
- ✅ Go module is properly initialized and structured
- ✅ Domain entities are defined with proper validation
- ✅ Repository interfaces follow dependency inversion principle
- ✅ Code follows Go best practices and conventions
- ✅ All types are properly documented with Go comments
- ✅ Project builds without errors (`go build ./...`)

## Dependencies & Blockers
- **None** - This sprint establishes the foundation

## Estimated Effort
- **Total:** 2-3 days
- Project setup: 0.5 day
- Domain entities: 1 day
- Repository interfaces: 1 day
- Utilities & quality setup: 0.5 day

## Sprint Review Notes
- Focus on getting the architecture right rather than features
- Keep interfaces minimal and focused
- Ensure domain layer has no external dependencies
- All interfaces should be testable and mockable