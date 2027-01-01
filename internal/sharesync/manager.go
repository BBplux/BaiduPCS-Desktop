package sharesync

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/BBplux/BaiduPCS-Desktop/internal/pcs"
	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
)

type ShareTransferTask struct {
	ID               string `json:"id"`
	ShareURL         string `json:"share_url"`
	SavePath         string `json:"save_path"`
	Status           string `json:"status"`
	Error            string `json:"error,omitempty"`
	TransferredCount int    `json:"transferred_count"`
	TotalCount       int    `json:"total_count"`
	CreatedAt        int64  `json:"created_at"`
	UpdatedAt        int64  `json:"updated_at"`
	FileName         string `json:"file_name,omitempty"`
}

type ShareTransferListResult struct {
	Tasks []ShareTransferTask `json:"tasks"`
	Total int                 `json:"total"`
}

type SubscriptionTarget struct {
	Kind       string `json:"kind"`
	RemotePath string `json:"remote_path,omitempty"`
	LocalPath  string `json:"local_path,omitempty"`
}

type PollConfig struct {
	Enabled      bool   `json:"enabled"`
	Mode         string `json:"mode"`
	IntervalSecs int    `json:"interval_secs"`
}

type ShareSubscriptionItem struct {
	ID                string               `json:"id"`
	Name              string               `json:"name"`
	ShareURL          string               `json:"share_url"`
	Password          string               `json:"password,omitempty"`
	Targets           []SubscriptionTarget `json:"targets"`
	Enabled           bool                 `json:"enabled"`
	LinkInvalid       bool                 `json:"link_invalid"`
	LinkInvalidReason string               `json:"link_invalid_reason,omitempty"`
	PollConfig        *PollConfig          `json:"poll_config,omitempty"`
	CreatedAt         string               `json:"created_at"`
	UpdatedAt         string               `json:"updated_at"`
	LastSyncUnix      int64                `json:"last_sync_unix,omitempty"`
}

type Manager struct {
	mu            sync.Mutex
	store         *store.Store
	client        *pcs.Client
	transfers     []*ShareTransferTask
	subscriptions []*ShareSubscriptionItem
	seq           int64
	stopCh        chan struct{}
}

func NewManager(st *store.Store, cli *pcs.Client) *Manager {
	m := &Manager{
		store:  st,
		client: cli,
		stopCh: make(chan struct{}),
	}
	_ = st.ReadJSON("transfers.json", &m.transfers)
	_ = st.ReadJSON("subscriptions.json", &m.subscriptions)
	go m.pollLoop()
	return m
}

func (m *Manager) Stop() {
	select {
	case <-m.stopCh:
	default:
		close(m.stopCh)
	}
}

func (m *Manager) nextID(prefix string) string {
	m.seq++
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), m.seq)
}

func (m *Manager) ListTransfers() ShareTransferListResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ShareTransferTask, len(m.transfers))
	for i, t := range m.transfers {
		out[i] = *t
	}
	return ShareTransferListResult{Tasks: out, Total: len(out)}
}

func (m *Manager) CreateTransfer(shareURL, password, savePath string, selectedFsIDs []int64) (map[string]any, error) {
	if strings.TrimSpace(shareURL) == "" {
		return nil, errors.New("请输入分享链接")
	}
	cleanSave, err := store.RemotePath(savePath)
	if err != nil {
		return nil, err
	}
	firstName, total, err := m.client.TransferShare(shareURL, password, cleanSave, selectedFsIDs)
	if errors.Is(err, pcs.ErrNeedPassword) {
		return map[string]any{"need_password": true}, nil
	}

	now := time.Now().Unix()
	m.mu.Lock()
	task := &ShareTransferTask{
		ID:               m.nextID("tr"),
		ShareURL:         strings.TrimSpace(shareURL),
		SavePath:         cleanSave,
		Status:           "completed",
		TransferredCount: total,
		TotalCount:       total,
		CreatedAt:        now,
		UpdatedAt:        now,
		FileName:         firstName,
	}
	if err != nil {
		task.Status = "transfer_failed"
		task.Error = err.Error()
		task.TransferredCount = 0
	}
	m.transfers = append([]*ShareTransferTask{task}, m.transfers...)
	_ = m.store.WriteJSON("transfers.json", m.transfers)
	m.mu.Unlock()

	if err != nil {
		return nil, err
	}
	return map[string]any{
		"task_id":       task.ID,
		"status":        task.Status,
		"need_password": false,
	}, nil
}

func (m *Manager) CancelTransfer(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("转存任务 ID 无效")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.transfers {
		if t.ID == id {
			t.Status = "cancelled"
			t.UpdatedAt = time.Now().Unix()
			_ = m.store.WriteJSON("transfers.json", m.transfers)
			return nil
		}
	}
	return errors.New("转存记录不存在")
}

