# Changelog

All notable changes to this project are documented here.

## v0.16.2 — 2027-01-01

### Changed

- MP3: the ID3v1 genre byte is read. When the reader falls back to the ID3v1 trailer, a byte from 0 to 191 fills `Genres` with its name from the ID3v1 list (0-79) and Winamp's extensions (80-191), spelled as ffprobe spells them except 133, `Afro-Punk`; 192 to 255 name no genre. A trailer that gives only a genre now counts as used in `File.TagSources`. A file whose tags come from ID3v1 gets the genre copied into its new or rewritten ID3v2 tag (`TCON`) with the other ID3v1 values.
- MP3: `WithID3v1(ID3v1Update)` writes the genre byte from the edited tags instead of keeping the old one: the byte of the first genre when it is a list entry, ignoring case, and 255 (no genre) otherwise, so the trailer never names a genre the tags no longer hold.

## v0.16.1 — 2026-12-17

### Changed

- The `audiometa` command's release binaries are built with Go 1.27.5 (was 1.27.4). The library's API and behavior are unchanged, and it still needs Go 1.27.

## v0.16.0 — 2026-11-16

### Added

- `File.SetTrackReplayGain`, `File.SetAlbumReplayGain` and `File.RemoveReplayGain` write ReplayGain values the caller has measured, in each format's own scheme: `REPLAYGAIN_*` tags (Vorbis comments, ID3v2 TXXX frames, M4A freeform items), keeping a stored tag's spelling, or, on Opus, `R128_TRACK_GAIN`/`R128_ALBUM_GAIN`, removing the `REPLAYGAIN_*` tags RFC 7845 advises against. An invalid value fails with the new `ErrInvalidReplayGain`.

## v0.15.0 — 2026-11-12

### Added

- Ogg Vorbis and Opus can be written: `Write`, `WriteContext`, `File.WriteTo` and `File.WriteToContext` replace the comment header (tags and `METADATA_BLOCK_PICTURE` artwork) and leave every audio page's payload, granule position and flags as they were, so `AudioDigest` does not change. The new header pages are numbered and checksummed; when their number changes the later pages are renumbered and checksummed too. The vendor string and any data after the comments are kept, and no padding is added, except that Opus padding after the comments absorbs a change in the comments' length. Chained and multiplexed files (more than one logical stream) return `ErrUnsupportedWrite`, as `CHAPTERxxx` edits do. `WithInPlace` patches only the header pages when the edit keeps the comment packet's length. `CanWrite` and `File.Writable` report both formats as writable.
- `File.TagSources`, with the `TagSource` and `TagKind` types, reports which tag containers a file stores (ID3v2 with its version, ID3v1, APEv2, Lyrics3, Vorbis comment, MP4 `ilst`, RIFF INFO, AIFF text) and which of them supplied `Tags`. APEv2 and Lyrics3 blocks, an ID3v2 tag in front of a FLAC stream and a footer-terminated ID3v2 tag after the audio are listed with `Used` false. `Open` costs one more allocation for it on FLAC, M4B and Opus files.
- `CanWrite(Format)` reports whether audiometa can write a format's tags.
- `File.Writable` and `File.WritableContext` report, without writing, whether the file itself would be refused (no writer, DRM, fragmented MP4, damaged layout).
- MP3: `WithID3v1` chooses what `Write` does with an ID3v1 trailer: `ID3v1Keep` (the default) copies it, `ID3v1Update` rewrites it from the edited tags, and `ID3v1Remove` drops it. A trailer is never added. `File.WriteTo` always keeps it.
- MP3, WAV, AIFF and M4A/M4B: `MusicBrainzAlbumID`, `MusicBrainzArtistID`, `ISRC`, `Barcode` and `CatalogNumber` are read from and written to the tags MusicBrainz Picard uses (TXXX `MusicBrainz Album Id` and `MusicBrainz Artist Id`, `TSRC`, TXXX `BARCODE` and `CATALOGNUMBER`; the matching `----:com.apple.iTunes:` items). `MusicBrainzTrackID` is the UFID `http://musicbrainz.org` on MP3, WAV and AIFF and `MusicBrainz Track Id` on M4A/M4B, which also fills `Label` from `LABEL`. MP3, WAV and AIFF fill `Copyright` from `TCOP` (WAV also from `ICOP`, AIFF from `(c) `, which a `Copyright` edit now keeps in step) and `OriginalDate` from `TDOR` or `TORY`; on ID3v2.3, writing `OriginalDate` stores only its year in `TORY`. A MusicBrainz ID written through its typed field to a file without one is named as Picard names it (`MusicBrainz Album Id`).

### Changed

- MP3, WAV, AIFF, M4A and M4B: these typed fields are no longer empty when the file has the tags above, and writing them no longer returns `ErrUnsupportedWrite`. A raw `Set` is unchanged, and a UFID identifier over 64 bytes is refused, not truncated. Writing a typed MusicBrainz ID replaces all values of its key, so a second artist ID of the raw key `MUSICBRAINZ ARTIST ID` is dropped.
- Editing a release field and its own raw key (`ISRC` and `TSRC`, say) in one save returns `ErrConflictingEdits`, as it does for every other bound field.
- MP3, WAV and AIFF: `Publisher` is also read from `TPUB` when there is no TXXX `PUBLISHER`.
- ID3v2.2 `TRC`, `TCR`, `TOR` and `TPB` frames are read under the raw keys `TSRC`, `TCOP`, `TORY` and `TPUB`, as other v2.2 frames are read under their ID3v2.3 IDs.

