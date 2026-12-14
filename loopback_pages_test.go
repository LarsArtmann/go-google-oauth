package googleoauth_test

// The loopback receiver's user-facing answers: the courtesy pages the
// browser tab shows after a redirect (granted, declined, no sign-in
// waiting) and the waiting line the flow prints under the sign-in URL.

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// assertPageFragment fails the test unless page carries every fragment.
func assertPageFragment(t *testing.T, page string, fragments ...string) {
	t.Helper()

	for _, fragment := range fragments {
		if !strings.Contains(page, fragment) {
			t.Errorf("page %q, want the fragment %q", page, fragment)
		}
	}
}

func TestRunLoopbackSignInStateMismatchAnswers403(t *testing.T) {
	t.Parallel()

	out := &loopbackOut{}
	server, _, tokenPath, errc := startLoopback(t, signOpts(""), out)

	_, issued := awaitAuthURL(t, out)
	code := server.BindCode(issued.Challenge)

	status, page := browserGet(t, issued.RedirectURI+"/?code="+code+"&state=not-the-minted-state")

	if status != http.StatusForbidden {
		t.Errorf("forged redirect answer = %d, want 403", status)
	}

	assertPageFragment(t, page,
		"<title>No sign-in waiting</title>",
		"No sign-in is waiting here",
		"the sign-in is complete and you can close this tab",
	)

	select {
	case err := <-errc:
		t.Fatalf("flow returned on a forged redirect: %v", err)
	case <-time.After(200 * time.Millisecond):
	}

	status, page = browserGet(t, googletest.RedirectURL(issued, code))
	if status != http.StatusOK || !strings.Contains(page, "Access granted") {
		t.Errorf("right redirect answer = %d %q, want 200 with the granted page", status, page)
	}

	if err := <-errc; err != nil {
		t.Fatalf("RunLoopbackSignIn failed: %v", err)
	}

	assertMissing(t, tokenPath+".state", true)
}

func TestRunLoopbackSignInDeclined(t *testing.T) {
	t.Parallel()

	out := &loopbackOut{}
	_, _, tokenPath, errc := startLoopback(t, signOpts(""), out)

	_, issued := awaitAuthURL(t, out)
	status, page := browserGet(t, googletest.RedirectURL(issued, ""))

	if status != http.StatusOK {
		t.Errorf("declined answer = %d, want 200", status)
	}

	assertPageFragment(t, page,
		"<title>Sign-in declined</title>",
		"Access not granted",
		"Nothing was shared",
	)

	assertError(t, <-errc, googleoauth.ErrRedirectNoCode, nil, "the sign-in was declined")
	assertMissing(t, tokenPath+".state", true)
	assertMissing(t, tokenPath, true)
}

func TestRunLoopbackSignInFaviconProbeAnswersNoSignIn(t *testing.T) {
	t.Parallel()

	out := &loopbackOut{}
	server, _, tokenPath, errc := startLoopback(t, signOpts(""), out)

	_, issued := awaitAuthURL(t, out)
	code := server.BindCode(issued.Challenge)

	for _, path := range []string{"/favicon.ico", "/robots.txt", "/"} {
		status, page := browserGet(t, issued.RedirectURI+path)
		if status != http.StatusForbidden || !strings.Contains(page, "No sign-in waiting") {
			t.Errorf("probe %s answer = %d %q, want 403 with the no-sign-in page", path, status, page)
		}
	}

	status, page := browserGet(t, googletest.RedirectURL(issued, code))
	if status != http.StatusOK || !strings.Contains(page, "Access granted") {
		t.Errorf("real redirect after probes answer = %d %q, want 200 granted", status, page)
	}

	if err := <-errc; err != nil {
		t.Fatalf("RunLoopbackSignIn failed after probes: %v", err)
	}

	assertMissing(t, tokenPath+".state", true)
}

func TestRunLoopbackSignInPrintsWaitingLine(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t))
	store, _ := newStore(t)
	out := &loopbackOut{}
	ctx, cancel := context.WithCancel(t.Context())

	defer cancel()

	errc := make(chan error, 1)
	go func() { errc <- client.RunLoopbackSignIn(ctx, store, signOpts(""), out) }()

	_, issued := awaitAuthURL(t, out)

	want := "Waiting for the browser to return to " + issued.RedirectURI
	if !strings.Contains(out.String(), want) {
		t.Errorf("output %q, want the waiting line %q", out.String(), want)
	}
}

func TestRunLoopbackSignInNilWriterIsAnError(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t))
	store, tokenPath := newStore(t)

	err := client.RunLoopbackSignIn(t.Context(), store, signOpts(""), nil)

	if err == nil || !strings.Contains(err.Error(), "output writer is nil") {
		t.Errorf("error = %v, want one whose text contains %q", err, "output writer is nil")
	}

	assertMissing(t, tokenPath+".state", true)
	assertMissing(t, tokenPath, true)
}
