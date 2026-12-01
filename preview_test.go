package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestBrowserPreviewReturn(t *testing.T) {
	returned := make(chan struct{}, 4)
	link, closePreview, err := servePreview("Agenda", "<p>Packet</p>", func() { returned <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	defer closePreview()
	res, err := http.Get(link)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil || res.StatusCode != http.StatusOK ||
		!strings.Contains(string(body), "Return to Club Mail") || !strings.Contains(string(body), `content="same-origin"`) ||
		!strings.Contains(string(body), `referrerpolicy="no-referrer"`) {
		t.Fatalf("unexpected preview response: %d, %v", res.StatusCode, err)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		origin, fetchSite string
		want              int
	}{
		{"https://example.org", "cross-site", http.StatusNotFound},
		{"null", "cross-site", http.StatusNotFound},
		{"null", "same-origin", http.StatusOK},
		{"", "same-origin", http.StatusOK},
		{u.Scheme + "://" + u.Host, "same-origin", http.StatusOK},
	} {
		req, err := http.NewRequest(http.MethodPost, link+"/return", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.want {
			t.Errorf("return from %s: got %d, want %d", tc.origin, res.StatusCode, tc.want)
		}
	}
	if len(returned) != 3 {
		t.Fatal("expected one return per accepted request")
	}
}
