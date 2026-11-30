package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"
)

var started = time.Now()

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "go": runtime.Version()})
	})
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>pier sample · go</title>
<main style="font-family:system-ui;margin:3rem auto;max-width:34rem;line-height:1.7">
<h1>pier sample · Go</h1>
<p>%s · 포트 %s · 가동 %s</p>
<p>CGO 없이 정적으로 빌드해 distroless 이미지에서 실행합니다.</p>
<p><a href="/healthz">/healthz</a></p></main>`, runtime.Version(), port, time.Since(started).Round(time.Second))
	})

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// 웹훅 자동 빌드 확인용 (2026-11-30 11:39 KST)
