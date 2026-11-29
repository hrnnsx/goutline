package generator

import (
	"os"
	"path/filepath"
)

func WriteFile(path string, data []byte) error {

	dirPath := filepath.Dir(path)

	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		return err
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return err
	}

	return nil
}
