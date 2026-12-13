package googleoauth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// loopbackHeaderTimeout bounds the header read of the one-shot loopback
// redirect server: a browser answers in milliseconds or never.
const loopbackHeaderTimeout = 5 * time.Second

// loopbackShutdownBound bounds the graceful drain of the redirect server
// when the flow ends: no browser tab may hold the process hostage.
const loopbackShutdownBound = time.Second

// loopbackNoRedirectHint names the fix for a loopback sign-in whose client
// can receive no redirect on the bound listener: a web client cannot use
// loopback, so the address must be registered or a Desktop client used.
const loopbackNoRedirectHint = "a web client cannot use loopback; register the address or use a Desktop client"

// loopbackReceiver is the one-shot loopback redirect server of a running
// loopback sign-in: it answers the browser's redirect on the bound listener
// and hands the redirect's authorization code to exactly one waiting
// caller.
type loopbackReceiver struct {
	listener net.Listener
	server   *http.Server
	code     chan string
	serveErr chan error
}

// RunLoopbackSignIn runs a full sign-in with the redirect received on a
// loopback listener: it binds a random free port on 127.0.0.1, mints the
// sign-in for that address, prints the authorization URL for the user to
// open in a browser, and waits for Google's redirect to complete the
// sign-in. It returns when the redirect arrived (granted or declined), the
// redirect server failed, or ctx was done: a receiver that could not run or
// finish is ErrLoopback, a declined sign-in is ErrRedirectNoCode, and the
// completion answers its own sentinels. Every exit shuts the server
// down, closes the listener and clears the store's sign-in record: the
// process that started the loopback sign-in is the only one that can finish
// it, so no record may outlive the flow.
func (c Client) RunLoopbackSignIn(ctx context.Context, store Store, opts SignInOptions, out io.Writer) error {
	if store == nil {
		return errNilStore
	}

	if out == nil {
		return errNilWriter
	}

	receiver, err := bindLoopbackReceiver(ctx)
	if err != nil {
		return err
	}

	defer receiver.shutdown(ctx, store)

	callback := c.CallbackFor(receiver.callbackURL())
	if callback == "" {
		return fmt.Errorf("%w: %s", ErrNoRedirectURI, loopbackNoRedirectHint)
	}

	opts.CallbackURL = callback

	signin, err := c.BeginSignIn(ctx, store, opts)
	if err != nil {
		return err
	}

	if err := printSignInURL(out, signin.AuthURL, callback); err != nil {
		return err
	}

	receiver.serve(loopbackHandler(ctx, store, receiver.code))

	return receiver.await(ctx, c, store, signin.State)
}

// bindLoopbackReceiver binds the loopback redirect listener of a sign-in: a
// random free port on 127.0.0.1, bound through ctx so a cancelled context
// aborts the bind.
func bindLoopbackReceiver(ctx context.Context) (*loopbackReceiver, error) {
	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("%w: bind loopback redirect listener: %w", ErrLoopback, err)
	}

	return &loopbackReceiver{ //nolint:exhaustruct_v5 // the server starts only after the sign-in URL is printed
		listener: listener,
		code:     make(chan string, 1),
		serveErr: make(chan error, 1),
	}, nil
}

// callbackURL is the loopback address the browser is sent back to: the bare
// origin of the bound listener, where the receiver answers at its root.
func (r *loopbackReceiver) callbackURL() string {
	return "http://" + r.listener.Addr().String()
}

// serve starts answering redirects in the background and reports a serve
// failure other than the graceful shutdown on the receiver's error channel.
func (r *loopbackReceiver) serve(handler http.Handler) {
	r.server = &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: loopbackHeaderTimeout,
	}

	go func() {
		if err := r.server.Serve(r.listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			r.serveErr <- err
		}
	}()
}

// await waits for exactly one of the browser redirect's code, the redirect
// server's failure, or the caller's context, then completes the sign-in
// with the code. An empty code means Google redirected without one: the
// sign-in was declined.
func (r *loopbackReceiver) await(ctx context.Context, client Client, store Store, state string) error {
	select {
	case code := <-r.code:
		if code == "" {
			return fmt.Errorf("%w: the sign-in was declined", ErrRedirectNoCode)
		}

		return client.CompleteSignInWithCode(ctx, store, code, state)
	case err := <-r.serveErr:
		return fmt.Errorf("%w: redirect server: %w", ErrLoopback, err)
	case <-ctx.Done():
		return fmt.Errorf("%w: wait for the sign-in redirect: %w", ErrLoopback, ctx.Err())
	}
}

// shutdown stops the loopback receiver, best effort: by the time it runs
// the flow has already succeeded or failed for its own reasons. The server
// drains within a second, the listener closes, and the sign-in record is
// cleared with a context that survives the caller's cancellation.
func (r *loopbackReceiver) shutdown(ctx context.Context, store Store) {
	if r.server != nil {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loopbackShutdownBound)
		defer cancel()

		_ = r.server.Shutdown(shutdownCtx)
	}

	_ = r.listener.Close()
	_ = store.ClearSignIn(context.WithoutCancel(ctx))
}

