package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Settings struct {
	DownloadDir      string `json:"downloadDir"`
	CloseToTray      bool   `json:"closeToTray"`
	FloatEnabled     bool   `json:"floatEnabled"`
	StartAtLogin     bool   `json:"startAtLogin"`
	AutoResume       bool   `json:"autoResume"`
	ConfirmExit      bool   `json:"confirmExit"`
	DownloadConflict string `json:"downloadConflict"`
	UploadConflict   string `json:"uploadConflict"`
}

type Account struct {
	UID        uint64 `json:"uid"`
	Username   string `json:"username"`
	Nickname   string `json:"nickname,omitempty"`
	BDUSS      string `json:"bduss"`
	STOKEN     string `json:"stoken,omitempty"`
	BAIDUID    string `json:"baiduid,omitempty"`
	Cookies    string `json:"cookies,omitempty"`
	TotalSpace int64  `json:"total_space,omitempty"`
	UsedSpace  int64  `json:"used_space,omitempty"`
}

type AccountsData struct {
	ActiveUID uint64    `json:"active_uid"`
	Users     []Account `json:"users"`
}

type Store struct {
	mu      sync.RWMutex
	dataDir string
}

func New(dataDir string) (*Store, error) {
	if dataDir == "" {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		dataDir = filepath.Join(cfgDir, "BaiduPCS-Desktop")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dataDir: dataDir}, nil
}

func (s *Store) Dir() string {
	return s.dataDir
}

func (s *Store) Path(name string) string {
	return filepath.Join(s.dataDir, name)
}

func (s *Store) ReadJSON(name string, target any) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := os.ReadFile(s.Path(name))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func (s *Store) WriteJSON(name string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	target := s.Path(name)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func DefaultSettings() Settings {
	home, _ := os.UserHomeDir()
	dl := filepath.Join(home, "Downloads")
	if home == "" {
		dl = "."
	}
	return Settings{
		DownloadDir:      dl,
		CloseToTray:      true,
		FloatEnabled:     true,
		StartAtLogin:     false,
		AutoResume:       true,
		ConfirmExit:      true,
		DownloadConflict: "auto_rename",
		UploadConflict:   "auto_rename",
	}
}

func (s *Store) LoadSettings() Settings {
	cfg := DefaultSettings()
	if err := s.ReadJSON("settings.json", &cfg); err != nil && !errors.Is(err, os.ErrNotExist) {
		return DefaultSettings()
	}
	if cfg.DownloadDir == "" {
		cfg.DownloadDir = DefaultSettings().DownloadDir
	}
	if cfg.DownloadConflict == "" {
		cfg.DownloadConflict = "auto_rename"
	}
	if cfg.UploadConflict == "" {
		cfg.UploadConflict = "auto_rename"
	}
	return cfg
}

func (s *Store) SaveSettings(cfg Settings) error {
	return s.WriteJSON("settings.json", cfg)
}

func (s *Store) LoadAccounts() AccountsData {
	var data AccountsData
	_ = s.ReadJSON("accounts.json", &data)
	return data
}

func (s *Store) SaveAccounts(data AccountsData) error {
	return s.WriteJSON("accounts.json", data)
}
