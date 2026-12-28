package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

type cliOptions struct {
	pages         []string
	runs          int
	configFile    string
	saveBaseline  string
	comparePath   string
	noCompare     bool
	historyPath   string
	noHistory     bool
	showHistory   bool
	historyLimit  int
	maxSizeRegPct float64
	maxTimeRegPct float64
	jsonOutput    bool
	noBrowser     bool
}

type AssetBreakdown struct {
	TotalFiles       int              `json:"total_files"`
	TotalBytes       int64            `json:"total_bytes"`
	MainCSSBytes     int64            `json:"main_css_bytes"`
	FragmentCSSBytes int64            `json:"fragment_css_bytes"`
	TotalCSSBytes    int64            `json:"total_css_bytes"`
	TotalJSBytes     int64            `json:"total_js_bytes"`
	TotalFontBytes   int64            `json:"total_font_bytes"`
	TotalImageBytes  int64            `json:"total_image_bytes"`
	Bundles          map[string]int64 `json:"bundles"`
}

type PageMetrics struct {
	Path               string  `json:"path"`
	ResponseEndMS      float64 `json:"response_end_ms"`
	DOMContentLoadedMS float64 `json:"dom_content_loaded_ms"`
	LoadMS             float64 `json:"load_ms"`
	FirstPaintMS       float64 `json:"first_paint_ms"`
	FCPMS              float64 `json:"fcp_ms"`
	LCPMS              float64 `json:"lcp_ms"`
	CLS                float64 `json:"cls"`
	ResourceCount      int     `json:"resource_count"`
	TransferBytes      int64   `json:"transfer_bytes"`
	JSHeapUsedBytes    int64   `json:"js_heap_used_bytes"`
	TaskDurationMS     float64 `json:"task_duration_ms"`
	LayoutCount        int64   `json:"layout_count"`
}

type PerfReport struct {
	GeneratedAt string         `json:"generated_at"`
	GitCommit   string         `json:"git_commit,omitempty"`
	GitBranch   string         `json:"git_branch,omitempty"`
	GitDirty    bool           `json:"git_dirty,omitempty"`
	ConfigFile  string         `json:"config_file"`
	RunsPerPage int            `json:"runs_per_page"`
	BuildMS     float64        `json:"build_ms"`
	Assets      AssetBreakdown `json:"assets"`
	Pages       []PageMetrics  `json:"pages"`
}

const perfObserverScript = `(() => {
  window.__synaPerf = { lcp: 0, cls: 0 };
  try {
    new PerformanceObserver((list) => {
      const entries = list.getEntries();
      if (entries.length) {
        const last = entries[entries.length - 1];
        window.__synaPerf.lcp = last.startTime || last.renderTime || last.loadTime || 0;
      }
    }).observe({ type: 'largest-contentful-paint', buffered: true });
  } catch (e) {}
  try {
    new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) {
        if (!entry.hadRecentInput) {
          window.__synaPerf.cls += entry.value || 0;
        }
      }
    }).observe({ type: 'layout-shift', buffered: true });
  } catch (e) {}
})();`

func defaultBaselinePath() string {
	return filepath.Join(testkit.RepoRoot(), "_tests", "perf-baseline.json")
}

func defaultHistoryPath() string {
	return filepath.Join(testkit.RepoRoot(), "_tests", ".perf-history.jsonl")
}

func detectGitInfo(repoRoot string) (commit, branch string, dirty bool) {
	runGit := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", repoRoot}, args...)...)
		out, err := cmd.Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	commit = runGit("rev-parse", "--short", "HEAD")
	branch = runGit("rev-parse", "--abbrev-ref", "HEAD")
	dirty = runGit("status", "--porcelain") != ""
	return commit, branch, dirty
}

