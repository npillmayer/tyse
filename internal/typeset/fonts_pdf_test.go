package typeset_test

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/core"
	"github.com/carlos7ags/folio/reader"
	"github.com/npillmayer/tyse/internal/typeset"
	"golang.org/x/image/font/sfnt"
)

func TestPDFFontMappingRulesAndFallback(t *testing.T) {
	dir := t.TempDir()
	// Distinct trusted TrueType fixtures identify the selected roles. Rules
	// deliberately map styles to these faces; no synthetic styling is expected.
	files := map[string]string{
		"regular": "GentiumPlus-R.ttf", "bold": "ShaperTestLatin-NoEacute.ttf",
		"italic": "ShaperTestLatin-NoADot.ttf", "mono": "ShaperTestLatin-NoRingAcute.ttf",
		"hebrew": "NotoSansHebrew-Regular.ttf",
	}
	programs := map[string][]byte{}
	roles := map[[32]byte]string{}
	for role, file := range files {
		program, err := os.ReadFile(filepath.Join("../../../opentype/testdata/fonts", file))
		if err != nil {
			t.Fatal(err)
		}
		programs[role] = program
		if err := os.WriteFile(filepath.Join(dir, role+".ttf"), program, 0600); err != nil {
			t.Fatal(err)
		}
		roles[sha256.Sum256(program)] = role
	}
	mapping, html := filepath.Join(dir, "fonts.yaml"), filepath.Join(dir, "input.html")
	writeFontInput(t, mapping, `default: regular.ttf
fallbacks: [hebrew.ttf]
rules:
  - family: serif
    weight: 700
    slant: normal
    path: bold.ttf
  - weight: 700
    path: mono.ttf
  - slant: italic
    path: italic.ttf
  - family: monospace
    path: mono.ttf
`)
	// The second bold rule must lose to the first. Hebrew requires explicit
	// coverage fallback. Existing paragraph traversal owns visual order.
	writeFontInput(t, html, `<html><body style="font-family:serif;hyphens:none">
		<p>A <span style="font-weight:700">B</span>
		<span style="font-style:italic">I</span>
		<span style="font-family:monospace">M</span>
		<span dir="rtl">שלום</span></p></body></html>`)
	opts := fixture()
	opts.FontFile = ""
	opts.FontsFile, opts.HTMLFile = mapping, html
	data, summary, err := typeset.Render(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 1 {
		t.Fatalf("pages: %d", summary.Pages)
	}
	document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(obj core.PdfObject) core.PdfObject {
		t.Helper()
		result, err := document.ResolveObject(obj)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	page, err := document.Page(0)
	if err != nil {
		t.Fatal(err)
	}
	resources, err := page.Resources()
	if err != nil {
		t.Fatal(err)
	}
	fonts := resolve(resources.Get("Font")).(*core.PdfDictionary)
	fontRoles := map[string]string{}
	for name, obj := range fonts.All() {
		type0 := resolve(obj).(*core.PdfDictionary)
		if type0.Get("ToUnicode") != nil {
			t.Fatal("mapping unexpectedly introduced semantic text")
		}
		cid := resolve(type0.Get("DescendantFonts").(*core.PdfArray).At(0)).(*core.PdfDictionary)
		descriptor := resolve(cid.Get("FontDescriptor")).(*core.PdfDictionary)
		program := resolve(descriptor.Get("FontFile2")).(*core.PdfStream)
		role := roles[sha256.Sum256(program.Data)]
		if role == "" {
			t.Fatal("PDF contains a font outside the explicit mapping")
		}
		fontRoles[name] = role
	}
	stream, err := page.ContentStream()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]map[uint16]bool{}
	var role string
	for _, op := range reader.ParseContentStream(stream) {
		switch op.Operator {
		case "Tf":
			role = fontRoles[strings.TrimPrefix(op.Operands[0].Value, "/")]
		case "Tj":
			code := op.Operands[0].Value
			if role == "" || len(code) != 2 {
				t.Fatalf("unbound font or invalid glyph code: %q, %x", role, code)
			}
			gid := uint16(code[0])<<8 | uint16(code[1])
			if gid == 0 {
				t.Fatal("explicit fallback left a missing glyph")
			}
			if seen[role] == nil {
				seen[role] = map[uint16]bool{}
			}
			seen[role][gid] = true
		}
	}
	// Compare actual GIDs and embedded programs, without extracting semantic
	// text or inventing another glyph/style mapping in the renderer.
	for role, char := range map[string]rune{"regular": 'A', "bold": 'B', "italic": 'I', "mono": 'M', "hebrew": 'ש'} {
		font, err := sfnt.Parse(programs[role])
		if err != nil {
			t.Fatal(err)
		}
		gid, err := font.GlyphIndex(&sfnt.Buffer{}, char)
		if err != nil || gid == 0 || !seen[role][uint16(gid)] {
			t.Fatalf("%s did not paint its expected glyph %d: %v", role, gid, err)
		}
	}
}

func writeFontInput(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}
