package typeset

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"github.com/npillmayer/tyse/internal/publication"
	"github.com/npillmayer/tyse/internal/testproject"
)

func projectOptions(directory string) Options {
	return Options{PublicationDir: directory, TemplateFile: "../../examples/pages.html"}
}

func TestProjectOptionsRejectManualOverrides(t *testing.T) {
	for _, edit := range []func(*Options){
		func(o *Options) { o.HTMLFile = "content.html" },
		func(o *Options) { o.FontFile = "face.ttf" },
		func(o *Options) { o.FontsFile = "fonts.yaml" },
		func(o *Options) { o.CSSFile = "style.css" },
	} {
		opts := projectOptions("not-read")
		edit(&opts)
		if data, summary, err := Render(context.Background(), opts); err == nil ||
			!strings.Contains(err.Error(), "excludes") || data != nil || summary != (Summary{}) {
			t.Fatalf("headless option conflict: %+v %v", summary, err)
		}
	}
}

func TestProjectRenderMatchesManualAndRelocates(t *testing.T) {
	f := testproject.New(t)
	opts := projectOptions(f.Dir)
	data, summary, err := Render(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 2 || summary.Glyphs == 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	// This compares the real embedded programs and retained glyph positions to
	// the existing manual path, including rule and Hebrew coverage fallback.
	combined := filepath.Join(t.TempDir(), "combined.css")
	css := append(append([]byte(nil), f.Files["tyse/base.css"]...), f.Files["tyse/print.css"]...)
	if err := os.WriteFile(combined, css, 0600); err != nil {
		t.Fatal(err)
	}
	manual := Options{HTMLFile: filepath.Join(f.Dir, f.Descriptor.HTML),
		TemplateFile: opts.TemplateFile, FontsFile: filepath.Join(f.Dir, f.Descriptor.Fonts), CSSFile: combined}
	want, wantSummary, err := Render(context.Background(), manual)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) || summary != wantSummary {
		t.Fatal("project and equivalent manual inputs differ")
	}
	doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	page, err := doc.Page(0)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := page.ContentStream()
	if err != nil {
		t.Fatal(err)
	}
	foundSize := false
	for _, op := range reader.ParseContentStream(stream) {
		if op.Operator == "Tf" && op.Operands[1].Value == "15" {
			foundSize = true
		}
	}
	if !foundSize {
		t.Fatal("ordered external stylesheets did not apply 20px/15bp text size")
	}
	// Moving rather than copying removes all original project paths. No catalog,
	// cache or installed font is involved in this invocation.
	relocated := filepath.Join(t.TempDir(), "relocated")
	if err := os.Rename(f.Dir, relocated); err != nil {
		t.Fatal(err)
	}
	got, gotSummary, err := Render(context.Background(), projectOptions(relocated))
	if err != nil || !bytes.Equal(data, got) || summary != gotSummary {
		t.Fatalf("relocation changed output: %v", err)
	}
}

