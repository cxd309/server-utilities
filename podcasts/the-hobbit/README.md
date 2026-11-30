# The Hobbit (BBC Radio 4, 1968)

**Source:** the 2002 5-CD release of the BBC's 1968 serial, dramatised by Michael Kilgarriff
(MusicBrainz release `465e11b1-edf9-48ea-be7c-97ae381d2e80`), ripped and tagged with Picard:
`J.R.R. Tolkien/The Hobbit (Michael Kilgarriff)`. FLAC, one file per scene, 46 across CDs 1 to 4,
`cover.jpg` in the folder. CD 5 is David Cain's music for the series, which went to the music library.

**Result:** one show, "The Hobbit", with the eight original episodes, made with `podcast-import`
from `episodes.csv`. Each episode is its CD tracks joined, FLAC to ALAC.

## Decisions

- **Episodes** follow the booklet: eight half-hour episodes, two per CD (CD 1 tracks 1 to 7 and
  8 to 13, and so on). The manifest has a row per track, and the rows of one episode share its
  title, so `podcast-import` joins them.
- **Titles and dates** are the booklet's episode titles and Sunday first broadcasts, 29 September to
  17 November 1968. Only the dates are known, so every time is noon UTC.
- **Episode 7** is "The Gathering of Clouds", as printed in the booklet, though MusicBrainz gives
  CD 4's title as "The Gathering of the Clouds", Tolkien's chapter title.
- **Left out:** CD 5, the music.

## How it was run

```sh
go run ./cmd/podcast-import --dry-run podcasts/the-hobbit/episodes.csv
go run ./cmd/podcast-import podcasts/the-hobbit/episodes.csv
```
