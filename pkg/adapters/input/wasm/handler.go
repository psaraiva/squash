//go:build js && wasm

package wasm

import (
	"syscall/js"

	"github.com/psaraiva/squash/internal/app"
)

func SetupMouseHandlers(squash *app.Squash, canvas js.Value, cfg app.Config, viewport app.Viewport) {
	doc := js.Global().Get("document")

	// Reset/Start
	canvas.Call("addEventListener", "mousedown", js.FuncOf(func(this js.Value, args []js.Value) any {
		button := args[0].Get("button").Int()

		// left button
		if button == 0 && (squash.State == app.StateMenu || squash.State == app.StateGameOver) {
			squash.Reset(cfg)
			squash.State = app.StatePlaying
		}

		args[0].Call("preventDefault")
		return nil
	}))

	// Pause/Resume, also with the cursor outside the canvas
	doc.Call("addEventListener", "contextmenu", js.FuncOf(func(this js.Value, args []js.Value) any {
		switch squash.State {
		case app.StatePlaying:
			squash.State = app.StatePaused
		case app.StatePaused:
			squash.State = app.StatePlaying
		default:
			return nil // keeps the browser menu outside the match
		}

		args[0].Call("preventDefault")
		return nil
	}))

	// Heard on the document, so the paddle reaches both edges
	doc.Call("addEventListener", "mousemove", js.FuncOf(func(this js.Value, args []js.Value) any {
		if squash.State != app.StatePlaying {
			return nil
		}

		rect := canvas.Call("getBoundingClientRect")
		border := canvas.Get("clientLeft").Float()
		x := args[0].Get("clientX").Float() - rect.Get("left").Float() - border
		squash.CalcMovePaddle(viewport.ToLogicalX(x))
		return nil
	}))
}
