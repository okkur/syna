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
	"path/filepath"
	"strconv"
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

// ResourceError describes a failed document or subresource load observed via CDP.
type ResourceError struct {
	RequestID    string
	LoaderID     string
	ResourceType string
	Method       string
	URL          string
	Status       int
	ErrorText    string
}

func (e ResourceError) String() string {
	typ := e.ResourceType
	if typ == "" {
		typ = "Resource"
	}
	method := e.Method
	if method == "" {
		method = "GET"
	}
	switch {
	case e.Status >= 400 && e.ErrorText != "":
		return fmt.Sprintf("%s %s %s: HTTP %d (%s)", typ, method, e.URL, e.Status, e.ErrorText)
	case e.Status >= 400:
		return fmt.Sprintf("%s %s %s: HTTP %d", typ, method, e.URL, e.Status)
	case e.ErrorText != "":
		return fmt.Sprintf("%s %s %s: %s", typ, method, e.URL, e.ErrorText)
	default:
		return fmt.Sprintf("%s %s %s: load failed", typ, method, e.URL)
	}
}

type trackedRequest struct {
	requestID      string
	loaderID       string
	frameID        string
	resourceType   string
	method         string
	url            string
	status         int
	inFlight       bool
	failedRecorded bool
}

// CDPDriver manages a headless Chromium process and talks Chrome DevTools Protocol 1.3 over WebSocket.
type CDPDriver struct {
	chromiumBin string
	userDataDir string
	cmd         *exec.Cmd

	mu             sync.Mutex
	ws             *cdpWebSocket
	cmdID          int
	mainFrameID    string
	activeSession  string
	activeLoaderID string
	docStatuses    map[string]int
	requests       map[string]*trackedRequest
	exceptions     []string
	consoleErrors  []string
	resourceErrors []ResourceError
}

// NewCDPDriver creates a new unstarted CDPDriver for chromiumBin.
func NewCDPDriver(chromiumBin string) *CDPDriver {
	return &CDPDriver{
		chromiumBin: chromiumBin,
		docStatuses: make(map[string]int),
		requests:    make(map[string]*trackedRequest),
	}
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.buf.Len() < 16*1024 {
		return b.buf.Write(p)
	}
	return len(p), nil
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(b.buf.String())
}

