package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestParseCLI(t *testing.T) {
	opts, err := parseCLI([]string{"--pages", "/,about/", "--runs", "2", "--save-baseline", "base.json", "--json"})
	if err != nil {
		t.Fatalf("parseCLI failed: %v", err)
	}
	if len(opts.pages) != 2 || opts.pages[0] != "/" || opts.pages[1] != "/about/" || opts.runs != 2 || opts.saveBaseline != "base.json" || !opts.jsonOutput {
		t.Fatalf("unexpected opts: %+v", opts)
	}

	if _, err := parseCLI([]string{"--runs", "0"}); err == nil {
		t.Fatal("expected error for --runs 0")
	}
	if _, err := parseCLI([]string{"--pages", " , "}); err == nil {
		t.Fatal("expected error for empty --pages without --no-browser")
	}
	if _, err := parseCLI([]string{"--unknown-flag"}); err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestCollectAssetBreakdownAndAggregation(t *testing.T) {
	pub := t.TempDir()
	files := map[string]string{
		"index.html":           "<html>ok</html>",
		"style.min.abc.css":    strings.Repeat("a", 1000),
		"styles/syna/faq.css":  strings.Repeat("b", 250),
		"scripts/syna-main.js": strings.Repeat("c", 500),
		"fonts/fa.woff2":       strings.Repeat("d", 300),
		"images/logo.svg":      strings.Repeat("e", 200),
	}
	for rel, body := range files {
		p := filepath.Join(pub, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	assets, err := collectAssetBreakdown(pub)
	if err != nil {
		t.Fatalf("collectAssetBreakdown failed: %v", err)
	}
	if assets.TotalFiles != 6 || assets.TotalBytes != int64(len("<html>ok</html>")+1000+250+500+300+200) ||
		assets.MainCSSBytes != 1000 || assets.FragmentCSSBytes != 250 ||
		assets.TotalCSSBytes != 1250 || assets.TotalJSBytes != 500 || assets.TotalFontBytes != 300 || assets.TotalImageBytes != 200 ||
		assets.Bundles["style.min.abc.css"] != 1000 || assets.Bundles["styles/syna/faq.css"] != 250 || assets.Bundles["scripts/syna-main.js"] != 500 {
		t.Fatalf("unexpected asset breakdown: %+v", assets)
	}

	agg := aggregatePageRuns("/", []PageMetrics{
		{Path: "/", ResponseEndMS: 10, DOMContentLoadedMS: 30, LoadMS: 100, FirstPaintMS: 20, FCPMS: 40, LCPMS: 60, CLS: 0.01, ResourceCount: 4, TransferBytes: 2000, JSHeapUsedBytes: 1000, TaskDurationMS: 5, LayoutCount: 2},
		{Path: "/", ResponseEndMS: 30, DOMContentLoadedMS: 90, LoadMS: 300, FirstPaintMS: 60, FCPMS: 80, LCPMS: 120, CLS: 0.03, ResourceCount: 8, TransferBytes: 2400, JSHeapUsedBytes: 3000, TaskDurationMS: 15, LayoutCount: 6},
		{Path: "/", ResponseEndMS: 20, DOMContentLoadedMS: 50, LoadMS: 120, FirstPaintMS: 30, FCPMS: 50, LCPMS: 80, CLS: 0.02, ResourceCount: 6, TransferBytes: 2100, JSHeapUsedBytes: 2000, TaskDurationMS: 10, LayoutCount: 4},
	})
	if agg.ResponseEndMS != 20 || agg.DOMContentLoadedMS != 50 || agg.LoadMS != 120 || agg.FirstPaintMS != 30 ||
		agg.FCPMS != 50 || agg.LCPMS != 80 || agg.CLS != 0.02 || agg.ResourceCount != 6 ||
		agg.TransferBytes != 2100 || agg.JSHeapUsedBytes != 2000 || agg.TaskDurationMS != 10 || agg.LayoutCount != 4 {
		t.Fatalf("unexpected odd-count median aggregation: %+v", agg)
	}

	evenAgg := aggregatePageRuns("/", []PageMetrics{
		{Path: "/", LoadMS: 100, FCPMS: 40, TransferBytes: 2000},
		{Path: "/", LoadMS: 200, FCPMS: 60, TransferBytes: 2400},
	})
	if evenAgg.LoadMS != 150 || evenAgg.FCPMS != 50 || evenAgg.TransferBytes != 2200 {
		t.Fatalf("unexpected even-count median aggregation: %+v", evenAgg)
	}
}

func TestCompareReportsAndPrintReport(t *testing.T) {
	base := PerfReport{
		ConfigFile: "config-dev.toml",
		BuildMS:    450,
		Assets:     AssetBreakdown{TotalFiles: 10, TotalBytes: 20480, TotalCSSBytes: 1000, TotalJSBytes: 1000, MainCSSBytes: 800, FragmentCSSBytes: 200},
		Pages:      []PageMetrics{{Path: "/", DOMContentLoadedMS: 20, LoadMS: 100, FCPMS: 30, LCPMS: 45, CLS: 0.001, ResourceCount: 5, TransferBytes: 4096}},
	}
	okCur := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1050, TotalJSBytes: 1020, MainCSSBytes: 810},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 110}},
	}
	lines, err := compareReports(base, okCur, 10.0, 25.0)
	if err != nil || len(lines) < 4 {
		t.Fatalf("expected comparison within thresholds to pass, got lines=%v err=%v", lines, err)
	}

	badSize := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1300, TotalJSBytes: 1000, MainCSSBytes: 800},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 110}},
	}
	if _, err := compareReports(base, badSize, 10.0, 25.0); err == nil {
		t.Fatal("expected size regression above 10% to fail")
	}

	badTime := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1000, TotalJSBytes: 1000, MainCSSBytes: 800},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 200, FCPMS: 30}},
	}
	if _, err := compareReports(base, badTime, 10.0, 25.0); err == nil {
		t.Fatal("expected load-time regression above 25% and >25ms to fail")
	}
	// Disabled time threshold (0) allows load regression
	if _, err := compareReports(base, badTime, 10.0, 0); err != nil {
		t.Fatalf("expected maxTimeRegPct=0 to disable time regression failure, got %v", err)
	}

	// Noise floor (<= 25ms) should not fail even if percentage > 25%
	noiseFCP := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1000, TotalJSBytes: 1000, MainCSSBytes: 800},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 100, FCPMS: 50}}, // +66.7%, +20ms <= 25ms
	}
	if _, err := compareReports(base, noiseFCP, 10.0, 25.0); err != nil {
		t.Fatalf("expected <=25ms FCP delta to stay under noise floor, got %v", err)
	}

	badFCP := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1000, TotalJSBytes: 1000, MainCSSBytes: 800},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 100, FCPMS: 60}}, // +100%, +30ms > 25ms
	}
	if _, err := compareReports(base, badFCP, 10.0, 25.0); err == nil || !strings.Contains(err.Error(), "FCP") {
		t.Fatalf("expected FCP regression above 25%% and >25ms to fail, got %v", err)
	}

	badJS := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1000, TotalJSBytes: 1200, MainCSSBytes: 800},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 100, FCPMS: 30}},
	}
	if _, err := compareReports(base, badJS, 10.0, 25.0); err == nil || !strings.Contains(err.Error(), "Total JS") {
		t.Fatalf("expected Total JS regression to fail, got %v", err)
	}

	badMainCSS := PerfReport{
		Assets: AssetBreakdown{TotalCSSBytes: 1000, TotalJSBytes: 1000, MainCSSBytes: 950},
		Pages:  []PageMetrics{{Path: "/", LoadMS: 100, FCPMS: 30}},
	}
	if _, err := compareReports(base, badMainCSS, 10.0, 25.0); err == nil || !strings.Contains(err.Error(), "Main CSS") {
		t.Fatalf("expected Main CSS regression to fail, got %v", err)
	}

	var buf bytes.Buffer
	printReport(&buf, base)
	out := buf.String()
	for _, want := range []string{"Syna Performance Report (config-dev.toml)", "Build time: 450.0 ms", "PAGE", "LCP(ms)", "/"} {
		if !strings.Contains(out, want) {
			t.Fatalf("printReport output missing %q:\n%s", want, out)
		}
	}
}

