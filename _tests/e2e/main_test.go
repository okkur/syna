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
	if (!s || s === 'transparent') return [0, 0, 0, 0];
	const csrgb = s.match(/color\(srgb\s+([-0-9.eE+]+)\s+([-0-9.eE+]+)\s+([-0-9.eE+]+)(?:\s*\/\s*([-0-9.eE+]+))?\)/);
	if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
	const oklabToRGBA = (L, a, b, alpha) => {
		const l_ = L + 0.3963377774 * a + 0.2158037573 * b;
		const m_ = L - 0.1055613458 * a - 0.0638541728 * b;
		const s_ = L - 0.0894841775 * a - 1.2914855480 * b;
		const l = l_ * l_ * l_, m = m_ * m_ * m_, sv = s_ * s_ * s_;
		const toSrgb = (c) => {
			const cl = Math.max(0, Math.min(1, c));
			return (cl <= 0.0031308 ? 12.92 * cl : 1.055 * Math.pow(cl, 1 / 2.4) - 0.055) * 255;
		};
		return [
			toSrgb(+4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * sv),
			toSrgb(-1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * sv),
			toSrgb(-0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * sv),
			alpha,
		];
	};
	const parseNumOrPct = (v, scale) => (v.endsWith('%') ? (parseFloat(v) / 100) * scale : +v);
	const oklab = s.match(/oklab\(\s*([-0-9.eE+%]+)\s+([-0-9.eE+%]+)\s+([-0-9.eE+%]+)(?:\s*\/\s*([-0-9.eE+%]+))?\s*\)/);
	if (oklab) {
		return oklabToRGBA(
			parseNumOrPct(oklab[1], 1),
			parseNumOrPct(oklab[2], 0.4),
			parseNumOrPct(oklab[3], 0.4),
			oklab[4] === undefined ? 1 : parseNumOrPct(oklab[4], 1),
		);
	}
	const oklch = s.match(/oklch\(\s*([-0-9.eE+%]+)\s+([-0-9.eE+%]+)\s+([-0-9.eE+]+)(?:deg)?(?:\s*\/\s*([-0-9.eE+%]+))?\s*\)/);
	if (oklch) {
		const L = parseNumOrPct(oklch[1], 1);
		const C = parseNumOrPct(oklch[2], 0.4);
		const h = (+oklch[3] * Math.PI) / 180;
		const alpha = oklch[4] === undefined ? 1 : parseNumOrPct(oklch[4], 1);
		return oklabToRGBA(L, C * Math.cos(h), C * Math.sin(h), alpha);
	}
	const m = s.match(/rgba?\(\s*([-0-9.eE+]+)(?:,\s*|\s+)([-0-9.eE+]+)(?:,\s*|\s+)([-0-9.eE+]+)(?:(?:\s*,\s*|\s*\/\s*)([-0-9.eE+]+))?\s*\)/);
	if (!m) throw new Error('Unsupported CSS color format in parseRGBA: ' + s);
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
