package main

import (
	"log"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/app/go/pkg/dns"
)

// dnsComponent — stc-go плагин для DoH (Cloudflare 1.1.1.1).
// Кубик: goshell/pkg/dns (compile-time). Один код — два режима.
func dnsComponent() stc.Component {
	return stc.Component{
		Name: "dns",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			doh := dns.NewDoH()
			_ = doh
			log.Printf("[dns] DoH ready (1.1.1.1)")
			return func() error { return nil }, nil
		},
	}
}
