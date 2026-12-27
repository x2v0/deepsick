package main

import (
	"log"
	"os"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/app/go/pkg/repository/fs"
)

// fsComponent — stc-go плагин для локальной ФС (Repository: fs).
// Кубик: goshell/pkg/repository/fs (compile-time). Один код — два режима.
//
// Универсальность: параметр — env FS_ROOT (default "content"), не хардкод.
// Если init error — log, не падает (как mesh/github/android-api/dns).
func fsComponent() stc.Component {
	return stc.Component{
		Name: "fs",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				root := os.Getenv("FS_ROOT")
				if root == "" {
					root = "content"
				}
				f, err := fs.NewFS(root)
				if err != nil {
					log.Printf("[fs] init: %v", err)
					return nil
				}
				log.Printf("[fs] started, root=%s", root)
				return func() error { return f.Close() }
			})
			return nil, nil
		},
	}
}
