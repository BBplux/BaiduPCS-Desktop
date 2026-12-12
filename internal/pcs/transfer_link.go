package pcs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
)

var (
	ErrNeedPassword = errors.New("NEED_PASSWORD")
	surlRe          = regexp.MustCompile(`(?i)(?:/s/1|/share/init\?surl=)([A-Za-z0-9_-]+)`)
	ukRe            = regexp.MustCompile(`"uk"\s*:\s*(\d+)`)
	shareIDRe       = regexp.MustCompile(`"shareid"\s*:\s*(\d+)`)
	bdstokenRe      = regexp.MustCompile(`"bdstoken"\s*:\s*"([^"]+)"`)
)

type resolvedShare struct {
	surl     string
	shareID  string
	uk       string
	bdstoken string
	files    []SharedFileItem
	jar      *cookiejar.Jar
}

func extractSurl(rawURL string) (string, error) {
	m := surlRe.FindStringSubmatch(strings.TrimSpace(rawURL))
	if len(m) < 2 {
		return "", errors.New("无法识别有效的百度网盘分享链接")
	}
	return m[1], nil
}

func (c *Client) resolveShare(rawURL, password string) (*resolvedShare, error) {
	_, acc, err := c.PCS()
	if err != nil {
		return nil, err
	}
	surl, err := extractSurl(rawURL)
	if err != nil {
		return nil, err
	}
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 20 * time.Second}
	cookieHeader := BuildCookieHeader(acc)

	// If password provided, verify first to obtain BDCLND cookie.
	if strings.TrimSpace(password) != "" {
		verifyURL := fmt.Sprintf("https://pan.baidu.com/share/verify?surl=%s&t=%d&channel=chunlei&web=1&app_id=250528&clienttype=0",
			url.QueryEscape(surl), time.Now().UnixMilli())
		form := url.Values{}
		form.Set("pwd", strings.TrimSpace(password))
		form.Set("vcode", "")
		form.Set("vcode_str", "")
		vreq, _ := http.NewRequest(http.MethodPost, verifyURL, strings.NewReader(form.Encode()))
		vreq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		vreq.Header.Set("Cookie", cookieHeader)
		vreq.Header.Set("Referer", "https://pan.baidu.com/share/init?surl="+surl)
		vreq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		vresp, err := hc.Do(vreq)
		if err != nil {
			return nil, fmt.Errorf("验证提取码失败：%w", err)
		}
		vbody, _ := io.ReadAll(vresp.Body)
		vresp.Body.Close()
		var vr struct {
			Errno int `json:"errno"`
		}
		if json.Unmarshal(vbody, &vr) == nil && vr.Errno != 0 {
			return nil, fmt.Errorf("提取码验证失败（errno=%d）", vr.Errno)
		}
	}

	pageURL := "https://pan.baidu.com/s/1" + surl
	req, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", mergeCookie(cookieHeader, jar, pageURL))
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("访问分享页面失败：%w", err)
	}
	htmlBytes, _ := io.ReadAll(resp.Body)
	finalURL := resp.Request.URL.String()
	resp.Body.Close()
	html := string(htmlBytes)

	if strings.Contains(finalURL, "/share/init") {
		return nil, ErrNeedPassword
	}

	ukMatch := ukRe.FindStringSubmatch(html)
	sidMatch := shareIDRe.FindStringSubmatch(html)
	if len(ukMatch) < 2 || len(sidMatch) < 2 {
		return nil, errors.New("分享链接已失效或无法解析分享元数据")
	}
	bds := ""
	if bm := bdstokenRe.FindStringSubmatch(html); len(bm) >= 2 {
		bds = bm[1]
	}

	listURL := fmt.Sprintf("https://pan.baidu.com/share/list?uk=%s&shareid=%s&order=other&desc=1&showempty=0&web=1&page=1&num=100&root=1&channel=chunlei&clienttype=0",
		url.QueryEscape(ukMatch[1]), url.QueryEscape(sidMatch[1]))
	lreq, _ := http.NewRequest(http.MethodGet, listURL, nil)
	lreq.Header.Set("Cookie", mergeCookie(cookieHeader, jar, listURL))
	lreq.Header.Set("Referer", pageURL)
	lreq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	lresp, err := hc.Do(lreq)
	if err != nil {
		return nil, fmt.Errorf("获取分享文件列表失败：%w", err)
	}
	lbody, _ := io.ReadAll(lresp.Body)
	lresp.Body.Close()

	var listResp struct {
		Errno int `json:"errno"`
		List  []struct {
			FsID           int64  `json:"fs_id"`
			Path           string `json:"path"`
			ServerFilename string `json:"server_filename"`
			Size           int64  `json:"size"`
			Isdir          int    `json:"isdir"`
		} `json:"list"`
	}
	if err := json.Unmarshal(lbody, &listResp); err != nil {
		return nil, fmt.Errorf("解析分享文件列表失败：%w", err)
	}
	if listResp.Errno != 0 {
		return nil, fmt.Errorf("读取分享文件失败（errno=%d）", listResp.Errno)
	}

	files := make([]SharedFileItem, 0, len(listResp.List))
	for _, f := range listResp.List {
		files = append(files, SharedFileItem{
			FsID:  f.FsID,
			Path:  f.Path,
			Name:  f.ServerFilename,
			Size:  f.Size,
			IsDir: f.Isdir == 1,
		})
	}

	return &resolvedShare{
		surl:     surl,
		shareID:  sidMatch[1],
		uk:       ukMatch[1],
		bdstoken: bds,
		files:    files,
		jar:      jar,
	}, nil
}

