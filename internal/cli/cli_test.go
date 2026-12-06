package cli_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"github.com/npillmayer/tyse/internal/cli"
)

func args(html, output string) []string {
	return []string{"tyse", "--html", html, "--template", "../../examples/pages.html",
		"--font", "../../../opentype/testdata/fonts/GentiumPlus-R.ttf", "--output", output}
}

func TestHelpAndUsage(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
	}{
		{"help", []string{"tyse", "--help"}, 0},
		{"version", []string{"tyse", "--version"}, 0},
		{"missing required", []string{"tyse", "--html", "input.html"}, 2},
		{"unknown flag", []string{"tyse", "--unknown-option", "assembly"}, 2},
		{"extra document", append(args("one.html", "out.pdf"), "two.html"), 2},
		{"empty input", args("", "out.pdf"), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := cli.Run(context.Background(), tc.args, &stdout, &stderr)
			if code != tc.code {
				t.Fatalf("exit %d, want %d: %s %s", code, tc.code, stdout.String(), stderr.String())
			}
			if tc.code == 0 {
				if stdout.Len() == 0 || stderr.Len() != 0 {
					t.Fatalf("help/version channels: stdout=%q stderr=%q", stdout.String(), stderr.String())
				}
			} else if stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("error channels: stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestPDFAndLaterPageFailure(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "book.pdf")
	var stdout, stderr bytes.Buffer
	if code := cli.Run(context.Background(), args("../../examples/content.html", output), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := reader.ParseWithOptions(before, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil || doc.PageCount() != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "2 pages") {
		t.Fatalf("CLI PDF result: %v, stdout=%q stderr=%q", err, stdout.String(), stderr.String())
	}
	late := filepath.Join(dir, "late.html")
	if err := os.WriteFile(late, []byte(`<body style="hyphens:none"><p>First page.</p>`+
		`<p style="break-before:page;color:rgba(0,0,0,0.5)">Second page.</p></body>`), 0600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := cli.Run(context.Background(), args(late, output), &stdout, &stderr); code != 1 {
		t.Fatalf("late failure exit %d: %s", code, stderr.String())
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "paint page 2") || strings.Contains(stderr.String(), "Wrote") {
		t.Fatalf("late failure output: %q, %q", stdout.String(), stderr.String())
	}
	after, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("existing PDF changed after late failure: %v", err)
	}
	temps, err := filepath.Glob(filepath.Join(dir, ".tyse-*.pdf"))
	if err != nil || len(temps) != 0 {
		t.Fatalf("temporary outputs: %v, %v", temps, err)
	}
}

func TestCancellationAndInputAlias(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "out.pdf")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout, stderr bytes.Buffer
	if code := cli.Run(ctx, args("../../examples/content.html", output), &stdout, &stderr); code != 130 {
		t.Fatalf("cancellation exit %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("cancellation created output: %v", err)
	}
	source := filepath.Join(dir, "source.html")
	text := []byte(`<body style="hyphens:none">Keep this input.</body>`)
	if err := os.WriteFile(source, text, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(source, output); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := cli.Run(context.Background(), args(source, output), &stdout, &stderr); code != 2 {
		t.Fatalf("alias exit %d: %s", code, stderr.String())
	}
	retained, err := os.ReadFile(source)
	if err != nil || !bytes.Equal(retained, text) || !strings.Contains(stderr.String(), "aliases input") {
		t.Fatalf("input alias protection: %q, %v, %s", retained, err, stderr.String())
	}
}

func fontMapArgs(html, mapping, output string) []string {
	return []string{"tyse", "--html", html, "--template", "../../examples/pages.html",
		"--fonts", mapping, "--output", output}
}

func TestFontOptionsAreExclusiveAndRequired(t *testing.T) {
	for _, flags := range [][]string{
		nil,
		{"--font", "one.ttf", "--fonts", "fonts.yaml"},
		{"--fonts", "fonts.yaml", "--font", "one.ttf"},
		{"--font", ""},
		{"--fonts", ""},
		{"--font", "", "--fonts", "fonts.yaml"},
		{"--font", "one.ttf", "--fonts", ""},
	} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "keep.pdf")
			before := []byte("previous output")
			if err := os.WriteFile(output, before, 0600); err != nil {
				t.Fatal(err)
			}
			argv := []string{"tyse", "--html", "../../examples/content.html",
				"--template", "../../examples/pages.html", "--output", output}
			var stdout, stderr bytes.Buffer
			if code := cli.Run(context.Background(), append(argv, flags...), &stdout, &stderr); code != 2 {
				t.Fatalf("exit %d, want usage error: %s", code, stderr.String())
			}
			after, err := os.ReadFile(output)
			if err != nil || !bytes.Equal(before, after) || stdout.Len() != 0 || !strings.Contains(stderr.String(), "font") {
				t.Fatalf("invalid font option result: %v, stdout=%q stderr=%q", err, stdout.String(), stderr.String())
			}
		})
	}
}

