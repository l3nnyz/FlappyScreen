package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	glyphHeight      = 7
	glyphSpacing     = 1
	textOutlineWidth = 1
	textShadowDepth  = 1
)

var textOutlineColor = color.RGBA{0x1B, 0x1B, 0x2A, 0xFF}

var pixelGlyphs = map[rune][]string{
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'B': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'C': {".###.", "#...#", "#....", "#....", "#....", "#...#", ".###."},
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'F': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
	'G': {".###.", "#...#", "#....", "#.###", "#...#", "#...#", ".####"},
	'H': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'I': {"###", ".#.", ".#.", ".#.", ".#.", ".#.", "###"},
	'J': {"..###", "...#.", "...#.", "...#.", "#..#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "#.#..", "##...", "#.#..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#", "#...#", "#...#"},
	'O': {".###.", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'P': {"####.", "#...#", "#...#", "####.", "#....", "#....", "#...."},
	'Q': {".###.", "#...#", "#...#", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "#...#", "####.", "#.#..", "#..#.", "#...#"},
	'S': {".####", "#....", "#....", ".###.", "....#", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", "#...#", ".#.#.", "..#..", ".#.#.", "#...#", "#...#"},
	'Y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#..", "..#.."},
	'Z': {"#####", "....#", "...#.", "..#..", ".#...", "#....", "#####"},
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."},
	'1': {".#.", "##.", ".#.", ".#.", ".#.", ".#.", "###"},
	'2': {".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"},
	'3': {"####.", "....#", "....#", ".###.", "....#", "....#", "####."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {".###.", "#....", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "....#", ".###."},
	'!': {"#", "#", "#", "#", "#", ".", "#"},
	'-': {"...", "...", "...", "###", "...", "...", "..."},
	'^': {"..#..", ".###.", "#####", "..#..", "..#..", "..#..", "..#.."},
	' ': {"...", "...", "...", "...", "...", "...", "..."},
}

type renderedTextKey struct {
	message   string
	fillColor color.RGBA
}

type pixelTextRenderer struct {
	renderedTexts map[renderedTextKey]*ebiten.Image
}

func newPixelTextRenderer() *pixelTextRenderer {
	return &pixelTextRenderer{renderedTexts: map[renderedTextKey]*ebiten.Image{}}
}

func measureGlyphRow(message string) int {
	rowWidth := 0
	for glyphIndex, character := range []rune(message) {
		if glyphIndex > 0 {
			rowWidth += glyphSpacing
		}
		rowWidth += len(pixelGlyphs[character][0])
	}
	return rowWidth
}

func rasterizeText(message string, fillColor color.RGBA) *ebiten.Image {
	canvasWidth := measureGlyphRow(message) + 2*textOutlineWidth
	canvasHeight := glyphHeight + 2*textOutlineWidth + textShadowDepth
	isGlyphPixel := make([][]bool, canvasHeight)
	for row := range isGlyphPixel {
		isGlyphPixel[row] = make([]bool, canvasWidth)
	}

	cursorX := textOutlineWidth
	for _, character := range message {
		glyphRows := pixelGlyphs[character]
		for row, pattern := range glyphRows {
			for column, cell := range pattern {
				if cell == '#' {
					isGlyphPixel[textOutlineWidth+row][cursorX+column] = true
				}
			}
		}
		cursorX += len(glyphRows[0]) + glyphSpacing
	}

	canvas := image.NewRGBA(image.Rect(0, 0, canvasWidth, canvasHeight))
	for row := range canvasHeight {
		for column := range canvasWidth {
			if !isGlyphPixel[row][column] {
				continue
			}
			for offsetY := -textOutlineWidth; offsetY <= textOutlineWidth+textShadowDepth; offsetY++ {
				for offsetX := -textOutlineWidth; offsetX <= textOutlineWidth; offsetX++ {
					canvas.SetRGBA(column+offsetX, row+offsetY, textOutlineColor)
				}
			}
		}
	}
	for row := range canvasHeight {
		for column := range canvasWidth {
			if isGlyphPixel[row][column] {
				canvas.SetRGBA(column, row, fillColor)
			}
		}
	}
	return ebiten.NewImageFromImage(canvas)
}

func (renderer *pixelTextRenderer) textImage(message string, fillColor color.RGBA) *ebiten.Image {
	key := renderedTextKey{message: message, fillColor: fillColor}
	rendered, alreadyRendered := renderer.renderedTexts[key]
	if !alreadyRendered {
		rendered = rasterizeText(message, fillColor)
		renderer.renderedTexts[key] = rendered
	}
	return rendered
}

func (renderer *pixelTextRenderer) drawCentered(screen *ebiten.Image, message string, fillColor color.RGBA, scale, centerX, topY float64) {
	rendered := renderer.textImage(message, fillColor)
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(centerX-float64(rendered.Bounds().Dx())*scale/2, topY)
	screen.DrawImage(rendered, options)
}

func scaledTextHeight(scale float64) float64 {
	return (glyphHeight + 2*textOutlineWidth + textShadowDepth) * scale
}
