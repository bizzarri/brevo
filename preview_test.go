package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestBrowserPreviewReturn(t *testing.T) {
	returned := make(chan struct{}, 1)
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
		!strings.Contains(string(body), "Return to Club Mail") || !strings.Contains(string(body), "sandbox") {
		t.Fatalf("unexpected preview response: %d, %v", res.StatusCode, err)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		origin string
		want   int
	}{
		{"https://example.org", http.StatusNotFound},
		{u.Scheme + "://" + u.Host, http.StatusOK},
	} {
		req, err := http.NewRequest(http.MethodPost, link+"/return", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", tc.origin)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.want {
			t.Errorf("return from %s: got %d, want %d", tc.origin, res.StatusCode, tc.want)
		}
	}
	if len(returned) != 1 {
		t.Fatal("expected exactly one return to Club Mail")
	}
}
