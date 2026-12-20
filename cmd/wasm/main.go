//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"
	"time"

	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
	inputwasm "github.com/psaraiva/squash/pkg/adapters/input/wasm"
	inputweb "github.com/psaraiva/squash/pkg/adapters/input/web"
	outputweb "github.com/psaraiva/squash/pkg/adapters/output/web"
)

func main() {
	doc := js.Global().Get("document")
	canvasElement := doc.Call("getElementById", "gameCanvas")
	if canvasElement.IsNull() {
		panic("Canvas não encontrado")
	}

	viewport, err := loadViewport()
	if err != nil {
		println("squash:", err.Error())
		showElement(doc, messageID(err), "flex")
		return
	}

	canvasElement.Set("width", viewport.Width)
	canvasElement.Set("height", viewport.Height)
	showElement(doc, "gameCanvas", "block")

	var loader ports.ConfigProvider = inputwasm.NewConfigLoader()
	cfg := loader.Load()
	cfg.ProcessParams()

	deltaTime := getDeltaTime(cfg.Fps)
	cfg.DeltaTime = float64(deltaTime) / 1000.0

	squash := app.NewSquash(app.FieldWidth, app.FieldHeight, cfg)
	inputwasm.SetupMouseHandlers(squash, canvasElement, cfg, viewport)

	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Duration(deltaTime) * time.Millisecond)
		defer ticker.Stop()

		var renderer ports.Renderer = outputweb.NewRenderer(viewport)
		for range ticker.C {
			squash.Update()
			inputweb.PaintGame(renderer, squash)
		}
	}()
	<-done
}

// loadViewport é chamada uma única vez: o jogo mantém o tamanho inicial.
func loadViewport() (app.Viewport, error) {
	areaW, areaH, err := inputwasm.LoadArea()
	if err != nil {
		return app.Viewport{}, err
	}

	return app.NewViewport(areaW, areaH)
}

func messageID(err error) string {
	if errors.Is(err, app.ErrAreaTooSmall) {
		return "errorMessage"
	}

	return "failureMessage"
}

func showElement(doc js.Value, id, display string) {
	doc.Call("getElementById", id).Get("style").Set("display", display)
}

func getDeltaTime(fps int) int {
	deltaTime := 33 // 30 fps
	if fps == 60 {
		deltaTime = 16
	}

	return deltaTime
}
