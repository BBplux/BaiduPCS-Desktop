package app

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const RecycleVerificationFlag = "--recycle-verification"

// Run the official page without registering any desktop services or sharing the
// main window's WebView profile. Only Baidu handles sign-in and verification.
func openRecycleVerification() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	profile, err := os.MkdirTemp("", "BaiduPCS-verify-*")
	if err != nil {
		return err
	}
	defer func() {
		// WebView2 may briefly keep files open after the window closes.
		for i := 0; i < 10; i++ {
			if os.RemoveAll(profile) == nil {
				return
			}
			time.Sleep(150 * time.Millisecond)
		}
	}()
	cmd := exec.Command(exe, RecycleVerificationFlag)
	cmd.Env = append(os.Environ(), "FRONTEND_DEVSERVER_URL=", "BAIDUPCS_VERIFY_PROFILE="+profile)
	if err := cmd.Run(); err != nil {
		return errors.New("无法打开百度网盘验证窗口")
	}
	return nil
}

func RunRecycleVerification() error {
	profile := os.Getenv("BAIDUPCS_VERIFY_PROFILE")
	if profile == "" {
		return errors.New("缺少验证窗口配置")
	}
	a := application.New(application.Options{
		Name:    "网盘桌面验证",
		Windows: application.WindowsOptions{WebviewUserDataPath: profile, AdditionalBrowserArgs: []string{"--inprivate"}},
	})
	a.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "百度网盘 · 登录与安全验证",
		URL:   "https://passport.baidu.com/v2/?login&tpl=netdisk&u=" + url.QueryEscape("https://pan.baidu.com/disk/main#/recyclebin/list"),
		Width: 1100, Height: 740,
	})
	return a.Run()
}
