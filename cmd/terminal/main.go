//go:build terminal

package main

import (
	"fmt"
	"log"
	"time"

	"github.com/psaraiva/squash/internal/app"
	inputTerminal "github.com/psaraiva/squash/pkg/adapters/input/terminal"
	outputTerminal "github.com/psaraiva/squash/pkg/adapters/output/terminal"
)

const (
	GameWidth  = 800.0
	GameHeight = 600.0

	TerminalWidth  = 80
	TerminalHeight = 30
)

func main() {
	configLoader := inputTerminal.NewConfigLoader()
	cfg := configLoader.Load()
	cfg.ProcessParams()

	cfg.DeltaTime = 1.0 / float64(cfg.Fps)

	squash := app.NewSquash(GameWidth, GameHeight, cfg)
	renderer := outputTerminal.NewTerminalRenderer(TerminalWidth, TerminalHeight)
	defer renderer.Close()
	
	inputHandler := inputTerminal.NewInputHandler(squash, cfg)

	printSplashScreen()
	time.Sleep(3 * time.Second)

	ticker := time.NewTicker(time.Duration(cfg.DeltaTime * float64(time.Second)))
	defer ticker.Stop()

	inputChan := make(chan error, 1)
	go func() {
		for {
			if err := inputHandler.ProcessInput(); err != nil {
				inputChan <- err
				return
			}
		}
	}()

	running := true
	for running {
		select {
		case <-ticker.C:
			squash.Update()
			inputTerminal.PaintGame(renderer, squash)
			renderer.Render()
		case err := <-inputChan:
			if err == inputTerminal.ErrQuit {
				running = false
			} else {
				log.Printf("Input error: %v", err)
			}
		}
	}

	fmt.Println("\n\nThanks for playing!")
}

func printSplashScreen() {
	fmt.Println("=== SQUASH - Terminal Version ===")
	fmt.Println("Controls:")
	fmt.Println("  ENTER - Start/Restart")
	fmt.Println("  SPACE - Pause/Resume")
	fmt.Println("  ↑ - Move paddle up")
	fmt.Println("  ↓ - Move paddle down")
	fmt.Println("  ESC or Q - Quit")
	fmt.Println("\nWaiting to begin...")
}
