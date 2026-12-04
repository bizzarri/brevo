package main

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"time"
)

func servePreview(subject, content string, returnToApp func()) (string, func(), error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	host := listener.Addr().String()
	origin := "http://" + host
	path := "/" + hex.EncodeToString(token[:])
	page := browserPreview(subject, content, path+"/return")
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Host != host {
			http.NotFound(w, r)
			return
		}
		requestOrigin := r.Header.Get("Origin")
		sameOrigin := requestOrigin == origin ||
			((requestOrigin == "" || requestOrigin == "null") && r.Header.Get("Sec-Fetch-Site") == "same-origin")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == path:
			_, _ = io.WriteString(w, page)
		case r.Method == http.MethodPost && r.URL.Path == path+"/return" && sameOrigin:
			returnToApp()
			_, _ = io.WriteString(w, `<!doctype html><html lang="en"><title>Club Mail</title><p>You can close this preview tab.</p></html>`)
		default:
			http.NotFound(w, r)
		}
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	go func() { _ = server.Serve(listener) }()
	return origin + path, func() { _ = listener.Close(); _ = server.Close() }, nil
}
