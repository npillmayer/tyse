package typeset_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/core"
	"github.com/carlos7ags/folio/reader"
	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/tyse/internal/typeset"
)

func fixture() typeset.Options {
	return typeset.Options{
		HTMLFile: "../../examples/content.html", TemplateFile: "../../examples/pages.html",
		FontFile: "../../../opentype/testdata/fonts/GentiumPlus-R.ttf",
	}
}

func input(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRenderSelectedPages(t *testing.T) {
	opts := fixture()
	data, summary, err := typeset.Render(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 2 || doc.PageCount() != 2 {
		t.Fatalf("pages: summary=%+v PDF=%d", summary, doc.PageCount())
	}
	font, err := os.ReadFile(opts.FontFile)
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(obj core.PdfObject) core.PdfObject {
		t.Helper()
		v, err := doc.ResolveObject(obj)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	var glyphs int
	for i := range doc.PageCount() {
		page, err := doc.Page(i)
		if err != nil {
			t.Fatal(err)
		}
		if page.Width != 480 || page.Height != 660 {
			t.Fatalf("page %d: dimensions %gx%g", i+1, page.Width, page.Height)
		}
		resources, err := page.Resources()
		if err != nil {
			t.Fatal(err)
		}
		fonts := resolve(resources.Get("Font")).(*core.PdfDictionary)
		fontCount := 0
		for _, obj := range fonts.All() {
			fontCount++
			type0 := resolve(obj).(*core.PdfDictionary)
			cid := resolve(type0.Get("DescendantFonts").(*core.PdfArray).At(0)).(*core.PdfDictionary)
			descriptor := resolve(cid.Get("FontDescriptor")).(*core.PdfDictionary)
			program := resolve(descriptor.Get("FontFile2")).(*core.PdfStream)
			if !bytes.Equal(program.Data, font) {
				t.Fatal("PDF did not embed the explicitly selected font")
			}
		}
		if fontCount != 1 {
			t.Fatalf("page %d: expected exactly the explicit font", i+1)
		}
		stream, err := page.ContentStream()
		if err != nil {
			t.Fatal(err)
		}
		matrices, pageGlyphs := 0, 0
		var rectangles [][4]float64
		for _, op := range reader.ParseContentStream(stream) {
			switch op.Operator {
			case "Tm":
				x, y := number(t, op.Operands[4]), number(t, op.Operands[5])
				if x < 0 || x > page.Width || y < 0 || y > page.Height {
					t.Fatalf("page %d: glyph outside sheet: %g,%g", i+1, x, y)
				}
				// Frame origin, frame edges and source edges must be applied once.
				if matrices == 0 && math.Abs(x-63) > 1e-6 {
					t.Fatalf("page %d: first glyph x=%g, want 63 bp", i+1, x)
				}
				matrices++
			case "Tj":
				pageGlyphs++
			case "re":
				var rect [4]float64
				for j := range rect {
					rect[j] = number(t, op.Operands[j])
				}
				rectangles = append(rectangles, rect)
			}
		}
		if pageGlyphs == 0 || pageGlyphs != matrices {
			t.Fatalf("page %d: %d glyphs, %d positions", i+1, pageGlyphs, matrices)
		}
		glyphs += pageGlyphs
		for _, want := range [][4]float64{{0, 0, 480, 660}, {36, 52.5, 409.5, 574.5}, {36, 36.75, 408, 2.25}} {
			found := false
			for _, got := range rectangles {
				found = found || got == want
			}
			if !found {
				t.Errorf("page %d: missing decoration %v", i+1, want)
			}
		}
	}
	if glyphs != summary.Glyphs {
		t.Fatalf("PDF glyphs=%d summary=%d", glyphs, summary.Glyphs)
	}
}

func number(t *testing.T, token reader.Token) float64 {
	t.Helper()
	n, err := strconv.ParseFloat(token.Value, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRenderFlowsAndAppliesExplicitCSS(t *testing.T) {
	opts := fixture()
	opts.HTMLFile = input(t, "long.html", `<body style="hyphens:none;margin:0"><p>`+
		strings.Repeat("Prepared words continue through the next frame. ", 100)+`</p></body>`)
	opts.CSSFile = input(t, "content.css", `body {font-size:20px;color:#234567}`)
	opts.TemplateCSSFile = input(t, "pages.css", `.page {width:720px;height:960px} .main {height:400px}`)
	data, summary, err := typeset.Render(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages < 2 || summary.Pages != doc.PageCount() {
		t.Fatalf("long paragraph did not flow: %+v", summary)
	}
	page, err := doc.Page(0)
	if err != nil || page.Width != 540 || page.Height != 720 {
		t.Fatalf("template CSS not applied: %v, %v", page, err)
	}
	stream, err := page.ContentStream()
	if err != nil {
		t.Fatal(err)
	}
	fontSize := false
	for _, op := range reader.ParseContentStream(stream) {
		if op.Operator == "Tf" && number(t, op.Operands[1]) == 15 {
			fontSize = true
		}
	}
	if !fontSize {
		t.Fatal("content CSS font-size was not applied")
	}
}

func TestRenderFailuresPublishNothing(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	missing := fixture()
	missing.FontFile = filepath.Join(t.TempDir(), "missing.ttf")
	manual := fixture()
	manual.HTMLFile = input(t, "manual.html", `<body>A default manual-hyphenation paragraph.</body>`)
	late := fixture()
	late.HTMLFile = input(t, "late.html", `<body style="hyphens:none"><p>First page.</p>`+
		`<p style="break-before:page;color:rgba(0,0,0,0.5)">Second page.</p></body>`)
	noFit := fixture()
	noFit.TemplateCSSFile = input(t, "tiny.css", `.main {height:1px;padding:0;border:0}`)
	for _, tc := range []struct {
		name    string
		ctx     context.Context
		opts    typeset.Options
		cause   error
		message string
	}{
		{"cancel", canceled, fixture(), context.Canceled, ""},
		{"font", context.Background(), missing, fs.ErrNotExist, missing.FontFile},
		{"manual policy", context.Background(), manual, nil, "prepare"},
		{"late paint", context.Background(), late, pdf.ErrUnsupported, "paint page 2"},
		{"incomplete pagination", context.Background(), noFit, nil, "pagination incomplete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, summary, err := typeset.Render(tc.ctx, tc.opts)
			if err == nil || data != nil || summary != (typeset.Summary{}) {
				t.Fatalf("partial publication: %d bytes, %+v, %v", len(data), summary, err)
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("lost cause %v: %v", tc.cause, err)
			}
			if !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("lost diagnostic %q: %v", tc.message, err)
			}
		})
	}
}
