package mp3

import "strings"

// id3v1NoGenre is the genre byte of a trailer that names no genre.
const id3v1NoGenre = 255

// id3v1Genres names the genre byte of an ID3v1 trailer: 0-79 from the ID3v1
// list, 80-191 Winamp's extensions, which most taggers write too. The names
// are FFmpeg's, so ffprobe reads a trailer as audiometa does, except index
// 133, which Winamp later renamed Afro-Punk from a slur. Any other byte,
// 255 included, names no genre.
var id3v1Genres = [...]string{
	"Blues", "Classic Rock", "Country", "Dance", // 0-3
	"Disco", "Funk", "Grunge", "Hip-Hop", // 4-7
	"Jazz", "Metal", "New Age", "Oldies", // 8-11
	"Other", "Pop", "R&B", "Rap", // 12-15
	"Reggae", "Rock", "Techno", "Industrial", // 16-19
	"Alternative", "Ska", "Death Metal", "Pranks", // 20-23
	"Soundtrack", "Euro-Techno", "Ambient", "Trip-Hop", // 24-27
	"Vocal", "Jazz+Funk", "Fusion", "Trance", // 28-31
	"Classical", "Instrumental", "Acid", "House", // 32-35
	"Game", "Sound Clip", "Gospel", "Noise", // 36-39
	"AlternRock", "Bass", "Soul", "Punk", // 40-43
	"Space", "Meditative", "Instrumental Pop", "Instrumental Rock", // 44-47
	"Ethnic", "Gothic", "Darkwave", "Techno-Industrial", // 48-51
	"Electronic", "Pop-Folk", "Eurodance", "Dream", // 52-55
	"Southern Rock", "Comedy", "Cult", "Gangsta", // 56-59
	"Top 40", "Christian Rap", "Pop/Funk", "Jungle", // 60-63
	"Native American", "Cabaret", "New Wave", "Psychedelic", // 64-67
	"Rave", "Showtunes", "Trailer", "Lo-Fi", // 68-71
	"Tribal", "Acid Punk", "Acid Jazz", "Polka", // 72-75
	"Retro", "Musical", "Rock & Roll", "Hard Rock", // 76-79
	"Folk", "Folk-Rock", "National Folk", "Swing", // 80-83
	"Fast Fusion", "Bebop", "Latin", "Revival", // 84-87
	"Celtic", "Bluegrass", "Avantgarde", "Gothic Rock", // 88-91
	"Progressive Rock", "Psychedelic Rock", "Symphonic Rock", "Slow Rock", // 92-95
	"Big Band", "Chorus", "Easy Listening", "Acoustic", // 96-99
	"Humour", "Speech", "Chanson", "Opera", //nolint:misspell // 100-103: the name as the list spells it
	"Chamber Music", "Sonata", "Symphony", "Booty Bass", // 104-107
	"Primus", "Porn Groove", "Satire", "Slow Jam", // 108-111
	"Club", "Tango", "Samba", "Folklore", // 112-115
	"Ballad", "Power Ballad", "Rhythmic Soul", "Freestyle", // 116-119
	"Duet", "Punk Rock", "Drum Solo", "A Cappella", // 120-123
	"Euro-House", "Dance Hall", "Goa", "Drum & Bass", // 124-127
	"Club-House", "Hardcore Techno", "Terror", "Indie", // 128-131
	"BritPop", "Afro-Punk", "Polsk Punk", "Beat", // 132-135
	"Christian Gangsta Rap", "Heavy Metal", "Black Metal", "Crossover", // 136-139
	"Contemporary Christian", "Christian Rock", "Merengue", "Salsa", // 140-143
	"Thrash Metal", "Anime", "Jpop", "Synthpop", // 144-147
	"Abstract", "Art Rock", "Baroque", "Bhangra", // 148-151
	"Big Beat", "Breakbeat", "Chillout", "Downtempo", // 152-155
	"Dub", "EBM", "Eclectic", "Electro", // 156-159
	"Electroclash", "Emo", "Experimental", "Garage", // 160-163
	"Global", "IDM", "Illbient", "Industro-Goth", // 164-167
	"Jam Band", "Krautrock", "Leftfield", "Lounge", // 168-171
	"Math Rock", "New Romantic", "Nu-Breakz", "Post-Punk", // 172-175
	"Post-Rock", "Psytrance", "Shoegaze", "Space Rock", // 176-179
	"Trop Rock", "World Music", "Neoclassical", "Audiobook", // 180-183
	"Audio Theatre", "Neue Deutsche Welle", "Podcast", "Indie Rock", //nolint:misspell // 184-187: the name as the list spells it
	"G-Funk", "Dubstep", "Garage Rock", "Psybient", // 188-191
}

// id3v1GenreName returns the genre the byte b names, or "" when it names none.
func id3v1GenreName(b byte) string {
	if int(b) < len(id3v1Genres) {
		return id3v1Genres[b]
	}
	return ""
}

// id3v1GenreByte returns the byte whose name is genre, ignoring case, and
// false when no entry of the list is genre.
func id3v1GenreByte(genre string) (byte, bool) {
	for i, name := range &id3v1Genres {
		if strings.EqualFold(name, genre) {
			return byte(i), true
		}
	}
	return 0, false
}
