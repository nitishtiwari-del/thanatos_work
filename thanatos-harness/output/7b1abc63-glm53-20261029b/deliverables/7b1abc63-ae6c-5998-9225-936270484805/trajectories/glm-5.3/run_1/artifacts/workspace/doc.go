// Package ignored checks whether arbitrary paths are ignored by the ".gitignore" rules of
// the current repository.
//
// This package is a re-implementation of the ".gitignore" file format for quickly checking
// whether a path is ignored by git - without invoking the git command line interface. It
// aims for full behavioural parity with git's handling of ".gitignore" files, including
// support for all core features of the format such as negation patterns, directory-only
// patterns, nested ".gitignore" hierarchies, and local and global exclusion files.
//
// The full specification of the ".gitignore" format, along with details on file precedence
// and hierarchy, can be found in the
// [git documentation](https://git-scm.com/docs/gitignore#_description).
//
// # Usage
//
// The primary entry point is [IsIgnored], which provides a convenient way to check whether
// a path is ignored according to the ".gitignore" rules in the current repository.
//
// IsIgnored uses a process wide evaluator which caches discovered ".gitignore" files and
// their parsed glob patterns for improved performance across repeated calls.
//
// The [evaluator.Evaluator] provides a more flexible and configurable way to evaluate
// paths against ".gitignore" rules, with explicit control over caching - for example,
// allowing multiple evaluators with independent caches.
package ignored
