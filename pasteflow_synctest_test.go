package googleoauth

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
)

// TestReadPastedLineAbandonedReadEnds pins the abandoned-read contract of
// readPastedLine: a cancelled wait returns ErrPaste beside the context
// error at once, and the read goroutine it abandons ends — the buffered
// channel takes the late answer, so no goroutine stays parked on it. The
// synctest bubble fails the whole test if the goroutine were still running
// when the bubble's function returns.
func TestReadPastedLineAbandonedReadEnds(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		release := make(chan struct{})
		read := func() (string, error) {
			<-release

			return "https://localhost:8099/?code=x&state=y", nil
		}

		returned := make(chan struct{})

		var gotErr error

		go func() {
			_, gotErr = readPastedLine(ctx, read)

			close(returned)
		}()

		synctest.Wait()
		cancel()

		<-returned

		if !errors.Is(gotErr, ErrPaste) || !errors.Is(gotErr, context.Canceled) {
			t.Errorf("cancelled wait: err = %v, want ErrPaste beside context.Canceled", gotErr)
		}

		close(release)
		synctest.Wait()
	})
}
