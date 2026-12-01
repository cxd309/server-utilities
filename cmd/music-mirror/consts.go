package main

// mp3Bitrate is the bitrate FLAC is encoded at for the mirror, constant (CBR).
// 320 kbps is MP3's highest, chosen in December 2026 over ALAC so the whole library fits
// a 160 GB iPod, at about a third of ALAC's size. 256 kbps could be told apart from 320,
// but 320 couldn't be told apart from lossless.
// To change it, edit and rebuild: the mirror only rebuilds tracks whose FLAC is newer,
// so delete the mirror first to re-encode everything
const mp3Bitrate = "320k"
