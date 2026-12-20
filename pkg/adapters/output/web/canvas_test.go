//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
)

// mockCall represents an expected method call
type mockCall struct {
	method string
	args   []interface{}
}

// mockJSContext is a test-specific mock implementation of JSContext interface
type mockJSContext struct {
	setCalls      []mockCall
	callCalls     []mockCall
	getCalls      []mockCall
	floatReturn   float64
	returnContext JSContext
	t             *testing.T
}

func newMockJSContext(t *testing.T) *mockJSContext {
	return &mockJSContext{
		setCalls:      make([]mockCall, 0),
		callCalls:     make([]mockCall, 0),
		getCalls:      make([]mockCall, 0),
		returnContext: nil,
		t:             t,
	}
}

func (m *mockJSContext) expectSet(key string, value interface{}) *mockJSContext {
	m.setCalls = append(m.setCalls, mockCall{method: "Set", args: []interface{}{key, value}})
	return m
}

func (m *mockJSContext) expectCall(method string, args ...interface{}) *mockJSContext {
	m.callCalls = append(m.callCalls, mockCall{method: "Call", args: append([]interface{}{method}, args...)})
	return m
}

func (m *mockJSContext) expectGet(key string) *mockJSContext {
	m.getCalls = append(m.getCalls, mockCall{method: "Get", args: []interface{}{key}})
	return m
}

func (m *mockJSContext) withFloatReturn(value float64) *mockJSContext {
	m.floatReturn = value
	return m
}

func (m *mockJSContext) withReturnContext(ctx JSContext) *mockJSContext {
	m.returnContext = ctx
	return m
}

func (m *mockJSContext) Set(key string, value interface{}) {
	if len(m.setCalls) == 0 {
		m.t.Errorf("Unexpected Set call: Set(%v, %v)", key, value)
		return
	}
	expected := m.setCalls[0]
	m.setCalls = m.setCalls[1:]

	if expected.args[0] != key || expected.args[1] != value {
		m.t.Errorf("Set() args = (%v, %v), want (%v, %v)", key, value, expected.args[0], expected.args[1])
	}
}

func (m *mockJSContext) Call(method string, args ...interface{}) JSContext {
	if len(m.callCalls) == 0 {
		m.t.Errorf("Unexpected Call: Call(%v, %v)", method, args)
		return m
	}
	expected := m.callCalls[0]
	m.callCalls = m.callCalls[1:]

	if got := append([]interface{}{method}, args...); !equalArgs(got, expected.args) {
		m.t.Errorf("Call() args = %v, want %v", got, expected.args)
	}

	if m.returnContext != nil {
		return m.returnContext
	}
	return m
}

func equalArgs(got, want []interface{}) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func (m *mockJSContext) Get(key string) JSContext {
	if len(m.getCalls) == 0 {
		m.t.Errorf("Unexpected Get call: Get(%v)", key)
		return m
	}
	expected := m.getCalls[0]
	m.getCalls = m.getCalls[1:]

	if expected.args[0] != key {
		m.t.Errorf("Get() key = %v, want %v", key, expected.args[0])
	}

	if m.returnContext != nil {
		return m.returnContext
	}
	return m
}

func (m *mockJSContext) Float() float64 {
	return m.floatReturn
}

func (m *mockJSContext) verify() {
	if len(m.setCalls) > 0 {
		m.t.Errorf("Expected Set calls not made: %v", m.setCalls)
	}
	if len(m.callCalls) > 0 {
		m.t.Errorf("Expected Call calls not made: %v", m.callCalls)
	}
	if len(m.getCalls) > 0 {
		m.t.Errorf("Expected Get calls not made: %v", m.getCalls)
	}
}

func TestNewCanvas(t *testing.T) {
	ctx := js.Global().Get("Object").New()
	ctx.Set("id", "fake-context")

	var gotContextType string
	getContext := js.FuncOf(func(this js.Value, args []js.Value) any {
		gotContextType = args[0].String()
		return ctx
	})
	defer getContext.Release()

	element := js.Global().Get("Object").New()
	element.Set("getContext", getContext)
	viewport := app.Viewport{Scale: 0.855, Width: 513, Height: 684}

	canvas := NewCanvas(element, viewport)

	if gotContextType != "2d" {
		t.Errorf("NewCanvas() context type = %q, want %q", gotContextType, "2d")
	}
	if canvas.viewport != viewport {
		t.Errorf("NewCanvas() viewport = %v, want %v", canvas.viewport, viewport)
	}
	real, ok := canvas.ctx.(*RealJSContext)
	if !ok || !real.value.Equal(ctx) {
		t.Errorf("NewCanvas() does not use the context returned by the element")
	}
}

func TestCanvasClear(t *testing.T) {
	tests := []struct {
		name     string
		viewport app.Viewport
		wantW    float64
		wantH    float64
	}{
		{"Original size", app.Viewport{Scale: 1, Width: 600, Height: 800}, 600, 800},
		{"Half size", app.Viewport{Scale: 0.5, Width: 300, Height: 400}, 600, 800},
		{"Rounded up height", app.Viewport{Scale: 2, Width: 1200, Height: 1601}, 600, 800.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCtx := newMockJSContext(t)
			mockCtx.expectCall("setTransform", tt.viewport.Scale, 0, 0, tt.viewport.Scale, 0, 0)
			mockCtx.expectSet("fillStyle", "black")
			mockCtx.expectCall("fillRect", 0, 0, tt.wantW, tt.wantH)

			canvas := &Canvas{ctx: mockCtx, viewport: tt.viewport}

			canvas.Clear()

			mockCtx.verify()
		})
	}
}

