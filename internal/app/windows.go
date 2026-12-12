package app

import (
	"errors"
	"fmt"
	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/BBplux/BaiduPCS-Desktop/internal/transfer"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type ShareSelection struct {
	Paths       []string `json:"paths"`
	FoldersOnly bool     `json:"foldersOnly"`
}

type WindowManager struct {
	mu             sync.Mutex
	app            *application.App
	mainWin        *application.WebviewWindow
	settingsWin    *application.WebviewWindow
	floatWin       *application.WebviewWindow
	shareWin       *application.WebviewWindow
	store          *store.Store
	shareSelection ShareSelection
	quitting       bool
	closeToTray    func() bool
	onQuit         func()
}

func NewWindowManager(a *application.App, st *store.Store, closeToTray func() bool, onQuit func()) *WindowManager {
	return &WindowManager{
		app: a, store: st,
		closeToTray: closeToTray,
		onQuit:      onQuit,
	}
}

func (wm *WindowManager) CreateMain() *application.WebviewWindow {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	if wm.mainWin != nil {
		return wm.mainWin
	}
	win := wm.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:           "main",
		EnableFileDrop: true,
		Title:          "网盘桌面",
		Width:          1180,
		Height:         760,
		MinWidth:       960,
		MinHeight:      640,
		Frameless:      true,
		URL:            "/#/files",
	})
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		target := e.Context().DropTargetDetails()
		if target != nil && target.ElementID == "transfer-pane" {
			win.EmitEvent("desktop:event", map[string]any{"type": "transfer-upload-drop", "paths": e.Context().DroppedFiles()})
		}
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		wm.mu.Lock()
		quitting := wm.quitting
		wm.mu.Unlock()
		if !quitting && wm.closeToTray != nil && wm.closeToTray() {
			e.Cancel()
			win.Hide()
		}
	})
	wm.mainWin = win
	return win
}

func (wm *WindowManager) MainWindow() *application.WebviewWindow {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	return wm.mainWin
}

func (wm *WindowManager) ShowMain(route string) {
	wm.mu.Lock()
	win := wm.mainWin
	wm.mu.Unlock()
	if win == nil {
		win = wm.CreateMain()
	}
	win.Show()
	win.Focus()
	if route != "" {
		wm.app.Event.Emit("desktop:event", map[string]any{
			"type":  "navigate",
			"route": route,
		})
	}
}

func (wm *WindowManager) OpenSettings(section string) {
	wm.mu.Lock()
	win := wm.settingsWin
	wm.mu.Unlock()
	if win != nil {
		win.Show()
		win.Focus()
		if section != "" {
			wm.app.Event.Emit("desktop:event", map[string]any{
				"type":    "settings-section",
				"section": section,
			})
		}
		return
	}
	win = wm.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:          "settings",
		Title:         "网盘设置",
		Width:         700,
		Height:        520,
		DisableResize: true,
		Frameless:     true,
		URL:           "/#/settings",
	})
	win.RegisterHook(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		wm.mu.Lock()
		wm.settingsWin = nil
		wm.mu.Unlock()
	})
	wm.mu.Lock()
	wm.settingsWin = win
	wm.mu.Unlock()
	if section != "" {
		wm.app.Event.Emit("desktop:event", map[string]any{
			"type":    "settings-section",
			"section": section,
		})
	}
}

func (wm *WindowManager) CloseSettings() {
	wm.mu.Lock()
	win := wm.settingsWin
	wm.settingsWin = nil
	wm.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

func (wm *WindowManager) SetFloatVisible(enabled bool) {
	wm.mu.Lock()
	win := wm.floatWin
	wm.mu.Unlock()
	if !enabled {
		if win != nil {
			win.Close()
			wm.mu.Lock()
			wm.floatWin = nil
			wm.mu.Unlock()
		}
		return
	}
	if win != nil {
		win.Show()
		return
	}
	opts := application.WebviewWindowOptions{
		Name:           "float",
		Title:          "悬浮窗",
		Width:          168,
		Height:         48,
		DisableResize:  true,
		Frameless:      true,
		AlwaysOnTop:    true,
		BackgroundType: application.BackgroundTypeTransparent,
		URL:            "/#/float",
		Windows:        application.WindowsWindow{DisableFramelessWindowDecorations: true, WebView2CompositionHosting: true, HiddenOnTaskbar: true, WindowDidMoveDebounceMS: 250},
	}
	var saved *application.Point
	_ = wm.store.ReadJSON("floating-position.json", &saved)
	screen, x, y := floatPlacement(wm.app.Screen.GetAll(), wm.app.Screen.GetPrimary(), saved)
	if screen != nil {
		opts.Screen = screen
		opts.InitialPosition = application.WindowXY
		opts.X = x
		opts.Y = y
	}
	win = wm.app.Window.NewWithOptions(opts)
	win.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		x, y := win.Position()
		_ = wm.store.WriteJSON("floating-position.json", application.Point{X: x, Y: y})
	})
	win.RegisterHook(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		wm.mu.Lock()
		wm.floatWin = nil
		wm.mu.Unlock()
	})
	wm.mu.Lock()
	wm.floatWin = win
	wm.mu.Unlock()
}

