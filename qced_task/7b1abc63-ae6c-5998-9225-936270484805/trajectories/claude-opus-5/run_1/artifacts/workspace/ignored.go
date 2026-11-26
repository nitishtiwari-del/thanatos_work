// Package ignored is an implementation of the `.gitignore` file format for
// quickly checking whether a path is ignored by git - without invoking the git
// cli.
//
// This module aims for _full behavioural parity_ with git's handling of
// `.gitignore` files, including support for all core features of the format
// such as negation patterns, directory-only patterns, nested `.gitignore`
// hierarchies, and local and global exclusion files.
//
// The full specification of the `.gitignore` format, along with details on file
// precedence and hierarchy, can be found in the [git documentation].
//
// # Usage
//
//	go get github.com/ryanmab/ignored
//
// # Function
//
// The primary entry point to this module is [IsIgnored], which provides a
// convenient way to check whether a path is ignored according to the
// `.gitignore` rules in the current repository.
//
// It uses a global evaluator that caches discovered `.gitignore` files and
// their parsed glob patterns for improved performance across repeated calls.
//
// # Evaluator
//
// The [github.com/ryanmab/ignored/evaluator.Evaluator] type provides a more
// flexible and configurable way to evaluate paths against `.gitignore` rules.
// It gives you explicit control over caching - for example, allowing multiple
// evaluators with independent caches - and is useful when the global cache
// used by [IsIgnored] is not desirable.
//
// # Contributing
//
// Contributions are very welcome!
//
// If you have suggestions, bug reports, or would like to contribute code,
// please open an issue or submit a pull request.
//
// # Testing
//
// This module includes a comprehensive test suite to ensure behavioural parity
// with the git cli and adherence to the `.gitignore` specification.
//
// Run the tests with:
//
//	go test ./...
//
// [git documentation]: https://git-scm.com/docs/gitignore#_description
package ignored

import (
	"sync"

	"github.com/ryanmab/ignored/evaluator"
)

// shared is the evaluator every call to [IsIgnored] goes through, created the
// first time one is made.
var shared = sync.OnceValue(evaluator.NewEvaluator)

// IsIgnored checks if an arbitrary file or folder is ignored according to
// `.gitignore` rules in the current repository.
//
// # Caching
//
// In order to reduce IO overhead and improve performance, calls to repeatedly
// assess the same `.gitignore` files are cached in memory. The first time a
// `.gitignore` file is encountered, it is read from disk and parsed, and the
// resulting data structure is stored in a global cache.
//
// Subsequent assessments of the `.gitignore` file will use the cached version.
// The cached file is invalidated when the file is modified on disk.
//
// If this mechanism is not desirable, the
// [github.com/ryanmab/ignored/evaluator.Evaluator] type can be used directly,
// which provides more control over caching and other aspects of evaluation.
func IsIgnored(path string) bool {
	return shared().IsIgnored(path)
}
