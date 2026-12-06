package typeset

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrOutputAliasesInput reports a destination that would replace a selected input.
var ErrOutputAliasesInput = errors.New("output aliases input")

// RenderFile renders and publishes a PDF, rejecting destination aliases of the
// HTML, template, CSS, mapping and all mapped font files. Project mode also
// protects its descriptor and every inventoried file. Failure returns a zero
// summary and leaves any existing destination unchanged.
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

// Reject accidental replacement of an input, including hard-link aliases.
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

// WriteFile publishes complete PDF bytes via a temporary file beside the
// destination. It preserves any existing destination on write/close/cancellation
// failure. The parent directory must exist. Rename is the publication boundary;
// this promises atomic visibility, not crash durability.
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
