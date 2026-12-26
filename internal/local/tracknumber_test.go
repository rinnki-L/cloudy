package local

import (
	"bytes"
	"path/filepath"
	"testing"
)

// A track number joined to the name stays part of it, while one set apart
// from the name is still dropped and an artist after it still split out
// (#660).
func TestReadFileNameTrackNumber(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		name, title, artist string
		data                []byte
	}{
		{"02-糖分超标_Sugar-Rush.flac", "02-糖分超标_Sugar-Rush", "", untaggedFLAC()},
		{"02.糖分超标_Sugar-Rush.mp3", "02.糖分超标_Sugar-Rush", "", plainMP3()},
		{"02_糖分超标_Sugar-Rush.mp3", "02_糖分超标_Sugar-Rush", "", plainMP3()},
		{"02 - 林俊杰 - 江南.mp3", "江南", "林俊杰", plainMP3()},
		{"01. 晴天.mp3", "晴天", "", plainMP3()},
		{"01_ 晴天.mp3", "晴天", "", plainMP3()},
	} {
		path := filepath.Join(dir, c.name)
		writeFile(t, path, c.data)
		s, err := Read(path)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if s.Title != c.title || s.Artist != c.artist {
			t.Errorf("%s reads title %q, artist %q; want %q, %q", c.name, s.Title, s.Artist, c.title, c.artist)
		}
	}
}

// untaggedFLAC is a FLAC with a stream info block and no tags.
func untaggedFLAC() []byte {
	info := make([]byte, 34)
	var comment bytes.Buffer
	writeLE(&comment, 0) // vendor
	writeLE(&comment, 0) // comments
	b := []byte("fLaC")
	b = append(b, flacBlock(0, false, info)...)
	b = append(b, flacBlock(4, true, comment.Bytes())...)
	return b
}
