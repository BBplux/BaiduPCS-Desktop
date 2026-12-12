package pcs

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CurrentAvatar keeps account cookies on the profile request only.
func (c *Client) CurrentAvatar() string {
	p, _, err := c.PCS()
	if err != nil {
		return ""
	}
	body, pcsErr := p.PrepareUK()
	if pcsErr != nil {
		return ""
	}
	defer body.Close()
	return c.avatarFromProfile(body)
}

func avatarHost(u *url.URL) bool {
	if u.User != nil || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return strings.HasSuffix(host, ".bdstatic.com") || strings.HasSuffix(host, ".bdimg.com") || strings.HasSuffix(host, ".baidu.com")
}

func (c *Client) avatarFromProfile(body io.Reader) string {
	var profile struct {
		Errno   int `json:"errno"`
		Records []struct {
			Avatar string `json:"avatar_url"`
		} `json:"records"`
	}
	if json.NewDecoder(io.LimitReader(body, 1<<20)).Decode(&profile) != nil || profile.Errno != 0 || len(profile.Records) != 1 {
		return ""
	}
	u, err := url.Parse(profile.Records[0].Avatar)
	if err != nil || !avatarHost(u) || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	u.Scheme = "https"
	client := http.Client{
		Transport: c.httpCli.Transport,
		Timeout:   6 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 3 || req.URL.Scheme != "https" || !avatarHost(req.URL) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
	resp, err := client.Get(u.String())
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	const limit = 2 << 20
	if resp.StatusCode != http.StatusOK || resp.ContentLength > limit {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return ""
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	return ""
}
