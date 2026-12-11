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
	testkit.WriteSiteFiles(t, siteDir, payload, nil)

	if _, err := testkit.RunHugo(siteDir, []string{"--destination", destDir}, nil); err != nil {
		t.Fatalf("build E2E site: %v", err)
	}
	return srv
}
