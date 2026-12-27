package googleoauth_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// This file pins Cause: what it answers for every error shape, and the cause
// it hands over for each failure a flow answers with a sentinel.

// freshSignInFix is the fix clause the missing-grant and missing-record
// messages end with.
const freshSignInFix = "a fresh sign-in writes a new one"

// sameError reports whether left and right are one and the same error value.
func sameError(left, right error) bool {
	return errors.Is(left, right) && errors.Is(right, left)
}

// causeCase pins one Cause expectation: the error, the sentinel asked about
// and the error Cause must answer.
type causeCase struct {
	name     string
	err      error
	sentinel error
	want     error
}

// deadEndError is a plain wrap whose Unwrap answers nil, the shape some
// custom error types have.
type deadEndError struct{ err error }

func (d deadEndError) Error() string { return "dead end: " + d.err.Error() }

func (d deadEndError) Unwrap() error { return nil }

// nilElementJoinError is a join that carries nil elements, the shape a
// hand-rolled error type can answer. The fixed-size array keeps the error
// comparable, so the table can pin that Cause answers the join itself.
type nilElementJoinError struct{ elements [3]error }

func (e nilElementJoinError) Error() string   { return "nil element join" }
func (e nilElementJoinError) Unwrap() []error { return e.elements[:] }

func TestCause(t *testing.T) {
	t.Parallel()

	cause := errors.New("the disk is full")
	sentinel := googleoauth.ErrStoreWrite
	joined := fmt.Errorf("%w: %w", sentinel, cause)
	sentinelAlone := fmt.Errorf("%w: %w", sentinel, sentinel)

	tests := []causeCase{
		{name: "nil is nil", err: nil, sentinel: sentinel, want: nil},
		{
			name: "a bare sentinel is its own answer", err: googleoauth.ErrStaleSignIn,
			sentinel: googleoauth.ErrStaleSignIn, want: googleoauth.ErrStaleSignIn,
		},
		{name: "a plain error is its own answer", err: cause, sentinel: sentinel, want: cause},
		{name: "the join hands over the cause", err: joined, sentinel: sentinel, want: cause},
		{
			name: "a join of the sentinel alone is its own answer", err: sentinelAlone,
			sentinel: sentinel, want: sentinelAlone,
		},
		{
			name: "a plain wrap above the join is seen through", err: fmt.Errorf("save: %w", joined),
			sentinel: sentinel, want: cause,
		},
		{
			name: "two plain wraps above the join are seen through",
			err:  fmt.Errorf("sign in: %w", fmt.Errorf("save: %w", joined)), sentinel: sentinel, want: cause,
		},
		{
			name: "a join of another sentinel is its own answer", err: joined,
			sentinel: googleoauth.ErrNoGrant, want: joined,
		},
		{
			name: "a caller's join above the library join is survived",
			err:  fmt.Errorf("%w: %w", googleoauth.ErrNoGrant, joined), sentinel: sentinel, want: cause,
		},
		{
			name: "plain wraps above a caller's join are seen through",
			err: fmt.Errorf("handler: %w",
				fmt.Errorf("%w: %w", googleoauth.ErrNoGrant, joined)),
			sentinel: sentinel,
			want:     cause,
		},
		{
			name: "the deepest join holding the sentinel wins",
			err: fmt.Errorf("%w: %w", sentinel,
				fmt.Errorf("%w: %w", sentinel, cause)),
			sentinel: sentinel,
			want:     cause,
		},
		{
			name: "a wrap whose unwrap is empty is its own answer",
			err:  deadEndError{cause}, sentinel: sentinel, want: deadEndError{cause},
		},
		{
			name:     "a nil element in the join is not a cause",
			err:      nilElementJoinError{elements: [3]error{sentinel, nil, nil}},
			sentinel: sentinel,
			want:     nilElementJoinError{elements: [3]error{sentinel, nil, nil}},
		},
		{
			name:     "a nil element beside the cause is skipped",
			err:      nilElementJoinError{elements: [3]error{sentinel, nil, cause}},
			sentinel: sentinel,
			want:     cause,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := googleoauth.Cause(tt.err, tt.sentinel); !sameError(got, tt.want) {
				t.Errorf("Cause(%v, %v) = %v, want %v", tt.err, tt.sentinel, got, tt.want)
			}
		})
	}
}

