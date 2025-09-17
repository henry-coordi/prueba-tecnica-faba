# Twitter Clone POC - Architecture Document

## Overview
A simplified Twitter-like platform POC built with Go, demonstrating clean architecture and SOLID principles. The application runs locally in Docker and uses in-memory storage.
- Keep the things simple, do not overengineer.
- allways check for oficial documentations when you need to debug or fix something.

## Architecture Design

### Layered Architecture
The application follows a clean architecture pattern with clear separation of concerns:

```
HTTP Layer (Handlers & Middleware)
    ↓
Service Layer (Business Logic)
    ↓
Repository Layer (Data Access)
    ↓
Storage (In-Memory Database)
```

### Core Components

#### 1. Domain Layer
Defines core entities and business rules:

```go
// Tweet entity
type Tweet struct {
    ID        string
    UserID    string
    Content   string
    CreatedAt time.Time
}

// Follow relationship
type Follow struct {
    FollowerID  string
    FollowingID string
    CreatedAt   time.Time
}
```

#### 2. Repository Layer
Interfaces for data access (SOLID - Dependency Inversion):

```go
type TweetRepository interface {
    Create(tweet *Tweet) error
    GetByID(id string) (*Tweet, error)
    GetByUserIDs(userIDs []string, limit int) ([]*Tweet, error)
    GetByUserID(userID string, limit int) ([]*Tweet, error)
}

type FollowRepository interface {
    Follow(followerID, followingID string) error
    Unfollow(followerID, followingID string) error
    GetFollowing(userID string) ([]string, error)
    IsFollowing(followerID, followingID string) (bool, error)
}
```

**In-Memory Implementation:**
- Thread-safe using `sync.RWMutex`
- Map-based storage for O(1) lookups
- Slice-based indexes for timeline queries

#### 3. Service Layer
Business logic implementation:

**TweetService:**
- Character validation (280 limit)
- Tweet creation with ID generation
- Input sanitization

**FollowService:**
- Follow/unfollow logic
- Duplicate follow prevention
- Self-follow prevention

**TimelineService:**
- Aggregates tweets from followed users
- Sorts by timestamp
- Applies limit (default: 100 tweets)

#### 4. HTTP Layer
RESTful API handlers:

```go
// Middleware extracts user ID from headers
func UserContextMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        userID := r.Header.Get("X-User-ID")
        ctx := context.WithValue(r.Context(), "userID", userID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### API Design

#### Endpoints

| Method | Endpoint | Description | Request | Response |
|--------|----------|-------------|---------|----------|
| POST | /tweets | Create tweet | `{"content": "..."}` | `{"id": "...", "created_at": "..."}` |
| GET | /tweets/{id} | Get tweet | - | Tweet object |
| POST | /follow/{userId} | Follow user | - | 204 No Content |
| DELETE | /follow/{userId} | Unfollow | - | 204 No Content |
| GET | /timeline | Get timeline | - | Array of tweets |

#### Error Handling
Consistent error response format:
```json
{
    "error": {
        "code": "TWEET_TOO_LONG",
        "message": "Tweet exceeds 280 characters"
    }
}
```

### Data Storage Design

#### In-Memory Structure
```go
type MemoryTweetRepository struct {
    mu     sync.RWMutex
    tweets map[string]*Tweet          // Primary storage
    byUser map[string][]*Tweet        // Index by user
}

type MemoryFollowRepository struct {
    mu        sync.RWMutex
    following map[string]map[string]bool  // follower -> following set
}
```

#### Concurrency Handling
- Read locks for GET operations
- Write locks for modifications
- Fine-grained locking to minimize contention

### Testing Strategy

#### Unit Tests
Focus on service layer logic:
- Tweet validation
- Follow relationship rules
- Timeline generation algorithm

```go
// Example table-driven test
func TestTweetService_Create(t *testing.T) {
    tests := []struct {
        name    string
        content string
        wantErr bool
    }{
        {"valid tweet", "Hello world", false},
        {"too long", strings.Repeat("a", 281), true},
        {"empty", "", true},
    }
    // ...
}
```

#### Integration Tests
Test complete request flows:
- HTTP handler -> Service -> Repository
- Concurrent operations
- Edge cases (unfollowing non-followed users, etc.)

#### Mocking Strategy
- Use `mockgen` for generating mocks
- Mock at repository interface level
- No hardcoded test data

### Deployment

#### Docker Setup
```dockerfile
# Multi-stage build
FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o twitter-api cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/twitter-api /twitter-api
EXPOSE 8080
CMD ["/twitter-api"]
```

#### Docker Compose
```yaml
version: '3.8'
services:
  api:
    build: .
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - LOG_LEVEL=info
```

### Performance Considerations

#### Optimization for Reads
- In-memory storage provides sub-millisecond latency
- Pre-sorted user tweet lists
- O(1) lookup for tweets by ID
- O(n) for timeline generation where n = number of followed users

#### Memory Management
- Approximate memory usage: 
  - Tweet: ~500 bytes
  - Follow relationship: ~100 bytes
- For POC: Can handle ~100K tweets and 1M relationships in 1GB RAM

### Assumptions & Limitations

#### Business Assumptions
- User IDs are provided (no authentication)
- No tweet deletion
- No retweets or likes
- Timeline shows raw chronological order
- No blocking functionality

#### Technical Limitations
- Data lost on restart
- Single instance only
- No real-time updates
- Memory-bounded capacity
- No metrics or monitoring

### Code Quality Standards

#### SOLID Principles
1. **S**: Each component has single responsibility
2. **O**: Repository interfaces allow extension without modification
3. **L**: In-memory repos can be substituted with DB repos
4. **I**: Thin, focused interfaces
5. **D**: Services depend on abstractions, not concretions

#### Code Organization
- Clear package boundaries
- Dependency injection via constructors
- No circular dependencies
- Testable design throughout

### Running the Application

```bash
# Local development
go run cmd/api/main.go

# With Docker
docker build -t twitter-poc .
docker run -p 8080:8080 twitter-poc

# Run tests
go test ./... -v -cover

# Generate mocks
go generate ./...
```

### Example Usage

```bash
# Create tweet
curl -X POST http://localhost:8080/tweets \
  -H "X-User-ID: user123" \
  -H "Content-Type: application/json" \
  -d '{"content": "Hello Twitter!"}'

# Follow user
curl -X POST http://localhost:8080/follow/user456 \
  -H "X-User-ID: user123"

# Get timeline
curl http://localhost:8080/timeline \
  -H "X-User-ID: user123"
```