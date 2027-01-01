package testkit

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

// PNG1x1 is a valid 1x1 RGBA PNG image for page resource and Hugo .Fill resize tests.
var PNG1x1 []byte

// ICO1x1 is a minimal valid 1x1 32-bit ICO image for E2E favicon fixtures.
var ICO1x1 = []byte{
	// ICONDIR (6 bytes): reserved=0, type=1 (ICO), count=1
	0x00, 0x00, 0x01, 0x00, 0x01, 0x00,
	// ICONDIRENTRY (16 bytes): 1x1, 0 colors, 1 plane, 32bpp, 48 bytes, offset 22
	0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x20, 0x00,
	0x30, 0x00, 0x00, 0x00, 0x16, 0x00, 0x00, 0x00,
	// BITMAPINFOHEADER (40 bytes): size=40, 1x2 (XOR+AND), 1 plane, 32bpp, BI_RGB
	0x28, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00,
	0x02, 0x00, 0x00, 0x00, 0x01, 0x00, 0x20, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x08, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	// XOR pixel (BGRA opaque black) + AND mask (4-byte padded)
	0x00, 0x00, 0x00, 0xff, 0x00, 0x00, 0x00, 0x00,
}

// SVGSample is a minimal valid SVG image for static and page resource tests.
const SVGSample = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16"><circle cx="8" cy="8" r="6" fill="currentColor"/></svg>` + "\n"

func init() {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(fmt.Sprintf("encode PNG1x1: %v", err))
	}
	PNG1x1 = buf.Bytes()
}

var artifactCounter atomic.Int64

// BaseConfig returns the default Syna test Hugo configuration with optional extra TOML and baseURL.
// Unless extra configures [security.http], outbound build-time HTTP fetches are restricted to localhost mocks.
func BaseConfig(extra, baseURL string) string {
	if baseURL == "" {
		baseURL = "https://example.test/"
	}
	themeName := filepath.Base(RepoRoot())
	secHTTP := ""
	if !strings.Contains(extra, "security.http") {
		secHTTP = "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	}
	return fmt.Sprintf(
		"baseURL = %q\n"+
			"title = \"Syna Test\"\n"+
			"theme = %q\n"+
			"locale = \"en-us\"\n"+
			"defaultContentLanguage = \"en\"\n"+
			"disableKinds = [\"rss\", \"taxonomy\"]\n"+
			"[params.custom]\n"+
			"  favicon = \"favicon.ico\"\n"+
			"%s%s",
		baseURL,
		themeName,
		extra,
		secHTTP,
	)
}

type siteConfig struct {
	extraConfig      string
	baseURL          string
	args             []string
	extraEnv         map[string]string
	allowWarnings    bool
	expectedWarnings []*regexp.Regexp
	skipTheme        bool
	binaryFiles      map[string][]byte
}

// SiteOption configures BuildSite and BuildSiteExpectError.
type SiteOption func(*siteConfig)

// WithExtraConfig appends extra TOML to the generated hugo.toml.
func WithExtraConfig(extra string) SiteOption {
	return func(c *siteConfig) { c.extraConfig = extra }
}

// WithBaseURL sets baseURL in the generated hugo.toml.
func WithBaseURL(baseURL string) SiteOption {
	return func(c *siteConfig) { c.baseURL = baseURL }
}

// WithArgs passes extra CLI arguments to Hugo.
func WithArgs(args ...string) SiteOption {
	return func(c *siteConfig) { c.args = append(c.args, args...) }
}

// WithEnv sets extra environment variables for the Hugo subprocess.
func WithEnv(env map[string]string) SiteOption {
	return func(c *siteConfig) {
		if c.extraEnv == nil {
			c.extraEnv = make(map[string]string, len(env))
		}
		for k, v := range env {
			c.extraEnv[k] = v
		}
	}
}

// WithAllowWarnings disables the zero-warnings assertion on a successful Hugo build.
func WithAllowWarnings() SiteOption {
	return func(c *siteConfig) { c.allowWarnings = true }
}

// WithExpectedWarnings asserts every Hugo warning matches at least one pattern and every pattern matches.
func WithExpectedWarnings(patterns ...*regexp.Regexp) SiteOption {
	return func(c *siteConfig) { c.expectedWarnings = append(c.expectedWarnings, patterns...) }
}

// WithoutTheme omits --themesDir when running Hugo (for isolated partial fixtures).
func WithoutTheme() SiteOption {
	return func(c *siteConfig) { c.skipTheme = true }
}

// WithBinaryFiles writes additional binary files (such as PNG1x1) into the synthetic site.
func WithBinaryFiles(files map[string][]byte) SiteOption {
	return func(c *siteConfig) {
		if c.binaryFiles == nil {
			c.binaryFiles = make(map[string][]byte, len(files))
		}
		for k, v := range files {
			c.binaryFiles[k] = v
		}
	}
}

// NewSiteDir allocates a temporary site directory, or a numbered subdirectory under
// SYNA_TEST_ARTIFACTS_DIR when artifact preservation is enabled.
func NewSiteDir(t testing.TB) string {
	t.Helper()
	if artDir := os.Getenv("SYNA_TEST_ARTIFACTS_DIR"); artDir != "" {
		abs, err := filepath.Abs(artDir)
		if err != nil {
			t.Fatalf("resolve SYNA_TEST_ARTIFACTS_DIR: %v", err)
		}
		if err := os.MkdirAll(abs, 0o755); err != nil {
			t.Fatalf("mkdir artifacts dir: %v", err)
		}
		n := artifactCounter.Add(1)
		dir := filepath.Join(abs, fmt.Sprintf("site-%03d", n))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir artifact site dir: %v", err)
		}
		return dir
	}
	return t.TempDir()
}

