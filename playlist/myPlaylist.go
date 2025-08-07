package playlist

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dhowden/tag"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type Song struct {
	ID       int
	Title    string
	Artist   string
	FilePath string
}

type PlayList struct {
	Songs []Song
}

func NewPlaylist() *PlayList {
	return &PlayList{}
}

func LoadSongs(p *PlayList, dir string) error {
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if filepath.Ext(path) == ".mp3" {
			file, err := os.Open(path)
			if err != nil {
				return nil
			}

			defer file.Close()

			tags, err := tag.ReadFrom(file)
			if err != nil {
				return nil
			}

			title := tags.Title()
			if title == "" {
				title = filepath.Base(path)
			}

			p.AddSong(title, "Unknown Artist", path)
		}

		return nil
	})

	return err
}

func (p *PlayList) AddSong(title, artist, filePath string) {
	newId := len(p.Songs) + 1
	song := Song{
		ID:       newId,
		Title:    title,
		Artist:   artist,
		FilePath: filePath,
	}
	p.Songs = append(p.Songs, song)
}

func (p *PlayList) GetSongs(title *string) []Song {
	if title == nil {
		return p.Songs
	}

	var foundSongs []Song
	for _, song := range p.Songs {
		if strings.Contains(song.Title, *title) {
			foundSongs = append(foundSongs, song)
		}
	}

	return foundSongs
}

func (p *PlayList) Play(fileName string) {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal("Failed to open file")
	}

	streamer, format, err := mp3.Decode(file)
	if err != nil {
		log.Fatal(err)
	}

	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	done := make(chan bool)
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	})))

	<-done
}
