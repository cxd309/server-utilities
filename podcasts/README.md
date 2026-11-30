# Podcasts

Radio series that read better as podcasts than as audiobooks: one show, one episode per broadcast,
in `/mnt/prudence/podcasts/<show>/`, which iTunes reads directly.

Each show has a folder here with a README covering what the source looked like, what came out,
and the decisions made. In a manifest, consecutive rows with the same show and title are
joined into one episode, for an episode spread over several CD tracks. Most also have the `episodes.csv` manifest that `podcast-import` made
them from (see `cmd/podcast-import`), run on the server from the repo root:

```sh
go run ./cmd/podcast-import --dry-run podcasts/hitchhikers/episodes.csv
go run ./cmd/podcast-import podcasts/hitchhikers/episodes.csv
```

| Show                  | Source                                                      | How                           |
| --------------------- | ----------------------------------------------------------- | ----------------------------- |
| `cabin-pressure/`     | 14-CD box set -> 28 episodes (ALAC), A–Z order              | one-off script, since removed |
| `bleak-expectations/` | Audible download (30 chapters) -> 30 episodes, re-titled    | one-off script, since removed |
| `hitchhikers/`        | Six radio phases (one file per Fit, mostly) -> 34 episodes  | `podcast-import`              |
| `lord-of-the-rings/`  | BBC 1981 dramatisation, 3 CD sets -> 3 shows, one per scene | `podcast-import`              |
| `the-hobbit/`         | BBC 1968 serial, 4 CDs -> 8 episodes, tracks joined         | `podcast-import`              |

The first two were one-off Go programs, written before `podcast-import` existed. Their sources
have gone from the library, so the programs were deleted. They're in git history before the
move from `one-off/` to `podcasts/`.
