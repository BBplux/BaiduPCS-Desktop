package main

import (
	"embed"
	"io/fs"
	"log"
	"os"

	desktopapp "github.com/BBplux/BaiduPCS-Desktop/internal/app"
	"github.com/BBplux/BaiduPCS-Desktop/internal/pcs"
	"github.com/BBplux/BaiduPCS-Desktop/internal/sharesync"
	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/BBplux/BaiduPCS-Desktop/internal/transfer"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:dist
var distFS embed.FS

//go:embed build/appicon/logo.ico
var windowIcon []byte

//go:embed build/appicon/tray.ico
var trayIcon []byte

func main() {
	if len(os.Args) == 2 && os.Args[1] == desktopapp.RecycleVerificationFlag {
		if err := desktopapp.RunBaiduPage(os.Args[1]); err != nil {
			os.Exit(1)
		}
		return
	}
	st, err := store.New(os.Getenv("BAIDUPCS_DATA_DIR"))
	if err != nil {
		log.Fatalf("初始化数据目录失败: %v", err)
	}

	pcsClient := pcs.NewClient(st)
	var svc *desktopapp.DesktopService
	var wm *desktopapp.WindowManager

	transferMgr := transfer.NewManager(st, pcsClient, func(tasks []transfer.Task) {
		if svc != nil {
			svc.Emit(map[string]any{
				"type":  "tasks",
				"tasks": tasks,
			})
		}
	})
	syncMgr := sharesync.NewManager(st, pcsClient)

	subFS, err := fs.Sub(distFS, "dist")
	if err != nil {
		log.Fatalf("加载前端资源失败: %v", err)
	}

	wailsApp := application.New(application.Options{
		Name:        "网盘桌面",
		Description: "无广告的百度网盘第三方桌面客户端（Wails v3 + BaiduPCS-Go）",
		Icon:        windowIcon,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(subFS),
		},
		OnShutdown: func() {
			syncMgr.Stop()
			transferMgr.Stop()
		},
	})

	wm = desktopapp.NewWindowManager(
		wailsApp, st,
		func() bool { return st.LoadSettings().CloseToTray },
		func() {
			syncMgr.Stop()
			transferMgr.Stop()
		},
	)
	svc = desktopapp.NewDesktopService(wailsApp, st, pcsClient, transferMgr, syncMgr, wm)
	wailsApp.RegisterService(application.NewService(svc))

	wm.CreateMain()
	desktopapp.SetupTray(svc, trayIcon)
	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if st.LoadSettings().FloatEnabled {
			wm.SetFloatVisible(true)
		}
	})
	if pcsClient.CurrentAccount() != nil {
		transferMgr.AutoResumeIfEnabled()
	}

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
