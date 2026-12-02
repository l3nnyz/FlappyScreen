package main

import (
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	titleScale        = 12
	promptScale       = 5
	hintScale         = 3
	scoreScale        = 9
	scoreTopMargin    = 50
	panelLabelScale   = 3
	panelNumberScale  = 6
	panelWidth        = 420
	panelHeight       = 330
	panelBorderWidth  = 6
	panelBevelWidth   = 6
	blinkPeriodTicks  = 60
	blinkVisibleTicks = 40

	arrowScale         = 4
	keyLabelScale      = 3
	keyWidth           = 240
	keyFaceHeight      = 60
	keySideDepth       = 14
	keyPressDepth      = 10
	keyPressHalfPeriod = 30
	arrowToKeyGap      = 12
	spaceKeyHintHeight = (glyphHeight+2*textOutlineWidth+textShadowDepth)*arrowScale + arrowToKeyGap + keyFaceHeight + keySideDepth
)

var (
	titleColor       = color.RGBA{0xFF, 0xD8, 0x4A, 0xFF}
	promptColor      = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	hintColor        = color.RGBA{0xC8, 0xD0, 0xE0, 0xFF}
	scoreColor       = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	gameOverColor    = color.RGBA{0xFF, 0x6B, 0x4A, 0xFF}
	panelLabelColor  = color.RGBA{0x9B, 0xE8, 0x6A, 0xFF}
	newRecordColor   = color.RGBA{0xFF, 0xD8, 0x4A, 0xFF}
	panelBorderColor = color.RGBA{0x1B, 0x1B, 0x2A, 0xFF}
	panelBevelColor  = color.RGBA{0x3A, 0x8C, 0x24, 0xFF}
	panelFillColor   = color.RGBA{0x24, 0x2A, 0x3E, 0xFF}
	keyFaceColor     = color.RGBA{0x3B, 0x44, 0x66, 0xFF}
	keySideColor     = color.RGBA{0x1E, 0x23, 0x38, 0xFF}
)

func isBlinkVisible(ticks int) bool {
	return ticks%blinkPeriodTicks < blinkVisibleTicks
}

func (g *game) drawTitleScreen(screen *ebiten.Image) {
	centerX := float64(g.screenWidth) / 2
	titleTop := float64(g.screenHeight) * 0.22
	g.textRenderer.drawCentered(screen, "FLAPPYSCREEN", titleColor, titleScale, centerX, titleTop)

	quitHintTop := float64(g.screenHeight) * 0.8
	spaceKeyHintTop := quitHintTop - spaceKeyHintHeight - 30
	g.drawSpaceKeyHint(screen, centerX, spaceKeyHintTop)
	g.textRenderer.drawCentered(screen, "ECHAP POUR QUITTER", hintColor, hintScale, centerX, quitHintTop)
}

func (g *game) drawSpaceKeyHint(screen *ebiten.Image, centerX, top float64) {
	g.textRenderer.drawCentered(screen, "^", promptColor, arrowScale, centerX, top)

	keyTop := top + scaledTextHeight(arrowScale) + arrowToKeyGap
	pressOffset := 0.0
	if (g.ticks/keyPressHalfPeriod)%2 == 1 {
		pressOffset = keyPressDepth
	}
	faceTop := keyTop + pressOffset
	sideHeight := keySideDepth - pressOffset
	left := centerX - keyWidth/2

	vector.FillRect(screen, float32(left), float32(faceTop), keyWidth, float32(keyFaceHeight+sideHeight), panelBorderColor, false)
	innerLeft := float32(left + panelBorderWidth)
	innerTop := float32(faceTop + panelBorderWidth)
	innerWidth := float32(keyWidth - 2*panelBorderWidth)
	vector.FillRect(screen, innerLeft, innerTop, innerWidth, float32(keyFaceHeight+sideHeight-2*panelBorderWidth), keySideColor, false)
	vector.FillRect(screen, innerLeft, innerTop, innerWidth, float32(keyFaceHeight-2*panelBorderWidth), keyFaceColor, false)

	labelTop := faceTop + (keyFaceHeight-scaledTextHeight(keyLabelScale))/2
	g.textRenderer.drawCentered(screen, "ESPACE", promptColor, keyLabelScale, centerX, labelTop)
}

func (g *game) drawScore(screen *ebiten.Image) {
	centerX := float64(g.screenWidth) / 2
	g.textRenderer.drawCentered(screen, strconv.Itoa(g.score), scoreColor, scoreScale, centerX, scoreTopMargin)
}

func drawPanel(screen *ebiten.Image, left, top, width, height float32) {
	vector.FillRect(screen, left, top, width, height, panelBorderColor, false)
	bevelLeft := left + panelBorderWidth
	bevelTop := top + panelBorderWidth
	bevelWidth := width - 2*panelBorderWidth
	bevelHeight := height - 2*panelBorderWidth
	vector.FillRect(screen, bevelLeft, bevelTop, bevelWidth, bevelHeight, panelBevelColor, false)
	vector.FillRect(screen, bevelLeft+panelBevelWidth, bevelTop+panelBevelWidth, bevelWidth-2*panelBevelWidth, bevelHeight-2*panelBevelWidth, panelFillColor, false)
}

func (g *game) drawGameOverScreen(screen *ebiten.Image) {
	centerX := float64(g.screenWidth) / 2
	panelTop := float64(g.screenHeight)/2 - panelHeight/2

	gameOverTop := panelTop - scaledTextHeight(titleScale) - 30
	g.textRenderer.drawCentered(screen, "PERDU !", gameOverColor, titleScale, centerX, gameOverTop)

	drawPanel(screen, float32(centerX-panelWidth/2), float32(panelTop), panelWidth, panelHeight)

	rowTop := panelTop + 36
	g.textRenderer.drawCentered(screen, "SCORE", panelLabelColor, panelLabelScale, centerX, rowTop)
	rowTop += scaledTextHeight(panelLabelScale) + 8
	g.textRenderer.drawCentered(screen, strconv.Itoa(g.score), scoreColor, panelNumberScale, centerX, rowTop)
	rowTop += scaledTextHeight(panelNumberScale) + 24
	g.textRenderer.drawCentered(screen, "MEILLEUR", panelLabelColor, panelLabelScale, centerX, rowTop)
	rowTop += scaledTextHeight(panelLabelScale) + 8
	g.textRenderer.drawCentered(screen, strconv.Itoa(g.bestScore), scoreColor, panelNumberScale, centerX, rowTop)

	if g.isNewRecord && isBlinkVisible(g.ticks) {
		recordTop := panelTop + panelHeight + 20
		g.textRenderer.drawCentered(screen, "NOUVEAU RECORD !", newRecordColor, hintScale, centerX, recordTop)
	}

	if g.gameOverFrames > gameOverInputDelay {
		promptTop := panelTop + panelHeight + 20 + scaledTextHeight(hintScale) + 30
		g.textRenderer.drawCentered(screen, "ESPACE POUR REJOUER", promptColor, promptScale, centerX, promptTop)
	}
}
