package main

import (
	"log"
	"os"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/app/go/pkg/repository/github"
)

// githubComponent — stc-go плагин для GitHub Repository (REST API).
// Кубик: goshell/pkg/repository/github (compile-time). Один код — два режима.
//
// Универсальность: параметр — env GITHUB_URL (github://owner/repo?branch=main),
// не хардкод. Если не задан — плагин пропускается (не падает).
// Если init error — лог, не падает (как mesh/android-api/dns).
func githubComponent() stc.Component {
	return stc.Component{
		Name: "github",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				url := os.Getenv("GITHUB_URL")
				if url == "" {
					log.Printf("[github] skipped: GITHUB_URL not set")
					return nil
				}
				gh, err := github.New(url)
				if err != nil {
					log.Printf("[github] init: %v", err)
					return nil
				}
				log.Printf("[github] started, url=%s", url)
				return func() error { return gh.Close() }
			})
			return nil, nil
		},
	}
}
