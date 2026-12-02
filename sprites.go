package main

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/bird.png
var birdPNG []byte

//go:embed assets/pipes.png
var pipeSheetPNG []byte

const (
	pixelScale = 3

	birdSpriteSize = 16

	pipeTileWidth     = 32
	pipeTileHeight    = 80
	pipeCapTileHeight = 16
	pipeBodySliceY    = 40
	pipeColorColumn   = 0
	pipeColorRow      = 0
)

func decodeSheet(sheetPNG []byte) *ebiten.Image {
	sheet, _, err := image.Decode(bytes.NewReader(sheetPNG))
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(sheet)
}

func subImage(sheet *ebiten.Image, x, y, width, height int) *ebiten.Image {
	return sheet.SubImage(image.Rect(x, y, x+width, y+height)).(*ebiten.Image)
}

func loadBirdSprite() *ebiten.Image {
	return decodeSheet(birdPNG)
}

type pipeSprites struct {
	capTile   *ebiten.Image
	bodySlice *ebiten.Image
}

func loadPipeSprites() pipeSprites {
	sheet := decodeSheet(pipeSheetPNG)
	tileX := pipeColorColumn * pipeTileWidth
	tileY := pipeColorRow * pipeTileHeight
	return pipeSprites{
		capTile:   subImage(sheet, tileX, tileY, pipeTileWidth, pipeCapTileHeight),
		bodySlice: subImage(sheet, tileX, tileY+pipeBodySliceY, pipeTileWidth, 1),
	}
}
