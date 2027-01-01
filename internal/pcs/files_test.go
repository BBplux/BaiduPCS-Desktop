package pcs

import (
	"encoding/json"
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
)

func TestFileEntriesForDesktop(t *testing.T) {
	// Both directory and search views consume arrays, including empty results.
	if data, err := json.Marshal(fileEntries(nil)); err != nil || string(data) != "[]" {
		t.Fatalf("empty result: %s, %v", data, err)
	}
	rows := fileEntries(baidupcs.FileDirectoryList{
		{FsID: 2, Filename: "z.txt", Path: "/z.txt", Size: 42},
		nil,
		{FsID: 1, Filename: "a", Path: "/a", Isdir: true},
	})
	if len(rows) != 2 || rows[0].FsID != 2 || rows[0].Size != 42 || rows[1].Isdir != 1 {
		t.Fatalf("unexpected search order or metadata: %+v", rows)
	}
}
