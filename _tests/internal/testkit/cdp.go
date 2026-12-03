package testkit

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// FindChromiumBin locates a local Chromium/Chrome executable.
func FindChromiumBin() (string, error) {
	if env := os.Getenv("SYNA_TEST_CHROMIUM_BIN"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env, nil
		}
		if p, err := exec.LookPath(env); err == nil {
			return p, nil
		}
		return "", fmt.Errorf("SYNA_TEST_CHROMIUM_BIN %q not found", env)
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no chromium/chrome executable found on PATH")
}

type cdpWebSocket struct {
	conn net.Conn
	r    *bufio.Reader
}

func dialCDPWebSocket(wsURL string, timeout time.Duration) (*cdpWebSocket, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, err
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":80"
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}

	conn, err := net.DialTimeout("tcp", host, timeout)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		_ = conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes[:])

	req := fmt.Sprintf(
		"GET %s HTTP/1.1\r\n"+
			"Host: %s\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Key: %s\r\n"+
			"Sec-WebSocket-Version: 13\r\n\r\n",
		path, host, key,
	)
	if _, err := conn.Write([]byte(req)); err != nil {
		_ = conn.Close()
		return nil, err
	}

	br := bufio.NewReaderSize(conn, 64*1024)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("websocket handshake read status: %w", err)
	}
	if !strings.Contains(statusLine, "101") {
		_ = conn.Close()
		return nil, fmt.Errorf("unexpected websocket handshake status: %s", strings.TrimSpace(statusLine))
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("websocket handshake read headers: %w", err)
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	_ = conn.SetDeadline(time.Time{})

	return &cdpWebSocket{conn: conn, r: br}, nil
}

func (ws *cdpWebSocket) sendFrame(opcode byte, payload []byte) error {
	var header bytes.Buffer
	header.WriteByte(0x80 | (opcode & 0x0f))

	n := len(payload)
	switch {
	case n < 126:
		header.WriteByte(0x80 | byte(n))
	case n < 65536:
		header.WriteByte(0x80 | 126)
		var ext [2]byte
		binary.BigEndian.PutUint16(ext[:], uint16(n))
		header.Write(ext[:])
	default:
		header.WriteByte(0x80 | 127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		header.Write(ext[:])
	}

	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	header.Write(mask[:])

	masked := make([]byte, n)
	for i, b := range payload {
		masked[i] = b ^ mask[i%4]
	}

	if _, err := ws.conn.Write(header.Bytes()); err != nil {
		return err
	}
	if n > 0 {
		if _, err := ws.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

func (ws *cdpWebSocket) sendText(text []byte) error {
	return ws.sendFrame(0x1, text)
}

func (ws *cdpWebSocket) recvText() ([]byte, error) {
	var assembled bytes.Buffer
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(ws.r, hdr[:]); err != nil {
			return nil, err
		}
		fin := (hdr[0] & 0x80) != 0
		opcode := hdr[0] & 0x0f
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7f)

		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(ws.r, ext[:]); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(ws.r, ext[:]); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}

		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(ws.r, maskKey[:]); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(ws.r, payload); err != nil {
				return nil, err
			}
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i%4]
			}
		}

		switch opcode {
		case 0x8:
			return nil, io.EOF
		case 0x9:
			_ = ws.sendFrame(0xA, payload)
			continue
		case 0xA:
			continue
		}

		assembled.Write(payload)
		if fin {
			return assembled.Bytes(), nil
		}
	}
}

func (ws *cdpWebSocket) close() {
	_ = ws.conn.SetDeadline(time.Now().Add(time.Second))
	_ = ws.sendFrame(0x8, nil)
	_ = ws.conn.Close()
}

// CDPDriver manages a headless Chromium process and talks Chrome DevTools Protocol 1.3 over WebSocket.
type CDPDriver struct {
	chromiumBin string
	userDataDir string
	cmd         *exec.Cmd

	mu            sync.Mutex
	ws            *cdpWebSocket
	cmdID         int
	exceptions    []string
	consoleErrors []string
}

