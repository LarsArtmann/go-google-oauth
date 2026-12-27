package googleoauth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// pastePrompt is the line the paste flow prints whenever it waits for the
// redirect address.
const pastePrompt = "Paste the redirect address here: "

// pasteStrayHint names what the paste flow takes, for an operator who
// pasted anything else, before the flow asks again.
const pasteStrayHint = "That is not the redirect address: " +
	"paste the whole address from the address bar, the one that carries code= and state=."

// consentRefusedHint names the fix for a consent the user refused.
const consentRefusedHint = "run the sign-in again and grant access when Google asks"

// errNilRead answers a RunPasteSignIn call without a read function: the
// redirect address can only arrive through it.
var errNilRead = errors.New("googleoauth: read is nil; pass a function that returns the next pasted line")

// RunPasteSignIn runs a full sign-in whose redirect the operator pastes
// back: the headless counterpart of RunLoopbackSignIn, for a host with no
// browser and no address Google could return to. It mints the sign-in (the
// client file must register a redirect, or SignInOptions.CallbackURL names
// one), prints the authorization URL and what to paste back, then reads
// lines through read (a blocking stdin read, for example) until one finishes
// the sign-in.
//
// An empty line, or an address ParseRedirect reads no code or no state from
// (ErrRedirectNoCode, ErrRedirectNoState), is a stray paste: the flow says
// so and asks again. An address carrying an OAuth error, the answer to a
// consent the user refused, ends the flow with ErrConsentRefused and
// Google's error text beside it. Every other outcome flows out as it is:
// BeginSignIn's own failure, then the sentinel of the completion step that
// failed (ErrNoSignIn, ErrStaleSignIn, ErrExchange, ErrNoRefreshToken,
// ErrStoreWrite). A failed print or prompt is ErrPaste, and so is a read
// that reports an error (a closed stdin among them) and a ctx that ends
// while the flow waits, the cause beside it (errors.Is still sees
// context.Canceled or context.DeadlineExceeded, and the read's own error).
// A cancelled ctx abandons a read that is still blocking: its goroutine
// ends with the process, which matches the CLI lifetime the flow is
// written for.
//
// Unlike the loopback flow, no exit clears the sign-in record: a stray
// paste, a refused consent and an ended ctx all leave it, and only the
// completion of a matching redirect consumes it, so the operator can retry
// or finish the sign-in in a later run. Nothing is printed on success; the
// caller owns that line.
func (c Client) RunPasteSignIn(
	ctx context.Context,
	store Store,
	opts SignInOptions,
	out io.Writer,
	read func() (string, error),
) error {
	if out == nil {
		return errNilWriter
	}

	if read == nil {
		return errNilRead
	}

	signin, err := c.BeginSignIn(ctx, store, opts)
	if err != nil {
		return err
	}

	if err := printPasteInstructions(out, signin.AuthURL); err != nil {
		return err
	}

	return c.awaitPastedRedirect(ctx, store, out, read)
}

// printPasteInstructions writes the authorization URL to open, then what
// comes back: the address Google sends the browser to, named by the prefix
// the authorization URL asks for when it carries one. Nothing has to load
// at that address: the grant rides in the address itself.
func printPasteInstructions(out io.Writer, authURL string) error {
	if _, err := fmt.Fprintf(out, "Open this URL in a browser and grant access:\n\n%s\n\n", authURL); err != nil {
		return fmt.Errorf("%w: print sign-in URL: %w", ErrPaste, err)
	}

	text := "Then copy the whole address the browser landed on once you granted access."
	if redirect := redirectAddress(authURL); redirect != "" {
		text = "Google then sends the browser to an address that starts with " + redirect +
			". That page usually does not load (nothing listens for it there), which is expected: " +
			"the grant rides in the address itself. Copy the whole address from the address bar."
	}

	if _, err := fmt.Fprintln(out, text); err != nil {
		return fmt.Errorf("%w: print paste instructions: %w", ErrPaste, err)
	}

	return nil
}

