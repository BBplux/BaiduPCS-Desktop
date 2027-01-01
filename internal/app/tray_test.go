package app

import (
	"testing"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestTrayAccountLabels(t *testing.T) {
	for _, tc := range []struct {
		user        *store.Account
		name, space string
	}{
		{nil, "登录百度账号", ""},
		{&store.Account{Username: "测试账号"}, "测试账号", ""},
		{&store.Account{Nickname: "A&B", UsedSpace: 5 << 30, TotalSpace: 20 << 30}, "A&B", "网盘空间 5.0G/20.0G"},
	} {
		if name, space := trayAccountLabels(tc.user); name != tc.name || space != tc.space {
			t.Errorf("unexpected tray labels: %q, %q", name, space)
		}
	}
}

func TestTrayPosition(t *testing.T) {
	bounds := application.Rect{X: -1536, Width: 1536, Height: 864}
	for _, tc := range []struct{ x, y, wantX, wantY int }{
		{-460, 844, -468, 504}, // 底部任务栏
		{-30, 844, -304, 504},  // 右下角
		{-460, 20, -468, 12},   // 顶部任务栏
	} {
		x, y := trayPosition(bounds, application.Point{X: tc.x, Y: tc.y}, 348)
		if x != tc.wantX || y != tc.wantY {
			t.Errorf("cursor (%d,%d): got (%d,%d), want (%d,%d)", tc.x, tc.y, x, y, tc.wantX, tc.wantY)
		}
	}
}
