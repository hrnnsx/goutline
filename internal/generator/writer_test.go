package generator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFile(t *testing.T) {
	t.Run("write file successfully", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "main.go")
		data := []byte("package main")

		err := WriteFile(filePath, data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		result, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("failed to read generated file: %v", err)
		}

		if string(result) != string(data) {
			t.Errorf("expected %q, got %q", data, result)
		}
	})

	t.Run("create parent directories automatically", func(t *testing.T) {
		tempDir := t.TempDir()
		filePath := filepath.Join(tempDir, "internal", "handler", "user.go")
		data := []byte("package handler")

		err := WriteFile(filePath, data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		result, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("failed to read generated file: %v", err)
		}

		if string(result) != string(data) {
			t.Errorf("expected %q, got %q", data, result)
		}
	})

	t.Run("fail when destination is invalid", func(t *testing.T) {
		tempDir := t.TempDir()

		// Create a regular file where a directory is expected.
		blocker := filepath.Join(tempDir, "blocker")
		err := os.WriteFile(blocker, []byte("test"), 0644)
		if err != nil {
			t.Fatalf("failed to create blocker file: %v", err)
		}

		filePath := filepath.Join(blocker, "main.go")

		err = WriteFile(filePath, []byte("package main"))
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	})
}
