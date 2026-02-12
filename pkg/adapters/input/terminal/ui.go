//go:build terminal

package terminal

import (
	"fmt"

	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
)

func PaintGame(r ports.Renderer, p *app.Squash) {
	r.Clear()

	drawTextScore(r, getTextScore(p))
	drawTextLives(r, p, getTextLives(p))

	switch p.State {
	case app.StateMenu:
		drawTextCenter(r, p, getTextStateMenu())

	case app.StatePaused:
		drawTextCenter(r, p, getTextStatePaused())

	case app.StatePlaying:
		drawGameElements(r, p)

	case app.StateGameOver:
		drawTextCenter(r, p, getTextStateGameOver(p))
	}

	if p.DebugMode {
		drawDebugInfo(r, getDebugInfo(p))
	}
}

func getTextScore(p *app.Squash) string {
	return fmt.Sprintf("Score: %d", p.Score)
}

func drawTextScore(r ports.Renderer, text string) {
	r.DrawText(text, 50, 30)
}

func getTextLives(p *app.Squash) string {
	return fmt.Sprintf("Lives: %d", p.Lives)
}

func drawTextLives(r ports.Renderer, p *app.Squash, text string) {
	r.DrawText(text, p.Width-120, 30)
}

func drawGameElements(r ports.Renderer, p *app.Squash) {
	r.DrawBall(p.BallX, p.BallY, p.BallSize)
	r.DrawPaddle(p.PaddleX, p.PaddleY, p.PaddleW, p.PaddleH)
}

func getDebugInfo(p *app.Squash) []string {
	return []string{
		fmt.Sprint("Game:....."),
		fmt.Sprintf("FPS:      %d", p.Fps),
		fmt.Sprintf("Level:    %d", p.LastLevel),
		fmt.Sprint("Ball:....."),
		fmt.Sprintf("Size:     %.1f", p.BallSize),
		fmt.Sprintf("Spawn:    [%.1f, %.1f]", p.BallSpawnX, p.BallSpawnY),
		fmt.Sprintf("Position: [%.1f, %.1f]", p.BallX, p.BallY),
		fmt.Sprintf("Velocity: [%.2f, %.2f]", p.BallDX, p.BallDY),
	}
}

func drawDebugInfo(r ports.Renderer, info []string) {
	for i, text := range info {
		r.DrawDebugText(text, 10, 80+float64(i*15))
	}
}

func getTextStateMenu() []string {
	return []string{
		"=== SQUASH ===",
		"Press ENTER to start",
		"Use ARROWS to move the paddle",
		"SPACE to pause",
	}
}

func getTextStatePaused() []string {
	return []string{
		"=== PAUSED ===",
		"Press SPACE to continue",
	}
}

func getTextStateGameOver(p *app.Squash) []string {
	return []string{
		"=== GAME OVER ===",
		fmt.Sprintf("Final Score: %d", p.Score),
		"Press ENTER to play again",
	}
}

func drawTextCenter(r ports.Renderer, p *app.Squash, text []string) {
	startY := p.Height/2 - float64(len(text)-1)*10
	for i, line := range text {
		r.DrawText(line, (p.Width-r.MeasureText(line))/2, startY+float64(i*20))
	}
}
