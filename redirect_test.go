package googleoauth_test

import (
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
)

// redirectCase pins one ParseRedirect expectation; wantText names an extra
// fragment the error must carry.
type redirectCase struct {
	name        string
	redirectURL string
	wantCode    string
	wantState   string
	wantErr     error
	wantText    string
}

// runParseCase asserts one ParseRedirect row: an error carrying the wanted
// sentinel or text fragment, or the wanted decoded code and state.
func runParseCase(t *testing.T, tt redirectCase) {
	t.Helper()

	code, state, err := googleoauth.ParseRedirect(tt.redirectURL)

	switch {
	case err != nil && tt.wantErr == nil && tt.wantText == "":
		t.Fatalf("ParseRedirect(%s) failed: %v", tt.redirectURL, err)
	case tt.wantErr != nil:
		assertError(t, err, tt.wantErr, nil, tt.redirectURL, tt.wantText)
	case tt.wantText != "":
		assertError(t, err, nil, nil, tt.wantText)
	case code != tt.wantCode || state != tt.wantState:
		t.Errorf("code, state = %q, %q, want %q, %q", code, state, tt.wantCode, tt.wantState)
	}
}

func TestParseRedirect(t *testing.T) {
	t.Parallel()

	tests := []redirectCase{
		{name: "full URL", redirectURL: "http://localhost/?code=4/abc&state=s1", wantCode: "4/abc", wantState: "s1"},
		{name: "bare query string", redirectURL: "?code=4%2Fabc&state=s%2B1", wantCode: "4/abc", wantState: "s+1"},
		{name: "missing code", redirectURL: "http://localhost/?state=abc", wantErr: googleoauth.ErrRedirectNoCode},
		{name: "missing state", redirectURL: "http://localhost/?code=abc", wantErr: googleoauth.ErrRedirectNoState},
		{
			name: "unparseable", redirectURL: "http://localhost/?code=a&state=b\x00",
			wantErr: googleoauth.ErrRedirectNoCode, wantText: "parse",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			runParseCase(t, tt)
		})
	}
}
