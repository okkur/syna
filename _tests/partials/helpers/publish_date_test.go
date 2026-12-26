package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestPublishDateFormattingLastmodAndBadgeModes(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/dark_art.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"date = \"2025-05-01\"\nbackground = \"dark\"\ntitle = \"DARK_ARTICLE\"\n" +
			"display_date = true\n+++\nBody\n",
		"content/_index/light_art.md": "+++\nfragment = \"content\"\nweight = 20\n" +
			"lastmod = \"2025-06-15\"\nbackground = \"light\"\ntitle = \"LIGHT_ARTICLE\"\n" +
			"display_date = true\n+++\nLight body\n",
		"content/news/_index.md":       "+++\ntitle = \"News\"\n+++\n",
		"content/news/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/news/_index/list_light.md": "+++\nfragment = \"list\"\nweight = 10\nbackground = \"light\"\n" +
			"tiled = false\ndisplay_date = true\n+++\n",
		"content/news/_index/list_dark.md": "+++\nfragment = \"list\"\nweight = 20\nbackground = \"dark\"\n" +
			"tiled = false\ndisplay_date = true\n+++\n",
		"content/news/item1.md": "+++\nfragment = \"content\"\ntitle = \"News One\"\ndate = \"2025-07-04\"\n+++\nSummary\n",
	}, testkit.WithExtraConfig("\n[params]\n  date_format = \"02.01.2006\"\n"))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	darkSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "dark_art"})
	darkDate := darkSec.FindOne(testkit.Query{Tag: "span", Class: "publish-date"})
	if darkDate == nil || !darkDate.HasClass("badge-light") {
		t.Fatalf("expected dark publish-date with badge-light")
	}
	darkTime := darkDate.FindOne(testkit.Query{Tag: "time"})
	if darkTime == nil || darkTime.Attr("itemprop") != "datePublished dateModified" || darkTime.Attr("datetime") != "2025-05-01T00:00:00Z" || strings.TrimSpace(darkTime.Text()) != "01.05.2025" {
		t.Fatalf("unexpected dark time element: %+v", darkTime)
	}

	lightSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "light_art"})
	lightDate := lightSec.FindOne(testkit.Query{Tag: "span", Class: "publish-date"})
	if lightDate == nil || !lightDate.HasClass("badge-primary") {
		t.Fatalf("expected light publish-date with badge-primary")
	}
	if got := strings.TrimSpace(lightDate.FindOne(testkit.Query{Tag: "time"}).Text()); got != "15.06.2025" {
		t.Fatalf("light lastmod date = %q, want 15.06.2025", got)
	}

	// publish-date.html badge=false (.publish-data) on light vs dark non-tiled list
	newsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "news/index.html"))
	lightPub := newsDOM.FindOne(testkit.Query{Tag: "section", ID: "list_light"}).FindOne(testkit.Query{Tag: "span", Class: "publish-data"})
	if lightPub == nil || lightPub.HasClass("badge-primary") || lightPub.HasClass("badge-light") {
		t.Fatalf("unexpected light .publish-data classes: %+v", lightPub)
	}
	if got := strings.TrimSpace(lightPub.FindOne(testkit.Query{Tag: "time"}).Text()); got != "04.07.2025" {
		t.Fatalf("light list date = %q, want 04.07.2025", got)
	}

	darkPub := newsDOM.FindOne(testkit.Query{Tag: "section", ID: "list_dark"}).FindOne(testkit.Query{Tag: "span", Class: "publish-data"})
	if darkPub == nil || !darkPub.HasClass("badge-light") {
		t.Fatalf("expected dark .publish-data with badge-light")
	}
}

func TestPublishDateDefaultISOFormatWhenUnconfigured(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/article.md": "+++\nfragment = \"content\"\nweight = 10\ndate = \"2025-05-01\"\ndisplay_date = true\n+++\nBody\n",
	})
	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	got := strings.TrimSpace(dom.FindOne(testkit.Query{Tag: "section", ID: "article"}).FindOne(testkit.Query{Tag: "time"}).Text())
	if got != "2025-05-01" {
		t.Fatalf("default date format = %q, want 2025-05-01", got)
	}
}
