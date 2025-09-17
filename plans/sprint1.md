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
- [x] Initialize Go module with proper naming (`go mod init twitter-poc`)
- [x] Create directory structure following clean architecture:
  ```
  cmd/api/          # Application entry point
  internal/domain/  # Core entities and interfaces
  internal/repository/ # Data access layer
  internal/service/    # Business logic layer
  internal/handler/    # HTTP layer
  internal/utils/      # Core utilities
  ```
- [x] Set up `go.mod` and `go.sum` files
- [x] Create `.gitignore` file for Go projects
- [x] Add basic environment configuration handling

### Domain Layer Implementation
- [x] Define `Tweet` entity with required fields:
  - ID (string)
  - UserID (string) 
  - Content (string)
  - CreatedAt (time.Time)
- [x] Define `Follow` entity with required fields:
  - FollowerID (string)
  - FollowingID (string)
  - CreatedAt (time.Time)
- [x] Add domain validation methods to entities
- [x] Create domain errors for business rule violations

### Repository Interface Design
- [x] Create `TweetRepository` interface in `internal/domain/`:
  - `Create(tweet *Tweet) error`
  - `GetByID(id string) (*Tweet, error)`
  - `GetByUserIDs(userIDs []string, limit int) ([]*Tweet, error)`
  - `GetByUserID(userID string, limit int) ([]*Tweet, error)`
- [x] Create `FollowRepository` interface in `internal/domain/`:
  - `Follow(followerID, followingID string) error`
  - `Unfollow(followerID, followingID string) error`
  - `GetFollowing(userID string) ([]string, error)`
  - `GetFollowers(userID string) ([]string, error)`
  - `IsFollowing(followerID, followingID string) (bool, error)`
  - `GetFollowCount(userID string) (following int, followers int, err error)`

### Core Utilities & Helpers
- [x] Create ID generation utility (timestamp + random bytes)
- [x] Add timestamp utility functions
- [x] Create basic error types and error handling patterns
- [x] Set up logging infrastructure

### Code Quality Setup
- [x] Add Go formatting configuration
- [x] Set up basic linting rules
- [x] Create Makefile with common commands:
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

## Sprint Completion Summary
**Status: COMPLETED ✅**
**Completion Date:** September 17, 2025

### Key Deliverables Completed:
1. **Project Structure**: Clean architecture with proper Go module setup
2. **Domain Entities**: Tweet and Follow entities with validation
3. **Repository Interfaces**: TweetRepository and FollowRepository following SOLID principles
4. **Core Utilities**: ID generation, timestamp handling, logging, configuration
5. **Build System**: Makefile with build, test, format, lint commands
6. **Code Quality**: Proper Go conventions, documentation, and error handling

### Files Created:
- `go.mod` - Go module definition
- `.gitignore` - Git ignore patterns for Go
- `Makefile` - Build automation
- `cmd/api/main.go` - Application entry point
- `internal/domain/tweet.go` - Tweet entity with validation
- `internal/domain/follow.go` - Follow entity with validation
- `internal/domain/errors.go` - Domain-specific errors
- `internal/domain/repository.go` - Repository interfaces
- `internal/utils/id.go` - ID generation utilities
- `internal/utils/time.go` - Timestamp utilities
- `internal/utils/logger.go` - Logging infrastructure
- `internal/utils/config.go` - Configuration management

### Verification:
- ✅ Project builds successfully (`go build ./...`)
- ✅ Main binary runs without errors
- ✅ All acceptance criteria met
- ✅ Ready for Sprint 2 implementation