// Start launches headless Chromium and attaches to its primary page target via CDP.
func (d *CDPDriver) Start() error {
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
		"--remote-debugging-port=0",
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

	var stderrBuf lockedBuffer
	cmd := exec.Command(d.chromiumBin, args...)
	cmd.Env = env
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		return fmt.Errorf("start chromium: %w", err)
	}
	d.cmd = cmd

	httpClient := &http.Client{
		Transport: &http.Transport{Proxy: nil},
		Timeout:   time.Second,
	}

	deadline := time.Now().Add(15 * time.Second)
	portFile := filepath.Join(userDataDir, "DevToolsActivePort")
	var debugPort int
	for time.Now().Before(deadline) {
		if raw, err := os.ReadFile(portFile); err == nil {
			line, _, _ := strings.Cut(strings.TrimSpace(string(raw)), "\n")
			if p, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && p > 0 {
				debugPort = p
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if debugPort == 0 {
		_ = d.Close()
		if stderr := stderrBuf.String(); stderr != "" {
			return fmt.Errorf("timed out waiting for Chromium DevToolsActivePort (stderr: %s)", stderr)
		}
		return errors.New("timed out waiting for Chromium DevToolsActivePort")
	}

	var targetWS string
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
		if stderr := stderrBuf.String(); stderr != "" {
			return fmt.Errorf("timed out waiting for Chromium CDP debug endpoint (stderr: %s)", stderr)
		}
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
		{"Log.enable", nil},
		{"DOM.enable", nil},
		{"Network.enable", nil},
		{"Network.setCacheDisabled", map[string]any{"cacheDisabled": true}},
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
			},
		}},
	}
	for _, c := range initCmds {
		if _, err := d.SendCmd(c.method, c.params); err != nil {
			_ = d.Close()
			return fmt.Errorf("CDP init %s: %w", c.method, err)
		}
	}

	ftBytes, err := d.SendCmd("Page.getFrameTree", nil)
	if err != nil {
		_ = d.Close()
		return fmt.Errorf("CDP init Page.getFrameTree: %w", err)
	}
	var ft struct {
		FrameTree struct {
			Frame struct {
				ID string `json:"id"`
			} `json:"frame"`
		} `json:"frameTree"`
	}
	if err := json.Unmarshal(ftBytes, &ft); err == nil {
		d.mu.Lock()
		d.mainFrameID = ft.FrameTree.Frame.ID
		d.mu.Unlock()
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

func isMonitoredResourceType(typ string) bool {
	switch typ {
	case "Fetch", "XHR", "Ping", "Preflight":
		return false
	default:
		return true
	}
}

func isIgnorableURL(rawURL string) bool {
	return rawURL == "" ||
		strings.HasPrefix(rawURL, "data:") ||
		strings.HasPrefix(rawURL, "about:") ||
		strings.HasPrefix(rawURL, "blob:")
}

func (d *CDPDriver) ensureTrackingMapsLocked() {
	if d.docStatuses == nil {
		d.docStatuses = make(map[string]int)
	}
	if d.requests == nil {
		d.requests = make(map[string]*trackedRequest)
	}
}

func (d *CDPDriver) handleEventLocked(method string, rawParams json.RawMessage) {
	d.ensureTrackingMapsLocked()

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
	case "Log.entryAdded":
		var p struct {
			Entry struct {
				Level  string `json:"level"`
				Source string `json:"source"`
				Text   string `json:"text"`
				URL    string `json:"url"`
			} `json:"entry"`
		}
		if err := json.Unmarshal(rawParams, &p); err == nil && p.Entry.Level == "error" && p.Entry.Source != "network" {
			msg := p.Entry.Text
			if p.Entry.URL != "" {
				msg += " (" + p.Entry.URL + ")"
			}
			d.consoleErrors = append(d.consoleErrors, msg)
		}
	case "Page.frameNavigated":
		var p struct {
			Frame struct {
				ID       string `json:"id"`
				ParentID string `json:"parentId"`
				LoaderID string `json:"loaderId"`
				URL      string `json:"url"`
			} `json:"frame"`
		}
		if err := json.Unmarshal(rawParams, &p); err == nil {
			if p.Frame.ParentID == "" || (d.mainFrameID != "" && p.Frame.ID == d.mainFrameID) {
				if p.Frame.URL == "about:blank" {
					d.activeLoaderID = ""
				} else {
					d.activeLoaderID = p.Frame.LoaderID
				}
			}
		}
	case "Network.requestWillBeSent":
		var p struct {
			RequestID string `json:"requestId"`
			LoaderID  string `json:"loaderId"`
			FrameID   string `json:"frameId"`
			Type      string `json:"type"`
			Request   struct {
				URL    string `json:"url"`
				Method string `json:"method"`
			} `json:"request"`
			RedirectResponse *struct {
				URL    string `json:"url"`
				Status int    `json:"status"`
			} `json:"redirectResponse"`
		}
		if err := json.Unmarshal(rawParams, &p); err != nil {
			return
		}
		if p.RedirectResponse != nil && p.RedirectResponse.Status >= 400 {
			if !isIgnorableURL(p.RedirectResponse.URL) && isMonitoredResourceType(p.Type) {
				d.resourceErrors = append(d.resourceErrors, ResourceError{
					RequestID:    p.RequestID,
					LoaderID:     p.LoaderID,
					ResourceType: p.Type,
					Method:       p.Request.Method,
					URL:          p.RedirectResponse.URL,
					Status:       p.RedirectResponse.Status,
				})
			}
		}
		if isIgnorableURL(p.Request.URL) {
			return
		}
		req := d.requests[p.RequestID]
		if req == nil {
			req = &trackedRequest{requestID: p.RequestID}
			d.requests[p.RequestID] = req
		}
		req.url = p.Request.URL
		req.method = p.Request.Method
		req.loaderID = p.LoaderID
		req.frameID = p.FrameID
		req.resourceType = p.Type
		req.status = 0
		req.inFlight = true
	case "Network.responseReceivedExtraInfo":
		var p struct {
			RequestID  string `json:"requestId"`
			StatusCode int    `json:"statusCode"`
		}
		if err := json.Unmarshal(rawParams, &p); err == nil {
			if req := d.requests[p.RequestID]; req != nil && req.status == 0 && p.StatusCode > 0 {
				req.status = p.StatusCode
			}
		}
	case "Network.responseReceived":
		var p struct {
			RequestID string `json:"requestId"`
			LoaderID  string `json:"loaderId"`
			FrameID   string `json:"frameId"`
			Type      string `json:"type"`
			Response  struct {
				URL    string `json:"url"`
				Status int    `json:"status"`
			} `json:"response"`
		}
		if err := json.Unmarshal(rawParams, &p); err != nil {
			return
		}
		req := d.requests[p.RequestID]
		if req == nil {
			req = &trackedRequest{requestID: p.RequestID}
			d.requests[p.RequestID] = req
		}
		if p.Response.URL != "" {
			req.url = p.Response.URL
		}
		if p.Type != "" {
			req.resourceType = p.Type
		}
		if p.LoaderID != "" {
			req.loaderID = p.LoaderID
		}
		if p.FrameID != "" {
			req.frameID = p.FrameID
		}
		req.status = p.Response.Status

		if p.Type == "Document" && (p.FrameID == d.mainFrameID || d.mainFrameID == "") && p.LoaderID != "" {
			d.docStatuses[p.LoaderID] = p.Response.Status
		}
		if !isIgnorableURL(req.url) && isMonitoredResourceType(req.resourceType) && p.Response.Status >= 400 && !req.failedRecorded {
			req.failedRecorded = true
			d.resourceErrors = append(d.resourceErrors, ResourceError{
				RequestID:    p.RequestID,
				LoaderID:     req.loaderID,
				ResourceType: req.resourceType,
				Method:       req.method,
				URL:          req.url,
				Status:       p.Response.Status,
			})
		}
	case "Network.loadingFinished":
		var p struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(rawParams, &p); err == nil {
			if req := d.requests[p.RequestID]; req != nil {
				req.inFlight = false
			}
		}
	case "Network.loadingFailed":
		var p struct {
			RequestID     string `json:"requestId"`
			Type          string `json:"type"`
			ErrorText     string `json:"errorText"`
			Canceled      bool   `json:"canceled"`
			BlockedReason string `json:"blockedReason"`
		}
		if err := json.Unmarshal(rawParams, &p); err != nil {
			return
		}
		req := d.requests[p.RequestID]
		typ := p.Type
		var url, method, loaderID string
		var status int
		var alreadyRecorded bool
		if req != nil {
			req.inFlight = false
			if typ == "" {
				typ = req.resourceType
			}
			url = req.url
			method = req.method
			loaderID = req.loaderID
			status = req.status
			alreadyRecorded = req.failedRecorded
		}
		if alreadyRecorded || !isMonitoredResourceType(typ) || isIgnorableURL(url) {
			return
		}
		// Only ignore canceled loads when they belong to a superseded document and had no HTTP error.
		if p.Canceled && status < 400 && loaderID != "" && loaderID != d.activeLoaderID {
			return
		}
		errText := p.ErrorText
		if p.BlockedReason != "" {
			if errText != "" {
				errText += " (blocked:" + p.BlockedReason + ")"
			} else {
				errText = "blocked:" + p.BlockedReason
			}
		}
		if errText == "" {
			errText = "load failed"
		}
		if req != nil {
			req.failedRecorded = true
		}
		d.resourceErrors = append(d.resourceErrors, ResourceError{
			RequestID:    p.RequestID,
			LoaderID:     loaderID,
			ResourceType: typ,
			Method:       method,
			URL:          url,
			Status:       status,
			ErrorText:    errText,
		})
	}
}

