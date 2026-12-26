package googleoauth

// Repository-level contract pins that read the repo's own sources: every
// exported sentinel is a plain, prefixed errors.New, the README's sentinel
// table names exactly the exported set, no Go file crosses the 300-line
// house cap, and the stale-state sentinel names its fix.

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func exportedSentinels(t *testing.T) map[string]string {
	t.Helper()

	src, err := os.ReadFile("errors.go")
	if err != nil {
		t.Fatalf("read errors.go: %v", err)
	}

	source := string(src)
	newLine := regexp.MustCompile(`(?m)^\t(Err[A-Z][A-Za-z]*) = errors\.New\("([^"]*)"\)\s*$`)
	anyAssign := regexp.MustCompile(`(?m)^\t(Err[A-Z][A-Za-z]*) = ([A-Za-z.]+)\(`)

	sentinels := map[string]string{}

	for _, match := range newLine.FindAllStringSubmatch(source, -1) {
		if !strings.HasPrefix(match[2], "googleoauth: ") {
			t.Errorf("%s is a plain errors.New but its text %q lacks the \"googleoauth: \" prefix", match[1], match[2])
		}

		sentinels[match[1]] = match[2]
	}

	if len(sentinels) == 0 {
		t.Fatal("no exported sentinels found in errors.go; the scan regex is stale")
	}

	for _, match := range anyAssign.FindAllStringSubmatch(source, -1) {
		if match[2] != "errors.New" {
			t.Errorf(
				"%s is assigned %s(...): exported sentinels are plain errors.New values, so identity survives re-wrapping",
				match[1],
				match[2],
			)
		}
	}

	return sentinels
}

func TestSentinelsArePlainPrefixedErrors(t *testing.T) {
	t.Parallel()

	exportedSentinels(t)
}

func TestReadmeSentinelTableMatchesTheExportedSet(t *testing.T) {
	t.Parallel()

	sentinels := exportedSentinels(t)

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}

	row := regexp.MustCompile("(?m)^\\| `(Err[A-Z][A-Za-z]*)` +\\|")
	readmeNames := map[string]bool{}

	for _, match := range row.FindAllStringSubmatch(string(readme), -1) {
		readmeNames[match[1]] = true

		if _, ok := sentinels[match[1]]; !ok {
			t.Errorf("README lists %s, which errors.go does not declare", match[1])
		}
	}

	if len(readmeNames) == 0 {
		t.Fatal("no sentinel table rows found in README.md; the scan regex is stale")
	}

	for name := range sentinels {
		if !readmeNames[name] {
			t.Errorf("%s is declared in errors.go but missing from the README sentinel table", name)
		}
	}
}

func TestNoGoFileExceeds300Lines(t *testing.T) {
	t.Parallel()

	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			// The walk root itself is named ".", so the hidden-name check must
			// exempt it or SkipDir here would vacate the whole walk.
			if path != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "testdata") {
				return filepath.SkipDir
			}

			return nil
		}

		if strings.HasPrefix(path, ".") || !strings.HasSuffix(path, ".go") {
			return nil
		}

		file, openErr := os.Open(path)
		if openErr != nil {
			return openErr
		}
		defer file.Close()

		lines := 0

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines++
		}

		t.Logf("WALKED %s = %d lines", path, lines) // TEMP

		if scanErr := scanner.Err(); scanErr != nil {
			return scanErr
		}

		if lines > 300 {
			t.Errorf("%s has %d lines, over the 300-line house cap; split it by concern", path, lines)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk sources: %v", err)
	}
}

func TestStaleSignInNamesItsFix(t *testing.T) {
	t.Parallel()

	if !strings.Contains(ErrStaleSignIn.Error(), "begin a new sign-in") {
		t.Errorf("ErrStaleSignIn = %q, want the fix clause naming the next sign-in", ErrStaleSignIn.Error())
	}
}
