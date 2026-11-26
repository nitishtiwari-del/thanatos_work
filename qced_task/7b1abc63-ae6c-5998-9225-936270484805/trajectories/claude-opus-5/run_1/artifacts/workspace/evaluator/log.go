package evaluator

import (
	"fmt"
	"sync/atomic"
)

// The levels a log record is recorded at.
const (
	levelTrace = "TRACE"
	levelDebug = "DEBUG"
	levelWarn  = "WARN"
	levelError = "ERROR"
)

// recorder holds the function records are handed to, if any.
var recorder atomic.Pointer[func(level, message string)]

// SetLogger installs the function every log record is handed to, replacing
// any function installed before it. Passing nil stops logging.
//
// Records are produced while paths are evaluated, so the function may be
// called from any goroutine and has to be safe for concurrent use.
func SetLogger(record func(level, message string)) {
	if record == nil {
		recorder.Store(nil)
		return
	}

	recorder.Store(&record)
}

// logging reports whether records are being recorded, so that a message which
// is expensive to build is only built when it is wanted.
func logging() bool {
	return recorder.Load() != nil
}

func logTrace(format string, args ...any) {
	record(levelTrace, format, args...)
}

func logDebug(format string, args ...any) {
	record(levelDebug, format, args...)
}

func logWarn(format string, args ...any) {
	record(levelWarn, format, args...)
}

func logError(format string, args ...any) {
	record(levelError, format, args...)
}

func record(level, format string, args ...any) {
	if recorder := recorder.Load(); recorder != nil {
		(*recorder)(level, fmt.Sprintf(format, args...))
	}
}
