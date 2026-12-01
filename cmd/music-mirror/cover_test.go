package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFolderCover(t *testing.T) {
	dir := t.TempDir()
	c, err := folderCover(dir)
	require.NoError(t, err)
	assert.Nil(t, c, "no cover.jpg")

	require.NoError(t, os.WriteFile(filepath.Join(dir, coverFile), []byte{0xFF, 0xD8}, 0o644))
	c, err = folderCover(dir)
	require.NoError(t, err)
	assert.Equal(t, &cover{mime: "image/jpeg", data: []byte{0xFF, 0xD8}}, c)
}
