package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/go-flac/flacvorbis"
	flac "github.com/go-flac/go-flac"
)

// readFLAC reads a FLAC file's tags and cover.
// It returns a *notCDError for anything but CD quality, which the library shouldn't hold
func readFLAC(path string) (tags trackTags, err error) {
	var v vorbisComments
	var c *cover
	if v, c, err = readFLACMeta(path); err != nil {
		return trackTags{}, err
	}
	tags = fromVorbis(v)
	tags.Cover = c
	return tags, nil
}

// vorbisComments holds a FLAC file's comments, keyed by upper-case field
// name. A field can appear more than once, e.g. two GENRE entries.
type vorbisComments map[string][]string

// readFLACMeta reads a FLAC file's comments and its front cover (or failing that,
// its first picture; nil for none) from the header blocks only, not the audio.
func readFLACMeta(path string) (v vorbisComments, c *cover, err error) {
	var f *os.File
	if f, err = os.Open(path); err != nil {
		return nil, nil, err
	}
	defer f.Close()

	var meta *flac.File
	if meta, err = flac.ParseMetadata(f); err != nil {
		return nil, nil, err
	}
	var info *flac.StreamInfoBlock
	if info, err = meta.GetStreamInfo(); err != nil {
		return nil, nil, err
	}
	if info.SampleRate != 44100 || info.BitDepth != 16 {
		return nil, nil, &notCDError{SampleRate: info.SampleRate, BitDepth: info.BitDepth}
	}

	v = vorbisComments{}
	front := false // whether c is the front cover
	for _, block := range meta.Meta {
		if block.Type == flac.Picture && !front {
			var pic *cover
			var pictureType uint32
			if pic, pictureType, err = parsePicture(block.Data); err != nil {
				return nil, nil, err
			}
			if c == nil || pictureType == frontCoverType {
				c, front = pic, pictureType == frontCoverType
			}
			continue
		}
		if block.Type != flac.VorbisComment {
			continue
		}
		var cmt *flacvorbis.MetaDataBlockVorbisComment
		if cmt, err = flacvorbis.ParseFromMetaDataBlock(*block); err != nil {
			return nil, nil, err
		}
		for _, c := range cmt.Comments {
			key, val, ok := strings.Cut(c, "=")
			if !ok {
				continue // malformed entry; skip rather than fail the track
			}
			key = strings.ToUpper(key)
			v[key] = append(v[key], val)
		}
	}
	return v, c, nil
}

// frontCoverType is the picture type FLAC (like ID3) uses for a front cover
const frontCoverType = 3

// errBadPicture is returned for a FLAC picture block too short for what it says it holds
var errBadPicture = errors.New("FLAC picture block is malformed")

// parsePicture reads a FLAC PICTURE block: its type, MIME type and image, skipping the rest.
// Every number in it is a big-endian 32-bit unsigned integer
func parsePicture(data []byte) (c *cover, pictureType uint32, err error) {
	next := func(n int) (field []byte) {
		if err != nil || len(data) < n {
			err = errBadPicture
			return nil
		}
		field, data = data[:n], data[n:]
		return field
	}
	number := func() (n uint32) {
		if field := next(4); field != nil {
			n = binary.BigEndian.Uint32(field)
		}
		return n
	}
	pictureType = number()
	mime := string(next(int(number())))
	next(int(number())) // description
	next(16)            // width, height, colour depth and palette size
	image := next(int(number()))
	if err != nil {
		return nil, 0, err
	}
	return &cover{mime: mime, data: image}, pictureType, nil
}

// get returns the values of the first listed field that is set, joined
// with "; ". Later fields are fallbacks.
func (v vorbisComments) get(fields ...string) (value string) {
	for _, field := range fields {
		if value = joinValues(v[field]); value != "" {
			return value
		}
	}
	return ""
}

// numberPair builds "n/total", e.g. TRACKNUMBER=3 and TRACKTOTAL=12
// give "3/12". The total is optional.
func (v vorbisComments) numberPair(numField string, totalFields ...string) (pair string) {
	n := v.get(numField)
	if n == "" || strings.Contains(n, "/") {
		return n
	}
	if total := v.get(totalFields...); total != "" {
		return n + "/" + total
	}
	return n
}

func fromVorbis(v vorbisComments) (tags trackTags) {
	// Browse by the primary artist only,
	// anyone else credited moves into the title, e.g. "Song (feat. Rihanna)".
	artist, guests := splitCredit(v.get("ARTIST"), v["ARTISTS"])

	return trackTags{
		Title:       titleWithGuests(v.get("TITLE"), guests),
		Artist:      artist,
		Album:       v.get("ALBUM"),
		AlbumArtist: v.get("ALBUMARTIST", "ALBUM ARTIST"),
		Genre:       v.get("GENRE"),
		Composer:    v.get("COMPOSER"),
		Year:        yearOf(v.get("ORIGINALDATE"), v.get("DATE"), v.get("YEAR")),
		Track:       v.numberPair("TRACKNUMBER", "TRACKTOTAL", "TOTALTRACKS"),
		Disc:        v.numberPair("DISCNUMBER", "DISCTOTAL", "TOTALDISCS"),
		Compilation: v.get("COMPILATION") == "1",
	}
}

// notCDError is returned for a FLAC that isn't CD quality (44.1 kHz, 16-bit).
// The library holds CD rips and downloaded MP3s, so a hi-res FLAC is most likely
// a download that should be swapped for its CD, and it's skipped rather than resampled
type notCDError struct {
	SampleRate, BitDepth int
}

func (e *notCDError) Error() string {
	return fmt.Sprintf("%g kHz %d-bit, not CD quality (44.1 kHz 16-bit), so skipped: the library is for CD rips and MP3s",
		float64(e.SampleRate)/1000, e.BitDepth)
}
