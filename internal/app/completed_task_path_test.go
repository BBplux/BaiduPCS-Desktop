package app

import (
	"github.com/BBplux/BaiduPCS-Desktop/internal/transfer"
	"os"
	"path/filepath"
	"testing"
)

func TestCompletedTaskPath(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "example.txt")
	if err := os.WriteFile(file, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"download", "upload"} {
		task := &transfer.Task{Kind: kind, Status: "completed", LocalPath: file, Group: &transfer.TaskFolder{LocalPath: root}}
		for group, want := range map[bool]string{false: file, true: root} {
			if got, err := completedTaskPath(task, group); err != nil || got != want {
				t.Fatalf("%s group=%t: %q %v", kind, group, got, err)
			}
		}
		task.Status = "failed"
		if _, err := completedTaskPath(task, false); err == nil {
			t.Fatal("failed task accepted")
		}
		task.Status = "completed"
		task.LocalPath = filepath.Join(root, "missing")
		if _, err := completedTaskPath(task, false); err == nil {
			t.Fatal("missing file accepted")
		}
	}
}
