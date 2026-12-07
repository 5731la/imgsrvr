package tools

import (
	"path/filepath"
	"testing"
)

func TestReadKeysLoadsEntries(t *testing.T) {
	previousKeys := keys
	keys = make(map[string]bool)
	defer func() { keys = previousKeys }()

	if err := ReadKeys(filepath.Join("..", "..", "testdata", "good_testkeys")); err != nil {
		t.Fatalf("ReadKeys() error = %v", err)
	}
	if !keys["foo"] {
		t.Fatal("ReadKeys() did not load the key")
	}
}