// redirectAddress returns the redirect URI the authorization URL asks Google
// to send the browser to, or "" when the URL names none.
func redirectAddress(authURL string) string {
	parsed, err := url.Parse(authURL)
	if err != nil {
		return ""
	}

	return parsed.Query().Get("redirect_uri")
}

// awaitPastedRedirect prompts until one pasted line finishes the sign-in
// or ctx is done. The hint of a stray paste is best effort, like the
// loopback receiver's courtesy page; a failed prompt ends the flow.
func (c Client) awaitPastedRedirect(
	ctx context.Context,
	store Store,
	out io.Writer,
	read func() (string, error),
) error {
	for {
		if _, err := fmt.Fprint(out, pastePrompt); err != nil {
			return fmt.Errorf("%w: print the paste prompt: %w", ErrPaste, err)
		}

		line, err := readPastedLine(ctx, read)
		if err != nil {
			return err
		}

		askAgain, err := c.completePasted(ctx, store, line, out)
		if err != nil {
			return err
		}

		if !askAgain {
			return nil
		}
	}
}

// readPastedLine hands the caller read's next line, or the flow's error once
// ctx ends or read reports one (ErrPaste beside it). The read runs on its
// own goroutine because a read waiting on a terminal ignores the context: a
// cancelled flow returns at once, and the goroutine it abandons ends with
// the process. Should the abandoned read still answer, the buffered channel
// takes it without parking the goroutine.
func readPastedLine(ctx context.Context, read func() (string, error)) (string, error) {
	lines := make(chan result, 1)

	go func() {
		line, err := read()

		select {
		case lines <- result{line: line, err: err}:
		case <-ctx.Done():
		}
	}()

	select {
	case res := <-lines:
		if res.err != nil {
			return "", fmt.Errorf("%w: read the pasted redirect: %w", ErrPaste, res.err)
		}

		return res.line, nil
	case <-ctx.Done():
		return "", fmt.Errorf("%w: wait for the pasted redirect: %w", ErrPaste, ctx.Err())
	}
}

// result is one answer of the caller's read seam.
type result struct {
	line string
	err  error
}

// completePasted finishes the sign-in with one pasted line. askAgain
// reports a stray paste: an empty line, or an address ParseRedirect reads no
// code or no state from, which gets the hint and costs nothing. An address
// carrying an OAuth error is a refused consent, detected before the
// completion, whose ParseRedirect would read it as a redirect without a
// code. Everything else is the completion's own answer.
func (c Client) completePasted(ctx context.Context, store Store, line string, out io.Writer) (bool, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return true, nil
	}

	if query, refused := consentRefused(line); refused {
		return false, fmt.Errorf("%w: %w; %s", ErrConsentRefused, refusalCause(query), consentRefusedHint)
	}

	err := c.CompleteSignIn(ctx, store, line)
	if err == nil {
		return false, nil
	}

	if !errors.Is(err, ErrRedirectNoCode) && !errors.Is(err, ErrRedirectNoState) {
		return false, err
	}

	_, _ = fmt.Fprintln(out, pasteStrayHint)

	return true, nil
}

// consentRefused reports whether a pasted line is Google's answer to a
// consent the user refused: a redirect address that carries an error
// parameter in place of the code. It hands back the query it carries.
func consentRefused(line string) (url.Values, bool) {
	parsed, err := url.Parse(line)
	if err != nil {
		return nil, false
	}

	query := parsed.Query()

	return query, query.Has("error")
}

// refusalCause is the cause beside ErrConsentRefused: Google's own answer,
// the error code the redirect carries and its description when Google sent
// one.
func refusalCause(query url.Values) error {
	code, description := query.Get("error"), query.Get("error_description")
	if code == "" {
		code = "error" // the redirect carried an error parameter with no code
	}

	if description == "" {
		return errors.New(
			code,
		) //nolint:err113 // Google's refusal text is data beside ErrConsentRefused; consumers classify by the sentinel, never by this text
	}

	return errors.New(
		code + ": " + description,
	) //nolint:err113 // see above: the text is Google's answer, not a matchable error
}
