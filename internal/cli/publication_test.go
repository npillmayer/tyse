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
	"github.com/npillmayer/tyse/internal/publication"
	"github.com/npillmayer/tyse/internal/testproject"
)

func publicationArgs(dir, output string) []string {
	return []string{"tyse", "--publication", dir, "--template", "../../examples/pages.html", "--output", output}
}

func TestPublicationCLI(t *testing.T) {
	f := testproject.New(t)
	output := filepath.Join(t.TempDir(), "book.pdf")
	css := filepath.Join(t.TempDir(), "template.css")
	if err := os.WriteFile(css, []byte(`.page {width:720px}`), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	argv := append(publicationArgs(f.Dir, output), "--template-css", css)
	if code := cli.Run(context.Background(), argv, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	page, err := doc.Page(0)
	if err != nil || page.Width != 540 || doc.PageCount() != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "2 pages") {
		t.Fatalf("project render: %v, stdout=%q stderr=%q", err, stdout.String(), stderr.String())
	}
	stderr.Reset()
	if err := os.WriteFile(filepath.Join(f.Dir, "font-report.json"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := cli.Run(context.Background(), argv, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "font-report.json") {
		t.Fatalf("tampered project exit %d: %s", code, stderr.String())
	}
	after, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(data, after) {
		t.Fatalf("tampered project changed previous PDF: %v", err)
	}
}

func TestPublicationUsageConflicts(t *testing.T) {
	base := publicationArgs("not-read", filepath.Join(t.TempDir(), "out.pdf"))
	for _, flags := range [][]string{
		{"--html", "input.html"}, {"--font", "face.ttf"}, {"--fonts", "fonts.yaml"},
		{"--css", "extra.css"}, {"--html", ""}, {"--css", ""},
		{"--publication", ""}, {"--font", "face.ttf", "--fonts", "fonts.yaml"},
		{"unexpected-positional"},
	} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			argv := append(append([]string(nil), base...), flags...)
			if code := cli.Run(context.Background(), argv, &stdout, &stderr); code != 2 || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("exit %d, stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestPublicationCancellationAndAliasExitCodes(t *testing.T) {
	f := testproject.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout, stderr bytes.Buffer
	if code := cli.Run(ctx, publicationArgs(f.Dir, filepath.Join(t.TempDir(), "out.pdf")), &stdout, &stderr); code != 130 {
		t.Fatalf("cancellation exit %d: %s", code, stderr.String())
	}
	stderr.Reset()
	if code := cli.Run(context.Background(), publicationArgs(f.Dir, filepath.Join(f.Dir, publication.DescriptorName)), &stdout, &stderr); code != 2 {
		t.Fatalf("alias exit %d: %s", code, stderr.String())
	}
}
