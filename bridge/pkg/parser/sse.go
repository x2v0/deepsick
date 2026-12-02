// Package parser implements the SSE parser for chat.deepseek.com responses.
// Protocol reference: cv-superding/dsh-deepseek-web-login (src/webapi.ts).
package parser

import (
	"bufio"
	"io"
)

type Event struct {
	Name string
	Data string
}

// ParseSSE reads SSE events from r and calls fn for each.
// TODO: port response/fragments + thinking_content logic from webapi.ts.
func ParseSSE(r io.Reader, fn func(Event) error) error {
	scanner := bufio.NewScanner(r)
	var ev Event
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if ev.Data != "" || ev.Name != "" {
				if err := fn(ev); err != nil {
					return err
				}
			}
			ev = Event{}
			continue
		}
		if len(line) > 6 && line[:6] == "event:" {
			ev.Name = line[7:]
		} else if len(line) > 5 && line[:5] == "data:" {
			ev.Data = line[6:]
		}
	}
	return scanner.Err()
}
