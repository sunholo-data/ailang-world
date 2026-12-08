package taskbridge

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

const (
	wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	wsOpContinuation = 0x0
	wsOpText         = 0x1
	wsOpBinary       = 0x2
	wsOpClose        = 0x8
	wsOpPing         = 0x9
	wsOpPong         = 0xA
)

// wsConn is a minimal pure-stdlib RFC 6455 WebSocket connection over net.Conn.
// Client frames are masked (RFC 6455 §5.1); server frames may be unmasked.
type wsConn struct {
	conn         net.Conn
	br           *bufio.Reader
	isClient     bool
	maxWireBytes int64
}

func newWSConn(conn net.Conn, br *bufio.Reader, isClient bool, maxWireBytes int64) *wsConn {
	if br == nil {
		br = bufio.NewReaderSize(conn, 32*1024)
	}
	if maxWireBytes <= 0 {
		maxWireBytes = MaxWireFrameBytes
	}
	return &wsConn{
		conn:         conn,
		br:           br,
		isClient:     isClient,
		maxWireBytes: maxWireBytes,
	}
}

func (w *wsConn) Close() error {
	return w.conn.Close()
}

// clientHandshake performs the RFC 6455 §4.1 HTTP/1.1 Upgrade handshake over conn.
func clientHandshake(ctx context.Context, conn net.Conn, host, path string, maxWireBytes int64) (*wsConn, error) {
	if path == "" {
		path = "/"
	}
	var nonce [16]byte
	if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
		return nil, fmt.Errorf("taskbridge: ws nonce: %w", err)
	}
	key := base64.StdEncoding.EncodeToString(nonce[:])
	wantAccept := computeWSAccept(key)

	done := watchContextDeadline(ctx, conn)
	defer done()

	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		path, host, key)
	if _, err := io.WriteString(conn, req); err != nil {
		return nil, fmt.Errorf("taskbridge: ws handshake write: %w", err)
	}

	br := bufio.NewReaderSize(conn, 32*1024)
	statusLine, err := readHTTPLine(br, 4096)
	if err != nil {
		return nil, fmt.Errorf("taskbridge: ws handshake status: %w", err)
	}
	if !strings.HasPrefix(statusLine, "HTTP/1.1 101 ") {
		return nil, fmt.Errorf("taskbridge: ws handshake refused: %q", statusLine)
	}

	var gotUpgrade, gotConn, gotAccept string
	for i := 0; i < 64; i++ {
		line, err := readHTTPLine(br, 4096)
		if err != nil {
			return nil, fmt.Errorf("taskbridge: ws handshake header: %w", err)
		}
		if line == "" {
			break
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		val := strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "upgrade":
			gotUpgrade = strings.ToLower(val)
		case "connection":
			gotConn = strings.ToLower(val)
		case "sec-websocket-accept":
			gotAccept = val
		}
	}
	if gotUpgrade != "websocket" {
		return nil, fmt.Errorf("taskbridge: ws handshake missing Upgrade: websocket (got %q)", gotUpgrade)
	}
	if !strings.Contains(gotConn, "upgrade") {
		return nil, fmt.Errorf("taskbridge: ws handshake missing Connection: Upgrade (got %q)", gotConn)
	}
	if gotAccept != wantAccept {
		return nil, fmt.Errorf("taskbridge: ws handshake bad Sec-WebSocket-Accept")
	}

	_ = conn.SetDeadline(time.Time{})
	return newWSConn(conn, br, true, maxWireBytes), nil
}

// serverHandshake performs the server side of RFC 6455 §4.2 (used by in-process tests).
func serverHandshake(conn net.Conn, maxWireBytes int64) (*wsConn, error) {
	br := bufio.NewReaderSize(conn, 32*1024)
	reqLine, err := readHTTPLine(br, 4096)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(reqLine, "GET ") || !strings.HasSuffix(reqLine, " HTTP/1.1") {
		return nil, fmt.Errorf("bad ws request line %q", reqLine)
	}
	var key string
	for i := 0; i < 64; i++ {
		line, err := readHTTPLine(br, 4096)
		if err != nil {
			return nil, err
		}
		if line == "" {
			break
		}
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(k), "sec-websocket-key") {
			key = strings.TrimSpace(v)
		}
	}
	if key == "" {
		return nil, errors.New("missing Sec-WebSocket-Key")
	}
	resp := fmt.Sprintf("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		computeWSAccept(key))
	if _, err := io.WriteString(conn, resp); err != nil {
		return nil, err
	}
	return newWSConn(conn, br, false, maxWireBytes), nil
}