// AcquireSession marks owner as the active BrowserSession on this driver.
// It returns (previousOwner, false) if another session is already active.
func (d *CDPDriver) AcquireSession(owner string) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.activeSession != "" {
		return d.activeSession, false
	}
	d.activeSession = owner
	return "", true
}

// ReleaseSession releases ownership of this driver if held by owner.
func (d *CDPDriver) ReleaseSession(owner string) {
	d.mu.Lock()
	if d.activeSession == owner {
		d.activeSession = ""
	}
	d.mu.Unlock()
}

// Flush sends a lightweight CDP command so any queued event frames are processed.
func (d *CDPDriver) Flush() error {
	_, err := d.SendCmd("Browser.getVersion", nil)
	return err
}

// ActiveLoaderID returns the loaderId of the current main-frame document.
func (d *CDPDriver) ActiveLoaderID() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.activeLoaderID
}

// DocStatus returns the HTTP status code recorded for a main-frame loaderId.
func (d *CDPDriver) DocStatus(loaderID string) (int, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	st, ok := d.docStatuses[loaderID]
	return st, ok
}

// InFlightMonitoredCount returns the number of monitored requests still in flight.
// If loaderID is non-empty, only requests matching that loaderId are counted.
func (d *CDPDriver) InFlightMonitoredCount(loaderID string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	count := 0
	for _, req := range d.requests {
		if !req.inFlight || !isMonitoredResourceType(req.resourceType) {
			continue
		}
		if loaderID != "" && req.loaderID != loaderID {
			continue
		}
		count++
	}
	return count
}

