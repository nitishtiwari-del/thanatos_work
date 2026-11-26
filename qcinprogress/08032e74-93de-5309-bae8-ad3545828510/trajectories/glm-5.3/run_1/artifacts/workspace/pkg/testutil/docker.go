package testutil

import (
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// SkipIfNoDocker skips the test when the container runtime the test containers
// library uses is unavailable: the tests needing MySQL, PostgreSQL or Redis
// containers can only run where that service is reachable.
func SkipIfNoDocker(tb testing.TB) {
	tb.Helper()

	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		tb.Skipf("container runtime unavailable: %v", err)
		return
	}
	defer func() { _ = provider.Close() }()
}
