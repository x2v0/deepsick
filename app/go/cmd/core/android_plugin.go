package main

import (
	"context"
	"log"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/app/go/pkg/android-api"
)

// androidAPIComponent — stc-go плагин для android-api (JSON-RPC к JavaBridge).
// Кубик: goshell/pkg/android-api (compile-time, sick). Один код — два режима.
func androidAPIComponent() stc.Component {
	return stc.Component{
		Name: "android-api",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			api := androidapi.New()
			api.Start(context.Background())
			log.Printf("[android-api] started (methods=%d)", len(androidapi.Methods()))
			return func() error { return nil }, nil
		},
	}
}
