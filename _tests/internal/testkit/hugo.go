package testkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const defaultHugoTimeout = 2 * time.Minute

var hugoWarnPattern = regexp.MustCompile(`(?i)^(WARN|ERROR)\b|\bdeprecated\b`)

func isThemeRoot(dir string) bool {
	if dir == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(dir, "theme.toml")); err != nil {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, "layouts"))
	return err == nil && info.IsDir()
}

func walkUpToThemeRoot(start string) (string, bool) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", false
	}
	for {
		if isThemeRoot(dir) {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// RepoRoot returns the absolute path to the Syna theme root directory.
func RepoRoot() string {
	if env := os.Getenv("SYNA_TEST_THEME_ROOT"); env != "" {
		abs, err := filepath.Abs(env)
		if err == nil {
			return abs
		}
		return env
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		if root, found := walkUpToThemeRoot(filepath.Dir(file)); found {
			return root
		}
	}
	if wd, err := os.Getwd(); err == nil {
		if root, found := walkUpToThemeRoot(wd); found {
			return root
		}
	}
	wd, _ := os.Getwd()
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// HugoBin resolves the Hugo executable path.
func HugoBin() string {
	if env := os.Getenv("SYNA_TEST_HUGO_BIN"); env != "" {
		if abs, err := filepath.Abs(env); err == nil {
			if _, statErr := os.Stat(abs); statErr == nil {
				return abs
			}
		}
		return env
	}
	if p, err := exec.LookPath("hugo"); err == nil {
		return p
	}
	return "hugo"
}

// RunOptions controls how Hugo is invoked by RunHugoOpts.
type RunOptions struct {
	Args             []string
	ExtraEnv         map[string]string
	AllowWarnings    bool
	ExpectedWarnings []*regexp.Regexp
	SkipTheme        bool
	Destination      string
	ExpectError      bool
	Timeout          time.Duration
}

// RunHugo executes Hugo hermetically against siteDir and enforces zero WARN/ERROR/deprecated lines.
func RunHugo(siteDir string, args []string, extraEnv map[string]string) (string, error) {
	out, _, err := RunHugoOpts(siteDir, RunOptions{
		Args:     args,
		ExtraEnv: extraEnv,
	})
	return out, err
}

// RunHugoOpts executes Hugo hermetically against siteDir with fine-grained options.
func RunHugoOpts(siteDir string, opts RunOptions) (string, int, error) {
	themeRoot := RepoRoot()
	envMap := make(map[string]string)
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if k == "DEMO_MODE" || strings.HasPrefix(k, "HUGO_") || strings.Contains(strings.ToUpper(k), "PROXY") {
			continue
		}
		envMap[k] = v
	}
	envMap["GOMAXPROCS"] = "2"
	envMap["HUGO_RESOURCEDIR"] = filepath.Join(siteDir, "resources")
	for k, v := range opts.ExtraEnv {
		envMap[k] = v
	}

	envList := make([]string, 0, len(envMap))
	for k, v := range envMap {
		envList = append(envList, k+"="+v)
	}

	hasFlag := func(flag string) bool {
		for _, a := range opts.Args {
			if a == flag || strings.HasPrefix(a, flag+"=") {
				return true
			}
		}
		return false
	}

	cmdArgs := []string{"--source", siteDir}
	if opts.Destination != "" && !hasFlag("--destination") {
		cmdArgs = append(cmdArgs, "--destination", opts.Destination)
	}
	if !opts.SkipTheme && !hasFlag("--themesDir") {
		cmdArgs = append(cmdArgs, "--themesDir", filepath.Dir(themeRoot))
	}
	cmdArgs = append(cmdArgs, "--logLevel", "info")
	if !hasFlag("--cacheDir") {
		cmdArgs = append(cmdArgs, "--cacheDir", filepath.Join(siteDir, "cache"), "--ignoreCache")
	}
	cmdArgs = append(cmdArgs, opts.Args...)

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultHugoTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	hugoBin := HugoBin()
	cmd := exec.CommandContext(ctx, hugoBin, cmdArgs...)
	cmd.Env = envList
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 500 * time.Millisecond
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	combined := out.String()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	if os.Getenv("SYNA_TEST_ARTIFACTS_DIR") != "" {
		fullCmd := append([]string{hugoBin}, cmdArgs...)
		if b, mErr := json.MarshalIndent(fullCmd, "", "  "); mErr == nil {
			_ = os.WriteFile(filepath.Join(siteDir, "command.json"), b, 0o644)
		}
		_ = os.WriteFile(filepath.Join(siteDir, "build.log"), []byte(combined), 0o644)
		resMeta := map[string]any{
			"exit_code":        exitCode,
			"expected_success": !opts.ExpectError,
			"environment": map[string]string{
				"GOMAXPROCS":       envMap["GOMAXPROCS"],
				"HUGO_RESOURCEDIR": envMap["HUGO_RESOURCEDIR"],
			},
		}
		if b, mErr := json.MarshalIndent(resMeta, "", "  "); mErr == nil {
			_ = os.WriteFile(filepath.Join(siteDir, "build-result.json"), b, 0o644)
		}
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return combined, exitCode, fmt.Errorf("hugo build timed out after %s\n%s", timeout, combined)
	}
	if !opts.ExpectError {
		if err != nil {
			return combined, exitCode, fmt.Errorf("hugo build failed (exit %d): %w\n%s", exitCode, err, combined)
		}
		if !opts.AllowWarnings {
			matched := make([]bool, len(opts.ExpectedWarnings))
			for _, line := range strings.Split(combined, "\n") {
				trimmed := strings.TrimSpace(line)
				if !hugoWarnPattern.MatchString(trimmed) {
					continue
				}
				expected := false
				for i, re := range opts.ExpectedWarnings {
					if re.MatchString(trimmed) {
						expected = true
						matched[i] = true
					}
				}
				if !expected {
					return combined, exitCode, fmt.Errorf("unexpected hugo warning/deprecation: %s\nfull output:\n%s", line, combined)
				}
			}
			for i, re := range opts.ExpectedWarnings {
				if !matched[i] {
					return combined, exitCode, fmt.Errorf("expected hugo warning matching %q, but none occurred\nfull output:\n%s", re.String(), combined)
				}
			}
		}
	}
	return combined, exitCode, nil
}

// PatchOfflineThemePartials returns theme partial overrides (keyed by site-relative path)
// with external codehosting, Stripe, and video thumbnail endpoints rewritten to LocalServer mocks on port.
func PatchOfflineThemePartials(themeRoot string, port int) (map[string]string, error) {
	if themeRoot == "" {
		themeRoot = RepoRoot()
	}
	chBackendSrc := filepath.Join(themeRoot, "layouts", "partials", "helpers", "codehosting", "backend.html")
	chBackendBytes, err := os.ReadFile(chBackendSrc)
	if err != nil {
		return nil, fmt.Errorf("read codehosting/backend.html: %w", err)
	}
	chBackendPatched := strings.ReplaceAll(
		string(chBackendBytes),
		"https://api.github.com",
		fmt.Sprintf("http://127.0.0.1:%d/__mock__/github", port),
	)
	chBackendPatched = strings.ReplaceAll(
		chBackendPatched,
		"https://gitlab.com/api/v4",
		fmt.Sprintf("http://127.0.0.1:%d/__mock__/gitlab", port),
	)
	chBackendPatched = strings.ReplaceAll(
		chBackendPatched,
		"https://codeberg.org/api/v1",
		fmt.Sprintf("http://127.0.0.1:%d/__mock__/forgejo", port),
	)
	if chBackendPatched == string(chBackendBytes) {
		return nil, fmt.Errorf("codehosting/backend.html: codehosting API URL replacement was a no-op")
	}

	stripeSrc := filepath.Join(themeRoot, "layouts", "partials", "fragments", "stripe.html")
	stripeBytes, err := os.ReadFile(stripeSrc)
	if err != nil {
		return nil, fmt.Errorf("read stripe.html: %w", err)
	}
	stripePatched := strings.ReplaceAll(string(stripeBytes), "https://js.stripe.com/v3/buy-button.js", "/__mock__/stripe-buy-button.js")
	stripePatched = strings.ReplaceAll(stripePatched, "https://js.stripe.com/v3/pricing-table.js", "/__mock__/stripe-pricing-table.js")
	stripePatched = strings.ReplaceAll(stripePatched, "https://js.stripe.com/v3/", "/__mock__/stripe.js")
	stripePatched = strings.ReplaceAll(stripePatched, "https://js.stripe.com/v3", "/__mock__/stripe.js")
	if stripePatched == string(stripeBytes) {
		return nil, fmt.Errorf("stripe.html: Stripe JS URL replacement was a no-op")
	}

	previewSrc := filepath.Join(themeRoot, "layouts", "partials", "helpers", "consent-preview.html")
	previewBytes, err := os.ReadFile(previewSrc)
	if err != nil {
		return nil, fmt.Errorf("read consent-preview.html: %w", err)
	}
	previewPatched := strings.ReplaceAll(
		string(previewBytes),
		"https://i.ytimg.com",
		fmt.Sprintf("http://127.0.0.1:%d/__mock__/ytimg", port),
	)
	previewPatched = strings.ReplaceAll(
		previewPatched,
		"https://vimeo.com/api/oembed.json",
		fmt.Sprintf("http://127.0.0.1:%d/__mock__/vimeo/oembed.json", port),
	)
	if previewPatched == string(previewBytes) {
		return nil, fmt.Errorf("consent-preview.html: thumbnail URL replacement was a no-op")
	}

	return map[string]string{
		"layouts/partials/helpers/codehosting/backend.html": chBackendPatched,
		"layouts/partials/fragments/stripe.html":            stripePatched,
		"layouts/partials/helpers/consent-preview.html":     previewPatched,
	}, nil
}

// ExampleSiteOptions configures BuildOfflineExampleSiteOpts.
type ExampleSiteOptions struct {
	ConfigFile  string
	KeepBaseURL bool
	Minify      bool
}

// BuildOfflineExampleSite copies exampleSite into workRoot, patches GitHub/Stripe partials
// to use local mock endpoints, builds the site with Hugo, and returns the output directory
// and running LocalServer.
func BuildOfflineExampleSite(workRoot, themeRoot string) (string, *LocalServer, error) {
	return BuildOfflineExampleSiteOpts(workRoot, themeRoot, ExampleSiteOptions{})
}

// BuildOfflineExampleSiteOpts is like BuildOfflineExampleSite with configurable config file and baseURL handling.
func BuildOfflineExampleSiteOpts(workRoot, themeRoot string, opts ExampleSiteOptions) (string, *LocalServer, error) {
	if opts.ConfigFile == "" {
		opts.ConfigFile = "config-dev.toml"
	}
	if themeRoot == "" {
		themeRoot = RepoRoot()
	}
	var err error
	themeRoot, err = filepath.Abs(themeRoot)
	if err != nil {
		return "", nil, err
	}

	pubDir := filepath.Join(workRoot, "public")
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		return "", nil, err
	}

	srv := NewLocalServer(pubDir)
	port, err := srv.Start()
	if err != nil {
		return "", nil, err
	}

	cleanupOnErr := func(e error) (string, *LocalServer, error) {
		_ = srv.Stop()
		return "", nil, e
	}

	siteDir := filepath.Join(workRoot, "exampleSite")
	if err := copyDir(filepath.Join(themeRoot, "exampleSite"), siteDir); err != nil {
		return cleanupOnErr(fmt.Errorf("copy exampleSite: %w", err))
	}

	goModPath := filepath.Join(siteDir, "go.mod")
	goModBytes, err := os.ReadFile(goModPath)
	if err != nil {
		return cleanupOnErr(fmt.Errorf("read exampleSite/go.mod: %w", err))
	}
	const localReplace = "replace github.com/okkur/syna => .."
	if !strings.Contains(string(goModBytes), localReplace) {
		return cleanupOnErr(fmt.Errorf("exampleSite/go.mod missing %q", localReplace))
	}
	patchedGoMod := strings.Replace(
		string(goModBytes),
		localReplace,
		fmt.Sprintf("replace github.com/okkur/syna => %q", themeRoot),
		1,
	)
	if err := os.WriteFile(goModPath, []byte(patchedGoMod), 0o644); err != nil {
		return cleanupOnErr(fmt.Errorf("write exampleSite/go.mod: %w", err))
	}

	patchedPartials, err := PatchOfflineThemePartials(themeRoot, port)
	if err != nil {
		return cleanupOnErr(err)
	}
	for rel, content := range patchedPartials {
		dst := filepath.Join(siteDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return cleanupOnErr(err)
		}
		if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
			return cleanupOnErr(err)
		}
	}

	overrideCfg := filepath.Join(workRoot, "test-override.toml")
	var overrideContent string
	if opts.KeepBaseURL {
		overrideContent = "[security.http]\n" +
			"  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	} else {
		overrideContent = fmt.Sprintf(
			"baseURL = \"http://127.0.0.1:%d/\"\n"+
				"canonifyURLs = false\n"+
				"relativeURLs = false\n"+
				"[security.http]\n"+
				"  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n",
			port,
		)
	}
	if err := os.WriteFile(overrideCfg, []byte(overrideContent), 0o644); err != nil {
		return cleanupOnErr(err)
	}

	configArg := filepath.Join(siteDir, opts.ConfigFile) + "," + overrideCfg
	hugoArgs := []string{"--config", configArg, "--destination", pubDir}
	if opts.Minify {
		hugoArgs = append(hugoArgs, "--minify")
	}
	if _, _, err := RunHugoOpts(siteDir, RunOptions{
		Args:      hugoArgs,
		ExtraEnv:  map[string]string{"HUGO_DEMO_MODE": "true", "GOPROXY": "off"},
		SkipTheme: true,
	}); err != nil {
		return cleanupOnErr(err)
	}

	return pubDir, srv, nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)

		linfo, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if linfo.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(linkTarget, target)
		}
		if linfo.IsDir() {
			return os.MkdirAll(target, linfo.Mode().Perm())
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, linfo.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	})
}
