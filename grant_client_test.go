package googleoauth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"golang.org/x/oauth2"
)

// countingTransport counts the requests that ride the base transport.
type countingTransport struct {
	base   http.RoundTripper
	counts atomic.Int32
}

func (c *countingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	c.counts.Add(1)

	return c.base.RoundTrip(request)
}

// probeWith sends one GET through client to an echo server and returns the
// Authorization header the server saw.
func probeWith(t *testing.T, client *http.Client) string {
	t.Helper()

	authorizations := make(chan string, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizations <- r.Header.Get("Authorization")

		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	request, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)

	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", server.URL, err)
	}

	defer response.Body.Close()

	return <-authorizations
}

func TestHTTPClientPutsAccessTokenOnTheWire(t *testing.T) {
	t.Parallel()

	fixture := newGrant(t, context.Background(), expiredSeed())

	base := &countingTransport{base: http.DefaultTransport}

	if got := probeWith(t, fixture.grant.HTTPClient(base)); got != "Bearer "+fixture.server.Issued()[0] {
		t.Errorf("Authorization = %q, want the fresh bearer token", got)
	}

	if rode := base.counts.Load(); rode != 1 {
		t.Errorf("base transport rode %d requests, want 1", rode)
	}
}

func TestHTTPClientHonorsContextClient(t *testing.T) {
	t.Parallel()

	riding := &countingTransport{base: http.DefaultTransport}

	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: riding})

	fixture := newGrant(t, ctx, expiredSeed())

	if got := probeWith(t, fixture.grant.HTTPClient(nil)); got != "Bearer "+fixture.server.Issued()[0] {
		t.Errorf("Authorization = %q, want the fresh bearer token", got)
	}

	if rode := riding.counts.Load(); rode != 2 {
		t.Errorf("context client rode %d requests, want 2 (refresh leg and request)", rode)
	}
}

func TestTokenSourceSharesOneSource(t *testing.T) {
	t.Parallel()

	fixture := newGrant(t, context.Background(), expiredSeed())

	source := fixture.grant.TokenSource()

	client := fixture.grant.HTTPClient(nil)

	transport, transportOK := client.Transport.(*oauth2.Transport)

	_, firstErr := source.Token()

	_, secondErr := source.Token()

	refreshes := fixture.server.Refreshes()

	if !transportOK || transport.Source != source || firstErr != nil || secondErr != nil || len(refreshes) != 1 {
		t.Fatalf("transport %v, errors %v, %v, refreshes %v", transportOK, firstErr, secondErr, refreshes)
	}
}