// WriteSiteFiles writes text and binary files relative to siteDir, creating parent directories.
func WriteSiteFiles(t testing.TB, siteDir string, files map[string]string, binFiles map[string][]byte) {
	t.Helper()
	for rel, content := range files {
		target := filepath.Join(siteDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", target, err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", target, err)
		}
	}
	for rel, content := range binFiles {
		target := filepath.Join(siteDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", target, err)
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			t.Fatalf("write %s: %v", target, err)
		}
	}
}

// CopyThemePartial copies layouts/partials/<relPath> from the Syna theme into siteDir.
func CopyThemePartial(t testing.TB, siteDir, relPath string) {
	t.Helper()
	src := filepath.Join(RepoRoot(), "layouts", "partials", filepath.FromSlash(relPath))
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read theme partial %s: %v", relPath, err)
	}
	dst := filepath.Join(siteDir, "layouts", "partials", filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatalf("mkdir partial dir %s: %v", dst, err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatalf("write partial %s: %v", dst, err)
	}
}

// BuildSite creates a synthetic Hugo site, builds it, enforces zero warnings/errors,
// and returns the generated public directory path.
func BuildSite(t testing.TB, files map[string]string, opts ...SiteOption) string {
	t.Helper()
	var cfg siteConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	siteDir := NewSiteDir(t)
	payload := make(map[string]string, len(files)+1)
	for k, v := range files {
		payload[k] = v
	}
	if _, hasHugo := payload["hugo.toml"]; !hasHugo {
		if _, hasCfg := payload["config.toml"]; !hasCfg {
			payload["hugo.toml"] = BaseConfig(cfg.extraConfig, cfg.baseURL)
		}
	}
	WriteSiteFiles(t, siteDir, payload, cfg.binaryFiles)

	_, _, err := RunHugoOpts(siteDir, RunOptions{
		Args:             cfg.args,
		ExtraEnv:         cfg.extraEnv,
		AllowWarnings:    cfg.allowWarnings,
		ExpectedWarnings: cfg.expectedWarnings,
		SkipTheme:        cfg.skipTheme,
	})
	if err != nil {
		t.Fatalf("BuildSite failed: %v", err)
	}
	return filepath.Join(siteDir, "public")
}

// BuildSiteExpectError creates a synthetic Hugo site, runs Hugo expecting a non-zero exit code,
// and returns the combined stdout+stderr output.
func BuildSiteExpectError(t testing.TB, files map[string]string, opts ...SiteOption) string {
	t.Helper()
	var cfg siteConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	siteDir := NewSiteDir(t)
	payload := make(map[string]string, len(files)+1)
	for k, v := range files {
		payload[k] = v
	}
	if _, hasHugo := payload["hugo.toml"]; !hasHugo {
		if _, hasCfg := payload["config.toml"]; !hasCfg {
			payload["hugo.toml"] = BaseConfig(cfg.extraConfig, cfg.baseURL)
		}
	}
	WriteSiteFiles(t, siteDir, payload, cfg.binaryFiles)

	out, code, err := RunHugoOpts(siteDir, RunOptions{
		Args:        cfg.args,
		ExtraEnv:    cfg.extraEnv,
		SkipTheme:   cfg.skipTheme,
		ExpectError: true,
	})
	if err != nil {
		t.Fatalf("expected Hugo build to fail with exit code > 0, got runner error (exit %d): %v\n%s", code, err, out)
	}
	if code == 0 {
		t.Fatalf("expected Hugo build to fail, but it succeeded:\n%s", out)
	}
	if code < 0 {
		t.Fatalf("expected Hugo build to fail with exit code > 0, got %d (hugo did not exit normally):\n%s", code, out)
	}
	return out
}

// ReadPublicFile reads relPath inside pubDir as a UTF-8 string.
func ReadPublicFile(t testing.TB, pubDir, relPath string) string {
	t.Helper()
	p := filepath.Join(pubDir, filepath.FromSlash(relPath))
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(data)
}
