package pcs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
)

type rawShareRecord struct {
	ShareID         int64   `json:"shareId"`
	TypicalPath     string  `json:"typicalPath"`
	FsIDs           []int64 `json:"fsIds"`
	Shortlink       string  `json:"shortlink"`
	Status          int     `json:"status"`
	Public          int     `json:"public"`
	TypicalCategory int     `json:"typicalCategory"`
	Ctime           int64   `json:"ctime"`
	OpExpireDays    int     `json:"opExpireDays"`
	OriExpiredType  int     `json:"oriExpiredType"`
	ExpiredType     int     `json:"expiredType"`
	ExpiredTime     int64   `json:"expiredTime"`
	LastExpireTime  int64   `json:"lastExpireTime"`
	VCnt            int     `json:"vCnt"`
	DCnt            *int64  `json:"dCnt"`
	TCnt            *int64  `json:"tCnt"`
}

type rawSharePageResp struct {
	Errno    int              `json:"errno"`
	Count    int              `json:"count"`
	NextPage int              `json:"nextpage"`
	List     []rawShareRecord `json:"list"`
}

func NormalizeSharePage(raw rawSharePageResp, page int) (*ShareListResult, error) {
	seen := make(map[int64]struct{}, len(raw.List))
	list := make([]ShareRecord, 0, len(raw.List))
	for _, item := range raw.List {
		if item.ShareID <= 0 {
			return nil, fmt.Errorf("分享记录缺少有效标识，请刷新后重试")
		}
		if _, dup := seen[item.ShareID]; dup {
			continue
		}
		seen[item.ShareID] = struct{}{}
		var validDays *int
		if item.OpExpireDays > 0 {
			v := item.OpExpireDays
			validDays = &v
		} else if item.OriExpiredType > 0 {
			v := item.OriExpiredType
			validDays = &v
		}
		fsIDs := item.FsIDs
		if fsIDs == nil {
			fsIDs = []int64{}
		}
		list = append(list, ShareRecord{
			ShareID:         item.ShareID,
			FsIDs:           fsIDs,
			Shortlink:       item.Shortlink,
			Status:          item.Status,
			Public:          item.Public,
			TypicalCategory: item.TypicalCategory,
			TypicalPath:     item.TypicalPath,
			ShareTime:       item.Ctime,
			ValidDays:       validDays,
			ExpiredType:     item.ExpiredType,
			ExpiredTime:     item.ExpiredTime,
			LastExpireTime:  item.LastExpireTime,
			ViewCount:       item.VCnt,
			DownloadCount:   item.DCnt,
			TransferCount:   item.TCnt,
		})
	}
	total := raw.Count
	if total == 0 {
		total = len(list)
	}
	return &ShareListResult{
		List:    list,
		Total:   total,
		Count:   len(list),
		HasMore: raw.NextPage > 0 && len(list) > 0,
		Page:    page,
	}, nil
}

