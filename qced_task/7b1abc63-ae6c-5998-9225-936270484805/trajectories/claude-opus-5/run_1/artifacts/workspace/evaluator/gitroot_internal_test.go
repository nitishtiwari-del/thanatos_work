package evaluator

import (
	"fmt"
	"testing"
)

func TestGetClosestAlreadyEncounteredGitRoot(t *testing.T) {
	cases := []struct {
		roots    []string
		path     string
		expected string
		found    bool
	}{
		{
			roots: nil,
			path:  "some/path/",
		},
		{
			roots:    []string{"some/path/"},
			path:     "some/path/here/1",
			expected: "some/path/",
			found:    true,
		},
		{
			roots:    []string{"some/path/here/", "some/path/"},
			path:     "some/path/here/1",
			expected: "some/path/here/",
			found:    true,
		},
		{
			roots:    []string{"some/path/", "some/path/here/"},
			path:     "some/path/here/1",
			expected: "some/path/here/",
			found:    true,
		},
		{
			roots: []string{"some/path/", "some/path/here/"},
			path:  "different/parent/some/path/here/1",
		},
		{
			roots: []string{"some/path/", "some/path/here/"},
			path:  "unrelated/path",
		},
		{
			roots: []string{"some/path/", "some/path/here/"},
			path:  "some/",
		},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			handler := &rootHandler{roots: test.roots}

			closest, found := handler.closest(test.path)
			if closest != test.expected || found != test.found {
				t.Errorf(
					"closest(%q) = (%q, %t), want (%q, %t)",
					test.path, closest, found, test.expected, test.found,
				)
			}
		})
	}
}
