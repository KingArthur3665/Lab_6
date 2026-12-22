package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessFile(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "обычный файл",
			content: "Артур, 21 год, Ставрополь",
			wantErr: false,
		},
		{
			name:    "пустой файл",
			content: "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, "test.txt")

			err := os.WriteFile(path, []byte(tt.content), 0600)
			if err != nil {
				t.Fatal(err)
			}

			err = processFile(path)

			if (err != nil) != tt.wantErr {
				t.Fatalf("processFile() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProcessFileNotFound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.txt")

	err := processFile(path)

	if err == nil {
		t.Fatal("ожидалась ошибка открытия файла")
	}

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ожидалась os.ErrNotExist, получено: %v", err)
	}
}
