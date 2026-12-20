package app

import (
	"fmt"
	"testing"
)

func TestSquashUpdate(t *testing.T) {
	tests := []struct {
		name  string
		state GameState
	}{
		{
			name:  "Update when playing",
			state: StatePlaying,
		},
		{
			name:  "Update when in menu - should not update",
			state: StateMenu,
		},
		{
			name:  "Update when paused - should not update",
			state: StatePaused,
		},
		{
			name:  "Update when game over - should not update",
			state: StateGameOver,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				Debug:          false,
				Fps:            60,
				DeltaTime:      0.016,
				InitialLives:   3,
				InitialLevel:   0,
				SpeedIncrement: 0.5,
				BallScale:      0.5,
			}
			game := NewSquash(800, 600, cfg)
			game.State = tt.state

			initialBallX := game.BallX
			initialBallY := game.BallY

			game.Update()

			if tt.state == StatePlaying {
				// When playing, ball should move
				if game.BallX == initialBallX && game.BallY == initialBallY {
					t.Errorf("Update() ball should have moved when state is %v", tt.state)
				}
			} else {
				// When not playing, ball should not move
				if game.BallX != initialBallX || game.BallY != initialBallY {
					t.Errorf("Update() ball should not have moved when state is %v", tt.state)
				}
			}
		})
	}
}

func newTestSquash() *Squash {
	return NewSquash(800, 600, Config{
		Fps:            60,
		DeltaTime:      0.016,
		InitialLives:   3,
		SpeedIncrement: 0.5,
		BallScale:      0.5,
	})
}

func TestCalcMovePaddle(t *testing.T) {
	tests := []struct {
		name        string
		axisX       float64
		state       GameState
		wantPaddleX float64
	}{
		{"Move paddle", 300, StatePlaying, 270}, // 300 - (60/2)
		{"Move paddle to left boundary", 0, StatePlaying, 0},
		{"Move paddle beyond left - should clamp", -50, StatePlaying, 0},
		{"Move paddle to right boundary", 800, StatePlaying, 740}, // 800 - 60
		{"Move paddle beyond right - should clamp", 850, StatePlaying, 740},
		{"Move paddle when in menu - should not move", 100, StateMenu, 370},
		{"Move paddle when paused - should not move", 100, StatePaused, 370},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()
			game.State = tt.state
			wantY := game.PaddleY

			game.CalcMovePaddle(tt.axisX)

			if game.PaddleX != tt.wantPaddleX {
				t.Errorf("CalcMovePaddle() PaddleX = %v, want %v", game.PaddleX, tt.wantPaddleX)
			}
			if game.PaddleY != wantY {
				t.Errorf("CalcMovePaddle() PaddleY = %v, want %v", game.PaddleY, wantY)
			}
		})
	}
}

func TestSetPaddlePosition(t *testing.T) {
	tests := []struct {
		name        string
		posX        float64
		wantPaddleX float64
	}{
		{"Set paddle to arbitrary valid position", 150, 150},
		{"Set paddle to left", 0, 0},
		{"Set paddle beyond left - should clamp", -50, 0},
		{"Set paddle to right", 740, 740},
		{"Set paddle beyond right - should clamp", 800, 740},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()

			game.SetPaddlePosition(tt.posX)

			if game.PaddleX != tt.wantPaddleX {
				t.Errorf("SetPaddlePosition() PaddleX = %v, want %v", game.PaddleX, tt.wantPaddleX)
			}
		})
	}
}

