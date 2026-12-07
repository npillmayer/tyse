// Package publication verifies and snapshots a prepared TySE project directory.
//
// [Load] reads [DescriptorName], validates the version-1 [Descriptor], and checks
// every [FileEntry] against the file's byte count and SHA-256. Reads use [os.Root]
// to confine paths and symlink resolution. The descriptor is limited to 1 MiB;
// the inventory permits at most 4096 regular files, 64 MiB per file and 512 MiB
// total. Keep a published project immutable while it is being loaded.
//
// The resulting [Snapshot] retains file bytes and read-time file identities.
// [Snapshot.Open] creates an independent reader over verified bytes without
// reopening a path. [Snapshot.FontPath] resolves mapping-relative font references
// against the inventory. [Snapshot.Inputs] and [Snapshot.Aliases] support output
// protection, including the descriptor and unused resources or evidence files.
//
// Treat exported snapshot metadata as read-only. Source names describe the paths
// at load time; they are labels, not a way to reopen verified input. A snapshot
// remains usable after the project directory is moved or removed.
//
// Inventory verification establishes consistency with the descriptor, not producer
// authenticity or rendering compatibility. This package retains the member
// manifest as a JSON object; it does not validate its selection or DOM semantics,
// parse the font mapping, load fonts, or render HTML/CSS.
package publication
