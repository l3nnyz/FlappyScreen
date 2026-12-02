package main

import (
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	pipeWidth          = pipeTileWidth * pixelScale
	pipeCapHeight      = pipeCapTileHeight * pixelScale
	gapHeight          = 230
	gapEdgeMarginRatio = 0.18
	maxGapShift        = 150
	pipeSpacing        = 380
	scrollSpeed        = 4
)

type pipePair struct {
	x           float64
	gapTop      float64
	passedBird  bool
	carriesCoin bool
}

func centeredGapTop(screenHeight int) float64 {
	return (float64(screenHeight) - gapHeight) / 2
}

func newPipePair(x, previousGapTop float64, screenHeight int) *pipePair {
	edgeMargin := float64(screenHeight) * gapEdgeMarginRatio
	highestGapTop := edgeMargin
	lowestGapTop := float64(screenHeight) - edgeMargin - gapHeight
	shiftedGapTop := previousGapTop + (rand.Float64()*2-1)*maxGapShift
	gapTop := math.Max(highestGapTop, math.Min(shiftedGapTop, lowestGapTop))
	return &pipePair{x: x, gapTop: gapTop}
}

func (pipe *pipePair) gapBottom() float64 {
	return pipe.gapTop + gapHeight
}

func (pipe *pipePair) isOffScreen() bool {
	return pipe.x+pipeWidth < 0
}

func (pipe *pipePair) collidesWith(b *bird, screenHeight int) bool {
	right := pipe.x + pipeWidth
	topPipeHits := circleIntersectsRect(b.x, b.y, birdHitboxRadius, pipe.x, 0, right, pipe.gapTop)
	bottomPipeHits := circleIntersectsRect(b.x, b.y, birdHitboxRadius, pipe.x, pipe.gapBottom(), right, float64(screenHeight))
	return topPipeHits || bottomPipeHits
}

func circleIntersectsRect(circleX, circleY, radius, left, top, right, bottom float64) bool {
	closestX := math.Max(left, math.Min(circleX, right))
	closestY := math.Max(top, math.Min(circleY, bottom))
	distanceX := circleX - closestX
	distanceY := circleY - closestY
	return distanceX*distanceX+distanceY*distanceY < radius*radius
}

func drawPipeBody(screen *ebiten.Image, sprites pipeSprites, x, top, bottom float64) {
	if bottom <= top {
		return
	}
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Scale(pixelScale, bottom-top)
	options.GeoM.Translate(x, top)
	screen.DrawImage(sprites.bodySlice, options)
}

func drawPipeCap(screen *ebiten.Image, sprites pipeSprites, x, top float64) {
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Scale(pixelScale, pixelScale)
	options.GeoM.Translate(x, top)
	screen.DrawImage(sprites.capTile, options)
}

func (pipe *pipePair) draw(screen *ebiten.Image, sprites pipeSprites, screenHeight int) {
	topCapTop := pipe.gapTop - pipeCapHeight
	drawPipeBody(screen, sprites, pipe.x, 0, topCapTop)
	drawPipeCap(screen, sprites, pipe.x, topCapTop)

	bottomCapBottom := pipe.gapBottom() + pipeCapHeight
	drawPipeCap(screen, sprites, pipe.x, pipe.gapBottom())
	drawPipeBody(screen, sprites, pipe.x, bottomCapBottom, float64(screenHeight))
}

func (pipe *pipePair) isOffScreenRight(screenWidth int) bool {
	return pipe.x > float64(screenWidth)
}
