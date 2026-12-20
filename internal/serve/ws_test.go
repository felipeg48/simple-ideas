package serve

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestWebSocketEcho: the handshake, a masked client message in two
// fragments, a ping answered, and an unmasked server frame back.
func TestWebSocketEcho(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := wsUpgrade(w, r)
		if err != nil {
			return
		}
		defer ws.close()
		p, err := ws.read()
		if err != nil {
			return
		}
		ws.write(0x2, append([]byte("got "), p...))
	}))
	defer ts.Close()
	c, err := net.Dial("tcp", strings.TrimPrefix(ts.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	key := "dGhlIHNhbXBsZSBub25jZQ=="
	io.WriteString(c, "GET / HTTP/1.1\r\nHost: x\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: "+key+"\r\nSec-WebSocket-Version: 13\r\n\r\n")
	br := bufio.NewReader(c)
	res, err := http.ReadResponse(br, nil)
	if err != nil || res.StatusCode != 101 {
		t.Fatalf("handshake: %v %v", res, err)
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	if res.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		t.Fatal("bad accept")
	}
	frame := func(fin bool, op byte, p string) []byte {
		b := byte(op)
		if fin {
			b |= 0x80
		}
		m := [4]byte{1, 2, 3, 4}
		out := []byte{b, 0x80 | byte(len(p)), m[0], m[1], m[2], m[3]}
		for i := 0; i < len(p); i++ {
			out = append(out, p[i]^m[i%4])
		}
		return out
	}
	c.Write(frame(false, 0x1, "echo "))
	c.Write(frame(true, 0x9, "pi")) // a ping between fragments
	c.Write(frame(true, 0x0, "hi\r"))
	var h [2]byte
	io.ReadFull(br, h[:])
	pong := make([]byte, h[1])
	io.ReadFull(br, pong)
	if h[0] != 0x8A || string(pong) != "pi" {
		t.Fatalf("pong: %x %q", h, pong)
	}
	io.ReadFull(br, h[:])
	got := make([]byte, h[1])
	io.ReadFull(br, got)
	if h[0] != 0x82 || string(got) != "got echo hi\r" {
		t.Fatalf("echo: %x %q", h, got)
	}
}
