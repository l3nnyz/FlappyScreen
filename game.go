package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type gamePhase int

const (
	phaseWaiting gamePhase = iota
	phasePlaying
	phaseGameOver
)

const (
	birdStartXRatio    = 0.25
	gameOverInputDelay = 30
)

type game struct {
	screenWidth    int
	screenHeight   int
	phase          gamePhase
	ticks          int
	player         *bird
	pipes          []*pipePair
	score          int
	pipesSpawned   int
	coinPipeIndex  int
	rewinding      bool
	coinEnabled    bool
	bestScore      int
	isNewRecord    bool
	gameOverFrames int
	jumpKey        *capturedKey
	quitKey        *capturedKey
	textRenderer   *pixelTextRenderer
	birdSprite     *ebiten.Image
	pipeSprites    pipeSprites
}

func newGame(screenWidth, screenHeight int) *game {
	g := &game{
		screenWidth:  screenWidth,
		screenHeight: screenHeight,
		jumpKey:      newCapturedKey(virtualKeySpace),
		quitKey:      newCapturedKey(virtualKeyEscape),
		textRenderer: newPixelTextRenderer(),
		birdSprite:   loadBirdSprite(),
		pipeSprites:  loadPipeSprites(),
		coinEnabled:  isRenamedExecutable(),
	}
	captureKeys(g.jumpKey, g.quitKey)
	g.reset()
	return g
}

func (g *game) reset() {
	birdStartX := float64(g.screenWidth) * birdStartXRatio
	g.player = newBird(birdStartX, float64(g.screenHeight)/2, g.birdSprite)
	g.pipes = nil
	g.score = 0
	g.pipesSpawned = 0
	g.coinPipeIndex = randomCoinPipeIndex()
	g.rewinding = false
	g.isNewRecord = false
	g.phase = phaseWaiting
}

func (g *game) Update() error {
	if g.quitKey.justPressed() {
		return ebiten.Termination
	}
	jumpPressed := g.jumpKey.justPressed()
	g.ticks++

	switch g.phase {
	case phaseWaiting:
		g.player.hover()
		if jumpPressed {
			g.phase = phasePlaying
			g.player.flap()
		}
	case phasePlaying:
		if jumpPressed {
			g.player.flap()
		}
		g.advancePlay()
	case phaseGameOver:
		g.gameOverFrames++
		if g.player.y < float64(g.screenHeight)+birdSpriteSize*pixelScale {
			g.player.fall()
		}
		if jumpPressed && g.gameOverFrames > gameOverInputDelay {
			g.reset()
		}
	}
	return nil
}

func (g *game) advancePlay() {
	g.player.fall()
	if g.player.y < birdHitboxRadius {
		g.player.y = birdHitboxRadius
		g.player.velocityY = 0
	}

	if g.rewinding {
		g.scrollPipesBackward()
	} else {
		g.scrollPipesForward()
	}

	for _, pipe := range g.pipes {
		if pipe.collidesWith(g.player, g.screenHeight) {
			g.endRun()
			return
		}
		if g.rewinding {
			if g.unpassPipe(pipe) {
				return
			}
			continue
		}
		if pipe.coinTouches(g.player) {
			pipe.carriesCoin = false
			g.rewinding = true
		}
		if !pipe.passedBird && pipe.x+pipeWidth < g.player.x {
			pipe.passedBird = true
			g.score++
		}
	}

	if g.player.y+birdHitboxRadius > float64(g.screenHeight) {
		g.endRun()
	}
}

func (g *game) unpassPipe(pipe *pipePair) bool {
	if !pipe.passedBird || pipe.x+pipeWidth < g.player.x {
		return false
	}
	pipe.passedBird = false
	g.score--
	if g.score > 0 {
		return false
	}
	g.bestScore = 0
	g.reset()
	return true
}

func (g *game) addForwardPipe(pipe *pipePair) {
	pipe.carriesCoin = g.coinEnabled && g.pipesSpawned == g.coinPipeIndex
	g.pipesSpawned++
	g.pipes = append(g.pipes, pipe)
}

func (g *game) scrollPipesForward() {
	for _, pipe := range g.pipes {
		pipe.x -= scrollSpeed
	}
	for len(g.pipes) > 0 && g.pipes[0].isOffScreen() {
		g.pipes = g.pipes[1:]
	}
	if len(g.pipes) == 0 {
		g.addForwardPipe(&pipePair{x: float64(g.screenWidth), gapTop: centeredGapTop(g.screenHeight)})
		return
	}
	lastPipe := g.pipes[len(g.pipes)-1]
	if lastPipe.x < float64(g.screenWidth)-pipeSpacing {
		g.addForwardPipe(newPipePair(float64(g.screenWidth), lastPipe.gapTop, g.screenHeight))
	}
}

func (g *game) scrollPipesBackward() {
	for _, pipe := range g.pipes {
		pipe.x += scrollSpeed
	}
	for len(g.pipes) > 0 && g.pipes[len(g.pipes)-1].isOffScreenRight(g.screenWidth) {
		g.pipes = g.pipes[:len(g.pipes)-1]
	}
	if len(g.pipes) == 0 {
		behindPipe := &pipePair{x: -pipeWidth, gapTop: centeredGapTop(g.screenHeight), passedBird: true}
		g.pipes = []*pipePair{behindPipe}
		return
	}
	firstPipe := g.pipes[0]
	if firstPipe.x > 0 {
		behindPipe := newPipePair(firstPipe.x-pipeSpacing, firstPipe.gapTop, g.screenHeight)
		behindPipe.passedBird = true
		g.pipes = append([]*pipePair{behindPipe}, g.pipes...)
	}
}

func (g *game) endRun() {
	g.phase = phaseGameOver
	g.gameOverFrames = 0
	if g.score > g.bestScore {
		g.bestScore = g.score
		g.isNewRecord = true
	}
}

func (g *game) Draw(screen *ebiten.Image) {
	for _, pipe := range g.pipes {
		pipe.draw(screen, g.pipeSprites, g.screenHeight)
		pipe.drawCoin(screen)
	}
	g.player.draw(screen)

	switch g.phase {
	case phaseWaiting:
		g.drawTitleScreen(screen)
	case phasePlaying:
		g.drawScore(screen)
	case phaseGameOver:
		g.drawGameOverScreen(screen)
	}
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}
