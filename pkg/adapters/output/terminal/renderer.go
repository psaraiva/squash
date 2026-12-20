//go:build terminal

package terminal

import (
	"fmt"

	"github.com/nsf/termbox-go"
	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
)

const (
	BallChar    = 'O'
	PaddleChar  = '='
	WallChar    = '|'
	DividerChar = '-'
	EmptyChar   = ' '
)

// Cada célula do terminal cobre CellWidth x CellHeight unidades lógicas.
// A célula tem cerca do dobro da altura da largura, então a proporção do
// jogo se mantém: a tela lógica de 600x800 vira 60x40 células.
const (
	CellWidth  = 10.0
	CellHeight = 20.0

	Cols = int(app.ScreenWidth / CellWidth)
	Rows = int(app.ScreenHeight / CellHeight)
)

// O jogo fica entre duas paredes de uma coluna cada.
const wallCols = 1

type TerminalRenderer struct {
	width  int // colunas do buffer, com as paredes
	height int
	buffer [][]rune
}

func NewTerminalRenderer() (*TerminalRenderer, error) {
	if err := termbox.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize termbox: %w", err)
	}

	termbox.SetInputMode(termbox.InputEsc)
	termbox.SetOutputMode(termbox.Output256)

	r := &TerminalRenderer{
		width:  Cols + 2*wallCols,
		height: Rows,
	}
	r.initBuffer()
	return r, nil
}

func (r *TerminalRenderer) Close() {
	termbox.Close()
}

func (r *TerminalRenderer) initBuffer() {
	r.buffer = make([][]rune, r.height)
	for i := range r.buffer {
		r.buffer[i] = make([]rune, r.width)
	}
}

func (r *TerminalRenderer) Clear() {
	for row := range r.height {
		for col := range r.width {
			r.buffer[row][col] = EmptyChar
		}

		r.buffer[row][0] = WallChar
		r.buffer[row][r.width-1] = WallChar
	}
}

func (r *TerminalRenderer) DrawBall(x, y, radius float64) {
	col, row := worldToScreen(x+radius/2, y+radius/2)
	r.set(row, col, BallChar)
}

func (r *TerminalRenderer) DrawPaddle(x, y, w, h float64) {
	startCol, row := worldToScreen(x, y)
	endCol, _ := worldToScreen(x+w-1, y)

	for col := startCol; col <= endCol; col++ {
		r.set(row, col, PaddleChar)
	}
}

func (r *TerminalRenderer) DrawLine(x, y, length, thickness float64) {
	startCol, row := worldToScreen(x, y)
	endCol, _ := worldToScreen(x+length-1, y)

	for col := startCol; col <= endCol; col++ {
		r.set(row, col, DividerChar)
	}
}

func (r *TerminalRenderer) DrawText(text string, x, y float64) {
	col, row := worldToScreen(x, y)

	for i, ch := range []rune(text) {
		r.set(row, col+i, ch)
	}
}

func (r *TerminalRenderer) DrawDebugText(text string, x, y float64) {
	r.DrawText(text, x, y)
}

func (r *TerminalRenderer) MeasureText(text string) float64 {
	return float64(len([]rune(text))) * CellWidth
}

func (r *TerminalRenderer) Render() {
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)

	for row := range r.height {
		for col := range r.width {
			ch := r.buffer[row][col]

			fg := termbox.ColorWhite
			switch ch {
			case BallChar:
				fg = termbox.ColorRed | termbox.AttrBold
			case PaddleChar:
				fg = termbox.ColorCyan | termbox.AttrBold
			case WallChar, DividerChar:
				fg = termbox.ColorYellow
			}

			termbox.SetCell(col, row, ch, fg, termbox.ColorDefault)
		}
	}

	termbox.Flush()
}

// set escreve só na área do jogo: a coluna 0 do jogo fica depois da parede.
func (r *TerminalRenderer) set(row, col int, ch rune) {
	if row < 0 || row >= Rows || col < 0 || col >= Cols {
		return
	}

	r.buffer[row][col+wallCols] = ch
}

func worldToScreen(x, y float64) (col, row int) {
	return int(x / CellWidth), int(y / CellHeight)
}

var _ ports.Renderer = (*TerminalRenderer)(nil)
