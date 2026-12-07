// Application entry point.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/x2v0/goshell-android/shell/go/pkg/repository/fs"
	"github.com/x2v0/goshell-android/shell/go/pkg/server"
)

var (
	authMu   sync.Mutex
	dsToken  string
	dsCookie string
)

// chunkMsg — один кусок SSE-ответа от WebView.
type chunkMsg struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// chunkCh — канал, куда WebView кладёт куски ответа;
// /v1/chat/completions читает из него и стримит в DSH.
var chunkCh = make(chan chunkMsg, 64)

// promptCh — очередь промптов от DSH к WebView.
// /v1/chat/completions кладёт сюда, /api/pending забирает.
var promptCh = make(chan string, 4)

type LogEntry struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

var (
	logMutex sync.Mutex
	logBuf   []LogEntry
	logMax   = 1000
)

func addLog(level, msg string) {
	logMutex.Lock()
	defer logMutex.Unlock()
	now := time.Now().Format("15:04:05")
	logBuf = append(logBuf, LogEntry{Time: now, Level: level, Msg: msg})
	if len(logBuf) > logMax {
		logBuf = logBuf[1:]
	}
	log.Printf("[%s] %s", level, msg)
}

func main() {
	root := flag.String("root", "content", "content directory")
	port := flag.Int("port", 8333, "HTTP listen port")
	flag.Parse()

	repo, err := fs.NewFS(*root)
	if err != nil {
		log.Fatalf("fs.NewFS: %v", err)
	}

	s := server.New(repo)

	// Эндпоинт для приема токена от Java-моста
	s.Mux.HandleFunc("/api/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Token  string `json:"token"`
			Cookie string `json:"cookie"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		authMu.Lock()
		dsToken = body.Token
		dsCookie = body.Cookie
		authMu.Unlock()
		log.Printf("[AUTH] Received DeepSeek token (len=%d)", len(dsToken))
		w.WriteHeader(http.StatusOK)
	})

	// Эндпоинт для WebView: забрать следующий промпт (неблокирующе).
	s.Mux.HandleFunc("/api/pending", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		select {
		case p := <-promptCh:
			log.Printf("[PENDING] handing prompt len=%d", len(p))
			json.NewEncoder(w).Encode(map[string]string{"prompt": p})
		default:
			w.Write([]byte(`{"prompt": null}`))
		}
	})

	// Эндпоинт OpenAI: принимает запросы от DSH, кладёт в очередь,
	// стримит чанки из chunkCh обратно в OpenAI-формате.
	s.Mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var prompt string
		for _, m := range body.Messages {
			if m.Role == "user" {
				prompt = m.Content
			}
		}
		if prompt == "" {
			http.Error(w, "no user message", http.StatusBadRequest)
			return
		}
		log.Printf("[DSH] prompt len=%d, queueing", len(prompt))
		select {
		case promptCh <- prompt:
		default:
			http.Error(w, "queue full", http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, _ := w.(http.Flusher)
		for msg := range chunkCh {
			if msg.Done {
				w.Write([]byte("data: [DONE]\n\n"))
				if flusher != nil {
					flusher.Flush()
				}
				log.Printf("[DSH] done, stream finished")
				return
			}
			delta, _ := json.Marshal(map[string]any{
				"choices": []map[string]any{{
					"delta": map[string]string{"content": msg.Text},
				}},
			})
			w.Write([]byte("data: "))
			w.Write(delta)
			w.Write([]byte("\n\n"))
			if flusher != nil {
				flusher.Flush()
			}
		}
	})

	// Эндпоинт для WebView: приём кусков ответа от DeepSeek.
	s.Mux.HandleFunc("/api/chunk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var msg chunkMsg
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		select {
		case chunkCh <- msg:
			log.Printf("[CHUNK] text=%q done=%v", msg.Text, msg.Done)
		default:
			log.Printf("[CHUNK] buffer full, dropping")
		}
		w.WriteHeader(http.StatusOK)
	})

	// Эндпоинт для сохранения DOM DeepSeek для анализа.

	// Эндпоинт для получения логов (как в mtapi)
	s.Mux.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		logMutex.Lock()
		defer logMutex.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(logBuf)
	})

	// Эндпоинт для проверки статуса авторизации.
	s.Mux.HandleFunc("/api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		authMu.Lock()
		ok := dsToken != ""
		authMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"authenticated": ok})
	})

	s.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		entries, err := repo.List(r.Context(), "")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<h1>DeepSick Bridge is running</h1>\n")
		fmt.Fprintf(w, "<p>Go to DeepSeek Login (top left button) to authenticate.</p>\n")
		fmt.Fprintf(w, "<ul>\n")
		for _, e := range entries {
			kind := "file"
			if e.IsDir {
				kind = "dir"
			}
			fmt.Fprintf(w, "<li>%s (%s, %d bytes)</li>\n", e.Path, kind, e.Size)
		}
		fmt.Fprintf(w, "</ul>\n")
	})

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Printf("listening on %s", addr)
	log.Fatal(s.Run(addr))
}
