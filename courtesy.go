package googleoauth

import (
	"fmt"
	"net/http"
)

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
