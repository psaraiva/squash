package app

import (
	"testing"
)

func TestProcessParams(t *testing.T) {
	tests := []struct {
		name           string
		input          Config
		expectedLives  int
		expectedLevel  int
		expectedSpeed  float64
		expectedScale  float64
		expectedFps    int
	}{
		{
			name: "Valid parameters - no changes",
			input: Config{
				InitialLives:    3,
				InitialLevel:    5,
				SpeedIncrement:  0.5,
				BallScale:       0.7,
				Fps:            60,
			},
			expectedLives: 3,
			expectedLevel: 5,
			expectedSpeed: 0.5,
			expectedScale: 0.7,
			expectedFps:   60,
		},
		{
			name: "Invalid lives - should set to default",
			input: Config{
				InitialLives:    0,    // Invalid: < 1
				InitialLevel:    5,
				SpeedIncrement:  0.5,
				BallScale:       0.7,
				Fps:            60,
			},
			expectedLives: DefaultInitialLives,
			expectedLevel: 5,
			expectedSpeed: 0.5,
			expectedScale: 0.7,
			expectedFps:   60,
		},
		{
			name: "Invalid level - should set to default",
			input: Config{
				InitialLives:    3,
				InitialLevel:    -1,   // Invalid: < 0
				SpeedIncrement:  0.5,
				BallScale:       0.7,
				Fps:            60,
			},
			expectedLives: 3,
			expectedLevel: DefaultInitialLevel,
			expectedSpeed: 0.5,
			expectedScale: 0.7,
			expectedFps:   60,
		},
		{
			name: "Invalid speed - should set to default",
			input: Config{
				InitialLives:    3,
				InitialLevel:    5,
				SpeedIncrement:  -0.1,  // Invalid: < 0.0
				BallScale:       0.7,
				Fps:            60,
			},
			expectedLives: 3,
			expectedLevel: 5,
			expectedSpeed: DefaultSpeedIncrement,
			expectedScale: 0.7,
			expectedFps:   60,
		},
		{
			name: "Invalid ball scale - should set to default",
			input: Config{
				InitialLives:    3,
				InitialLevel:    5,
				SpeedIncrement:  0.5,
				BallScale:       -0.1,  // Invalid: < 0.0
				Fps:            60,
			},
			expectedLives: 3,
			expectedLevel: 5,
			expectedSpeed: 0.5,
			expectedScale: DefaultBallScale,
			expectedFps:   60,
		},
		{
			name: "Invalid fps - should set to default",
			input: Config{
				InitialLives:    3,
				InitialLevel:    5,
				SpeedIncrement:  0.5,
				BallScale:       0.7,
				Fps:            30,    // Invalid: != 60
			},
			expectedLives: 3,
			expectedLevel: 5,
			expectedSpeed: 0.5,
			expectedScale: 0.7,
			expectedFps:   DefaultFps,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := tt.input
			config.ProcessParams()

			if config.InitialLives != tt.expectedLives {
				t.Errorf("Expected InitialLives %d, got %d", tt.expectedLives, config.InitialLives)
			}

			if config.InitialLevel != tt.expectedLevel {
				t.Errorf("Expected InitialLevel %d, got %d", tt.expectedLevel, config.InitialLevel)
			}

			if config.SpeedIncrement != tt.expectedSpeed {
				t.Errorf("Expected SpeedIncrement %.2f, got %.2f", tt.expectedSpeed, config.SpeedIncrement)
			}

			if config.BallScale != tt.expectedScale {
				t.Errorf("Expected BallScale %.2f, got %.2f", tt.expectedScale, config.BallScale)
			}

			if config.Fps != tt.expectedFps {
				t.Errorf("Expected Fps %d, got %d", tt.expectedFps, config.Fps)
			}
		})
	}
}