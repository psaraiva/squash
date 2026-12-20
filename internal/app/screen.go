package app

// Medidas lógicas do jogo. Não dependem do tamanho real da tela.
const (
	FieldWidth   = 600.0
	FieldHeight  = 750.0
	HUDHeight    = 50.0
	ScreenWidth  = FieldWidth
	ScreenHeight = FieldHeight + HUDHeight

	PaddleWidth  = 60.0
	PaddleHeight = 10.0
	BallBaseSize = 10.0
	TextSize     = 20.0
)

// Menores tamanhos aceitos na tela, em px de CSS.
const (
	MinPaddleWidth = 36.0
	MinBallSize    = 6.0
	MinTextSize    = 12.0

	// A menor escala é a que respeita os três mínimos.
	MinScale = max(
		MinPaddleWidth/PaddleWidth,
		MinBallSize/BallBaseSize,
		MinTextSize/TextSize,
	)

	MinAreaWidth  = ScreenWidth * MinScale
	MinAreaHeight = ScreenHeight * MinScale
)
