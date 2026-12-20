package app

import (
	"errors"
	"math"
)

var (
	ErrAreaInvalid  = errors.New("available area is invalid")
	ErrAreaTooSmall = errors.New("available area is too small")
)

// Viewport guarda como a tela lógica é exibida na área disponível.
// É calculado uma única vez, na criação do jogo.
type Viewport struct {
	Scale         float64
	Width, Height float64 // tamanho do jogo, em pixels
}

// NewViewport calcula o maior tamanho que cabe na área sem distorcer.
func NewViewport(areaW, areaH float64) (Viewport, error) {
	if !isFinite(areaW) || !isFinite(areaH) {
		return Viewport{}, ErrAreaInvalid
	}

	// Com a área inteira, o arredondamento abaixo nunca a ultrapassa.
	areaW, areaH = math.Floor(areaW), math.Floor(areaH)
	if areaW < MinAreaWidth || areaH < MinAreaHeight {
		return Viewport{}, ErrAreaTooSmall
	}

	scale := min(areaW/ScreenWidth, areaH/ScreenHeight)

	return Viewport{
		Scale:  scale,
		Width:  math.Round(ScreenWidth * scale),
		Height: math.Round(ScreenHeight * scale),
	}, nil
}

// ToLogicalX converte um X medido a partir da borda esquerda do jogo.
func (v Viewport) ToLogicalX(x float64) float64 {
	return x / v.Scale
}

func isFinite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}
