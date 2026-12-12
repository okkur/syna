package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestStatsFragmentInlineMetricsStylesTrendsAndLinks(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/kpis.md": "+++\nfragment = \"stats\"\nweight = 10\nbackground = \"light\"\n" +
			"title = \"Platform KPIs\"\ncolumns = 4\nstyle = \"card\"\nalign = \"left\"\n" +
			"[[metrics]]\n  value = \"99.98\"\n  suffix = \"%\"\n  label = \"Uptime\"\n  trend = \"+0.04%\"\n  trend_direction = \"up\"\n  icon = \"fas fa-heartbeat\"\n  description = \"Edge regions\"\n" +
			"[[metrics]]\n  value = 42\n  suffix = \"ms\"\n  label = \"Latency\"\n  trend = \"-12ms\"\n  trend_direction = \"down\"\n  trend_sentiment = \"positive\"\n" +
			"[[metrics]]\n  prefix = \"$\"\n  value = \"14.2k\"\n  label = \"MRR\"\n  url_ref = \"docs\"\n  target = \"_blank\"\n" +
			"[[metrics]]\n  value = 0\n  label = \"Incidents\"\n  trend = \"Flat\"\n  trend_direction = \"neutral\"\n" +
			"+++\n",
		"content/_index/strip.md": "+++\nfragment = \"stats\"\nweight = 20\nbackground = \"dark\"\n" +
			"style = \"flat\"\nalign = \"center\"\n" +
			"[[metrics]]\n  value = \"12\"\n  label = \"Years\"\n" +
			"[[metrics]]\n  value = \"180+\"\n  label = \"Projects\"\n" +
			"+++\n",
		"content/docs/index.md": "+++\ntitle = \"Docs\"\nfragment = \"content\"\nweight = 10\n+++\nDocs body.\n",
		"content/single/index.md": "+++\ntitle = \"Single\"\n+++\n",
		"content/single/solo.md": "+++\nfragment = \"stats\"\nweight = 10\nbackground = \"white\"\ntile_background = \"dark\"\ncolumns = 1\n" +
			"[[metrics]]\n  value = \"100\"\n  suffix = \"%\"\n  label = \"Coverage\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	if !strings.Contains(html, "/styles/syna/stats") {
		t.Fatal("expected conditional stats.css stylesheet on page with stats fragment")
	}

	// Verify page without stats fragment does NOT load stats.css.
	docsHTML := testkit.ReadPublicFile(t, pub, "docs/index.html")
	if strings.Contains(docsHTML, "/styles/syna/stats") {
		t.Fatal("did not expect stats.css on page without stats fragment")
	}

	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "kpis"})
	if sec == nil {
		t.Fatal("expected section#kpis")
	}
	grid := sec.FindOne(testkit.Query{Tag: "ul", Class: "syna-stats-grid"})
	if grid == nil || !grid.HasClass("syna-stats--card") || !grid.HasClass("syna-stats--left") {
		t.Fatalf("unexpected stats grid classes: %+v", grid)
	}
	if !strings.Contains(grid.Attr("style"), "--syna-stats-cols: 4") {
		t.Fatalf("expected --syna-stats-cols: 4, got %q", grid.Attr("style"))
	}

	items := grid.FindAll(testkit.Query{Tag: "li", Class: "syna-stats__item"})
	if len(items) != 4 {
		t.Fatalf("expected 4 KPI items, got %d", len(items))
	}

	// Item 0: uptime with icon, suffix, positive up trend, description
	if items[0].FindOne(testkit.Query{Tag: "i", Class: "syna-stat__icon"}) == nil {
		t.Fatal("expected icon on first KPI item")
	}
	if !strings.Contains(items[0].Text(), "99.98") || !strings.Contains(items[0].Text(), "%") || !strings.Contains(items[0].Text(), "Edge regions") {
		t.Fatalf("unexpected first KPI text: %q", items[0].Text())
	}
	if items[0].FindOne(testkit.Query{Tag: "span", Class: "syna-stat__trend--positive"}) == nil {
		t.Fatal("expected positive trend pill on first KPI")
	}

	// Item 1: down direction with explicit positive sentiment override
	if items[1].FindOne(testkit.Query{Tag: "span", Class: "syna-stat__trend--positive"}) == nil {
		t.Fatal("expected trend_sentiment=positive to override down direction")
	}
	if !strings.Contains(items[1].Text(), "Decreased by") {
		t.Fatalf("expected localized down screen-reader text, got %q", items[1].Text())
	}

	// Item 2: relref link + target=_blank + rel=noopener noreferrer + prefix
	link := items[2].FindOne(testkit.Query{Tag: "a", Class: "syna-stat-card--link"})
	if link == nil || link.Attr("href") != "/docs/" || link.Attr("target") != "_blank" || link.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected linked KPI card: %+v", link)
	}
	if !strings.Contains(items[2].Text(), "$") || !strings.Contains(items[2].Text(), "14.2k") {
		t.Fatalf("expected prefix and value on item 2, got %q", items[2].Text())
	}

	// Item 3: numeric 0 value must render (not treated as empty/falsy)
	num3 := items[3].FindOne(testkit.Query{Tag: "span", Class: "syna-stat__number"})
	if num3 == nil || strings.TrimSpace(num3.Text()) != "0" {
		t.Fatalf("expected numeric 0 value to render, got %+v", num3)
	}
	if items[3].FindOne(testkit.Query{Tag: "span", Class: "syna-stat__trend--neutral"}) == nil {
		t.Fatal("expected neutral trend pill on item 3")
	}

	// Second stats fragment on the same page: unique ID, flat + center + auto-clamped cols=2
	strip := dom.FindOne(testkit.Query{Tag: "section", ID: "strip"})
	if strip == nil {
		t.Fatal("expected second stats fragment section#strip")
	}
	stripGrid := strip.FindOne(testkit.Query{Tag: "ul", Class: "syna-stats-grid"})
	if stripGrid == nil || !stripGrid.HasClass("syna-stats--flat") || !stripGrid.HasClass("syna-stats--center") {
		t.Fatalf("unexpected flat strip grid: %+v", stripGrid)
	}
	if !strings.Contains(stripGrid.Attr("style"), "--syna-stats-cols: 2") {
		t.Fatalf("expected auto-clamped --syna-stats-cols: 2 for 2 metrics, got %q", stripGrid.Attr("style"))
	}

	// Single-column + tile_background override
	singleHTML := testkit.ReadPublicFile(t, pub, "single/index.html")
	testkit.AssertBalancedHTML(t, singleHTML, "single/index.html")
	singleDOM := testkit.ParseHTML(singleHTML)
	soloGrid := singleDOM.FindOne(testkit.Query{Tag: "ul", Class: "syna-stats-grid"})
	if soloGrid == nil || !soloGrid.HasClass("syna-stats--cols-1") {
		t.Fatalf("expected syna-stats--cols-1 for 1-column stats, got %+v", soloGrid)
	}
	soloCard := soloGrid.FindOne(testkit.Query{Tag: "div", Class: "syna-stat-card"})
	if soloCard == nil || !soloCard.HasClass("bg-dark") {
		t.Fatalf("expected tile_background=dark on solo card, got %+v", soloCard)
	}
}

