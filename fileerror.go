package googleoauth

// FileErrorKind tells which step failed at a file that could not be loaded:
// reading it, or decoding the body that was read.
type FileErrorKind int

const (
	// FileRead reports that the file could not be read at all: it is absent,
	// or the process may not open it. Err is the read error (an *fs.PathError
	// for every file this package reads), so fs.ErrNotExist and
	// fs.ErrPermission stay reachable with errors.Is.
	FileRead FileErrorKind = iota

	// FileParse reports that the body was read but could not be decoded. Err
	// is the decode error.
	FileParse
)

// FileError is the cause beside the sentinel when a stored file cannot be
// loaded: ErrNoGrant, ErrNoSignIn and ErrCredentialsLoad carry it in their
// join, and Cause hands it to a caller that re-wraps it. A consumer tells a
// missing or unreadable file from a corrupt one by errors.AsType[*FileError]
// and Kind, not by digging the read error out of the cause chain and
// guessing. Err stays reachable through it, so a classification written
// before this type existed keeps working: errors.Is still reaches
// fs.ErrNotExist, and errors.AsType still finds the *fs.PathError.
type FileError struct {
	// Kind tells whether reading the file failed or decoding its body.
	Kind FileErrorKind

	// Path is the file that could not be loaded.
	Path string

	// Err is the underlying error: the read error for FileRead, the decode
	// error for FileParse.
	Err error
}

// Error names the step that failed, the file and the underlying error.
func (e *FileError) Error() string {
	what := "read " + e.Path
	if e.Kind == FileParse {
		what = "decode " + e.Path
	}

	if e.Err == nil {
		return what
	}

	return what + ": " + e.Err.Error()
}

// Unwrap returns the underlying read or decode error.
func (e *FileError) Unwrap() error {
	return e.Err
}
