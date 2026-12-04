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
		{"unknown flag", []string{"tyse", "--publication", "assembly"}, 2},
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