func computeWSAccept(key string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, key)
	_, _ = io.WriteString(h, wsGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func readHTTPLine(br *bufio.Reader, maxLen int) (string, error) {
	var b []byte
	for {
		frag, isPrefix, err := br.ReadLine()
		if err != nil {
			return "", err
		}
		b = append(b, frag...)
		if len(b) > maxLen {
			return "", errors.New("http header line exceeds limit")
		}
		if !isPrefix {
			return string(b), nil
		}
	}
}

func watchContextDeadline(ctx context.Context, conn net.Conn) func() {
	if d, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(d)
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-ctx.Done():
			_ = conn.SetDeadline(time.Now())
		case <-stop:
		}
	}()
	return func() {
		close(stop)
		<-done
		if ctx.Err() == nil {
			_ = conn.SetDeadline(time.Time{})
		}
	}
}

// writeFrame sends a single WebSocket frame.
func (w *wsConn) writeFrame(ctx context.Context, opcode byte, payload []byte) error {
	if int64(len(payload)) > w.maxWireBytes {
		return fmt.Errorf("taskbridge: frame size %d exceeds max wire frame cap %d", len(payload), w.maxWireBytes)
	}
	done := watchContextDeadline(ctx, w.conn)
	defer done()

	var hdr [14]byte
	hdr[0] = 0x80 | (opcode & 0x0f) // FIN=1
	n := 2
	maskBit := byte(0)
	if w.isClient {
		maskBit = 0x80
	}
	l := len(payload)
	switch {
	case l < 126:
		hdr[1] = maskBit | byte(l)
	case l <= 0xffff:
		hdr[1] = maskBit | 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(l))
		n = 4
	default:
		hdr[1] = maskBit | 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(l))
		n = 10
	}
	var maskKey [4]byte
	if w.isClient {
		if _, err := io.ReadFull(rand.Reader, maskKey[:]); err != nil {
			return err
		}
		copy(hdr[n:n+4], maskKey[:])
		n += 4
	}
	if _, err := w.conn.Write(hdr[:n]); err != nil {
		return err
	}
	if l == 0 {
		return nil
	}
	if !w.isClient {
		_, err := w.conn.Write(payload)
		return err
	}
	masked := make([]byte, l)
	for i := 0; i < l; i++ {
		masked[i] = payload[i] ^ maskKey[i&3]
	}
	_, err := w.conn.Write(masked)
	return err
}

// readMessage reads a full text/binary WebSocket message, handling fragmentation and ping/pong/close control frames.
func (w *wsConn) readMessage(ctx context.Context) ([]byte, error) {
	done := watchContextDeadline(ctx, w.conn)
	defer done()

	var msg []byte
	inFrag := false
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(w.br, hdr[:]); err != nil {
			return nil, err
		}
		fin := hdr[0]&0x80 != 0
		opcode := hdr[0] & 0x0f
		masked := hdr[1]&0x80 != 0
		plen := uint64(hdr[1] & 0x7f)

		switch plen {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(w.br, ext[:]); err != nil {
				return nil, err
			}
			plen = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(w.br, ext[:]); err != nil {
				return nil, err
			}
			plen = binary.BigEndian.Uint64(ext[:])
		}

		if plen > uint64(w.maxWireBytes) || int64(len(msg))+int64(plen) > w.maxWireBytes {
			return nil, fmt.Errorf("taskbridge: incoming frame exceeds max wire frame cap (%d bytes)", w.maxWireBytes)
		}

		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(w.br, maskKey[:]); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, plen)
		if plen > 0 {
			if _, err := io.ReadFull(w.br, payload); err != nil {
				return nil, err
			}
			if masked {
				for i := range payload {
					payload[i] ^= maskKey[i&3]
				}
			}
		}

		switch opcode {
		case wsOpPing:
			_ = w.writeFrame(ctx, wsOpPong, payload)
			continue
		case wsOpPong:
			continue
		case wsOpClose:
			return nil, io.EOF
		case wsOpText, wsOpBinary:
			if inFrag {
				return nil, errors.New("taskbridge: unexpected data frame while fragmented")
			}
			msg = append(msg, payload...)
			if fin {
				return msg, nil
			}
			inFrag = true
		case wsOpContinuation:
			if !inFrag {
				return nil, errors.New("taskbridge: unexpected continuation frame")
			}
			msg = append(msg, payload...)
			if fin {
				return msg, nil
			}
		default:
			return nil, fmt.Errorf("taskbridge: unsupported websocket opcode 0x%x", opcode)
		}
	}
}
