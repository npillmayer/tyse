package testproject

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/npillmayer/tyse/internal/publication"
)

// Fixture holds editable test input and the directory written by [New]. Changes
// to Files or Descriptor stay in memory until a write method is called. Fixture
// edits are intended for one test goroutine and trusted project-relative paths.
type Fixture struct {
	// Dir is the temporary project directory, owned by the creating test.
	Dir string
	// Descriptor is editable metadata. Write replaces its Files inventory.
	Descriptor publication.Descriptor
	// Files maps slash paths to payload bytes, excluding tyse-project.json.
	Files map[string][]byte
}

// New writes a complete fixture beneath t.TempDir and returns its editable data.
// It includes two articles, ordered CSS, manifest/report JSON, a font mapping and
// three real fonts read from ../../../opentype/testdata/fonts relative to the
// test working directory. Call from TySE's internal package tests with that sibling
// checkout present. Setup failures call t.Fatal; t owns directory cleanup.
func New(t testing.TB) *Fixture {
	t.Helper()
	f := &Fixture{Dir: filepath.Join(t.TempDir(), "project"),
		Descriptor: publication.Descriptor{SchemaVersion: 1, Generation: "fixture-1",
			HTML: "_tyse/document.html", Manifest: "_tyse/manifest.json", Fonts: "fonts.yaml",
			Styles: []string{"tyse/base.css", "tyse/print.css"}},
		Files: map[string][]byte{
			"_tyse/document.html": []byte(`<html><head></head><body><main>
<section id="article-one"><p>A <b>B</b> <span dir="rtl">שלום</span></p></section>
<section id="article-two"><p>Second article.</p></section></main></body></html>`),
			"_tyse/manifest.json": []byte(`{"schema_version":1,"members":[{"title":"First","anchor":"article-one","source_url":"/one/"},{"title":"Second","anchor":"article-two","source_url":"/two/"}]}`),
			"tyse/base.css":       []byte(`body { hyphens:none; font-size:12px; color:#345678 } section + section { break-before:page }`),
			"tyse/print.css":      []byte(`body { font-size:20px }`),
			"font-report.json":    []byte(`{"publication":"published"}`),
		}}
	var names []string
	for _, filename := range []string{"GentiumPlus-R.ttf", "ShaperTestLatin-NoEacute.ttf", "NotoSansHebrew-Regular.ttf"} {
		data, err := os.ReadFile(filepath.Join("../../../opentype/testdata/fonts", filename))
		if err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("fonts/fontfind-%x.ttf", sha256.Sum256(data))
		f.Files[name] = data
		names = append(names, name)
	}
	f.Files["fonts.yaml"] = []byte(fmt.Sprintf("default: %s\nfallbacks: [%s]\nrules:\n  - weight: 700\n    path: %s\n", names[0], names[2], names[1]))
	f.Write(t)
	return f
}

// Write writes all Files beneath Dir, replaces Descriptor.Files with a sorted
// inventory of their sizes/hashes, and calls [Fixture.WriteDescriptor]. It creates
// needed directories and reports failures through t.Fatal. Files removed from the
// map are omitted from the new inventory but are not deleted from disk.
func (f *Fixture) Write(t testing.TB) {
	t.Helper()
	f.Descriptor.Files = nil
	for name, data := range f.Files {
		filename := filepath.Join(f.Dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, data, 0600); err != nil {
			t.Fatal(err)
		}
		f.Descriptor.Files = append(f.Descriptor.Files, publication.FileEntry{
			Path: name, Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	sort.Slice(f.Descriptor.Files, func(i, j int) bool { return f.Descriptor.Files[i].Path < f.Descriptor.Files[j].Path })
	f.WriteDescriptor(t)
}

// WriteDescriptor writes Descriptor to tyse-project.json without recomputing the
// inventory or validating metadata. Use it to construct invalid-descriptor test
// cases; use [Fixture.Write] after changing valid payload bytes. Dir must exist.
// Marshal or write failures call t.Fatal.
func (f *Fixture) WriteDescriptor(t testing.TB) {
	t.Helper()
	data, err := json.MarshalIndent(f.Descriptor, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.Dir, publication.DescriptorName), data, 0600); err != nil {
		t.Fatal(err)
	}
}
