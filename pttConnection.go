package main

import (
	"bytes"
	"context"
	"golang.org/x/text/transform"
	"io"
	"net/http"
	"nhooyr.io/websocket"
	"regexp"
	"time"
)

type PttConnection struct {
	ctx  context.Context
	conn *websocket.Conn
}

func NewPttConnection(ctx context.Context) *PttConnection {
	return &PttConnection{ctx: ctx}
}

func (p *PttConnection) Connect() (err error) {
	p.conn, _, err = websocket.Dial(p.ctx, "wss://ws.ptt.cc/bbs", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{"https://term.ptt.cc"}}})
	if err != nil {
		return err
	}
	return nil
}

func (p *PttConnection) Close() {
	p.conn.Close(websocket.StatusInternalError, "")
}

func (p *PttConnection) readWithTimeout(duration time.Duration) ([]byte, error) {
	timeout, cancelFunc := context.WithTimeout(context.Background(), duration)
	defer cancelFunc()
	_, data, err := p.conn.Read(timeout)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// keep websocket reading until message size less than 1024
func (p *PttConnection) Read(duration time.Duration) ([]byte, error) {
	var all []byte
	for {
		data, err := p.readWithTimeout(duration)
		if err != nil {
			return nil, err
		}
		all = append(all, data...)
		if len(data) < 1024 {
			break
		}
	}
	reader := transform.NewReader(bytes.NewBuffer(cleanData(all)), NewUaoDecoder())

	utf8, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	return utf8, nil
}

// cursorLineBreak matches the cursor-position codes PTT uses as implicit
// line breaks between screen rows.
var cursorLineBreak = regexp.MustCompile(`\x1B\[\d+;[234]H`)

// csiSequence matches any ECMA-48 (ANSI X3.64) CSI control sequence:
// ESC '[' followed by parameter bytes (0x30-0x3F), intermediate bytes
// (0x20-0x2F), and a final byte (0x40-0x7E). Matching the general form
// instead of enumerating known codes means new PTT control codes get
// consumed wholesale instead of leaking stray bytes into the decoded
// screen text. See https://vt100.net/emu/ctrlseq_dec.html.
var csiSequence = regexp.MustCompile(`\x1B\[[0-?]*[ -/]*[@-~]`)

func cleanData(data []byte) []byte {
	// Replace cursor-position codes that mean a new line before wiping
	// out all other control sequences.
	data = cursorLineBreak.ReplaceAll(data, []byte("\n"))

	// Consume any other CSI sequence whole.
	data = csiSequence.ReplaceAll(data, nil)

	// Remove carriage returns.
	data = bytes.ReplaceAll(data, []byte{'\r'}, nil)

	// Remove backspaces.
	data = bytes.ReplaceAll(data, []byte{' ', '\x08'}, nil)

	return data
}

func (p *PttConnection) Send(data []byte) error {
	err := p.conn.Write(context.Background(), websocket.MessageBinary, data)
	if err != nil {
		logError("send fail", err)
		return err
	}
	return nil
}
