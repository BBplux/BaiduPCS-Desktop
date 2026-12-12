package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"testing"
)

func TestFloatPlacement(t *testing.T) {
	p := &application.Screen{WorkArea: application.Rect{X: 0, Y: 30, Width: 1536, Height: 800}}
	l := &application.Screen{WorkArea: application.Rect{X: -1280, Y: 0, Width: 1280, Height: 720}}
	for _, tc := range []struct {
		name   string
		pos    *application.Point
		screen *application.Screen
		x, y   int
	}{{"first", nil, p, 1296, 140}, {"secondary", &application.Point{X: -200, Y: 55}, l, 1080, 55}, {"partly offscreen", &application.Point{X: 1500, Y: 100}, p, 1296, 140}} {
		t.Run(tc.name, func(t *testing.T) {
			s, x, y := floatPlacement([]*application.Screen{p, l}, p, tc.pos)
			if s != tc.screen || x != tc.x || y != tc.y {
				t.Fatalf("unexpected placement %d,%d", x, y)
			}
		})
	}
}
func TestFloatActions(t *testing.T) {
	for state, want := range map[string]string{"paused": "resume", "failed": "resume", "pending": "pause", "downloading": "pause", "cancelled": "", "completed": ""} {
		if got := floatAction(state); got != want {
			t.Errorf("%s: %q", state, got)
		}
	}
}
