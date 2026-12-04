package typeset_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/npillmayer/tyse/internal/typeset"
)

func TestWriteFilePublication(t *testing.T) {
	dir := t.TempDir()
	destination := filepath.Join(dir, "output.pdf")
	before := []byte("previous output")
	if err := os.WriteFile(destination, before, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := typeset.WriteFile(ctx, destination, []byte("new output")); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	after, err := os.ReadFile(destination)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("cancellation changed destination: %v", err)
	}
	// An existing directory makes rename fail after the temporary file was written.
	blocked := filepath.Join(dir, "directory.pdf")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := typeset.WriteFile(context.Background(), blocked, []byte("new output")); err == nil {
		t.Fatal("expected publication failure")
	}
	if info, err := os.Stat(blocked); err != nil || !info.IsDir() {
		t.Fatalf("failed rename changed destination: %v", err)
	}
	data, _, err := typeset.Render(context.Background(), fixture())
	if err != nil {
		t.Fatal(err)
	}
	if err := typeset.WriteFile(context.Background(), destination, data); err != nil {
		t.Fatal(err)
	}
	after, err = os.ReadFile(destination)
	if err != nil || !bytes.Equal(data, after) {
		t.Fatalf("complete output not published: %v", err)
	}
	temps, err := filepath.Glob(filepath.Join(dir, ".tyse-*.pdf"))
	if err != nil || len(temps) != 0 {
		t.Fatalf("temporary output leaked: %v, %v", temps, err)
	}
}
