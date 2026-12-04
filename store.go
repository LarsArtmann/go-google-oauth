package googleoauth

import (
	"context"

	"golang.org/x/oauth2"
)

// Store persists the grant and the in-flight sign-in record of one Google
// account. A Store lets a sign-in start in one process and finish in
// another: BeginSignIn saves the record through it and CompleteSignIn reads,
// consumes and replaces it with the grant.
//
// LoadGrant wraps ErrNoGrant and LoadSignIn wraps ErrNoSignIn when the store
// holds nothing readable, and both keep the cause inspectable (errors.Is
// reaches it through the wrapper). ClearSignIn never reports an absent
// record.
type Store interface {
	// LoadGrant returns the stored grant, or an error wrapping ErrNoGrant
	// when the store holds no readable grant (the cause is kept).
	LoadGrant(ctx context.Context) (*oauth2.Token, error)

	// SaveGrant stores token as the grant, replacing any grant saved
	// before.
	SaveGrant(ctx context.Context, token *oauth2.Token) error

	// LoadSignIn returns the stored sign-in record. The error wraps
	// ErrNoSignIn when the record is absent or unreadable; the cause tells
	// which.
	LoadSignIn(ctx context.Context) (SignInRecord, error)

	// SaveSignIn stores record as the in-flight sign-in record, replacing
	// any record saved before.
	SaveSignIn(ctx context.Context, record SignInRecord) error

	// ClearSignIn removes the sign-in record. A record that is not stored
	// is not an error, so clearing is idempotent.
	ClearSignIn(ctx context.Context) error
}

// SignInRecord is the in-flight state of one sign-in: the random state that
// ties a redirect address to this sign-in, the PKCE verifier paired with the
// authorization code, and the redirect URI Google was asked for.
type SignInRecord struct {
	// State ties the redirect address to this sign-in; an empty state never
	// matches.
	State string `json:"state"`

	// Verifier is the PKCE code verifier of the sign-in; "" marks a legacy
	// record from before PKCE, exchanged without a verifier.
	Verifier string `json:"verifier,omitempty"`

	// RedirectURI is the redirect URI Google was asked for; "" means the
	// operator pastes the redirect address and the client's default
	// redirect applies at completion.
	RedirectURI string `json:"redirect_uri,omitempty"` //nolint:tagliatelle // snake_case mirrors Google's own redirect_uri field
}
