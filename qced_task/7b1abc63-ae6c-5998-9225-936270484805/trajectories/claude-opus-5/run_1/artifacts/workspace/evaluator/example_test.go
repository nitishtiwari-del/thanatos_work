package evaluator_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ryanmab/ignored/evaluator"
)

// project is the mock project the examples are run against, relative to the
// directory the examples run in.
var project = filepath.Join("..", "tests", "fixtures", "mock-project")

func ExampleNewEvaluator() {
	os.Mkdir(filepath.Join(project, ".git"), 0o755)

	paths := evaluator.NewEvaluator()

	fmt.Println(paths.IsIgnored(filepath.Join(project, "file.tmp")))
	// Output: true
}

func ExampleEvaluator_IsIgnored() {
	os.Mkdir(filepath.Join(project, ".git"), 0o755)

	paths := evaluator.NewEvaluator()
	isIgnored := paths.IsIgnored(filepath.Join(project, "file.tmp"))

	fmt.Println(isIgnored)
	// Output: true
}
