package googleoauth

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"net"
	"net/url"
	"os"
	"slices"
	"strings"

	"golang.org/x/oauth2"
)

// googleEndpoint is Google's production OAuth endpoint, used when the
// credentials file does not name both an auth_uri and a token_uri.
//
//nolint:gochecknoglobals // static endpoint, mirrors oauth2/google.Endpoint
var googleEndpoint = oauth2.Endpoint{
	AuthURL:  "https://accounts.google.com/o/oauth2/auth",
	TokenURL: "https://oauth2.googleapis.com/token", //#nosec G101 -- an address, not a credential
}

// The fixes for a credentials file no client can be loaded from, named in
// the error so the operator reading it knows what to do next.
const (
	// credentialsFileHint names the fix for a credentials file that could not
	// be read or decoded.
	credentialsFileHint = "the file must be the client_secret.json downloaded from the Cloud Console"

	// noCredentialsDetail names why a decoded credentials file is still
	// unusable, and the fix.
	noCredentialsDetail = "it has no installed or web entry, or an empty client_id or client_secret; " +
		"download the file again from the Cloud Console"
)

// Client is a Google OAuth app as its Cloud Console credentials file
// describes it: the credentials, the token endpoint, the client kind
// (installed or web) and the registered redirect URIs.
type Client struct {
	id        string
	secret    string
	endpoint  oauth2.Endpoint
	installed bool
	redirects []string

	// listenLoopback binds the loopback receiver's listener; nil binds the
	// real one. The tests of this package override it to force a failed
	// bind or a failing redirect server.
	listenLoopback func(context.Context) (net.Listener, error)
}

// credentialsFile is the shape of Google's client_secret.json download.
type credentialsFile struct {
	Installed *credentialsEntry `json:"installed"`
	Web       *credentialsEntry `json:"web"`
}

// credentialsEntry is one client entry of a Google credentials file, in
// Google's own JSON shape.
type credentialsEntry struct {
	//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
	ClientID string `json:"client_id"`
	//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
	ClientSecret string `json:"client_secret"`
	//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
	RedirectURIs []string `json:"redirect_uris"`
	//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
	AuthURI string `json:"auth_uri"`
	//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
	TokenURI string `json:"token_uri"`
}

// LoadClient reads a Cloud Console credentials file (client_secret.json) and
// returns the client it describes. An installed (Desktop) entry wins over a
// web entry when the file holds both. The first registered redirect URI is
// the client's default redirect. A file that cannot be read or decoded is
// ErrCredentialsLoad beside a *FileError (FileRead or FileParse), a decoded
// file without usable credentials is ErrNoCredentials, and both name their
// fix.
func LoadClient(path string) (Client, error) {
	creds, err := os.ReadFile(path)
	if err != nil {
		return Client{}, fmt.Errorf("%w: %w; %s", ErrCredentialsLoad,
			&FileError{Kind: FileRead, Path: path, Err: err}, credentialsFileHint)
	}

	var file credentialsFile
	if err := json.UnmarshalRead(bytes.NewReader(creds), &file); err != nil {
		return Client{}, fmt.Errorf("%w: %w; %s", ErrCredentialsLoad,
			&FileError{Kind: FileParse, Path: path, Err: err}, credentialsFileHint)
	}

	installed := true

	entry := file.Installed
	if entry == nil {
		entry = file.Web
		installed = false
	}

	if entry == nil || entry.ClientID == "" || entry.ClientSecret == "" {
		return Client{}, fmt.Errorf("%w in %s: %s", ErrNoCredentials, path, noCredentialsDetail)
	}

	return Client{
		id:             entry.ClientID,
		secret:         entry.ClientSecret,
		endpoint:       endpointFor(entry),
		installed:      installed,
		redirects:      entry.RedirectURIs,
		listenLoopback: nil,
	}, nil
}

// endpointFor returns the endpoint the entry names when it names both URIs,
// and Google's production endpoint otherwise. The auth style stays unset, so
// x/oauth2 auto-detects it.
func endpointFor(entry *credentialsEntry) oauth2.Endpoint {
	if entry.AuthURI != "" && entry.TokenURI != "" {
		return oauth2.Endpoint{AuthURL: entry.AuthURI, TokenURL: entry.TokenURI}
	}

	return googleEndpoint
}

// CallbackFor returns the redirect URI Google may send the browser back to
// for callbackURL, or "" when the operator must paste the redirect address.
// An installed (Desktop) client accepts a loopback http callback at its bare
// origin; a web client accepts only a URI registered in the Cloud Console,
// exactly as the credentials file lists it.
func (c Client) CallbackFor(callbackURL string) string {
	parsed, ok := bareHTTPAddress(callbackURL)
	if !ok {
		return ""
	}

	if c.installed {
		if parsed.Scheme != "http" || !IsLoopbackHost(parsed.Hostname()) {
			return ""
		}

		return parsed.Scheme + "://" + parsed.Host
	}

	if slices.Contains(c.redirects, callbackURL) {
		return callbackURL
	}

	return ""
}

// bareHTTPAddress parses raw as an http(s) address: scheme http or https, a
// host, and no userinfo, query or fragment. A path is allowed; each client
// kind decides what to do with it.
func bareHTTPAddress(raw string) (*url.URL, bool) {
	parsed, err := url.Parse(raw)

	return parsed, err == nil &&
		(parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Host != "" &&
		parsed.User == nil &&
		parsed.RawQuery == "" &&
		parsed.Fragment == ""
}

// IsLoopbackHost reports whether host is the localhost name (case
// insensitive) or a loopback IP address.
func IsLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}

// config builds the OAuth config for redirect (or the client's default
// redirect when redirect is empty) and the given scopes.
func (c Client) config(redirect string, scopes []string) *oauth2.Config {
	if redirect == "" && len(c.redirects) > 0 {
		redirect = c.redirects[0]
	}

	return &oauth2.Config{
		ClientID:     c.id,
		ClientSecret: c.secret,
		Endpoint:     c.endpoint,
		RedirectURL:  redirect,
		Scopes:       scopes,
	}
}