func TestCalcCollisionWithWalls_Top(t *testing.T) {
	tests := []struct {
		name       string
		ballY      float64
		ballDY     float64
		wantBallDY float64
		wantBallY  float64
	}{
		{"Collision at top", 0, -150, 150, 0},
		{"Collision beyond top - should reposition", -6.6, -150, 150, 0},
		{"No collision - middle", 300, 150, 150, 300},
		{"No collision - near top but not touching", 10, -150, -150, 10},
		{"No collision - there is no bottom wall", 590, 150, 150, 590},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()
			game.BallY = tt.ballY
			game.BallDY = tt.ballDY

			game.calcCollisionWithWalls()

			if game.BallDY != tt.wantBallDY {
				t.Errorf("calcCollisionWithWalls() BallDY = %v, want %v", game.BallDY, tt.wantBallDY)
			}
			if game.BallY != tt.wantBallY {
				t.Errorf("calcCollisionWithWalls() BallY = %v, want %v", game.BallY, tt.wantBallY)
			}
		})
	}
}

func TestCalcCollisionWithWalls_Left(t *testing.T) {
	tests := []struct {
		name       string
		ballX      float64
		ballDX     float64
		wantBallDX float64
		wantBallX  float64
	}{
		{"Collision at left wall", 0, -300, 300, 0},
		{"Collision beyond left wall - should reposition", -5, -300, 300, 0},
		{"No collision - near left but not touching", 5, -300, -300, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()
			game.BallX = tt.ballX
			game.BallDX = tt.ballDX

			game.calcCollisionWithWalls()

			if game.BallDX != tt.wantBallDX {
				t.Errorf("calcCollisionWithWalls() BallDX = %v, want %v", game.BallDX, tt.wantBallDX)
			}
			if game.BallX != tt.wantBallX {
				t.Errorf("calcCollisionWithWalls() BallX = %v, want %v", game.BallX, tt.wantBallX)
			}
		})
	}
}

// A bola não pode invadir a faixa de informações nem sair pelas laterais.
func TestUpdate_BallStaysInsideWalls(t *testing.T) {
	for _, level := range []int{0, 9, 50} {
		cfg := NewDefaultConfig()
		cfg.DeltaTime = 0.033
		cfg.InitialLevel = level
		game := NewSquash(FieldWidth, FieldHeight, cfg)

		for range 5000 {
			game.State = StatePlaying
			game.Lives = 3
			game.Update()
			if game.BallY < 0 || game.BallX < 0 || game.BallX > game.Width-game.BallSize {
				t.Fatalf("level %d: ball outside the field: [%v, %v]", level, game.BallX, game.BallY)
			}
		}
	}
}

func TestCalcCollisionWithWalls_Right(t *testing.T) {
	tests := []struct {
		name          string
		ballX         float64
		ballDX        float64
		wantBallDX    float64
		wantBallX     float64
		shouldReverse bool
	}{
		{
			name:          "Collision at right wall",
			ballX:         785.0, // 800 - 15 (ballSize)
			ballDX:        300.0,
			wantBallDX:    -300.0,
			wantBallX:     784.0, // 800 - 15 - 1
			shouldReverse: true,
		},
		{
			name:          "Collision beyond right wall",
			ballX:         790.0,
			ballDX:        300.0,
			wantBallDX:    -300.0,
			wantBallX:     784.0,
			shouldReverse: true,
		},
		{
			name:          "No collision - middle",
			ballX:         400.0,
			ballDX:        300.0,
			wantBallDX:    300.0,
			wantBallX:     400.0,
			shouldReverse: false,
		},
		{
			name:          "No collision - near right but not touching",
			ballX:         780.0,
			ballDX:        300.0,
			wantBallDX:    300.0,
			wantBallX:     780.0,
			shouldReverse: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				Debug:          false,
				Fps:            60,
				DeltaTime:      0.016,
				InitialLives:   3,
				InitialLevel:   0,
				SpeedIncrement: 0.5,
				BallScale:      0.5,
			}
			game := NewSquash(800, 600, cfg)
			game.BallX = tt.ballX
			game.BallDX = tt.ballDX

			game.calcCollisionWithWalls()

			if game.BallDX != tt.wantBallDX {
				t.Errorf("calcCollisionWithWalls() BallDX = %v, want %v", game.BallDX, tt.wantBallDX)
			}
			if game.BallX != tt.wantBallX {
				t.Errorf("calcCollisionWithWalls() BallX = %v, want %v", game.BallX, tt.wantBallX)
			}
		})
	}
}

