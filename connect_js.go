//go:build js

package main

import "nhooyr.io/websocket"

// Connect dials PTT without an Origin header: the browser's WebSocket API
// forbids setting it (see connect_native.go for the non-js counterpart).
func (p *PttConnection) Connect() (err error) {
	p.conn, _, err = websocket.Dial(p.ctx, "wss://ws.ptt.cc/bbs", &websocket.DialOptions{})
	if err != nil {
		return err
	}
	return nil
}
