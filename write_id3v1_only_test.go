package audiometa_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/simonhull/audiometa"
)

// id3v1OnlyMP3 writes an MP3 with no ID3v2 tag and a full ID3v1.1 trailer
// (title, artist, album, year 2001, comment, track 5, genre 17) into a temp
// dir and returns its path.
func id3v1OnlyMP3(t *testing.T) string {
	t.Helper()
	return id3v1OnlyMP3Genre(t, 17)
}

// id3v1OnlyMP3Genre is id3v1OnlyMP3 with the genre byte genre.
func id3v1OnlyMP3Genre(t *testing.T, genre byte) string {
	t.Helper()
	src := readTestdata(t, "testdata/sample.mp3")
	skip := 10 + (int(src[6])<<21 | int(src[7])<<14 | int(src[8])<<7 | int(src[9]))
	if src[5]&0x10 != 0 {
		skip += 10
	}
	trailer := make([]byte, id3v1Len)
	copy(trailer, "TAG")
	copy(trailer[3:], "V1 Title")
	copy(trailer[33:], "V1 Artist")
	copy(trailer[63:], "V1 Album")
	copy(trailer[93:], "2001")
	copy(trailer[97:], "V1 comment")
	trailer[126], trailer[127] = 5, genre
	p := filepath.Join(t.TempDir(), "v1only.mp3")
	if err := os.WriteFile(p, append(bytes.Clone(src[skip:]), trailer...), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWriteID3v1_OnlyTrailerModes(t *testing.T) { //nolint:cyclop,gocyclo // one scenario table with a check per mode
	t.Parallel()
	noEdit := func(*audiometa.File) error { return nil }
	checkValues := func(t *testing.T, p, title string) {
		t.Helper()
		f := openFile(t, p)
		if f.Tags.Title != title || f.Tags.Artist != "V1 Artist" || f.Tags.Album != "V1 Album" ||
			f.Tags.Year != 2001 || f.Tags.TrackNumber != 5 || f.Tags.Comment != "V1 comment" ||
			!slices.Equal(f.Tags.Genres, []string{"Rock"}) {
			t.Errorf("tags = %q, %q, %q, %d, %d, %q, %q", f.Tags.Title, f.Tags.Artist, f.Tags.Album, f.Tags.Year, f.Tags.TrackNumber, f.Tags.Comment, f.Tags.Genres)
		}
	}

	for name, mode := range map[string]audiometa.ID3v1Mode{
		"keep": audiometa.ID3v1Keep, "update": audiometa.ID3v1Update, "remove": audiometa.ID3v1Remove,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := id3v1OnlyMP3(t)
			if err := audiometa.Write(p, setTitle("New"), audiometa.WithID3v1(mode)); err != nil {
				t.Fatal(err)
			}
			checkValues(t, p, "New")
			tr := trailerOf(readFileBytes(t, p))
			switch mode {
			case audiometa.ID3v1Update:
				if tr == nil || trailerText(tr, 3, 33) != "New" || tr[127] != 17 {
					t.Errorf("trailer = %q", tr)
				}
			case audiometa.ID3v1Remove:
				if tr != nil {
					t.Error("trailer still present")
				}
			case audiometa.ID3v1Keep:
				if tr == nil || trailerText(tr, 3, 33) != "V1 Title" {
					t.Errorf("trailer = %q", tr)
				}
			}
		})
	}

	t.Run("remove with no tag edits", func(t *testing.T) {
		p := id3v1OnlyMP3(t)
		if err := audiometa.Write(p, noEdit, audiometa.WithID3v1(audiometa.ID3v1Remove)); err != nil {
			t.Fatal(err)
		}
		if trailerOf(readFileBytes(t, p)) != nil {
			t.Error("trailer still present")
		}
		checkValues(t, p, "V1 Title")
	})
}

func TestWriteID3v1_OnlyTrailerGenre(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		genres []string
		want   byte // the trailer's genre byte after ID3v1Update
		tcon   string
	}{
		{"kept genre is carried into TCON", nil, 17, "Rock"},
		{"a genre of the list", []string{"hard rock"}, 79, "hard rock"},
		{"a Winamp extension", []string{"Shoegaze"}, 178, "Shoegaze"},
		{"a genre off the list is no genre", []string{"Indie Folk"}, 255, "Indie Folk"},
		{"no genre", []string{}, 255, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := id3v1OnlyMP3(t)
			edit := func(f *audiometa.File) error {
				f.Tags.Title = "New"
				if tt.genres != nil {
					f.Tags.Genres = tt.genres
				}
				return nil
			}
			if err := audiometa.Write(p, edit, audiometa.WithID3v1(audiometa.ID3v1Update)); err != nil {
				t.Fatal(err)
			}
			data := readFileBytes(t, p)
			tr := trailerOf(data)
			if tr == nil || len(tr) != id3v1Len || string(tr[:3]) != "TAG" {
				t.Fatalf("trailer = %q", tr)
			}
			if tr[127] != tt.want {
				t.Errorf("genre byte = %d, want %d", tr[127], tt.want)
			}
			if tr[125] != 0 || tr[126] != 5 || trailerText(tr, 3, 33) != "New" || trailerText(tr, 33, 63) != "V1 Artist" {
				t.Errorf("trailer = %q", tr)
			}
			f := openFile(t, p)
			var tcon string
			if v := f.Tags.Get("TCON"); len(v) > 0 {
				tcon = v[0]
			}
			if tcon != tt.tcon {
				t.Errorf("TCON = %q, want %q", tcon, tt.tcon)
			}
		})
	}
}

// TestID3v1GenreOracle holds the name read from every genre byte to
// ffprobe's, but for 133, which audiometa names as Winamp later renamed it.
func TestID3v1GenreOracle(t *testing.T) {
	t.Parallel()
	tool := oracleTool(t, "ffprobe")
	for b := range 256 {
		t.Run(strconv.Itoa(b), func(t *testing.T) {
			t.Parallel()
			p := id3v1OnlyMP3Genre(t, byte(b))
			want := ffprobe(t, tool, p).tags()["genre"]
			if b == 133 {
				want = "Afro-Punk"
			}
			var got string
			if g := openFile(t, p).Tags.Genres; len(g) > 0 {
				got = g[0]
			}
			if got != want {
				t.Errorf("genre %d = %q, ffprobe reads %q", b, got, want)
			}
		})
	}
}