func TestCalcCollisionPaddle(t *testing.T) {
	// Paddle at [270..330, 580..590], ball size 15
	tests := []struct {
		name          string
		ballX         float64
		ballY         float64
		initialScore  int
		shouldCollide bool
	}{
		{"Direct hit on paddle", 290, 570, 0, true},
		{"Hit paddle at left edge", 255, 570, 50, true},
		{"Hit paddle at right edge", 330, 570, 100, true},
		{"Hit paddle at top edge", 290, 565, 0, true},
		{"Hit paddle at bottom edge", 290, 590, 0, true},
		{"Miss paddle - too far left", 254, 570, 0, false},
		{"Miss paddle - too far right", 331, 570, 0, false},
		{"Miss paddle - above", 290, 564, 0, false},
		{"Miss paddle - below", 290, 591, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()
			game.PaddleX = 270
			game.BallX, game.BallY = tt.ballX, tt.ballY
			game.BallDX, game.BallDY = 300, 300
			game.Score = tt.initialScore

			wantDY, wantY, wantScore := 300.0, tt.ballY, tt.initialScore
			if tt.shouldCollide {
				wantDY, wantY, wantScore = -300.0, 564.0, tt.initialScore+PointsPerCollision
			}

			game.calcCollisionPaddle()

			if game.BallDY != wantDY {
				t.Errorf("calcCollisionPaddle() BallDY = %v, want %v", game.BallDY, wantDY)
			}
			if game.BallDX != 300 {
				t.Errorf("calcCollisionPaddle() BallDX = %v, want 300", game.BallDX)
			}
			if game.BallY != wantY {
				t.Errorf("calcCollisionPaddle() BallY = %v, want %v", game.BallY, wantY)
			}
			if game.Score != wantScore {
				t.Errorf("calcCollisionPaddle() Score = %v, want %v", game.Score, wantScore)
			}
		})
	}
}

func TestCalcLostLive(t *testing.T) {
	tests := []struct {
		name         string
		ballY        float64
		initialLives int
		wantLives    int
		wantState    GameState
		wantBallY    float64
		wantLost     bool
	}{
		{"Lost live with lives remaining", 620, 3, 2, StatePlaying, 300, true},
		{"Lost live exactly at the limit", 600, 2, 1, StatePlaying, 300, true},
		{"Lost last live - game over", 620, 1, 0, StateGameOver, 620, true},
		{"Ball not lost - still visible", 599, 3, 3, StatePlaying, 599, false},
		{"Ball not lost - at top", 0, 3, 3, StatePlaying, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()
			game.State = StatePlaying
			game.BallY = tt.ballY
			game.Lives = tt.initialLives

			lost := game.calcLostLive()

			if lost != tt.wantLost {
				t.Errorf("calcLostLive() = %v, want %v", lost, tt.wantLost)
			}

			if game.Lives != tt.wantLives {
				t.Errorf("calcLostLive() Lives = %v, want %v", game.Lives, tt.wantLives)
			}
			if game.State != tt.wantState {
				t.Errorf("calcLostLive() State = %v, want %v", game.State, tt.wantState)
			}
			if game.BallY != tt.wantBallY {
				t.Errorf("calcLostLive() BallY = %v, want %v", game.BallY, tt.wantBallY)
			}
		})
	}
}

