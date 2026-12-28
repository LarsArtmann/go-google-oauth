package googleoauth_test

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
)

// This file holds the behavior tests of FileError: every reader against
// every way its file fails, what Cause hands over now that a *FileError
// sits beside the sentinel, and the message FileError itself renders. The
// loaders, the failure shapes and the shared assertions they run on live in
// fileerror_test.go.

// TestFileErrorClassifiesReadFromDecode checks every reader against every
// way its file fails: the sentinel, the *FileError and its kind, the old
// classifications, and a message that still names the step, the file and
// the fix.
func TestFileErrorClassifiesReadFromDecode(t *testing.T) {
	t.Parallel()

	for _, loader := range fileLoaders {
		for _, failure := range fileFailures {
			t.Run(loader.name+" fails on "+failure.name, func(t *testing.T) {
				t.Parallel()

				file, err := stageLoadFailure(t, loader, failure)

				assertFileError(t, err, loader.sentinel, file, failure)
				assertError(t, err, nil, nil, failure.verb+" "+file+":", loader.fix)
			})
		}
	}
}

// TestCauseAnswersTheFileError pins, deliberately, what Cause hands over for
// a load failure now that a *FileError sits beside the sentinel: the
// FileError itself, not the bare read or decode error under it. Cause opens
// joins only, and the FileError is a plain wrap above that error, so the
// join's second element is the cause, through a consumer's own plain wrap
// above the library's as well. Nothing is lost: a consumer that needs the
// inner error reads FileError.Err or matches it with errors.AsType.
func TestCauseAnswersTheFileError(t *testing.T) {
	t.Parallel()

	for _, loader := range fileLoaders {
		for _, failure := range fileFailures {
			t.Run(loader.name+" fails on "+failure.name, func(t *testing.T) {
				t.Parallel()

				file, err := stageLoadFailure(t, loader, failure)

				fileErr, ok := errors.AsType[*googleoauth.FileError](err)
				if !ok {
					t.Fatalf("error = %v, want a *FileError in its chain", err)
				}

				for _, from := range []error{err, fmt.Errorf("start: %w", err)} {
					cause := googleoauth.Cause(from, loader.sentinel)
					if !sameError(cause, fileErr) {
						t.Errorf("Cause(%v, %v) = %v, want the *FileError beside the sentinel (%v)",
							from, loader.sentinel, cause, fileErr)
					}
				}

				cause := googleoauth.Cause(err, loader.sentinel)
				assertError(t, cause, nil, nil, failure.verb+" "+file+":")

				if failure.reaches != nil {
					assertError(t, cause, nil, failure.reaches)
				}
			})
		}
	}
}

func TestFileErrorMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		kind  googleoauth.FileErrorKind
		verb  string
		cause error
	}{
		{name: "reading", kind: googleoauth.FileRead, verb: "read", cause: fs.ErrNotExist},
		{name: "decoding", kind: googleoauth.FileParse, verb: "decode", cause: errors.New("json: invalid character")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fileErr := &googleoauth.FileError{Kind: tt.kind, Path: "tokens/google.json", Err: tt.cause}
			if got, want := fileErr.Error(), tt.verb+" tokens/google.json: "+tt.cause.Error(); got != want {
				t.Errorf("FileError.Error() = %q, want %q", got, want)
			}

			if !errors.Is(fileErr, tt.cause) || !sameError(fileErr.Unwrap(), tt.cause) {
				t.Errorf("FileError %v does not unwrap to %v", fileErr, tt.cause)
			}

			bare := &googleoauth.FileError{Kind: tt.kind, Path: "tokens/google.json"}
			if got, want := bare.Error(), tt.verb+" tokens/google.json"; got != want {
				t.Errorf("FileError without a cause = %q, want %q", got, want)
			}
		})
	}
}