func TestPerfNoBrowserCompareAndSmokeRun(t *testing.T) {
	tmp := t.TempDir()
	basePath := filepath.Join(tmp, "baseline.json")
	histPath := filepath.Join(tmp, "history.jsonl")

	var stdout, stderr bytes.Buffer
	if err := run([]string{"--no-browser", "--no-compare", "--history", histPath, "--save-baseline", basePath}, &stdout, &stderr); err != nil {
		t.Fatalf("no-browser baseline run failed: %v", err)
	}
	if !strings.Contains(stdout.String(), "Syna Performance Report") {
		t.Fatalf("expected formatted report output, got:\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if err := run([]string{"--no-browser", "--history", histPath, "--compare", basePath}, &stdout, &stderr); err != nil {
		t.Fatalf("no-browser compare against self failed: %v\nstderr:\n%s", err, stderr.String())
	}
	if !strings.Contains(stderr.String(), "Baseline comparison (") {
		t.Fatalf("expected baseline comparison output, got:\n%s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Previous run (") {
		t.Fatalf("expected previous-run delta output on second history run, got:\n%s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if err := run([]string{"--show-history", "--history", histPath, "--history-limit", "5"}, &stdout, &stderr); err != nil {
		t.Fatalf("--show-history failed: %v\nstderr:\n%s", err, stderr.String())
	}
	for _, want := range []string{"TIMESTAMP", "COMMIT", "BUILD(ms)", "CSS(KB)", "JS(KB)"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("--show-history output missing %q:\n%s", want, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if err := run([]string{"--no-browser", "--no-history", "--compare", filepath.Join(tmp, "missing.json")}, &stdout, &stderr); err == nil {
		t.Fatal("expected error when --compare file does not exist")
	}

	outPath := filepath.Join(tmp, "perf.json")
	stdout.Reset()
	stderr.Reset()
	if err := run([]string{"--pages", "/", "--runs", "1", "--no-compare", "--no-history", "--save-baseline", outPath, "--json"}, &stdout, &stderr); err != nil {
		t.Fatalf("perf smoke run failed: %v\nstderr:\n%s", err, stderr.String())
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read saved report: %v", err)
	}
	var report PerfReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if report.BuildMS <= 0 || report.Assets.TotalCSSBytes <= 0 || report.Assets.TotalJSBytes <= 0 || len(report.Pages) != 1 {
		t.Fatalf("unexpected smoke report: %+v", report)
	}
	var stdoutReport PerfReport
	if err := json.Unmarshal(stdout.Bytes(), &stdoutReport); err != nil {
		t.Fatalf("--json stdout is not valid PerfReport JSON: %v\nstdout:\n%s", err, stdout.String())
	}
	if stdoutReport.BuildMS != report.BuildMS || stdoutReport.Assets.TotalCSSBytes != report.Assets.TotalCSSBytes || len(stdoutReport.Pages) != 1 {
		t.Fatalf("--json stdout report mismatch vs saved file: stdout=%+v file=%+v", stdoutReport, report)
	}
	p := report.Pages[0]
	if p.Path != "/" || p.DOMContentLoadedMS <= 0 || p.LoadMS <= 0 || p.FCPMS <= 0 ||
		p.ResourceCount <= 0 || p.TransferBytes <= 0 || p.JSHeapUsedBytes <= 0 {
		t.Fatalf("expected populated browser page metrics in smoke report, got %+v", p)
	}
	if report.GitCommit == "" {
		t.Fatalf("expected git_commit to be populated in perf report, got %+v", report)
	}
}

func TestHistoryReadAppendAndGitInfo(t *testing.T) {
	commit, branch, _ := detectGitInfo(testkit.RepoRoot())
	if commit == "" || branch == "" {
		t.Fatalf("expected non-empty git commit/branch, got commit=%q branch=%q", commit, branch)
	}

	histPath := filepath.Join(t.TempDir(), "nested", "history.jsonl")
	r1 := PerfReport{
		GeneratedAt: "2026-12-11T10:00:00Z",
		GitCommit:   "abc1234",
		BuildMS:     400,
		Assets:      AssetBreakdown{TotalCSSBytes: 204800, TotalJSBytes: 102400},
		Pages:       []PageMetrics{{Path: "/", FCPMS: 45, LCPMS: 60, LoadMS: 90}},
	}
	r2 := PerfReport{
		GeneratedAt: "2026-12-11T11:00:00Z",
		GitCommit:   "def5678",
		GitDirty:    true,
		BuildMS:     420,
		Assets:      AssetBreakdown{TotalCSSBytes: 209920, TotalJSBytes: 102400},
		Pages:       []PageMetrics{{Path: "/", FCPMS: 48, LCPMS: 62, LoadMS: 95}},
	}
	if err := appendHistory(histPath, r1); err != nil {
		t.Fatalf("appendHistory r1: %v", err)
	}
	if err := appendHistory(histPath, r2); err != nil {
		t.Fatalf("appendHistory r2: %v", err)
	}

	entries, err := readHistory(histPath)
	if err != nil {
		t.Fatalf("readHistory: %v", err)
	}
	if len(entries) != 2 || entries[0].GitCommit != "abc1234" || entries[1].GitCommit != "def5678" || !entries[1].GitDirty {
		t.Fatalf("unexpected history entries: %+v", entries)
	}

	var buf bytes.Buffer
	printHistoryTable(&buf, entries, 1)
	out := buf.String()
	if strings.Contains(out, "abc1234") || !strings.Contains(out, "def5678*") {
		t.Fatalf("expected limit=1 to show only latest dirty entry, got:\n%s", out)
	}
}
