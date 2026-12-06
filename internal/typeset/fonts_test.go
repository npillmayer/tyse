package typeset_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/npillmayer/tyse/internal/typeset"
)

func TestFontMappingMatchesSingleFont(t *testing.T) {
	opts := fixture()
	want, wantSummary, err := typeset.Render(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	// This tytui-format configuration repeats the default face in a rule and
	// includes an unused fallback. Relative paths belong to its own directory.
	opts.FontFile = ""
	opts.FontsFile = "../../examples/fonts.yaml"
	got, summary, err := typeset.Render(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) || summary != wantSummary {
		t.Fatalf("equivalent mapping changed the PDF: summary=%+v want=%+v", summary, wantSummary)
	}
}

func TestFontMappingFailures(t *testing.T) {
	font, err := filepath.Abs(fixture().FontFile)
	if err != nil {
		t.Fatal(err)
	}
	valid := "default: " + strconv.Quote(font) + "\n"
	for _, tc := range []struct {
		name, yaml, message string
		cause               error
	}{
		{"empty", "", "EOF", nil},
		{"missing default", "rules: []\n", "default font path required", nil},
		{"unknown field", valid + "fallback: []\n", "field fallback", nil},
		{"unknown rule field", valid + "rules: [{path: face.ttf, style: italic}]\n", "field style", nil},
		{"duplicate key", valid + "default: other.ttf\n", "already defined", nil},
		{"duplicate rule key", valid + "rules: [{path: a.ttf, path: b.ttf}]\n", "already defined", nil},
		{"multiple documents", valid + "---\n" + valid, "exactly one YAML document", nil},
		{"trailing malformed document", valid + "---\n[", "exactly one YAML document", nil},
		{"empty fallback", valid + "fallbacks: ['']\n", "fallback 1", nil},
		{"empty rule path", valid + "rules: [{weight: 700}]\n", "row 1", nil},
		{"negative weight", valid + "rules: [{path: face.ttf, weight: -1}]\n", "row 1", nil},
		{"excessive weight", valid + "rules: [{path: face.ttf, weight: 1001}]\n", "row 1", nil},
		{"invalid slant", valid + "rules: [{path: face.ttf, slant: tilted}]\n", "row 1", nil},
		{"missing default font", "default: missing.ttf\n", "missing.ttf", fs.ErrNotExist},
		{"missing rule font", valid + "rules: [{path: missing.ttf, weight: 700}]\n", "row 1", fs.ErrNotExist},
		{"missing fallback font", valid + "fallbacks: [missing.ttf]\n", "fallback 1", fs.ErrNotExist},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := fixture()
			opts.FontFile = ""
			opts.FontsFile = input(t, "fonts.yaml", tc.yaml)
			data, summary, err := typeset.Render(context.Background(), opts)
			if err == nil || data != nil || summary != (typeset.Summary{}) {
				t.Fatalf("partial result: %d bytes, %+v, %v", len(data), summary, err)
			}
			if !strings.Contains(err.Error(), opts.FontsFile) || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("missing mapping context %q: %v", tc.message, err)
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("lost cause %v: %v", tc.cause, err)
			}
		})
	}
}

func TestRenderRequiresExactlyOneFontOption(t *testing.T) {
	for _, both := range []bool{false, true} {
		opts := fixture()
		if both {
			opts.FontsFile = "fonts.yaml"
		} else {
			opts.FontFile = ""
		}
		data, summary, err := typeset.Render(context.Background(), opts)
		if err == nil || !strings.Contains(err.Error(), "exactly one") || data != nil || summary != (typeset.Summary{}) {
			t.Fatalf("both=%v: %d bytes, %+v, %v", both, len(data), summary, err)
		}
	}
}
