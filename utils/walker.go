package utils

import (
	"io/fs"
	"path/filepath"
	"strings"
)

// WalkFiles calls fn for every regular file under root, skipping any dir in the provided list
func WalkFiles(root string, fn func(path string, d fs.DirEntry) error, skipDirs ...string) error {
	skipDirsMap := map[string]bool{}
	for _, d := range skipDirs {
		skipDirsMap[d] = true
	}

	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (skipDirsMap[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		return fn(path, d)
	})
}