func TestStatsFragmentSubitemsAndEmptyState(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/metrics.md":      "+++\nfragment = \"stats\"\nweight = 10\nbackground = \"white\"\n+++\n",
		"content/_index/metrics/m2.md":   "+++\nweight = 20\nvalue = \"250\"\nlabel = \"Second Metric\"\n+++\nMarkdown **body**.\n",
		"content/_index/metrics/m1.md":   "+++\nweight = 10\nvalue = \"99\"\nsuffix = \"%\"\ntitle = \"First Metric\"\n[asset]\n  icon = \"fas fa-check\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	items := dom.FindAll(testkit.Query{Tag: "li", Class: "syna-stats__item"})
	if len(items) != 2 {
		t.Fatalf("expected 2 subitem KPIs, got %d", len(items))
	}
	if !strings.Contains(items[0].Text(), "First Metric") || !strings.Contains(items[0].Text(), "99") {
		t.Fatalf("expected weight=10 First Metric first, got %q", items[0].Text())
	}
	if items[0].FindOne(testkit.Query{Tag: "i", Class: "syna-stat__icon"}) == nil {
		t.Fatal("expected asset.icon fallback on subitem KPI")
	}
	if !strings.Contains(items[1].Text(), "Second Metric") || !strings.Contains(items[1].Text(), "Markdown body.") {
		t.Fatalf("expected weight=20 Second Metric with rendered body, got %q", items[1].Text())
	}

	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Empty\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stats.md": "+++\nfragment = \"stats\"\nweight = 10\n+++\n",
	})
	if !strings.Contains(errOut, "no configured stats content files present") {
		t.Fatalf("expected empty-subpath error for empty stats fragment, got:\n%s", errOut)
	}
}
