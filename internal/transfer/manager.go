package transfer

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BBplux/BaiduPCS-Desktop/internal/pcs"
	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
)

type TaskFolder struct {
	ID         string `json:"id"`
	RemotePath string `json:"remote_path"`
	LocalPath  string `json:"local_path"`
}

type Task struct {
	Group          *TaskFolder `json:"group,omitempty"`
	ID             string      `json:"id"`
	Kind           string      `json:"kind"` // "download" | "upload"
	RemotePath     string      `json:"remote_path"`
	LocalPath      string      `json:"local_path"`
	TotalSize      int64       `json:"total_size"`
	DownloadedSize int64       `json:"downloaded_size,omitempty"`
	UploadedSize   int64       `json:"uploaded_size,omitempty"`
	Speed          int64       `json:"speed"`
	Status         string      `json:"status"`
	Error          string      `json:"error,omitempty"`
	FailureReason  string      `json:"failure_reason,omitempty"`
	CompletedAt    *int64      `json:"completed_at,omitempty"`
	Folder         bool        `json:"folder,omitempty"`
	FsID           int64       `json:"fs_id,omitempty"`
	Conflict       string      `json:"conflict,omitempty"`
}

type DownloadItemPayload struct {
	FsID  int64  `json:"fs_id"`
	Path  string `json:"path"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	IsDir bool   `json:"is_dir"`
}

type BatchResult struct {
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
}

type Manager struct {
	mu       sync.Mutex
	store    *store.Store
	client   *pcs.Client
	tasks    []*Task
	cancels  map[string]context.CancelFunc
	onChange func([]Task)
	seq      int64
	stopCh   chan struct{}
	httpCli  *http.Client
}

func NewManager(st *store.Store, cli *pcs.Client, onChange func([]Task)) *Manager {
	m := &Manager{
		store:    st,
		client:   cli,
		cancels:  make(map[string]context.CancelFunc),
		onChange: onChange,
		stopCh:   make(chan struct{}),
		httpCli:  &http.Client{Timeout: 0},
	}
	m.load()
	go m.tickerLoop()
	return m
}

func (m *Manager) Stop() {
	select {
	case <-m.stopCh:
	default:
		close(m.stopCh)
	}
	m.mu.Lock()
	for id, cancel := range m.cancels {
		cancel()
		delete(m.cancels, id)
	}
	for _, t := range m.tasks {
		if t.Status == "downloading" || t.Status == "uploading" || t.Status == "queued" || t.Status == "pending" {
			t.Status = "paused"
			t.Speed = 0
		}
	}
	m.persistLocked()
	m.mu.Unlock()
}

func (m *Manager) load() {
	var saved []*Task
	if err := m.store.ReadJSON("tasks.json", &saved); err == nil {
		for _, t := range saved {
			if t.Status == "downloading" || t.Status == "uploading" || t.Status == "queued" || t.Status == "pending" {
				t.Status = "paused"
				t.Speed = 0
			}
		}
		m.tasks = saved
	}
}

func (m *Manager) persistLocked() {
	_ = m.store.WriteJSON("tasks.json", m.tasks)
}

func (m *Manager) snapshotLocked() []Task {
	out := make([]Task, len(m.tasks))
	for i, t := range m.tasks {
		out[i] = *t
	}
	return out
}

func (m *Manager) emitLocked() {
	if m.onChange == nil {
		return
	}
	snap := m.snapshotLocked()
	go m.onChange(snap)
}

func (m *Manager) nextID(prefix string) string {
	seq := atomic.AddInt64(&m.seq, 1)
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), seq)
}

func (m *Manager) List() []Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

func (m *Manager) ClearOnLogout() {
	m.mu.Lock()
	for id, cancel := range m.cancels {
		cancel()
		delete(m.cancels, id)
	}
	for _, t := range m.tasks {
		if t.Status == "downloading" || t.Status == "uploading" || t.Status == "queued" || t.Status == "pending" {
			t.Status = "paused"
			t.Speed = 0
		}
	}
	m.persistLocked()
	m.emitLocked()
	m.mu.Unlock()
}

func (m *Manager) Find(id, kind string) *Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.tasks {
		if t.ID == id && (kind == "" || t.Kind == kind) {
			cp := *t
			return &cp
		}
	}
	return nil
}

func (m *Manager) AutoResumeIfEnabled() {
	cfg := m.store.LoadSettings()
	if !cfg.AutoResume {
		return
	}
	m.mu.Lock()
	for _, t := range m.tasks {
		if t.Status == "paused" {
			t.Status = "queued"
		}
	}
	m.persistLocked()
	m.emitLocked()
	m.mu.Unlock()
	m.schedule()
}

func folderFiles(root string, list func(string) (baidupcs.FileDirectoryList, error)) (baidupcs.FileDirectoryList, error) {
	var files baidupcs.FileDirectoryList
	dirs := []string{root}
	seen := map[string]bool{root: true}
	for len(dirs) > 0 {
		dir := dirs[len(dirs)-1]
		dirs = dirs[:len(dirs)-1]
		entries, err := list(dir)
		if err != nil {
			return nil, err
		}
		for _, item := range entries {
			if item == nil {
				continue
			}
			canonical, err := store.RemotePath(item.Path)
			if err != nil || canonical != item.Path || path.Dir(canonical) != dir || !filepath.IsLocal(filepath.FromSlash(strings.TrimPrefix(canonical, strings.TrimSuffix(root, "/")+"/"))) {
				return nil, errors.New("网盘文件夹返回了无效的子项路径")
			}
			if seen[canonical] {
				continue
			}
			seen[canonical] = true
			if item.Isdir {
				dirs = append(dirs, canonical)
			} else {
				files = append(files, item)
			}
		}
	}
	return files, nil
}

func (m *Manager) EnqueueDownloads(items []DownloadItemPayload, targetDir, conflict string) error {
	if len(items) == 0 || len(items) > 1000 {
		return errors.New("请选择要下载的文件")
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return fmt.Errorf("无法访问下载目录：%w", err)
	}
	p, _, err := m.client.PCS()
	if err != nil {
		return err
	}

	var expanded []*Task
	for _, item := range items {
		cleanRemote, err := store.RemotePath(item.Path)
		if err != nil {
			return err
		}
		if item.IsDir {
			subList, err := folderFiles(cleanRemote, func(dir string) (baidupcs.FileDirectoryList, error) {
				list, pcsErr := p.FilesDirectoriesList(dir, baidupcs.DefaultOrderOptions)
				if pcsErr != nil {
					return nil, errors.New("读取网盘文件夹失败：" + dir)
				}
				return list, nil
			})
			if err != nil {
				return err
			}
			group := &TaskFolder{m.nextID("folder"), cleanRemote, filepath.Join(targetDir, item.Name)}
			for _, f := range subList {
				if f == nil || f.Isdir {
					continue
				}
				rel := strings.TrimPrefix(f.Path, cleanRemote)
				rel = strings.TrimLeft(rel, "/")
				local := filepath.Join(targetDir, item.Name, filepath.FromSlash(rel))
				expanded = append(expanded, &Task{
					Group: group, ID: m.nextID("dl"),
					Kind:       "download",
					RemotePath: f.Path,
					LocalPath:  local,
					TotalSize:  f.Size,
					Status:     "queued",
					FsID:       f.FsID,
					Conflict:   conflict,
				})
			}
		} else {
			local := filepath.Join(targetDir, item.Name)
			expanded = append(expanded, &Task{
				ID:         m.nextID("dl"),
				Kind:       "download",
				RemotePath: cleanRemote,
				LocalPath:  local,
				TotalSize:  item.Size,
				Status:     "queued",
				FsID:       item.FsID,
				Conflict:   conflict,
			})
		}
	}

	if len(expanded) == 0 {
		return errors.New("所选文件夹中没有可下载的文件")
	}

	m.mu.Lock()
	m.tasks = append(expanded, m.tasks...)
	m.persistLocked()
	m.emitLocked()
	m.mu.Unlock()
	m.schedule()
	return nil
}

func (m *Manager) EnqueueUploads(localPaths []string, remoteDir, conflict string) ([]Task, error) {
	if len(localPaths) == 0 || len(localPaths) > 1000 {
		return nil, errors.New("请选择要上传的文件")
	}
	cleanDir, err := store.RemotePath(remoteDir)
	if err != nil {
		return nil, err
	}
	if _, _, err := m.client.PCS(); err != nil {
		return nil, err
	}

	var added []*Task
	for _, lp := range localPaths {
		if !filepath.IsAbs(lp) {
			return nil, errors.New("本地文件路径无效")
		}
		stat, err := os.Stat(lp)
		if err != nil {
			return nil, fmt.Errorf("无法读取本地文件：%w", err)
		}
		if stat.IsDir() {
			rootName := filepath.Base(lp)
			group := &TaskFolder{m.nextID("folder"), strings.TrimSuffix(cleanDir, "/") + "/" + rootName, lp}
			walkErr := filepath.WalkDir(lp, func(cur string, d os.DirEntry, werr error) error {
				if werr != nil {
					return werr
				}
				if d.IsDir() {
					return nil
				}
				info, ierr := d.Info()
				if ierr != nil {
					return ierr
				}
				rel, rerr := filepath.Rel(lp, cur)
				if rerr != nil {
					return rerr
				}
				rem := strings.TrimSuffix(cleanDir, "/") + "/" + rootName + "/" + filepath.ToSlash(rel)
				added = append(added, &Task{
					Group: group, ID: m.nextID("ul"),
					Kind:       "upload",
					RemotePath: rem,
					LocalPath:  cur,
					TotalSize:  info.Size(),
					Status:     "queued",
					Conflict:   conflict,
				})
				return nil
			})
			if walkErr != nil {
				return nil, walkErr
			}
		} else {
			rem, err := store.JoinRemote(cleanDir, filepath.Base(lp))
			if err != nil {
				return nil, err
			}
			added = append(added, &Task{
				ID:         m.nextID("ul"),
				Kind:       "upload",
				RemotePath: rem,
				LocalPath:  lp,
				TotalSize:  stat.Size(),
				Status:     "queued",
				Conflict:   conflict,
			})
		}
	}

	if len(added) == 0 {
		return nil, errors.New("所选文件夹中没有可上传的文件")
	}

	m.mu.Lock()
	m.tasks = append(added, m.tasks...)
	m.persistLocked()
	m.emitLocked()
	res := make([]Task, len(added))
	for i, t := range added {
		res[i] = *t
	}
	m.mu.Unlock()
	m.schedule()
	return res, nil
}

func (m *Manager) Action(id, kind, action string) error {
	m.mu.Lock()
	idx := -1
	for i, t := range m.tasks {
		if t.ID == id && t.Kind == kind {
			idx = i
			break
		}
	}
	if idx == -1 {
		m.mu.Unlock()
		return errors.New("传输任务不存在")
	}
	t := m.tasks[idx]
	switch action {
	case "pause":
		if cancel, ok := m.cancels[t.ID]; ok {
			cancel()
			delete(m.cancels, t.ID)
		}
		if t.Status == "downloading" || t.Status == "uploading" || t.Status == "queued" || t.Status == "pending" {
			t.Status = "paused"
			t.Speed = 0
		}
	case "resume":
		if t.Status == "paused" || t.Status == "failed" || t.Status == "cancelled" {
			t.Error = ""
			t.FailureReason = ""
			t.Status = "queued"
		}
	case "delete":
		if cancel, ok := m.cancels[t.ID]; ok {
			cancel()
			delete(m.cancels, t.ID)
		}
		m.tasks = append(m.tasks[:idx], m.tasks[idx+1:]...)
	default:
		m.mu.Unlock()
		return errors.New("不支持的传输操作")
	}
	m.persistLocked()
	m.emitLocked()
	m.mu.Unlock()
	if action == "resume" || action == "pause" || action == "delete" {
		m.schedule()
	}
	return nil
}

func (m *Manager) BatchAction(kind, action string, ids []string) BatchResult {
	res := BatchResult{}
	for _, id := range ids {
		if err := m.Action(id, kind, action); err != nil {
			res.Failed++
		} else {
			res.Succeeded++
		}
	}
	return res
}

func (m *Manager) tickerLoop() {
	ticker := time.NewTicker(800 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.mu.Lock()
			hasActive := len(m.cancels) > 0
			if hasActive {
				m.emitLocked()
			}
			m.mu.Unlock()
		}
	}
}

func (m *Manager) schedule() {
	const maxConcurrentPerKind = 2
	m.mu.Lock()
	activeCount := map[string]int{"download": 0, "upload": 0}
	for _, t := range m.tasks {
		if t.Status == "downloading" || t.Status == "uploading" {
			activeCount[t.Kind]++
		}
	}
	var toStart []*Task
	for _, t := range m.tasks {
		if t.Status != "queued" {
			continue
		}
		if activeCount[t.Kind] >= maxConcurrentPerKind {
			continue
		}
		if t.Kind == "download" {
			t.Status = "downloading"
		} else {
			t.Status = "uploading"
		}
		activeCount[t.Kind]++
		ctx, cancel := context.WithCancel(context.Background())
		m.cancels[t.ID] = cancel
		toStart = append(toStart, t)
		go m.runTask(ctx, t)
	}
	if len(toStart) > 0 {
		m.persistLocked()
		m.emitLocked()
	}
	m.mu.Unlock()
}

func (m *Manager) runTask(ctx context.Context, t *Task) {
	var err error
	if t.Kind == "download" {
		err = m.runDownload(ctx, t)
	} else {
		err = m.runUpload(ctx, t)
	}

	m.mu.Lock()
	delete(m.cancels, t.ID)
	t.Speed = 0
	if errors.Is(err, context.Canceled) {
		if t.Status == "downloading" || t.Status == "uploading" {
			t.Status = "paused"
		}
	} else if err != nil {
		t.Status = "failed"
		t.Error = err.Error()
		t.FailureReason = err.Error()
	} else {
		now := time.Now().Unix()
		t.CompletedAt = &now
		if t.Status != "rapid_upload_success" && t.Status != "skipped" {
			t.Status = "completed"
		}
	}
	m.persistLocked()
	m.emitLocked()
	m.mu.Unlock()
	m.schedule()
}

func resolveDownloadConflict(localPath, conflict string) (finalPath string, skip bool) {
	if _, err := os.Stat(localPath); errors.Is(err, os.ErrNotExist) {
		return localPath, false
	}
	switch conflict {
	case "skip":
		return localPath, true
	case "overwrite":
		return localPath, false
	default:
		ext := filepath.Ext(localPath)
		base := strings.TrimSuffix(localPath, ext)
		for i := 1; i < 10000; i++ {
			cand := fmt.Sprintf("%s (%d)%s", base, i, ext)
			if _, err := os.Stat(cand); errors.Is(err, os.ErrNotExist) {
				return cand, false
			}
		}
		return localPath, false
	}
}

func (m *Manager) runDownload(ctx context.Context, t *Task) error {
	p, _, err := m.client.PCS()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(t.LocalPath), 0o755); err != nil {
		return err
	}

	tmpPath := t.LocalPath + ".pcsdownload"
	var offset int64
	if st, err := os.Stat(tmpPath); err == nil {
		offset = st.Size()
	} else {
		finalPath, skip := resolveDownloadConflict(t.LocalPath, t.Conflict)
		if skip {
			m.mu.Lock()
			t.Status = "skipped"
			t.DownloadedSize = t.TotalSize
			m.mu.Unlock()
			return nil
		}
		m.mu.Lock()
		t.LocalPath = finalPath
		m.mu.Unlock()
		tmpPath = finalPath + ".pcsdownload"
	}

	var resp *http.Response
	err = p.DownloadFile(t.RemotePath, func(endpoint string, jar http.CookieJar) error {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if e != nil {
			return errors.New("下载地址无效")
		}
		if offset > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
		}
		client := *m.httpCli
		client.Jar = jar
		resp, e = client.Do(req)
		if e != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.New("下载连接失败，请重试")
		}
		return nil
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("下载请求失败（HTTP %d）", resp.StatusCode)
	}
	expected := t.TotalSize
	if resp.StatusCode == http.StatusPartialContent {
		var start, end, total int64
		n, e := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &start, &end, &total)
		if e != nil || n != 3 || start != offset || start > end || end != total-1 || (expected > 0 && total != expected) {
			return errors.New("下载范围不匹配，请重试")
		}
		expected = total
	} else {
		offset = 0
	}
	if expected > 0 && resp.ContentLength >= 0 && offset+resp.ContentLength != expected {
		return errors.New("下载内容长度不匹配，请重试")
	}

	flags := os.O_CREATE | os.O_WRONLY
	if resp.StatusCode == http.StatusPartialContent && offset > 0 {
		flags |= os.O_APPEND
	} else {
		offset = 0
		flags |= os.O_TRUNC
	}

	if resp.ContentLength > 0 {
		m.mu.Lock()
		t.TotalSize = offset + resp.ContentLength
		t.DownloadedSize = offset
		m.mu.Unlock()
	}

	f, err := os.OpenFile(tmpPath, flags, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 256*1024)
	downloaded := offset
	lastTick := time.Now()
	lastBytes := downloaded

	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			downloaded += int64(n)
			now := time.Now()
			dt := now.Sub(lastTick).Seconds()
			if dt >= 0.4 {
				spd := int64(float64(downloaded-lastBytes) / dt)
				m.mu.Lock()
				t.DownloadedSize = downloaded
				t.Speed = spd
				m.mu.Unlock()
				lastTick = now
				lastBytes = downloaded
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if expected > 0 && downloaded != expected {
		return errors.New("下载内容不完整，请重试")
	}
	if err := f.Close(); err != nil {
		return err
	}
	m.mu.Lock()
	t.DownloadedSize = downloaded
	if t.TotalSize == 0 {
		t.TotalSize = downloaded
	}
	m.mu.Unlock()
	return os.Rename(tmpPath, t.LocalPath)
}

func (m *Manager) runUpload(ctx context.Context, t *Task) error {
	p, _, err := m.client.PCS()
	if err != nil {
		return err
	}
	f, err := os.Open(t.LocalPath)
	if err != nil {
		return err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		return err
	}
	fileSize := stat.Size()
	m.mu.Lock()
	t.TotalSize = fileSize
	m.mu.Unlock()

	const chunkSize int64 = 4 * 1024 * 1024 // 4MB standard slice
	fullHash := md5.New()
	crcHash := crc32.NewIEEE()
	sliceHash := md5.New()
	var blockList []string

	buf := make([]byte, chunkSize)
	var readTotal int64
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		n, rerr := io.ReadFull(f, buf)
		if n > 0 {
			chunk := buf[:n]
			fullHash.Write(chunk)
			crcHash.Write(chunk)
			if readTotal == 0 {
				limit := n
				if limit > 256*1024 {
					limit = 256 * 1024
				}
				sliceHash.Write(chunk[:limit])
			}
			cm := md5.Sum(chunk)
			blockList = append(blockList, hex.EncodeToString(cm[:]))
			readTotal += int64(n)
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if len(blockList) == 0 {
		emptySum := md5.Sum(nil)
		blockList = []string{hex.EncodeToString(emptySum[:])}
	}

	contentMD5 := hex.EncodeToString(fullHash.Sum(nil))
	sliceMD5 := hex.EncodeToString(sliceHash.Sum(nil))
	crcStr := strconv.FormatUint(uint64(crcHash.Sum32()), 10)

	policy := "newcopy"
	if t.Conflict == "overwrite" {
		policy = "overwrite"
	}

	// Step 1: Precreate (also attempts rapid upload).
	rc, pcsErr := p.PrepareUploadPrecreate(t.RemotePath, contentMD5, sliceMD5, crcStr, fileSize, blockList)
	if pcsErr != nil {
		return fmt.Errorf("预创建上传任务失败：%v", pcsErr)
	}
	preBody, _ := io.ReadAll(rc)
	rc.Close()

	var pre struct {
		Errno      int    `json:"errno"`
		ReturnType int    `json:"return_type"`
		UploadID   string `json:"uploadid"`
		BlockList  []int  `json:"block_list"`
	}
	if err := json.Unmarshal(preBody, &pre); err != nil {
		return fmt.Errorf("解析预创建响应失败：%w", err)
	}
	if pre.Errno != 0 {
		return fmt.Errorf("预创建上传失败（errno=%d）", pre.Errno)
	}
	if pre.ReturnType == 2 {
		m.mu.Lock()
		t.UploadedSize = fileSize
		t.Status = "rapid_upload_success"
		m.mu.Unlock()
		return nil
	}

	// Step 2: Upload each slice.
	checksumMap := make(map[int]string, len(blockList))
	for i, bmd5 := range blockList {
		checksumMap[i] = bmd5
	}
	needParts := pre.BlockList
	if len(needParts) == 0 {
		for i := range blockList {
			needParts = append(needParts, i)
		}
	}

	var uploaded int64
	lastTick := time.Now()
	lastBytes := int64(0)
	for _, seq := range needParts {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		offset := int64(seq) * chunkSize
		partLen := chunkSize
		if offset+partLen > fileSize {
			partLen = fileSize - offset
		}
		partBuf := make([]byte, partLen)
		if _, err := f.ReadAt(partBuf, offset); err != nil && err != io.EOF {
			return err
		}

		partMD5, uerr := p.UploadTmpFile(pre.UploadID, t.RemotePath, seq, offset, func(uploadURL string, jar http.CookieJar) (*http.Response, error) {
			var body bytes.Buffer
			mw := multipart.NewWriter(&body)
			fw, err := mw.CreateFormFile("file", filepath.Base(t.LocalPath))
			if err != nil {
				return nil, err
			}
			if _, err := fw.Write(partBuf); err != nil {
				return nil, err
			}
			_ = mw.Close()

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, &body)
			if err != nil {
				return nil, err
			}
			req.Header.Set("Content-Type", mw.FormDataContentType())
			hc := &http.Client{Jar: jar}
			return hc.Do(req)
		})
		if uerr != nil {
			return fmt.Errorf("上传分片 %d 失败：%v", seq, uerr)
		}
		if partMD5 != "" {
			checksumMap[seq] = partMD5
		}
		uploaded += partLen
		now := time.Now()
		dt := now.Sub(lastTick).Seconds()
		spd := int64(0)
		if dt > 0 {
			spd = int64(float64(uploaded-lastBytes) / dt)
		}
		m.mu.Lock()
		t.UploadedSize = uploaded
		t.Speed = spd
		m.mu.Unlock()
		lastTick = now
		lastBytes = uploaded
	}

	// Step 3: Merge slices into final file.
	if cerr := p.UploadCreateSuperFile(pre.UploadID, policy, fileSize, t.RemotePath, checksumMap); cerr != nil {
		return fmt.Errorf("合并上传分片失败：%v", cerr)
	}
	m.mu.Lock()
	t.UploadedSize = fileSize
	m.mu.Unlock()
	return nil
}
