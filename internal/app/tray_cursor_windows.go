package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func trayCursor() (application.Point, bool) {
	x, y, ok := w32.GetCursorPos()
	return application.PhysicalToDipPoint(application.Point{X: x, Y: y}), ok
}
