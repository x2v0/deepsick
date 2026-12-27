package main

import (
	"fmt"
	"log"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/app/go/pkg/mesh"
)

// meshComponent — stc-go плагин для Yggdrasil-нода (runtime, deepsick).
// Кубик: goshell/pkg/mesh (compile-time, sick). Один код — два режима.
func meshComponent() stc.Component {
	return stc.Component{
		Name: "mesh",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			// ygg.New блокирует (ждёт peer) — в Effect, откат — Close.
			ctx.Effect(func() stc.Inverse {
				n, err := mesh.Init()
				if err != nil {
					log.Printf("[mesh] init: %v", err)
					return nil
				}
				log.Printf("[mesh] started, address=%v", n.Status()["address"])
				return func() error { return mesh.Close() }
			})
			return nil, nil
		},
	}
}

// checkMesh — проверка, что ygg-модуль доступен (compile-time).
var _ = fmt.Sprintf
