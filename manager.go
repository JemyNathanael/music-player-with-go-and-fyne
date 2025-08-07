package main

import (
	"fmt"
	"log"
	"music-player/playlist"
	"os"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type PlayerManager struct {
	playlist   []playlist.Song
	currentIdx int
	isPlaying  bool
	streamer   beep.StreamSeekCloser
	ctrl       *beep.Ctrl

	mutex sync.Mutex
}

func NewPlayerManager(playlist []playlist.Song) *PlayerManager {
	return &PlayerManager{
		playlist:   playlist,
		currentIdx: -1,
	}
}

func (pm *PlayerManager) Play(index int) {
	pm.mutex.Lock()

	defer pm.mutex.Unlock()

	if index < 0 || index > len(pm.playlist) {
		return
	}

	pm.currentIdx = index

	f, err := os.Open(pm.playlist[pm.currentIdx].FilePath)

	if err != nil {
		log.Printf("Error opening file: %v\n", err)
		return
	}

	streamer, format, err := mp3.Decode(f)

	pm.streamer = streamer

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	pm.ctrl = &beep.Ctrl{Streamer: pm.streamer, Paused: false}

	speaker.Clear()
	speaker.Play(pm.ctrl)
	// fmt.Printf("Playing: %s\n",)
}

func (pm *PlayerManager) TooglePlayButton() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	if pm.ctrl == nil {
		return
	}

	speaker.Lock()
	pm.ctrl.Paused = !pm.ctrl.Paused
	speaker.Unlock()

	if pm.ctrl.Paused {
		fmt.Println("Paused")
	} else {
		fmt.Println("Resumed")
	}
}

func (pm *PlayerManager) IsPlaying() bool {
	if pm.ctrl == nil {
		return false
	}

	return !pm.ctrl.Paused
}
