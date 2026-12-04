package e2e

import (
	"fmt"
	"os"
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
