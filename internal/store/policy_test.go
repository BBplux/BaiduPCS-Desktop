package store

import "testing"

func TestRemotePathAndValidateName(t *testing.T) {
	if p, err := RemotePath("/学习资料/文档"); err != nil || p != "/学习资料/文档" {
		t.Fatalf("unexpected RemotePath: %q %v", p, err)
	}
	if _, err := RemotePath("/../etc"); err == nil {
		t.Fatalf("expected traversal error")
	}
	if _, err := RemotePath(`a\b`); err == nil {
		t.Fatalf("expected backslash error")
	}
	if _, err := ValidateName("CON.txt"); err == nil {
		t.Fatalf("expected reserved Windows filename error")
	}
	if _, err := ValidateName("bad:name"); err == nil {
		t.Fatalf("expected invalid char error")
	}
	if got, err := JoinRemote("/", "新建文件夹"); err != nil || got != "/新建文件夹" {
		t.Fatalf("unexpected JoinRemote: %q %v", got, err)
	}
}

func TestStoreJSONRoundTrip(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := st.LoadSettings()
	cfg.CloseToTray = false
	cfg.DownloadConflict = "overwrite"
	if err := st.SaveSettings(cfg); err != nil {
		t.Fatal(err)
	}
	loaded := st.LoadSettings()
	if loaded.CloseToTray || loaded.DownloadConflict != "overwrite" {
		t.Fatalf("unexpected loaded settings: %+v", loaded)
	}
}
