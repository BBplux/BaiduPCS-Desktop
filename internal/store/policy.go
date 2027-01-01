package store

import (
	"errors"
	"path"
	"regexp"
	"strings"
)

var (
	invalidNameRe  = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	reservedNameRe = regexp.MustCompile(`^(?i)(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)`)
)

func ValidateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		return "", errors.New("文件或文件夹名称不能为空")
	}
	if len(trimmed) > 255 {
		return "", errors.New("文件或文件夹名称过长")
	}
	if invalidNameRe.MatchString(trimmed) || strings.HasSuffix(trimmed, ".") || reservedNameRe.MatchString(trimmed) {
		return "", errors.New("名称包含不支持的字符或系统保留字")
	}
	return trimmed, nil
}

func RemotePath(raw string) (string, error) {
	if raw == "" {
		return "/", nil
	}
	if strings.ContainsRune(raw, 0) || strings.Contains(raw, "\\") {
		return "", errors.New("网盘路径无效")
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == ".." || seg == "." {
			return "", errors.New("网盘路径不能包含相对目录")
		}
	}
	cleaned := path.Clean("/" + strings.TrimSpace(raw))
	if !strings.HasPrefix(cleaned, "/") {
		cleaned = "/" + cleaned
	}
	return cleaned, nil
}

func JoinRemote(dir, name string) (string, error) {
	base, err := RemotePath(dir)
	if err != nil {
		return "", err
	}
	valid, err := ValidateName(name)
	if err != nil {
		return "", err
	}
	if base == "/" {
		return "/" + valid, nil
	}
	return base + "/" + valid, nil
}
