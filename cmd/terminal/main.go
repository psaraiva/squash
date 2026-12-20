//go:build terminal

package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/nsf/termbox-go"
	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
	inputTerminal "github.com/psaraiva/squash/pkg/adapters/input/terminal"
	outputTerminal "github.com/psaraiva/squash/pkg/adapters/output/terminal"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "squash:", err)
		os.Exit(1)
	}

	fmt.Println("Thanks for playing!")
}

func run() error {
	var loader ports.ConfigProvider = inputTerminal.NewConfigLoader()
	cfg := loader.Load()
	cfg.ProcessParams()
	cfg.DeltaTime = 1.0 / float64(cfg.Fps)

	squash := app.NewSquash(app.FieldWidth, app.FieldHeight, cfg)

	renderer, err := outputTerminal.NewTerminalRenderer()
	if err != nil {
		return err
	}
	defer renderer.Close()

	if err := checkTerminalSize(); err != nil {
		return err
	}

	input := inputTerminal.NewInputHandler(squash, cfg)
	events := make(chan termbox.Event, 16)
	go inputTerminal.PollEvents(events)

	ticker := time.NewTicker(time.Duration(cfg.DeltaTime * float64(time.Second)))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			squash.Update()
			inputTerminal.PaintGame(renderer, squash)
			renderer.Render()

		case ev := <-events:
			if err := input.HandleEvent(ev); err != nil {
				if errors.Is(err, inputTerminal.ErrQuit) {
					return nil
				}
				return err
			}
		}
	}
}

// O tamanho é verificado uma única vez, na abertura, como na versão web.
func checkTerminalSize() error {
	needW, needH := outputTerminal.Cols+2, outputTerminal.Rows
	w, h := termbox.Size()
	if w < needW || h < needH {
		return fmt.Errorf("terminal too small: %dx%d, need at least %dx%d", w, h, needW, needH)
	}

	return nil
}
