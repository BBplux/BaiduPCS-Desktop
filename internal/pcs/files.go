package pcs

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
)

func guessCategory(name string, isDir bool) int {
	if isDir {
		return 6
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm", ".m4v", ".ts", ".rmvb":
		return 1
	case ".mp3", ".flac", ".wav", ".aac", ".ogg", ".m4a", ".wma", ".ape":
		return 2
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg", ".ico", ".heic", ".psd", ".raw":
		return 3
	case ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".pdf", ".txt", ".md", ".csv", ".epub", ".wps":
		return 4
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz", ".iso":
		return 5
	default:
		return 6
	}
}

func toFileEntry(f *baidupcs.FileDirectory) FileEntry {
	isdir := 0
	if f.Isdir {
		isdir = 1
	}
	return FileEntry{
		FsID:           f.FsID,
		Path:           f.Path,
		ServerFilename: f.Filename,
		Size:           f.Size,
		Isdir:          isdir,
		Category:       guessCategory(f.Filename, f.Isdir),
		ServerMtime:    f.Mtime,
	}
}

func (c *Client) ListFiles(dir string, page int, order string, desc bool) (*FileListResult, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	cleanDir, err := store.RemotePath(dir)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}

	opts := &baidupcs.OrderOptions{
		By:    baidupcs.OrderByName,
		Order: baidupcs.OrderAsc,
	}
	switch order {
	case "size":
		opts.By = baidupcs.OrderBySize
	case "time":
		opts.By = baidupcs.OrderByTime
	default:
		opts.By = baidupcs.OrderByName
	}
	if desc {
		opts.Order = baidupcs.OrderDesc
	}

	rawList, pcsErr := p.FilesDirectoriesList(cleanDir, opts)
	if pcsErr != nil {
		return nil, fmt.Errorf("读取目录失败：%v", pcsErr)
	}

	entries := make([]FileEntry, 0, len(rawList))
	for _, f := range rawList {
		if f == nil {
			continue
		}
		entries = append(entries, toFileEntry(f))
	}

	// Keep folders first, matching official client order.
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Isdir != entries[j].Isdir {
			return entries[i].Isdir > entries[j].Isdir
		}
		var less bool
		switch order {
		case "size":
			less = entries[i].Size < entries[j].Size
		case "time":
			less = entries[i].ServerMtime < entries[j].ServerMtime
		default:
			less = strings.ToLower(entries[i].ServerFilename) < strings.ToLower(entries[j].ServerFilename)
		}
		if desc {
			return !less
		}
		return less
	})

	const pageSize = 100
	start := (page - 1) * pageSize
	if start >= len(entries) {
		return &FileListResult{List: []FileEntry{}, HasMore: false}, nil
	}
	end := start + pageSize
	hasMore := end < len(entries)
	if end > len(entries) {
		end = len(entries)
	}
	return &FileListResult{
		List:    entries[start:end],
		HasMore: hasMore,
	}, nil
}

func (c *Client) SearchFiles(keyword string, page int) (*FileListResult, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	key := strings.TrimSpace(keyword)
	if key == "" {
		return nil, fmt.Errorf("请输入搜索内容")
	}
	if page < 1 {
		page = 1
	}
	rawList, pcsErr := p.Search("/", key, true)
	if pcsErr != nil {
		return nil, fmt.Errorf("搜索文件失败：%v", pcsErr)
	}
	entries := make([]FileEntry, 0, len(rawList))
	for _, f := range rawList {
		if f != nil {
			entries = append(entries, toFileEntry(f))
		}
	}
	const pageSize = 100
	start := (page - 1) * pageSize
	if start >= len(entries) {
		return &FileListResult{List: []FileEntry{}, HasMore: false}, nil
	}
	end := start + pageSize
	hasMore := end < len(entries)
	if end > len(entries) {
		end = len(entries)
	}
	return &FileListResult{
		List:    entries[start:end],
		HasMore: hasMore,
	}, nil
}

func (c *Client) Mkdir(dir, name string) error {
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	target, err := store.JoinRemote(dir, name)
	if err != nil {
		return err
	}
	if pcsErr := p.Mkdir(target); pcsErr != nil {
		return fmt.Errorf("新建文件夹失败：%v", pcsErr)
	}
	return nil
}

func (c *Client) Rename(remotePath, newName string) error {
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	from, err := store.RemotePath(remotePath)
	if err != nil {
		return err
	}
	valid, err := store.ValidateName(newName)
	if err != nil {
		return err
	}
	idx := strings.LastIndex(from, "/")
	parent := "/"
	if idx > 0 {
		parent = from[:idx]
	}
	to, err := store.JoinRemote(parent, valid)
	if err != nil {
		return err
	}
	if pcsErr := p.Rename(from, to); pcsErr != nil {
		return fmt.Errorf("重命名失败：%v", pcsErr)
	}
	return nil
}

type FileTarget struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

func destinationPairs(items []FileTarget, dest string) ([]*baidupcs.CpMvJSON, error) {
	if len(items) == 0 || dest == "" {
		return nil, fmt.Errorf("请选择源文件和目标文件夹")
	}
	cleanDest, err := store.RemotePath(dest)
	if err != nil {
		return nil, err
	}
	pairs := make([]*baidupcs.CpMvJSON, 0, len(items))
	for _, it := range items {
		from, err := store.RemotePath(it.Path)
		if err != nil {
			return nil, err
		}
		if from == "/" || cleanDest == from || strings.HasPrefix(cleanDest, from+"/") {
			return nil, fmt.Errorf("目标不能是源文件夹或其子目录")
		}
		to, err := store.JoinRemote(cleanDest, it.Name)
		if err != nil {
			return nil, err
		}
		if from == to {
			return nil, fmt.Errorf("目标文件夹与原文件夹相同")
		}
		pairs = append(pairs, &baidupcs.CpMvJSON{From: from, To: to})
	}
	return pairs, nil
}

func (c *Client) Copy(items []FileTarget, dest string) error {
	pairs, err := destinationPairs(items, dest)
	if err != nil {
		return err
	}
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	if pcsErr := p.Copy(pairs...); pcsErr != nil {
		return fmt.Errorf("复制失败：%v", pcsErr)
	}
	return nil
}

func (c *Client) Move(items []FileTarget, dest string) error {
	pairs, err := destinationPairs(items, dest)
	if err != nil {
		return err
	}
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	if pcsErr := p.Move(pairs...); pcsErr != nil {
		return fmt.Errorf("移动失败：%v", pcsErr)
	}
	return nil
}

func (c *Client) DeleteFiles(paths []string) error {
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	if len(paths) == 0 || len(paths) > 1000 {
		return fmt.Errorf("请选择要删除的文件")
	}
	clean := make([]string, 0, len(paths))
	for _, raw := range paths {
		cp, err := store.RemotePath(raw)
		if err != nil {
			return err
		}
		if cp == "/" {
			return fmt.Errorf("不能删除网盘根目录")
		}
		clean = append(clean, cp)
	}
	if pcsErr := p.Remove(clean...); pcsErr != nil {
		return fmt.Errorf("删除文件失败：%v", pcsErr)
	}
	return nil
}
