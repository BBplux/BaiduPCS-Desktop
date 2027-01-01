package pcs

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type avatarTransport struct{ t *testing.T }

func (a avatarTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme != "https" || r.URL.Host != "himg.bdimg.com" || r.Header.Get("Cookie") != "" {
		a.t.Fatal("unexpected avatar request")
	}
	res := &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("\x89PNG\r\n\x1a\n"))}
	switch r.URL.Path {
	case "/redirect":
		res.StatusCode = 302
		res.Header.Set("Location", "https://example.org/other")
	case "/invalid":
		res.Body = io.NopCloser(strings.NewReader("<html>error</html>"))
	}
	return res, nil
}

func TestAccountAvatar(t *testing.T) {
	c := Client{httpCli: &http.Client{Transport: avatarTransport{t}}}
	for _, tc := range []struct {
		addr string
		want bool
	}{
		{"//himg.bdimg.com/photo", true},
		{"http://himg.bdimg.com/photo", true},
		{"https://himg.bdimg.com/redirect", false},
		{"https://himg.bdimg.com/invalid", false},
		{"https://himg.bdimg.com.example.org/photo", false},
		{"", false},
	} {
		data := c.avatarFromProfile(strings.NewReader(`{"errno":0,"records":[{"avatar_url":"` + tc.addr + `"}]}`))
		if strings.HasPrefix(data, "data:image/png;base64,") != tc.want {
			t.Errorf("unexpected image result for %s", tc.addr)
		}
	}
}