func TestCanvasDrawLine(t *testing.T) {
	mockCtx := newMockJSContext(t)
	mockCtx.expectSet("fillStyle", "white")
	mockCtx.expectCall("fillRect", 0.0, 48.0, 600.0, 2.0)

	canvas := &Canvas{ctx: mockCtx}

	canvas.DrawLine(0, 48, 600, 2)

	mockCtx.verify()
}

func TestCanvasDrawBall(t *testing.T) {
	tests := []struct {
		name string
		x    float64
		y    float64
		size float64
	}{
		{
			name: "Ball at origin",
			x:    0.0,
			y:    0.0,
			size: 10.0,
		},
		{
			name: "Ball at center",
			x:    400.0,
			y:    300.0,
			size: 15.0,
		},
		{
			name: "Ball with large size",
			x:    100.0,
			y:    100.0,
			size: 20.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCtx := newMockJSContext(t)
			mockCtx.expectSet("fillStyle", "white")
			mockCtx.expectCall("fillRect", tt.x, tt.y, tt.size, tt.size)

			canvas := &Canvas{
				ctx: mockCtx,
			}

			canvas.DrawBall(tt.x, tt.y, tt.size)

			mockCtx.verify()
		})
	}
}

func TestCanvasDrawPaddle(t *testing.T) {
	tests := []struct {
		name string
		x    float64
		y    float64
		w    float64
		h    float64
	}{
		{
			name: "Standard paddle",
			x:    10.0,
			y:    270.0,
			w:    10.0,
			h:    60.0,
		},
		{
			name: "Wide paddle",
			x:    5.0,
			y:    250.0,
			w:    15.0,
			h:    80.0,
		},
		{
			name: "Tall paddle",
			x:    10.0,
			y:    200.0,
			w:    8.0,
			h:    100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCtx := newMockJSContext(t)
			mockCtx.expectSet("fillStyle", "white")
			mockCtx.expectCall("fillRect", tt.x, tt.y, tt.w, tt.h)

			canvas := &Canvas{
				ctx: mockCtx,
			}

			canvas.DrawPaddle(tt.x, tt.y, tt.w, tt.h)

			mockCtx.verify()
		})
	}
}

func TestCanvasDrawText(t *testing.T) {
	tests := []struct {
		name string
		text string
		x    float64
		y    float64
	}{
		{
			name: "Score text",
			text: "Score: 100",
			x:    30.0,
			y:    30.0,
		},
		{
			name: "Lives text",
			text: "Lives: 3",
			x:    680.0,
			y:    30.0,
		},
		{
			name: "Game over text",
			text: "GAME OVER",
			x:    300.0,
			y:    300.0,
		},
		{
			name: "Empty text",
			text: "",
			x:    100.0,
			y:    100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCtx := newMockJSContext(t)
			mockCtx.expectSet("fillStyle", "white")
			mockCtx.expectSet("font", "20px Arial")
			mockCtx.expectCall("fillText", tt.text, tt.x, tt.y)

			canvas := &Canvas{
				ctx: mockCtx,
			}

			canvas.DrawText(tt.text, tt.x, tt.y)

			mockCtx.verify()
		})
	}
}

func TestCanvasDrawDebugText(t *testing.T) {
	tests := []struct {
		name string
		text string
		x    float64
		y    float64
	}{
		{
			name: "FPS debug info",
			text: "FPS: 60",
			x:    10.0,
			y:    80.0,
		},
		{
			name: "Level debug info",
			text: "Level: 5",
			x:    10.0,
			y:    95.0,
		},
		{
			name: "Position debug info",
			text: "Position: [400.0, 300.0]",
			x:    10.0,
			y:    110.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCtx := newMockJSContext(t)
			mockCtx.expectSet("font", "12px monospace")
			mockCtx.expectSet("fillStyle", "#FFFF00")
			mockCtx.expectCall("fillText", tt.text, tt.x, tt.y)

			canvas := &Canvas{
				ctx: mockCtx,
			}

			canvas.DrawDebugText(tt.text, tt.x, tt.y)

			mockCtx.verify()
		})
	}
}

func TestCanvasMeasureText(t *testing.T) {
	tests := []struct {
		name          string
		text          string
		expectedWidth float64
	}{
		{
			name:          "Short text",
			text:          "Hi",
			expectedWidth: 50.0,
		},
		{
			name:          "Medium text",
			text:          "Score: 100",
			expectedWidth: 120.0,
		},
		{
			name:          "Long text",
			text:          "GAME OVER - Press SPACE",
			expectedWidth: 250.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockMetrics := newMockJSContext(t)
			mockMetrics.expectGet("width")
			mockMetrics.withFloatReturn(tt.expectedWidth)

			mockCtx := newMockJSContext(t)
			mockCtx.expectCall("measureText", tt.text)
			mockCtx.withReturnContext(mockMetrics)

			canvas := &Canvas{
				ctx: mockCtx,
			}

			width := canvas.MeasureText(tt.text)

			if width != tt.expectedWidth {
				t.Errorf("MeasureText() = %v, want %v", width, tt.expectedWidth)
			}

			mockCtx.verify()
			mockMetrics.verify()
		})
	}
}

func TestCanvasImplementsRenderer(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "Canvas implements Renderer interface",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var _ ports.Renderer = (*Canvas)(nil)
		})
	}
}
