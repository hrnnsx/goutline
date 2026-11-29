package generator

import (
	"path/filepath"
	"strings"

	"github.com/hrnnsx/goutline/internal/config"
)

func Generate(cfg *config.Config) error {
	// Prepare project directory
	projectPath, err := PrepDir(cfg.Project.Name)
	if err != nil {
		return err
	}

	// Get all base templates
	templates, err := ListTemplates("templates/base")
	if err != nil {
		return err
	}
	for _, tmplPath := range templates {
		println("Template:", tmplPath)
	}

	// Process each template
	for _, tmplPath := range templates {
		// Render template
		result, err := RenderTemplate(tmplPath, cfg)
		if err != nil {
			return err
		}

		// Get relative path to destination path
		relativePath, err := filepath.Rel("templates/base", tmplPath)
		if err != nil {
			return err
		}
		fileName := strings.TrimSuffix(relativePath, ".tmpl")
		destinationPath := filepath.Join(projectPath, fileName)

		// Write generated file
		err = WriteFile(destinationPath, result)
		if err != nil {
			return err
		}
	}

	return nil
}
