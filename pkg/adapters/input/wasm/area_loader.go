//go:build js && wasm

package wasm

import (
	"errors"
	"syscall/js"
)

var ErrAreaNotProvided = errors.New("available area was not provided by the page")

func LoadArea() (width, height float64, err error) {
	area := js.Global().Get("squashArea")
	if area.Type() != js.TypeObject {
		return 0, 0, ErrAreaNotProvided
	}

	w, h := area.Get("width"), area.Get("height")
	if w.Type() != js.TypeNumber || h.Type() != js.TypeNumber {
		return 0, 0, ErrAreaNotProvided
	}

	return w.Float(), h.Float(), nil
}