func (c *Client) ListShares(page int) (*ShareListResult, error) {
	_, acc, err := c.PCS()
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	u := fmt.Sprintf("https://pan.baidu.com/share/record?page=%d&desc=1&order=time", page)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", BuildCookieHeader(acc))
	req.Header.Set("Referer", "https://pan.baidu.com/disk/home")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := c.httpCli.Do(req)
	if err != nil {
		return nil, fmt.Errorf("读取分享列表失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("读取分享列表失败（HTTP %d）", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var raw rawSharePageResp
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("解析分享列表失败：%w", err)
	}
	if raw.Errno != 0 {
		return nil, fmt.Errorf("无法读取分享列表（errno=%d）", raw.Errno)
	}
	return NormalizeSharePage(raw, page)
}

var sharePassword = regexp.MustCompile(`^[A-Za-z0-9]{4}$`)

func shareOptions(period int, pwd string) (*baidupcs.ShareOption, error) {
	switch period {
	case 0, 1, 7, 30, 365:
	default:
		return nil, fmt.Errorf("不支持的分享有效期")
	}
	if pwd != "" && !sharePassword.MatchString(pwd) {
		return nil, fmt.Errorf("提取码须为4位英文字母或数字")
	}
	return &baidupcs.ShareOption{Password: pwd, Period: period}, nil
}

func (c *Client) CreateShare(paths []string, period int, pwd string) (*CreateShareResult, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 || len(paths) > 100 {
		return nil, fmt.Errorf("请选择要分享的文件")
	}
	clean := make([]string, 0, len(paths))
	for _, raw := range paths {
		cp, err := store.RemotePath(raw)
		if err != nil {
			return nil, err
		}
		clean = append(clean, cp)
	}
	opt, err := shareOptions(period, pwd)
	if err != nil {
		return nil, err
	}
	s, pcsErr := p.ShareSet(clean, opt)
	if pcsErr != nil {
		return nil, fmt.Errorf("创建分享失败：%v", pcsErr)
	}
	return &CreateShareResult{
		Link:    s.Link,
		Pwd:     s.Pwd,
		ShareID: s.ShareID,
	}, nil
}

func (c *Client) ShareDetail(shareID int64) (*ShareDetailResult, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	if shareID <= 0 {
		return nil, fmt.Errorf("分享 ID 无效")
	}
	info, pcsErr := p.ShareSURLInfo(shareID)
	if pcsErr != nil {
		return nil, fmt.Errorf("获取分享详情失败：%v", pcsErr)
	}
	return &ShareDetailResult{
		Pwd:      info.Pwd,
		ShortURL: info.ShortURL,
	}, nil
}

func (c *Client) CancelShares(shareIDs []int64) error {
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	if len(shareIDs) == 0 {
		return fmt.Errorf("请选择要取消的分享")
	}
	if pcsErr := p.ShareCancel(shareIDs); pcsErr != nil {
		return fmt.Errorf("取消分享失败：%v", pcsErr)
	}
	return nil
}

func (c *Client) ModifyShareExpire(shareIDs []int64, days int) (*ModifyShareExpireResult, error) {
	p, acc, err := c.PCS()
	if err != nil {
		return nil, err
	}
	if len(shareIDs) == 0 {
		return nil, fmt.Errorf("请选择要修改的分享")
	}
	if days == 0 {
		days = -1
	}
	switch days {
	case -1, 1, 3, 7, 30:
	default:
		return nil, fmt.Errorf("不支持的有效期选项")
	}

	bdstoken, _ := p.BDSToken()
	out := &ModifyShareExpireResult{
		Results: make([]ShareExpireItemResult, 0, len(shareIDs)),
	}
	for _, id := range shareIDs {
		item := ShareExpireItemResult{ShareID: id}
		form := url.Values{}
		form.Set("share_id", strconv.FormatInt(id, 10))
		form.Set("days", strconv.Itoa(days))
		u := "https://pan.baidu.com/share/setexpire?channel=chunlei&web=1&clienttype=0"
		if bdstoken != "" {
			u += "&bdstoken=" + url.QueryEscape(bdstoken)
		}
		req, err := http.NewRequest(http.MethodPost, u, strings.NewReader(form.Encode()))
		if err != nil {
			item.Error = err.Error()
			out.FailedCount++
			out.Results = append(out.Results, item)
			continue
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Cookie", BuildCookieHeader(acc))
		req.Header.Set("Referer", "https://pan.baidu.com/disk/main")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

		resp, err := c.httpCli.Do(req)
		if err != nil {
			item.Error = err.Error()
			out.FailedCount++
			out.Results = append(out.Results, item)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var apiResp struct {
			Errno       int    `json:"errno"`
			ErrMsg      string `json:"errmsg"`
			ExpiredType int    `json:"expiredType"`
			ExpiredTime int64  `json:"expiredTime"`
			ExpireDate  string `json:"expireDate"`
		}
		if err := json.Unmarshal(body, &apiResp); err != nil {
			item.Error = "解析修改有效期响应失败"
			out.FailedCount++
		} else if apiResp.Errno != 0 {
			if apiResp.ErrMsg != "" {
				item.Error = apiResp.ErrMsg
			} else {
				item.Error = fmt.Sprintf("修改有效期失败（errno=%d）", apiResp.Errno)
			}
			out.FailedCount++
		} else {
			item.Success = true
			et := apiResp.ExpiredType
			etm := apiResp.ExpiredTime
			item.ExpiredType = &et
			item.ExpiredTime = &etm
			item.ExpireDate = apiResp.ExpireDate
			out.SuccessCount++
		}
		out.Results = append(out.Results, item)
	}
	return out, nil
}
