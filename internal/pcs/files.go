package pcs

import (
	"fmt"
	"path"
	"strings"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
)

func fileEntries(list baidupcs.FileDirectoryList) []FileEntry {
	entries := make([]FileEntry, 0, len(list))
	for _, f := range list {
		if f == nil {
			continue
		}
		entry := FileEntry{
			FsID: f.FsID, Path: f.Path, ServerFilename: f.Filename,
			Size: f.Size, ServerMtime: f.Mtime,
		}
		if f.Isdir {
			entry.Isdir = 1
		}
		entries = append(entries, entry)
	}
	return entries
}

func (c *Client) ListFiles(dir string) ([]FileEntry, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	cleanDir, err := store.RemotePath(dir)
	if err != nil {
		return nil, err
	}
	// The core returns the whole directory. The UI sorts it before paging.
	opts := &baidupcs.OrderOptions{By: baidupcs.OrderByName, Order: baidupcs.OrderAsc}
	rawList, pcsErr := p.FilesDirectoriesList(cleanDir, opts)
	if pcsErr != nil {
		return nil, fmt.Errorf("读取目录失败：%v", pcsErr)
	}

	return fileEntries(rawList), nil
}

func (c *Client) SearchFiles(keyword string) ([]FileEntry, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	key := strings.TrimSpace(keyword)
	if key == "" {
		return nil, fmt.Errorf("请输入搜索内容")
	}
	rawList, pcsErr := p.Search("/", key, true)
	if pcsErr != nil {
		return nil, fmt.Errorf("搜索文件失败：%v", pcsErr)
	}
	return fileEntries(rawList), nil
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
	to, err := store.JoinRemote(path.Dir(from), newName)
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