- MP3: write verification no longer covers the ID3v1 trailer; the audio and any APEv2 or Lyrics3 tags are still checked.
- Every format now fills its typed fields by one rule: the first non-empty value of the highest-precedence raw key that holds a usable value, in the order `FieldBindings` lists the keys; slice fields take all values of that one key. An empty value falls through to the next value and then to the next key. Most files read as before; the cases that move are below.
- FLAC, Ogg Vorbis and Opus: when `TRACKNUMBER` or `DISCNUMBER` appears more than once, the first value is read, not the first one that is not zero. A field whose highest-precedence key holds only an empty value (an empty `SERIES` beside `MVNM`, an empty `ASIN` beside `AUDIBLE_ASIN`) takes the next key's value instead of reading empty.
- MP3, WAV and AIFF: when a tag repeats the `TXXX` frame for narrator, publisher or ISBN, the first frame's value is read, not the last. A `TRCK` or `TPOS` frame that repeats is read from the first frame, not the first one that holds a number. A `TXXX` `SERIES` with an empty value takes the next key's value instead of reading empty.
- FLAC, Ogg Vorbis and Opus decode Vorbis comments with one decoder. A comment header that runs past its block or packet adds one `StageMetadata` warning whose `Err` wraps the same error in all three formats (Ogg and Opus warnings had no `Err` and per-format texts), and Ogg and Opus comment lists are now checked for cancellation.
- Fewer and smaller reads, with unchanged results. `Open` reads the start of the file once instead of two or three times (the fixtures in `testdata/bench` went from 3, 2, 3 and 6 reads to 1, 1, 1 and 4 for M4B, FLAC, Opus and MP3), and `DetectFormat` reads at most 1 KiB (24 B and 1 allocation per call instead of 16 KiB and 7). Ogg `AudioDigest` reads each byte once through one sequential stream: a 4 MB Opus file took 480 reads and 8 MB requested, and now takes 251 reads and 4 MB, with 50 KiB of allocations instead of 4.4 MiB. Ogg `ExtractArtwork` reads only the header packets instead of parsing the whole file, and no longer reads the file's tail. Opus files with a large embedded picture allocate about half as much on `Open`, because each header packet is assembled with one allocation. The MP3 Xing/VBRI header is taken from the frame window already in memory, and the buffer behind every `WriteTo`, `Write` and digest copy is reused across calls.
- `AudioInfo.Container` is now set for M4A/M4B (`"MP4"`) and MP3 (`"MP3"`), as it already was for FLAC, Ogg, WAV and AIFF.
- `Write` with `WithInPlace` falls back to the atomic rewrite when the file's permissions do not allow opening it for writing, as it already did when the edit does not fit. It used to fail with a permission error, although the same `Write` without the option replaces the file.
- `Write` with `WithInPlace` no longer reads the whole file twice. When the edit is applied in place, it checks that the patch stays outside the audio and other preserved bytes and that their position is unchanged, instead of hashing them before and after, so retagging a large audiobook in place reads only its metadata. The atomic rewrite still compares every preserved byte.
- FLAC: a metadata block chain that ends before a block flagged as last now always adds a `StageMetadata` warning, so `Open` fails on it under `WithStrictParsing`. That used to happen only when the file ended inside a block header; a chain that stopped exactly at the end of the file, or whose last block ran past it, was accepted without a warning. A header cut short by the end of the file still wraps an `*OutOfBoundsError`.
- `DetectFormat` reports an ID3v2 tag followed by `fLaC` as `FormatFLAC`.
- `Tags.Merge` no longer replaces anything the receiver already holds: a raw key of the other `Tags` is copied, with its spelling (`Tags.Name`), only when the receiver has no entry for it and does not already hold the typed fields that key fills, and on tags returned by `Open` those fields are decoded from the copied key, as `Tags.Set` does. Merging into a `File`'s tags no longer makes the next `WriteTo` or `Write` fail with `ErrConflictingEdits`. Raw keys are no longer copied between tags of two different formats, where they named unrelated tags; the typed fields still merge.
- MP3: `Duration` leaves out the encoder delay and padding that a LAME tag records, as ffmpeg does, so a 10-second file reports 10 s instead of 10.03 s. Files without a LAME tag are unchanged.
- M4A: a corrupt movie header, track header, sample description, chapter table, ilst item or artwork container now adds a warning of its stage (`StageTechnical`, `StageChapters`, `StageMetadata`) instead of being skipped silently, so `Open` fails on such files under `WithStrictParsing`. Absent atoms are still not reported. Values read before the damage are kept, including chapters from a table that is cut short, and a damaged movie header no longer hides the codec, sample rate and channels.
- M4A: `ExtractArtwork` returns an error when the atoms leading to the cover art are corrupt, instead of reporting no artwork.
- M4A: a top-level atom whose size field is 0 is read as running to the end of the file, as the MP4 format allows and the writer already did, so a `moov` stored that way is found.

