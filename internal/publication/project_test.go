package publication_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npillmayer/tyse/internal/publication"
	"github.com/npillmayer/tyse/internal/testproject"
)

func TestSnapshotRetainsInventoryAndManifest(t *testing.T) {
	f := testproject.New(t)
	p, err := publication.Load(context.Background(), f.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Descriptor.Generation != "fixture-1" || len(p.Inputs()) != len(f.Files)+1 {
		t.Fatal("lost generation or inventory")
	}
	if err := os.RemoveAll(f.Dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range f.Files {
		r, err := p.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("lost retained %s: %v", name, err)
		}
	}
}

func TestInvalidProjectContracts(t *testing.T) {
	for _, tc := range []struct {
		name    string
		edit    func(*testproject.Fixture)
		message string
	}{
		{"version", func(f *testproject.Fixture) { f.Descriptor.SchemaVersion = 2 }, "schema_version"},
		{"generation", func(f *testproject.Fixture) { f.Descriptor.Generation = "" }, "generation"},
		{"missing styles", func(f *testproject.Fixture) { f.Descriptor.Styles = nil }, "null"},
		{"missing HTML", func(f *testproject.Fixture) { f.Descriptor.HTML = "" }, "input"},
		{"unlisted stylesheet", func(f *testproject.Fixture) { f.Descriptor.Styles = []string{"missing.css"} }, "uninventoried"},
		{"duplicate stylesheet", func(f *testproject.Fixture) {
			f.Descriptor.Styles = append(f.Descriptor.Styles, f.Descriptor.Styles[0])
		}, "duplicate"},
		{"duplicate inventory", func(f *testproject.Fixture) { f.Descriptor.Files = append(f.Descriptor.Files, f.Descriptor.Files[0]) }, "duplicate"},
		{"descriptor inventory", func(f *testproject.Fixture) { f.Descriptor.Files[0].Path = publication.DescriptorName }, "reserved"},
		{"escape", func(f *testproject.Fixture) { f.Descriptor.Files[0].Path = "../outside" }, "path"},
		{"absolute", func(f *testproject.Fixture) { f.Descriptor.Files[0].Path = "/outside" }, "path"},
		{"backslash", func(f *testproject.Fixture) { f.Descriptor.Files[0].Path = `fonts\a.ttf` }, "path"},
		{"URL", func(f *testproject.Fixture) { f.Descriptor.Files[0].Path = "https://example.test/a" }, "path"},
		{"digest", func(f *testproject.Fixture) { f.Descriptor.Files[0].SHA256 = "bad" }, "SHA-256"},
		{"oversize", func(f *testproject.Fixture) { f.Descriptor.Files[0].Size = 65 << 20 }, "size"},
		{"total size", func(f *testproject.Fixture) {
			for i := range f.Descriptor.Files {
				f.Descriptor.Files[i].Size = 64 << 20
			}
		}, "project exceeds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testproject.New(t)
			tc.edit(f)
			f.WriteDescriptor(t)
			p, err := publication.Load(context.Background(), f.Dir)
			if p != nil || err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("got snapshot=%v err=%v, want %s", p != nil, err, tc.message)
			}
		})
	}
}

func TestDescriptorSyntax(t *testing.T) {
	for _, tc := range []struct{ name, from, to, message string }{
		{"unknown", `"schema_version": 1`, `"schema_version": 1, "typo": true`, "unknown field"},
		{"duplicate", `"schema_version": 1`, `"schema_version": 1, "schema_version": 1`, "duplicate"},
		{"case", `"html":`, `"HTML":`, "noncanonical"},
		{"null", `"schema_version": 1`, `"schema_version": null`, "null"},
		{"missing size", `"size":`, `"missing_size":`, "unknown field"},
		{"trailing", "\n}", "\n} {}", "exactly one"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testproject.New(t)
			name := filepath.Join(f.Dir, publication.DescriptorName)
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			data = bytes.Replace(data, []byte(tc.from), []byte(tc.to), 1)
			if err := os.WriteFile(name, data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := publication.Load(context.Background(), f.Dir); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("got %v, want %s", err, tc.message)
			}
		})
	}
}

func TestProjectFilesAreVerifiedAndConfined(t *testing.T) {
	for _, kind := range []string{"tampered", "missing", "directory", "symlink escape", "invalid manifest"} {
		t.Run(kind, func(t *testing.T) {
			f := testproject.New(t)
			name := filepath.Join(f.Dir, "font-report.json")
			switch kind {
			case "tampered":
				data := append([]byte(nil), f.Files["font-report.json"]...)
				data[0] = '[' // Same length; size alone must not pass.
				if err := os.WriteFile(name, data, 0600); err != nil {
					t.Fatal(err)
				}
			case "missing", "directory", "symlink escape":
				if err := os.Remove(name); err != nil {
					t.Fatal(err)
				}
				if kind == "directory" {
					if err := os.Mkdir(name, 0700); err != nil {
						t.Fatal(err)
					}
				} else if kind == "symlink escape" {
					outside := filepath.Join(filepath.Dir(f.Dir), "outside.json")
					if err := os.WriteFile(outside, f.Files["font-report.json"], 0600); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink("../outside.json", name); err != nil {
						t.Fatal(err)
					}
				}
			case "invalid manifest":
				f.Files[f.Descriptor.Manifest] = []byte(`[]`)
				f.Write(t)
			}
			if p, err := publication.Load(context.Background(), f.Dir); err == nil || p != nil {
				t.Fatal("invalid project was retained")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := publication.Load(ctx, "missing"); !errors.Is(err, context.Canceled) {
		t.Fatalf("lost cancellation: %v", err)
	}
}
