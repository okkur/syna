package testkit

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRunHugoOptsStripsHostDemoMode(t *testing.T) {
	t.Setenv("DEMO_MODE", "true")

	siteDir := NewSiteDir(t)
	CopyThemePartial(t, siteDir, "helpers/warning.html")
	WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml": "baseURL = \"https://example.test/\"\n" +
			"disableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n" +
			"[security.funcs]\n" +
			"  getenv = [\"^HUGO_\", \"^CI$\", \"^DEMO_MODE$\"]\n",
		"layouts/index.html": `{{ partial "helpers/warning.html" (dict "Site" .Site "message" "host demo leak check") }}`,
		"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
	}, nil)

	if out, _, err := RunHugoOpts(siteDir, RunOptions{SkipTheme: true}); err == nil {
		t.Fatal("expected Hugo build to fail when DEMO_MODE=true is only set on host environment")
	} else if !strings.Contains(out, "host demo leak check") {
		t.Fatalf("expected Hugo failure output to include warning message, got:\n%s", out)
	}

	if _, _, err := RunHugoOpts(siteDir, RunOptions{
		SkipTheme: true,
		ExtraEnv:  map[string]string{"DEMO_MODE": "true"},
	}); err != nil {
		t.Fatalf("expected explicit ExtraEnv DEMO_MODE=true to succeed, got: %v", err)
	}
}

func TestRunHugoOptsTimeout(t *testing.T) {
	binDir := t.TempDir()
	fakeHugo := filepath.Join(binDir, "fake-hugo.sh")
	if err := os.WriteFile(fakeHugo, []byte("#!/bin/sh\nsleep 5\n"), 0o755); err != nil {
		t.Fatalf("write fake hugo: %v", err)
	}
	t.Setenv("SYNA_TEST_HUGO_BIN", fakeHugo)

	start := time.Now()
	_, _, err := RunHugoOpts(t.TempDir(), RunOptions{
		SkipTheme: true,
		Timeout:   150 * time.Millisecond,
	})
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got: %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("RunHugoOpts took too long to time out: %s", elapsed)
	}
}

type captureFatalTB struct {
	testing.TB
	fatalMsg string
}

func (c *captureFatalTB) Fatalf(format string, args ...any) {
	c.fatalMsg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func TestBuildSiteExpectErrorRejectsMissingBinary(t *testing.T) {
	t.Setenv("SYNA_TEST_HUGO_BIN", filepath.Join(t.TempDir(), "nonexistent-hugo-binary"))

	ft := &captureFatalTB{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		BuildSiteExpectError(ft, map[string]string{
			"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		}, WithoutTheme())
	}()
	<-done

	if !strings.Contains(ft.fatalMsg, "exit code > 0") || !strings.Contains(ft.fatalMsg, "-1") {
		t.Fatalf("expected BuildSiteExpectError to fail on exit code -1, got fatalMsg=%q", ft.fatalMsg)
	}
}