// loopbackHandler answers every path and method the browser sends: a
// redirect whose state does not match the stored sign-in record is refused
// with 403 and the no-sign-in page (nothing is consumed, the in-flight
// sign-in survives), a matching redirect hands its authorization code (""
// when Google sent the user back without one) to the waiting flow and gets
// the granted or declined page. A failed page write never aborts the flow.
func loopbackHandler(ctx context.Context, store Store, code chan<- string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		state := request.URL.Query().Get("state")
		if !MatchesSignIn(ctx, store, state) {
			answerCourtesyPage(writer, courtesyNoSignIn, http.StatusForbidden)

			return
		}

		authorizationCode := request.URL.Query().Get("code")

		// The first matching redirect wins; a browser retry or a second tab
		// must not park a handler on a channel nobody reads any more.
		select {
		case code <- authorizationCode:
		default:
		}

		kind := courtesyGranted
		if authorizationCode == "" {
			kind = courtesyDeclined
		}

		answerCourtesyPage(writer, kind, http.StatusOK)
	})
}

// courtesyKind selects the courtesy page the receiver answers the browser
// with.
type courtesyKind int

const (
	// courtesyGranted answers a redirect that carried an authorization code.
	courtesyGranted courtesyKind = iota

	// courtesyDeclined answers a redirect Google sent without one: the user
	// declined consent.
	courtesyDeclined

	// courtesyNoSignIn answers a request whose state matches no sign-in in
	// flight: a stale tab, a manual visit, a retry after the flow finished.
	courtesyNoSignIn
)

// answerCourtesyPage writes one courtesy page with its status. A failed
// write never aborts the flow; the browser tab just stays blank.
func answerCourtesyPage(writer http.ResponseWriter, kind courtesyKind, status int) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.WriteHeader(status)
	_, _ = fmt.Fprint(writer, courtesyPage(kind))
}

// courtesyPage renders the page the browser tab shows after the receiver
// answered: a title for the tab, a headline and a message for the user,
// colored by the page kind. Self-contained: no scripts, no external
// resources, and a dark variant that follows the browser's preference.
func courtesyPage(kind courtesyKind) string {
	var page struct {
		class, title, headline, message string
	}

	switch kind {
	case courtesyGranted:
		page.class = "granted"
		page.title = "Sign-in granted"
		page.headline = "Access granted"
		page.message = "You can return to the terminal. This tab can be closed."
	case courtesyDeclined:
		page.class = "declined"
		page.title = "Sign-in declined"
		page.headline = "Access not granted"
		page.message = "Nothing was shared. You can close this tab."
	case courtesyNoSignIn:
		page.class = "idle"
		page.title = "No sign-in waiting"
		page.headline = "No sign-in is waiting here"
		page.message = "This address receives a sign-in redirect once. If you already granted access, " +
			"the sign-in is complete and you can close this tab."
	}

	return fmt.Sprintf(courtesyPageTemplate, page.title, page.class, page.headline, page.message)
}

// courtesyPageTemplate is the shell of the courtesy pages: a centered card
// on a quiet background, system fonts, no scripts and no external
// resources.
const courtesyPageTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<style>
:root { color-scheme: light dark }
body { margin: 0; min-height: 100vh; display: grid; place-items: center;
    font: 16px/1.5 system-ui, sans-serif; background: #f4f5f7; color: #17191c }
main { max-width: 28rem; margin: 1rem; padding: 2.5rem 2rem; text-align: center;
    background: #fff; border-radius: 12px; box-shadow: 0 1px 4px #00000014 }
h1 { font-size: 1.25rem; margin: 0 0 .5rem }
p { margin: 0; color: #55595f }
.granted h1 { color: #0a7d33 }
.declined h1 { color: #9a5b00 }
@media (prefers-color-scheme: dark) {
    body { background: #17191c; color: #e8eaed }
    main { background: #212428; box-shadow: none }
    p { color: #a8adb3 }
    .granted h1 { color: #4cc272 }
    .declined h1 { color: #e0a44a }
}
</style>
</head>
<body class="%s">
<main>
<h1>%s</h1>
<p>%s</p>
</main>
</body>
</html>
`

// printSignInURL writes the authorization URL of the sign-in to out, so the
// user can open it in a browser, then names the address the browser is sent
// back to while the flow waits for it.
func printSignInURL(out io.Writer, authURL, callbackURL string) error {
	if _, err := fmt.Fprintf(out, "Open this URL in a browser and grant access:\n\n%s\n\n", authURL); err != nil {
		return fmt.Errorf("%w: print sign-in URL: %w", ErrLoopback, err)
	}

	if _, err := fmt.Fprintf(out, "Waiting for the browser to return to %s ...\n", callbackURL); err != nil {
		return fmt.Errorf("%w: print waiting notice: %w", ErrLoopback, err)
	}

	return nil
}
