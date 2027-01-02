package app

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"github.com/BBplux/BaiduPCS-Desktop/internal/pcs"
	"github.com/BBplux/BaiduPCS-Desktop/internal/sharesync"
	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/BBplux/BaiduPCS-Desktop/internal/transfer"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type CallResult struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Code  string `json:"code,omitempty"`
}

type DesktopService struct {
	app       *application.App
	store     *store.Store
	pcs       *pcs.Client
	transfers *transfer.Manager
	sync      *sharesync.Manager
	windows   *WindowManager
}

func NewDesktopService(
	a *application.App,
	st *store.Store,
	client *pcs.Client,
	tm *transfer.Manager,
	sm *sharesync.Manager,
	wm *WindowManager,
) *DesktopService {
	return &DesktopService{
		app:       a,
		store:     st,
		pcs:       client,
		transfers: tm,
		sync:      sm,
		windows:   wm,
	}
}

func (s *DesktopService) Emit(event map[string]any) {
	if s.app != nil {
		s.app.Event.Emit("desktop:event", event)
	}
}

func (s *DesktopService) Call(command string, rawPayload json.RawMessage) CallResult {
	data, err := s.dispatch(command, rawPayload)
	if err != nil {
		result := CallResult{Error: err.Error()}
		if errors.Is(err, pcs.ErrVerificationRequired) {
			result.Code = "verification_required"
		}
		return result
	}
	return CallResult{OK: true, Data: data}
}

func decode[T any](raw json.RawMessage) (T, error) {
	var v T
	if len(raw) == 0 || string(raw) == "null" {
		return v, nil
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, err
	}
	return v, nil
}

