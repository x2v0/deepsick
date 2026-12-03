// Application entry point.
package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "net/http"
    "sync"

    "github.com/x2v0/goshell-android/shell/go/pkg/repository/fs"
    "github.com/x2v0/goshell-android/shell/go/pkg/server"
)

var (
    authMu     sync.Mutex
    dsToken    string
    dsCookie   string
)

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

    // Эндпоинт для WebView: проверка новых задач
    s.Mux.HandleFunc("/api/pending", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"prompt": null}`))
    })

    // Эндпоинт OpenAI: принимает запросы от DSH
    s.Mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "POST only", http.StatusMethodNotAllowed)
            return
        }
        log.Printf("[DSH] Received chat completion request")
        w.Header().Set("Content-Type", "text/event-stream")
        w.Header().Set("Cache-Control", "no-cache")
        w.Header().Set("Connection", "keep-alive")
        w.Write([]byte("data: {\"choices\": [{\"delta\": {\"content\": \"Hello from Go!\"}}]}\n\n"))
        w.Write([]byte("data: [DONE]\n\n"))
    })

    // Эндпоинт для проверки статуса авторизации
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
