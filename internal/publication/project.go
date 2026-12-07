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

// DescriptorName is the required descriptor filename at the project root.
const DescriptorName = "tyse-project.json"

const (
	maxDescriptorBytes = 1 << 20
	maxFileBytes       = 64 << 20
	maxProjectBytes    = 512 << 20
	maxFiles           = 4096
)

// Descriptor names the inputs and expected file contents of a version-1 project.
// All JSON fields are required; Styles may be an empty array, but not null.
// Paths use canonical relative slash syntax and must identify inventoried files.
// [Load] rejects invalid versions, unknown/duplicate keys and inconsistent inputs.
type Descriptor struct {
	// SchemaVersion must be 1.
	SchemaVersion int `json:"schema_version"`
	// Generation is a nonblank producer-assigned label, not a computed digest.
	Generation string `json:"generation"`
	// HTML names the assembled content document.
	HTML string `json:"html"`
	// Styles names external content stylesheets in cascade order.
	// The renderer applies them after embedded head styles.
	Styles []string `json:"styles"`
	// Manifest names the member metadata, retained as an opaque JSON object.
	Manifest string `json:"manifest"`
	// Fonts names the resolved YAML font mapping, not acquisition requirements.
	Fonts string `json:"fonts"`
	// Files inventories all declared inputs, mapped fonts and captured resources
	// or evidence. Paths must be unique and must not include DescriptorName.
	Files []FileEntry `json:"files"`
}

// FileEntry describes one regular file whose bytes must match the inventory.
// Every JSON field must be present, including a zero Size for an empty file.
type FileEntry struct {
	// Path is a canonical, project-relative slash path without dot segments,
	// backslashes, drive syntax or a URL scheme.
	Path string `json:"path"`
	// Size is the byte count, from zero through 64 MiB inclusive.
	Size int64 `json:"size"`
	// SHA256 is the 64-character lowercase hexadecimal digest, with no prefix.
	SHA256 string `json:"sha256"`
}

// Snapshot owns the descriptor and verified file bytes produced by [Load]. Its
// zero value is not a loaded project. It needs no Close call: Load closes all
// file handles, and [Snapshot.Open] returns independent readers over retained data.
//
// Treat Descriptor and Directory as read-only, including Descriptor's slices.
// Changing those exported values does not update or revalidate retained bytes.
// With metadata left unchanged, concurrent calls may read a snapshot using
// separate readers; callers must synchronize access to an individual reader.
type Snapshot struct {
	// Descriptor is the validated project metadata, in producer-supplied order.
	Descriptor Descriptor
	// Directory is the absolute directory name at load time. It may contain a
	// symlink and is not updated if the project is moved afterward.
	Directory  string
	files      map[string][]byte
	identities map[string]fs.FileInfo
}

// Load validates a directory containing [DescriptorName] and snapshots its files.
// ctx must be nonnil. A relative directory uses the process working directory.
// Success returns all inventoried bytes plus the descriptor; failure returns a
// nil snapshot and an error with project/file context. Wrapped filesystem and
// cancellation errors remain available through errors.Is.
//
// Load checks sizes and SHA-256 digests, including unused fonts and evidence,
// and requires the member manifest to be a JSON object. It does not interpret
// the font mapping or certify the content's rendering profile. Reads use
// [os.Root] to reject paths and symlinks escaping the directory.
//
// Keep the project immutable during loading. Validation compares each retained
// file with the descriptor; it is not an atomic filesystem snapshot or a producer
// signature. File handles are closed before return, and later changes to source
// files cannot alter the returned snapshot.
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

// validate checks the descriptor's shape, bounds and input references before any
// inventory payload is opened. Content verification belongs to Load's read loop.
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

// validPath accepts canonical slash paths and excludes URL/drive syntax,
// backslashes, NUL and the root directory itself. os.Root checks symlink traversal.
func validPath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00")
}

// FontPath resolves a mapping-relative reference to an inventoried project file.
// mapping must be the validated root-relative mapping name (normally
// s.Descriptor.Fonts). The result is a root-relative slash path usable with [Snapshot.Open].
// Parent segments are permitted only when the resolved path remains inside the
// project. Absolute paths, URLs and uninventoried files are errors. No file is
// opened or parsed by this method.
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

// Open returns a new reader over the retained bytes for an exact inventory path
// or [DescriptorName]. It does not resolve aliases or reopen the filesystem.
// Missing names return an error. Each reader starts at offset zero, needs no
// closing, and remains usable if the original file is changed or removed.
func (s *Snapshot) Open(name string) (*bytes.Reader, error) {
	data, ok := s.files[name]
	if !ok {
		return nil, fmt.Errorf("file %q is not in the project snapshot", name)
	}
	return bytes.NewReader(data), nil
}

// SourceName joins a validated project-relative slash path to the load-time
// Directory using OS path syntax. It supplies diagnostic labels only: it neither
// checks inventory membership nor opens the file. Use [Snapshot.Open] for data.
func (s *Snapshot) SourceName(name string) string {
	return filepath.Join(s.Directory, filepath.FromSlash(name))
}

// Inputs returns a new, unordered slice of absolute load-time paths for the
// descriptor and all inventoried files, including unused fonts and evidence.
// Callers can compare these paths with an output destination. Use [Snapshot.Aliases]
// as well when checking the identities of the files actually read.
func (s *Snapshot) Inputs() []string {
	paths := make([]string, 0, len(s.files))
	for name := range s.files {
		paths = append(paths, s.SourceName(name))
	}
	return paths
}

// Aliases reports whether info identifies any file read by Load, including the
// descriptor. It compares retained file identities with os.SameFile and performs
// no filesystem lookup. Nil info returns false. Callers must also compare path
// names when protecting inputs against output replacement.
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

// readFile returns bounded bytes and the opened file's identity. Reading one
// byte past limit detects growth after Stat; Load verifies the exact size/hash.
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

// contextReader checks cancellation between reads; it cannot interrupt a blocked
// filesystem read already in progress.
type contextReader struct {
	ctx context.Context
	r   io.Reader
}

// Read reports cancellation before delegating the next read to the wrapped reader.
func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
