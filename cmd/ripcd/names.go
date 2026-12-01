package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// windowsUnsafe are the characters Windows can't have in a file or folder name.
// MusicBrainz titles often have them, like the colon in "The Hobbit (Disc 1 of 5): Music",
// and Windows shows such a name over the share as a mangled 8.3 name like JVM50F~S
const windowsUnsafe = `\:*?"<>|`

// windowsName is name with every character Windows can't have taken out, and any trailing
// dots and spaces (which Windows drops) trimmed, so "Act 2: Part 1?" becomes "Act 2 Part 1".
// A name left empty becomes "_"
func windowsName(name string) (safe string) {
	safe = strings.Map(func(r rune) rune {
		if strings.ContainsRune(windowsUnsafe, r) || r < ' ' {
			return -1
		}
		return r
	}, name)
	safe = strings.Join(strings.Fields(safe), " ") // "1 of 5): Music" leaves a double space
	if safe = strings.TrimRight(safe, ". "); safe == "" {
		safe = "_"
	}
	return safe
}

// folders lists every folder under root, so the folders a rip makes can be found afterwards
func folders(root string) (all map[string]bool, err error) {
	all = map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			all[path] = true
		}
		return nil
	})
	return all, err
}

// makeWindowsSafe renames everything under each folder in roots, and the folders themselves,
// to windowsName, deepest first so a folder is renamed after what's in it.
// A name already taken is left alone. whipper's .cue and .m3u files are renamed too, but the
// track names inside them aren't updated, as only Picard reads the rips.
// It returns the old and new paths of whatever it renamed
func makeWindowsSafe(roots []string) (renamed [][2]string, err error) {
	var paths []string
	for _, root := range roots {
		if err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			paths = append(paths, path)
			return walkErr
		}); err != nil {
			return nil, err
		}
	}

	for i := len(paths) - 1; i >= 0; i-- { // WalkDir lists a folder before what's in it
		dir, name := filepath.Split(paths[i])
		safe := windowsName(name)
		if safe == name {
			continue
		}
		to := filepath.Join(dir, safe)
		if _, statErr := os.Lstat(to); statErr == nil {
			continue // don't overwrite
		}
		if err = os.Rename(paths[i], to); err != nil {
			return renamed, err
		}
		renamed = append(renamed, [2]string{paths[i], to})
	}
	return renamed, nil
}
