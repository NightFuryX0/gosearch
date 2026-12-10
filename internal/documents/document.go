// Package documents loads the text files GoSearch indexes.
package documents

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Document is one text file loaded from disk.
type Document struct {
	ID   int
	Path string
	Text string
}

// Load returns one Document per .txt file under root, in filepath.WalkDir order. It returns a nil slice and an error if the walk or any read fails.
func Load(root string) ([]Document, error) {
	var paths []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if strings.EqualFold(filepath.Ext(path), ".txt") {
			paths = append(paths, path)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory %s: %w", root, err)
	}

	docs := make([]Document, 0, len(paths))

	for i, path := range paths {
		data, err := os.ReadFile(path)

		if err != nil {
			return nil, fmt.Errorf("read document: %w", err)
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return nil, fmt.Errorf("failed to derive relative path of %s: %w", path, err)
		}

		docs = append(docs, Document{
			ID:   i,
			Path: relPath,
			Text: string(data),
		})
	}
	return docs, nil
}
