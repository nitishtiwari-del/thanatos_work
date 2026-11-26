package ignored_test

import (
	"fmt"
	"os"

	"github.com/ryanmab/ignored"
	"github.com/ryanmab/ignored/evaluator"
)

func ExampleIsIgnored() {
	os.Mkdir("tests/fixtures/mock-project/.git", 0o755)

	fmt.Println(ignored.IsIgnored("tests/fixtures/mock-project/file.tmp"))
	// Output: true
}

// The primary entry point to this module is [ignored.IsIgnored], which
// provides a convenient way to check whether a path is ignored according to
// the `.gitignore` rules in the current repository.
func Example_function() {
	os.Mkdir("tests/fixtures/mock-project/.git", 0o755)

	isIgnored := ignored.IsIgnored("tests/fixtures/mock-project/file.tmp")

	fmt.Println(isIgnored)
	// Output: true
}

// An [evaluator.Evaluator] gives explicit control over caching, which is
// useful when the global cache used by [ignored.IsIgnored] is not desirable.
func Example_evaluator() {
	os.Mkdir("tests/fixtures/mock-project/.git", 0o755)

	paths := evaluator.NewEvaluator()
	isIgnored := paths.IsIgnored("tests/fixtures/mock-project/file.tmp")

	fmt.Println(isIgnored)
	// Output: true
}
