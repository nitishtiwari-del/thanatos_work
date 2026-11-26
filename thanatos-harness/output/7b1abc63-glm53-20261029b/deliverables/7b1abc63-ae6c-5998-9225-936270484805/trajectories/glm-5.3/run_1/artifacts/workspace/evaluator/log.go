package evaluator

import (
	"fmt"
	"sync"
)

// The levels of log records, matching the levels of the log records of the original
// implementation.
const (
	levelTrace = "TRACE"
	levelDebug = "DEBUG"
	levelInfo  = "INFO"
	levelWarn  = "WARN"
	levelError = "ERROR"
)

// logger holds the function which receives log records, if one is set.
var logger struct {
	mu sync.RWMutex
	fn func(level, message string)
}

// SetLogger sets the function which receives the log records produced while evaluating
// paths. Each record is reported once, in emission order, with its level ("TRACE",
// "DEBUG", "INFO", "WARN" or "ERROR") and message. Passing a nil function stops
// logging.
//
// The logger may be set concurrently with evaluations, and is safe for concurrent use.
func SetLogger(fn func(level, message string)) {
	logger.mu.Lock()
	defer logger.mu.Unlock()
	logger.fn = fn
}

// logTrace reports a record at the trace level.
func logTrace(message string) { logRecord(levelTrace, message) }

// logDebug reports a record at the debug level.
func logDebug(message string) { logRecord(levelDebug, message) }

// logInfo reports a record at the info level.
func logInfo(message string) { logRecord(levelInfo, message) }

// logWarn reports a record at the warning level.
func logWarn(message string) { logRecord(levelWarn, message) }

// logError reports a record at the error level.
func logError(message string) { logRecord(levelError, message) }

// logRecord reports a record at the given level.
func logRecord(level, message string) {
	logger.mu.RLock()
	fn := logger.fn
	logger.mu.RUnlock()
	if fn != nil {
		fn(level, message)
	}
}

// logTracef reports a formatted record at the trace level.
func logTracef(format string, args ...interface{}) {
	logRecord(levelTrace, fmt.Sprintf(format, args...))
}

// logDebugf reports a formatted record at the debug level.
func logDebugf(format string, args ...interface{}) {
	logRecord(levelDebug, fmt.Sprintf(format, args...))
}

// logErrorf reports a formatted record at the error level.
func logErrorf(format string, args ...interface{}) {
	logRecord(levelError, fmt.Sprintf(format, args...))
}

// logWarnf reports a formatted record at the warning level.
func logWarnf(format string, args ...interface{}) {
	logRecord(levelWarn, fmt.Sprintf(format, args...))
}
