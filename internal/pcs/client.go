package pcs

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/baidu-tools/tieba"
)

const DefaultAppID = 266719

type Client struct {
	mu      sync.RWMutex
	store   *store.Store
	pcs     *baidupcs.BaiduPCS
	account *store.Account
	httpCli *http.Client

	qrMu       sync.Mutex
	qrSessions map[string]*qrSession

	authMu         sync.Mutex
	authSessions   map[string]*nativeAuthSession
	countryCodes   []CountryCodeOption
	passportOrigin string
	wappassOrigin  string
	panOrigin      string
	authTransport  http.RoundTripper
	cookieLoginFn  func(string) (*User, error)
}

func NewClient(st *store.Store) *Client {
	c := &Client{
		store:          st,
		httpCli:        &http.Client{Timeout: 20 * time.Second},
		qrSessions:     make(map[string]*qrSession),
		authSessions:   make(map[string]*nativeAuthSession),
		passportOrigin: "https://passport.baidu.com",
		wappassOrigin:  "https://wappass.baidu.com",
		panOrigin:      "https://pan.baidu.com",
	}
	c.restoreSavedAccount()
	return c
}

func (c *Client) restoreSavedAccount() {
	if c.store == nil {
		return
	}
	data := c.store.LoadAccounts()
	if data.ActiveUID == 0 && len(data.Users) == 0 {
		return
	}
	var chosen *store.Account
	for i := range data.Users {
		if data.Users[i].UID == data.ActiveUID {
			chosen = &data.Users[i]
			break
		}
	}
	if chosen == nil && len(data.Users) > 0 {
		chosen = &data.Users[0]
	}
	if chosen == nil || chosen.BDUSS == "" {
		return
	}
	acc := *chosen
	c.mu.Lock()
	c.account = &acc
	c.pcs = buildPCS(&acc)
	c.mu.Unlock()
}

func buildPCS(acc *store.Account) *baidupcs.BaiduPCS {
	cookie := BuildCookieHeader(acc)
	p := baidupcs.NewPCSWithCookieStr(DefaultAppID, cookie)
	p.SetHTTPS(true)
	if acc.STOKEN != "" {
		p.SetStoken(acc.STOKEN)
	}
	if acc.UID > 0 {
		p.SetUID(acc.UID)
	}
	return p
}

func BuildCookieHeader(acc *store.Account) string {
	if acc == nil {
		return ""
	}
	if strings.TrimSpace(acc.Cookies) != "" {
		return strings.TrimSpace(acc.Cookies)
	}
	var parts []string
	if acc.BDUSS != "" {
		parts = append(parts, "BDUSS="+acc.BDUSS)
	}
	if acc.STOKEN != "" {
		parts = append(parts, "STOKEN="+acc.STOKEN)
	}
	if acc.BAIDUID != "" {
		parts = append(parts, "BAIDUID="+acc.BAIDUID)
	}
	return strings.Join(parts, "; ")
}

func ParseCookieString(raw string) (bduss, stoken, baiduid, cleaned string) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "=") {
		// Allow pasting bare BDUSS directly.
		return raw, "", "", "BDUSS=" + raw
	}
	var kept []string
	for _, seg := range strings.Split(raw, ";") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		k, v, ok := strings.Cut(seg, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch strings.ToUpper(key) {
		case "BDUSS":
			bduss = val
		case "STOKEN":
			stoken = val
		case "BAIDUID":
			baiduid = val
		}
		kept = append(kept, key+"="+val)
	}
	cleaned = strings.Join(kept, "; ")
	return
}

func (c *Client) PCS() (*baidupcs.BaiduPCS, *store.Account, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.pcs == nil || c.account == nil {
		return nil, nil, errors.New("未登录，请先登录百度网盘账号")
	}
	acc := *c.account
	return c.pcs, &acc, nil
}

func (c *Client) CurrentAccount() *store.Account {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.account == nil {
		return nil
	}
	acc := *c.account
	return &acc
}

func (c *Client) LoginWithCookie(rawCookies string) (*User, error) {
	bduss, stoken, baiduid, cleaned := ParseCookieString(rawCookies)
	if bduss == "" {
		return nil, errors.New("Cookie 中缺少有效的 BDUSS")
	}
	acc := store.Account{
		BDUSS:   bduss,
		STOKEN:  stoken,
		BAIDUID: baiduid,
		Cookies: cleaned,
	}

	if tb, err := tieba.NewUserInfoByBDUSS(bduss); err == nil && tb != nil && tb.Baidu != nil {
		acc.UID = tb.Baidu.UID
		acc.Username = tb.Baidu.Name
		acc.Nickname = tb.Baidu.Name
	}

	p := buildPCS(&acc)
	if acc.UID == 0 {
		if uk, err := p.UK(); err == nil && uk > 0 {
			acc.UID = uint64(uk)
		}
	}
	if _, err := p.FilesDirectoriesList("/", baidupcs.DefaultOrderOptions); err != nil {
		return nil, errors.New("无法读取网盘目录，请检查网络和登录凭据是否有效")
	}
	if quota, used, err := p.QuotaInfo(); err == nil {
		acc.TotalSpace = quota
		acc.UsedSpace = used
	}
	if acc.Username == "" {
		if acc.UID > 0 {
			acc.Username = fmt.Sprintf("用户%d", acc.UID)
		} else {
			acc.Username = "百度网盘用户"
		}
	}

	data := c.store.LoadAccounts()
	updated := false
	for i := range data.Users {
		if data.Users[i].UID == acc.UID && acc.UID != 0 {
			data.Users[i] = acc
			updated = true
			break
		}
	}
	if !updated {
		data.Users = append(data.Users, acc)
	}
	data.ActiveUID = acc.UID
	if err := c.store.SaveAccounts(data); err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.account = &acc
	c.pcs = p
	c.mu.Unlock()
	return accountToUser(&acc), nil
}

func (c *Client) CurrentUser() (*User, error) {
	p, acc, err := c.PCS()
	if err != nil {
		return nil, err
	}
	if quota, used, qerr := p.QuotaInfo(); qerr == nil {
		acc.TotalSpace = quota
		acc.UsedSpace = used
		c.mu.Lock()
		if c.account != nil && c.account.UID == acc.UID {
			c.account.TotalSpace = quota
			c.account.UsedSpace = used
		}
		c.mu.Unlock()
	}
	return accountToUser(acc), nil
}

func (c *Client) Logout() error {
	c.mu.Lock()
	c.account = nil
	c.pcs = nil
	c.mu.Unlock()
	return c.store.SaveAccounts(store.AccountsData{})
}

func accountToUser(acc *store.Account) *User {
	return &User{
		UID:        acc.UID,
		Username:   acc.Username,
		Nickname:   acc.Nickname,
		TotalSpace: acc.TotalSpace,
		UsedSpace:  acc.UsedSpace,
	}
}
