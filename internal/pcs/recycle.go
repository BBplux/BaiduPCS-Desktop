package pcs

import (
	"errors"
	"fmt"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

var ErrVerificationRequired = errors.New("百度网盘要求先完成账号安全验证")

func recycleActionError(action string, err pcserror.Error) error {
	if err.GetRemoteErrCode() == 132 {
		return ErrVerificationRequired
	}
	return fmt.Errorf("%s失败：%w", action, err)
}

func (c *Client) ListRecycle(page int) (*RecycleListResult, error) {
	p, _, err := c.PCS()
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	raw, pcsErr := p.RecycleList(page)
	if pcsErr != nil {
		return nil, fmt.Errorf("读取回收站失败：%v", pcsErr)
	}
	list := make([]RecycleItem, 0, len(raw))
	for _, item := range raw {
		if item == nil {
			continue
		}
		list = append(list, RecycleItem{
			FsID:           item.FsID,
			Path:           item.Path,
			ServerFilename: item.Filename,
			Size:           item.Size,
			Isdir:          item.Isdir,
			LeftTime:       item.LeftTime,
			ServerCtime:    item.Ctime,
			ServerMtime:    item.Mtime,
		})
	}
	return &RecycleListResult{
		List:    list,
		HasMore: len(list) >= 100,
		Page:    page,
	}, nil
}

func (c *Client) RestoreRecycle(fsIDs []int64) error {
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	if len(fsIDs) == 0 {
		return fmt.Errorf("请选择要还原的文件")
	}
	if _, pcsErr := p.RecycleRestore(fsIDs...); pcsErr != nil {
		return recycleActionError("还原文件", pcsErr)
	}
	return nil
}

func (c *Client) DeleteRecycle(fsIDs []int64) error {
	p, _, err := c.PCS()
	if err != nil {
		return err
	}
	if len(fsIDs) == 0 {
		return fmt.Errorf("请选择要彻底删除的文件")
	}
	if pcsErr := p.RecycleDelete(fsIDs...); pcsErr != nil {
		return recycleActionError("彻底删除", pcsErr)
	}
	return nil
}

func (c *Client) ClearRecycle() (int, error) {
	p, _, err := c.PCS()
	if err != nil {
		return 0, err
	}
	n, pcsErr := p.RecycleClear()
	if pcsErr != nil {
		return 0, recycleActionError("清空回收站", pcsErr)
	}
	return n, nil
}
