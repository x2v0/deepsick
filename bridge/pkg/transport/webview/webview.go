// Package webview implements transport.Transport for Android WebView.
// The WebView lives in Java; this package talks to it over a JS bridge or HTTP.
package webview

import (
	"context"

	"github.com/x2v0/deepsick/bridge/pkg/transport"
)

type Transport struct {
	BridgeURL string
}

func New(bridgeURL string) *Transport { return &Transport{BridgeURL: bridgeURL} }

func (t *Transport) Name() string { return "webview" }

func (t *Transport) Start(ctx context.Context) error { return transport.ErrNotImplemented }

func (t *Transport) Stop(ctx context.Context) error { return nil }

func (t *Transport) Login(ctx context.Context) error { return transport.ErrNotImplemented }

func (t *Transport) Send(ctx context.Context, req transport.Request) (<-chan transport.Chunk, error) {
	return nil, transport.ErrNotImplemented
}
