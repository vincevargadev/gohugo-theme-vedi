// Command screenshots builds the vedi example site, captures desktop and
// mobile screenshots in light and dark mode with the sidebar open and closed,
// and updates the documentation and theme listing images.
//
// Requirements: Hugo, Google Chrome or Chromium, and ImageMagick (magick).
//
// Usage, from the repository root:
//
//	go run ./scripts/screenshots
package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type shot struct {
	Name     string
	Width    int
	Height   int
	DPR      int
	Mobile   bool
	Theme    string
	Sidebar  bool
	DocsSize string
}

var shots = []shot{
	{Name: "desktop-light-sidebar-open", Width: 1440, Height: 900, DPR: 2, Theme: "light", Sidebar: true, DocsSize: "1440x900"},
	{Name: "desktop-light-sidebar-closed", Width: 1440, Height: 900, DPR: 1, Theme: "light", Sidebar: false, DocsSize: "1440x900"},
	{Name: "desktop-dark-sidebar-open", Width: 1440, Height: 900, DPR: 1, Theme: "dark", Sidebar: true, DocsSize: "1440x900"},
	{Name: "desktop-dark-sidebar-closed", Width: 1440, Height: 900, DPR: 1, Theme: "dark", Sidebar: false, DocsSize: "1440x900"},
	{Name: "mobile-light-sidebar-open", Width: 390, Height: 844, DPR: 2, Mobile: true, Theme: "light", Sidebar: true, DocsSize: "390x844"},
	{Name: "mobile-light-sidebar-closed", Width: 390, Height: 844, DPR: 1, Mobile: true, Theme: "light", Sidebar: false, DocsSize: "390x844"},
	{Name: "mobile-dark-sidebar-open", Width: 390, Height: 844, DPR: 1, Mobile: true, Theme: "dark", Sidebar: true, DocsSize: "390x844"},
	{Name: "mobile-dark-sidebar-closed", Width: 390, Height: 844, DPR: 1, Mobile: true, Theme: "dark", Sidebar: false, DocsSize: "390x844"},
}

func main() {
	var (
		repoFlag   = flag.String("repo", "", "path to the vedi repository root (default: detect from current directory)")
		urlFlag    = flag.String("url", "", "capture an already-running site instead of building exampleSite")
		chromeFlag = flag.String("chrome", "", "path to Chrome or Chromium (default: CHROME_PATH or auto-detect)")
		outRoot    = flag.String("out-root", "", "write generated images under this directory (default: repository root)")
		hugoFlag   = flag.String("hugo", "hugo", "Hugo binary")
	)
	flag.Parse()

	repoRoot, err := resolveRepoRoot(*repoFlag)
	fatal(err)
	outRootDir := repoRoot
	if *outRoot != "" {
		outRootDir, err = filepath.Abs(*outRoot)
		fatal(err)
	}

	baseURL := *urlFlag
	var cleanups []func()
	defer func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}()
	if baseURL == "" {
		buildDir, resourceDir, err := buildExampleSite(repoRoot, *hugoFlag)
		fatal(err)
		cleanups = append(cleanups, func() { _ = os.RemoveAll(buildDir) }, func() { _ = os.RemoveAll(resourceDir) })
		server := httptest.NewServer(http.FileServer(http.Dir(buildDir)))
		cleanups = append(cleanups, server.Close)
		baseURL = server.URL
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}

	chrome, err := resolveChrome(*chromeFlag)
	fatal(err)
	magick, err := exec.LookPath("magick")
	if err != nil {
		fatal(errors.New("ImageMagick's magick binary was not found in PATH"))
	}

	rawDir, err := os.MkdirTemp("", "vedi-screenshots-*")
	fatal(err)
	cleanups = append(cleanups, func() { _ = os.RemoveAll(rawDir) })

	rawFiles, err := captureWithChrome(chrome, baseURL, rawDir)
	fatal(err)
	fatal(writeOutputs(magick, outRootDir, rawFiles))
	fmt.Println("Screenshots updated in", outRootDir)
}

