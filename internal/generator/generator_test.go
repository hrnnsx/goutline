package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hrnnsx/goutline/internal/config"
)

func TestGenerate(t *testing.T) {
	t.Run("generate base project successfully", func(t *testing.T) {
		tempDir := t.TempDir()

		originalDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("failed to get current directory: %v", err)
		}

		err = os.Chdir(tempDir)
		if err != nil {
			t.Fatalf("failed to change directory: %v", err)
		}

		defer func() {
			if err := os.Chdir(originalDir); err != nil {
				t.Errorf("failed to restore working directory: %v", err)
			}
		}()

		cfg := &config.Config{
			Project: config.ProjectConfig{
				Name:   "test-api",
				Module: "github.com/example/test-api",
			},
			Framework: config.FrameworkConfig{
				Provider: "gin",
			},
			API: config.APIConfig{
				Protocol:      "rest",
				Serialization: "json",
			},
		}

		err = Generate(cfg)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		projectPath := filepath.Join(tempDir, "test-api")

		expectedFiles := []string{
			"main.go",
			"README.md",
			".gitignore",
			".env.example",
			".air.toml",
		}

		for _, file := range expectedFiles {
			filePath := filepath.Join(projectPath, file)

			if _, err := os.Stat(filePath); err != nil {
				t.Errorf("expected file %s to exist: %v", file, err)
			}
		}

		mainFile, err := os.ReadFile(filepath.Join(projectPath, "main.go"))
		if err != nil {
			t.Fatalf("failed to read main.go: %v", err)
		}

		if strings.Contains(string(mainFile), "{{.Project.Name}}") {
			t.Error("main.go still contains template placeholders")
		}

		if !strings.Contains(string(mainFile), "test-api") {
			t.Error("main.go does not contain the project name")
		}

		if !strings.Contains(string(mainFile), "github.com/example/test-api") {
			t.Error("main.go does not contain the project module")
		}
	})

	t.Run("fail when project directory is not empty", func(t *testing.T) {
		tempDir := t.TempDir()

		originalDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("failed to get current directory: %v", err)
		}

		err = os.Chdir(tempDir)
		if err != nil {
			t.Fatalf("failed to change directory: %v", err)
		}

		defer func() {
			if err := os.Chdir(originalDir); err != nil {
				t.Errorf("failed to restore working directory: %v", err)
			}
		}()

		projectPath := filepath.Join(tempDir, "test-api")

		err = os.MkdirAll(projectPath, 0755)
		if err != nil {
			t.Fatalf("failed to create project directory: %v", err)
		}

		err = os.WriteFile(
			filepath.Join(projectPath, "existing.txt"),
			[]byte("existing file"),
			0644,
		)
		if err != nil {
			t.Fatalf("failed to create existing file: %v", err)
		}

		cfg := &config.Config{
			Project: config.ProjectConfig{
				Name: "test-api",
			},
		}

		err = Generate(cfg)
		if err == nil {
			t.Fatal("expected an error for non-empty project directory")
		}
	})
}
