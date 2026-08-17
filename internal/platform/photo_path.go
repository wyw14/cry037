package platform

import (
	"errors"
	"path/filepath"
	"strings"
)

func PhotoPath(root, name string) (string, error) {
	if strings.Contains(name, "..") || filepath.IsAbs(name) {
		return "", errors.New("photo path escapes controlled root")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".jpg" && ext != ".png" {
		return "", errors.New("unsupported photo type")
	}
	return filepath.Join(root, filepath.Base(name)), nil
}
