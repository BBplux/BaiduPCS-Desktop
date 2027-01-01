package transfer

import (
	"errors"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"testing"
)

func TestFolderFiles(t *testing.T) {
	tree := map[string]baidupcs.FileDirectoryList{"/root": {{Path: "/root/sample.bin"}, {Path: "/root/nested", Isdir: true}}, "/root/nested": {{Path: "/root/nested/note.txt"}}}
	read := func(dir string) (baidupcs.FileDirectoryList, error) {
		list, ok := tree[dir]
		if !ok {
			return nil, errors.New("missing directory")
		}
		return list, nil
	}
	got, err := folderFiles("/root", read)
	if err != nil || len(got) != 2 || got[1].Path != "/root/nested/note.txt" {
		t.Fatalf("nested file missing: %v %v", got, err)
	}
	delete(tree, "/root/nested")
	if got, err := folderFiles("/root", read); err == nil || len(got) != 0 {
		t.Fatal("incomplete scan must not enqueue partial results")
	}
	tree["/root/nested"] = baidupcs.FileDirectoryList{{Path: "/other/file"}}
	if _, err := folderFiles("/root", read); err == nil {
		t.Fatal("outside path accepted")
	}
}
