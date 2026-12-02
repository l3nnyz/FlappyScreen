package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const windowTitle = "FlappyScreen"

func main() {
	primaryMonitor := ebiten.AppendMonitors(nil)[0]
	ebiten.SetMonitor(primaryMonitor)
	screenWidth, screenHeight := primaryMonitor.Size()
	// A borderless window covering the exact monitor size is promoted to fullscreen by Windows,
	// which bypasses the desktop compositor and renders the transparent background black.
	windowHeight := screenHeight - 1

	ebiten.SetWindowTitle(windowTitle)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowMousePassthrough(true)
	ebiten.SetWindowSize(screenWidth, windowHeight)
	ebiten.SetWindowPosition(0, 0)

	go hideFromTaskbarWhenCreated(windowTitle)

	game := newGame(screenWidth, windowHeight)
	runOptions := &ebiten.RunGameOptions{ScreenTransparent: true}
	if err := ebiten.RunGameWithOptions(game, runOptions); err != nil {
		log.Fatal(err)
	}
}
