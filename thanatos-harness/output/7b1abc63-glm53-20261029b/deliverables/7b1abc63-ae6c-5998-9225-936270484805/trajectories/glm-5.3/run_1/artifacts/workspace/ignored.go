package ignored

import (
	"sync"

	"github.com/ryanmab/ignored/evaluator"
)

// evaluatorOnce initialises the process wide evaluator on first use.
var evaluatorOnce sync.Once

// globalEvaluator evaluates paths against the ".gitignore" rules of the current repository.
var globalEvaluator *evaluator.Evaluator

// IsIgnored checks whether an arbitrary file or folder is ignored according to the
// ".gitignore" rules of the current repository.
//
// # Caching
//
// In order to reduce IO overhead and improve performance, calls which repeatedly assess the
// same ".gitignore" files are cached in memory. The first time a ".gitignore" file is
// encountered, it is read from disk and parsed, and the resulting data structure is stored
// in a global cache.
//
// Subsequent assessments of the ".gitignore" file use the cached version. The cached file
// is invalidated when the file is modified on disk.
//
// If this mechanism is not desirable, [evaluator.Evaluator] can be used directly, which
// provides more control over caching and other aspects of evaluation.
//
// # Examples
//
// IsIgnored is safe for concurrent use by multiple goroutines.
func IsIgnored(path string) bool {
	evaluatorOnce.Do(func() {
		globalEvaluator = evaluator.NewEvaluator()
	})

	return globalEvaluator.IsIgnored(path)
}
