package server

import (
	"path/filepath"
	"testing"

	"github.com/5731la/imgsrvr/server/selector/tools"
)

func TestReadKeysFilePaths(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{name: "valid file", file: "good_testkeys"},
		{name: "missing file", file: "nonfile", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tools.ReadKeys(filepath.Join("testdata", tt.file))
			if (err != nil) != tt.wantErr {
				t.Fatalf("ReadKeys() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
