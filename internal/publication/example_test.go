package publication_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/npillmayer/tyse/internal/publication"
)

func ExampleLoad() {
	directory, err := os.MkdirTemp("", "tyse-project-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)
	// This example runs from internal/publication, beside the sibling font fixtures.
	font, err := os.ReadFile("../../../opentype/testdata/fonts/GentiumPlus-R.ttf")
	if err != nil {
		panic(err)
	}
	files := map[string][]byte{
		"document.html": []byte(`<body style="hyphens:none">Hello.</body>`),
		"manifest.json": []byte(`{"members":[]}`),
		"fonts.yaml":    []byte("default: body.ttf\n"),
		"body.ttf":      font,
	}
	descriptor := publication.Descriptor{
		SchemaVersion: 1, Generation: "example-1",
		HTML: "document.html", Styles: []string{},
		Manifest: "manifest.json", Fonts: "fonts.yaml",
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(directory, name), data, 0600); err != nil {
			panic(err)
		}
		descriptor.Files = append(descriptor.Files, publication.FileEntry{
			Path: name, Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
		})
	}
	data, err := json.Marshal(descriptor)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(directory, publication.DescriptorName), data, 0600); err != nil {
		panic(err)
	}
	project, err := publication.Load(context.Background(), directory)
	if err != nil {
		panic(err)
	}
	html, err := project.Open(project.Descriptor.HTML)
	if err != nil {
		panic(err)
	}
	data, err = io.ReadAll(html)
	if err != nil {
		panic(err)
	}
	fmt.Println(project.Descriptor.Generation)
	fmt.Println(string(data))
	// Output:
	// example-1
	// <body style="hyphens:none">Hello.</body>
}