func TestCalcNextLevel(t *testing.T) {
	tests := []struct {
		name           string
		score          int
		lastLevel      int
		ballDX         float64
		ballDY         float64
		speedIncrement float64
		wantLastLevel  int
		expectSpeedUp  bool
	}{
		{
			name:           "Reach level 1 from level 0",
			score:          100,
			lastLevel:      0,
			ballDX:         300.0,
			ballDY:         300.0,
			speedIncrement: 0.5,
			wantLastLevel:  1,
			expectSpeedUp:  true,
		},
		{
			name:           "Reach level 2 from level 1",
			score:          200,
			lastLevel:      1,
			ballDX:         450.0,
			ballDY:         -450.0,
			speedIncrement: 0.5,
			wantLastLevel:  2,
			expectSpeedUp:  true,
		},
		{
			name:           "Stay at same level - not enough score",
			score:          150,
			lastLevel:      1,
			ballDX:         450.0,
			ballDY:         450.0,
			speedIncrement: 0.5,
			wantLastLevel:  1,
			expectSpeedUp:  false,
		},
		{
			name:           "Reach level 5 from level 4",
			score:          500,
			lastLevel:      4,
			ballDX:         -750.0,
			ballDY:         750.0,
			speedIncrement: 0.5,
			wantLastLevel:  5,
			expectSpeedUp:  true,
		},
		{
			name:           "Level up with zero increment",
			score:          100,
			lastLevel:      0,
			ballDX:         300.0,
			ballDY:         300.0,
			speedIncrement: 0.0,
			wantLastLevel:  1,
			expectSpeedUp:  false,
		},
		{
			name:           "Multiple levels jump",
			score:          500,
			lastLevel:      0,
			ballDX:         300.0,
			ballDY:         -300.0,
			speedIncrement: 0.5,
			wantLastLevel:  5,
			expectSpeedUp:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				Debug:          false,
				Fps:            60,
				DeltaTime:      0.016,
				InitialLives:   3,
				InitialLevel:   0,
				SpeedIncrement: tt.speedIncrement,
				BallScale:      0.5,
			}
			game := NewSquash(800, 600, cfg)
			game.Score = tt.score
			game.LastLevel = tt.lastLevel
			game.BallDX = tt.ballDX
			game.BallDY = tt.ballDY

			oldBallDX := game.BallDX
			oldBallDY := game.BallDY

			game.calcNextLevel()

			if game.LastLevel != tt.wantLastLevel {
				t.Errorf("calcNextLevel() LastLevel = %v, want %v", game.LastLevel, tt.wantLastLevel)
			}

			if tt.expectSpeedUp && tt.speedIncrement > 0 {
				// Speed should increase
				if absFloat(game.BallDX) <= absFloat(oldBallDX) {
					t.Errorf("calcNextLevel() BallDX speed should have increased: old=%v, new=%v", absFloat(oldBallDX), absFloat(game.BallDX))
				}
				if absFloat(game.BallDY) <= absFloat(oldBallDY) {
					t.Errorf("calcNextLevel() BallDY speed should have increased: old=%v, new=%v", absFloat(oldBallDY), absFloat(game.BallDY))
				}

				// Direction should be preserved
				if (oldBallDX > 0) != (game.BallDX > 0) {
					t.Errorf("calcNextLevel() BallDX direction changed")
				}
				if (oldBallDY > 0) != (game.BallDY > 0) {
					t.Errorf("calcNextLevel() BallDY direction changed")
				}
			} else if !tt.expectSpeedUp {
				// Speed should not change
				if game.BallDX != oldBallDX {
					t.Errorf("calcNextLevel() BallDX should not change: old=%v, new=%v", oldBallDX, game.BallDX)
				}
				if game.BallDY != oldBallDY {
					t.Errorf("calcNextLevel() BallDY should not change: old=%v, new=%v", oldBallDY, game.BallDY)
				}
			}
		})
	}
}