func (wm *WindowManager) OpenShare(paths []string, foldersOnly bool) {
	wm.mu.Lock()
	wm.shareSelection = ShareSelection{
		Paths:       append([]string(nil), paths...),
		FoldersOnly: foldersOnly,
	}
	win := wm.shareWin
	wm.mu.Unlock()
	if win != nil {
		win.Close()
	}
	win = wm.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:          "share",
		Title:         "链接分享",
		Width:         560,
		Height:        440,
		DisableResize: true,
		Frameless:     true,
		URL:           "/#/share",
	})
	win.RegisterHook(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		wm.mu.Lock()
		wm.shareWin = nil
		wm.mu.Unlock()
	})
	wm.mu.Lock()
	wm.shareWin = win
	wm.mu.Unlock()
}

func (wm *WindowManager) GetShareSelection() ShareSelection {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	return ShareSelection{
		Paths:       append([]string(nil), wm.shareSelection.Paths...),
		FoldersOnly: wm.shareSelection.FoldersOnly,
	}
}

func (wm *WindowManager) CloseShare() {
	wm.mu.Lock()
	win := wm.shareWin
	wm.shareWin = nil
	wm.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

func (wm *WindowManager) SetupTray(trayIcon []byte) {
	tray := wm.app.SystemTray.New()
	if len(trayIcon) > 0 {
		tray.SetIcon(trayIcon)
	}
	tray.SetTooltip("网盘桌面")
	menu := wm.app.NewMenu()
	menu.Add("打开主界面").OnClick(func(_ *application.Context) {
		wm.ShowMain("/files")
	})
	menu.Add("传输列表").OnClick(func(_ *application.Context) {
		wm.ShowMain("/transfers")
	})
	menu.Add("网盘设置").OnClick(func(_ *application.Context) {
		wm.OpenSettings("startup")
	})
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(_ *application.Context) {
		wm.Quit()
	})
	tray.SetMenu(menu)
	tray.OnClick(func() {
		wm.ShowMain("")
	})
}

func (wm *WindowManager) Quit() {
	wm.mu.Lock()
	wm.quitting = true
	wm.mu.Unlock()
	if wm.onQuit != nil {
		wm.onQuit()
	}
	wm.app.Quit()
}

func completedTaskPath(t *transfer.Task, group bool) (string, error) {
	if t.Status != "completed" && t.Status != "rapid_upload_success" && t.Status != "skipped" {
		return "", errors.New("任务尚未完成")
	}
	target := t.LocalPath
	if group {
		if t.Group == nil {
			return "", errors.New("找不到任务文件夹")
		}
		target = t.Group.LocalPath
	}
	if !filepath.IsAbs(target) {
		return "", errors.New("本地路径无效")
	}
	info, err := os.Stat(target)
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("本地文件或文件夹已移动或删除")
	}
	if err != nil {
		return "", errors.New("无法访问本地文件或文件夹")
	}
	if info.IsDir() != (group || t.Folder) {
		return "", errors.New("本地文件类型已改变")
	}
	return target, nil
}
func OpenLocalDirectory(dir string) error { return openLocalPath(dir) }
func openLocalPath(dir string) error {
	if dir == "" {
		return fmt.Errorf("目录路径无效")
	}
	clean := filepath.Clean(dir)
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer.exe", clean).Start()
	case "darwin":
		return exec.Command("open", clean).Start()
	default:
		return exec.Command("xdg-open", clean).Start()
	}
}

func floatPlacement(screens []*application.Screen, primary *application.Screen, saved *application.Point) (*application.Screen, int, int) {
	if saved != nil {
		for _, s := range screens {
			a := s.WorkArea
			x, y := saved.X-a.X, saved.Y-a.Y
			if x >= 0 && y >= 0 && x <= a.Width-168 && y <= a.Height-48 {
				return s, x, y
			}
		}
	}
	if primary == nil {
		return nil, 0, 0
	}
	a := primary.WorkArea
	return primary, max(0, a.Width-240), max(0, min(140, a.Height-48))
}
