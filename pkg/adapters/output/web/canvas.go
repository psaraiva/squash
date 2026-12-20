//go:build js && wasm

package web

import (
	"strconv"
	"syscall/js"

	"github.com/psaraiva/squash/internal/app"
)

var textFont = strconv.FormatFloat(app.TextSize, 'f', -1, 64) + "px Arial"

type Canvas struct {
	ctx      JSContext
	viewport app.Viewport
}

func NewRenderer(viewport app.Viewport) *Canvas {
	doc := js.Global().Get("document")
	canvasElement := doc.Call("getElementById", "gameCanvas")
	return NewCanvas(canvasElement, viewport)
}

func NewCanvas(canvasElement js.Value, viewport app.Viewport) *Canvas {
	ctx := canvasElement.Call("getContext", "2d")
	return &Canvas{
		ctx:      NewJSContext(ctx),
		viewport: viewport,
	}
}

func (c *Canvas) Clear() {
	v := c.viewport

	// Reaplicada a cada frame: o navegador pode perder e restaurar o contexto.
	c.ctx.Call("setTransform", v.Scale, 0, 0, v.Scale, 0, 0)
	c.ctx.Set("fillStyle", "black")
	c.ctx.Call("fillRect", 0, 0, v.Width/v.Scale, v.Height/v.Scale)
}

func (c *Canvas) DrawBall(x, y, size float64) {
	c.ctx.Set("fillStyle", "white")
	c.ctx.Call("fillRect", x, y, size, size)
}

func (c *Canvas) DrawLine(x, y, length, thickness float64) {
	c.ctx.Set("fillStyle", "white")
	c.ctx.Call("fillRect", x, y, length, thickness)
}

func (c *Canvas) DrawPaddle(x, y, w, h float64) {
	c.ctx.Set("fillStyle", "white")
	c.ctx.Call("fillRect", x, y, w, h)
}

func (c *Canvas) DrawText(text string, x, y float64) {
	c.ctx.Set("fillStyle", "white")
	c.ctx.Set("font", textFont)
	c.ctx.Call("fillText", text, x, y)
}

func (c *Canvas) DrawDebugText(text string, x, y float64) {
	c.ctx.Set("font", "12px monospace")
	c.ctx.Set("fillStyle", "#FFFF00")
	c.ctx.Call("fillText", text, x, y)
}

func (c *Canvas) MeasureText(text string) float64 {
	metrics := c.ctx.Call("measureText", text)
	return metrics.Get("width").Float()
}
