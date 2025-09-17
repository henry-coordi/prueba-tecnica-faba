# Sprint 3: API & Business Logic

**Duration:** Week 3  
**Objective:** Build RESTful API with HTTP handlers, middleware, and complete request/response flow

## Sprint Goals
- Implement HTTP handlers for all API endpoints
- Create middleware for user context and request processing
- Wire up services with proper dependency injection
- Establish consistent error handling and response formatting

## Sprint Tasks

### HTTP Middleware Implementation
- [x] Create `UserContextMiddleware` in `internal/handler/middleware/`:
  - [x] Extract `X-User-ID` header from requests
  - [x] Validate user ID format and presence
  - [x] Add user ID to request context
  - [x] Return 401 for missing/invalid user IDs
- [x] Create `LoggingMiddleware`:
  - [x] Log request method, path, and duration
  - [x] Log response status codes
  - [x] Include request ID for tracing
- [x] Create `CORSMiddleware` for local development:
  - [x] Allow common origins for frontend testing
  - [x] Set appropriate CORS headers
- [x] Create `ContentTypeMiddleware`:
  - [x] Enforce JSON content type for POST requests
  - [x] Return 415 for invalid content types

### Tweet Handler Implementation
- [x] Create `TweetHandler` struct in `internal/handler/`:
  - Depend on `TweetService` interface
- [x] Implement `POST /tweets` endpoint:
  - [x] Parse JSON request body with content validation
  - [x] Extract user ID from context
  - [x] Call tweet service to create tweet
  - [x] Return tweet ID and creation timestamp
  - [x] Handle validation errors (400) and server errors (500)
- [x] Implement `GET /tweets/{id}` endpoint:
  - [x] Extract tweet ID from URL path
  - [x] Validate tweet ID format
  - [x] Retrieve tweet from service
  - [x] Return tweet object or 404 if not found
  - [x] Include proper JSON response format

### Follow Handler Implementation  
- [x] Create `FollowHandler` struct in `internal/handler/`:
  - Depend on `FollowService` interface
- [x] Implement `POST /follow/{userId}` endpoint:
  - [x] Extract target user ID from URL path
  - [x] Get follower ID from request context
  - [x] Validate user IDs and prevent self-following
  - [x] Call follow service to create relationship
  - [x] Return 204 on success, appropriate errors otherwise