### Fixed

- M4A/M4B: a QuickTime chapter track with no readable sample-size table no longer lets its time table make Open allocate up to tens of megabytes; the chapters it can describe are bounded by the file's size.
- M4A: an integer item (`tmpo`, `©mvi`, `cpil`, ...) set to a number that is not in plain decimal, such as `"07"`, `"+7"` or `"-0"`, now fails with `ErrUnsupportedWrite` instead of being stored as the number and reading back as `"7"` or `"0"`. A `SeriesPart` like `"04"` goes to the `SERIES PART` text item, which keeps it as written, instead of `©mvi`.
- FLAC, Ogg Vorbis and Opus: a picture written by `AddArtwork`/`ReplaceArtwork` now carries its color depth along with its width and height (or none of them when the image header cannot be read), as the FLAC picture format requires; the depth used to be left at 0. PNG, JPEG and GIF depths are read. A GIF's size is now read too, so MP3 and M4A report it.
- M4A/M4B: a QuickTime chapter track whose time table claims far more samples than the file holds no longer makes Open allocate tens of megabytes; the chapters are bounded by the samples the file actually contains.
- MP3: a file ending in an APEv2 or Lyrics3 tag whose bytes happen to contain "TAG" 128 bytes before the end is no longer read as having an ID3v1 tag. Its title, artist and other fallback fields used to be filled from those bytes.
- FLAC: a file with no audio whose last metadata block ends at the end of the file can be written again after an edit shrank that block to nothing. A zero-length read at the end of a file used to be refused, which also made a header-only Ogg page at the very end of a file unreadable by the digest's page reader.
- MP3 and M4A: clearing a typed field in the same write that also sets one of its lower-precedence raw keys (for example clearing `Language` while setting the raw key `LANG` on a file that has `LANGUAGE`) now removes that key too, as FLAC already did; the field used to come back from that key on the next read.
- Ogg: on 32-bit platforms, a `METADATA_BLOCK_PICTURE` with a length field close to 4 GiB made `ExtractArtwork` fail with a `*CorruptedFileError`; such a picture is now skipped like any other malformed one.
- Ogg Vorbis and Opus: on 32-bit platforms, a comment header whose vendor or comment length is close to 4 GiB made `Open` fail with a `*CorruptedFileError` (a recovered panic). It is now reported as a truncated comment header, as on 64-bit platforms.
- M4A: Apple Lossless and FLAC-in-MP4 files report `Lossless`, their `BitDepth`, channels and true sample rate, read from the codec's configuration box. A 96 kHz ALAC file used to report 48000 Hz, 0 bits and lossy. Sample rates above 65535 Hz on other codecs come from the track's media header, since the sample entry cannot hold them.
- M4A: FLAC-in-MP4 (`fLaC`) gets the codec description "FLAC".
- MP3, WAV and AIFF: setting `Tags.Year` outside 1900–2100 returns `ErrUnsupportedWrite`. The ID3 reader ignores such years, so the write used to succeed and the year read back as 0.
- M4A: an integer item (`tmpo`, `cpil`, `pgap`, `stik`, `rtng` and the like) whose data atom is labeled implicit or text but holds a binary number is read as that number and, when edited, stays an integer of the same width and label. Such items used to read as raw bytes and be rewritten as UTF-8 text, which Apple apps misread. `©mvi` was already read this way.
- `OpenContext` with `WithArtworkPreload` now passes its context to the artwork read: when the context is done during the preload, `OpenContext` returns an error wrapping `ctx.Err()`, as its documentation says. The preload used to ignore the context and read the artwork regardless.
- MP3, WAV, AIFF: setting or deleting a text frame's raw key such as `TIT2` also replaces the `TXXX` frames whose description is that frame ID in another case (`tit2`), which are read under the same key. It used to leave their values behind, so `Tags.Get` returned them after the edit.
- MP3, WAV, AIFF: a raw key that contains a NUL or is not valid UTF-8 is refused with `ErrUnsupportedWrite`, as FLAC and M4A already did. It used to be written as a `TXXX` description that read back as a different key with extra values, and could slip past the refusal of `OVERDRIVE MEDIAMARKERS`.
- MP3, WAV, AIFF: setting `Year` on an ID3v2.3 tag that stores the year in `TDRC`, or on an ID3v2.4 tag that stores it in `TYER`, writes the tag version's own frame (`TYER` or `TDRC`) and removes the other one. It used to fail with `ErrUnsupportedWrite`, and a v2.4 tag holding both kept a stale `TYER`.
- M4A: `AudioInfo.Bitrate` comes from the audio track, the `esds` average bitrate or else the track's sample sizes, instead of the file size, so cover art no longer inflates it (a 128 kbps AAC file with a 140 KB cover read 352 kbps). It is 0 when neither is available.
- Opus: the bitrate estimate counts only the audio pages, so a large embedded picture no longer inflates it. Ogg Vorbis: an unset nominal bitrate (0 or -1, which read as 4294967295) is estimated the same way.
- MP3 and FLAC: APEv2, Lyrics3v2 and footer-terminated ID3v2 tags after the audio no longer count toward the bitrate or the MP3 duration, and the MP3 ID3v1 fallback reads an ID3v1 tag only when it is the file's last block, so "TAG" inside an APEv2 item is not mistaken for one.
- MP3: a CBR file with an `Info` header (what LAME and ffmpeg write) is no longer reported as `VBR`, and its `Bitrate` is the audio's, not that of the header frame (often half). A VBR file's `Bitrate` is its average, from the Xing or VBRI byte count, instead of the first frame's.
- MP3: MPEG-2.5 files (8, 11.025 and 12 kHz) are read. They used to report no audio properties, or wrong ones taken from a false frame sync inside the audio; a frame header is now accepted only when the next frame confirms it.
- MP3: ID3v2.4 tags written by older iTunes, whose frame sizes are plain integers instead of synchsafe ones, are read in full; a frame of 128 bytes or more used to cut off the rest of the tag. Writing such a tag rewrites its frame headers in the standard form.
- Ogg: the duration of a chained or multiplexed file is that of its first logical stream, which the tags, audio properties and `AudioDigest` already describe. It used to be the last stream's.
- Artwork: `ExtractArtwork` takes the MIME type and dimensions from the image data when it recognizes the format, instead of trusting the stored values (an M4A PNG cover was labeled JPEG; a FLAC picture could report 0x0). ID3 pictures stored as links (`-->`) are no longer returned as images, and MP3 picture types above 20 read as `ArtworkOther`.
- M4A: QuickTime chapter titles stored as UTF-16 are decoded, and chapter indexes stay consecutive when a sample is skipped.
- M4A: a `trkn` or `disk` item shorter than the standard layout no longer reads the following bytes as its number or total, and freeform (`----`) values are decoded by data type like other items, so binary values are no longer reported as text.
- MP3: a file without an ID3v2 tag (untagged, or tagged only with an ID3v1 trailer) no longer gets a `StageMetadata` warning "ID3v2 parsing failed: ... missing ID3 header", so `Open` with `WithStrictParsing` accepts it. A file that starts with an ID3v2 header that cannot be read still gets the warning.
- `Write` returns `ErrConflictingEdits` when an edit sets a typed field and also one of the raw keys that field is stored in, as it already did when the raw value changed the field. A raw value the field cannot hold (`Set("DATE", "00")` with `Year = 1948`) used to let the field's value replace the raw edit without an error.
- M4A/M4B: writing refuses, with `ErrUnsupportedWrite`, a file whose `stco` or `co64` chunk offsets point into `moov` or the `free`/`skip` atoms right after it, whatever the size of the edit. The check used to run only when `moov` outgrew its space; a smaller edit overwrote those bytes, and an edit to a file ending in `moov` dropped the free atoms after it, without an error. A chunk-offset table whose entry count does not fit its atom is now refused in every case too.
- FLAC: a FLAC file with an ID3v2 tag in front of the stream, which some taggers write and libFLAC, `metaflac` and ffmpeg accept, is read as FLAC instead of MP3: its Vorbis comments, pictures and audio properties are read, and a `StageMetadata` warning notes the ID3v2 tag, whose frames are ignored (so `WithStrictParsing` rejects the file). Writing edits the Vorbis comments and keeps the ID3v2 tag byte for byte, in place or not, and `AudioDigest` is the same as without the tag. Such files used to open as MP3 with wrong or missing audio properties, and writing edited the ID3v2 tag, which FLAC players ignore.
- MP3, WAV and AIFF: `ExtractArtwork` now reads ID3v2 pictures the way `Open` reads every other frame. It undoes unsynchronisation (of the whole tag in ID3v2.2 and ID3v2.3, per frame in ID3v2.4), strips an ID3v2.4 data-length indicator or group byte, skips compressed and encrypted pictures and every picture of a compressed ID3v2.2 tag, steps over empty frames instead of stopping at them, and checks a frame's size against the file before allocating it. Pictures in such tags used to come back corrupted or as garbage, or not at all, and a crafted file of a few bytes could make it allocate 100 MB.
- FLAC: Vorbis comments and pictures are read only from inside their own metadata block. A length field that ran past the end of its block used to be followed into the next blocks or the audio, so a crafted file could make `Open` take seconds and gigabytes of memory and make `ExtractArtwork` return audio bytes as images. Now the comments decoded before such a length are kept and the block adds a `StageMetadata` warning saying the length runs past the end of the block; such a picture is skipped.
- WAV and AIFF: writing a file with many chunks is no longer quadratic. A WAV of 65,000 small chunks took over 30 seconds to write and verify; it now takes well under a second.
- WAV (RF64): a ds64 chunk whose table claims more entries than the file holds, or more than 1024, is refused with a CorruptedFileError at once. It used to be read entry by entry to the end of the file, taking seconds and hundreds of megabytes on a crafted file, and then fail with an OutOfBoundsError.
- WAV (RF64): writing a file whose ds64 chunk has an odd size keeps the chunk's pad byte. The output used to lose it, shifting every later chunk, so WriteTo returned a file no reader could parse and Write failed verification.
- WAV and AIFF: a sample rate, bit rate or duration too large to report is left at 0 with a StageTechnical warning (so Open fails on it under WithStrictParsing) instead of overflowing. A crafted fmt chunk gave a negative bit rate, and on 32-bit platforms a sample rate above 2,147,483,647 Hz read as negative.
- `Open`, `OpenContext`, `OpenMany` and `Write` refuse a path that is not a regular file (a FIFO, socket, device or directory) with an `*UnsupportedFormatError` whose Reason is "not a regular file", before reading it. On a FIFO without a writer they used to block forever, whatever the context; a directory or device used to fail with "failed to read file header".
- MP3: writing a file whose tags come from its ID3v1 trailer keeps them. The new ID3v2 tag now holds every value the reader took from ID3v1 (title, artist, album, year, comment, track) unless the edit changed it. Writing used to keep only the edited fields, so an edit of the title alone left the artist and album empty.
- Ogg: when a page does not continue the header packet the previous page left open, `AudioDigest` now ends that packet there, as `Open` already did. It used to count the next page's first packet as part of the headers and leave it out of the digest, so the digest of such a damaged file changes.
- CLI: audiometa artwork --force no longer writes through a symlink at the destination. The image goes to a temporary file in the output directory that is renamed over the destination, so a link there is replaced and its target left alone. Two inputs whose pictures would get the same output name (a/song.mp3 and b/song.flac both make song.jpg) now fail for the second input instead of the second picture silently replacing the first under --force.
- `Write`, `File.WriteTo`, `File.AudioDigest` and `File.ExtractArtwork` no longer use the exported `File.Size`, `File.Format` and `File.Path` fields, which callers can change: they use the values `Open` found. An edit callback that changed `f.Size` used to make `Write` replace the file with a truncated copy and report success, and changing `f.Format` sent the file to another format's writer.
- `Write` no longer fails with "file name too long" on files whose names are longer than about 229 bytes. Its temporary file is named after at most the first 100 bytes of the original's name (`.<name>.audiometa-<digits>.tmp`), which the `Write` documentation now states so leftovers from a crash can be found.
- WAV and AIFF: writing no longer rewrites native text it does not change. An edit that touched only the ID3v2 chunk used to re-encode the whole LIST/INFO chunk or the AIFF text chunks: Latin-1 text became UTF-8, anything after a value's first NUL was dropped, and every INFO subchunk after an unreadable one was lost, with no error. Native text is now copied byte for byte unless an edit changes it; when one does, the entries it leaves alone keep their stored bytes. A write that has to change a LIST/INFO chunk holding an unreadable subchunk is refused with a CorruptedFileError.
- `Write` with `WithInPlace`: when verification fails and the original bytes are written back, the file's modification time is restored too, so the file is left as it was. It used to keep the time of the failed write.
- `Write` returns `ErrConcurrentModification` when the file was replaced by another file while it ran (for example another program's atomic save), or, on Linux and macOS, rewritten without changing its size and with its modification time put back, as another `Write` with `WithInPlace` and `WithPreserveModTime` does. Both used to go unnoticed, and the other program's change was overwritten. A program that only changes the file's permissions, owner or extended attributes during the Write now also causes the error.
- AIFF: a text chunk (`NAME`, `AUTH`, `(c) `, `ANNO`) with no content as the last chunk of the file no longer makes `Open` fail with an `OutOfBoundsError`. Writing an empty value to such a key produced exactly that file.
- A file can no longer make `Open` allocate memory out of proportion to its size. A parse records at most 65,536 tag values; past that the rest are ignored with one `StageMetadata` warning, so `WithStrictParsing` rejects such a file. M4A files with many repeated items are parsed in linear time and memory (a 1.3 MB file used to allocate 3.3 GB). The Ogg header search counts every page it scans, so a run of empty pages ends it with a warning. The M4A chapter track's chunk table is read only as far as its atom and the chapters need. MP3: an OverDrive MediaMarkers document over 1 MiB is ignored with a `StageChapters` warning before it is decoded.
- Windows: `Write` checks that the file it replaces is still the one it opened by the identity of the open handle. It used to compare a path `os.Stat`, whose identity Windows loads only when compared, so a file replaced while `Write` ran was not recognized as a different file.
- FLAC, Ogg Vorbis and Opus: a `TRACKNUMBER` or `DISCNUMBER` written as "3/12", as ffmpeg and other taggers do, now also fills `TrackTotal` or `DiscTotal`, as `TRCK` and `trkn` already do for MP3 and M4A. An explicit `TRACKTOTAL`/`TOTALTRACKS` or `DISCTOTAL`/`TOTALDISCS` still wins. FLAC writes keep the total where the file stored it: changing the track number of "3/12" writes "4/12", changing the total rewrites the "/12", and clearing an explicit total also drops a stale "/12".
- FLAC, Ogg Vorbis and Opus: chapter times are parsed exactly, with up to nine fraction digits, so `00:00:08.200` starts at 8.2 s instead of 8.199999999 s. A time with a sign, an exponent, `NaN` or `Inf` is now invalid, and its chapter is dropped like any other chapter with an invalid time.

## v0.14.0 — 2026-11-08

### Added

- `Tags.Name` reports how a TXXX description or M4A freeform name is spelled in the file: `MusicBrainz Album Id` for the raw key `MUSICBRAINZ ALBUM ID` of a file MusicBrainz Picard tagged. Raw keys stay upper-cased, so every lookup that works today still does.
- `Tags.SetNamed` sets a tag by its name and spells a new TXXX frame or freeform item that way, so `SetNamed("MusicBrainz Album Id", id)` writes the mixed-case names Picard writes, which some readers (beets' MP4 freeform lookup among them) match case-sensitively. A tag that exists keeps its spelling. `Tags.AddRawNamed` is its counterpart for parsers.
- MP3, WAV and AIFF: `UFID` frames are read and written under the raw key `UFID:<owner>`, so the MusicBrainz recording ID is `UFID:http://musicbrainz.org`, where Picard stores it. A UFID whose identifier is not text is kept but not reported. Writing takes one identifier of 1 to 64 bytes and a printable ASCII owner, replaces that owner's frame in place and leaves other owners' frames alone. ID3v2.2 `UFI` frames are read too.

### Changed

- Writing a raw key whose TXXX frames or freeform items differ only in case (`MUSICBRAINZ ALBUM ID` and `MusicBrainz Album Id`) makes them one frame or item, named as the first in the file and put where it was. It already did; it is now documented and tested.
- `Tags.Equal` compares how names are spelled, and `Tags.Clone` and `Tags.Merge` carry the spelling.
- MP3: the raw key `UFID:<owner>` writes a UFID frame. It used to write a TXXX frame of that description, which reads back under its upper-cased key.

## v0.13.0 — 2026-11-08

### Added

- WAV and AIFF files are read and written. WAV covers RIFF, RIFX and RF64 (the 64-bit sizes of its `ds64` chunk); AIFF covers AIFF and AIFF-C. Audio properties come from `fmt ` (PCM, IEEE float, `WAVE_FORMAT_EXTENSIBLE`, A-law, mu-law; a `fact` chunk for compressed formats) or `COMM`. Tags come from an ID3v2 chunk (`id3 ` or `ID3 `), with its artwork and chapters, and from the native text: WAV `LIST`/`INFO` subchunks and AIFF `NAME`, `AUTH`, `(c) ` and `ANNO` chunks, kept under their IDs as raw keys. ID3 wins where both hold a field. Chunk walking honours pad bytes; a last chunk cut short, a wrong or unset form size, chunks after the form's end and junk after it are warnings.
- Writing WAV and AIFF: edits go to the ID3v2 chunk (an ID3v2.4 chunk is appended to a file without one), raw keys that are native text go to the native text, and a typed-field edit rewrites the native text holding that field when the file has some. Every other chunk is copied byte for byte. A file whose chunks are cut short is refused with a `CorruptedFileError`.
- `File.AudioDigest` for WAV (the `data` chunk) and AIFF (the `SSND` samples).

### Changed

- `DetectFormat` reports RIFX and RF64 files as `FormatWAV`.
- `Open` no longer returns an `UnsupportedFormatError` for WAV and AIFF files.

## v0.12.2 — 2026-11-05

### Added

- MP3: `USLT` lyrics are read into `Tags.Lyrics` (the first frame with text) and the raw key `USLT` (every text), including ID3v2.2 `ULT`. `Tags.Lyrics` is writable: it rewrites that one frame and keeps its language and description, a new frame gets the language `XXX` (unknown), and other `USLT` frames stay. Clearing `Tags.Lyrics` or deleting the raw key removes every `USLT` frame. A compressed `USLT` frame is skipped with a `StageMetadata` warning, like any other compressed frame, so `Open` fails on it under `WithStrictParsing`.
- MP3: `TSOT`, `TSOA` and `TSOP` can be written to ID3v2.3 tags, as iTunes and other taggers do. Other ID3v2.4-only frames are still refused there.

### Changed

- `Tags.Get` on a multi-valued MP3 `TXXX` frame or M4A freeform item now returns every value. It used to return only the first value of a `TXXX` frame and only the last of a freeform item. A typed field filled from a freeform item now takes the first value, not the last, so `Narrator`, `Series` and the others, and `Tags.GetFirst` and ReplayGain, change on an M4A file whose item holds several values.
- MP3: writing refuses, with `ErrUnsupportedWrite`, a raw key that names an ID3v2 frame other than a writable text frame (`USLT`, `COMM`, `APIC`, `UFID`, `PRIV`, `POPM`, `WOAR` and the like). Frame IDs are upper-case, so `text` or `user` are still ordinary keys, unless the file already has a `TXXX` frame of that description. These keys used to write a `TXXX` frame of that name without complaint. Other custom keys, including four-letter ones such as `MOOD` and `ASIN`, still write as `TXXX`.

### Fixed

- MP3: an empty raw key returns `ErrUnsupportedWrite`, as it does on FLAC and M4A, instead of writing a `TXXX` frame no reader reports.

## v0.12.1 — 2026-11-05

### Fixed

- M4A: a `©mvi` integer stored with a text or implicit data type now reads as its number, not as a control character (#3).

## v0.12.0 — 2026-11-01

### Added

- `File.AudioDigest` and `File.AudioDigestContext`: a SHA-256 of a file's audio data that metadata edits never change, for MP3, FLAC, M4A/M4B, Ogg Vorbis and Opus. Trailing ID3v1, APEv2, Lyrics3v2 and footer-terminated ID3v2 tags on MP3 and FLAC are left out, so tools such as mp3gain do not change it.
- ReplayGain is read from MP3 TXXX frames, M4A freeform items and Opus R128 gain tags, not only Vorbis comments.

### Changed

- A ReplayGain value that does not parse is reported as a `StageMetadata` warning (so `Open` fails under `WithStrictParsing`) and left unset, instead of being read as 0. `AudioInfo.ReplayGain` is nil, not a zeroed struct, when no value parses.

### Fixed

- The FLAC write verifier reported any read failure on the first four bytes as "invalid FLAC magic bytes"; the read error is now returned.

## v0.11.0 — 2026-10-31

### Breaking-ish

- Tags are now reported exactly as stored in the file; no field is inferred from another. `Narrator` is no longer derived from the first `Composer` (MP3 and M4A), `Series` is no longer parsed out of `Grouping`, and `SeriesPart` is no longer guessed from `Grouping`, the title, the album or the file path. Apps that want these heuristics should derive them from `Tags.Grouping`, `Tags.Composers`, `Tags.Title`, `Tags.Album` and the path. Explicit tags (`NARRATOR`, `SERIES`, `SERIESPART`, TXXX descriptions, `MVNM`/`MVIN`, M4A freeform atoms) are unchanged.
- `SHOW`, `EPISODE_ID`, generic `PART` (Vorbis, ID3 `TXXX`) and the M4A freeform `Part` and `Volume` atoms no longer populate `Series`/`SeriesPart`, because they do not mean "series". They remain available through `Tags.Get`/`Tags.All` under their own keys.
- Minimum Go version is now 1.27.
- `cmd/atom-dump-tool` is replaced by `audiometa atoms`.
- `audiometa.Version` is now a deprecated variable (was a constant); use `GetVersion()`.

### Added

- Write API: `File.WriteTo`, `File.WriteToContext`, `Write`, `WriteContext`, `WithInPlace` and `WithPreserveModTime`; artwork editing with `File.AddArtwork`, `ReplaceArtwork`, `RemoveArtwork` and `RemoveAllArtwork`; sentinel errors `ErrUnsupportedWrite`, `ErrDRMProtected`, `ErrTagTooLarge`, `ErrConflictingEdits`, `ErrInvalidArtwork`, `ErrConcurrentModification` and `ErrVerifyFailed`. Writing is supported for MP3, FLAC and M4A/M4B; Ogg Vorbis and Opus return `ErrUnsupportedWrite`. The write API follows the same compatibility promise as the read API.
- CI `write-gate` job: corpus round-trip, `ffprobe`/`ffmpeg`/`flac -t` oracle checks of edited files, and the `FuzzWriteRoundTrip` fuzz target.
- MP3 writing through `File.WriteTo` and `Write`: edited keys, typed fields and APIC artwork are rewritten; every other ID3v2 frame (including CHAP/CTOC chapters, which are not editable) is preserved byte for byte, the ID3v2 version is kept (ID3v2.2 and untagged files get ID3v2.4), and `WithInPlace` works when the new tag fits in the old one. The ID3v1 trailer is copied verbatim and never updated, so after deleting `TIT2` a stale ID3v1 title can show through in readers that fall back to ID3v1 (audiometa does when both title and artist are gone).
- FLAC writing through `File.WriteTo` and `Write`: edited Vorbis comments and PICTURE artwork are rewritten; every other metadata block (STREAMINFO, SEEKTABLE, APPLICATION, CUESHEET, unknown types) and the vendor string are preserved byte for byte, the PADDING block absorbs growth (when it runs out, 8192 bytes of fresh padding are added), and `WithInPlace` works when the edit fits in the existing padding. `CHAPTERnnn` comments and the CUESHEET are not editable.
- M4A/M4B writing through `File.WriteTo` and `Write`: only the edited `ilst` items (one `data` atom per value; freeform `----` items under `com.apple.iTunes`) and `covr` change, and every other atom, including the `chpl` and QuickTime chapter track (not editable), is re-emitted byte for byte. The new `moov` reuses adjacent `free` space when it fits (then `WithInPlace` works); otherwise the audio moves and every `stco`/`co64` chunk offset is shifted. An `stco` offset that would pass 4 GiB, fragmented MP4 and DRM-protected tracks (FairPlay, CENC, AAX) are refused. Freeform keys must be upper-case, as the reader reports them.
- M4A: read every `data` atom of a multi-value `ilst` item (`©ART`, `©gen`, `©wrt` fill `Artists`, `Genres`, `Composers`), and record a `gnre` item as raw key `gnre` holding its ID3v1 genre index (it is not mapped into `Genres`).
- `audiometa` CLI with `inspect`, `chapters`, `artwork`, `atoms` and `version` subcommands.
- Tagged release binaries for linux, darwin and windows (amd64 and arm64).
- MP3: read ID3v2.2 tags; fall back to an ID3v1 tag when ID3v2 gives no title or artist.
- MP3: read chapters from the OverDrive MediaMarkers `TXXX` frame when there are no `CHAP` frames.
- MP3 and M4A: populate raw tags (`Tags.Get`/`Tags.All`) and `Tags.Artists`.
- `Chapter.Source` and the `ChapterSource*` constants record which structure each chapter came from (also in the CLI's JSON output).
- `StageMetadata`, `StageTechnical`, `StageChapters` and `StageArtwork` constants for `Warning.Stage`.
- Strict-parsing errors unwrap to the underlying errors of every warning, so `errors.Is`/`errors.As` work on them.
- Reads past the end of a file now surface as a typed `*OutOfBoundsError` that `errors.As` can match.
- Runnable godoc examples (`example_test.go`) covering `Open`, `OpenContext`, `OpenMany`, artwork, chapters, strict parsing, typed errors and raw tags; rewritten package and API documentation.
- Real-file corpus, public API integration tests and parser fuzz targets.

### Fixed

- Vorbis (FLAC, Ogg, Opus): a typed field with several candidate keys is now filled from the highest-precedence key present, matching the writers and `Set`/`Delete`, instead of whichever key came first in the file. Affects `TrackTotal` (`TRACKTOTAL` over `TOTALTRACKS`), `DiscTotal` (`DISCTOTAL` over `TOTALDISCS`), `Series` (`SERIES` over `MVNM`), `SeriesPart` (`SERIESPART`, `SERIES-PART`, `SERIES_PART`, `SERIES PART`, then `MVIN`), `ASIN` (`ASIN` over `AUDIBLE_ASIN`) and `Language` (`LANGUAGE` over `LANG`). A file holding both keys no longer reads a stale value after a write. MP3 and M4A already followed the precedence.
- Vorbis, M4A and MP3: single-valued fields (`Artist`, `Title`, `Album`, ...) take the first occurrence of a repeated tag instead of the last, so `Artist` is the first value and `Artists` lists all values in file order in every format.
- MP3: decode ID3 text correctly and prefer the real COMM frame; route GRP1/MVNM/MVIN frames; read CHAP titles with version-aware sizes.
- MP3: decode MPEG-2 frames with version-correct tables; probe the Xing header at the correct offset.
- M4A: parse duration and chapters when iTunes tags are absent; decode typed ilst atoms and map missing fields; read AAC profile from AudioSpecificConfig; honor compatible ftyp brands; read QuickTime chapter-track tables per spec and honor chpl version; avoid int64 overflow in mvhd duration.
- FLAC: fix CUESHEET reserved-byte skip; warn on unknown total samples and preserve all picture types; exclude metadata from bitrate; stop artwork scan at the last metadata block.
- FLAC and Ogg: fix chapters (cuesheet lead-out, CHAPTER comments, end times).
- Vorbis comment keys are matched case-insensitively.
- Opus: informational warnings no longer trip strict mode.
- MP3: undo ID3v2 unsynchronisation, honor frame flags, and skip compressed or encrypted frames with a warning.
- Ogg: validate page headers, split packets on lacing values, and read headers that span several pages.
- M4A: read technical info from the sound track and honor the sample entry version.
- `WithMaxArtworkSize` is now enforced: oversized images are dropped from `ExtractArtwork` with a warning.
- `WithStrictParsing` and `WithIgnoreWarnings` now also apply to warnings from `WithArtworkPreload`.
- Hostile size and time fields can no longer wrap integers: FLAC cue offsets, M4A chpl start times, chapter time sums, 64-bit chunk offsets and extended atom sizes are bounds-checked (gosec G115 enabled).
- Tests now also pass on 32-bit targets (`GOARCH=386`), and CI runs them.
- `ExtractArtwork` is safe for concurrent use, and a failed extraction is retried instead of cached.
- `AudioInfo.ApplyReplayGain`: correct clipping limit, and no limit when the peak is unknown.
- Library version is derived from build info instead of a stale constant.

### Changed

- `Tags.Set` on tags returned by `Open` now also updates the corresponding typed field (for example `Set("TIT2", ...)` updates `Title`). Tags built by the caller are unaffected.
- Faster parsing with far fewer syscalls: `SafeReader` buffers small reads, MP3 skips artwork payloads during `Open`, and the MP3 frame-sync scan is bounded.
- Parse loops check the context, so `OpenContext` and `OpenMany` stop promptly on large files.
- Series-parsing regexes are precompiled.
- Batch example handles partial failure correctly.
- README and godoc corrected to match current behavior (formats, chapter sources, options, errors, measured benchmarks).

### Security

- MP4 atoms that overrun their container are rejected.
- Allocations driven by length fields are capped by the file size and a 256 MiB ceiling.
- Parser panics are recovered and returned as `*CorruptedFileError`; a file records at most 100 warnings.

### Deprecated

- `audiometa.Version`; use `GetVersion()`.
- `RawTag`, `RawTagType` and the `RawTag*` constants (never produced); use `Tags.Get` and `Tags.All`.
- `RegisterParser`; parsers register themselves.
- `AudioInfo.IsModernAudiobookCodec`; inspect `Codec` and `CodecProfile` instead.