// NewCDPDriver creates a new unstarted CDPDriver for chromiumBin.
func NewCDPDriver(chromiumBin string) *CDPDriver {
	return &CDPDriver{chromiumBin: chromiumBin}
}

// Start launches headless Chromium and attaches to its primary page target via CDP.
func (d *CDPDriver) Start() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("allocate debug port: %w", err)
	}
	debugPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	userDataDir, err := os.MkdirTemp("", "syna-cdp-*")
	if err != nil {
		return err
	}
	d.userDataDir = userDataDir

	args := []string{
		"--headless=new",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--no-proxy-server",
		fmt.Sprintf("--remote-debugging-port=%d", debugPort),
		"--remote-allow-origins=*",
		"--user-data-dir=" + userDataDir,
		"--window-size=1280,900",
		"about:blank",
	}

	var env []string
	for _, kv := range os.Environ() {
		k, _, ok := strings.Cut(kv, "=")
		if ok && strings.Contains(strings.ToUpper(k), "PROXY") {
			continue
		}
		env = append(env, kv)
	}

	cmd := exec.Command(d.chromiumBin, args...)
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		return fmt.Errorf("start chromium: %w", err)
	}
	d.cmd = cmd

	httpClient := &http.Client{
		Transport: &http.Transport{Proxy: nil},
		Timeout:   time.Second,
	}

	var targetWS string
	deadline := time.Now().Add(15 * time.Second)
	listURL := fmt.Sprintf("http://127.0.0.1:%d/json/list", debugPort)
	for time.Now().Before(deadline) {
		resp, err := httpClient.Get(listURL)
		if err == nil {
			var targets []struct {
				Type                 string `json:"type"`
				WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
			}
			decodeErr := json.NewDecoder(resp.Body).Decode(&targets)
			_ = resp.Body.Close()
			if decodeErr == nil {
				for _, t := range targets {
					if t.Type == "page" && t.WebSocketDebuggerURL != "" {
						targetWS = t.WebSocketDebuggerURL
						break
					}
				}
			}
			if targetWS != "" {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if targetWS == "" {
		_ = d.Close()
		return errors.New("timed out waiting for Chromium CDP debug endpoint")
	}

	ws, err := dialCDPWebSocket(targetWS, 15*time.Second)
	if err != nil {
		_ = d.Close()
		return fmt.Errorf("dial CDP websocket: %w", err)
	}
	d.ws = ws

	initCmds := []struct {
		method string
		params any
	}{
		{"Page.enable", nil},
		{"Runtime.enable", nil},
		{"DOM.enable", nil},
		{"Network.enable", nil},
		{"Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true}},
		{"Emulation.setDeviceMetricsOverride", map[string]any{
			"width":             1280,
			"height":            900,
			"deviceScaleFactor": 1,
			"mobile":            false,
		}},
		{"Network.setBlockedURLs", map[string]any{
			"urls": []string{
				"https://www.google.com/*",
				"https://js.stripe.com/*",
				"https://fonts.googleapis.com/*",
				"https://fonts.gstatic.com/*",
				"https://use.fontawesome.com/*",
			},
		}},
	}
	for _, c := range initCmds {
		if _, err := d.SendCmd(c.method, c.params); err != nil {
			_ = d.Close()
			return fmt.Errorf("CDP init %s: %w", c.method, err)
		}
	}

	return nil
}

// SendCmd sends a CDP command and waits for its matching response, capturing interim runtime events.
func (d *CDPDriver) SendCmd(method string, params any) (json.RawMessage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.ws == nil {
		return nil, errors.New("CDP websocket is not connected")
	}

	d.cmdID++
	cid := d.cmdID
	if params == nil {
		params = map[string]any{}
	}
	reqBytes, err := json.Marshal(map[string]any{
		"id":     cid,
		"method": method,
		"params": params,
	})
	if err != nil {
		return nil, err
	}

	_ = d.ws.conn.SetDeadline(time.Now().Add(15 * time.Second))
	defer d.ws.conn.SetDeadline(time.Time{})

	if err := d.ws.sendText(reqBytes); err != nil {
		return nil, fmt.Errorf("CDP send %s: %w", method, err)
	}

	for {
		raw, err := d.ws.recvText()
		if err != nil {
			return nil, fmt.Errorf("CDP recv %s: %w", method, err)
		}

		var msg struct {
			ID     int             `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			return nil, fmt.Errorf("CDP decode %s: %w", method, err)
		}

		if msg.ID == cid {
			if len(msg.Error) > 0 && string(msg.Error) != "null" {
				return nil, fmt.Errorf("CDP %s error: %s", method, string(msg.Error))
			}
			return msg.Result, nil
		}

		d.handleEventLocked(msg.Method, msg.Params)
	}
}

func (d *CDPDriver) handleEventLocked(method string, rawParams json.RawMessage) {
	switch method {
	case "Runtime.exceptionThrown":
		var p struct {
			ExceptionDetails struct {
				Text      string `json:"text"`
				Exception struct {
					Description string `json:"description"`
				} `json:"exception"`
			} `json:"exceptionDetails"`
		}
		if err := json.Unmarshal(rawParams, &p); err == nil {
			desc := p.ExceptionDetails.Exception.Description
			if desc == "" {
				desc = p.ExceptionDetails.Text
			}
			if desc == "" {
				desc = string(rawParams)
			}
			d.exceptions = append(d.exceptions, desc)
		}
	case "Runtime.consoleAPICalled":
		var p struct {
			Type string `json:"type"`
			Args []struct {
				Value       any    `json:"value"`
				Description string `json:"description"`
			} `json:"args"`
		}
		if err := json.Unmarshal(rawParams, &p); err == nil && p.Type == "error" {
			parts := make([]string, 0, len(p.Args))
			for _, a := range p.Args {
				if a.Value != nil {
					parts = append(parts, fmt.Sprint(a.Value))
				} else if a.Description != "" {
					parts = append(parts, a.Description)
				}
			}
			d.consoleErrors = append(d.consoleErrors, strings.Join(parts, " "))
		}
	}
}

// ClearErrors clears recorded runtime exceptions and console.error messages.
func (d *CDPDriver) ClearErrors() {
	d.mu.Lock()
	d.exceptions = d.exceptions[:0]
	d.consoleErrors = d.consoleErrors[:0]
	d.mu.Unlock()
}

// Errors returns copies of recorded runtime exceptions and console.error logs.
func (d *CDPDriver) Errors() (exceptions []string, consoleErrors []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.exceptions) > 0 {
		exceptions = append([]string(nil), d.exceptions...)
	}
	if len(d.consoleErrors) > 0 {
		consoleErrors = append([]string(nil), d.consoleErrors...)
	}
	return exceptions, consoleErrors
}

// EvalRaw evaluates a JS expression in the page and returns result.value as raw JSON.
func (d *CDPDriver) EvalRaw(expr string) (json.RawMessage, error) {
	resBytes, err := d.SendCmd("Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": true,
		"awaitPromise":  true,
	})
	if err != nil {
		return nil, err
	}

	var res struct {
		Result struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails json.RawMessage `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(resBytes, &res); err != nil {
		return nil, fmt.Errorf("decode Runtime.evaluate: %w", err)
	}
	if len(res.ExceptionDetails) > 0 && string(res.ExceptionDetails) != "null" {
		return nil, fmt.Errorf("JS eval exception: %s", string(res.ExceptionDetails))
	}
	if len(res.Result.Value) == 0 {
		return json.RawMessage("null"), nil
	}
	return res.Result.Value, nil
}

// Close shuts down the WebSocket connection, Chromium process, and temporary profile directory.
func (d *CDPDriver) Close() error {
	d.mu.Lock()
	ws := d.ws
	d.ws = nil
	d.mu.Unlock()

	if ws != nil {
		ws.close()
	}
	if d.cmd != nil && d.cmd.Process != nil {
		_ = d.cmd.Process.Kill()
		_, _ = d.cmd.Process.Wait()
		d.cmd = nil
	}
	if d.userDataDir != "" {
		_ = os.RemoveAll(d.userDataDir)
		d.userDataDir = ""
	}
	return nil
}
