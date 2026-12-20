package app

import "math"

// Maior distância percorrida pela bola em cada passo do Update. A colisão
// com a raquete cobre a altura da raquete somada à da bola (20 px): com
// passos de até 10 px, a bola não a atravessa.
const maxStepDistance = 10.0

func (p *Squash) Update() {
	if p.State != StatePlaying {
		return
	}

	p.calcNextLevel()

	steps := calcSteps(p.BallDX, p.BallDY, p.DeltaTime)
	stepTime := p.DeltaTime / float64(steps)
	for range steps {
		p.calcMoveBall(stepTime)
		p.calcCollisionWithWalls()
		p.calcCollisionPaddle()
		if p.calcLostLive() {
			return
		}
	}
}

// calcSteps divide o frame para que a bola não ande mais que
// maxStepDistance em nenhum eixo por passo.
func calcSteps(ballDX, ballDY, deltaTime float64) int {
	distance := max(math.Abs(ballDX), math.Abs(ballDY)) * deltaTime
	return max(1, int(math.Ceil(distance/maxStepDistance)))
}

func (p *Squash) CalcMovePaddle(axisX float64) {
	if p.State != StatePlaying {
		return
	}

	p.SetPaddlePosition(axisX - (p.PaddleW / 2))
}

func (p *Squash) SetPaddlePosition(x float64) {
	if x < 0 {
		p.PaddleX = 0
	} else if x > p.Width-p.PaddleW {
		p.PaddleX = p.Width - p.PaddleW
	} else {
		p.PaddleX = x
	}
}

func (p *Squash) calcCollisionWithWalls() {
	// Left and Right walls
	if p.BallX <= 0 {
		p.BallDX = -p.BallDX
		p.BallX = 0
	} else if p.BallX >= p.Width-p.BallSize {
		p.BallDX = -p.BallDX
		p.BallX = p.Width - p.BallSize - 1
	}

	// Top wall
	if p.BallY <= 0 {
		p.BallDY = -p.BallDY
		p.BallY = 0
	}
}

func (p *Squash) calcCollisionPaddle() {
	if p.BallY+p.BallSize >= p.PaddleY && p.BallY <= p.PaddleY+p.PaddleH {
		if p.BallX+p.BallSize >= p.PaddleX && p.BallX <= p.PaddleX+p.PaddleW {
			p.BallDY = -p.BallDY
			p.BallY = p.PaddleY - p.BallSize - 1
			p.Score += PointsPerCollision
		}
	}
}

// calcLostLive informa se uma vida foi perdida.
func (p *Squash) calcLostLive() bool {
	if p.BallY < p.Height {
		return false
	}

	p.Lives--
	if p.Lives <= 0 {
		p.State = StateGameOver
	} else {
		p.respawnBall()
	}
	return true
}

func (p *Squash) calcNextLevel() {
	currentLevel := p.Score / PointsPerLevel
	if currentLevel > p.LastLevel {

		p.LastLevel = currentLevel
		increment := BaseSpeedBall * p.SpeedIncrement

		if p.BallDX > 0 {
			p.BallDX += increment
		} else {
			p.BallDX -= increment
		}

		if p.BallDY > 0 {
			p.BallDY += increment
		} else {
			p.BallDY -= increment
		}
	}
}

func (p *Squash) calcMoveBall(stepTime float64) {
	p.BallX += p.BallDX * stepTime
	p.BallY += p.BallDY * stepTime
}
