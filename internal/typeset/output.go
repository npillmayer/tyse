package typeset

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrOutputAliasesInput identifies an output destination that aliases a selected
// input. [RenderFile] wraps it with path context; test it with errors.Is.
var ErrOutputAliasesInput = errors.New("output aliases input")

// RenderFile renders and publishes a PDF, rejecting destination aliases of the
// HTML, template, CSS, mapping and all mapped font files. Project mode also
// protects its descriptor and every inventoried file. Failure returns a zero
// summary and leaves any existing destination unchanged.
//
// ctx must be nonnil. destination must be a nonempty file path with an existing
// parent directory. Relative destinations use the working directory. Successful
// publication replaces an existing destination using [WriteFile]. Input identities
// are checked during loading; callers must keep source paths stable during the job.
func RenderFile(ctx context.Context, opts Options, destination string) (Summary, error) {
	if destination == "" {
		return Summary{}, fmt.Errorf("output destination required")
	}
	data, summary, err := renderDocument(ctx, opts, destination)
	if err != nil {
		return Summary{}, err
	}
	if err := WriteFile(ctx, destination, data); err != nil {
		return Summary{}, err
	}
	return summary, nil
}

// checkDestination compares lexical paths and existing file identities, including
// hard-link and symlink aliases. Missing input errors belong to the input loaders.
func checkDestination(destination string, inputs []string) error {
	out, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	outInfo, _ := os.Stat(out)
	for _, input := range inputs {
		if input == "" {
			continue
		}
		path, err := filepath.Abs(input)
		if err != nil {
			return err
		}
		info, _ := os.Stat(path)
		if path == out || (outInfo != nil && info != nil && os.SameFile(outInfo, info)) {
			return fmt.Errorf("%w: output %q aliases input %q", ErrOutputAliasesInput, destination, input)
		}
	}
	return nil
}

// WriteFile publishes data via a private (0600) temporary file beside destination.
// ctx must be nonnil, destination nonempty, and data nonempty. The caller must
// supply complete PDF bytes, keep them unchanged during the call, and ensure the
// parent directory exists. This helper neither validates PDF syntax nor checks
// input aliases; prefer [RenderFile] for a rendering job.
//
// Write, close, cancellation and rename failures leave an existing destination
// unchanged and trigger temporary-file cleanup. Cancellation is checked before
// writing and before rename. Rename commits the file; there is no cancellation
// rollback after that point. Publication provides atomic visibility, not crash
// durability, and does not preserve the previous destination's permissions.
func WriteFile(ctx context.Context, destination string, data []byte) error {
	if ctx == nil || destination == "" || len(data) == 0 {
		return fmt.Errorf("output: context, destination and complete PDF bytes required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(destination), ".tyse-*.pdf")
	if err != nil {
		return fmt.Errorf("output %q: %w", destination, err)
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return fmt.Errorf("write output %q: %w", destination, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close output %q: %w", destination, closeErr)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), destination); err != nil {
		return fmt.Errorf("publish output %q: %w", destination, err)
	}
	return nil
}
