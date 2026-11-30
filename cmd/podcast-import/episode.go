package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cxd309/server-utilities/internal/ffmpeg"
	"github.com/cxd309/server-utilities/internal/podcast"
)

// unsafeInName replaces the characters Windows can't have in a file name.
// The share serves the podcasts to iTunes on Windows, which would see a mangled name instead
var unsafeInName = strings.NewReplacer("/", "-", "\\", "-", ":", "", "*", "", "?", "", `"`, "", "<", "", ">", "", "|", "")

// fileName is the file for episode n of a show, e.g. "01 Fit the First.m4a".
// The episode's title tag keeps the characters its file name can't
func fileName(n int, title string) (name string) {
	name = fmt.Sprintf("%02d %s.m4a", n, strings.TrimSpace(unsafeInName.Replace(title)))
	return name
}

// source is what podcast-import needs to know about a source file
type source struct {
	path  string
	codec string // the audio codec, e.g. "aac" or "flac"
	cover string // the cover's path: path itself when it's embedded, a cover.jpg beside it, or ""
	list  bool   // path is an ffmpeg concat list of several source files, not a source file
}

// copyArgs makes episode n of total from src at out, tagged as a podcast.
// AAC is copied as it is, and anything else, such as FLAC from a CD, becomes 16-bit ALAC.
// An episode cut from part of the source seeks to its start, which copied AAC can only do
// to a whole packet (23 ms at 44.1 kHz), so cuts are best placed in a silence
func copyArgs(src source, out string, ep episode, n, total int) (args []string) {
	if ep.start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(ep.start, 'f', 3, 64))
	}
	if src.list {
		args = append(args, "-f", "concat", "-safe", "0") // the list holds absolute paths
	}
	args = append(args, "-i", src.path)
	switch src.cover {
	case "":
		args = append(args, "-map", "0:a:0")
	case src.path:
		args = append(args, "-map", "0:a:0", "-map", "0:v:0")
	default:
		args = append(args, "-i", src.cover, "-map", "0:a:0", "-map", "1:v:0")
	}
	args = append(args, "-map_metadata", "-1", "-map_chapters", "-1")
	if src.codec == "aac" {
		args = append(args, "-c:a", "copy")
	} else {
		args = append(args, "-c:a", "alac", "-sample_fmt", "s16p") // 16-bit, the most the iPod's ALAC decoder takes
	}
	if src.cover != "" {
		args = append(args, "-c:v", "copy", "-disposition:v", "attached_pic")
	}
	if ep.end > 0 {
		args = append(args, "-t", strconv.FormatFloat(ep.end-ep.start, 'f', 3, 64)) // to the millisecond
	}
	return append(args,
		"-metadata", "title="+ep.title,
		"-metadata", "album="+ep.show,
		"-metadata", "artist="+ep.artist,
		"-metadata", "album_artist="+ep.artist,
		"-metadata", "date="+ep.releaseDate,
		"-metadata", fmt.Sprintf("track=%d/%d", n, total),
		"-metadata", "genre=Podcast",
		"-metadata", "description="+ep.description,
		"-metadata", "media_type=21", // iTunes "Podcast"
		"-f", "ipod", out,
	)
}

// makeEpisode writes one episode from srcs, joined in order when there are several,
// via a .part file renamed into place when complete
func makeEpisode(ctx context.Context, srcs []source, out string, ep episode, n, total int) (err error) {
	src := srcs[0]
	if len(srcs) > 1 {
		var dir string
		if dir, err = os.MkdirTemp("", "podcast-import-"); err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(dir) }()
		list := filepath.Join(dir, "list.txt")
		if err = os.WriteFile(list, []byte(concatList(srcs)), 0o600); err != nil {
			return err
		}
		// The cover still comes from the first source, as its own input if it was embedded
		src = source{path: list, codec: srcs[0].codec, cover: srcs[0].cover, list: true}
	}
	part := out + ".part"
	defer func() {
		if err != nil {
			_ = os.Remove(part)
		}
	}()
	if err = ffmpeg.Run(ctx, copyArgs(src, part, ep, n, total)...); err != nil {
		return err
	}
	// Without this flag iTunes silently refuses the file, even though its media kind is Podcast
	if err = podcast.Flag(ctx, part); err != nil {
		return err
	}
	return os.Rename(part, out)
}

// probeSource finds a source file's codec and cover
func probeSource(ctx context.Context, path string) (src source, err error) {
	var info ffmpeg.Info
	if info, err = ffmpeg.Probe(ctx, path); err != nil {
		return source{}, err
	}
	src.path = path
	for _, s := range info.Streams {
		switch {
		case s.CodecType == "audio" && src.codec == "":
			src.codec = s.CodecName
		case s.CodecType == "video" && src.cover == "": // ffprobe lists an embedded picture as video
			src.cover = path
		}
	}
	if src.codec == "" {
		return source{}, fmt.Errorf("%s: %w", path, errNoAudio)
	}
	if src.cover == "" {
		beside := filepath.Join(filepath.Dir(path), "cover.jpg")
		if _, statErr := os.Stat(beside); statErr == nil {
			src.cover = beside
		}
	}
	return src, nil
}

// concatList is an ffmpeg concat list of srcs' paths, in order
func concatList(srcs []source) (list string) {
	var b strings.Builder
	for _, s := range srcs {
		fmt.Fprintf(&b, "file '%s'\n", strings.ReplaceAll(s.path, "'", `'\''`))
	}
	list = b.String()
	return list
}