// RecordResourceError appends a ResourceError (used for DOM-level empty src/href checks).
func (d *CDPDriver) RecordResourceError(e ResourceError) {
	d.mu.Lock()
	d.resourceErrors = append(d.resourceErrors, e)
	d.mu.Unlock()
}

// ExemptDocumentLoader removes recorded Document ResourceErrors for loaderID
// (used when a test explicitly asserts a non-200 status via VisitStatus).
func (d *CDPDriver) ExemptDocumentLoader(loaderID string) {
	if loaderID == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	kept := d.resourceErrors[:0]
	for _, e := range d.resourceErrors {
		if e.ResourceType == "Document" && e.LoaderID == loaderID {
			continue
		}
		kept = append(kept, e)
	}
	d.resourceErrors = kept
}

// AllErrors returns copies of currently recorded exceptions, console errors, and resource errors.
func (d *CDPDriver) AllErrors() (exceptions []string, consoleErrors []string, resourceErrors []ResourceError) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.exceptions) > 0 {
		exceptions = append([]string(nil), d.exceptions...)
	}
	if len(d.consoleErrors) > 0 {
		consoleErrors = append([]string(nil), d.consoleErrors...)
	}
	if len(d.resourceErrors) > 0 {
		resourceErrors = append([]ResourceError(nil), d.resourceErrors...)
	}
	return exceptions, consoleErrors, resourceErrors
}

// DrainErrors atomically returns copies of all recorded errors and resets driver error/request tracking.
func (d *CDPDriver) DrainErrors() (exceptions []string, consoleErrors []string, resourceErrors []ResourceError) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.exceptions) > 0 {
		exceptions = append([]string(nil), d.exceptions...)
	}
	if len(d.consoleErrors) > 0 {
		consoleErrors = append([]string(nil), d.consoleErrors...)
	}
	if len(d.resourceErrors) > 0 {
		resourceErrors = append([]ResourceError(nil), d.resourceErrors...)
	}
	d.exceptions = d.exceptions[:0]
	d.consoleErrors = d.consoleErrors[:0]
	d.resourceErrors = d.resourceErrors[:0]
	d.requests = make(map[string]*trackedRequest)
	d.docStatuses = make(map[string]int)
	return exceptions, consoleErrors, resourceErrors
}

// ClearErrors clears recorded runtime exceptions, console.error messages, and resource errors.
func (d *CDPDriver) ClearErrors() {
	_, _, _ = d.DrainErrors()
}

// Errors returns copies of recorded runtime exceptions and console.error logs.
func (d *CDPDriver) Errors() (exceptions []string, consoleErrors []string) {
	excs, errs, _ := d.AllErrors()
	return excs, errs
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
