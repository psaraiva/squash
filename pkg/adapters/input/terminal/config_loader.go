//go:build terminal

package terminal

import (
	"flag"

	"github.com/psaraiva/squash/internal/app"
)

type ConfigLoader struct{}

func NewConfigLoader() *ConfigLoader {
	return &ConfigLoader{}
}

func (c *ConfigLoader) Load() app.Config {
	cfg := app.NewDefaultConfig()

	debug := flag.Bool("debug", app.DefaultDebug, "Enable debug mode")
	lives := flag.Int("lives", app.DefaultInitialLives, "Number of lives (1-99)")
	level := flag.Int("level", app.DefaultInitialLevel, "Initial level (0-50)")
	speed := flag.Float64("speed", app.DefaultSpeedIncrement, "Speed increment (0.0-1.0)")
	ballScale := flag.Float64("ball-scale", app.DefaultBallScale, "Ball scale")
	fps := flag.Int("fps", app.DefaultFps, "Frames per second (30 or 60)")

	flag.Parse()

	cfg.Debug = *debug
	cfg.InitialLives = *lives
	cfg.InitialLevel = *level
	cfg.SpeedIncrement = *speed
	cfg.BallScale = *ballScale
	cfg.Fps = *fps

	return cfg
}
