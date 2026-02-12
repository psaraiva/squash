//go:build terminal

package terminal

import (
	"fmt"

	"github.com/nsf/termbox-go"
)

const (
	BallChar   = '0'
	PaddleChar = '|'
	WallChar   = '|'
	FloorChar  = '-'
	EmptyChar  = ' '
)

type TerminalRenderer struct {
	width  int
	height int
	buffer [][]rune
}

func NewTerminalRenderer(width, height int) *TerminalRenderer {
	if err := termbox.Init(); err != nil {
		panic(fmt.Sprintf("failed to initialize termbox: %v", err))
	}
	
	termbox.SetInputMode(termbox.InputEsc)
	termbox.SetOutputMode(termbox.Output256)
	
	r := &TerminalRenderer{
		width:  width,
		height: height,
	}
	r.initBuffer()
	return r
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
	for i := 0; i < r.height; i++ {
		for j := 0; j < r.width; j++ {
			r.buffer[i][j] = EmptyChar
		}
	}

	// Desenha bordas
	for i := 0; i < r.height; i++ {
		r.buffer[i][r.width-1] = WallChar // parede direita
	}
	for j := 0; j < r.width; j++ {
		r.buffer[0][j] = FloorChar          // topo
		r.buffer[r.height-1][j] = FloorChar // fundo
	}
}

func (r *TerminalRenderer) DrawBall(x, y, radius float64) {
	col, row := r.worldToScreen(x, y)
	if r.isValidPosition(row, col) {
		r.buffer[row][col] = BallChar
	}
}

func (r *TerminalRenderer) DrawPaddle(x, y, w, h float64) {
	startCol, startRow := r.worldToScreen(x, y)
	_, endRow := r.worldToScreen(x, y+h)

	for row := startRow; row <= endRow; row++ {
		if r.isValidPosition(row, startCol) {
			r.buffer[row][startCol] = PaddleChar
		}
	}
}

func (r *TerminalRenderer) DrawText(text string, x, y float64) {
	col, row := r.worldToScreen(x, y)

	if row < 0 || row >= r.height {
		return
	}

	for i, ch := range text {
		curCol := col + i
		if curCol >= 0 && curCol < r.width {
			r.buffer[row][curCol] = ch
		}
	}
}

func (r *TerminalRenderer) DrawDebugText(text string, x, y float64) {
	r.DrawText(text, x, y)
}

func (r *TerminalRenderer) MeasureText(text string) float64 {
	return float64(len(text)) * 800.0 / float64(r.width)
}

func (r *TerminalRenderer) Render() {
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)

	for row := 0; row < r.height; row++ {
		for col := 0; col < r.width; col++ {
			ch := r.buffer[row][col]

			// colors
			fg := termbox.ColorWhite
			bg := termbox.ColorBlack

			switch ch {
			case BallChar:
				fg = termbox.ColorRed | termbox.AttrBold
			case PaddleChar:
				fg = termbox.ColorCyan | termbox.AttrBold
			case FloorChar:
				fg = termbox.ColorYellow
			case EmptyChar:
				fg = termbox.ColorDefault
			default:
				fg = termbox.ColorWhite
			}

			termbox.SetCell(col, row, ch, fg, bg)
		}
	}

	termbox.Flush()
}

func (r *TerminalRenderer) worldToScreen(x, y float64) (col, row int) {
	col = int(x * float64(r.width) / 800.0)
	row = int(y * float64(r.height) / 600.0)
	return col, row
}

func (r *TerminalRenderer) isValidPosition(row, col int) bool {
	return row >= 0 && row < r.height && col >= 0 && col < r.width
}

func ParseASCIIToWorld(ascii []string, worldWidth, worldHeight float64) (ballX, ballY, paddleX, paddleY, paddleH float64, found bool) {
	screenHeight := len(ascii)
	if screenHeight == 0 {
		return 0, 0, 0, 0, 0, false
	}
	screenWidth := len(ascii[0])

	paddleTop := -1
	paddleBottom := -1
	paddleCol := -1

	for row := 0; row < screenHeight; row++ {
		for col := 0; col < len(ascii[row]); col++ {
			ch := rune(ascii[row][col])

			if ch == BallChar {
				ballX = float64(col) * worldWidth / float64(screenWidth)
				ballY = float64(row) * worldHeight / float64(screenHeight)
				found = true
			}

			if ch == PaddleChar {
				if paddleTop == -1 {
					paddleTop = row
					paddleCol = col
				}
				paddleBottom = row
			}
		}
	}

	if paddleTop != -1 && paddleBottom != -1 {
		paddleX = float64(paddleCol) * worldWidth / float64(screenWidth)
		paddleY = float64(paddleTop) * worldHeight / float64(screenHeight)
		paddleH = float64(paddleBottom-paddleTop+1) * worldHeight / float64(screenHeight)
	}

	return ballX, ballY, paddleX, paddleY, paddleH, found
}