func resolveRepoRoot(flagValue string) (string, error) {
	if flagValue != "" {
		return filepath.Abs(flagValue)
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if fileExists(filepath.Join(dir, "exampleSite", "hugo.toml")) &&
			fileExists(filepath.Join(dir, "layouts", "partials", "assets", "image.html")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("could not find the vedi repository root; run from the repository or pass -repo")
		}
		dir = parent
	}
}

func buildExampleSite(repoRoot, hugoBin string) (string, string, error) {
	buildDir, err := os.MkdirTemp("", "vedi-example-site-*")
	if err != nil {
		return "", "", err
	}
	resourceDir, err := os.MkdirTemp("", "vedi-hugo-resources-*")
	if err != nil {
		_ = os.RemoveAll(buildDir)
		return "", "", err
	}
	cmd := exec.Command(hugoBin,
		"--source", filepath.Join(repoRoot, "exampleSite"),
		"--destination", buildDir,
		"--buildDrafts", "--buildFuture",
	)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "HUGO_RESOURCEDIR="+resourceDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.RemoveAll(buildDir)
		_ = os.RemoveAll(resourceDir)
		return "", "", fmt.Errorf("hugo build failed: %w\n%s", err, out)
	}
	return buildDir, resourceDir, nil
}

func resolveChrome(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	if env := os.Getenv("CHROME_PATH"); env != "" {
		return env, nil
	}
	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	}
	for _, c := range candidates {
		if fileExists(c) {
			return c, nil
		}
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", errors.New("could not find Chrome or Chromium; pass -chrome or set CHROME_PATH")
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func captureWithChrome(chromePath, baseURL, rawDir string) (map[string]string, error) {
	profileDir, err := os.MkdirTemp("", "vedi-chrome-profile-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(profileDir)

	var chromeErr bytes.Buffer
	cmd := exec.Command(chromePath,
		"--headless=new",
		"--remote-debugging-port=0",
		"--user-data-dir="+profileDir,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-gpu",
		"--hide-scrollbars",
		"--disable-background-networking",
		"about:blank",
	)
	cmd.Stdout = io.Discard
	cmd.Stderr = &chromeErr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start Chrome: %w", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	port, err := waitForDevToolsPort(profileDir, 15*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%w (Chrome stderr: %s)", err, strings.TrimSpace(chromeErr.String()))
	}
	wsURL, err := waitForPageTarget(port, 10*time.Second)
	if err != nil {
		return nil, err
	}
	ws, err := dialWebSocket(wsURL)
	if err != nil {
		return nil, err
	}
	defer ws.Close()
	client := &cdpClient{ws: ws}

	if _, err := client.call("Page.enable", nil); err != nil {
		return nil, err
	}
	if _, err := client.call("Runtime.enable", nil); err != nil {
		return nil, err
	}

	files := make(map[string]string, len(shots))
	for _, s := range shots {
		if err := client.callNoResult("Emulation.setDeviceMetricsOverride", map[string]any{
			"width": s.Width, "height": s.Height, "deviceScaleFactor": s.DPR, "mobile": s.Mobile,
		}); err != nil {
			return nil, err
		}
		if err := client.callNoResult("Page.navigate", map[string]any{"url": baseURL}); err != nil {
			return nil, err
		}
		if err := waitForDocument(client, 10*time.Second); err != nil {
			return nil, err
		}
		checked := "false"
		if s.Sidebar {
			checked = "true"
		}
		script := fmt.Sprintf(`(() => {
			document.documentElement.setAttribute('data-theme', %q);
			const checkbox = document.getElementById('sidebar-toggle');
			if (checkbox) checkbox.checked = %s;
			window.scrollTo(0, 0);
			return true;
		})()`, s.Theme, checked)
		if _, err := client.eval(script); err != nil {
			return nil, err
		}
		time.Sleep(400 * time.Millisecond)
		data, err := client.capturePNG()
		if err != nil {
			return nil, err
		}
		path := filepath.Join(rawDir, s.Name+".png")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return nil, err
		}
		files[s.Name] = path
		fmt.Println("Captured", s.Name)
	}
	return files, nil
}

