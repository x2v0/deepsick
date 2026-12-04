package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell-android/shell/go/pkg/repository/fs"
	"github.com/x2v0/goshell-android/shell/go/pkg/server"
)

var (
	authMu   sync.Mutex
	dsToken  string
	dsCookie string
)

type chunkMsg struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

var chunkCh = make(chan chunkMsg, 64)
var promptCh = make(chan string, 4)

func main() {
	rootDir := flag.String("root", "content", "content directory")
	port := flag.Int("port", 8333, "HTTP listen port")
	flag.Parse()

	root := stc.New()

	repo, err := fs.NewFS(*rootDir)
	if err != nil {
		log.Fatalf("fs.NewFS: %v", err)
	}
	s := server.New(repo)

	// --- Вставляем эндпоинты из cmd/server/main.go ---
	s.Mux.HandleFunc("/api/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", http.StatusMethodNotAllowed); return }
		var body struct { Token string `json:"token"`; Cookie string `json:"cookie"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
		authMu.Lock(); dsToken = body.Token; dsCookie = body.Cookie; authMu.Unlock()
		if dsToken == "JS_LOG" {
			log.Printf("[JS] %s", dsCookie)
		} else if dsToken == "FETCH_HOOK" {
			log.Printf("[FETCH_HOOK] %s", dsCookie)
		} else {
			log.Printf("[AUTH] Received DeepSeek token (len=%d)", len(dsToken))
		}
		w.WriteHeader(http.StatusOK)
	})

	s.Mux.HandleFunc("/api/pending", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		select {
		case p := <-promptCh: log.Printf("[PENDING] handing prompt len=%d", len(p)); json.NewEncoder(w).Encode(map[string]string{"prompt": p})
		default: w.Write([]byte(`{"prompt": null}`))
		}
	})

	s.Mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", http.StatusMethodNotAllowed); return }
		var body struct { Messages []struct { Role string `json:"role"`; Content string `json:"content"` } `json:"messages"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
		var prompt string
		for _, m := range body.Messages { if m.Role == "user" { prompt = m.Content } }
		if prompt == "" { http.Error(w, "no user message", http.StatusBadRequest); return }
		log.Printf("[DSH] prompt len=%d, queueing", len(prompt))
		select {
		case promptCh <- prompt:
		default: http.Error(w, "queue full", http.StatusTooManyRequests); return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, _ := w.(http.Flusher)
		for msg := range chunkCh {
			if msg.Done {
				w.Write([]byte("data: [DONE]\n\n"))
				if flusher != nil { flusher.Flush() }
				log.Printf("[DSH] done, stream finished")
				return
			}
			delta, _ := json.Marshal(map[string]any{ "choices": []map[string]any{{ "delta": map[string]string{"content": msg.Text} }} })
			w.Write([]byte("data: ")); w.Write(delta); w.Write([]byte("\n\n"))
			if flusher != nil { flusher.Flush() }
		}
	})

	s.Mux.HandleFunc("/api/chunk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", http.StatusMethodNotAllowed); return }
		var msg chunkMsg
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
		select {
		case chunkCh <- msg: log.Printf("[CHUNK] text=%q done=%v", msg.Text, msg.Done)
		default: log.Printf("[CHUNK] buffer full, dropping")
		}
		w.WriteHeader(http.StatusOK)
	})

	s.Mux.HandleFunc("/api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		authMu.Lock(); ok := dsToken != ""; authMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"authenticated": ok})
	})

	s.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<h1>DeepSick Core (stc-go) is running</h1>\n")
		fmt.Fprintf(w, "<p>Plugins loaded via stc-go fibers.</p>\n")
	})

	// --- Запуск HTTP-сервера через stc-go Effect ---
	srv := &http.Server{Handler: s.Mux}
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil { log.Fatal(err) }

	if err := root.Effect(func() stc.Inverse {
		go func() {
			if err := srv.Serve(ln); err != http.ErrServerClosed { log.Printf("serve: %v", err) }
		}()
		return func() error { return srv.Shutdown(context.Background()) }
	}); err != nil { log.Fatal(err) }

	// --- Загрузка плагинов (Fibers) ---
	plugins := []string{"dsh-deepseek", "mtapi", "webview-dbg", "goshell"}
	for _, name := range plugins {
		name := name
		root.Load(stc.Component{
			Name: name,
			Apply: func(c *stc.Context) (stc.Inverse, error) {
				log.Printf("[plugin] %s loaded", name)
				return func() error { log.Printf("[plugin] %s unloaded", name); return nil }, nil
			},
		})
	}

	log.Printf("deepsick-core listening on %s", addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Print("shutting down: rewinding all effects")
	if err := root.Close(); err != nil { log.Printf("close: %v", err) }
}
