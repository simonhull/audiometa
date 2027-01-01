package mp3

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	binutil "github.com/simonhull/audiometa/internal/binary"
	"github.com/simonhull/audiometa/internal/types"
)

func TestEncodeID3v1(t *testing.T) {
	t.Parallel()
	yearNULs := func(t *testing.T, b [id3v1Size]byte) {
		t.Helper()
		if !bytes.Equal(b[93:97], make([]byte, 4)) {
			t.Errorf("year bytes = %q, want NULs", b[93:97])
		}
	}
	tests := []struct {
		name string
		tags types.Tags
		want id3v1Tag
		raw  func(t *testing.T, b [id3v1Size]byte) // extra byte-level checks
	}{
		{
			name: "ASCII round trip",
			tags: types.Tags{Title: "Title", Artist: "Artist", Album: "Album", Year: 2021, Comment: "note", TrackNumber: 7},
			want: id3v1Tag{Title: "Title", Artist: "Artist", Album: "Album", Year: 2021, Comment: "note", Track: 7},
		},
		{
			name: "long title is cut to 30 bytes",
			tags: types.Tags{Title: strings.Repeat("t", 40)},
			want: id3v1Tag{Title: strings.Repeat("t", 30)},
		},
		{
			name: "Latin-1 characters become one byte",
			tags: types.Tags{Artist: "Björk"},
			want: id3v1Tag{Artist: "Björk"},
			raw: func(t *testing.T, b [id3v1Size]byte) {
				t.Helper()
				if b[33+2] != 0xF6 {
					t.Errorf("byte of ö = %#x, want 0xF6", b[33+2])
				}
			},
		},
		{
			name: "characters outside Latin-1 become question marks",
			tags: types.Tags{Title: "東京"},
			want: id3v1Tag{Title: "??"},
		},
		{
			name: "a NUL ends the field",
			tags: types.Tags{Title: "ab\x00cd"},
			want: id3v1Tag{Title: "ab"},
		},
		{
			name: "a cut never splits a character",
			tags: types.Tags{Album: strings.Repeat("é", 31)},
			want: id3v1Tag{Album: strings.Repeat("é", 30)},
		},
		{
			name: "year zero is four NULs",
			tags: types.Tags{Title: "x"},
			want: id3v1Tag{Title: "x"},
			raw:  yearNULs,
		},
		{
			name: "years outside 1900 to 2100 are four NULs",
			tags: types.Tags{Year: 12345},
			raw:  yearNULs,
		},
		{
			name: "a track number cuts the comment to 28 bytes",
			tags: types.Tags{Comment: strings.Repeat("c", 40), TrackNumber: 7},
			want: id3v1Tag{Comment: strings.Repeat("c", 28), Track: 7},
			raw: func(t *testing.T, b [id3v1Size]byte) {
				t.Helper()
				if b[125] != 0 || b[126] != 7 {
					t.Errorf("track bytes = %d, %d, want 0, 7", b[125], b[126])
				}
			},
		},
		{
			name: "track zero keeps a 30-byte comment",
			tags: types.Tags{Comment: strings.Repeat("c", 40)},
			want: id3v1Tag{Comment: strings.Repeat("c", 30)},
		},
		{
			name: "track above 255 keeps a 30-byte comment",
			tags: types.Tags{Comment: strings.Repeat("c", 40), TrackNumber: 256},
			want: id3v1Tag{Comment: strings.Repeat("c", 30)},
		},
		{
			name: "empty tags",
			tags: types.Tags{},
			want: id3v1Tag{},
			raw:  wantGenreByte(id3v1NoGenre),
		},
		{
			name: "a genre of the list names its byte",
			tags: types.Tags{Genres: []string{"Rock"}},
			want: id3v1Tag{Genre: "Rock"},
			raw:  wantGenreByte(17),
		},
		{
			name: "a genre matches ignoring case",
			tags: types.Tags{Genres: []string{"hard ROCK"}},
			want: id3v1Tag{Genre: "Hard Rock"},
			raw:  wantGenreByte(79),
		},
		{
			name: "a Winamp extension names its byte",
			tags: types.Tags{Genres: []string{"Psybient"}},
			want: id3v1Tag{Genre: "Psybient"},
			raw:  wantGenreByte(191),
		},
		{
			name: "only the first genre counts",
			tags: types.Tags{Genres: []string{"Indie Folk", "Rock"}},
			want: id3v1Tag{},
			raw:  wantGenreByte(id3v1NoGenre),
		},
		{
			name: "a genre near a name is no genre",
			tags: types.Tags{Genres: []string{"Rock "}},
			want: id3v1Tag{},
			raw:  wantGenreByte(id3v1NoGenre),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := encodeID3v1(&tt.tags)
			if string(got[:3]) != "TAG" {
				t.Fatalf("trailer starts with %q, want TAG", got[:3])
			}
			sr := binutil.NewSafeReader(bytes.NewReader(got[:]), id3v1Size, "")
			dec, ok := readID3v1(sr, id3v1Size)
			if !ok {
				t.Fatal("readID3v1 does not recognize the trailer")
			}
			if dec != tt.want {
				t.Errorf("decoded %+v, want %+v", dec, tt.want)
			}
			if tt.raw != nil {
				tt.raw(t, got)
			}
		})
	}
}

// wantGenreByte returns a check that the trailer's genre byte is want.
func wantGenreByte(want byte) func(t *testing.T, b [id3v1Size]byte) {
	return func(t *testing.T, b [id3v1Size]byte) {
		t.Helper()
		if b[127] != want {
			t.Errorf("genre byte = %d, want %d", b[127], want)
		}
	}
}

func TestReadID3v1Genre(t *testing.T) {
	t.Parallel()
	tests := []struct {
		b    byte
		want string
	}{
		{0, "Blues"},
		{17, "Rock"},
		{79, "Hard Rock"},
		{80, "Folk"},
		{133, "Afro-Punk"},
		{191, "Psybient"},
		{192, ""},
		{254, ""},
		{id3v1NoGenre, ""},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(int(tt.b)), func(t *testing.T) {
			t.Parallel()
			tr := id3v1Trailer("T", "A", "", "", "", 0)
			tr[127] = tt.b
			f := parseBytes(t, append(audioBytes(4096), tr...))
			var want []string
			if tt.want != "" {
				want = []string{tt.want}
			}
			if !slices.Equal(f.Tags.Genres, want) {
				t.Errorf("Genres = %q, want %q", f.Tags.Genres, want)
			}
		})
	}
}

func TestID3v1GenresRoundTrip(t *testing.T) {
	t.Parallel()
	for i, name := range id3v1Genres {
		if b, ok := id3v1GenreByte(name); !ok || int(b) != i {
			t.Errorf("id3v1GenreByte(%q) = %d, %v; want %d", name, b, ok, i)
		}
		if got := id3v1GenreName(byte(i)); got != name {
			t.Errorf("id3v1GenreName(%d) = %q, want %q", i, got, name)
		}
	}
	if n := len(id3v1Genres); n != 192 {
		t.Errorf("the list has %d genres, want 192", n)
	}
}

func TestID3v1GenreFallsBehindID3v2(t *testing.T) {
	t.Parallel()
	tr := id3v1Trailer("", "", "", "", "", 0)
	tr[127] = 17
	src := append(append(id3Tag(4, id3Frame(4, "TCON", latin1Text("Jazz"))), audioBytes(4096)...), tr...)
	if got := parseBytes(t, src).Tags.Genres; !slices.Equal(got, []string{"Jazz"}) {
		t.Errorf("Genres = %q, want [Jazz]", got)
	}
}