// joinedFailure pins one failure a flow answers with a sentinel: the flow
// that fails, the sentinel, the cause Cause must hand over (when it can be
// named with errors.Is) and the fragments its message names.
type joinedFailure struct {
	name             string
	flow             func(t *testing.T) error
	sentinel         error
	wantCause        error
	wantRetrieveCode string
	wantTexts        []string
}

func TestCauseHandsOverTheCauseOfJoinedFailures(t *testing.T) {
	t.Parallel()

	tests := []joinedFailure{
		{
			name: "a missing grant file",
			flow: func(t *testing.T) error {
				t.Helper()

				store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

				_, err := store.LoadGrant(context.Background())

				return err
			},
			sentinel: googleoauth.ErrNoGrant, wantCause: fs.ErrNotExist, wantTexts: []string{freshSignInFix},
		},
		{
			name: "a corrupt grant file",
			flow: func(t *testing.T) error {
				t.Helper()

				path := filepath.Join(t.TempDir(), "token.json")
				writeFile(t, path, "this file is not json")

				_, err := googleoauth.NewFileStore(path).LoadGrant(context.Background())

				return err
			},
			sentinel: googleoauth.ErrNoGrant, wantTexts: []string{freshSignInFix},
		},
		{
			name: "a missing sign-in record",
			flow: func(t *testing.T) error {
				t.Helper()

				store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

				_, err := store.LoadSignIn(context.Background())

				return err
			},
			sentinel: googleoauth.ErrNoSignIn, wantCause: fs.ErrNotExist, wantTexts: []string{freshSignInFix},
		},
		{
			name: "a sign-in record the store refuses",
			flow: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")

				_, err := client.BeginSignIn(context.Background(), failingSignInStore{}, signOpts(""))

				return err
			},
			sentinel: googleoauth.ErrStoreWrite, wantCause: errBoom,
		},
		{
			name: "an exchange Google refuses",
			flow: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")

				return bound.client.CompleteSignInWithCode(
					context.Background(), bound.store, "never-bound-code", bound.signin.State)
			},
			sentinel: googleoauth.ErrExchange, wantRetrieveCode: "invalid_grant",
		},
		{
			name: "a custom store's own error",
			flow: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t))

				_, err := client.LoadGrant(context.Background(), stubStore{loadErr: errBoom})

				return err
			},
			sentinel: googleoauth.ErrNoGrant, wantCause: errBoom,
		},
		{
			name: "a redirect address that cannot be parsed",
			flow: func(*testing.T) error {
				_, _, err := googleoauth.ParseRedirect("http://localhost/?code=a&state=b\x00")

				return err
			},
			sentinel: googleoauth.ErrRedirectNoCode, wantTexts: []string{"http://localhost/?code=a&state=b", "parse"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.flow(t)

			assertError(t, err, tt.sentinel, nil, tt.wantTexts...)

			cause := googleoauth.Cause(err, tt.sentinel)
			if cause == nil || errors.Is(cause, tt.sentinel) {
				t.Errorf("Cause(%v, %v) = %v, want a cause beside the sentinel", err, tt.sentinel, cause)
			}

			if tt.wantCause != nil && !errors.Is(cause, tt.wantCause) {
				t.Errorf("Cause(%v, %v) = %v, want it to wrap %v", err, tt.sentinel, cause, tt.wantCause)
			}

			if tt.wantRetrieveCode == "" {
				return
			}

			retrieve, ok := errors.AsType[*oauth2.RetrieveError](cause)
			if !ok || retrieve.ErrorCode != tt.wantRetrieveCode {
				t.Errorf("Cause(%v, %v) = %v, want the %s RetrieveError", err, tt.sentinel, cause, tt.wantRetrieveCode)
			}
		})
	}
}
