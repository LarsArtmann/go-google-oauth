package googleoauth

// Direct render checks of the courtesy pages: the rendered document of
// every kind is pinned against a golden file, and the palette is pinned to
// meet WCAG AA contrast (the h1 renders at 20px regular, so every pair is
// held to the 4.5:1 normal-text bar).

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestCourtesyPagesGolden(t *testing.T) {
	t.Parallel()

	for _, entry := range []struct {
		name string
		kind courtesyKind
	}{
		{"courtesy-granted", courtesyGranted},
		{"courtesy-declined", courtesyDeclined},
		{"courtesy-nosignin", courtesyNoSignIn},
	} {
		path := filepath.Join("testdata", entry.name+".golden")
		page := courtesyPage(entry.kind)

		if os.Getenv("UPDATE_COURTESY_GOLDENS") == "1" {
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatalf("create testdata: %v", err)
			}

			if err := os.WriteFile(path, []byte(page), 0o600); err != nil {
				t.Fatalf("write golden %s: %v", path, err)
			}

			continue
		}

		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read golden %s: %v (run with UPDATE_COURTESY_GOLDENS=1 to write it)", path, err)
		}

		if page != string(want) {
			t.Errorf(
				"rendered page for %s drifted from %s; run with UPDATE_COURTESY_GOLDENS=1 and review the diff",
				entry.name,
				path,
			)
		}
	}
}

func TestCourtesyPagePaletteMeetsWCAGAA(t *testing.T) {
	t.Parallel()

	for _, pair := range []struct {
		name, foreground, background string
	}{
		{"light body text on page", "#17191c", "#f4f5f7"},
		{"light body text on card", "#17191c", "#ffffff"},
		{"light message on card", "#55595f", "#ffffff"},
		{"light granted headline on card", "#0a7d33", "#ffffff"},
		{"light declined headline on card", "#9a5b00", "#ffffff"},
		{"dark body text on page", "#e8eaed", "#17191c"},
		{"dark body text on card", "#e8eaed", "#212428"},
		{"dark message on card", "#a8adb3", "#212428"},
		{"dark granted headline on card", "#4cc272", "#212428"},
		{"dark declined headline on card", "#e0a44a", "#212428"},
	} {
		ratio := contrastRatio(t, pair.foreground, pair.background)

		if ratio < 4.5 {
			t.Errorf(
				"%s: %s on %s has contrast %.2f:1, below the 4.5:1 AA bar",
				pair.name,
				pair.foreground,
				pair.background,
				ratio,
			)
		}
	}
}

// contrastRatio computes the WCAG 2.x contrast ratio of two #rrggbb
// colors.
func contrastRatio(t *testing.T, foreground, background string) float64 {
	t.Helper()

	lightness := func(hex string) float64 {
		if len(hex) != 7 || hex[0] != '#' {
			t.Fatalf("color %q is not #rrggbb", hex)
		}

		channel := func(i int) float64 {
			value, err := strconv.ParseInt(hex[i:i+2], 16, 64)
			if err != nil {
				t.Fatalf("color %q: %v", hex, err)
			}

			normalized := float64(value) / 255
			if normalized <= 0.03928 {
				return normalized / 12.92
			}

			return math.Pow((normalized+0.055)/1.055, 2.4)
		}

		return 0.2126*channel(1) + 0.7152*channel(3) + 0.0722*channel(5)
	}

	first, second := lightness(foreground), lightness(background)

	high, low := first, second
	if second > first {
		high, low = second, first
	}

	return (high + 0.05) / (low + 0.05)
}
