package pcs

import "testing"

func TestDestinationPairs(t *testing.T) {
	items := []FileTarget{{Path: "/源/资料", Name: "资料"}, {Path: "/源/说明.pdf", Name: "说明.pdf"}}
	for _, dest := range []string{"", "/源", "/源/资料", "/源/资料/子目录", "/其他/../源"} {
		if _, err := destinationPairs(items, dest); err == nil {
			t.Errorf("accepted invalid destination %q", dest)
		}
	}
	for _, dest := range []string{"/", "/源/资料备份"} {
		pairs, err := destinationPairs(items, dest)
		if err != nil || len(pairs) != len(items) {
			t.Fatalf("%q: %v", dest, err)
		}
		prefix := dest
		if dest != "/" {
			prefix += "/"
		}
		for i, pair := range pairs {
			if pair.From != items[i].Path || pair.To != prefix+items[i].Name {
				t.Errorf("unexpected pair: %+v", pair)
			}
		}
	}
}
