package typeset_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/npillmayer/tyse/internal/typeset"
)

func ExampleRender() {
	// Go examples run from this package directory, internal/typeset.
	data, summary, err := typeset.Render(context.Background(), typeset.Options{
		HTMLFile:     "../../examples/content.html",
		TemplateFile: "../../examples/pages.html",
		FontFile:     "../../../opentype/testdata/fonts/GentiumPlus-R.ttf",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d pages\n", summary.Pages)
	fmt.Printf("PDF header: %s\n", data[:5])
	// Output:
	// 2 pages
	// PDF header: %PDF-
}

func ExampleRenderFile() {
	directory, err := os.MkdirTemp("", "tyse-pdf-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)
	summary, err := typeset.RenderFile(context.Background(), typeset.Options{
		HTMLFile:     "../../examples/content.html",
		TemplateFile: "../../examples/pages.html",
		FontsFile:    "../../examples/fonts.yaml",
	}, filepath.Join(directory, "book.pdf"))
	if err != nil {
		panic(err)
	}
	fmt.Printf("published %d pages\n", summary.Pages)
	// Output: published 2 pages
}
