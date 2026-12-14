package googletest

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
)

// The OAuth grant types the fake endpoint answers.
const (
	grantAuthorizationCode = "authorization_code"
	grantRefreshToken      = "refresh_token"
)

// tokenExpiresIn is the expires_in of every answered token, one hour.
const tokenExpiresIn = 3600

// Exchange is one answered authorization_code grant: the code, the verifier
// the exchange carried ("" when none) and the redirect URI the exchange
// named.
type Exchange struct {
	Code        string
	Verifier    string
	RedirectURI string
}

// Refresh is one answered refresh_token grant.
type Refresh struct {
	RefreshToken string
}

// IssuedAuth is what an authorization URL asks for: the state, the PKCE
// challenge and the redirect URI Google was told to return to.
type IssuedAuth struct {
	State       string
	Challenge   string
	RedirectURI string
}

// tokenResponse is the JSON of a successful token answer, in RFC 6749's own
// shape.
//
//nolint:tagliatelle // RFC 6749 spells the token answer snake_case
type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

// errorResponse is the JSON of a failed token answer.
type errorResponse struct {
	Error string `json:"error"`
}

// ParseAuthURL reads the sign-in request an authorization URL carries: the
// state, the code_challenge ("" when the URL carries none) and the
// redirect_uri from its query.
func ParseAuthURL(authURL string) (IssuedAuth, error) {
	parsed, err := url.Parse(authURL)
	if err != nil {
		return IssuedAuth{}, fmt.Errorf("parse auth URL %s: %w", authURL, err)
	}

	query := parsed.Query()

	return IssuedAuth{
		State:       query.Get("state"),
		Challenge:   query.Get("code_challenge"),
		RedirectURI: query.Get("redirect_uri"),
	}, nil
}

// RedirectURL builds the redirect address Google sends the browser back to:
// "<RedirectURI>/?code=<code>&state=<state>".
func RedirectURL(issued IssuedAuth, code string) string {
	return issued.RedirectURI + "/?code=" + url.QueryEscape(code) + "&state=" + url.QueryEscape(issued.State)
}

// BindCode returns a fresh single use authorization code, bound to
// challenge: only an exchange whose code_verifier hashes (S256) to the
// challenge redeems it. A challenge of "" binds a legacy code, redeemed only
// by an exchange that carries no code_verifier.
func (s *TokenServer) BindCode(challenge string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	code := fmt.Sprintf("code-%d", len(s.bound)+1)
	s.bound[code] = challenge

	return code
}

// serveToken answers one token request: a form encoded POST on any path,
// authenticated with the fixture client from the Basic Authorization header
// or from the client_id and client_secret form fields.
func (s *TokenServer) serveToken(writer http.ResponseWriter, request *http.Request) {
	if err := request.ParseForm(); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request")

		return
	}

	if !credentialsOK(request) {
		writeError(writer, http.StatusUnauthorized, "invalid_client")

		return
	}

	switch request.Form.Get("grant_type") {
	case grantAuthorizationCode:
		s.withGrantLock(writer, request, s.serveExchange)
	case grantRefreshToken:
		s.withGrantLock(writer, request, s.serveRefresh)
	default:
		writeError(writer, http.StatusBadRequest, "unsupported_grant_type")
	}
}

// withGrantLock runs answer for a recognized grant, with s.mu held, unless an
// injected FailWith answers the request instead. An unrecognized grant never
// reaches here: it keeps answering unsupported_grant_type.
func (s *TokenServer) withGrantLock(
	writer http.ResponseWriter,
	request *http.Request,
	answer func(http.ResponseWriter, *http.Request),
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.failWith != "" {
		writeError(writer, http.StatusBadRequest, s.failWith)

		return
	}

	answer(writer, request)
}

// credentialsOK reports whether the request authenticates the fixed fixture
// client: the Basic Authorization header when present, otherwise the
// client_id and client_secret form fields.
func credentialsOK(request *http.Request) bool {
	clientID, clientSecret, ok := request.BasicAuth()
	if !ok {
		clientID = request.Form.Get("client_id")
		clientSecret = request.Form.Get("client_secret")
	}

	return clientID == testClientID && clientSecret == testClientSecret
}

// serveExchange answers one authorization_code grant, with s.mu held: a
// bound, unredeemed code with a matching verifier (or without a verifier for
// a legacy code) and a redirect_uri.
func (s *TokenServer) serveExchange(writer http.ResponseWriter, request *http.Request) {
	code := request.Form.Get("code")
	if _, bound := s.bound[code]; !bound || s.used[code] {
		writeError(writer, http.StatusBadRequest, "invalid_grant")

		return
	}

	verifier := request.Form.Get("code_verifier")
	if !verifierRedeems(verifier, s.bound[code]) {
		writeError(writer, http.StatusBadRequest, "invalid_grant")

		return
	}

	redirectURI := request.Form.Get("redirect_uri")
	if redirectURI == "" {
		writeError(writer, http.StatusBadRequest, "invalid_grant")

		return
	}

	s.used[code] = true
	s.exchanges = append(s.exchanges, Exchange{Code: code, Verifier: verifier, RedirectURI: redirectURI})

	s.issueToken(writer, true)
}

// serveRefresh answers one refresh_token grant, with s.mu held: any
// non-empty refresh token is accepted, so tests may seed a grant without a
// sign-in.
func (s *TokenServer) serveRefresh(writer http.ResponseWriter, request *http.Request) {
	refreshToken := request.Form.Get("refresh_token")
	if refreshToken == "" {
		writeError(writer, http.StatusBadRequest, "invalid_grant")

		return
	}

	s.refreshes = append(s.refreshes, Refresh{RefreshToken: refreshToken})

	s.issueToken(writer, false)
}

// issueToken answers with a fresh access token, numbered in issue order, and
// a refresh token when wantRefresh and none is withheld. Callers run with
// s.mu held.
func (s *TokenServer) issueToken(writer http.ResponseWriter, wantRefresh bool) {
	number := len(s.issued) + 1
	accessToken := fmt.Sprintf("access-%d", number)
	s.issued = append(s.issued, accessToken)

	answer := tokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    tokenExpiresIn,
		RefreshToken: "",
	}

	if wantRefresh && !s.withhold {
		answer.RefreshToken = fmt.Sprintf("refresh-%d", number)
	}

	writeJSON(writer, http.StatusOK, answer)
}

// verifierRedeems reports whether the code_verifier of an exchange redeems a
// code bound to challenge: a challenge bound code needs the verifier whose
// S256 hash is the challenge, and a legacy code (bound to "") needs no
// verifier at all.
func verifierRedeems(verifier, challenge string) bool {
	if challenge == "" {
		return verifier == ""
	}

	return s256Challenge(verifier) == challenge
}

// s256Challenge is the PKCE S256 challenge of verifier: BASE64URL without
// padding of SHA-256 over the verifier.
func s256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// writeJSON writes answer as the JSON body of a response with status.
func writeJSON(writer http.ResponseWriter, status int, answer any) {
	body, err := json.Marshal(answer)
	if err != nil {
		http.Error(writer, "encode answer", http.StatusInternalServerError)

		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = writer.Write(body)
}

// writeError writes a failed token answer: a JSON body {"error": code} with
// status.
func writeError(writer http.ResponseWriter, status int, code string) {
	writeJSON(writer, status, errorResponse{Error: code})
}
