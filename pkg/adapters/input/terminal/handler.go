//go:build terminal

package terminal

import (
	"errors"

	"github.com/nsf/termbox-go"
	"github.com/psaraiva/squash/internal/app"
)

var ErrQuit = errors.New("quit game")

const (
	PaddleSpeed = 30.0
)

type InputHandler struct {
	squash *app.Squash
	cfg    app.Config
}

func NewInputHandler(squash *app.Squash, cfg app.Config) *InputHandler {
	return &InputHandler{
		squash: squash,
		cfg:    cfg,
	}
}

func (h *InputHandler) ProcessInput() error {
	ev := termbox.PollEvent()
	
	if ev.Type == termbox.EventKey {
		switch ev.Key {
		case termbox.KeyEnter:
			if h.squash.State == app.StateMenu || h.squash.State == app.StateGameOver {
				h.squash.Reset(h.cfg)
				h.squash.State = app.StatePlaying
			}

		case termbox.KeySpace:
			if h.squash.State == app.StatePlaying {
				h.squash.State = app.StatePaused
			} else if h.squash.State == app.StatePaused {
				h.squash.State = app.StatePlaying
			}

		case termbox.KeyArrowUp:
			if h.squash.State == app.StatePlaying {
				newY := h.squash.PaddleY - PaddleSpeed
				h.squash.SetPaddlePosition(newY)
			}

		case termbox.KeyArrowDown:
			if h.squash.State == app.StatePlaying {
				newY := h.squash.PaddleY + PaddleSpeed
				h.squash.SetPaddlePosition(newY)
			}

		case termbox.KeyEsc:
			return ErrQuit

		default:
			if ev.Ch == 'q' || ev.Ch == 'Q' {
				return ErrQuit
			}
		}
	}

	return nil
}
