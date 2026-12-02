package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	birdHitboxRadius = 16
	gravity          = 0.45
	flapVelocity     = -8.5
	maxFallSpeed     = 11
	maxNoseUpAngle   = -0.45
	maxNoseDownAngle = 1.3
)

type bird struct {
	x, y       float64
	velocityY  float64
	hoverTicks int
	sprite     *ebiten.Image
}

func newBird(x, y float64, sprite *ebiten.Image) *bird {
	return &bird{x: x, y: y, sprite: sprite}
}

func (b *bird) flap() {
	b.velocityY = flapVelocity
}

func (b *bird) fall() {
	b.velocityY = math.Min(b.velocityY+gravity, maxFallSpeed)
	b.y += b.velocityY
}

func (b *bird) hover() {
	b.hoverTicks++
	b.y += math.Sin(float64(b.hoverTicks)/10) * 0.6
}

func (b *bird) tiltAngle() float64 {
	angle := b.velocityY * 0.08
	return math.Max(maxNoseUpAngle, math.Min(angle, maxNoseDownAngle))
}

func (b *bird) draw(screen *ebiten.Image) {
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(-birdSpriteSize/2, -birdSpriteSize/2)
	options.GeoM.Scale(pixelScale, pixelScale)
	options.GeoM.Rotate(b.tiltAngle())
	options.GeoM.Translate(b.x, b.y)
	screen.DrawImage(b.sprite, options)
}
