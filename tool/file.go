package tool

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	dirPermission        = 0o755
	copyBufferPermission = 0o644
)

func ResolveProjectRoot() (string, error) {
	if value := os.Getenv("PROJECT_ROOT"); value != "" {
		return filepath.Abs(value)
	}

	if cwd, err := os.Getwd(); err == nil {
		if _, statErr := os.Stat(filepath.Join(cwd, "go.mod")); statErr == nil {
			return cwd, nil
		}
	}

	executablePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve project root: %w", err)
	}

	return filepath.Dir(executablePath), nil
}

func EnsureDirs(paths ...string) error {
	for _, path := range paths {
		if err := os.MkdirAll(path, dirPermission); err != nil {
			return fmt.Errorf("mkdir %s: %w", path, err)
		}
	}
	return nil
}

func EnsureFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE, copyBufferPermission)
	if err != nil {
		return err
	}
	return file.Close()
}
