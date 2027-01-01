package app

import (
	"encoding/json"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func floatAction(status string) string {
	switch status {
	case "paused", "failed":
		return "resume"
	case "downloading", "uploading", "queued", "pending":
		return "pause"
	}
	return ""
}

// 188 × (7 rows, 2 separators, padding and border), plus 8 DIP for the shadow.
const (
	menuWidth  = 188 + 16
	menuHeight = 7*36 + 2 + 10 + 16
)

func menuPosition(area application.Rect, x, y int) (int, int) {
	// 窗口与指针、工作区右下边缘的间距独立于菜单内部的阴影留白。
	const gap = 8
	return max(area.X, min(x+gap, area.X+area.Width-menuWidth-gap)),
		max(area.Y, min(y+gap, area.Y+area.Height-menuHeight-gap))
}

func (wm *WindowManager) openFloatMenu(point application.Point) {
	wm.mu.Lock()
	ball := wm.floatWin
	wm.mu.Unlock()
	menu, ok := wm.app.Window.GetByName("float-menu")
	if !ok || ball == nil {
		return
	}
	x, y := ball.Position()
	point.X += x
	point.Y += y
	screen := wm.app.Screen.ScreenNearestDipPoint(point)
	if screen == nil {
		return
	}
	menu.SetPosition(menuPosition(screen.WorkArea, point.X, point.Y))
	menu.Show().Focus()
}

func (s *DesktopService) transferActions() map[string]bool {
	enabled := map[string]bool{}
	if s.pcs.CurrentAccount() != nil {
		for _, task := range s.transfers.List() {
			if action := floatAction(task.Status); action != "" {
				enabled[action] = true
			}
		}
	}
	return enabled
}

func (s *DesktopService) runFloatAction(action string) error {
	if menu, ok := s.app.Window.GetByName("float-menu"); ok {
		menu.Hide()
	}
	return s.menuAction(action)
}

func (s *DesktopService) menuAction(action string) error {
	switch action {
	case "main":
		s.windows.ShowMain("")
	case "upload":
		s.windows.ShowMain("")
		s.Emit(map[string]any{"type": "floating-upload"})
	case "pause", "resume":
		if s.pcs.CurrentAccount() != nil {
			for _, t := range s.transfers.List() {
				if floatAction(t.Status) == action {
					_ = s.transfers.Action(t.ID, t.Kind, action)
				}
			}
		}
	case "hide", "show":
		patch, _ := json.Marshal(map[string]bool{"floatEnabled": action == "show"})
		_, err := s.dispatch("settings:save", patch)
		if err != nil {
			s.Emit(map[string]any{"type": "recovery-error", "message": "未能保存悬浮窗设置"})
		}
		return err
	case "settings":
		s.windows.OpenSettings("")
	case "quit":
		s.windows.Quit()
	}
	return nil
}