func parseCLI(args []string) (cliOptions, error) {
	fs := flag.NewFlagSet("perf", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	pagesFlag := fs.String("pages", "/,/docs/,/fragments/,/blog/,/search/", "Comma-separated page paths")
	runsFlag := fs.Int("runs", 3, "Measured runs per page (median)")
	configFlag := fs.String("config", "config-dev.toml", "exampleSite config file")
	saveFlag := fs.String("save-baseline", "", "Save JSON report to path")
	outFlag := fs.String("out", "", "Alias for --save-baseline")
	compareFlag := fs.String("compare", "", "Compare against baseline JSON report (defaults to _tests/perf-baseline.json if present)")
	noCompareFlag := fs.Bool("no-compare", false, "Skip automatic comparison against _tests/perf-baseline.json")
	historyFlag := fs.String("history", defaultHistoryPath(), "JSONL history file to append each run to")
	noHistoryFlag := fs.Bool("no-history", false, "Do not append run to history JSONL file")
	showHistoryFlag := fs.Bool("show-history", false, "Print recent history table from JSONL file and exit")
	historyLimitFlag := fs.Int("history-limit", 10, "Number of recent history entries to display with --show-history")
	maxSizeFlag := fs.Float64("max-size-regression-pct", 10.0, "Max allowed CSS/JS size regression percent")
	maxTimeFlag := fs.Float64("max-time-regression-pct", 25.0, "Max allowed load/FCP time regression percent (0 disables)")
	jsonFlag := fs.Bool("json", false, "Emit JSON report to stdout")
	noBrowserFlag := fs.Bool("no-browser", false, "Skip headless Chromium measurements")

	if err := fs.Parse(args); err != nil {
		return cliOptions{}, err
	}
	if *runsFlag < 1 {
		return cliOptions{}, errors.New("--runs must be >= 1")
	}
	if *historyLimitFlag < 1 {
		return cliOptions{}, errors.New("--history-limit must be >= 1")
	}

	var pages []string
	for _, p := range strings.Split(*pagesFlag, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			if !strings.HasPrefix(p, "/") {
				p = "/" + p
			}
			pages = append(pages, p)
		}
	}
	if len(pages) == 0 && !*noBrowserFlag && !*showHistoryFlag {
		return cliOptions{}, errors.New("at least one page path is required")
	}

	savePath := *saveFlag
	if savePath == "" {
		savePath = *outFlag
	}

	return cliOptions{
		pages:         pages,
		runs:          *runsFlag,
		configFile:    *configFlag,
		saveBaseline:  savePath,
		comparePath:   *compareFlag,
		noCompare:     *noCompareFlag,
		historyPath:   *historyFlag,
		noHistory:     *noHistoryFlag,
		showHistory:   *showHistoryFlag,
		historyLimit:  *historyLimitFlag,
		maxSizeRegPct: *maxSizeFlag,
		maxTimeRegPct: *maxTimeFlag,
		jsonOutput:    *jsonFlag,
		noBrowser:     *noBrowserFlag,
	}, nil
}

func readHistory(path string) ([]PerfReport, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var reports []PerfReport
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var r PerfReport
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			continue
		}
		reports = append(reports, r)
	}
	return reports, scanner.Err()
}

func appendHistory(path string, r PerfReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(raw, '\n'))
	return err
}

func printHistoryTable(w io.Writer, reports []PerfReport, limit int) {
	if len(reports) == 0 {
		fmt.Fprintln(w, "No performance history recorded yet. Run `make perf` first.")
		return
	}
	if limit > 0 && len(reports) > limit {
		reports = reports[len(reports)-limit:]
	}
	fmt.Fprintf(w, "%-20s %-10s %-18s %9s %9s %9s %9s %8s %6s\n",
		"TIMESTAMP", "COMMIT", "BRANCH", "BUILD(ms)", "CSS(KB)", "JS(KB)", "HOME_LOAD", "HOME_LCP", "CLS")
	for _, r := range reports {
		ts := r.GeneratedAt
		if len(ts) > 19 {
			ts = strings.Replace(ts[:19], "T", " ", 1)
		}
		commit := r.GitCommit
		if commit == "" {
			commit = "-"
		}
		if r.GitDirty {
			commit += "*"
		}
		branch := r.GitBranch
		if branch == "" {
			branch = "-"
		}
		if len(branch) > 18 {
			branch = branch[:15] + "..."
		}
		var homeLoad, homeLCP, homeCLS float64
		for _, p := range r.Pages {
			if p.Path == "/" {
				homeLoad = p.LoadMS
				homeLCP = p.LCPMS
				homeCLS = p.CLS
				break
			}
		}
		fmt.Fprintf(w, "%-20s %-10s %-18s %9.1f %9.1f %9.1f %9.1f %8.1f %6.3f\n",
			ts, commit, branch, r.BuildMS,
			float64(r.Assets.TotalCSSBytes)/1024.0,
			float64(r.Assets.TotalJSBytes)/1024.0,
			homeLoad, homeLCP, homeCLS)
	}
}

