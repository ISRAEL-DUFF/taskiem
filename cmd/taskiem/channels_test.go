package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAskSlack(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
		ok     bool
	}{{200, `{"ok":true}`, true}, {200, `{"ok":false,"error":"fatal"}`, false}, {503, `{"ok":true}`, false}, {200, `<html>`, false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api.test" {
				t.Error(r.URL.Path)
			}
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		if err := askSlack(context.Background(), srv.Client(), srv.URL+"/"); (err == nil) != c.ok {
			t.Errorf("%d %s: %v", c.status, c.body, err)
		}
		srv.Close()
	}
}

// The mail server hears itself only while it greets as one that takes mail.
func TestRingMail(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	says := make(chan string, 1)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = conn.Write([]byte(<-says))
			_ = conn.Close()
		}
	}()
	says <- "220 in.taskiem.test ESMTP\r\n"
	if err := ringMail(context.Background(), l.Addr().String()); err != nil {
		t.Error(err)
	}
	says <- "421 too busy\r\n"
	if ringMail(context.Background(), l.Addr().String()) == nil {
		t.Error("one that turns callers away passes")
	}
	_ = l.Close()
	if ringMail(context.Background(), l.Addr().String()) == nil {
		t.Error("one that is gone passes")
	}
}
