package rorgenerator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FileExists must not panic when os.Stat returns an error that is not
// IsNotExist. On those paths os.Stat yields a nil FileInfo, so dereferencing
// it to call IsDir crashes. Traversing a regular file as a directory yields
// ENOTDIR, a deterministic non-not-exist error for any user, root included.
func TestFileExistsDoesNotPanicOnStatError(t *testing.T) {
	dir := t.TempDir()
	regular := filepath.Join(dir, "regular")
	require.NoError(t, os.WriteFile(regular, []byte("x"), 0o600))

	assert.False(t, NewGenerator().FileExists(filepath.Join(regular, "inside")),
		"a stat error returns false instead of panicking on the nil FileInfo")
}

func TestFileExistsReportsExistingFileAndDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))

	g := NewGenerator()
	assert.True(t, g.FileExists(file), "an existing file exists")
	assert.False(t, g.FileExists(dir), "FileExists is false for a directory, it means a plain file")
	assert.False(t, g.FileExists(filepath.Join(dir, "missing")), "a missing path does not exist")
}
