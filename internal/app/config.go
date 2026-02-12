package app

const (
	DefaultDebug          = false
	DefaultInitialLives   = 3
	DefaultInitialLevel   = 0
	DefaultSpeedIncrement = 0.25
	DefaultBallScale      = 0.0
	DefaultFps            = 30
)

type Config struct {
	Debug          bool
	InitialLives   int
	InitialLevel   int
	SpeedIncrement float64
	BallScale      float64
	Fps            int
	DeltaTime      float64
}

func NewDefaultConfig() Config {
	return Config{
		Debug:          DefaultDebug,
		InitialLives:   DefaultInitialLives,
		InitialLevel:   DefaultInitialLevel,
		SpeedIncrement: DefaultSpeedIncrement,
		BallScale:      DefaultBallScale,
		Fps:            DefaultFps,
	}
}

func (c *Config) ProcessParams() {
	if c.InitialLives < 1 || c.InitialLives > 99 {
		c.InitialLives = DefaultInitialLives
	}

	if c.InitialLevel < 0 || c.InitialLevel > 50 {
		c.InitialLevel = DefaultInitialLevel
	}

	if c.SpeedIncrement < 0.0 || c.SpeedIncrement > 1.0 {
		c.SpeedIncrement = DefaultSpeedIncrement
	}

	if c.BallScale < 0.0 || c.BallScale > 1.0 {
		c.BallScale = DefaultBallScale
	}

	if c.Fps != 60 {
		c.Fps = DefaultFps
	}
}