func TestRenderingUsesVerifiedSnapshotsAfterFilesChange(t *testing.T) {
	f := testproject.New(t)
	in, err := loadInputs(context.Background(), projectOptions(f.Dir), "")
	if err != nil {
		t.Fatal(err)
	}
	want, summary, err := renderLoaded(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	// Remove every source, including YAML, manifest, CSS and all font programs.
	// Subsequent layout must use the exact bytes that passed inventory validation.
	if err := os.RemoveAll(f.Dir); err != nil {
		t.Fatal(err)
	}
	got, gotSummary, err := renderLoaded(context.Background(), in)
	if err != nil || !bytes.Equal(want, got) || summary != gotSummary {
		t.Fatalf("render reopened project bytes: %v", err)
	}
}

func TestProjectMappingBoundary(t *testing.T) {
	for _, ref := range []string{"../outside.ttf", "/absolute.ttf", `C:\font.ttf`, "https://example.test/a.ttf", "fonts/unlisted.ttf"} {
		t.Run(ref, func(t *testing.T) {
			f := testproject.New(t)
			f.Files["fonts.yaml"] = []byte("default: '" + ref + "'\n")
			f.Write(t)
			data, summary, err := Render(context.Background(), projectOptions(f.Dir))
			if err == nil || !strings.Contains(err.Error(), "font path") || data != nil || summary != (Summary{}) {
				t.Fatalf("bad mapping reference: %+v %v", summary, err)
			}
		})
	}
	f := testproject.New(t)
	f.Descriptor.Fonts = "config/fonts.yaml"
	f.Files[f.Descriptor.Fonts] = bytes.ReplaceAll(f.Files["fonts.yaml"], []byte("fonts/"), []byte("../fonts/"))
	delete(f.Files, "fonts.yaml")
	f.Write(t)
	if _, _, err := Render(context.Background(), projectOptions(f.Dir)); err != nil {
		t.Fatalf("contained mapping-relative parent reference rejected: %v", err)
	}
}

func TestProjectFailuresPreserveOutput(t *testing.T) {
	for _, kind := range []string{"missing font", "tampered unused font", "linked CSS", "late page", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			f := testproject.New(t)
			ctx := context.Background()
			switch kind {
			case "missing font":
				for name := range f.Files {
					if strings.HasPrefix(name, "fonts/") {
						if err := os.Remove(filepath.Join(f.Dir, name)); err != nil {
							t.Fatal(err)
						}
						break
					}
				}
			case "tampered unused font":
				f.Files["fonts/unused.ttf"] = []byte("unused font bytes")
				f.Files["fonts.yaml"] = append(f.Files["fonts.yaml"], []byte("  - family: unused\n    path: fonts/unused.ttf\n")...)
				f.Write(t)
				if err := os.WriteFile(filepath.Join(f.Dir, "fonts/unused.ttf"), []byte("changed font data"), 0600); err != nil {
					t.Fatal(err)
				}
			case "linked CSS":
				f.Files[f.Descriptor.HTML] = bytes.Replace(f.Files[f.Descriptor.HTML], []byte("<head>"), []byte(`<head><link rel="stylesheet" href="/tyse/print.css">`), 1)
				f.Write(t)
			case "late page":
				f.Files["tyse/print.css"] = append(f.Files["tyse/print.css"], []byte(" #article-two { color:rgba(0,0,0,0.5) }")...)
				f.Write(t)
			case "cancel":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			output := filepath.Join(t.TempDir(), "keep.pdf")
			before := []byte("previous PDF")
			if err := os.WriteFile(output, before, 0600); err != nil {
				t.Fatal(err)
			}
			summary, err := RenderFile(ctx, projectOptions(f.Dir), output)
			if err == nil || summary != (Summary{}) {
				t.Fatalf("partial result: %+v %v", summary, err)
			}
			if kind == "late page" && !strings.Contains(err.Error(), "paint page 2") {
				t.Fatalf("expected later page failure: %v", err)
			}
			if kind == "linked CSS" && !strings.Contains(err.Error(), "linked stylesheets are unsupported") {
				t.Fatalf("expected source-profile failure: %v", err)
			}
			if kind == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatalf("lost cancellation: %v", err)
			}
			after, err := os.ReadFile(output)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("output changed: %v", err)
			}
			temps, err := filepath.Glob(filepath.Join(filepath.Dir(output), ".tyse-*.pdf"))
			if err != nil || len(temps) != 0 {
				t.Fatalf("temporary outputs: %v %v", temps, err)
			}
		})
	}
}

func TestAllProjectInputsAreProtectedFromOutput(t *testing.T) {
	f := testproject.New(t)
	names := []string{publication.DescriptorName, f.Descriptor.Manifest, "font-report.json", f.Descriptor.Fonts}
	for name := range f.Files {
		if strings.HasPrefix(name, "fonts/") {
			names = append(names, name)
			break
		}
	}
	for _, name := range names {
		for _, alias := range []string{"direct", "hard link", "symlink"} {
			t.Run(name+"/"+alias, func(t *testing.T) {
				input := filepath.Join(f.Dir, name)
				before, err := os.ReadFile(input)
				if err != nil {
					t.Fatal(err)
				}
				output := input
				if alias != "direct" {
					output = filepath.Join(t.TempDir(), "alias.pdf")
					if alias == "hard link" {
						err = os.Link(input, output)
					} else {
						err = os.Symlink(input, output)
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				if _, err := RenderFile(context.Background(), projectOptions(f.Dir), output); !errors.Is(err, ErrOutputAliasesInput) {
					t.Fatalf("alias not rejected: %v", err)
				}
				after, err := os.ReadFile(input)
				if err != nil || !bytes.Equal(before, after) {
					t.Fatal("input changed")
				}
			})
		}
	}
}
