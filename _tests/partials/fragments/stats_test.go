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
			"[[metrics]]\n  value = \"12\"\n  label = \"Years\"\n  trend = \"-5%\"\n  trend_direction = \"down\"\n" +
			"[[metrics]]\n  value = \"180+\"\n  label = \"Projects\"\n  url = \"/docs/\"\n" +
			"+++\n",
		"content/_index/same_bg.md": "+++\nfragment = \"stats\"\nweight = 30\nbackground = \"dark\"\nstyle = \"card\"\n" +
			"[[metrics]]\n  value = \"5\"\n  label = \"SameBg\"\n+++\n",
		"content/docs/index.md": "+++\ntitle = \"Docs\"\nfragment = \"content\"\nweight = 10\n+++\nDocs body.\n",
		"content/single/index.md": "+++\ntitle = \"Single\"\n+++\n",
		"content/single/solo.md": "+++\nfragment = \"stats\"\nweight = 10\nbackground = \"white\"\ntile_background = \"dark\"\ncolumns = 1\n" +
			"[[metrics]]\n  value = \"100\"\n  suffix = \"%\"\n  label = \"Coverage\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	testkit.AssertNoBadArtifacts(t, html, "index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "index.html")

	if !strings.Contains(html, "/styles/syna/stats") {
		t.Fatal("expected conditional stats.css stylesheet on page with stats fragment")
	}

	// Verify page without stats fragment does NOT load stats.css.
	docsHTML := testkit.ReadPublicFile(t, pub, "docs/index.html")
	if strings.Contains(docsHTML, "/styles/syna/stats") {
		t.Fatal("did not expect stats.css on page without stats fragment")
	}

	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "kpis"}, "section#kpis")
	grid := testkit.MustFindOne(t, sec, testkit.Query{Tag: "ul", Class: "syna-stats-grid"}, "kpis grid")
	if !grid.HasClass("syna-stats--card") || !grid.HasClass("syna-stats--left") {
		t.Fatalf("unexpected stats grid classes: %v", grid.Classes())
	}
	if !strings.Contains(grid.Attr("style"), "--syna-stats-cols: 4") {
		t.Fatalf("expected --syna-stats-cols: 4, got %q", grid.Attr("style"))
	}

	items := grid.FindAll(testkit.Query{Tag: "li", Class: "syna-stats__item"})
	if len(items) != 4 {
		t.Fatalf("expected 4 KPI items, got %d", len(items))
	}

	// Item 0: uptime with icon, suffix, positive up trend, description
	icon0 := testkit.MustFindOne(t, items[0], testkit.Query{Tag: "i", Class: "syna-stat__icon"}, "item 0 icon")
	if icon0.Attr("aria-hidden") != "true" {
		t.Fatalf("expected aria-hidden=true on stat icon, got %+v", icon0.Attrs)
	}
	if !strings.Contains(items[0].Text(), "99.98") || !strings.Contains(items[0].Text(), "%") || !strings.Contains(items[0].Text(), "Edge regions") {
		t.Fatalf("unexpected first KPI text: %q", items[0].Text())
	}
	trend0 := testkit.MustFindOne(t, items[0], testkit.Query{Tag: "span", Class: "syna-stat__trend--positive"}, "item 0 trend")
	if testkit.MustFindOne(t, trend0, testkit.Query{Tag: "svg", Class: "syna-stat__trend-icon"}, "item 0 trend svg").Attr("aria-hidden") != "true" ||
		strings.TrimSpace(testkit.MustFindOne(t, trend0, testkit.Query{Tag: "span", Class: "sr-only"}, "item 0 sr-only").Text()) != "Increased by" {
		t.Fatalf("unexpected item 0 trend accessibility markup: %q", trend0.Text())
	}

	// Item 1: down direction with explicit positive sentiment override
	trend1 := testkit.MustFindOne(t, items[1], testkit.Query{Tag: "span", Class: "syna-stat__trend--positive"}, "item 1 trend")
	if strings.TrimSpace(testkit.MustFindOne(t, trend1, testkit.Query{Tag: "span", Class: "sr-only"}, "item 1 sr-only").Text()) != "Decreased by" {
		t.Fatalf("expected localized down screen-reader text, got %q", trend1.Text())
	}

	// Item 2: relref link + target=_blank + rel=noopener noreferrer + prefix
	link := testkit.MustFindOne(t, items[2], testkit.Query{Tag: "a", Class: "syna-stat__link"}, "item 2 link")
	if !link.HasClass("stretched-link") || link.Attr("href") != "/docs/" || link.Attr("target") != "_blank" || link.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected linked KPI card: %+v", link.Attrs)
	}
	if !strings.Contains(items[2].Text(), "$") || !strings.Contains(items[2].Text(), "14.2k") {
		t.Fatalf("expected prefix and value on item 2, got %q", items[2].Text())
	}

	// Item 3: numeric 0 value must render (not treated as empty/falsy)
	num3 := testkit.MustFindOne(t, items[3], testkit.Query{Tag: "span", Class: "syna-stat__number"}, "item 3 number")
	if strings.TrimSpace(num3.Text()) != "0" {
		t.Fatalf("expected numeric 0 value to render, got %q", strings.TrimSpace(num3.Text()))
	}
	trend3 := testkit.MustFindOne(t, items[3], testkit.Query{Tag: "span", Class: "syna-stat__trend--neutral"}, "item 3 trend")
	if strings.TrimSpace(testkit.MustFindOne(t, trend3, testkit.Query{Tag: "span", Class: "sr-only"}, "item 3 sr-only").Text()) != "Unchanged" {
		t.Fatalf("expected Unchanged sr-only on neutral trend, got %q", trend3.Text())
	}

	// Second stats fragment on the same page: unique ID, flat + center + auto-clamped cols=2 + negative trend + no-target link
	strip := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "strip"}, "section#strip")
	stripGrid := testkit.MustFindOne(t, strip, testkit.Query{Tag: "ul", Class: "syna-stats-grid"}, "strip grid")
	if !stripGrid.HasClass("syna-stats--flat") || !stripGrid.HasClass("syna-stats--center") {
		t.Fatalf("unexpected flat strip grid classes: %v", stripGrid.Classes())
	}
	if !strings.Contains(stripGrid.Attr("style"), "--syna-stats-cols: 2") {
		t.Fatalf("expected auto-clamped --syna-stats-cols: 2 for 2 metrics, got %q", stripGrid.Attr("style"))
	}
	stripItems := stripGrid.FindAll(testkit.Query{Tag: "li", Class: "syna-stats__item"})
	if len(stripItems) != 2 {
		t.Fatalf("expected 2 strip items, got %d", len(stripItems))
	}
	stripCard0 := testkit.MustFindOne(t, stripItems[0], testkit.Query{Tag: "div", Class: "syna-stat-card"}, "strip card 0")
	if !stripCard0.HasClass("text-white") || stripCard0.HasClass("bg-white") {
		t.Fatalf("unexpected dark flat strip card classes: %v", stripCard0.Classes())
	}
	testkit.MustFindOne(t, stripItems[0], testkit.Query{Tag: "span", Class: "syna-stat__trend--negative"}, "default down -> negative trend")
	stripLink1 := testkit.MustFindOne(t, stripItems[1], testkit.Query{Tag: "a", Class: "syna-stat__link"}, "strip item 1 link")
	if stripLink1.Attr("href") != "/docs/" || stripLink1.HasAttr("rel") {
		t.Fatalf("same-origin link without target should omit rel, got %+v", stripLink1.Attrs)
	}

	// Same-background dark card emits syna-stat-card--same-bg and text-white.
	sameBg := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "same_bg"}, "section#same_bg")
	sameCard := testkit.MustFindOne(t, sameBg, testkit.Query{Tag: "div", Class: "syna-stat-card"}, "same_bg card")
	if !sameCard.HasClass("bg-dark") || !sameCard.HasClass("syna-stat-card--same-bg") || !sameCard.HasClass("text-white") {
		t.Fatalf("expected bg-dark + syna-stat-card--same-bg + text-white, got %v", sameCard.Classes())
	}

	// Single-column + tile_background override
	singleHTML := testkit.ReadPublicFile(t, pub, "single/index.html")
	testkit.AssertBalancedHTML(t, singleHTML, "single/index.html")
	testkit.AssertNoBadArtifacts(t, singleHTML, "single/index.html")
	singleDOM := testkit.ParseHTML(singleHTML)
	soloGrid := testkit.MustFindOne(t, singleDOM, testkit.Query{Tag: "ul", Class: "syna-stats-grid"}, "solo grid")
	if !soloGrid.HasClass("syna-stats--cols-1") {
		t.Fatalf("expected syna-stats--cols-1 for 1-column stats, got %v", soloGrid.Classes())
	}
	soloCard := testkit.MustFindOne(t, soloGrid, testkit.Query{Tag: "div", Class: "syna-stat-card"}, "solo card")
	if !soloCard.HasClass("bg-dark") || !soloCard.HasClass("text-white") || soloCard.HasClass("text-body") || soloCard.HasClass("syna-stat-card--same-bg") {
		t.Fatalf("expected tile_background=dark with text-white on white host, got %v", soloCard.Classes())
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
	testkit.AssertNoBadArtifacts(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	items := dom.FindAll(testkit.Query{Tag: "li", Class: "syna-stats__item"})
	if len(items) != 2 {
		t.Fatalf("expected 2 subitem KPIs, got %d", len(items))
	}
	if !strings.Contains(items[0].Text(), "First Metric") || !strings.Contains(items[0].Text(), "99") {
		t.Fatalf("expected weight=10 First Metric first, got %q", items[0].Text())
	}
	if testkit.MustFindOne(t, items[0], testkit.Query{Tag: "i", Class: "syna-stat__icon"}, "subitem 0 icon").Attr("aria-hidden") != "true" {
		t.Fatal("expected aria-hidden=true on subitem KPI icon")
	}
	if !strings.Contains(items[1].Text(), "Second Metric") || !strings.Contains(items[1].Text(), "Markdown body.") ||
		items[1].FindOne(testkit.Query{Tag: "strong"}) == nil {
		t.Fatalf("expected weight=20 Second Metric with rendered markdown body, got %q", items[1].Text())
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
