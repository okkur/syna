package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var (
	sharedPubDir string
	sharedServer *testkit.LocalServer
	sharedDriver *testkit.CDPDriver
)

const contrastHelpersJS = `
function parseRGBA(s) {
	const csrgb = s.match(/color\(srgb\s+([-0-9.eE+]+)\s+([-0-9.eE+]+)\s+([-0-9.eE+]+)(?:\s*\/\s*([-0-9.eE+]+))?\)/);
	if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
	const m = s.match(/rgba?\(\s*([-0-9.eE+]+),\s*([-0-9.eE+]+),\s*([-0-9.eE+]+)(?:,\s*([-0-9.eE+]+))?\s*\)/);
	if (!m) return [0, 0, 0, 0];
	return [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]];
}
function blend(fg, bg) {
	const a = fg[3] + bg[3] * (1 - fg[3]);
	if (a === 0) return [255, 255, 255, 1];
	return [
		(fg[0] * fg[3] + bg[0] * bg[3] * (1 - fg[3])) / a,
		(fg[1] * fg[3] + bg[1] * bg[3] * (1 - fg[3])) / a,
		(fg[2] * fg[3] + bg[2] * bg[3] * (1 - fg[3])) / a,
		a,
	];
}
function effectiveBg(el) {
	const layers = [];
	for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
		const c = parseRGBA(getComputedStyle(cur).backgroundColor);
		if (c[3] > 0) layers.push(c);
		if (c[3] >= 1) break;
	}
	let res = [255, 255, 255, 1];
	for (let i = layers.length - 1; i >= 0; i--) res = blend(layers[i], res);
	return res;
}
function lum(rgb) {
	const f = c => { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
	return 0.2126 * f(rgb[0]) + 0.7152 * f(rgb[1]) + 0.0722 * f(rgb[2]);
}
function ratio(c1, c2) {
	const l1 = lum(c1), l2 = lum(c2);
	return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
}
`

func TestMain(m *testing.M) {
	chromiumBin, err := testkit.FindChromiumBin()
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: %v\n", err)
		os.Exit(1)
	}

	workDir, err := os.MkdirTemp("", "syna-e2e-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: create temp dir: %v\n", err)
		os.Exit(1)
	}

	pubDir, srv, err := testkit.BuildOfflineExampleSite(workDir, testkit.RepoRoot())
	if err != nil {
		_ = os.RemoveAll(workDir)
		fmt.Fprintf(os.Stderr, "e2e: build offline exampleSite: %v\n", err)
		os.Exit(1)
	}
	sharedPubDir = pubDir
	sharedServer = srv

	drv := testkit.NewCDPDriver(chromiumBin)
	if err := drv.Start(); err != nil {
		_ = srv.Stop()
		_ = os.RemoveAll(workDir)
		fmt.Fprintf(os.Stderr, "e2e: start headless chromium: %v\n", err)
		os.Exit(1)
	}
	sharedDriver = drv

	code := m.Run()

	_ = drv.Close()
	_ = srv.Stop()
	_ = os.RemoveAll(workDir)
	os.Exit(code)
}

func newBrowser(t *testing.T) *testkit.BrowserSession {
	t.Helper()
	return testkit.NewSession(t, sharedDriver, sharedServer)
}

func buildAndServeE2ESite(t *testing.T, subpath string, files map[string]string, extraCfg string) *testkit.LocalServer {
	t.Helper()
	tmpDir := t.TempDir()
	pubDir := filepath.Join(tmpDir, "public")
	destDir := pubDir
	cleanSub := strings.Trim(subpath, "/")
	if cleanSub != "" {
		destDir = filepath.Join(pubDir, filepath.FromSlash(cleanSub))
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatalf("mkdir destination %s: %v", destDir, err)
	}

	srv := testkit.NewLocalServer(pubDir)
	port, err := srv.Start()
	if err != nil {
		t.Fatalf("start local server: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	baseURL := fmt.Sprintf("http://127.0.0.1:%d/", port)
	if cleanSub != "" {
		baseURL += cleanSub + "/"
	}

	siteDir := filepath.Join(tmpDir, "site")
	payload := make(map[string]string, len(files)+1)
	for k, v := range files {
		payload[k] = v
	}
	if _, hasHugo := payload["hugo.toml"]; !hasHugo {
		payload["hugo.toml"] = testkit.BaseConfig(extraCfg, baseURL)
	}
	var binFiles map[string][]byte
	if _, hasFav := payload["static/favicon.ico"]; !hasFav {
		binFiles = map[string][]byte{"static/favicon.ico": testkit.ICO1x1}
	}
	testkit.WriteSiteFiles(t, siteDir, payload, binFiles)

	if _, err := testkit.RunHugo(siteDir, []string{"--destination", destDir}, nil); err != nil {
		t.Fatalf("build E2E site: %v", err)
	}
	return srv
}
