package pcs

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

type qrSession struct {
	sign      string
	createdAt time.Time
	jar       *cookiejar.Jar
}

func (c *Client) GenerateQR() (*QrGenerateResult, error) {
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 15 * time.Second}

	u := fmt.Sprintf("https://passport.baidu.com/v2/api/getqrcode?lp=pc&qrloginfrom=pc&gid=&callback=&apiver=v3&tt=%d&tpl=netdisk&_=%d",
		time.Now().UnixMilli(), time.Now().UnixMilli())
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://pan.baidu.com/")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("获取登录二维码失败：%w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var qrResp struct {
		ImgURL string `json:"imgurl"`
		Errno  int    `json:"errno"`
		Sign   string `json:"sign"`
	}
	if err := json.Unmarshal(body, &qrResp); err != nil {
		return nil, fmt.Errorf("解析二维码响应失败：%w", err)
	}
	if qrResp.Errno != 0 || qrResp.Sign == "" || qrResp.ImgURL == "" {
		return nil, fmt.Errorf("生成二维码失败（errno=%d）", qrResp.Errno)
	}

	imgURL := qrResp.ImgURL
	if !strings.HasPrefix(imgURL, "http") {
		imgURL = "https://" + strings.TrimLeft(imgURL, "/")
	}
	imgResp, err := hc.Get(imgURL)
	if err != nil {
		return nil, errors.New("下载二维码图片失败，请检查网络并刷新")
	}
	defer imgResp.Body.Close()
	if imgResp.StatusCode != http.StatusOK {
		return nil, errors.New("二维码图片不可用，请刷新")
	}
	imgBytes, err := io.ReadAll(io.LimitReader(imgResp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	if http.DetectContentType(imgBytes) != "image/png" {
		return nil, errors.New("二维码图片格式无效，请刷新")
	}
	c.qrMu.Lock()
	// Clean expired sessions.
	for k, s := range c.qrSessions {
		if time.Since(s.createdAt) > 10*time.Minute {
			delete(c.qrSessions, k)
		}
	}
	c.qrSessions[qrResp.Sign] = &qrSession{
		sign:      qrResp.Sign,
		createdAt: time.Now(),
		jar:       jar,
	}
	c.qrMu.Unlock()

	return &QrGenerateResult{
		Sign:        qrResp.Sign,
		ImageBase64: "data:image/png;base64," + base64.StdEncoding.EncodeToString(imgBytes),
	}, nil
}

func (c *Client) CheckQRStatus(sign string) (*QrStatusResult, error) {
	if strings.TrimSpace(sign) == "" {
		return nil, errors.New("二维码标识无效")
	}
	c.qrMu.Lock()
	sess, ok := c.qrSessions[sign]
	c.qrMu.Unlock()
	if !ok || time.Since(sess.createdAt) > 10*time.Minute {
		return &QrStatusResult{Status: "expired", Message: "二维码已过期，请刷新"}, nil
	}
	hc := &http.Client{Jar: sess.jar, Timeout: 12 * time.Second}

	pollURL := fmt.Sprintf("https://passport.baidu.com/channel/unicast?channel_id=%s&tpl=netdisk&apiver=v3&tt=%d&_=%d",
		url.QueryEscape(sign), time.Now().UnixMilli(), time.Now().UnixMilli())
	req, err := http.NewRequest(http.MethodGet, pollURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://pan.baidu.com/")
	resp, err := hc.Do(req)
	if err != nil {
		var timeout net.Error
		if errors.As(err, &timeout) && timeout.Timeout() {
			return &QrStatusResult{Status: "waiting"}, nil
		}
		return nil, errors.New("无法连接扫码服务，请检查网络并刷新")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("扫码服务返回 HTTP %d，请刷新重试", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, errors.New("读取扫码状态失败，请刷新重试")
	}

	var poll struct {
		Errno    int    `json:"errno"`
		ChannelV string `json:"channel_v"`
	}
	if err := json.Unmarshal(body, &poll); err != nil {
		return nil, errors.New("扫码服务响应无效，请刷新重试")
	}
	if poll.Errno == 1 {
		return &QrStatusResult{Status: "waiting"}, nil
	}
	if poll.Errno == 2 {
		c.qrMu.Lock()
		delete(c.qrSessions, sign)
		c.qrMu.Unlock()
		return &QrStatusResult{Status: "expired", Message: "二维码已过期，请刷新"}, nil
	}
	if poll.Errno != 0 {
		return nil, fmt.Errorf("扫码服务错误（%d），请刷新重试", poll.Errno)
	}
	if poll.ChannelV == "" {
		return &QrStatusResult{Status: "waiting"}, nil
	}
	var ch struct {
		Status int    `json:"status"`
		V      string `json:"v"`
	}
	if err := json.Unmarshal([]byte(poll.ChannelV), &ch); err != nil {
		return &QrStatusResult{Status: "waiting"}, nil
	}
	switch ch.Status {
	case 1:
		return &QrStatusResult{Status: "scanned", Message: "已扫描，请在手机上确认登录"}, nil
	case 2:
		c.qrMu.Lock()
		delete(c.qrSessions, sign)
		c.qrMu.Unlock()
		return &QrStatusResult{Status: "expired", Message: "已取消登录，请刷新二维码"}, nil
	case 0:
		if ch.V == "" {
			return &QrStatusResult{Status: "waiting"}, nil
		}
		return c.finishQRLogin(hc, sess, ch.V)
	default:
		return &QrStatusResult{Status: "waiting"}, nil
	}
}

func (c *Client) finishQRLogin(hc *http.Client, sess *qrSession, bdussToken string) (*QrStatusResult, error) {
	loginURL := fmt.Sprintf("https://passport.baidu.com/v3/login/main/qrbdusslogin?v=%d&bduss=%s&u=https%%3A%%2F%%2Fpan.baidu.com%%2Fdisk%%2Fhome&loginVersion=v4&qrcode=1&tpl=netdisk&apiver=v3&tt=%d",
		time.Now().UnixMilli(), url.QueryEscape(bdussToken), time.Now().UnixMilli())
	req, err := http.NewRequest(http.MethodGet, loginURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://pan.baidu.com/")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, errors.New("扫码确认后未能建立网盘会话，请重新扫码")
	}
	_, _ = io.ReadAll(resp.Body)
	resp.Body.Close()

	// Trigger pan.baidu.com once so STOKEN is issued into the cookie jar.
	panReq, _ := http.NewRequest(http.MethodGet, "https://pan.baidu.com/disk/home", nil)
	panReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	if panResp, err := hc.Do(panReq); err == nil {
		_, _ = io.ReadAll(panResp.Body)
		panResp.Body.Close()
	}

	cookieMap := map[string]string{}
	for _, rawU := range []string{"https://baidu.com", "https://pan.baidu.com", "https://passport.baidu.com"} {
		parsed, _ := url.Parse(rawU)
		for _, ck := range sess.jar.Cookies(parsed) {
			cookieMap[ck.Name] = ck.Value
		}
	}
	if cookieMap["BDUSS"] == "" {
		cookieMap["BDUSS"] = bdussToken
	}
	var pairs []string
	for k, v := range cookieMap {
		pairs = append(pairs, k+"="+v)
	}

	user, err := c.LoginWithCookie(strings.Join(pairs, "; "))
	if err != nil {
		return &QrStatusResult{Status: "failed", Message: "扫码已确认，但未能验证网盘文件访问权限，请重新登录"}, nil
	}
	c.qrMu.Lock()
	delete(c.qrSessions, sess.sign)
	c.qrMu.Unlock()
	return &QrStatusResult{
		Status: "success",
		User:   user,
	}, nil
}