- [x] Implement `DELETE /follow/{userId}` endpoint:
  - [x] Extract target user ID from URL path
  - [x] Get follower ID from request context
  - [x] Call follow service to remove relationship
  - [x] Return 204 on success (even if relationship didn't exist)

### Timeline Handler Implementation
- [x] Create `TimelineHandler` struct in `internal/handler/`:
  - Depend on `TimelineService` interface
- [x] Implement `GET /timeline` endpoint:
  - [x] Extract user ID from request context
  - [x] Parse optional query parameters (limit)
  - [x] Call timeline service to get aggregated tweets
  - [x] Return array of tweets in JSON format
  - [x] Handle empty timelines gracefully

### Request/Response Models
- [x] Create request DTOs in `internal/handler/dto/`:
  - [x] `CreateTweetRequest` with content validation
  - [x] Request validation with struct tags
- [x] Create response DTOs:
  - [x] `TweetResponse` with formatted timestamps
  - [x] `ErrorResponse` with consistent error format
  - [x] `CreateTweetResponse` with ID and timestamp
- [x] Add JSON serialization tags and validation:
  - [x] Use `json` tags for field mapping
  - [x] Add `validate` tags for input validation

### Error Handling & Response Formatting
- [x] Create centralized error handling:
  - [x] Define error types (ValidationError, NotFoundError, etc.)
  - [x] Map domain errors to HTTP status codes
  - [x] Consistent error response format
- [x] Implement error response structure:
  ```json
  {
    "error": {
      "code": "TWEET_TOO_LONG",
      "message": "Tweet exceeds 280 characters"
    }
  }
  ```
- [x] Add error recovery middleware:
  - [x] Catch panics and return 500
  - [x] Log errors with context

### Router & Dependency Wiring
- [x] Create main router setup in `internal/handler/`:
  - [x] Use gorilla/mux or standard http.ServeMux
  - [x] Wire up all handlers with proper middleware chain
  - [x] Set up route patterns and HTTP methods
- [x] Create dependency injection container:
  - [x] Wire repositories -> services -> handlers
  - [x] Use constructor injection pattern
  - [x] Keep dependencies explicit and testable

### API Server Implementation
- [x] Create server setup in `cmd/api/main.go`:
  - [x] Initialize all dependencies
  - [x] Set up HTTP server with timeouts
  - [x] Configure graceful shutdown
  - [x] Add environment-based configuration
- [x] Add configuration management:
  - [x] Port configuration (default: 8080)
  - [x] Log level configuration
  - [x] Timeout configurations
- [x] Implement graceful shutdown:
  - [x] Handle SIGINT and SIGTERM signals
  - [x] Allow existing requests to complete
  - [x] Clean up resources properly

### Input Validation & Sanitization
- [x] Add comprehensive input validation:
  - [x] Tweet content length and format
  - [x] User ID format validation
  - [x] URL parameter validation
- [x] Implement request sanitization:
  - [x] Trim whitespace from inputs
  - [x] Basic XSS prevention
  - [x] SQL injection prevention (future-proofing)

## Acceptance Criteria
- ✅ All API endpoints respond correctly to valid requests
- ✅ Proper HTTP status codes for all scenarios
- ✅ Consistent JSON response format across endpoints
- ✅ User context middleware extracts and validates user IDs
- ✅ Error responses follow consistent format
- ✅ API handles concurrent requests safely
- ✅ Server starts and shuts down gracefully
- ✅ All endpoints respect the 280-character tweet limit
- ✅ Timeline returns tweets from followed users only

## Dependencies & Blockers
- **Requires:** Sprint 2 completion (services and repositories)
- **Blockers:** None identified

## Estimated Effort
- **Total:** 5-6 days
- Middleware implementation: 1 day
- Handler implementation: 2.5 days
- Error handling & DTOs: 1 day
- Router & dependency wiring: 1 day
- Server setup & configuration: 0.5 day

## Testing Notes for This Sprint
- Test each endpoint manually with curl/Postman
- Verify middleware chain works correctly
- Test error scenarios (invalid input, missing headers)
- Check concurrent request handling
- Validate JSON response formats

## Sprint Review Notes
- Focus on clean handler separation
- Keep handlers thin - delegate to services
- Ensure proper middleware ordering
- Test API contracts thoroughly
- Document any deviations from REST conventions

## Sprint 3 Completion Summary ✅

**Sprint Status:** COMPLETED  
**Completion Date:** September 17, 2025

### Key Achievements
- ✅ Full RESTful API implementation with 6 endpoints
- ✅ Comprehensive middleware stack (CORS, logging, auth, recovery, content-type)
- ✅ Clean architecture with proper dependency injection
- ✅ Robust error handling with consistent HTTP status codes
- ✅ Complete request/response DTOs with validation
- ✅ Graceful server shutdown with signal handling
- ✅ Extensive manual testing of all endpoints and error scenarios

### Technical Implementation Highlights
- **Middleware Chain:** 5 middleware components with proper ordering
- **Handler Architecture:** 3 main handlers (Tweet, Follow, Timeline) + Health endpoint
- **Error Management:** Custom error types mapped to HTTP status codes
- **Validation:** Input validation with proper sanitization
- **Logging:** Request/response logging with request IDs for tracing
- **Configuration:** Environment-based configuration with defaults

### API Endpoints Delivered
| Method | Endpoint | Status | Description |
|--------|----------|--------|-------------|
| POST | `/tweets` | ✅ | Create new tweets with validation |
| GET | `/tweets/{id}` | ✅ | Retrieve specific tweets |
| POST | `/follow/{userId}` | ✅ | Follow users |
| DELETE | `/follow/{userId}` | ✅ | Unfollow users |
| GET | `/timeline` | ✅ | Get personalized timeline |
| GET | `/health` | ✅ | Service health check |

### Testing Results
- ✅ All endpoints return correct responses for valid requests
- ✅ Proper error handling (400, 401, 404, 415, 500 status codes)
- ✅ Validation works correctly (empty content, tweet length, user ID format)
- ✅ Timeline functionality verified (shows followed users' tweets only)
- ✅ Follow/unfollow operations work as expected
- ✅ Middleware chain functions properly
- ✅ Server graceful shutdown tested

**Ready for Sprint 4: Testing & Documentation**