package typeset

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/typography/fontresource"
	"github.com/npillmayer/typography/glyphing"
	glyphot "github.com/npillmayer/typography/glyphing/adapter/opentype"
	"gopkg.in/yaml.v3"
)

// fontMapping holds a required default and ordered rules/fallbacks in the resolved
// YAML format. After parsing, every path has passed the mode-specific resolver.
// Matching and glyph coverage are delegated to typography.
type fontMapping struct {
	Default   string     `yaml:"default"`
	Fallbacks []string   `yaml:"fallbacks"`
	Rules     []fontRule `yaml:"rules"`
}

// fontRule selects a concrete face by CSS family, weight and slant. Empty family
// or slant and zero weight are wildcards; rule order breaks matching ties.
type fontRule struct {
	Family string `yaml:"family"`
	Weight int    `yaml:"weight"`
	Slant  string `yaml:"slant"`
	Path   string `yaml:"path"`
}

// readFontMapping reads a manual mapping. Its relative references resolve beside
// the YAML file; absolute references remain valid in manual mode.
func readFontMapping(path string) (fontMapping, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return fontMapping{}, fmt.Errorf("font mapping %q: %w", path, err)
	}
	return parseFontMapping(data, path, func(p string) (string, error) {
		if filepath.IsAbs(p) {
			return p, nil
		}
		return filepath.Join(filepath.Dir(path), p), nil
	})
}

// parseFontMapping validates exactly one strict YAML document, then resolves all
// paths, including unused entries. resolve distinguishes manual filesystem paths
// from confined project inventory names; name labels diagnostics in either mode.
func parseFontMapping(data []byte, name string, resolve func(string) (string, error)) (mapping fontMapping, err error) {
	defer func() {
		if err != nil {
			mapping = fontMapping{}
			err = fmt.Errorf("font mapping %q: %w", name, err)
		}
	}()
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&mapping); err != nil {
		return mapping, err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return mapping, fmt.Errorf("expected exactly one YAML document")
	}
	if mapping.Default == "" {
		return mapping, fmt.Errorf("default font path required")
	}
	mapping.Default, err = resolve(mapping.Default)
	if err != nil {
		return mapping, fmt.Errorf("default: %w", err)
	}
	for i, p := range mapping.Fallbacks {
		if p == "" {
			return mapping, fmt.Errorf("fallback %d: font path required", i+1)
		}
		mapping.Fallbacks[i], err = resolve(p)
		if err != nil {
			return mapping, fmt.Errorf("fallback %d: %w", i+1, err)
		}
	}
	for i := range mapping.Rules {
		rule := &mapping.Rules[i]
		if rule.Path == "" {
			return mapping, fmt.Errorf("row %d: font path required", i+1)
		}
		if rule.Weight < 0 || rule.Weight > 1000 ||
			(rule.Slant != "" && rule.Slant != "normal" && rule.Slant != "italic" && rule.Slant != "oblique") {
			return mapping, fmt.Errorf("invalid font mapping row %d", i+1)
		}
		rule.Path, err = resolve(rule.Path)
		if err != nil {
			return mapping, fmt.Errorf("row %d: %w", i+1, err)
		}
	}
	return mapping, nil
}

// paths enumerates every resolved font reference for loading and output protection.
// Repeated paths are preserved; the resource loader deduplicates retained faces.
func (m fontMapping) paths() []string {
	paths := []string{m.Default}
	for _, rule := range m.Rules {
		paths = append(paths, rule.Path)
	}
	return append(paths, m.Fallbacks...)
}

// loadResources constructs a typography style mapper from concrete font resources.
// A nil resources map uses the file loader; a nonnil map must supply a verified
// resource for every path. Missing project resources never fall back to disk.
// Faces are retained once per resource identity, while rule/fallback order remains
// intact. Coverage selection occurs later in typography, without font discovery.
func (m fontMapping) loadResources(ctx context.Context, resources map[string]*fontresource.Resource) (*glyphing.StyleMapper, error) {
	services := glyphot.Services{}
	fonts := glyphing.SelectedFonts{Size: 12 * dimen.BP}
	seen := make(map[string]bool)
	load := func(path string) (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		var resource *fontresource.Resource
		filename := path
		if resources != nil {
			resource = resources[path]
			if resource == nil {
				return "", fmt.Errorf("font %q: verified resource missing", path)
			}
			filename = ""
		}
		face, err := services.Load(ctx, filename, resource)
		if err != nil {
			return "", fmt.Errorf("font %q: %w", path, err)
		}
		id := face.Resource.ID()
		if !seen[id] {
			seen[id] = true
			fonts.Faces = append(fonts.Faces, face)
		}
		return id, nil
	}
	var err error
	fonts.Default, err = load(m.Default)
	if err != nil {
		return nil, err
	}
	for i, rule := range m.Rules {
		id, err := load(rule.Path)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}
		fonts.Rules = append(fonts.Rules, glyphing.SelectedRule{
			Family: rule.Family, Weight: rule.Weight, Slant: rule.Slant, ResourceID: id,
		})
	}
	for i, path := range m.Fallbacks {
		id, err := load(path)
		if err != nil {
			return nil, fmt.Errorf("fallback %d: %w", i+1, err)
		}
		fonts.Fallbacks = append(fonts.Fallbacks, id)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return glyphing.NewStyleMapper(fonts, services)
}
