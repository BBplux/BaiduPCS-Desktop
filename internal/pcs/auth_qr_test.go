package pcs

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

type unavailableQRTransport struct{}

func (unavailableQRTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("offline")
}
func TestQRExchangeDoesNotExposeRequestURL(t *testing.T) {
	const marker = "fixture-only-marker"
	c := &Client{}
	_, err := c.finishQRLogin(&http.Client{Transport: unavailableQRTransport{}}, &qrSession{}, marker)
	if err == nil || strings.Contains(err.Error(), marker) || strings.Contains(err.Error(), "https://") {
		t.Fatal("exchange error must not expose the request URL")
	}
}
func TestQRSessionExpiryWithoutNetwork(t *testing.T) {
	c := &Client{qrSessions: map[string]*qrSession{"old": {createdAt: time.Now().Add(-time.Hour)}}}
	for _, sign := range []string{"old", "not-found"} {
		result, err := c.CheckQRStatus(sign)
		if err != nil || result.Status != "expired" {
			t.Fatal("expired or missing QR session must request a refresh")
		}
	}
}
