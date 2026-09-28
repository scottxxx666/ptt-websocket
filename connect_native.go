//go:build !js

package main

import (
	"net/http"

	"nhooyr.io/websocket"
)

// Connect dials PTT with the Origin header the gateway requires. A browser's
// WebSocket API forbids setting this header, so the js build (connect_js.go)
// dials without it.
func (p *PttConnection) Connect() (err error) {
	p.conn, _, err = websocket.Dial(p.ctx, "wss://ws.ptt.cc/bbs", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{"https://term.ptt.cc"}}})
	if err != nil {
		return err
	}
	return nil
}
