//go:build terminal

package terminal

import (
	"errors"

	"github.com/nsf/termbox-go"
	"github.com/psaraiva/squash/internal/app"
)

var ErrQuit = errors.New("quit game")

// Distância lógica percorrida pela raquete a cada tecla.
const PaddleSpeed = 30.0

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

// PollEvents lê o teclado e entrega os eventos no canal, sem tocar no jogo:
// o estado só é alterado por HandleEvent, na goroutine do loop principal.
func PollEvents(events chan<- termbox.Event) {
	for {
		events <- termbox.PollEvent()
	}
}

func (h *InputHandler) HandleEvent(ev termbox.Event) error {
	if ev.Type == termbox.EventError {
		return ev.Err
	}

	if ev.Type != termbox.EventKey {
		return nil
	}

	switch ev.Key {
	case termbox.KeyEnter:
		if h.squash.State == app.StateMenu || h.squash.State == app.StateGameOver {
			h.squash.Reset(h.cfg)
			h.squash.State = app.StatePlaying
		}

	case termbox.KeySpace:
		switch h.squash.State {
		case app.StatePlaying:
			h.squash.State = app.StatePaused
		case app.StatePaused:
			h.squash.State = app.StatePlaying
		}

	case termbox.KeyArrowLeft:
		h.movePaddle(-PaddleSpeed)

	case termbox.KeyArrowRight:
		h.movePaddle(PaddleSpeed)

	case termbox.KeyEsc:
		return ErrQuit

	default:
		if ev.Ch == 'q' || ev.Ch == 'Q' {
			return ErrQuit
		}
	}

	return nil
}

func (h *InputHandler) movePaddle(delta float64) {
	if h.squash.State != app.StatePlaying {
		return
	}

	h.squash.SetPaddlePosition(h.squash.PaddleX + delta)
}
