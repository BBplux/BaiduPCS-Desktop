package app

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func trayAccountLabels(account *store.Account) (string, string) {
	if account == nil {
		return "登录百度账号", ""
	}
	name := cmp.Or(strings.TrimSpace(account.Nickname), account.Username, "我的网盘")
	name = strings.Join(strings.Fields(name), " ")
	if account.TotalSpace <= 0 {
		return name, ""
	}
	const gb = 1 << 30
	return name, fmt.Sprintf("网盘空间 %.1fG/%.1fG", float64(account.UsedSpace)/gb, float64(account.TotalSpace)/gb)
}

const trayWidth = 282

// 以可见菜单边缘对齐鼠标，留出透明阴影。任务栏内的点击也使用完整屏幕坐标。
func trayPosition(bounds application.Rect, point application.Point, height int) (int, int) {
	const shadow = 8
	place := func(start, span, cursor, size int) int {
		if cursor+size-2*shadow > start+span {
			return max(start-shadow, cursor-size+shadow)
		}
		return cursor - shadow
	}
	return place(bounds.X, bounds.Width, point.X, trayWidth), place(bounds.Y, bounds.Height, point.Y, height)
}

func SetupTray(s *DesktopService, icon []byte) {
	tray := s.app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("网盘桌面")
	tray.OnClick(func() { s.windows.ShowMain("") })
	// 12 行、5 条分隔线、边框与阴影；无容量信息时少一行。
	const fullHeight = 12*23 + 5*10 + 22
	menu := s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "tray-menu", Title: "托盘菜单", URL: "/#/tray-menu",
		Width: trayWidth, Height: fullHeight, Hidden: true, Frameless: true, DisableResize: true,
		AlwaysOnTop: true, HideOnFocusLost: true, HideOnEscape: true,
		BackgroundType: application.BackgroundTypeTransparent,
		Windows:        application.WindowsWindow{DisableFramelessWindowDecorations: true, WebView2CompositionHosting: true, HiddenOnTaskbar: true},
	})
	tray.OnRightClick(func() {
		height := fullHeight
		state := s.trayState()
		if state["quota"] == "" {
			height -= 23
		}
		menu.SetSize(trayWidth, height)
		point, ok := trayCursor()
		if screen := s.app.Screen.ScreenNearestDipPoint(point); ok && screen != nil {
			menu.SetPosition(trayPosition(screen.Bounds, point, height))
		} else {
			_ = tray.PositionWindow(menu, 0)
		}
		menu.EmitEvent("tray:opened", state)
		menu.Show().Focus()
	})
}

func (s *DesktopService) trayState() map[string]any {
	user := s.pcs.CurrentAccount()
	name, quota := trayAccountLabels(user)
	return map[string]any{
		"name": name, "quota": quota, "loggedIn": user != nil,
		"floating": s.store.LoadSettings().FloatEnabled, "enabled": s.transferActions(),
	}
}

func (s *DesktopService) trayAction(action string) error {
	if menu, ok := s.app.Window.GetByName("tray-menu"); ok {
		menu.Hide()
	}
	const project = "https://github.com/BBplux/BaiduPCS-Desktop"
	switch action {
	case "login":
		if s.pcs.CurrentAccount() == nil {
			s.windows.ShowMain("/login")
		}
	case "recycle":
		s.windows.ShowMain("/recycle")
	case "website":
		return s.app.Browser.OpenURL("https://pan.baidu.com/")
	case "feedback":
		return s.app.Browser.OpenURL(project + "/issues/new")
	default:
		return s.menuAction(action)
	}
	return nil
}