func mergeCookie(base string, jar *cookiejar.Jar, rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || jar == nil {
		return base
	}
	extra := jar.Cookies(u)
	if len(extra) == 0 {
		return base
	}
	var parts []string
	if base != "" {
		parts = append(parts, base)
	}
	for _, ck := range extra {
		parts = append(parts, ck.Name+"="+ck.Value)
	}
	return strings.Join(parts, "; ")
}

func (c *Client) PreviewShare(rawURL, password string) (*PreviewShareResult, error) {
	resolved, err := c.resolveShare(rawURL, password)
	if err != nil {
		return nil, err
	}
	return &PreviewShareResult{Files: resolved.files}, nil
}

func (c *Client) TransferShare(rawURL, password, savePath string, selectedFsIDs []int64) (firstName string, total int, err error) {
	p, acc, err := c.PCS()
	if err != nil {
		return "", 0, err
	}
	cleanSave, err := store.RemotePath(savePath)
	if err != nil {
		return "", 0, err
	}
	resolved, err := c.resolveShare(rawURL, password)
	if err != nil {
		return "", 0, err
	}
	if len(resolved.files) == 0 {
		return "", 0, errors.New("该分享下没有可转存的文件")
	}

	ids := selectedFsIDs
	if len(ids) == 0 {
		for _, f := range resolved.files {
			ids = append(ids, f.FsID)
		}
	}
	firstName = resolved.files[0].Name
	if len(ids) > 0 {
		for _, f := range resolved.files {
			if f.FsID == ids[0] {
				firstName = f.Name
				break
			}
		}
	}

	bds := resolved.bdstoken
	if bds == "" {
		bds, _ = p.BDSToken()
	}
	idStrs := make([]string, 0, len(ids))
	for _, id := range ids {
		idStrs = append(idStrs, strconv.FormatInt(id, 10))
	}
	transferURL := fmt.Sprintf("https://pan.baidu.com/share/transfer?shareid=%s&from=%s&ondup=newcopy&async=1&channel=chunlei&web=1&app_id=250528&clienttype=0",
		url.QueryEscape(resolved.shareID), url.QueryEscape(resolved.uk))
	if bds != "" {
		transferURL += "&bdstoken=" + url.QueryEscape(bds)
	}
	form := url.Values{}
	form.Set("fsidlist", "["+strings.Join(idStrs, ",")+"]")
	form.Set("path", cleanSave)

	req, err := http.NewRequest(http.MethodPost, transferURL, strings.NewReader(form.Encode()))
	if err != nil {
		return firstName, len(ids), err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", mergeCookie(BuildCookieHeader(acc), resolved.jar, transferURL))
	req.Header.Set("Referer", "https://pan.baidu.com/s/1"+resolved.surl)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := c.httpCli.Do(req)
	if err != nil {
		return firstName, len(ids), fmt.Errorf("转存请求失败：%w", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var tr struct {
		Errno int `json:"errno"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return firstName, len(ids), fmt.Errorf("解析转存响应失败：%w", err)
	}
	if tr.Errno != 0 {
		return firstName, len(ids), fmt.Errorf("转存失败（errno=%d）", tr.Errno)
	}
	return firstName, len(ids), nil
}
