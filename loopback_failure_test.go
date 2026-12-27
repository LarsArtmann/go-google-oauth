package googleoauth

// The two loopback failures no external test can force: a listener that
// cannot bind, and a redirect server that fails at once. They override the
// client's listen seam, so they live inside the package.

import (
	"context"
	"errors"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-google-oauth/googletest"
)

// loopbackScopes is the scope the loopback failure tests ask consent for.
var loopbackScopes = []string{"https://www.googleapis.com/auth/gmail.modify"}

// loopbackTestClient loads a client against the fake Google's fixture
// credentials file, so the test can override its listen seam.
func loopbackTestClient(t *testing.T) Client {
	t.Helper()

	server := googletest.NewTokenServer(t)

	path := server.WriteCredentials(t)

	client, err := LoadClient(path)
	if err != nil {
		t.Fatalf("LoadClient(%s) failed: %v", path, err)
	}

	return client
}

func TestRunLoopbackSignInFailedBindIsErrLoopback(t *testing.T) {
	t.Parallel()

	client := loopbackTestClient(t)

	bindErr := errors.New("bind: the port is taken")

	client.listenLoopback = func(context.Context) (net.Listener, error) { return nil, bindErr }

	store := NewFileStore(filepath.Join(t.TempDir(), "token.json"))

	err := client.RunLoopbackSignIn(t.Context(), store, SignInOptions{Scopes: loopbackScopes}, io.Discard)

	if !errors.Is(err, ErrLoopback) || !errors.Is(err, bindErr) {
		t.Errorf("RunLoopbackSignIn = %v, want ErrLoopback keeping the bind error %v", err, bindErr)
	}

	if !strings.Contains(err.Error(), "bind loopback redirect listener") {
		t.Errorf("RunLoopbackSignIn = %v, want the failed bind named", err)
	}

	if _, loadErr := store.LoadSignIn(t.Context()); !errors.Is(loadErr, ErrNoSignIn) {
		t.Errorf("store holds %v after a failed bind, want no sign-in record", loadErr)
	}
}

func TestRunLoopbackSignInFailedRedirectServerIsErrLoopback(t *testing.T) {
	t.Parallel()

	client := loopbackTestClient(t)

	bindConfig := net.ListenConfig{}

	listener, err := bindConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("bind the test listener: %v", err)
	}

	_ = listener.Close()

	client.listenLoopback = func(context.Context) (net.Listener, error) { return listener, nil }

	store := NewFileStore(filepath.Join(t.TempDir(), "token.json"))

	err = client.RunLoopbackSignIn(t.Context(), store, SignInOptions{Scopes: loopbackScopes}, io.Discard)

	if !errors.Is(err, ErrLoopback) {
		t.Errorf("RunLoopbackSignIn = %v, want ErrLoopback", err)
	}

	if !strings.Contains(err.Error(), "redirect server") {
		t.Errorf("RunLoopbackSignIn = %v, want the redirect server failure named", err)
	}

	if _, loadErr := store.LoadSignIn(t.Context()); !errors.Is(loadErr, ErrNoSignIn) {
		t.Errorf("store holds %v after the failed flow, want the record cleared", loadErr)
	}
}
