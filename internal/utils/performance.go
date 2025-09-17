package utils

import (
	"runtime"
	"sync"
	"time"
)

// PerformanceMonitor tracks performance metrics for the application
type PerformanceMonitor struct {
	mu              sync.RWMutex
	operationCounts map[string]int64
	operationTimes  map[string]time.Duration
	startTime       time.Time
	logger          *Logger
}

// NewPerformanceMonitor creates a new performance monitor
func NewPerformanceMonitor(logger *Logger) *PerformanceMonitor {
	return &PerformanceMonitor{
		operationCounts: make(map[string]int64),
		operationTimes:  make(map[string]time.Duration),
		startTime:       GetCurrentTime(),
		logger:          logger,
	}
}

// TrackOperation records the execution of an operation
func (pm *PerformanceMonitor) TrackOperation(operationName string, duration time.Duration) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.operationCounts[operationName]++
	pm.operationTimes[operationName] += duration

	// Log slow operations (over 100ms)
	if duration > 100*time.Millisecond {
		pm.logger.Warn("Slow operation detected: %s took %v", operationName, duration)
	}
}

// GetOperationStats returns statistics for a specific operation
func (pm *PerformanceMonitor) GetOperationStats(operationName string) (count int64, totalTime time.Duration, avgTime time.Duration) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	count = pm.operationCounts[operationName]
	totalTime = pm.operationTimes[operationName]
	
	if count > 0 {
		avgTime = totalTime / time.Duration(count)
	}

	return count, totalTime, avgTime
}

// GetAllStats returns all performance statistics
func (pm *PerformanceMonitor) GetAllStats() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["uptime"] = GetCurrentTime().Sub(pm.startTime)
	stats["memory"] = pm.getMemoryStats()
	
	operations := make(map[string]map[string]interface{})
	for opName := range pm.operationCounts {
		count := pm.operationCounts[opName]
		totalTime := pm.operationTimes[opName]
		var avgTime time.Duration
		if count > 0 {
			avgTime = totalTime / time.Duration(count)
		}

		operations[opName] = map[string]interface{}{
			"count":       count,
			"total_time":  totalTime,
			"avg_time":    avgTime,
		}
	}
	stats["operations"] = operations

	return stats
}

// getMemoryStats returns current memory usage statistics
func (pm *PerformanceMonitor) getMemoryStats() map[string]interface{} {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return map[string]interface{}{
		"alloc_mb":        bToMb(m.Alloc),
		"total_alloc_mb":  bToMb(m.TotalAlloc),
		"sys_mb":          bToMb(m.Sys),
		"gc_cycles":       m.NumGC,
		"goroutines":      runtime.NumGoroutine(),
	}
}

// LogStats logs current performance statistics
func (pm *PerformanceMonitor) LogStats() {
	stats := pm.GetAllStats()
	pm.logger.Info("Performance Stats: %+v", stats)
}

// Reset clears all performance statistics
func (pm *PerformanceMonitor) Reset() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.operationCounts = make(map[string]int64)
	pm.operationTimes = make(map[string]time.Duration)
	pm.startTime = GetCurrentTime()

	pm.logger.Debug("Performance monitor statistics reset")
}

// bToMb converts bytes to megabytes
func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}

// OperationTimer helps measure operation duration
type OperationTimer struct {
	operationName string
	startTime     time.Time
	monitor       *PerformanceMonitor
}

// NewOperationTimer creates a new operation timer
func NewOperationTimer(operationName string, monitor *PerformanceMonitor) *OperationTimer {
	return &OperationTimer{
		operationName: operationName,
		startTime:     time.Now(),
		monitor:       monitor,
	}
}

// Stop stops the timer and records the operation
func (ot *OperationTimer) Stop() {
	duration := time.Since(ot.startTime)
	if ot.monitor != nil {
		ot.monitor.TrackOperation(ot.operationName, duration)
	}
}

// Global performance monitor instance
var globalPerformanceMonitor *PerformanceMonitor
var performanceMonitorOnce sync.Once

// GetGlobalPerformanceMonitor returns the global performance monitor instance
func GetGlobalPerformanceMonitor() *PerformanceMonitor {
	performanceMonitorOnce.Do(func() {
		globalPerformanceMonitor = NewPerformanceMonitor(NewDefaultLogger())
	})
	return globalPerformanceMonitor
}

// TrackOperationGlobal tracks an operation using the global monitor
func TrackOperationGlobal(operationName string, duration time.Duration) {
	GetGlobalPerformanceMonitor().TrackOperation(operationName, duration)
}

// LogStatsGlobal logs stats using the global monitor
func LogStatsGlobal() {
	GetGlobalPerformanceMonitor().LogStats()
}