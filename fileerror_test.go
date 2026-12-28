package googleoauth_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
)

// This file pins FileError, the typed cause beside the sentinel of every
// load failure: which kind each failure of each reader answers, that the
// classifications consumers wrote against the bare cause still hold through
// it, and what Cause hands over now that a *FileError sits beside the
// sentinel.

// corruptBody is a body every reader fails to decode: it starts with "{", so
// the sign-in record reader does not take it for a legacy bare-state record.
const corruptBody = "{not json"

// fileLoader is one reader of a stored file: the sentinel its failure
// carries, the fix its message names, the file it reads for a token path
// (nil: the path itself), and the call that fails.
type fileLoader struct {
	name     string
	sentinel error
	fix      string
	file     func(path string) string
	load     func(t *testing.T, path string) error
}

// fileLoaders are the three readers that answer a *FileError beside their
// sentinel, and the context-free seam that inherits the grant reader's.
var fileLoaders = []fileLoader{
	{
		name: "a grant", sentinel: googleoauth.ErrNoGrant, fix: freshSignInFix,
		load: func(t *testing.T, path string) error {
			t.Helper()

			_, err := googleoauth.NewFileStore(path).LoadGrant(t.Context())

			return err
		},
	},
	{
		name: "a grant read by LoadGrantFile", sentinel: googleoauth.ErrNoGrant, fix: freshSignInFix,
		load: func(t *testing.T, path string) error {
			t.Helper()

			_, err := googleoauth.LoadGrantFile(path)

			return err
		},
	},
	{
		name: "a sign-in record", sentinel: googleoauth.ErrNoSignIn, fix: freshSignInFix,
		file: googleoauth.SignInRecordPath,
		load: func(t *testing.T, path string) error {
			t.Helper()

			_, err := googleoauth.NewFileStore(path).LoadSignIn(t.Context())

			return err
		},
	},
	{
		name: "a credentials file", sentinel: googleoauth.ErrCredentialsLoad, fix: credentialsFileFix,
		load: func(t *testing.T, path string) error {
			t.Helper()

			_, err := googleoauth.LoadClient(path)

			return err
		},
	},
}

// fileFailure is one way a stored file fails to load: how the file is staged
// (nil: left absent), the kind of the FileError beside the sentinel, the verb
// its message names, the standard error the chain still reaches and the one
// it must miss (nil: unpinned), and whether an *fs.PathError is still found
// in the chain.
type fileFailure struct {
	name      string
	stage     func(t *testing.T, path string)
	kind      googleoauth.FileErrorKind
	verb      string
	reaches   error
	misses    error
	pathError bool
}

// fileFailures are the ways a stored file fails to load.
var fileFailures = []fileFailure{
	{
		name: "a missing file", kind: googleoauth.FileRead, verb: "read",
		reaches: fs.ErrNotExist, pathError: true,
	},
	{
		name: "an unreadable file", kind: googleoauth.FileRead, verb: "read",
		reaches: fs.ErrPermission, misses: fs.ErrNotExist, pathError: true,
		stage: func(t *testing.T, path string) {
			t.Helper()

			if os.Geteuid() == 0 {
				t.Skip("root reads every file; permission cannot be denied")
			}

			seedFile(t, path, "{}")

			if err := os.Chmod(path, 0o000); err != nil {
				t.Fatalf("chmod %s: %v", path, err)
			}
		},
	},
	{
		name: "a corrupt body", kind: googleoauth.FileParse, verb: "decode",
		misses: fs.ErrNotExist,
		stage: func(t *testing.T, path string) {
			t.Helper()

			seedFile(t, path, corruptBody)
		},
	},
}

// stageLoadFailure stages failure for loader and returns the file it fails
// on and the failed load's error.
func stageLoadFailure(t *testing.T, loader fileLoader, failure fileFailure) (string, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "token.json")
	file := path

	if loader.file != nil {
		file = loader.file(path)
	}

	if failure.stage != nil {
		failure.stage(t, file)
	}

	err := loader.load(t, path)
	if err == nil {
		t.Fatalf("loading %s succeeded, want a failure on %s", loader.name, failure.name)
	}

	return file, err
}

// assertFileError checks that err carries sentinel beside a *FileError of
// failure.kind on file whose Err stays in the chain, and that the two
// classifications consumers wrote before FileError existed still hold: the
// chain reaches failure.reaches and misses failure.misses, and an
// *fs.PathError is found exactly when failure.pathError says.
func assertFileError(t *testing.T, err error, sentinel error, file string, failure fileFailure) {
	t.Helper()

	if !errors.Is(err, sentinel) {
		t.Errorf("error = %v, want errors.Is(%v)", err, sentinel)
	}

	fileErr, ok := errors.AsType[*googleoauth.FileError](err)
	if !ok {
		t.Fatalf("error = %v, want a *FileError in its chain", err)
	}

	if fileErr.Kind != failure.kind || fileErr.Path != file {
		t.Errorf("FileError = {Kind: %d, Path: %q}, want {Kind: %d, Path: %q}",
			fileErr.Kind, fileErr.Path, failure.kind, file)
	}

	if fileErr.Err == nil || !errors.Is(err, fileErr.Err) {
		t.Errorf("FileError.Err = %v, want the read or decode error inside %v", fileErr.Err, err)
	}

	if failure.reaches != nil && !errors.Is(err, failure.reaches) {
		t.Errorf("error = %v, want errors.Is(%v)", err, failure.reaches)
	}

	if failure.misses != nil && errors.Is(err, failure.misses) {
		t.Errorf("error = %v, want it NOT to match errors.Is(%v)", err, failure.misses)
	}

	pathErr, found := errors.AsType[*fs.PathError](err)
	if found != failure.pathError {
		t.Errorf("errors.AsType[*fs.PathError](%v) found %v, want %v", err, found, failure.pathError)
	}

	if found && pathErr.Path != file {
		t.Errorf("PathError.Path = %q, want %q", pathErr.Path, file)
	}
}
