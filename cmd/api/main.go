package main

import (
	"twitter-poc/internal/utils"
)

func main() {
	// Load configuration
	config := utils.LoadConfig()
	
	// Initialize logger
	logger := utils.NewDefaultLogger()
	
	logger.Info("Starting Twitter POC API server...")
	logger.Info("Port: %s", config.Port)
	logger.Info("Environment: %s", config.Environment)
	logger.Info("Log Level: %s", config.LogLevel)
	
	// TODO: Initialize repositories, services, and HTTP handlers in future sprints
	logger.Info("Server setup complete - ready for Sprint 2 implementation")
}