package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRadarDigest(t *testing.T) {
	dir := dataDir(t)
	date := "2026-12-10"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/digest" || r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"digest":{"date":"` + date + `","topics":[{"id":7,"title":"OpenAI 发布 GPT-7","score":91,"form":"新闻","summary":"x"}]}}`))
	}))
	defer srv.Close()
	if err := os.WriteFile(filepath.Join(dir, "radar.json"), []byte(`{"url":"`+srv.URL+`/","token":"tok"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var shown []int
	var fresh []bool
	r := &Radar{}
	r.onAlert = func(n int, f bool) { shown = append(shown, n); fresh = append(fresh, f) }

	if err := r.fetch(); err != nil {
		t.Fatal(err)
	}
	a := r.Alert()
	if a.Date != date || len(a.Topics) != 1 || a.Topics[0].Title != "OpenAI 发布 GPT-7" || a.Topics[0].Score != 91 {
		t.Fatalf("alert = %+v", a)
	}
	// Asked again the same day: no news.
	r.fetch()
	if err := r.Ack(); err != nil {
		t.Fatal(err)
	}
	if a := r.Alert(); a.Date != "" || len(a.Topics) != 0 {
		t.Fatalf("after ack = %+v", a)
	}
	// Seen to: it does not come back, even after a restart.
	r2 := &Radar{}
	r2.fetch()
	if a := r2.Alert(); a.Date != "" {
		t.Fatalf("acked day came back: %+v", a)
	}
	// The next morning's do.
	date = "2026-12-11"
	r2.fetch()
	if a := r2.Alert(); a.Date != date {
		t.Fatalf("next day = %+v", a)
	}
}
