package documents

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

// TestLoad checks that right documnets load, in WalkDir order, with correct IDs, path, texts and notes.md being skipped.
func TestLoad(t *testing.T) {
	root := t.TempDir()

	writeFile(t, root, "a.txt", "This is an a file.")
	writeFile(t, root, "b.txt", "This is a b file.")
	writeFile(t, root, "notes.md", "This file is ignored.")
	writeFile(t, root, filepath.Join("sub", "hello.txt"), "This is a hello file.")
	writeFile(t, root, "UPPER.TXT", "This is an UPPER file.")

	docs, err := Load(root)
	require.NoError(t, err)

	want := []Document{
		{ID: 0, Path: "UPPER.TXT", Text: "This is an UPPER file."},
		{ID: 1, Path: "a.txt", Text: "This is an a file."},
		{ID: 2, Path: "b.txt", Text: "This is a b file."},
		{ID: 3, Path: filepath.Join("sub", "hello.txt"), Text: "This is a hello file."},
	}

	assert.Equal(t, want, docs)
}

// TestLoadEmptyFolder checks that empty folder and returns no documents and no error.
func TestLoadEmptyFolder(t *testing.T) {
	root := t.TempDir()
	docs, err := Load(root)

	require.NoError(t, err)
	assert.Empty(t, docs)
}

// TestLoadMissingRoot non-existent folder returns a nil slice and an error and uses ErrorIs(fs.ErrNotExist), which proves errors are wrapped with %w.
func TestLoadMissingRoot(t *testing.T) {
	docs, err := Load(filepath.Join(t.TempDir(), "does-not-exist"))
	require.Error(t, err)
	assert.Nil(t, docs)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// TestLoadExtensions checks which filenames load: a.txt, B.TXT, a.TxT, .txt load but a.txt.bak, hello.md, a, txt do not.
func TestLoadExtensions(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		loaded   bool
	}{
		{"lowercase txt", "a.txt", true},
		{"uppercase txt", "B.TXT", true},
		{"mixed-case txt", "a.TxT", true},
		{"hidden file named .txt", ".txt", true},
		{"markdown file", "hello.md", false},
		{"txt file followed by another extension", "a.txt.bak", false},
		{"txt without the dot", "txt", false},
		{"no extension", "a", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, tt.filename, "content")

			docs, err := Load(root)
			require.NoError(t, err)

			if tt.loaded {
				require.Len(t, docs, 1)
				assert.Equal(t, tt.filename, docs[0].Path)
			} else {
				assert.Empty(t, docs)
			}
		})
	}
}

// TestLoadEmptyFile checks that an empty .txt file still produces a document with Text "".
func TestLoadEmptyFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.txt", "")

	docs, err := Load(root)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, "", docs[0].Text)
}

// TestLoadSkipsDirectoriesNamedLikeFiles checks that folder named fake.txt is not loaded as a document, but the real.txt inside it is which proves the IsDir check runs before the extension check.
func TestLoadSkipsDirectoriesNamedLikeFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, filepath.Join("fake.txt", "real.txt"), "content")

	docs, err := Load(root)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, filepath.Join("fake.txt", "real.txt"), docs[0].Path)
}

// TestLoadPreservesText checks that unicode and multi-line text come back byte for byte which proves Load never trims or changes content.
func TestLoadPreservesText(t *testing.T) {
	text := "this is eng\n这是普通话\nयह हिंदी है।\n"

	root := t.TempDir()
	writeFile(t, root, "a.txt", text)

	docs, err := Load(root)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, text, docs[0].Text)
}

// TestLoadNestedPaths checks that a deeply nested file (a/b/c/d.txt) keeps its full relative path.
func TestLoadNestedPaths(t *testing.T) {
	path := filepath.Join("a", "b", "c", "d.txt")

	root := t.TempDir()
	writeFile(t, root, path, "hello")

	docs, err := Load(root)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, path, docs[0].Path)
}

// TestLoadDifferentFoldersSameFilename checks that hello/hello.txt and hi/hello.txt both load, with different IDs, paths, and text which proves filenames alone are never used as keys.
func TestLoadDifferentFoldersSameFilename(t *testing.T) {
	root := t.TempDir()

	writeFile(t, root, filepath.Join("hello", "hello.txt"), "This is a hello.txt file inside hello folder")
	writeFile(t, root, filepath.Join("hi", "hello.txt"), "This is a hello.txt file inside hi folder")

	docs, err := Load(root)
	require.NoError(t, err)
	require.Len(t, docs, 2)

	want := []Document{
		{0, filepath.Join("hello", "hello.txt"), "This is a hello.txt file inside hello folder"},
		{1, filepath.Join("hi", "hello.txt"), "This is a hello.txt file inside hi folder"},
	}

	assert.Equal(t, want, docs)
}

// TestLoadIDsSequential checks that five files get IDs 0, 1, 2, 3, 4 in order.
func TestLoadIDsSequential(t *testing.T) {
	root := t.TempDir()

	for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt"} {
		writeFile(t, root, name, name)
	}
	docs, err := Load(root)
	require.NoError(t, err)
	require.Len(t, docs, 5)

	for i, doc := range docs {
		assert.Equal(t, i, doc.ID)
	}
}

// TestLoadDeterministic checks that two calls on the same folder return identical results that proves IDs are stable across runs.
func TestLoadDeterministic(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "b.txt", "bravo")
	writeFile(t, root, "a.txt", "alpha")
	writeFile(t, root, filepath.Join("sub", "c.txt"), "charlie")

	first, err := Load(root)
	require.NoError(t, err)
	require.Len(t, first, 3)

	second, err := Load(root)
	require.NoError(t, err)
	require.Len(t, second, 3)

	assert.Equal(t, first, second)
}

// TestLoadRootIsFile documents what Load does when root is a file: WalkDir visits that one file, and Rel(root, root) is ".".
func TestLoadRootIsFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "single.txt", "single file only")

	docs, err := Load(filepath.Join(dir, "single.txt"))
	require.NoError(t, err)
	require.Len(t, docs, 1)

	want := []Document{
		{0, ".", "single file only"},
	}

	assert.Equal(t, want, docs)
}
