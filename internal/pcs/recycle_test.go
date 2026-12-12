package pcs

import (
	"errors"
	"strings"
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs/pcserror"
)

func TestRecycleActionError(t *testing.T) {
	remote := pcserror.NewPanErrorInfo("delete")
	remote.SetRemoteError()
	remote.ErrNo = 132
	if !errors.Is(recycleActionError("彻底删除", remote), ErrVerificationRequired) {
		t.Fatal("expected verification prompt for errno 132")
	}
	remote.ErrNo = -6
	err := recycleActionError("彻底删除", remote)
	if !errors.Is(err, remote) || !strings.Contains(err.Error(), "彻底删除失败") {
		t.Fatal("other errors should preserve the operation and cause")
	}
}
