// Package transport defines the interface between the bridge core and
// whatever holds a chat.deepseek.com session: Android WebView, a desktop
// browser, or a headless browser in CI.
package transport

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("transport: not implemented")

type Request struct {
	Model    string
	Messages []Message
	Stream   bool
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Chunk struct {
	Delta     string
	Reasoning string
	Done      bool
	Err       error
}

type Transport interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Send(ctx context.Context, req Request) (<-chan Chunk, error)
	Login(ctx context.Context) error
}
