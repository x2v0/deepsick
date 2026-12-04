package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
  "io"
	iofs "io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	stc "github.com/0xdenny218/stc-go"
)

//go:embed ui/*
var uiFS embed.FS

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

// ringBuffer хранит последние N строк лога.
type ringBuffer struct {
  mu    sync.Mutex
  lines []string
  max   int
}

var logRing = &ringBuffer{max: 500}

func (r *ringBuffer) Add(s string) {
  r.mu.Lock()
  defer r.mu.Unlock()
  r.lines = append(r.lines, s)
  if len(r.lines) > r.max {
    r.lines = r.lines[len(r.lines)-r.max:]
  }
}

func (r *ringBuffer) Get() []string {
  r.mu.Lock()
  defer r.mu.Unlock()
  out := make([]string, len(r.lines))
  copy(out, r.lines)
  return out
}

type logWriter struct{}

func (logWriter) Write(p []byte) (n int, err error) {
  logRing.Add(string(p))
  return len(p), nil
}

func main() {
	_ = flag.String("root", "content", "content directory") // Заглушка для Java
	port := flag.Int("port", 8333, "HTTP listen port")
	flag.Parse()

  log.SetOutput(io.MultiWriter(os.Stderr, logWriter{}))
	root := stc.New()
	mux := http.NewServeMux()

	// --- CORS Helper ---
	setCORS := func(w http.ResponseWriter) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	}

	// --- API Endpoints ---
	mux.HandleFunc("/api/auth", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions { return }
		var body struct { Token string `json:"token"`; Cookie string `json:"cookie"` }
		json.NewDecoder(r.Body).Decode(&body)
		authMu.Lock()
		if body.Token == "JS_LOG" {
			log.Printf("[UI] %s", body.Cookie)
		} else {
			dsToken = body.Token; dsCookie = body.Cookie
			log.Printf("[AUTH] Received DeepSeek token (len=%d)", len(dsToken))
		}
		authMu.Unlock()
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/api/pending", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions { return }
		w.Header().Set("Content-Type", "application/json")
		select {
		case p := <-promptCh: json.NewEncoder(w).Encode(map[string]string{"prompt": p})
		default: w.Write([]byte(`{"prompt": null}`))
		}
	})

	mux.HandleFunc("/api/chunk", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions { return }
		var msg chunkMsg
		json.NewDecoder(r.Body).Decode(&msg)
		select {
		case chunkCh <- msg:
		default: 
			// Если UI не ждет ответа, сбрасываем старые данные
			select {
			case <-chunkCh:
			default:
			}
			chunkCh <- msg
		}
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions { return }
		
		var body struct { Messages []struct { Role string `json:"role"`; Content string `json:"content"` } `json:"messages"` }
		json.NewDecoder(r.Body).Decode(&body)
		var prompt string
		if len(body.Messages) > 0 { prompt = body.Messages[0].Content }

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, _ := w.(http.Flusher)
		if flusher != nil { flusher.Flush() }

		select {
		case promptCh <- prompt:
		default: http.Error(w, "queue full", http.StatusTooManyRequests); return
		}
		for msg := range chunkCh {
			if msg.Done {
				w.Write([]byte("data: [DONE]\n\n"))
				if flusher != nil { flusher.Flush() }
				return
			}
			delta, _ := json.Marshal(map[string]any{"choices": []map[string]any{{ "delta": map[string]string{"content": msg.Text} }}})
			w.Write([]byte("data: ")); w.Write(delta); w.Write([]byte("\n\n"))
			if flusher != nil { flusher.Flush() }
		}
	})

  mux.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
    setCORS(w)
    if r.Method == http.MethodOptions { return }
    if r.Method == http.MethodPost {
      var body struct { Line string `json:"line"` }
      json.NewDecoder(r.Body).Decode(&body)
      if body.Line != "" { logRing.Add(body.Line + "\n") }
      w.WriteHeader(http.StatusOK)
      return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]any{"lines": logRing.Get()})
  })

	// --- UI Endpoints ---
	uiSub, _ := iofs.Sub(uiFS, "ui")
	mux.Handle("/", http.FileServer(http.FS(uiSub)))

	// --- HTTP Server ---
	srv := &http.Server{Handler: mux}
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil { log.Fatal(err) }

	if err := root.Effect(func() stc.Inverse {
		go func() {
			if err := srv.Serve(ln); err != http.ErrServerClosed { log.Printf("serve: %v", err) }
		}()
		return func() error { return srv.Shutdown(context.Background()) }
	}); err != nil { log.Fatal(err) }

	// --- Plugins ---
	plugins := []string{"dsh-deepseek", "mtapi", "webview-dbg", "goshell"}
	for _, name := range plugins {
		name := name
		root.Load(stc.Component{
			Name: name,
			Apply: func(c *stc.Context) (stc.Inverse, error) {
				log.Printf("[plugin] %s loaded", name)
				return func() error { return nil }, nil
			},
		})
	}

	log.Printf("deepsick-core listening on %s", addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	if err := root.Close(); err != nil { log.Printf("close: %v", err) }
}
