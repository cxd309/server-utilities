package main

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVorbisCommentsGet(t *testing.T) {
	v := vorbisComments{
		"GENRE":        {"Rock", "Pop"},
		"ALBUM ARTIST": {"Fallback"},
		"EMPTY":        {"  "},
	}
	assert.Equal(t, "Rock; Pop", v.get("GENRE"))
	assert.Equal(t, "Fallback", v.get("ALBUMARTIST", "ALBUM ARTIST"))
	assert.Equal(t, "", v.get("EMPTY"))
	assert.Equal(t, "", v.get("MISSING"))
}

func TestVorbisCommentsNumberPair(t *testing.T) {
	tests := []struct {
		v    vorbisComments
		want string
	}{
		{vorbisComments{"TRACKNUMBER": {"3"}, "TRACKTOTAL": {"12"}}, "3/12"},
		{vorbisComments{"TRACKNUMBER": {"3"}, "TOTALTRACKS": {"12"}}, "3/12"},
		{vorbisComments{"TRACKNUMBER": {"3/12"}}, "3/12"},
		{vorbisComments{"TRACKNUMBER": {"3"}}, "3"},
		{vorbisComments{}, ""},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, tt.v.numberPair("TRACKNUMBER", "TRACKTOTAL", "TOTALTRACKS"), "%v", tt.v)
	}
}

func TestFromVorbis(t *testing.T) {
	got := fromVorbis(vorbisComments{
		"TITLE":        {"Have You Ever Been (to Electric Ladyland)"},
		"DATE":         {"2012-09-10"},
		"ORIGINALDATE": {"1968-10-16"},
		"TRACKNUMBER":  {"2"},
		"TOTALTRACKS":  {"16"},
		"COMPILATION":  {"1"},
	})
	assert.Equal(t, trackTags{
		Title:       "Have You Ever Been (to Electric Ladyland)",
		Year:        "1968",
		Track:       "2/16",
		Compilation: true,
	}, got)
}

func TestFromVorbisPrimaryArtist(t *testing.T) {
	v := vorbisComments{
		"TITLE":   {"This Is What You Came For"},
		"ARTIST":  {"Calvin Harris feat. Rihanna"},
		"ARTISTS": {"Calvin Harris", "Rihanna"},
	}
	tags := fromVorbis(v)
	assert.Equal(t, "Calvin Harris", tags.Artist)
	assert.Equal(t, "This Is What You Came For (feat. Rihanna)", tags.Title)
}

func TestReadFLAC(t *testing.T) {
	requireFFmpeg(t)
	src := filepath.Join(t.TempDir(), "song.flac")
	makeFLAC(t, src,
		"title=Café Song", // lower case: field names are case-insensitive
		"ARTIST=The Band",
		"ALBUMARTIST=Various Artists",
		"TRACKNUMBER=3", "TRACKTOTAL=12",
		"DISCNUMBER=1", "DISCTOTAL=2",
	)

	got, err := readFLAC(src)
	require.NoError(t, err)
	assert.Equal(t, trackTags{
		Title:       "Café Song",
		Artist:      "The Band",
		AlbumArtist: "Various Artists",
		Track:       "3/12",
		Disc:        "1/2",
	}, got)
}

func TestReadFLACNotAFLAC(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "empty.flac")

	_, err := readFLAC(filepath.Join(dir, "empty.flac"))
	assert.Error(t, err)
}

func TestParsePicture(t *testing.T) {
	// A PICTURE block: type 3, "image/png", description "d", 16 bytes of sizes, 2 bytes of image
	block := []byte{0, 0, 0, 3, 0, 0, 0, 9}
	block = append(block, "image/png"...)
	block = append(block, 0, 0, 0, 1, 'd')
	block = append(block, make([]byte, 16)...)
	block = append(block, 0, 0, 0, 2, 0xAB, 0xCD)

	c, pictureType, err := parsePicture(block)
	require.NoError(t, err)
	assert.Equal(t, uint32(3), pictureType)
	assert.Equal(t, &cover{mime: "image/png", data: []byte{0xAB, 0xCD}}, c)

	_, _, err = parsePicture(block[:len(block)-1])
	assert.ErrorIs(t, err, errBadPicture, "says 2 bytes of image but has 1")
}

func TestReadFLACNotCD(t *testing.T) {
	requireFFmpeg(t)
	tests := []struct {
		name       string
		args       []string
		rate, bits int
		message    string
	}{
		{"96 kHz", []string{"-af", "aresample=96000"}, 96000, 16, "96 kHz 16-bit"},
		{"24-bit", []string{"-sample_fmt", "s32"}, 44100, 24, "44.1 kHz 24-bit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hires.flac")
			args := append([]string{"-nostdin", "-v", "error", "-y", "-f", "lavfi", "-i", "sine=duration=1:sample_rate=44100"}, tt.args...)
			out, err := exec.Command("ffmpeg", append(args, path)...).CombinedOutput()
			require.NoError(t, err, string(out))

			_, err = readFLAC(path)
			var nc *notCDError
			require.ErrorAs(t, err, &nc)
			assert.Equal(t, tt.rate, nc.SampleRate)
			assert.Equal(t, tt.bits, nc.BitDepth)
			assert.Contains(t, err.Error(), tt.message)
		})
	}
}