func TestFontMappingCLIAndFailurePreservation(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "book.pdf")
	mapping := "../../examples/fonts.yaml"
	var stdout, stderr bytes.Buffer
	if code := cli.Run(context.Background(), fontMapArgs("../../examples/content.html", mapping, output), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := reader.ParseWithOptions(before, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil || doc.PageCount() != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "2 pages") {
		t.Fatalf("mapped PDF: %v, stdout=%q stderr=%q", err, stdout.String(), stderr.String())
	}
	invalid := filepath.Join(dir, "invalid.yaml")
	if err := os.WriteFile(invalid, []byte("default: missing.ttf\n"), 0600); err != nil {
		t.Fatal(err)
	}
	late := filepath.Join(dir, "late.html")
	if err := os.WriteFile(late, []byte(`<body style="hyphens:none"><p>First.</p>`+
		`<p style="break-before:page;color:rgba(0,0,0,0.5)">Second.</p></body>`), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name, html, fonts, message string
		ctx                        context.Context
		code                       int
	}{
		{"missing mapping", "../../examples/content.html", filepath.Join(dir, "missing.yaml"), "missing.yaml", context.Background(), 1},
		{"missing face", "../../examples/content.html", invalid, "missing.ttf", context.Background(), 1},
		{"late paint", late, mapping, "paint page 2", context.Background(), 1},
		{"cancellation", "../../examples/content.html", mapping, "canceled", ctx, 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			if code := cli.Run(tc.ctx, fontMapArgs(tc.html, tc.fonts, output), &stdout, &stderr); code != tc.code {
				t.Fatalf("exit %d, want %d: %s", code, tc.code, stderr.String())
			}
			after, err := os.ReadFile(output)
			if err != nil || !bytes.Equal(before, after) || stdout.Len() != 0 ||
				!strings.Contains(stderr.String(), tc.message) || strings.Contains(stderr.String(), "Wrote") {
				t.Fatalf("failed render altered output or lost diagnostic: %v, %q, %q", err, stdout.String(), stderr.String())
			}
			temps, err := filepath.Glob(filepath.Join(dir, ".tyse-*.pdf"))
			if err != nil || len(temps) != 0 {
				t.Fatalf("temporary outputs: %v, %v", temps, err)
			}
		})
	}
}

func TestFontMappingInputsCannotBeOutput(t *testing.T) {
	dir := t.TempDir()
	mapping := filepath.Join(dir, "fonts.yaml")
	files := map[string]string{
		"fonts.yaml":  "default: regular.ttf\nfallbacks: [fallback.ttf]\nrules: [{weight: 700, path: bold.ttf}]\n",
		"regular.ttf": "default font", "fallback.ttf": "fallback font", "bold.ttf": "rule font",
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range files {
		for _, hardLink := range []bool{false, true} {
			output := filepath.Join(dir, name)
			if hardLink {
				output = filepath.Join(dir, name+".pdf")
				if err := os.Link(filepath.Join(dir, name), output); err != nil {
					t.Fatal(err)
				}
			}
			var stdout, stderr bytes.Buffer
			if code := cli.Run(context.Background(), fontMapArgs("../../examples/content.html", mapping, output), &stdout, &stderr); code != 2 {
				t.Fatalf("%s hard link=%v: exit %d: %s", name, hardLink, code, stderr.String())
			}
			retained, err := os.ReadFile(output)
			if err != nil || string(retained) != data || !strings.Contains(stderr.String(), "aliases input") {
				t.Fatalf("font input protection: %q, %v, %s", retained, err, stderr.String())
			}
		}
	}
}
