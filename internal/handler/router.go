package handler

import (
	"net/http"
	"twitter-poc/internal/handler/middleware"
	"twitter-poc/internal/service"
	"twitter-poc/internal/utils"
)

type Router struct {
	mux             *http.ServeMux
	tweetHandler    *TweetHandler
	followHandler   *FollowHandler
	timelineHandler *TimelineHandler
	logger          *utils.Logger
}

func NewRouter(services *service.ServiceManager, logger *utils.Logger) *Router {
	router := &Router{
		mux:             http.NewServeMux(),
		tweetHandler:    NewTweetHandler(services.TweetService),
		followHandler:   NewFollowHandler(services.FollowService),
		timelineHandler: NewTimelineHandler(services.TimelineService),
		logger:          logger,
	}
	
	router.setupRoutes()
	return router
}

func (r *Router) setupRoutes() {
	// Tweet routes
	r.mux.HandleFunc("/tweets", r.handleTweets)
	r.mux.HandleFunc("/tweets/", r.handleTweetByID)
	
	// Follow routes
	r.mux.HandleFunc("/follow/", r.handleFollow)
	
	// Timeline routes
	r.mux.HandleFunc("/timeline", r.timelineHandler.GetTimeline)
	
	// Health check
	r.mux.HandleFunc("/health", r.handleHealth)
}

func (r *Router) handleTweets(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodPost:
		r.tweetHandler.CreateTweet(w, req)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (r *Router) handleTweetByID(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		r.tweetHandler.GetTweet(w, req)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (r *Router) handleFollow(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodPost:
		r.followHandler.FollowUser(w, req)
	case http.MethodDelete:
		r.followHandler.UnfollowUser(w, req)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (r *Router) handleHealth(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","service":"twitter-poc"}`))
}

func (r *Router) Handler() http.Handler {
	var handler http.Handler = r.mux
	
	// Apply middleware in reverse order (last applied is executed first)
	handler = middleware.RecoveryMiddleware(r.logger)(handler)
	handler = middleware.LoggingMiddleware(r.logger)(handler)
	handler = r.conditionalUserContext(handler)
	handler = middleware.ContentTypeMiddleware(handler)
	handler = middleware.CORSMiddleware(handler)
	
	return handler
}

// conditionalUserContext applies user context middleware only to routes that need it
func (r *Router) conditionalUserContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		path := req.URL.Path
		
		// Skip user context for health check and OPTIONS requests
		if path == "/health" || req.Method == "OPTIONS" {
			next.ServeHTTP(w, req)
			return
		}
		
		// Apply user context middleware for all other routes
		middleware.UserContextMiddleware(next).ServeHTTP(w, req)
	})
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.Handler().ServeHTTP(w, req)
}