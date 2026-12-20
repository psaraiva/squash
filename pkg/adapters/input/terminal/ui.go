//go:build terminal

package terminal

import (
	"fmt"

	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
)

// A linha divisória termina onde o campo começa, sem invadi-lo.
const dividerThickness = 2.0

func PaintGame(r ports.Renderer, p *app.Squash) {
	r.Clear()

	drawTextScore(r, getTextScore(p))
	drawTextLives(r, p, getTextLives(p))
	drawDivider(r, p)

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
	r.DrawText(text, 30, 20)
}

func getTextLives(p *app.Squash) string {
	return fmt.Sprintf("Lives: %d", p.Lives)
}

func drawTextLives(r ports.Renderer, p *app.Squash, text string) {
	r.DrawText(text, p.Width-30-r.MeasureText(text), 20)
}

func drawDivider(r ports.Renderer, p *app.Squash) {
	r.DrawLine(0, app.HUDHeight-dividerThickness, p.Width, dividerThickness)
}

// O motor só conhece o campo: a faixa de informações é somada ao Y no desenho.
func drawGameElements(r ports.Renderer, p *app.Squash) {
	r.DrawBall(p.BallX, app.HUDHeight+p.BallY, p.BallSize)
	r.DrawPaddle(p.PaddleX, app.HUDHeight+p.PaddleY, p.PaddleW, p.PaddleH)
}

func getDebugInfo(p *app.Squash) []string {
	return []string{
		"Game:.....",
		fmt.Sprintf("FPS:      %d", p.Fps),
		fmt.Sprintf("Level:    %d", p.LastLevel),
		"Ball:.....",
		fmt.Sprintf("Size:     %.1f", p.BallSize),
		fmt.Sprintf("Spawn:    [%.1f, %.1f]", p.BallSpawnX, p.BallSpawnY),
		fmt.Sprintf("Position: [%.1f, %.1f]", p.BallX, p.BallY),
		fmt.Sprintf("Velocity: [%.2f, %.2f]", p.BallDX, p.BallDY),
	}
}

// Uma linha de texto por linha do terminal.
func drawDebugInfo(r ports.Renderer, info []string) {
	for i, text := range info {
		r.DrawDebugText(text, 10, app.HUDHeight+20+float64(i)*app.TextSize)
	}
}

func getTextStateMenu() []string {
	return []string{
		"=== SQUASH ===",
		"Press ENTER to start",
		"Use LEFT/RIGHT ARROWS to move",
		"SPACE to pause, Q to quit",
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
	for i, line := range text {
		y := app.HUDHeight + p.Height/2 + float64(i)*app.TextSize
		r.DrawText(line, (p.Width-r.MeasureText(line))/2, y)
	}
}
