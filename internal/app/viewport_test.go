package app

import (
	"errors"
	"math"
	"testing"
)

const epsilon = 1e-9

func TestNewViewport(t *testing.T) {
	tests := []struct {
		name         string
		areaW, areaH float64
		want         Viewport
	}{
		{"Same as logical screen", 600, 800, Viewport{Scale: 1, Width: 600, Height: 800}},
		{"Minimum area", 360, 480, Viewport{Scale: 0.6, Width: 360, Height: 480}},
		{"Fractional area", 360.6, 800, Viewport{Scale: 0.6, Width: 360, Height: 480}},
		{"Wide 1280x720 window", 1216, 684, Viewport{Scale: 0.855, Width: 513, Height: 684}},
		{"Wide 1920x1080 window", 1824, 1026, Viewport{Scale: 1.2825, Width: 770, Height: 1026}},
		{"Tall area", 1080, 2400, Viewport{Scale: 1.8, Width: 1080, Height: 1440}},
		{"Tall area with repeating scale", 1600, 2560, Viewport{Scale: 1600.0 / 600.0, Width: 1600, Height: 2133}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewViewport(tt.areaW, tt.areaH)
			if err != nil {
				t.Fatalf("NewViewport() error = %v, want nil", err)
			}
			if math.Abs(got.Scale-tt.want.Scale) > epsilon {
				t.Errorf("NewViewport() Scale = %v, want %v", got.Scale, tt.want.Scale)
			}
			if got.Width != tt.want.Width || got.Height != tt.want.Height {
				t.Errorf("NewViewport() size = %vx%v, want %vx%v", got.Width, got.Height, tt.want.Width, tt.want.Height)
			}
		})
	}
}

func TestNewViewport_Rejected(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	tests := []struct {
		name         string
		areaW, areaH float64
		want         error
	}{
		{"Width below minimum", 359, 480, ErrAreaTooSmall},
		{"Fractional width below minimum", 359.9, 480, ErrAreaTooSmall},
		{"Height below minimum", 360, 479, ErrAreaTooSmall},
		{"Empty area", 0, 0, ErrAreaTooSmall},
		{"Negative area", -600, -800, ErrAreaTooSmall},
		{"NaN width", nan, 800, ErrAreaInvalid},
		{"NaN height", 600, nan, ErrAreaInvalid},
		{"Infinite width", inf, 800, ErrAreaInvalid},
		{"Infinite height", 600, inf, ErrAreaInvalid},
		{"Negative infinite width", -inf, 800, ErrAreaInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewViewport(tt.areaW, tt.areaH)
			if !errors.Is(err, tt.want) {
				t.Errorf("NewViewport() error = %v, want %v", err, tt.want)
			}
			if got != (Viewport{}) {
				t.Errorf("NewViewport() = %v, want empty Viewport", got)
			}
		})
	}
}

// Percorre as áreas aceitas, inclusive fracionárias.
func TestNewViewport_AcceptedAreas(t *testing.T) {
	for w := MinAreaWidth; w <= 4000; w += 36.7 {
		for h := MinAreaHeight; h <= 4000; h += 41.3 {
			v, err := NewViewport(w, h)
			if err != nil {
				t.Fatalf("NewViewport(%v, %v) error = %v", w, h, err)
			}
			if v.Width > w || v.Height > h {
				t.Errorf("NewViewport(%v, %v) size = %vx%v exceeds the area", w, h, v.Width, v.Height)
			}
			if v.Width < math.Floor(w) && v.Height < math.Floor(h) {
				t.Errorf("NewViewport(%v, %v) size = %vx%v does not fill any side", w, h, v.Width, v.Height)
			}
			if PaddleWidth*v.Scale < MinPaddleWidth-epsilon {
				t.Errorf("NewViewport(%v, %v) paddle too small: %v", w, h, PaddleWidth*v.Scale)
			}
			if BallBaseSize*v.Scale < MinBallSize-epsilon {
				t.Errorf("NewViewport(%v, %v) ball too small: %v", w, h, BallBaseSize*v.Scale)
			}
			if TextSize*v.Scale < MinTextSize-epsilon {
				t.Errorf("NewViewport(%v, %v) text too small: %v", w, h, TextSize*v.Scale)
			}
		}
	}
}

func TestViewportToLogicalX(t *testing.T) {
	for _, area := range [][2]float64{{360, 480}, {600, 800}, {1824, 1026}, {1600, 2560}} {
		v, err := NewViewport(area[0], area[1])
		if err != nil {
			t.Fatalf("NewViewport() error = %v", err)
		}

		// O canvas tem largura inteira: a borda pode diferir em até meio pixel.
		tolerance := 0.5/v.Scale + epsilon
		for _, tt := range []struct{ x, want float64 }{
			{0, 0},
			{v.Width / 2, ScreenWidth / 2},
			{v.Width, ScreenWidth},
		} {
			if got := v.ToLogicalX(tt.x); math.Abs(got-tt.want) > tolerance {
				t.Errorf("area %v: ToLogicalX(%v) = %v, want %v", area, tt.x, got, tt.want)
			}
		}
	}
}
