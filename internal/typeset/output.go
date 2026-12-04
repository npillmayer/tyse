package typeset

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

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
