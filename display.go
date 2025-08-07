package main

import (
	"fmt"
	"log"
	"music-player/playlist"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func display() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Hello Fyne Shyte")
	root, err := getMusicDir()

	if err != nil {
		log.Fatalf("Could not find user's music directory: %v", err)
	}

	pl := playlist.NewPlaylist()
	pm := NewPlayerManager(pl.Songs)

	playlist.LoadSongs(pl, root)
	pm.playlist = append(pm.playlist, pl.Songs...)

	mappedSong := make(map[int]string)
	var songList []fyne.CanvasObject

	for index, song := range pl.Songs {
		music := fmt.Sprintf("%v. %v", index+1, song.Title)
		newSong := widget.NewButton(music, func() {
			pm.Play(index + 1)
		})
		newSong.Importance = widget.LowImportance
		songList = append(songList, newSong)
		mappedSong[index+1] = song.Title
	}

	// create hbox for buttons
	playButton := widget.NewButtonWithIcon("", theme.MediaPauseIcon(), func() {
		fmt.Println("Test button")
	})
	prevButton := widget.NewButtonWithIcon("", theme.MediaSkipPreviousIcon(), func() {
		fmt.Println("Test button")
	})
	nextButton := widget.NewButtonWithIcon("", theme.MediaSkipNextIcon(), func() {
		fmt.Println("Test button")
	})

	musicManager := container.New(layout.NewHBoxLayout(), prevButton, playButton, nextButton)

	content := container.NewVBox(songList...)
	myWindow.SetContent(container.NewVBox(content, musicManager))

	myWindow.ShowAndRun()
}

func getMusicDir() (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}

	fmt.Println(homeDir)
	root := filepath.Join(homeDir, "Music")
	return root, nil
}