func waitForDevToolsPort(profileDir string, timeout time.Duration) (string, error) {
	portFile := filepath.Join(profileDir, "DevToolsActivePort")
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(portFile); err == nil {
			lines := strings.Split(strings.TrimSpace(string(data)), "\n")
			if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
				return strings.TrimSpace(lines[0]), nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "", errors.New("timed out waiting for Chrome DevTools port")
}

type devToolsTarget struct {
	Type                 string `json:"type"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func waitForPageTarget(port string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	endpoint := fmt.Sprintf("http://127.0.0.1:%s/json/list", port)
	for time.Now().Before(deadline) {
		resp, err := http.Get(endpoint)
		if err == nil {
			var targets []devToolsTarget
			err = json.NewDecoder(resp.Body).Decode(&targets)
			resp.Body.Close()
			if err == nil {
				for _, t := range targets {
					if t.Type == "page" && t.WebSocketDebuggerURL != "" {
						return t.WebSocketDebuggerURL, nil
					}
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "", errors.New("timed out waiting for Chrome page target")
}

func waitForDocument(client *cdpClient, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		value, err := client.eval("document.readyState")
		if err == nil && value == "complete" {
			time.Sleep(150 * time.Millisecond)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("timed out waiting for page to load")
}

func writeOutputs(magick, outRoot string, raw map[string]string) error {
	docsDir := filepath.Join(outRoot, "exampleSite", "content", "documentation")
	imagesDir := filepath.Join(outRoot, "images")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		return err
	}
	hero := raw["desktop-light-sidebar-open"]
	if err := runMagick(magick, hero, "-resize", "1440x900", "-strip", filepath.Join(docsDir, "screenshot-home.png")); err != nil {
		return err
	}
	if err := runMagick(magick, hero, "-resize", "2880x1800", "-strip", "-quality", "90", filepath.Join(imagesDir, "screenshot.png")); err != nil {
		return err
	}
	if err := runMagick(magick, hero, "-resize", "992x620^", "-gravity", "center", "-extent", "992x620", "-strip", filepath.Join(imagesDir, "tn.png")); err != nil {
		return err
	}
	for _, s := range shots {
		src, ok := raw[s.Name]
		if !ok {
			return fmt.Errorf("missing captured screenshot %q", s.Name)
		}
		out := filepath.Join(docsDir, s.Name+".webp")
		if err := runMagick(magick, src, "-resize", s.DocsSize, "-strip", "-quality", "82", out); err != nil {
			return err
		}
	}
	return nil
}

func runMagick(magick, src string, args ...string) error {
	cmdArgs := append([]string{src}, args...)
	cmd := exec.Command(magick, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("magick %s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}

func fatal(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// Minimal WebSocket client for Chrome DevTools Protocol.

type wsClient struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex
}

func dialWebSocket(rawURL string) (*wsClient, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "ws" {
		return nil, fmt.Errorf("unsupported websocket scheme %q", u.Scheme)
	}
	conn, err := net.DialTimeout("tcp", u.Host, 5*time.Second)
	if err != nil {
		return nil, err
	}
	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes[:])
	path := u.RequestURI()
	if path == "" {
		path = "/"
	}
	request := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", path, u.Host, key)
	if _, err := io.WriteString(conn, request); err != nil {
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		conn.Close()
		return nil, err
	}
	if !strings.Contains(status, " 101 ") {
		conn.Close()
		return nil, fmt.Errorf("websocket handshake failed: %s", strings.TrimSpace(status))
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			conn.Close()
			return nil, err
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	return &wsClient{conn: conn, br: br}, nil
}

func (c *wsClient) Close() error {
	return c.conn.Close()
}

func (c *wsClient) writeFrame(opcode byte, payload []byte) error {
	header := []byte{0x80 | opcode}
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, 0x80|byte(n))
	case n <= 65535:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		header = append(header, 0x80|127)
		header = append(header, b[:]...)
	}
	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	header = append(header, mask[:]...)
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	_, err := c.conn.Write(masked)
	return err
}

func (c *wsClient) readFrame() (bool, byte, []byte, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(c.br, head); err != nil {
		return false, 0, nil, err
	}
	fin := head[0]&0x80 != 0
	opcode := head[0] & 0x0f
	masked := head[1]&0x80 != 0
	length := uint64(head[1] & 0x7f)
	switch length {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(c.br, b[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(c.br, b[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(b[:])
	}
	if length > 256*1024*1024 {
		return false, 0, nil, errors.New("websocket frame too large")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c.br, mask[:]); err != nil {
			return false, 0, nil, err
		}
	}
	payload := make([]byte, int(length))
	if _, err := io.ReadFull(c.br, payload); err != nil {
		return false, 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return fin, opcode, payload, nil
}

func (c *wsClient) readMessage() ([]byte, error) {
	var message []byte
	for {
		fin, opcode, payload, err := c.readFrame()
		if err != nil {
			return nil, err
		}
		switch opcode {
		case 0x8:
			return nil, io.EOF
		case 0x9:
			if err := c.writeFrame(0xA, payload); err != nil {
				return nil, err
			}
			continue
		case 0xA:
			continue
		case 0x0, 0x1, 0x2:
			message = append(message, payload...)
			if fin {
				return message, nil
			}
		}
	}
}

type cdpClient struct {
	ws     *wsClient
	nextID int
}

type cdpResponse struct {
	ID     *int            `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *cdpClient) call(method string, params any) (json.RawMessage, error) {
	c.nextID++
	id := c.nextID
	request := map[string]any{"id": id, "method": method}
	if params != nil {
		request["params"] = params
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	if err := c.ws.writeFrame(0x1, payload); err != nil {
		return nil, err
	}
	for {
		message, err := c.ws.readMessage()
		if err != nil {
			return nil, err
		}
		var resp cdpResponse
		if err := json.Unmarshal(message, &resp); err != nil {
			continue
		}
		if resp.ID == nil || *resp.ID != id {
			continue
		}
		if resp.Error != nil {
			return nil, fmt.Errorf("%s: %s", method, resp.Error.Message)
		}
		return resp.Result, nil
	}
}

func (c *cdpClient) callNoResult(method string, params any) error {
	_, err := c.call(method, params)
	return err
}

func (c *cdpClient) eval(expression string) (string, error) {
	result, err := c.call("Runtime.evaluate", map[string]any{
		"expression":    expression,
		"returnByValue": true,
		"awaitPromise":  true,
	})
	if err != nil {
		return "", err
	}
	var evaluated struct {
		Result struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *json.RawMessage `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(result, &evaluated); err != nil {
		return "", err
	}
	if evaluated.ExceptionDetails != nil {
		return "", fmt.Errorf("evaluation failed: %s", string(result))
	}
	var value any
	if len(evaluated.Result.Value) > 0 {
		_ = json.Unmarshal(evaluated.Result.Value, &value)
	}
	if s, ok := value.(string); ok {
		return s, nil
	}
	if value == nil {
		return "", nil
	}
	return fmt.Sprint(value), nil
}

func (c *cdpClient) capturePNG() ([]byte, error) {
	result, err := c.call("Page.captureScreenshot", map[string]any{
		"format":      "png",
		"fromSurface": true,
	})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(result, &payload); err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(payload.Data)
	if err != nil {
		return nil, err
	}
	return data, nil
}
