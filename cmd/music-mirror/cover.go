package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// coverFile is the album cover beside the tracks. When it's there, it's used rather than
// the picture embedded in each track, so changing an album's cover means swapping one file
const coverFile = "cover.jpg"

// folderCover returns the cover.jpg in dir, or nil when there isn't one
func folderCover(dir string) (c *cover, err error) {
	var data []byte
	if data, err = os.ReadFile(filepath.Join(dir, coverFile)); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &cover{mime: "image/jpeg", data: data}, nil
}
