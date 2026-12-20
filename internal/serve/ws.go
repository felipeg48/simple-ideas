package serve

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A WebSocket for the drawer's shells (RFC 6455, the little of it a shell
// needs: one connection, text and binary messages, ping, close). Browsers
// let a page hold only six HTTP/1.1 connections per host, and the Studio, its
// preview, a deck tab and every shell's output stream share them; once they
// are used up a keystroke's POST waits forever. WebSockets do not count
// against that limit, and keystrokes ride the same socket.

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

type wsConn struct {
	c  net.Conn
	br *bufio.Reader
	mu sync.Mutex // one writer at a time
}

// wsUpgrade answers the handshake; the caller guards Host and Origin.
func wsUpgrade(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || key == "" {
		http.Error(w, "want a WebSocket", http.StatusBadRequest)
		return nil, errors.New("not a websocket request")
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no WebSocket here", http.StatusInternalServerError)
		return nil, errors.New("cannot hijack")
	}
	c, brw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	c.SetDeadline(time.Time{})
	_, err = c.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
		base64.StdEncoding.EncodeToString(sum[:]) + "\r\n\r\n"))
	if err != nil {
		c.Close()
		return nil, err
	}
	return &wsConn{c: c, br: brw.Reader}, nil
}

// write sends one unfragmented frame (server frames are never masked).
func (ws *wsConn) write(op byte, p []byte) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	h := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		h = append(h, byte(n))
	case n < 1<<16:
		h = append(h, 126, byte(n>>8), byte(n))
	default:
		h = append(h, 127)
		h = binary.BigEndian.AppendUint64(h, uint64(n))
	}
	if _, err := ws.c.Write(append(h, p...)); err != nil {
		return err
	}
	return nil
}

// read returns the next data message (text or binary), answering pings; io.EOF on close.
func (ws *wsConn) read() ([]byte, error) {
	var msg []byte
	for {
		var h [2]byte
		if _, err := io.ReadFull(ws.br, h[:]); err != nil {
			return nil, err
		}
		fin, op, masked := h[0]&0x80 != 0, h[0]&0x0f, h[1]&0x80 != 0
		n := uint64(h[1] & 0x7f)
		switch n {
		case 126:
			var b [2]byte
			if _, err := io.ReadFull(ws.br, b[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
		case 127:
			var b [8]byte
			if _, err := io.ReadFull(ws.br, b[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(b[:])
		}
		if !masked || n > 1<<20 || uint64(len(msg))+n > 1<<20 {
			return nil, errors.New("bad frame") // clients must mask; a keystroke message is small
		}
		var mask [4]byte
		if _, err := io.ReadFull(ws.br, mask[:]); err != nil {
			return nil, err
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(ws.br, p); err != nil {
			return nil, err
		}
		for i := range p {
			p[i] ^= mask[i%4]
		}
		switch op {
		case 0x8: // close
			ws.write(0x8, nil)
			return nil, io.EOF
		case 0x9: // ping
			ws.write(0xA, p)
			continue
		case 0xA: // pong
			continue
		}
		msg = append(msg, p...)
		if fin {
			return msg, nil
		}
	}
}

func (ws *wsConn) close() { ws.c.Close() }

// ws is GET ws?id=N: the shell's output as binary messages (after a text
// message "replay N" on a reattach, as out's X-Si-Replay) and its input as
// the messages the page sends. The connection ends when the shell does.
func (h *termHub) ws(w http.ResponseWriter, r *http.Request) {
	s := h.get(r)
	if s == nil {
		http.NotFound(w, r)
		return
	}
	ws, err := wsUpgrade(w, r)
	if err != nil {
		return
	}
	defer ws.close()
	sub := &termSub{ch: make(chan []byte, 64), replaced: make(chan struct{}), gone: make(chan struct{})}
	replay, again := s.attach(sub)
	defer s.detach(sub)
	if again {
		ws.write(0x1, []byte("replay "+strconv.Itoa(len(replay))))
	}
	if len(replay) > 0 {
		ws.write(0x2, replay)
	}
	done := make(chan struct{})
	go func() { // keystrokes, in order
		defer close(done)
		for {
			p, err := ws.read()
			if err != nil {
				return
			}
			if _, err := s.pty.Write(p); err != nil {
				return
			}
		}
	}()
	for {
		select {
		case b := <-sub.ch:
			if ws.write(0x2, b) != nil {
				return
			}
		case <-s.exited:
			for { // what the pump sent before it ended
				select {
				case b := <-sub.ch:
					ws.write(0x2, b)
				default:
					ws.write(0x8, []byte{0x03, 0xe8}) // 1000: normal
					return
				}
			}
		case <-sub.replaced:
			ws.write(0x8, []byte{0x03, 0xe8})
			return
		case <-done:
			return
		}
	}
}
