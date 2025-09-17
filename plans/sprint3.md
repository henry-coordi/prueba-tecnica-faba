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
- [ ] Create `UserContextMiddleware` in `internal/handler/middleware/`:
  - [ ] Extract `X-User-ID` header from requests
  - [ ] Validate user ID format and presence
  - [ ] Add user ID to request context
  - [ ] Return 401 for missing/invalid user IDs
- [ ] Create `LoggingMiddleware`:
  - [ ] Log request method, path, and duration
  - [ ] Log response status codes
  - [ ] Include request ID for tracing
- [ ] Create `CORSMiddleware` for local development:
  - [ ] Allow common origins for frontend testing
  - [ ] Set appropriate CORS headers
- [ ] Create `ContentTypeMiddleware`:
  - [ ] Enforce JSON content type for POST requests
  - [ ] Return 415 for invalid content types

### Tweet Handler Implementation
- [ ] Create `TweetHandler` struct in `internal/handler/`:
  - Depend on `TweetService` interface
- [ ] Implement `POST /tweets` endpoint:
  - [ ] Parse JSON request body with content validation
  - [ ] Extract user ID from context
  - [ ] Call tweet service to create tweet
  - [ ] Return tweet ID and creation timestamp
  - [ ] Handle validation errors (400) and server errors (500)
- [ ] Implement `GET /tweets/{id}` endpoint:
  - [ ] Extract tweet ID from URL path
  - [ ] Validate tweet ID format
  - [ ] Retrieve tweet from service
  - [ ] Return tweet object or 404 if not found
  - [ ] Include proper JSON response format

### Follow Handler Implementation  
- [ ] Create `FollowHandler` struct in `internal/handler/`:
  - Depend on `FollowService` interface
- [ ] Implement `POST /follow/{userId}` endpoint:
  - [ ] Extract target user ID from URL path
  - [ ] Get follower ID from request context
  - [ ] Validate user IDs and prevent self-following
  - [ ] Call follow service to create relationship
  - [ ] Return 204 on success, appropriate errors otherwise
- [ ] Implement `DELETE /follow/{userId}` endpoint:
  - [ ] Extract target user ID from URL path
  - [ ] Get follower ID from request context
  - [ ] Call follow service to remove relationship
  - [ ] Return 204 on success (even if relationship didn't exist)

### Timeline Handler Implementation
- [ ] Create `TimelineHandler` struct in `internal/handler/`:
  - Depend on `TimelineService` interface
- [ ] Implement `GET /timeline` endpoint:
  - [ ] Extract user ID from request context
  - [ ] Parse optional query parameters (limit)
  - [ ] Call timeline service to get aggregated tweets
  - [ ] Return array of tweets in JSON format
  - [ ] Handle empty timelines gracefully

### Request/Response Models
- [ ] Create request DTOs in `internal/handler/dto/`:
  - [ ] `CreateTweetRequest` with content validation
  - [ ] Request validation with struct tags
- [ ] Create response DTOs:
  - [ ] `TweetResponse` with formatted timestamps
  - [ ] `ErrorResponse` with consistent error format
  - [ ] `CreateTweetResponse` with ID and timestamp
- [ ] Add JSON serialization tags and validation:
  - [ ] Use `json` tags for field mapping
  - [ ] Add `validate` tags for input validation

### Error Handling & Response Formatting
- [ ] Create centralized error handling:
  - [ ] Define error types (ValidationError, NotFoundError, etc.)
  - [ ] Map domain errors to HTTP status codes
  - [ ] Consistent error response format
- [ ] Implement error response structure:
  ```json
  {
    "error": {
      "code": "TWEET_TOO_LONG",
      "message": "Tweet exceeds 280 characters"
    }
  }
  ```
- [ ] Add error recovery middleware:
  - [ ] Catch panics and return 500
  - [ ] Log errors with context

### Router & Dependency Wiring
- [ ] Create main router setup in `internal/handler/`:
  - [ ] Use gorilla/mux or standard http.ServeMux
  - [ ] Wire up all handlers with proper middleware chain
  - [ ] Set up route patterns and HTTP methods
- [ ] Create dependency injection container:
  - [ ] Wire repositories -> services -> handlers
  - [ ] Use constructor injection pattern
  - [ ] Keep dependencies explicit and testable

### API Server Implementation
- [ ] Create server setup in `cmd/api/main.go`:
  - [ ] Initialize all dependencies
  - [ ] Set up HTTP server with timeouts
  - [ ] Configure graceful shutdown
  - [ ] Add environment-based configuration
- [ ] Add configuration management:
  - [ ] Port configuration (default: 8080)
  - [ ] Log level configuration
  - [ ] Timeout configurations
- [ ] Implement graceful shutdown:
  - [ ] Handle SIGINT and SIGTERM signals
  - [ ] Allow existing requests to complete
  - [ ] Clean up resources properly

### Input Validation & Sanitization
- [ ] Add comprehensive input validation:
  - [ ] Tweet content length and format
  - [ ] User ID format validation
  - [ ] URL parameter validation
- [ ] Implement request sanitization:
  - [ ] Trim whitespace from inputs
  - [ ] Basic XSS prevention
  - [ ] SQL injection prevention (future-proofing)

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