func (m *Manager) DeleteTransfer(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("转存任务 ID 无效")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, t := range m.transfers {
		if t.ID == id {
			m.transfers = append(m.transfers[:i], m.transfers[i+1:]...)
			_ = m.store.WriteJSON("transfers.json", m.transfers)
			return nil
		}
	}
	return errors.New("转存记录不存在")
}

func (m *Manager) ListSubscriptions() []ShareSubscriptionItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ShareSubscriptionItem, len(m.subscriptions))
	for i, s := range m.subscriptions {
		out[i] = *s
	}
	return out
}

func (m *Manager) CreateSubscription(name, shareURL, password, remotePath string, intervalSecs int) (*ShareSubscriptionItem, error) {
	name = strings.TrimSpace(name)
	shareURL = strings.TrimSpace(shareURL)
	if name == "" {
		return nil, errors.New("请输入订阅名称")
	}
	if shareURL == "" {
		return nil, errors.New("请输入分享链接")
	}
	cleanSave, err := store.RemotePath(remotePath)
	if err != nil {
		return nil, err
	}
	if intervalSecs < 300 {
		intervalSecs = 3600
	}
	nowStr := time.Now().Format(time.RFC3339)
	m.mu.Lock()
	item := &ShareSubscriptionItem{
		ID:       m.nextID("sub"),
		Name:     name,
		ShareURL: shareURL,
		Password: strings.TrimSpace(password),
		Targets: []SubscriptionTarget{
			{Kind: "netdisk", RemotePath: cleanSave},
		},
		Enabled: true,
		PollConfig: &PollConfig{
			Enabled:      true,
			Mode:         "interval",
			IntervalSecs: intervalSecs,
		},
		CreatedAt: nowStr,
		UpdatedAt: nowStr,
	}
	m.subscriptions = append([]*ShareSubscriptionItem{item}, m.subscriptions...)
	_ = m.store.WriteJSON("subscriptions.json", m.subscriptions)
	cp := *item
	m.mu.Unlock()
	return &cp, nil
}

func (m *Manager) SetSubscriptionEnabled(id string, enabled bool) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("订阅 ID 无效")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.subscriptions {
		if s.ID == id {
			s.Enabled = enabled
			s.UpdatedAt = time.Now().Format(time.RFC3339)
			_ = m.store.WriteJSON("subscriptions.json", m.subscriptions)
			return nil
		}
	}
	return errors.New("订阅不存在")
}

func (m *Manager) TriggerSubscription(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("订阅 ID 无效")
	}
	m.mu.Lock()
	var target *ShareSubscriptionItem
	for _, s := range m.subscriptions {
		if s.ID == id {
			cp := *s
			target = &cp
			break
		}
	}
	m.mu.Unlock()
	if target == nil {
		return errors.New("订阅不存在")
	}
	return m.syncOne(target)
}

func (m *Manager) DeleteSubscription(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("订阅 ID 无效")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, s := range m.subscriptions {
		if s.ID == id {
			m.subscriptions = append(m.subscriptions[:i], m.subscriptions[i+1:]...)
			_ = m.store.WriteJSON("subscriptions.json", m.subscriptions)
			return nil
		}
	}
	return errors.New("订阅不存在")
}

func (m *Manager) syncOne(sub *ShareSubscriptionItem) error {
	savePath := "/"
	if len(sub.Targets) > 0 && sub.Targets[0].RemotePath != "" {
		savePath = sub.Targets[0].RemotePath
	}
	_, _, err := m.client.TransferShare(sub.ShareURL, sub.Password, savePath, nil)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.subscriptions {
		if s.ID == sub.ID {
			s.LastSyncUnix = time.Now().Unix()
			s.UpdatedAt = time.Now().Format(time.RFC3339)
			if err != nil {
				s.LinkInvalid = true
				s.LinkInvalidReason = err.Error()
			} else {
				s.LinkInvalid = false
				s.LinkInvalidReason = ""
			}
			_ = m.store.WriteJSON("subscriptions.json", m.subscriptions)
			break
		}
	}
	return err
}

func (m *Manager) pollLoop() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			if m.client.CurrentAccount() == nil {
				continue
			}
			now := time.Now().Unix()
			m.mu.Lock()
			var due []*ShareSubscriptionItem
			for _, s := range m.subscriptions {
				if !s.Enabled || s.LinkInvalid {
					continue
				}
				interval := int64(3600)
				if s.PollConfig != nil && s.PollConfig.IntervalSecs > 0 {
					interval = int64(s.PollConfig.IntervalSecs)
				}
				if now-s.LastSyncUnix >= interval {
					cp := *s
					due = append(due, &cp)
				}
			}
			m.mu.Unlock()
			for _, sub := range due {
				_ = m.syncOne(sub)
			}
		}
	}
}
