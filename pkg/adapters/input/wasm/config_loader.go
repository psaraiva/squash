//go:build js && wasm

package wasm

import (
	"strconv"
	"syscall/js"

	"github.com/psaraiva/squash/internal/app"
	"github.com/psaraiva/squash/internal/ports"
)

type ConfigLoader struct {
	data []byte
}

func NewConfigLoader() *ConfigLoader {
	return &ConfigLoader{}
}

func (c *ConfigLoader) Load() app.Config {
	cfg := app.NewDefaultConfig()

	window := js.Global().Get("window")
	if window.IsUndefined() || window.IsNull() {
		return cfg
	}

	search := window.Get("location").Get("search")
	params := js.Global().Get("URLSearchParams").New(search)

	if params.Call("has", "debug").Bool() {
		cfg.Debug = params.Call("get", "debug").String() == "true"
	}

	if params.Call("has", "lives").Bool() {
		if val, err := strconv.Atoi(params.Call("get", "lives").String()); err == nil {
			cfg.InitialLives = val
		}
	}

	if params.Call("has", "level").Bool() {
		if val, err := strconv.Atoi(params.Call("get", "level").String()); err == nil {
			cfg.InitialLevel = val
		}
	}

	if params.Call("has", "boost").Bool() {
		if val, err := strconv.ParseFloat(params.Call("get", "boost").String(), 64); err == nil {
			cfg.SpeedIncrement = val
		}
	}

	if params.Call("has", "ballsize").Bool() {
		if val, err := strconv.ParseFloat(params.Call("get", "ballsize").String(), 64); err == nil {
			cfg.BallScale = val
		}
	}

	if params.Call("has", "fps").Bool() {
		if val, err := strconv.Atoi(params.Call("get", "fps").String()); err == nil {
			cfg.Fps = val
		}
	}

	return cfg
}

var _ ports.ConfigProvider = (*ConfigLoader)(nil)