func (s *DesktopService) dispatch(command string, raw json.RawMessage) (any, error) {
	switch command {
	case "status", "backend:restart":
		return map[string]any{
			"state":      "ready",
			"error":      "",
			"connection": "wails-inproc",
		}, nil

	case "settings:get":
		return s.store.LoadSettings(), nil

	case "settings:save":
		cur := s.store.LoadSettings()
		if len(raw) > 0 && string(raw) != "null" {
			if err := json.Unmarshal(raw, &cur); err != nil {
				return nil, err
			}
		}
		if err := s.store.SaveSettings(cur); err != nil {
			return nil, err
		}
		if s.windows != nil {
			s.windows.SetFloatVisible(cur.FloatEnabled)
		}
		if s.app != nil {
			if cur.StartAtLogin {
				_ = s.app.Autostart.Enable()
			} else {
				_ = s.app.Autostart.Disable()
			}
		}
		s.Emit(map[string]any{"type": "settings", "settings": cur})
		return cur, nil

	case "settings:open":
		p, _ := decode[struct {
			Section string `json:"section"`
		}](raw)
		if s.windows != nil {
			s.windows.OpenSettings(p.Section)
		}
		return nil, nil

	case "settings:close":
		if s.windows != nil {
			s.windows.CloseSettings()
		}
		return nil, nil

	case "window:minimize":
		if w := s.windows.MainWindow(); w != nil {
			w.Minimise()
		}
		return nil, nil

	case "window:maximize":
		if w := s.windows.MainWindow(); w != nil {
			w.ToggleMaximise()
		}
		return nil, nil

	case "window:close":
		if w := s.windows.MainWindow(); w != nil {
			w.Close()
		}
		return nil, nil

	case "window:show":
		p, _ := decode[struct {
			Route string `json:"route"`
		}](raw)
		if s.windows != nil {
			s.windows.ShowMain(p.Route)
		}
		return nil, nil

	case "tray:state":
		return s.trayState(), nil

	case "tray:action":
		action, err := decode[string](raw)
		if err != nil {
			return nil, err
		}
		return nil, s.trayAction(action)

	case "float:menu":
		point, err := decode[application.Point](raw)
		if err != nil {
			return nil, err
		}
		s.windows.openFloatMenu(point)
		return nil, nil

	case "float:state":
		return s.transferActions(), nil

	case "float:action":
		action, err := decode[string](raw)
		if err != nil {
			return nil, err
		}
		return nil, s.runFloatAction(action)

	case "app:quit":
		if s.windows != nil {
			s.windows.Quit()
		}
		return nil, nil

	case "auth:password":
		p, err := decode[pcs.PasswordLoginRequest](raw)
		if err != nil {
			return nil, err
		}
		res, err := s.pcs.LoginWithPassword(p)
		if err != nil {
			return nil, err
		}
		if res.Status == "success" && res.User != nil {
			s.Emit(map[string]any{"type": "logged-in", "user": res.User})
			s.transfers.AutoResumeIfEnabled()
		}
		return res, nil

	case "auth:sms-send":
		p, err := decode[pcs.SmsSendRequest](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.SendSMSDynamicPassword(p)

	case "auth:sms-login":
		p, err := decode[pcs.SmsLoginRequest](raw)
		if err != nil {
			return nil, err
		}
		res, err := s.pcs.LoginWithSMSDynamicPassword(p)
		if err != nil {
			return nil, err
		}
		if res.Status == "success" && res.User != nil {
			s.Emit(map[string]any{"type": "logged-in", "user": res.User})
			s.transfers.AutoResumeIfEnabled()
		}
		return res, nil

	case "auth:captcha-refresh":
		p, err := decode[struct {
			SessionID string `json:"session_id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.RefreshLoginCaptcha(p.SessionID)

	case "auth:verify-send":
		p, err := decode[struct {
			SessionID  string `json:"session_id"`
			VerifyType string `json:"verify_type"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.SendLoginVerifyCode(p.SessionID, p.VerifyType)

	case "auth:verify-submit":
		p, err := decode[struct {
			SessionID  string `json:"session_id"`
			VerifyType string `json:"verify_type"`
			Code       string `json:"code"`
		}](raw)
		if err != nil {
			return nil, err
		}
		res, err := s.pcs.SubmitLoginVerifyCode(p.SessionID, p.VerifyType, p.Code)
		if err != nil {
			return nil, err
		}
		if res.Status == "success" && res.User != nil {
			s.Emit(map[string]any{"type": "logged-in", "user": res.User})
			s.transfers.AutoResumeIfEnabled()
		}
		return res, nil

	case "auth:country-codes":
		return s.pcs.ListCountryCodes(), nil

	case "auth:usernames":
		return s.pcs.SavedUsernames(), nil

	case "auth:username-delete":
		p, err := decode[struct {
			Username string `json:"username"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.DeleteSavedUsername(p.Username), nil

	case "auth:cookie":
		p, err := decode[struct {
			Cookies string `json:"cookies"`
		}](raw)
		if err != nil {
			return nil, err
		}
		user, err := s.pcs.LoginWithCookie(p.Cookies)
		if err != nil {
			return nil, err
		}
		s.Emit(map[string]any{"type": "logged-in", "user": user})
		s.transfers.AutoResumeIfEnabled()
		return user, nil

	case "auth:avatar":
		return s.pcs.CurrentAvatar(), nil

	case "auth:user":
		return s.pcs.CurrentUser()

	case "auth:qr":
		return s.pcs.GenerateQR()

	case "auth:qr-status":
		p, err := decode[struct {
			Sign string `json:"sign"`
		}](raw)
		if err != nil {
			return nil, err
		}
		res, err := s.pcs.CheckQRStatus(p.Sign)
		if err != nil {
			return nil, err
		}
		if res.Status == "success" && res.User != nil {
			s.Emit(map[string]any{"type": "logged-in", "user": res.User})
			s.transfers.AutoResumeIfEnabled()
		}
		return res, nil

	case "auth:logout":
		s.transfers.ClearOnLogout()
		if err := s.pcs.Logout(); err != nil {
			return nil, err
		}
		s.Emit(map[string]any{"type": "logged-out"})
		return nil, nil

	case "files:list":
		p, err := decode[struct {
			Dir string `json:"dir"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.ListFiles(p.Dir)

	case "files:search":
		p, err := decode[struct {
			Key string `json:"key"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.SearchFiles(p.Key)

	case "files:mkdir":
		p, err := decode[struct {
			Dir  string `json:"dir"`
			Name string `json:"name"`
		}](raw)
		if err != nil {
			return nil, err
		}
		if err := s.pcs.Mkdir(p.Dir, p.Name); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil

	case "files:rename":
		p, err := decode[struct {
			Path string `json:"path"`
			Name string `json:"name"`
			ID   int64  `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		if err := s.pcs.Rename(p.Path, p.Name); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil

	case "files:move", "files:copy":
		p, err := decode[struct {
			Items []pcs.FileTarget `json:"items"`
			Dest  string           `json:"dest"`
		}](raw)
		if err != nil {
			return nil, err
		}
		apply := s.pcs.Copy
		if command == "files:move" {
			apply = s.pcs.Move
		}
		if err := apply(p.Items, p.Dest); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil

	case "files:delete":
		p, err := decode[struct {
			Paths []string `json:"paths"`
		}](raw)
		if err != nil {
			return nil, err
		}
		if err := s.pcs.DeleteFiles(p.Paths); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil

	case "download":
		p, err := decode[struct {
			Items      []transfer.DownloadItemPayload `json:"items"`
			Directory  string                         `json:"directory"`
			SetDefault bool                           `json:"setDefault"`
		}](raw)
		if err != nil {
			return nil, err
		}
		cfg := s.store.LoadSettings()
		dir := cfg.DownloadDir
		if p.Directory != "" {
			if !filepath.IsAbs(p.Directory) {
				return nil, errors.New("请选择有效的下载目录")
			}
			dir = filepath.Clean(p.Directory)
		}
		if err := s.transfers.EnqueueDownloads(p.Items, dir, cfg.DownloadConflict); err != nil {
			return nil, err
		}
		if p.SetDefault && dir != cfg.DownloadDir {
			cfg = s.store.LoadSettings()
			cfg.DownloadDir = dir
			if err := s.store.SaveSettings(cfg); err != nil {
				return map[string]any{"defaultFailed": true}, nil
			}
			s.Emit(map[string]any{"type": "settings", "settings": cfg})
		}
		return map[string]any{"ok": true}, nil

	case "upload:choose":
		p, err := decode[struct {
			Dir    string `json:"dir"`
			Folder bool   `json:"folder"`
		}](raw)
		if err != nil {
			return nil, err
		}
		dlg := s.app.Dialog.OpenFile()
		if w := s.windows.MainWindow(); w != nil {
			dlg.AttachToWindow(w)
		}
		var chosen []string
		if p.Folder {
			dlg.CanChooseDirectories(true).CanChooseFiles(false)
			dir, err := dlg.PromptForSingleSelection()
			if err != nil || dir == "" {
				return []any{}, nil
			}
			chosen = []string{dir}
		} else {
			dlg.CanChooseFiles(true).CanChooseDirectories(false)
			files, err := dlg.PromptForMultipleSelection()
			if err != nil || len(files) == 0 {
				return []any{}, nil
			}
			chosen = files
		}
		cfg := s.store.LoadSettings()
		return s.transfers.EnqueueUploads(chosen, p.Dir, cfg.UploadConflict)

	case "upload:drop":
		p, err := decode[struct {
			Paths []string `json:"paths"`
			Dir   string   `json:"dir"`
		}](raw)
		if err != nil {
			return nil, err
		}
		cfg := s.store.LoadSettings()
		return s.transfers.EnqueueUploads(p.Paths, p.Dir, cfg.UploadConflict)

	case "tasks:list":
		return s.transfers.List(), nil

	case "tasks:batch":
		p, err := decode[struct {
			Action string   `json:"action"`
			Kind   string   `json:"kind"`
			IDs    []string `json:"ids"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.transfers.BatchAction(p.Kind, p.Action, p.IDs), nil

	case "tasks:action":
		p, err := decode[struct {
			ID     string `json:"id"`
			Kind   string `json:"kind"`
			Action string `json:"action"`
		}](raw)
		if err != nil {
			return nil, err
		}
		if err := s.transfers.Action(p.ID, p.Kind, p.Action); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, nil

	case "tasks:open-directory", "tasks:open-file":
		p, err := decode[struct {
			ID    string `json:"id"`
			Kind  string `json:"kind"`
			Group bool   `json:"group"`
		}](raw)
		if err != nil {
			return nil, err
		}
		if p.Kind == "" {
			p.Kind = "download"
		}
		t := s.transfers.Find(p.ID, p.Kind)
		if t == nil || t.LocalPath == "" {
			return nil, errors.New("找不到任务的本地位置")
		}
		if command == "tasks:open-file" {
			target, err := completedTaskPath(t, p.Group)
			if err != nil {
				return nil, err
			}
			return nil, openLocalPath(target)
		}
		dir := t.LocalPath
		if p.Group && t.Group != nil {
			dir = filepath.Dir(t.Group.LocalPath)
		} else if !t.Folder {
			dir = filepath.Dir(t.LocalPath)
		}
		return nil, OpenLocalDirectory(dir)

	case "directory:choose", "directory:pick":
		cfg := s.store.LoadSettings()
		dlg := s.app.Dialog.OpenFile().
			CanChooseDirectories(true).
			CanChooseFiles(false).
			CanCreateDirectories(true).
			SetDirectory(cfg.DownloadDir)
		dir, err := dlg.PromptForSingleSelection()
		if command == "directory:pick" {
			return dir, nil
		}
		if err == nil && dir != "" {
			cfg.DownloadDir = dir
			if serr := s.store.SaveSettings(cfg); serr != nil {
				return nil, serr
			}
			s.Emit(map[string]any{"type": "settings", "settings": cfg})
		}
		return cfg, nil

	case "directory:open":
		cfg := s.store.LoadSettings()
		return "", OpenLocalDirectory(cfg.DownloadDir)

	case "shares:list":
		p, _ := decode[struct {
			Page int `json:"page"`
		}](raw)
		return s.pcs.ListShares(p.Page)

	case "shares:create":
		p, err := decode[struct {
			Paths  []string `json:"paths"`
			Period int      `json:"period"`
			Pwd    string   `json:"pwd"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.CreateShare(p.Paths, p.Period, p.Pwd)

	case "shares:detail":
		p, err := decode[struct {
			ID int64 `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.ShareDetail(p.ID)

	case "shares:cancel":
		p, err := decode[struct {
			ShareIDs []int64 `json:"share_ids"`
		}](raw)
		if err != nil {
			return nil, err
		}
		if err := s.pcs.CancelShares(p.ShareIDs); err != nil {
			return nil, err
		}
		return map[string]any{"success": true}, nil

	case "shares:expire":
		p, err := decode[struct {
			ShareIDs []int64 `json:"share_ids"`
			Days     int     `json:"days"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.ModifyShareExpire(p.ShareIDs, p.Days)

	case "transfers:list":
		return s.sync.ListTransfers(), nil

	case "transfers:preview":
		p, err := decode[struct {
			ShareURL string `json:"share_url"`
			Password string `json:"password"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.pcs.PreviewShare(p.ShareURL, p.Password)

	case "transfers:create":
		p, err := decode[struct {
			ShareURL      string  `json:"share_url"`
			Password      string  `json:"password"`
			SavePath      string  `json:"save_path"`
			SelectedFsIDs []int64 `json:"selected_fs_ids"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.sync.CreateTransfer(p.ShareURL, p.Password, p.SavePath, p.SelectedFsIDs)

	case "transfers:cancel":
		p, err := decode[struct {
			ID string `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.sync.CancelTransfer(p.ID)

	case "transfers:delete":
		p, err := decode[struct {
			ID string `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.sync.DeleteTransfer(p.ID)

	case "subscriptions:list":
		return s.sync.ListSubscriptions(), nil

	case "subscriptions:create":
		p, err := decode[struct {
			Name         string `json:"name"`
			ShareURL     string `json:"share_url"`
			Password     string `json:"password"`
			RemotePath   string `json:"remote_path"`
			IntervalSecs int    `json:"interval_secs"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return s.sync.CreateSubscription(p.Name, p.ShareURL, p.Password, p.RemotePath, p.IntervalSecs)

	case "subscriptions:enable":
		p, err := decode[struct {
			ID string `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.sync.SetSubscriptionEnabled(p.ID, true)

	case "subscriptions:disable":
		p, err := decode[struct {
			ID string `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.sync.SetSubscriptionEnabled(p.ID, false)

	case "subscriptions:trigger":
		p, err := decode[struct {
			ID string `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.sync.TriggerSubscription(p.ID)

	case "subscriptions:delete":
		p, err := decode[struct {
			ID string `json:"id"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.sync.DeleteSubscription(p.ID)

	case "recycle:verify":
		return nil, openBaiduPage(RecycleVerificationFlag)

	case "recycle:list":
		p, _ := decode[struct {
			Page int `json:"page"`
		}](raw)
		return s.pcs.ListRecycle(p.Page)

	case "recycle:restore":
		p, err := decode[struct {
			FsIDs []int64 `json:"fs_ids"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.pcs.RestoreRecycle(p.FsIDs)

	case "recycle:delete":
		p, err := decode[struct {
			FsIDs []int64 `json:"fs_ids"`
		}](raw)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true}, s.pcs.DeleteRecycle(p.FsIDs)

	case "recycle:clear":
		n, err := s.pcs.ClearRecycle()
		if err != nil {
			return nil, err
		}
		return map[string]any{"cleared": n}, nil

	default:
		return nil, errors.New("未知操作")
	}
}
