package main

import (
	"image/color"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	coinRadius         = 22
	coinBorderWidth    = 5
	coinShineRadius    = 7
	coinShineOffset    = 8
	firstCoinPipeIndex = 24
	coinPipeIndexRange = 6
)

var (
	coinBorderColor = color.RGBA{0x8A, 0x5A, 0x10, 0xFF}
	coinFillColor   = color.RGBA{0xFF, 0xD8, 0x4A, 0xFF}
	coinShineColor  = color.RGBA{0xFF, 0xF4, 0xB8, 0xFF}
)

func randomCoinPipeIndex() int {
	return firstCoinPipeIndex + rand.IntN(coinPipeIndexRange)
}

func (pipe *pipePair) coinPosition() (float64, float64) {
	return pipe.x + pipeWidth/2, pipe.gapTop + gapHeight/2
}

func (pipe *pipePair) coinTouches(b *bird) bool {
	if !pipe.carriesCoin {
		return false
	}
	coinX, coinY := pipe.coinPosition()
	distanceX := b.x - coinX
	distanceY := b.y - coinY
	reach := float64(coinRadius + birdHitboxRadius)
	return distanceX*distanceX+distanceY*distanceY < reach*reach
}

func (pipe *pipePair) drawCoin(screen *ebiten.Image) {
	if !pipe.carriesCoin {
		return
	}
	coinX, coinY := pipe.coinPosition()
	vector.DrawFilledCircle(screen, float32(coinX), float32(coinY), coinRadius, coinBorderColor, true)
	vector.DrawFilledCircle(screen, float32(coinX), float32(coinY), coinRadius-coinBorderWidth, coinFillColor, true)
	vector.DrawFilledCircle(screen, float32(coinX-coinShineOffset), float32(coinY-coinShineOffset), coinShineRadius, coinShineColor, true)
}

func isRenamedExecutable() bool {
	executableName := filepath.Base(os.Args[0])
	baseName := strings.TrimSuffix(executableName, filepath.Ext(executableName))
	return !strings.EqualFold(baseName, "flappyscreen")
}
