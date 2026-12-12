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
func (s *DesktopService) setupFloatMenu() {
	wm := s.windows
	menu := s.app.ContextMenu.New()
	add := func(label string, action func()) *application.MenuItem {
		return menu.Add(label).OnClick(func(*application.Context) { action() })
	}
	add("打开主面板", func() { wm.ShowMain("") })
	add("上传文件至百度网盘", func() { wm.ShowMain(""); s.Emit(map[string]any{"type": "floating-upload"}) })
	batch := func(action string) {
		if s.pcs.CurrentAccount() == nil {
			return
		}
		for _, t := range s.transfers.List() {
			if floatAction(t.Status) == action {
				_ = s.transfers.Action(t.ID, t.Kind, action)
			}
		}
	}
	s.floatResume = add("开始全部任务", func() { batch("resume") })
	s.floatPause = add("暂停全部任务", func() { batch("pause") })
	add("隐藏悬浮球", func() {
		if _, err := s.dispatch("settings:save", json.RawMessage(`{"floatEnabled":false}`)); err != nil {
			s.Emit(map[string]any{"type": "recovery-error", "message": "未能保存悬浮窗设置"})
		}
	})
	menu.AddSeparator()
	add("设置", func() { wm.OpenSettings("") })
	add("退出", wm.Quit)
	s.app.ContextMenu.Add("floating", menu)
}
func (s *DesktopService) openFloatMenu() {
	wm := s.windows
	wm.mu.Lock()
	win := wm.floatWin
	wm.mu.Unlock()
	if win == nil {
		return
	}
	resume, pause := false, false
	if s.pcs.CurrentAccount() != nil {
		for _, t := range s.transfers.List() {
			a := floatAction(t.Status)
			resume = resume || a == "resume"
			pause = pause || a == "pause"
		}
	}
	s.floatResume.SetEnabled(resume)
	s.floatPause.SetEnabled(pause)
	win.OpenContextMenu(&application.ContextMenuData{Id: "floating"})
}
