package googleoauth_test

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// The lines the paste flow prints while it waits; the flow owns no success
// line, so the prompt is its last word.
const (
	pastePrompt    = "Paste the redirect address here: "
	pasteStrayHint = "That is not the redirect address: "
)

// readNothing is a read seam that never has a line.
var readNothing = func() string { return "" }

// pasteRun is a started paste flow: the fake Google behind it, the store
// with its paths, the flow's output, the channel its read seam takes lines
// from, and the channel its error arrives on.
type pasteRun struct {
	server     *googletest.TokenServer
	store      googleoauth.FileStore
	tokenPath  string
	recordPath string
	out        *loopbackOut
	lines      chan string
	errc       chan error
}

// startPaste runs the paste flow in a goroutine against a fresh fake Google
// and a client registered for redirectURIs. Its read seam takes the lines
// the test sends on run.lines and gives up once ctx ends, so no test leaves
// a reader behind.
func startPaste(t *testing.T, ctx context.Context, redirectURIs ...string) *pasteRun {
	t.Helper()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, redirectURIs...)
	store, tokenPath := newStore(t)

	run := &pasteRun{
		server: server, store: store, tokenPath: tokenPath, recordPath: tokenPath + ".state",
		out: &loopbackOut{}, lines: make(chan string), errc: make(chan error, 1),
	}

	read := func() string {
		select {
		case line := <-run.lines:
			return line
		case <-ctx.Done():
			return ""
		}
	}

	go func() { run.errc <- client.RunPasteSignIn(ctx, store, signOpts(""), run.out, read) }()

	return run
}

// redirect waits for the flow to print its sign-in URL, binds a code to its
// challenge and returns the redirect address Google would send the browser
// to, with the sign-in request it answers.
func (r *pasteRun) redirect(t *testing.T) (string, googletest.IssuedAuth) {
	t.Helper()

	_, issued := awaitAuthURL(t, r.out)

	return googletest.RedirectURL(issued, r.server.BindCode(issued.Challenge)), issued
}

// awaitOutput polls the flow's output until text was printed.
func awaitOutput(t *testing.T, out *loopbackOut, text string) {
	t.Helper()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && !strings.Contains(out.String(), text) {
		time.Sleep(10 * time.Millisecond)
	}

	if !strings.Contains(out.String(), text) {
		t.Fatalf("the flow did not print %q within 10s: %q", text, out.String())
	}
}

func TestRunPasteSignInFullDance(t *testing.T) {
	t.Parallel()

	run := startPaste(t, t.Context(), "http://localhost")
	redirect, issued := run.redirect(t)
	run.lines <- redirect

	if err := <-run.errc; err != nil {
		t.Fatalf("RunPasteSignIn failed: %v (output %q)", err, run.out.String())
	}

	token, err := run.store.LoadGrant(t.Context())
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	exchanges := run.server.Exchanges()
	if len(exchanges) != 1 || exchanges[0].RedirectURI != issued.RedirectURI {
		t.Errorf("exchanges = %+v, want one with the client's redirect %s", exchanges, issued.RedirectURI)
	}

	if token.RefreshToken != "refresh-1" {
		t.Errorf("stored refresh token = %q, want the fake's first", token.RefreshToken)
	}

	output := run.out.String()
	for _, want := range []string{"Open this URL in a browser and grant access:", "starts with " + issued.RedirectURI, pastePrompt} {
		if !strings.Contains(output, want) {
			t.Errorf("output lacks %q: %q", want, output)
		}
	}

	if !strings.HasSuffix(output, pastePrompt) {
		t.Errorf("output = %q, want it to end with the prompt: the caller owns the success line", output)
	}

	assertMissing(t, run.recordPath, true)
}

