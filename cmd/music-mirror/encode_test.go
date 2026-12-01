package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cxd309/server-utilities/internal/ffmpeg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requireFFmpeg skips the test on machines without ffmpeg.
func requireFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
}

// makeFLAC writes a one-second CD-quality (44.1 kHz 16-bit) test tone to path,
// with optional Vorbis comments given as "KEY=value".
func makeFLAC(t *testing.T, path string, comments ...string) {
	t.Helper()
	args := []string{"-nostdin", "-v", "error", "-y",
		"-f", "lavfi", "-i", "sine=duration=1:sample_rate=44100"}
	for _, c := range comments {
		args = append(args, "-metadata", c)
	}
	out, err := exec.Command("ffmpeg", append(args, path)...).CombinedOutput()
	require.NoError(t, err, string(out))
}

func TestEncode(t *testing.T) {
	requireFFmpeg(t)
	require.NoError(t, checkFFmpeg())

	dir := t.TempDir()
	src := filepath.Join(dir, "tone.flac")
	out := filepath.Join(dir, "tone.mp3.part")
	makeFLAC(t, src, "TITLE=Song")
	require.NoError(t, encode(context.Background(), src, out))

	info, err := ffmpeg.Probe(context.Background(), out)
	require.NoError(t, err)
	require.Len(t, info.Streams, 1)
	assert.Equal(t, "mp3", info.Streams[0].CodecName)
	assert.Equal(t, "44100", info.Streams[0].SampleRate)
	assert.Empty(t, info.Format.Tags["title"], "untagged, writeID3 does the tags")
}

func TestEncodeFailure(t *testing.T) {
	requireFFmpeg(t)
	dir := t.TempDir()

	err := encode(context.Background(), filepath.Join(dir, "missing.flac"), filepath.Join(dir, "x.part"))

	var fe *ffmpeg.Error
	require.ErrorAs(t, err, &fe)
	assert.Contains(t, fe.Stderr, "missing.flac")
}

func TestFFmpegArgsBitrate(t *testing.T) {
	args := strings.Join(ffmpegArgs("in.flac", "out.mp3.part"), " ")
	assert.Contains(t, args, "-c:a libmp3lame -b:a "+mp3Bitrate)
	assert.True(t, strings.HasSuffix(args, "-f mp3 out.mp3.part"))
}

// makeTone writes a short untagged FLAC into dir and returns its path.
func makeTone(t *testing.T, dir string) (path string) {
	t.Helper()
	path = filepath.Join(dir, "tone.flac")
	makeFLAC(t, path)
	return path
}

// makePlainMP3 writes a one-second untagged MP3 to path, standing in for an MP3 in the library
func makePlainMP3(t *testing.T, path string) {
	t.Helper()
	out, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-y",
		"-f", "lavfi", "-i", "sine=duration=1",
		"-c:a", "libmp3lame", "-b:a", "128k",
		"-id3v2_version", "0", "-write_id3v1", "0",
		path).CombinedOutput()
	require.NoError(t, err, string(out))
}

func TestProcessEncodeTagsAndCover(t *testing.T) {
	requireFFmpeg(t)
	dir := t.TempDir()
	jpg := filepath.Join(dir, "cover.jpg")
	src := filepath.Join(dir, "tone.flac")
	dst := filepath.Join(dir, "mirror", "tone.mp3")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "color=c=red:s=500x500", "-frames:v", "1", jpg},
		{"-f", "lavfi", "-i", "sine=duration=1", "-i", jpg,
			"-map", "0", "-map", "1", "-c:a", "flac", "-c:v", "copy", "-disposition:v", "attached_pic",
			"-metadata", "TITLE=Song", "-metadata", "ARTIST=Calvin Harris",
			"-metadata", "ALBUMARTIST=Various Artists", "-metadata", "COMPILATION=1",
			"-metadata", "TRACKNUMBER=3", "-metadata", "TRACKTOTAL=12", src},
	} {
		cmd := exec.Command("ffmpeg", append([]string{"-nostdin", "-v", "error", "-y"}, args...)...)
		b, err := cmd.CombinedOutput()
		require.NoError(t, err, string(b))
	}

	require.NoError(t, process(context.Background(), job{src: src, dst: dst, kind: kindEncode}))

	got, err := readMP3(dst)
	require.NoError(t, err)
	assert.Equal(t, "Song", got.Title)
	assert.Equal(t, "Calvin Harris", got.Artist)
	assert.Equal(t, "Various Artists", got.AlbumArtist)
	assert.Equal(t, "3/12", got.Track)
	assert.True(t, got.Compilation, "as TCMP, where iTunes looks")
	require.NotNil(t, got.Cover)
	want, err := os.ReadFile(jpg)
	require.NoError(t, err)
	assert.Equal(t, want, got.Cover.data, "the FLAC's cover, byte for byte")
}

func TestProcessPrefersCoverJPG(t *testing.T) {
	requireFFmpeg(t)
	dir := t.TempDir()
	embedded := filepath.Join(t.TempDir(), "embedded.jpg")
	src := filepath.Join(dir, "tone.flac")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "color=c=red:s=64x64", "-frames:v", "1", embedded},
		{"-f", "lavfi", "-i", "color=c=blue:s=64x64", "-frames:v", "1", filepath.Join(dir, coverFile)},
		{"-f", "lavfi", "-i", "sine=duration=1", "-i", embedded,
			"-map", "0", "-map", "1", "-c:a", "flac", "-c:v", "copy", "-disposition:v", "attached_pic", src},
	} {
		out, err := exec.Command("ffmpeg", append([]string{"-nostdin", "-v", "error", "-y"}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}

	dst := filepath.Join(t.TempDir(), "tone.mp3")
	require.NoError(t, process(context.Background(), job{src: src, dst: dst, kind: kindEncode}))
	got, err := readMP3(dst)
	require.NoError(t, err)
	want, err := os.ReadFile(filepath.Join(dir, coverFile))
	require.NoError(t, err)
	require.NotNil(t, got.Cover)
	assert.Equal(t, want, got.Cover.data, "the folder's cover.jpg, not the embedded picture")
}