func collectAssetBreakdown(pubDir string) (AssetBreakdown, error) {
	out := AssetBreakdown{
		Bundles: make(map[string]int64),
	}
	err := filepath.WalkDir(pubDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sz := info.Size()
		out.TotalFiles++
		out.TotalBytes += sz

		rel, err := filepath.Rel(pubDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		ext := strings.ToLower(filepath.Ext(rel))

		switch ext {
		case ".css":
			out.TotalCSSBytes += sz
			if strings.HasPrefix(rel, "style.") || strings.HasPrefix(rel, "style.min.") {
				out.MainCSSBytes += sz
				out.Bundles[rel] = sz
			} else if strings.HasPrefix(rel, "styles/syna/") {
				out.FragmentCSSBytes += sz
				out.Bundles[rel] = sz
			} else {
				out.Bundles[rel] = sz
			}
		case ".js":
			out.TotalJSBytes += sz
			out.Bundles[rel] = sz
		case ".woff", ".woff2", ".ttf", ".eot", ".otf":
			out.TotalFontBytes += sz
		case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".avif", ".ico":
			out.TotalImageBytes += sz
		}
		return nil
	})
	return out, err
}

func medianFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := slices.Clone(vals)
	slices.Sort(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}

func medianInt64(vals []int64) int64 {
	if len(vals) == 0 {
		return 0
	}
	cp := slices.Clone(vals)
	slices.Sort(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}

func aggregatePageRuns(path string, runs []PageMetrics) PageMetrics {
	if len(runs) == 0 {
		return PageMetrics{Path: path}
	}
	var resp, dcl, load, fp, fcp, lcp, cls, task []float64
	var resCount, xfer, heap, layout []int64
	for _, r := range runs {
		resp = append(resp, r.ResponseEndMS)
		dcl = append(dcl, r.DOMContentLoadedMS)
		load = append(load, r.LoadMS)
		fp = append(fp, r.FirstPaintMS)
		fcp = append(fcp, r.FCPMS)
		lcp = append(lcp, r.LCPMS)
		cls = append(cls, r.CLS)
		task = append(task, r.TaskDurationMS)
		resCount = append(resCount, int64(r.ResourceCount))
		xfer = append(xfer, r.TransferBytes)
		heap = append(heap, r.JSHeapUsedBytes)
		layout = append(layout, r.LayoutCount)
	}
	return PageMetrics{
		Path:               path,
		ResponseEndMS:      medianFloat(resp),
		DOMContentLoadedMS: medianFloat(dcl),
		LoadMS:             medianFloat(load),
		FirstPaintMS:       medianFloat(fp),
		FCPMS:              medianFloat(fcp),
		LCPMS:              medianFloat(lcp),
		CLS:                medianFloat(cls),
		ResourceCount:      int(medianInt64(resCount)),
		TransferBytes:      medianInt64(xfer),
		JSHeapUsedBytes:    medianInt64(heap),
		TaskDurationMS:     medianFloat(task),
		LayoutCount:        medianInt64(layout),
	}
}

func readCDPMetrics(drv *testkit.CDPDriver) (heapBytes int64, taskMS float64, layoutCount int64, err error) {
	cdpRaw, err := drv.SendCmd("Performance.getMetrics", nil)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("Performance.getMetrics: %w", err)
	}
	var cdpResp struct {
		Metrics []struct {
			Name  string  `json:"name"`
			Value float64 `json:"value"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(cdpRaw, &cdpResp); err != nil {
		return 0, 0, 0, err
	}
	for _, m := range cdpResp.Metrics {
		switch m.Name {
		case "JSHeapUsedSize":
			heapBytes = int64(m.Value)
		case "TaskDuration":
			taskMS = m.Value * 1000.0
		case "LayoutCount":
			layoutCount = int64(m.Value)
		}
	}
	return heapBytes, taskMS, layoutCount, nil
}

func measureSingleVisit(drv *testkit.CDPDriver, baseURL, pagePath string) (PageMetrics, error) {
	if _, err := drv.SendCmd("Network.clearBrowserCache", nil); err != nil {
		return PageMetrics{}, err
	}
	drv.ClearErrors()

	_, beforeTaskMS, beforeLayout, err := readCDPMetrics(drv)
	if err != nil {
		return PageMetrics{}, err
	}

	targetURL := strings.TrimRight(baseURL, "/") + pagePath
	navBytes, err := drv.SendCmd("Page.navigate", map[string]any{"url": targetURL})
	if err != nil {
		return PageMetrics{}, fmt.Errorf("navigate %s: %w", targetURL, err)
	}
	var navResp struct {
		LoaderID  string `json:"loaderId"`
		ErrorText string `json:"errorText"`
	}
	if err := json.Unmarshal(navBytes, &navResp); err != nil {
		return PageMetrics{}, fmt.Errorf("decode Page.navigate %s: %w", targetURL, err)
	}
	if navResp.ErrorText != "" {
		return PageMetrics{}, fmt.Errorf("navigate %s: %s", targetURL, navResp.ErrorText)
	}

	deadline := time.Now().Add(15 * time.Second)
	loaded := false
	for time.Now().Before(deadline) {
		if err := drv.Flush(); err != nil {
			return PageMetrics{}, fmt.Errorf("flush CDP events for %s: %w", pagePath, err)
		}
		loaderID := navResp.LoaderID
		if loaderID == "" {
			loaderID = drv.ActiveLoaderID()
		}
		if loaderID != "" && drv.InFlightMonitoredCount(loaderID) == 0 {
			raw, err := drv.EvalRaw(`document.readyState === 'complete'`)
			if err == nil && strings.TrimSpace(string(raw)) == "true" {
				loaded = true
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !loaded {
		return PageMetrics{}, fmt.Errorf("timed out waiting for %s to finish loading", pagePath)
	}
	if navResp.LoaderID != "" {
		if st, ok := drv.DocStatus(navResp.LoaderID); ok && (st < 200 || st >= 300) {
			return PageMetrics{}, fmt.Errorf("%s returned HTTP %d", pagePath, st)
		}
	}

	// Allow two animation frames for LCP/CLS observers to settle.
	_, _ = drv.EvalRaw(`new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))`)
	time.Sleep(50 * time.Millisecond)
	if err := drv.Flush(); err != nil {
		return PageMetrics{}, fmt.Errorf("flush final CDP events for %s: %w", pagePath, err)
	}
	if excs, errs, resErrs := drv.AllErrors(); len(excs) > 0 || len(errs) > 0 || len(resErrs) > 0 {
		return PageMetrics{}, fmt.Errorf("%s had browser errors: exceptions=%v consoleErrors=%v resourceErrors=%v", pagePath, excs, errs, resErrs)
	}

	rawPerf, err := drv.EvalRaw(`(() => {
		const nav = performance.getEntriesByType('navigation')[0];
		const paints = performance.getEntriesByType('paint');
		let fp = 0, fcp = 0;
		for (const p of paints) {
			if (p.name === 'first-paint') fp = p.startTime;
			if (p.name === 'first-contentful-paint') fcp = p.startTime;
		}
		const res = performance.getEntriesByType('resource');
		let transfer = 0;
		for (const r of res) {
			transfer += (r.transferSize || r.encodedBodySize || 0);
		}
		const obs = window.__synaPerf || { lcp: 0, cls: 0 };
		return {
			responseEnd: nav ? nav.responseEnd : 0,
			dcl: nav ? nav.domContentLoadedEventEnd : 0,
			load: nav ? nav.loadEventEnd : 0,
			fp: fp,
			fcp: fcp,
			lcp: obs.lcp || fcp,
			cls: obs.cls || 0,
			resourceCount: res.length,
			transferBytes: transfer
		};
	})()`)
	if err != nil {
		return PageMetrics{}, fmt.Errorf("eval perf %s: %w", pagePath, err)
	}

	var jsMetrics struct {
		ResponseEnd   float64 `json:"responseEnd"`
		DCL           float64 `json:"dcl"`
		Load          float64 `json:"load"`
		FP            float64 `json:"fp"`
		FCP           float64 `json:"fcp"`
		LCP           float64 `json:"lcp"`
		CLS           float64 `json:"cls"`
		ResourceCount int     `json:"resourceCount"`
		TransferBytes int64   `json:"transferBytes"`
	}
	if err := json.Unmarshal(rawPerf, &jsMetrics); err != nil {
		return PageMetrics{}, fmt.Errorf("decode perf %s: %w", pagePath, err)
	}

	heapBytes, afterTaskMS, afterLayout, err := readCDPMetrics(drv)
	if err != nil {
		return PageMetrics{}, err
	}
	taskMS := afterTaskMS - beforeTaskMS
	if taskMS < 0 {
		taskMS = 0
	}
	layoutCount := afterLayout - beforeLayout
	if layoutCount < 0 {
		layoutCount = 0
	}

	return PageMetrics{
		Path:               pagePath,
		ResponseEndMS:      jsMetrics.ResponseEnd,
		DOMContentLoadedMS: jsMetrics.DCL,
		LoadMS:             jsMetrics.Load,
		FirstPaintMS:       jsMetrics.FP,
		FCPMS:              jsMetrics.FCP,
		LCPMS:              jsMetrics.LCP,
		CLS:                jsMetrics.CLS,
		ResourceCount:      jsMetrics.ResourceCount,
		TransferBytes:      jsMetrics.TransferBytes,
		JSHeapUsedBytes:    heapBytes,
		TaskDurationMS:     taskMS,
		LayoutCount:        layoutCount,
	}, nil
}

func compareReports(baseline, current PerfReport, maxSizeRegPct, maxTimeRegPct float64) ([]string, error) {
	var lines []string
	var failures []string

	checkSize := func(name string, oldVal, newVal int64) {
		if oldVal <= 0 {
			return
		}
		deltaPct := (float64(newVal-oldVal) / float64(oldVal)) * 100.0
		lines = append(lines, fmt.Sprintf("  %-22s %10d B -> %10d B (%+.1f%%)", name, oldVal, newVal, deltaPct))
		if maxSizeRegPct > 0 && deltaPct > maxSizeRegPct {
			failures = append(failures, fmt.Sprintf("%s regressed by %+.1f%% (limit %.1f%%)", name, deltaPct, maxSizeRegPct))
		}
	}

	checkSize("Total CSS", baseline.Assets.TotalCSSBytes, current.Assets.TotalCSSBytes)
	checkSize("Total JS", baseline.Assets.TotalJSBytes, current.Assets.TotalJSBytes)
	checkSize("Main CSS", baseline.Assets.MainCSSBytes, current.Assets.MainCSSBytes)

	baseByPath := make(map[string]PageMetrics, len(baseline.Pages))
	for _, p := range baseline.Pages {
		baseByPath[p.Path] = p
	}
	for _, cur := range current.Pages {
		base, ok := baseByPath[cur.Path]
		if !ok {
			continue
		}
		if base.LoadMS > 0 {
			deltaPct := ((cur.LoadMS - base.LoadMS) / base.LoadMS) * 100.0
			lines = append(lines, fmt.Sprintf("  %-22s %8.1f ms -> %8.1f ms (%+.1f%%)", cur.Path+" load", base.LoadMS, cur.LoadMS, deltaPct))
			if maxTimeRegPct > 0 && deltaPct > maxTimeRegPct && (cur.LoadMS-base.LoadMS) > 25.0 {
				failures = append(failures, fmt.Sprintf("%s load regressed by %+.1f%% (limit %.1f%%)", cur.Path, deltaPct, maxTimeRegPct))
			}
		}
		if base.FCPMS > 0 {
			deltaPct := ((cur.FCPMS - base.FCPMS) / base.FCPMS) * 100.0
			if maxTimeRegPct > 0 && deltaPct > maxTimeRegPct && (cur.FCPMS-base.FCPMS) > 25.0 {
				lines = append(lines, fmt.Sprintf("  %-22s %8.1f ms -> %8.1f ms (%+.1f%%)", cur.Path+" FCP", base.FCPMS, cur.FCPMS, deltaPct))
				failures = append(failures, fmt.Sprintf("%s FCP regressed by %+.1f%% (limit %.1f%%)", cur.Path, deltaPct, maxTimeRegPct))
			}
		}
	}

	if len(failures) > 0 {
		return lines, errors.New(strings.Join(failures, "; "))
	}
	return lines, nil
}

func printReport(w io.Writer, r PerfReport) {
	commitSuffix := ""
	if r.GitCommit != "" {
		dirtyMark := ""
		if r.GitDirty {
			dirtyMark = "*"
		}
		commitSuffix = fmt.Sprintf(" @ %s%s (%s)", r.GitCommit, dirtyMark, r.GitBranch)
	}
	fmt.Fprintf(w, "Syna Performance Report (%s)%s\n", r.ConfigFile, commitSuffix)
	fmt.Fprintf(w, "Build time: %.1f ms | Files: %d | Public size: %.1f KB\n", r.BuildMS, r.Assets.TotalFiles, float64(r.Assets.TotalBytes)/1024.0)
	fmt.Fprintf(w, "Assets: CSS=%.1f KB (main=%.1f KB, frag=%.1f KB) | JS=%.1f KB | Fonts=%.1f KB | Images=%.1f KB\n",
		float64(r.Assets.TotalCSSBytes)/1024.0,
		float64(r.Assets.MainCSSBytes)/1024.0,
		float64(r.Assets.FragmentCSSBytes)/1024.0,
		float64(r.Assets.TotalJSBytes)/1024.0,
		float64(r.Assets.TotalFontBytes)/1024.0,
		float64(r.Assets.TotalImageBytes)/1024.0,
	)

	if len(r.Pages) > 0 {
		fmt.Fprintf(w, "\n%-16s %8s %8s %8s %8s %7s %7s %9s\n",
			"PAGE", "DCL(ms)", "LOAD(ms)", "FCP(ms)", "LCP(ms)", "CLS", "REQS", "XFER(KB)")
		for _, p := range r.Pages {
			fmt.Fprintf(w, "%-16s %8.1f %8.1f %8.1f %8.1f %7.3f %7d %9.1f\n",
				p.Path, p.DOMContentLoadedMS, p.LoadMS, p.FCPMS, p.LCPMS, p.CLS, p.ResourceCount, float64(p.TransferBytes)/1024.0)
		}
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	opts, err := parseCLI(args)
	if err != nil {
		return err
	}

	if opts.showHistory {
		reports, err := readHistory(opts.historyPath)
		if err != nil {
			return fmt.Errorf("read history %s: %w", opts.historyPath, err)
		}
		printHistoryTable(stdout, reports, opts.historyLimit)
		return nil
	}

	workRoot, err := os.MkdirTemp("", "syna-perf-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(workRoot) }()

	repoRoot := testkit.RepoRoot()
	buildStart := time.Now()
	pubDir, srv, err := testkit.BuildOfflineExampleSiteOpts(workRoot, repoRoot, testkit.ExampleSiteOptions{
		ConfigFile: opts.configFile,
	})
	if err != nil {
		return fmt.Errorf("build exampleSite: %w", err)
	}
	defer func() { _ = srv.Stop() }()
	buildMS := float64(time.Since(buildStart).Microseconds()) / 1000.0

	assets, err := collectAssetBreakdown(pubDir)
	if err != nil {
		return fmt.Errorf("collect assets: %w", err)
	}

	var pageMetrics []PageMetrics
	if !opts.noBrowser {
		chromiumBin, err := testkit.FindChromiumBin()
		if err != nil {
			return err
		}
		drv := testkit.NewCDPDriver(chromiumBin)
		if err := drv.Start(); err != nil {
			return fmt.Errorf("start chromium: %w", err)
		}
		defer func() { _ = drv.Close() }()

		if _, err := drv.SendCmd("Performance.enable", nil); err != nil {
			return fmt.Errorf("Performance.enable: %w", err)
		}
		if _, err := drv.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": perfObserverScript}); err != nil {
			return fmt.Errorf("addScriptToEvaluateOnNewDocument: %w", err)
		}

		for _, pagePath := range opts.pages {
			// Warmup navigation
			if _, err := measureSingleVisit(drv, srv.BaseURL(), pagePath); err != nil {
				return err
			}
			var runs []PageMetrics
			for i := 0; i < opts.runs; i++ {
				m, err := measureSingleVisit(drv, srv.BaseURL(), pagePath)
				if err != nil {
					return err
				}
				runs = append(runs, m)
			}
			pageMetrics = append(pageMetrics, aggregatePageRuns(pagePath, runs))
		}
	}

	gitCommit, gitBranch, gitDirty := detectGitInfo(repoRoot)
	report := PerfReport{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		GitCommit:   gitCommit,
		GitBranch:   gitBranch,
		GitDirty:    gitDirty,
		ConfigFile:  opts.configFile,
		RunsPerPage: opts.runs,
		BuildMS:     buildMS,
		Assets:      assets,
		Pages:       pageMetrics,
	}

	if opts.saveBaseline != "" {
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(opts.saveBaseline), 0o755); err != nil {
			return fmt.Errorf("mkdir baseline dir: %w", err)
		}
		if err := os.WriteFile(opts.saveBaseline, append(raw, '\n'), 0o644); err != nil {
			return fmt.Errorf("write baseline %s: %w", opts.saveBaseline, err)
		}
	}

	if opts.jsonOutput {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return err
		}
	} else {
		printReport(stdout, report)
	}

	if !opts.noHistory && opts.historyPath != "" {
		prevHistory, _ := readHistory(opts.historyPath)
		if len(prevHistory) > 0 && !opts.jsonOutput {
			prev := prevHistory[len(prevHistory)-1]
			cssDiff := float64(report.Assets.TotalCSSBytes-prev.Assets.TotalCSSBytes) / 1024.0
			jsDiff := float64(report.Assets.TotalJSBytes-prev.Assets.TotalJSBytes) / 1024.0
			buildDiff := report.BuildMS - prev.BuildMS
			prevLabel := prev.GitCommit
			if prevLabel == "" {
				prevLabel = prev.GeneratedAt
			}
			fmt.Fprintf(stderr, "\nPrevious run (%s): CSS %+.1f KB | JS %+.1f KB | Build %+.1f ms\n",
				prevLabel, cssDiff, jsDiff, buildDiff)
		}
		if err := appendHistory(opts.historyPath, report); err != nil {
			return fmt.Errorf("append history %s: %w", opts.historyPath, err)
		}
	}

	comparePath := opts.comparePath
	if comparePath == "" && !opts.noCompare {
		defPath := defaultBaselinePath()
		absSave, _ := filepath.Abs(opts.saveBaseline)
		absDef, _ := filepath.Abs(defPath)
		if opts.saveBaseline == "" || absSave != absDef {
			if _, statErr := os.Stat(defPath); statErr == nil {
				comparePath = defPath
			}
		}
	}

	if comparePath != "" {
		raw, err := os.ReadFile(comparePath)
		if err != nil {
			return fmt.Errorf("read baseline %s: %w", comparePath, err)
		}
		var base PerfReport
		if err := json.Unmarshal(raw, &base); err != nil {
			return fmt.Errorf("decode baseline %s: %w", comparePath, err)
		}
		deltaLines, cmpErr := compareReports(base, report, opts.maxSizeRegPct, opts.maxTimeRegPct)
		fmt.Fprintf(stderr, "\nBaseline comparison (%s):\n", comparePath)
		for _, l := range deltaLines {
			fmt.Fprintln(stderr, l)
		}
		if cmpErr != nil {
			return fmt.Errorf("performance regression detected: %w", cmpErr)
		}
	}

	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "perf: %v\n", err)
		os.Exit(1)
	}
}
