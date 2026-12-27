package googleoauth_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// The paste flow's own failure modes: a context that ends while the flow
// waits, an output writer that fails, and the caller mistakes.

func TestRunPasteSignInContextEndReturnsPromptly(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
	store, tokenPath := newStore(t)
	out := &loopbackOut{}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	// A read that ignores the context, as a terminal's does: nothing is ever pasted.
	unblock := make(chan struct{})

	t.Cleanup(func() { close(unblock) })

	read := func() (string, error) {
		<-unblock

		return "", nil
	}

	errc := make(chan error, 1)
	go func() { errc <- client.RunPasteSignIn(ctx, store, signOpts(""), out, read) }()

	awaitOutput(t, out, pastePrompt)
	cancel()

	select {
	case err := <-errc:
		assertError(t, err, googleoauth.ErrPaste, context.Canceled, "wait for the pasted redirect")
	case <-time.After(10 * time.Second):
		t.Fatal("RunPasteSignIn did not return within 10s of the context ending")
	}

	// Unlike the loopback flow, an ended context keeps the record.
	assertMissing(t, tokenPath+".state", false)
	assertMissing(t, tokenPath, true)
}

func TestRunPasteSignInPrintFailureKeepsRecord(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
	store, tokenPath := newStore(t)

	err := client.RunPasteSignIn(t.Context(), store, signOpts(""), failingWriter{}, readNothing)

	assertError(t, err, googleoauth.ErrPaste, errWriteFailed, "print sign-in URL")
	assertMissing(t, tokenPath+".state", false)
}

func TestRunPasteSignInReadFailureEndsFlow(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
	store, tokenPath := newStore(t)
	out := &loopbackOut{}

	readErr := errors.New("the terminal went away")
	read := func() (string, error) { return "", readErr }

	err := client.RunPasteSignIn(t.Context(), store, signOpts(""), out, read)

	assertError(t, err, googleoauth.ErrPaste, readErr, "read the pasted redirect")
	assertMissing(t, tokenPath+".state", false) // the record stays for a later run
}

func TestRunPasteSignInCallerMistakesAreErrors(t *testing.T) {
	t.Parallel()

	loaded := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")

	tests := []struct {
		name       string
		zeroClient bool
		nilStore   bool
		opts       googleoauth.SignInOptions
		out        io.Writer
		read       func() (string, error)
		wantErr    error
		wantText   string
	}{
		{name: "a nil output writer", opts: signOpts(""), read: readNothing, wantText: "output writer is nil"},
		{name: "a nil read function", opts: signOpts(""), out: io.Discard, wantText: "read is nil"},
		{
			name: "a nil store", opts: signOpts(""), out: io.Discard, read: readNothing, nilStore: true,
			wantText: "store is nil",
		},
		{
			name: "a zero client", opts: signOpts(""), out: io.Discard, read: readNothing, zeroClient: true,
			wantErr: googleoauth.ErrNoCredentials, wantText: "the Client is zero",
		},
		{
			name: "no scopes", opts: googleoauth.SignInOptions{}, out: io.Discard, read: readNothing,
			wantErr: googleoauth.ErrNoScopes, wantText: "set the scopes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := loaded
			if tt.zeroClient {
				client = googleoauth.Client{}
			}

			fileStore, tokenPath := newStore(t)

			var store googleoauth.Store = fileStore
			if tt.nilStore {
				store = nil
			}

			err := client.RunPasteSignIn(t.Context(), store, tt.opts, tt.out, tt.read)

			assertError(t, err, tt.wantErr, nil, tt.wantText)
			assertMissing(t, tokenPath+".state", true) // refused before anything was written
		})
	}
}