func TestRunPasteSignInStrayPasteAsksAgain(t *testing.T) {
	t.Parallel()

	run := startPaste(t, t.Context(), "http://localhost")
	redirect, issued := run.redirect(t)

	stray := []string{
		"   ",
		"not a redirect",
		issued.RedirectURI + "/?state=" + issued.State,    // a redirect without a code
		issued.RedirectURI + "/?code=some-code",           // a redirect without a state
		issued.RedirectURI + "/?code=a&state=b" + "\x00", // an address that cannot be parsed
	}

	for _, line := range stray {
		run.lines <- line
	}

	awaitOutput(t, run.out, pasteStrayHint)
	assertMissing(t, run.recordPath, false) // a stray paste costs nothing

	run.lines <- redirect

	if err := <-run.errc; err != nil {
		t.Fatalf("RunPasteSignIn failed after the stray pastes: %v (output %q)", err, run.out.String())
	}

	output := run.out.String()
	if got := strings.Count(output, pastePrompt); got != len(stray)+1 {
		t.Errorf("prompts = %d, want one per pasted line, %d: %q", got, len(stray)+1, output)
	}

	// The empty line gets the prompt alone; every other stray line the hint too.
	if got := strings.Count(output, pasteStrayHint); got != len(stray)-1 {
		t.Errorf("hints = %d, want one per stray line but the empty one, %d: %q", got, len(stray)-1, output)
	}

	if exchanges := run.server.Exchanges(); len(exchanges) != 1 {
		t.Errorf("exchanges = %+v, want only the right line to reach Google", exchanges)
	}

	assertMissing(t, run.recordPath, true)
}

func TestRunPasteSignInConsentRefused(t *testing.T) {
	t.Parallel()

	run := startPaste(t, t.Context(), "http://localhost")
	_, issued := run.redirect(t)

	query := url.Values{
		"error":             {"access_denied"},
		"error_description": {"The user denied the request"},
		"state":             {issued.State},
	}
	run.lines <- issued.RedirectURI + "/?" + query.Encode()

	err := <-run.errc
	assertError(t, err, googleoauth.ErrConsentRefused, nil,
		"access_denied", "The user denied the request", "run the sign-in again")

	for _, other := range []error{googleoauth.ErrRedirectNoCode, googleoauth.ErrPaste, googleoauth.ErrStaleSignIn} {
		if errors.Is(err, other) {
			t.Errorf("error = %v, want exactly one package sentinel, not %v", err, other)
		}
	}

	cause := googleoauth.Cause(err, googleoauth.ErrConsentRefused)
	if cause == nil || cause.Error() != "access_denied: The user denied the request" {
		t.Errorf("Cause = %v, want Google's error and description", cause)
	}

	// A refused consent is an answer, not a stray line: the flow never asked again.
	if output := run.out.String(); strings.Contains(output, pasteStrayHint) || strings.Count(output, pastePrompt) != 1 {
		t.Errorf("output = %q, want one prompt and no stray hint", output)
	}

	assertMissing(t, run.recordPath, false)
	assertMissing(t, run.tokenPath, true)

	if exchanges := run.server.Exchanges(); len(exchanges) != 0 {
		t.Errorf("exchanges = %+v, want none", exchanges)
	}
}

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

	read := func() string {
		<-unblock

		return ""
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

func TestRunPasteSignInForgedStateSurfacesStale(t *testing.T) {
	t.Parallel()

	run := startPaste(t, t.Context(), "http://localhost")
	_, issued := run.redirect(t)

	query := url.Values{"code": {run.server.BindCode(issued.Challenge)}, "state": {"another-sign-in"}}
	run.lines <- issued.RedirectURI + "/?" + query.Encode()

	// A stale redirect is the completion's own answer, not a stray paste.
	assertError(t, <-run.errc, googleoauth.ErrStaleSignIn, nil, "begin a new sign-in")
	assertMissing(t, run.recordPath, false)

	if output := run.out.String(); strings.Contains(output, pasteStrayHint) {
		t.Errorf("output = %q, want no stray hint for a stale redirect", output)
	}

	if exchanges := run.server.Exchanges(); len(exchanges) != 0 {
		t.Errorf("exchanges = %+v, want none", exchanges)
	}
}

func TestRunPasteSignInPrintFailureKeepsRecord(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
	store, tokenPath := newStore(t)

	err := client.RunPasteSignIn(t.Context(), store, signOpts(""), failingWriter{}, readNothing)

	assertError(t, err, googleoauth.ErrPaste, errWriteFailed, "print sign-in URL")
	assertMissing(t, tokenPath+".state", false)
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
		read       func() string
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
