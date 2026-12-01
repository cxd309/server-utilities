package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWindowsName(t *testing.T) {
	tests := []struct{ name, want string }{
		{"01. J.R.R. Tolkien - Mr Bilbo Baggins.flac", "01. J.R.R. Tolkien - Mr Bilbo Baggins.flac"},
		{"The Hobbit (Disc 1 of 5): An Unexpected Party _ Out of the Frying-Pan", "The Hobbit (Disc 1 of 5) An Unexpected Party _ Out of the Frying-Pan"},
		{"Don't Adventures Ever Have an End?.flac", "Don't Adventures Ever Have an End.flac"},
		{`AC/DC "Live" <1992> *|\`, "AC/DC Live 1992"},
		{"And Another Thing...", "And Another Thing"},
		{"Trailing space ", "Trailing space"},
		{"???", "_"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, windowsName(tt.name), tt.name)
	}
}

func TestMakeWindowsSafe(t *testing.T) {
	ingest := t.TempDir()
	album := filepath.Join(ingest, "broadcast", "Artist - Album: Disc 1?")
	require.NoError(t, os.MkdirAll(album, 0o755))
	write := func(name, text string) {
		require.NoError(t, os.WriteFile(filepath.Join(album, name), []byte(text), 0o644))
	}
	write("01. Artist - Who?.flac", "")
	write("02. Artist - Fine.flac", "")
	write("Artist - Album: Disc 1?.cue", "")
	write("Artist - Album: Disc 1?.m3u", "")

	renamed, err := makeWindowsSafe([]string{album})
	require.NoError(t, err)
	assert.Len(t, renamed, 4, "the folder, one track and both lists")

	safe := filepath.Join(ingest, "broadcast", "Artist - Album Disc 1")
	entries, err := os.ReadDir(safe)
	require.NoError(t, err)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.ElementsMatch(t, []string{"01. Artist - Who.flac", "02. Artist - Fine.flac", "Artist - Album Disc 1.cue", "Artist - Album Disc 1.m3u"}, names)

}

func TestMakeWindowsSafeKeepsTakenNames(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a?.flac"), []byte("new"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.flac"), []byte("old"), 0o644))

	renamed, err := makeWindowsSafe([]string{dir})
	require.NoError(t, err)
	assert.Empty(t, renamed)
	data, err := os.ReadFile(filepath.Join(dir, "a.flac"))
	require.NoError(t, err)
	assert.Equal(t, "old", string(data), "not overwritten")
}

func TestFolders(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "a", "b"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "a", "f.flac"), nil, 0o644))
	all, err := folders(root)
	require.NoError(t, err)
	assert.Equal(t, map[string]bool{root: true, filepath.Join(root, "a"): true, filepath.Join(root, "a", "b"): true}, all)
}
