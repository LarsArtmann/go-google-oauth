package googleoauth

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	atomicwrite "github.com/larsartmann/go-atomic-write"
	"golang.org/x/oauth2"
)

// The permissions of the on-disk store, the frozen on-disk contract: files
// are private to the owner, directories are not readable by others.
const (
	dirPerm  fs.FileMode = 0o700
	filePerm fs.FileMode = 0o600
)

// stateFileSuffix extends the token path to the sign-in record path.
const stateFileSuffix = ".state"

// SignInRecordPath extends a grant's token path to its sign-in record path.
func SignInRecordPath(tokenPath string) string {
	return tokenPath + stateFileSuffix
}

// freshSignInHint names the fix for a missing or corrupt grant or sign-in
// record.
const freshSignInHint = "a fresh sign-in writes a new one"

// errNilGrant reports a SaveGrant call with a nil token, which must not
// replace a stored grant with a worthless file.
var errNilGrant = errors.New("googleoauth: cannot save a nil grant")

// FileStore is the on-disk Store: it keeps the grant at the token path and
// the sign-in record beside it at "<tokenPath>.state". Every file is written
// atomically with permission 0600 into a directory created with permission
// 0700.
type FileStore struct {
	tokenPath string
}

var _ Store = FileStore{tokenPath: ""}

// NewFileStore returns a store that keeps the grant at tokenPath and the
// sign-in record at "<tokenPath>.state".
func NewFileStore(tokenPath string) FileStore {
	return FileStore{tokenPath: tokenPath}
}

// LoadGrant returns the grant stored at the token path. When the store holds
// no readable grant, the error wraps ErrNoGrant beside a *FileError that
// keeps the cause: FileRead for a file that cannot be read (errors.Is then
// reaches fs.ErrNotExist for a missing file), FileParse for a body that
// cannot be decoded.
func (s FileStore) LoadGrant(ctx context.Context) (*oauth2.Token, error) {
	file, err := os.Open(s.tokenPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %w; %s", ErrNoGrant,
			&FileError{Kind: FileRead, Path: s.tokenPath, Err: err}, freshSignInHint)
	}

	defer func() { _ = file.Close() }()

	var token oauth2.Token
	if err := json.UnmarshalRead(file, &token); err != nil {
		return nil, fmt.Errorf("%w: %w; %s", ErrNoGrant,
			&FileError{Kind: FileParse, Path: s.tokenPath, Err: err}, freshSignInHint)
	}

	return &token, nil
}

// SaveGrant stores token as the grant, replacing any grant saved before. A
// nil token is an error and writes nothing.
func (s FileStore) SaveGrant(ctx context.Context, token *oauth2.Token) error {
	if token == nil {
		return errNilGrant
	}

	body, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("marshal grant: %w", err)
	}

	if err := writePrivate(s.tokenPath, body); err != nil {
		return fmt.Errorf("save grant: %w", err)
	}

	return nil
}

// LoadSignIn returns the sign-in record stored at "<tokenPath>.state". The
// error wraps ErrNoSignIn beside a *FileError when the record is absent or
// unreadable; the cause tells which: FileRead keeps the read error
// (fs.ErrNotExist for an absent record), FileParse keeps the decode error of
// a corrupt body. A legacy bare-state body (a body that is empty or does not
// start with "{") decodes to a record that carries only the state.
func (s FileStore) LoadSignIn(ctx context.Context) (SignInRecord, error) {
	path := s.recordPath()

	body, err := os.ReadFile(path)
	if err != nil {
		return SignInRecord{}, fmt.Errorf("%w: %w; %s", ErrNoSignIn,
			&FileError{Kind: FileRead, Path: path, Err: err}, freshSignInHint)
	}

	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" || trimmed[0] != '{' {
		return SignInRecord{State: trimmed, Verifier: "", RedirectURI: ""}, nil
	}

	var record SignInRecord
	if err := json.UnmarshalRead(strings.NewReader(trimmed), &record); err != nil {
		return SignInRecord{}, fmt.Errorf("%w: decode sign-in record: %w; %s", ErrNoSignIn,
			&FileError{Kind: FileParse, Path: path, Err: err}, freshSignInHint)
	}

	return record, nil
}

// SaveSignIn stores record as the sign-in record at "<tokenPath>.state",
// replacing any record saved before.
func (s FileStore) SaveSignIn(ctx context.Context, record SignInRecord) error {
	body, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal sign-in record: %w", err)
	}

	if err := writePrivate(s.recordPath(), body); err != nil {
		return fmt.Errorf("save sign-in record: %w", err)
	}

	return nil
}

// ClearSignIn removes the stored sign-in record. A record that is not stored
// is not an error, so clearing is idempotent.
func (s FileStore) ClearSignIn(ctx context.Context) error {
	if err := os.Remove(s.recordPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove sign-in record: %w", err)
	}

	return nil
}

// recordPath is the path of the sign-in record file, next to the grant.
func (s FileStore) recordPath() string {
	return SignInRecordPath(s.tokenPath)
}

// writePrivate writes body to path atomically: the parent directory is
// created with permission 0700 and the file is written with permission 0600,
// so no reader ever sees a partial or world readable file.
func writePrivate(path string, body []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

	if err := atomicwrite.WriteWithPerm(path, body, filePerm); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}
