// Package browser implements transport.Transport for desktop browsers
// (Edge/Chrome via CDP). Same path as cv-superding/dsh-deepseek-web-login.
package browser

import (
	"context"

	"github.com/x2v0/deepsick/bridge/pkg/transport"
)

type Transport struct {
	CDPURL string
}

func New(cdpURL string) *Transport { return &Transport{CDPURL: cdpURL} }

func (t *Transport) Name() string { return "browser" }

func (t *Transport) Start(ctx context.Context) error { return transport.ErrNotImplemented }

func (t *Transport) Stop(ctx context.Context) error { return nil }

func (t *Transport) Login(ctx context.Context) error { return transport.ErrNotImplemented }

func (t *Transport) Send(ctx context.Context, req transport.Request) (<-chan transport.Chunk, error) {
	return nil, transport.ErrNotImplemented
}
