// deepsick bridge entry point.
// Wires the OpenAI handler to a transport, and the registry of sources.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/x2v0/deepsick/bridge/pkg/openai"
	"github.com/x2v0/deepsick/bridge/pkg/sources"
	"github.com/x2v0/deepsick/bridge/pkg/transport"
	"github.com/x2v0/deepsick/bridge/pkg/transport/browser"
	"github.com/x2v0/deepsick/bridge/pkg/transport/webview"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8333", "HTTP listen address")
	kind := flag.String("transport", "webview", "transport: webview | browser")
	bridgeURL := flag.String("bridge-url", "", "WebView bridge URL (webview transport)")
	cdpURL := flag.String("cdp-url", "", "CDP URL (browser transport)")
	flag.Parse()

	var t transport.Transport
	switch *kind {
	case "webview":
		t = webview.New(*bridgeURL)
	case "browser":
		t = browser.New(*cdpURL)
	default:
		log.Fatalf("unknown transport: %s", *kind)
	}

	reg := sources.New()
	_ = reg // TODO: load sources from config

	h := openai.New(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", h.ChatCompletions)
	mux.HandleFunc("/v1/models", h.Models)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Printf("deepsick bridge listening on %s (transport=%s)", *addr, t.Name())
	log.Fatal(http.ListenAndServe(*addr, mux))
}
