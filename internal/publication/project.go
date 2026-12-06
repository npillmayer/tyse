// Package publication reads TySE's portable, versioned prepared-project input.
// It verifies files and retains their bytes; assembly and acquisition stay upstream.
package publication

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const DescriptorName = "tyse-project.json"

const (
	maxDescriptorBytes = 1 << 20
	maxFileBytes       = 64 << 20
	maxProjectBytes    = 512 << 20
	maxFiles           = 4096
)

// Descriptor is the consumer contract, not Hugo-adapter's internal result format.
// Paths use slash separators and are relative to the project root.
type Descriptor struct {
	SchemaVersion int         `json:"schema_version"`
	Generation    string      `json:"generation"`
	HTML          string      `json:"html"`
	Styles        []string    `json:"styles"`
	Manifest      string      `json:"manifest"`
	Fonts         string      `json:"fonts"`
	Files         []FileEntry `json:"files"`
}

type FileEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Snapshot owns verified bytes, including the opaque member manifest and any
// inventoried resources/evidence. Open exposes readers, never mutable slices.
type Snapshot struct {
	Descriptor Descriptor
	Directory  string
	files      map[string][]byte
	identities map[string]fs.FileInfo
}

// Load reads a directory containing DescriptorName. It never follows references
// outside the root or fetches URLs. os.Root confines even symlink resolution.
func Load(ctx context.Context, directory string) (snapshot *Snapshot, err error) {
	defer func() {
		if err != nil {
			snapshot = nil
			err = fmt.Errorf("publication %q: %w", directory, err)
		}
	}()
	if ctx == nil {
		return nil, fmt.Errorf("context required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	data, info, err := readFile(ctx, root, DescriptorName, maxDescriptorBytes)
	if err != nil {
		return nil, err
	}
	var descriptor Descriptor
	if err := decodeDescriptor(data, &descriptor); err != nil {
		return nil, fmt.Errorf("%s: %w", DescriptorName, err)
	}
	if err := descriptor.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", DescriptorName, err)
	}
	snapshot = &Snapshot{Descriptor: descriptor, Directory: abs,
		files:      map[string][]byte{DescriptorName: data},
		identities: map[string]fs.FileInfo{DescriptorName: info}}
	for _, entry := range descriptor.Files {
		data, info, err := readFile(ctx, root, entry.Path, entry.Size)
		if err != nil {
			return nil, err
		}
		if int64(len(data)) != entry.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != entry.SHA256 {
			return nil, fmt.Errorf("file %q: size or SHA-256 mismatch", entry.Path)
		}
		snapshot.files[entry.Path], snapshot.identities[entry.Path] = data, info
	}
	// Retain the producer's manifest without reimplementing its request, selection,
	// normalization or DOM validation. It must at least be a JSON object.
	manifest := bytes.TrimSpace(snapshot.files[descriptor.Manifest])
	if !json.Valid(manifest) || len(manifest) == 0 || manifest[0] != '{' {
		return nil, fmt.Errorf("manifest %q: expected a JSON object", descriptor.Manifest)
	}
	return snapshot, ctx.Err()
}

func (d Descriptor) validate() error {
	if d.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema_version %d (want 1)", d.SchemaVersion)
	}
	if strings.TrimSpace(d.Generation) == "" {
		return fmt.Errorf("generation required")
	}
	if d.Styles == nil || len(d.Files) == 0 || len(d.Files) > maxFiles {
		return fmt.Errorf("styles array and 1..%d inventory files required", maxFiles)
	}
	inventory := make(map[string]bool, len(d.Files))
	var total int64
	for _, entry := range d.Files {
		if !validPath(entry.Path) || entry.Path == DescriptorName || inventory[entry.Path] {
			return fmt.Errorf("invalid, reserved or duplicate inventory path %q", entry.Path)
		}
		digest, err := hex.DecodeString(entry.SHA256)
		if err != nil || len(digest) != sha256.Size || entry.SHA256 != strings.ToLower(entry.SHA256) {
			return fmt.Errorf("file %q: lowercase SHA-256 required", entry.Path)
		}
		if entry.Size < 0 || entry.Size > maxFileBytes {
			return fmt.Errorf("file %q: size must be 0..%d bytes", entry.Path, maxFileBytes)
		}
		total += entry.Size
		inventory[entry.Path] = true
	}
	if total > maxProjectBytes {
		return fmt.Errorf("project exceeds %d bytes", maxProjectBytes)
	}
	references := append([]string{d.HTML, d.Manifest, d.Fonts}, d.Styles...)
	seen := make(map[string]bool, len(references))
	for _, name := range references {
		if !validPath(name) || !inventory[name] || seen[name] {
			return fmt.Errorf("invalid, uninventoried or duplicate input %q", name)
		}
		seen[name] = true
	}
	return nil
}

// validPath also excludes URL/drive syntax and nonportable backslashes.
func validPath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00")
}

// FontPath resolves a mapping-relative reference to an inventoried project file.
// A relative parent segment is allowed only if the result stays within the root.
func (s *Snapshot) FontPath(mapping, reference string) (string, error) {
	if reference == "" || path.IsAbs(reference) || strings.ContainsAny(reference, "\\:\x00") {
		return "", fmt.Errorf("font path %q must be project-relative", reference)
	}
	name := path.Join(path.Dir(mapping), reference)
	if !validPath(name) || name == DescriptorName || s.files[name] == nil {
		return "", fmt.Errorf("font path %q escapes the project or is not inventoried", reference)
	}
	return name, nil
}

func (s *Snapshot) Open(name string) (*bytes.Reader, error) {
	data, ok := s.files[name]
	if !ok {
		return nil, fmt.Errorf("file %q is not in the project snapshot", name)
	}
	return bytes.NewReader(data), nil
}

func (s *Snapshot) SourceName(name string) string {
	return filepath.Join(s.Directory, filepath.FromSlash(name))
}

// Inputs includes the descriptor and all inventoried files, even unused fonts
// and preparation evidence. Identities refer to the files actually read.
func (s *Snapshot) Inputs() []string {
	paths := make([]string, 0, len(s.files))
	for name := range s.files {
		paths = append(paths, s.SourceName(name))
	}
	return paths
}

func (s *Snapshot) Aliases(info fs.FileInfo) bool {
	if info != nil {
		for _, input := range s.identities {
			if os.SameFile(info, input) {
				return true
			}
		}
	}
	return false
}

func readFile(ctx context.Context, root *os.Root, name string, limit int64) ([]byte, fs.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	// Avoid opening known special files (for example a FIFO), then recheck the
	// opened handle. Project producers must not mutate a published generation.
	before, err := root.Stat(filepath.FromSlash(name))
	if err != nil {
		return nil, nil, fmt.Errorf("file %q: %w", name, err)
	}
	if !before.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("file %q: expected a regular file", name)
	}
	f, err := root.Open(filepath.FromSlash(name))
	if err != nil {
		return nil, nil, fmt.Errorf("file %q: %w", name, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("file %q: %w", name, err)
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, nil, fmt.Errorf("file %q: expected a regular file of at most %d bytes", name, limit)
	}
	data, err := io.ReadAll(io.LimitReader(contextReader{ctx, f}, limit+1))
	if err != nil {
		return nil, nil, fmt.Errorf("file %q: %w", name, err)
	}
	if int64(len(data)) > limit {
		return nil, nil, fmt.Errorf("file %q: exceeds %d bytes", name, limit)
	}
	return data, info, ctx.Err()
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
