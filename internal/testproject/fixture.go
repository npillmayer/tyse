// Package testproject supplies synthetic prepared-project fixtures. These test
// the consumer contract, not Hugo's assembly validator or fontfind's collector.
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

type Fixture struct {
	Dir        string
	Descriptor publication.Descriptor
	Files      map[string][]byte
}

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

// Write republishes fixture bytes and hashes after an intentional test edit.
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
