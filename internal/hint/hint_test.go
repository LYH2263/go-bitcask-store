package hint_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/LYH2263/go-bitcask-store/internal/hint"
)

func TestHintRoundTrip(t *testing.T) {
	dir := t.TempDir()
	hp := filepath.Join(dir, "hint")
	dp := filepath.Join(dir, "data")
	if err := os.WriteFile(dp, []byte("HELLO"), 0644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(hp)
	if err != nil {
		t.Fatal(err)
	}
	rec := hint.Record{Key: "k1", ValueOffset: 0, ValueLen: 5}
	if err := hint.Encode(f, rec); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	rf, err := os.Open(hp)
	if err != nil {
		t.Fatal(err)
	}
	defer rf.Close()
	got, err := hint.Decode(rf, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.ValueOffset != 0 {
		t.Fatalf("offset=%d want 0", got.ValueOffset)
	}
	data, err := os.ReadFile(dp)
	if err != nil {
		t.Fatal(err)
	}
	if string(data[got.ValueOffset:got.ValueOffset+uint64(got.ValueLen)]) != "HELLO" {
		t.Fatalf("value mismatch via hint offset")
	}
}