func TestCalcMoveBall(t *testing.T) {
	tests := []struct {
		name      string
		ballX     float64
		ballY     float64
		ballDX    float64
		ballDY    float64
		deltaTime float64
		wantBallX float64
		wantBallY float64
	}{
		{
			name:      "Move ball with positive velocities",
			ballX:     100.0,
			ballY:     200.0,
			ballDX:    300.0,
			ballDY:    300.0,
			deltaTime: 0.016,
			wantBallX: 104.8, // 100 + (300 * 0.016)
			wantBallY: 204.8, // 200 + (300 * 0.016)
		},
		{
			name:      "Move ball with negative velocities",
			ballX:     100.0,
			ballY:     200.0,
			ballDX:    -300.0,
			ballDY:    -300.0,
			deltaTime: 0.016,
			wantBallX: 95.2,  // 100 + (-300 * 0.016)
			wantBallY: 195.2, // 200 + (-300 * 0.016)
		},
		{
			name:      "Move ball with mixed velocities",
			ballX:     100.0,
			ballY:     200.0,
			ballDX:    300.0,
			ballDY:    -300.0,
			deltaTime: 0.016,
			wantBallX: 104.8,
			wantBallY: 195.2,
		},
		{
			name:      "Move ball with zero velocity",
			ballX:     100.0,
			ballY:     200.0,
			ballDX:    0.0,
			ballDY:    0.0,
			deltaTime: 0.016,
			wantBallX: 100.0,
			wantBallY: 200.0,
		},
		{
			name:      "Move ball with a step shorter than the frame",
			ballX:     100.0,
			ballY:     200.0,
			ballDX:    300.0,
			ballDY:    -300.0,
			deltaTime: 0.011,
			wantBallX: 103.3, // 100 + (300 * 0.011)
			wantBallY: 196.7, // 200 + (-300 * 0.011)
		},
		{
			name:      "Move ball with different delta time",
			ballX:     100.0,
			ballY:     200.0,
			ballDX:    300.0,
			ballDY:    300.0,
			deltaTime: 0.033,
			wantBallX: 109.9, // 100 + (300 * 0.033)
			wantBallY: 209.9, // 200 + (300 * 0.033)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				Debug:          false,
				Fps:            60,
				DeltaTime:      tt.deltaTime,
				InitialLives:   3,
				InitialLevel:   0,
				SpeedIncrement: 0.5,
				BallScale:      0.5,
			}
			game := NewSquash(800, 600, cfg)
			game.BallX = tt.ballX
			game.BallY = tt.ballY
			game.BallDX = tt.ballDX
			game.BallDY = tt.ballDY

			game.calcMoveBall(tt.deltaTime)

			// Use small epsilon for floating point comparison
			epsilon := 0.01
			if absFloat(game.BallX-tt.wantBallX) > epsilon {
				t.Errorf("calcMoveBall() BallX = %v, want %v", game.BallX, tt.wantBallX)
			}
			if absFloat(game.BallY-tt.wantBallY) > epsilon {
				t.Errorf("calcMoveBall() BallY = %v, want %v", game.BallY, tt.wantBallY)
			}
		})
	}
}

func TestCalcSteps(t *testing.T) {
	tests := []struct {
		name      string
		ballDX    float64
		ballDY    float64
		deltaTime float64
		want      int
	}{
		{"Level 0 at 30 FPS - 6.6 px", 200, 200, 0.033, 1},
		{"Exactly the limit - 10 px", 250, -250, 0.04, 1},
		{"Just above the limit - 10.03 px", 304, 0, 0.033, 2},
		{"Level 9 at 30 FPS - 21.45 px", -650, 650, 0.033, 3},
		{"Uses the fastest axis", 100, -900, 0.033, 3},
		{"Level 50 with boost 1.0 at 30 FPS", 10200, 10200, 0.033, 34},
		{"Stopped ball", 0, 0, 0.033, 1},
		{"Zero delta time", 200, 200, 0, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calcSteps(tt.ballDX, tt.ballDY, tt.deltaTime)
			if got != tt.want {
				t.Errorf("calcSteps() = %v, want %v", got, tt.want)
			}

			distance := max(absFloat(tt.ballDX), absFloat(tt.ballDY)) * tt.deltaTime / float64(got)
			if distance > maxStepDistance+1e-9 {
				t.Errorf("calcSteps() step of %v px exceeds %v px", distance, maxStepDistance)
			}
		})
	}
}

