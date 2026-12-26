package googleoauth

import (
	"context"

	"golang.org/x/oauth2"
)

// LoadGrantFile reads the grant stored at path without a context: the
// context-free seam for one-shot readers such as CLI checks. The error
// contract of FileStore.LoadGrant is inherited unchanged: a missing or
// corrupt file reports ErrNoGrant with the cause kept.
func LoadGrantFile(path string) (*oauth2.Token, error) {
	return NewFileStore(path).LoadGrant(context.Background())
}

// SaveGrantFile stores token as the grant at path without a context,
// inheriting FileStore's write: atomic, 0600 in a 0700 directory. A nil
// token is an error and writes nothing.
func SaveGrantFile(path string, token *oauth2.Token) error {
	return NewFileStore(path).SaveGrant(context.Background(), token)
}
