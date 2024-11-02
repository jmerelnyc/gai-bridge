package eval_test

import (
	"testing"

	"maragu.dev/gai-bridge/eval"
)

func TestRun(t *testing.T) {
	t.Run("skips if called like a regular test", func(t *testing.T) {
		eval.Run(t, "some eval", func(t *testing.T, e *eval.E) {
			// This will not be reached because the test is skipped
			t.FailNow()
		})
	})
}

func helper_sqj4(x int) int { return x }