func TestUpdate_CallsNextLevelOncePerFrame(t *testing.T) {
	t.Run("Several levels at once - a single speed up", func(t *testing.T) {
		game := newTestSquash()
		game.State = StatePlaying
		game.BallX, game.BallY = 300, 300
		game.BallDX, game.BallDY = 1000, 1000 // 5 steps
		game.Score = 200                      // two levels above LastLevel

		game.Update()

		want := 1000 + BaseSpeedBall*game.SpeedIncrement
		if game.BallDX != want || game.BallDY != want {
			t.Errorf("Update() speed = [%v, %v], want [%v, %v]", game.BallDX, game.BallDY, want, want)
		}
		if game.LastLevel != 2 {
			t.Errorf("Update() LastLevel = %v, want 2", game.LastLevel)
		}
	})

	t.Run("Level reached during the frame - speed up only in the next frame", func(t *testing.T) {
		game := newTestSquash()
		game.State = StatePlaying
		game.PaddleX = 0
		game.BallX, game.BallY = 10, 560 // hits the paddle (y = 580) in the 2nd step
		game.BallDX, game.BallDY = 1000, 1000
		game.Score = 90

		game.Update()

		if game.Score != 100 {
			t.Fatalf("Update() Score = %v, want 100", game.Score)
		}
		if game.LastLevel != 0 || game.BallDX != 1000 || game.BallDY != -1000 {
			t.Errorf("Update() level %v and speed [%v, %v], want level 0 and [1000, -1000]", game.LastLevel, game.BallDX, game.BallDY)
		}

		game.Update()

		if game.LastLevel != 1 || game.BallDX != 1100 || game.BallDY != -1100 {
			t.Errorf("next Update() level %v and speed [%v, %v], want level 1 and [1100, -1100]", game.LastLevel, game.BallDX, game.BallDY)
		}
	})
}

func TestUpdate_StopsStepsWhenLiveIsLost(t *testing.T) {
	tests := []struct {
		name      string
		lives     int
		wantLives int
		wantState GameState
		wantBallY float64
	}{
		// Respawn no meio do campo: a bola não se move no resto do frame.
		{"Lost live with lives remaining", 3, 2, StatePlaying, 300}, // Height / 2
		// Sem respawn: a bola para no passo em que saiu do campo.
		{"Lost last live", 1, 0, StateGameOver, 605}, // 595 + 10
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := newTestSquash()
			game.State = StatePlaying
			game.Lives = tt.lives
			game.PaddleX = 0 // longe da bola
			game.BallX, game.BallY = 700, 595
			game.BallDX, game.BallDY = 6250, 6250 // 100 px per frame: 10 steps of 10 px

			game.Update()

			if game.Lives != tt.wantLives {
				t.Errorf("Update() Lives = %v, want %v", game.Lives, tt.wantLives)
			}
			if game.State != tt.wantState {
				t.Errorf("Update() State = %v, want %v", game.State, tt.wantState)
			}
			if absFloat(game.BallY-tt.wantBallY) > 1e-9 {
				t.Errorf("Update() BallY = %v, want %v", game.BallY, tt.wantBallY)
			}
		})
	}
}

// Com uma raquete da largura do campo, a bola só se perde se a atravessar.
func TestUpdate_BallDoesNotCrossPaddle(t *testing.T) {
	for _, fps := range []int{30, 60} {
		for _, boost := range []float64{0.25, 1.0} {
			for level := 0; level <= 50; level++ {
				t.Run(fmt.Sprintf("fps=%d boost=%v level=%d", fps, boost, level), func(t *testing.T) {
					cfg := NewDefaultConfig()
					cfg.Fps = fps
					cfg.DeltaTime = map[int]float64{30: 0.033, 60: 0.016}[fps]
					cfg.SpeedIncrement = boost
					cfg.InitialLevel = level
					game := NewSquash(FieldWidth, FieldHeight, cfg)
					game.State = StatePlaying
					game.PaddleX, game.PaddleW = 0, game.Width

					for frame := range 600 {
						game.Update()
						if game.Lives != cfg.InitialLives {
							t.Fatalf("frame %d: ball crossed the paddle", frame)
						}
					}
				})
			}
		}
	}
}
