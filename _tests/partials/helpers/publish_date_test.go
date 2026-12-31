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
		"content/_index/zero_date.md": "+++\nfragment = \"content\"\nweight = 25\n" +
			"background = \"light\"\ntitle = \"NO_DATE\"\n" +
			"display_date = true\n+++\nNo date body\n",
		"content/pagefb/index.md": "+++\ntitle = \"Fallback Page\"\ndate = \"2025-08-20\"\n+++\n",
		"content/pagefb/art.md": "+++\nfragment = \"content\"\nweight = 10\nbackground = \"black\"\ntitle = \"FB\"\ndisplay_date = true\n+++\nBody\n",
		"content/news/_index.md":       "+++\ntitle = \"News\"\n+++\n",
		"content/news/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/news/_index/list_light.md": "+++\nfragment = \"list\"\nweight = 10\nbackground = \"light\"\n" +
			"layout = \"list\"\ndisplay_date = true\n+++\n",
		"content/news/_index/list_dark.md": "+++\nfragment = \"list\"\nweight = 20\nbackground = \"dark\"\n" +
			"layout = \"list\"\ndisplay_date = true\n+++\n",
		"content/news/item1.md": "+++\nfragment = \"content\"\ntitle = \"News One\"\ndate = \"2025-07-04\"\n+++\nSummary\n",
	}, testkit.WithExtraConfig("\n[params]\n  date_format = \"02.01.2006\"\n"))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	darkSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "dark_art"}, "#dark_art")
	darkDate := testkit.MustFindOne(t, darkSec, testkit.Query{Tag: "span", Class: "publish-date"}, "#dark_art .publish-date")
	if !darkDate.HasClass("badge-light") {
		t.Fatalf("expected dark publish-date with badge-light, got %q", darkDate.Attr("class"))
	}
	darkTime := testkit.MustFindOne(t, darkDate, testkit.Query{Tag: "time"}, "#dark_art <time>")
	if darkTime.Attr("itemprop") != "datePublished dateModified" || darkTime.Attr("datetime") != "2025-05-01T00:00:00Z" || strings.TrimSpace(darkTime.Text()) != "01.05.2025" {
		t.Fatalf("unexpected dark time element: attrs=%v text=%q", darkTime.Attrs, darkTime.Text())
	}

	lightSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "light_art"}, "#light_art")
	lightDate := testkit.MustFindOne(t, lightSec, testkit.Query{Tag: "span", Class: "publish-date"}, "#light_art .publish-date")
	if !lightDate.HasClass("badge-primary") {
		t.Fatalf("expected light publish-date with badge-primary, got %q", lightDate.Attr("class"))
	}
	lightTime := testkit.MustFindOne(t, lightDate, testkit.Query{Tag: "time"}, "#light_art <time>")
	if lightTime.Attr("datetime") != "2025-06-15T00:00:00Z" || strings.TrimSpace(lightTime.Text()) != "15.06.2025" {
		t.Fatalf("light lastmod date = (%q, %q), want (2025-06-15T00:00:00Z, 15.06.2025)", lightTime.Attr("datetime"), lightTime.Text())
	}

	// Zero-date fragment must not emit <time> or .publish-date
	zeroSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "zero_date"}, "#zero_date")
	if zeroSec.FindOne(testkit.Query{Tag: "time"}) != nil || zeroSec.FindOne(testkit.Query{Class: "publish-date"}) != nil {
		t.Fatal("zero-date fragment must not emit <time> or .publish-date")
	}

	// Fallback to parent page date when fragment itself has no date/lastmod
	fbDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "pagefb/index.html"))
	fbSec := testkit.MustFindOne(t, fbDOM, testkit.Query{Tag: "section", ID: "art"}, "pagefb #art")
	fbDate := testkit.MustFindOne(t, fbSec, testkit.Query{Tag: "span", Class: "publish-date"}, "pagefb .publish-date")
	if !fbDate.HasClass("badge-light") {
		t.Fatalf("black bg publish-date class = %q, want badge-light", fbDate.Attr("class"))
	}
	fbTime := testkit.MustFindOne(t, fbDate, testkit.Query{Tag: "time"}, "pagefb <time>")
	if fbTime.Attr("datetime") != "2025-08-20T00:00:00Z" || strings.TrimSpace(fbTime.Text()) != "20.08.2025" {
		t.Fatalf("fallback page date = (%q, %q), want (2025-08-20T00:00:00Z, 20.08.2025)", fbTime.Attr("datetime"), fbTime.Text())
	}

	// publish-date.html badge=false (.publish-data) on light vs dark non-tiled list
	newsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "news/index.html"))
	lightPub := testkit.MustFindOne(t, testkit.MustFindOne(t, newsDOM, testkit.Query{Tag: "section", ID: "list_light"}, "#list_light"), testkit.Query{Tag: "span", Class: "publish-data"}, "#list_light .publish-data")
	if lightPub.HasClass("badge-primary") || lightPub.HasClass("badge-light") {
		t.Fatalf("unexpected light .publish-data classes: %+v", lightPub.Attrs)
	}
	if got := strings.TrimSpace(testkit.MustFindOne(t, lightPub, testkit.Query{Tag: "time"}, "#list_light <time>").Text()); got != "04.07.2025" {
		t.Fatalf("light list date = %q, want 04.07.2025", got)
	}

	darkPub := testkit.MustFindOne(t, testkit.MustFindOne(t, newsDOM, testkit.Query{Tag: "section", ID: "list_dark"}, "#list_dark"), testkit.Query{Tag: "span", Class: "publish-data"}, "#list_dark .publish-data")
	if !darkPub.HasClass("badge-light") {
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

func TestLightCustomPrimaryFlipsBadgesAndButtons(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/art.md":         "+++\nfragment = \"content\"\nweight = 10\nbackground = \"primary\"\ndate = \"2025-05-01\"\ndisplay_date = true\ncategories = [\"news\"]\n+++\nBody\n",
		"content/_index/ck.md":          "+++\nfragment = \"cookie\"\nweight = 20\nbackground = \"primary\"\nposition = \"static\"\n[[buttons]]\n  text = \"Policy\"\n  url = \"/policy\"\n  color = \"primary\"\n+++\nNotice\n",
		"content/_index/car/index.md":   "+++\nfragment = \"carousel\"\nweight = 30\nbackground = \"primary\"\n+++\n",
		"content/_index/car/s1.md":      "+++\nweight = 10\ntitle = \"S1\"\nbutton_text = \"Go\"\nbutton_url = \"/go\"\nbutton_color = \"primary\"\n+++\n",
		"content/_index/tbl.md":         "+++\nfragment = \"table\"\nweight = 40\nbackground = \"primary\"\n[[rows]]\n  [[rows.values]]\n    button = \"Act\"\n    url = \"/act\"\n    color = \"primary\"\n+++\n",
		"content/_global/index.md":     "+++\nheadless = true\n+++\n",
		"content/_global/404.md":       "+++\nfragment = \"404\"\nweight = 10\nbackground = \"primary\"\n+++\n",
		"content/_index/cnt.md":         "+++\nfragment = \"contact\"\nweight = 50\nbackground = \"primary\"\n[fields.name]\n  text = \"Name\"\n+++\n",
		"content/_index/navp.md":        "+++\nfragment = \"nav\"\nweight = 1\nbackground = \"primary\"\nsearch = true\n+++\n",
		"content/_index/srch.md":        "+++\nfragment = \"search\"\nweight = 55\nbackground = \"primary\"\n+++\n",
		"content/_index/prc/index.md":   "+++\nfragment = \"pricing\"\nweight = 60\n+++\n",
		"content/_index/prc/p1.md":      "+++\nweight = 10\ntitle = \"P\"\nbg = \"primary\"\nprice = \"$5\"\nbutton_text = \"Go\"\nbutton_url = \"/go\"\n+++\n",
		"content/_index/btns.md":        "+++\nfragment = \"buttons\"\nweight = 65\nbackground = \"primary\"\n[[buttons]]\n  text = \"B\"\n  url = \"/b\"\n  color = \"primary\"\n+++\n",
		"content/_index/hro.md":         "+++\nfragment = \"hero\"\nweight = 70\nbackground = \"primary\"\ntitle = \"H\"\n[[buttons]]\n  text = \"HB\"\n  url = \"/hb\"\n  color = \"primary\"\n+++\n",
		"content/_index/itm.md":         "+++\nfragment = \"item\"\nweight = 75\nbackground = \"primary\"\ntitle = \"I\"\n[[buttons]]\n  text = \"IB\"\n  url = \"/ib\"\n  color = \"primary\"\n+++\n",
		"content/_index/auth.md":        "+++\nfragment = \"author\"\nweight = 80\nbackground = \"white\"\nname = \"A\"\n[[icons]]\n  icon = \"fas fa-star\"\n  url = \"/a\"\n+++\n",
		"content/docs/_index.md":        "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/p1/index.md":      "+++\ntitle = \"P1\"\nweight = 10\n+++\n",
		"content/docs/p2/index.md":      "+++\ntitle = \"P2\"\nweight = 20\n+++\n",
		"content/docs/p2/snav.md":       "+++\nfragment = \"section_nav\"\nweight = 10\nbackground = \"primary\"\nbutton_color = \"primary\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params.colors]\n  primary = \"#ffe066\"\n"))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	if pd := dom.FindOne(testkit.Query{Tag: "section", ID: "art"}).FindOne(testkit.Query{Tag: "span", Class: "publish-date"}); pd == nil || !pd.HasClass("badge-dark") {
		t.Fatalf("expected badge-dark publish-date on light custom primary, got %+v", pd)
	}
	if cat := dom.FindOne(testkit.Query{Tag: "section", ID: "art"}).FindOne(testkit.Query{Tag: "div", Class: "categories"}); cat == nil || !cat.HasClass("badge-dark") {
		t.Fatalf("expected badge-dark categories on light custom primary, got %+v", cat)
	}
	for _, tc := range []struct{ tag, id, btnTag string }{
		{"aside", "ck", "a"},
		{"section", "car", "a"},
		{"section", "tbl", "a"},
		{"section", "cnt", "button"},
		{"nav", "navp", "button"},
		{"section", "srch", "button"},
		{"section", "prc", "a"},
		{"section", "btns", "a"},
		{"header", "hro", "a"},
		{"section", "itm", "a"},
	} {
		btn := dom.FindOne(testkit.Query{Tag: tc.tag, ID: tc.id}).FindOne(testkit.Query{Tag: tc.btnTag, Class: "btn"})
		if btn == nil || !btn.HasClass("btn-dark") {
			t.Fatalf("#%s expected btn-dark flip on light custom primary, got %+v", tc.id, btn)
		}
	}
	errDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
	if btn := errDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Class: "btn"}); btn == nil || !btn.HasClass("btn-dark") {
		t.Fatalf("#404 expected btn-dark flip on light custom primary, got %+v", btn)
	}
	if icon := dom.FindOne(testkit.Query{Tag: "section", ID: "auth"}).FindOne(testkit.Query{Tag: "i", Class: "fa-star"}); icon == nil || !icon.HasClass("text-on-primary") {
		t.Fatalf("expected text-on-primary on stacked icon over white bg, got %+v", icon)
	}
	snavDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/p2/index.html"))
	if btn := snavDOM.FindOne(testkit.Query{Tag: "section", ID: "snav"}).FindOne(testkit.Query{Tag: "a", Class: "btn"}); btn == nil || !btn.HasClass("btn-dark") {
		t.Fatalf("#snav expected btn-dark flip on light custom primary, got %+v", btn)
	}

	// Dark custom primary (#002244) must emit btn-light across all primary-bg button fragments
	darkPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md":   "+++\nfragment = \"404\"\nweight = 10\nbackground = \"primary\"\n+++\n",
		"content/_index/cnt.md":    "+++\nfragment = \"contact\"\nweight = 20\nbackground = \"primary\"\n[fields.name]\n  text = \"Name\"\n+++\n",
		"content/_index/navp.md":   "+++\nfragment = \"nav\"\nweight = 1\nbackground = \"primary\"\nsearch = true\n+++\n",
		"content/_index/srch.md":   "+++\nfragment = \"search\"\nweight = 30\nbackground = \"primary\"\n+++\n",
		"content/_index/prc/index.md": "+++\nfragment = \"pricing\"\nweight = 40\n+++\n",
		"content/_index/prc/p1.md": "+++\nweight = 10\ntitle = \"P\"\nbg = \"primary\"\nprice = \"$5\"\nbutton_text = \"Go\"\nbutton_url = \"/go\"\n+++\n",
		"content/_index/btns.md":   "+++\nfragment = \"buttons\"\nweight = 50\nbackground = \"primary\"\n[[buttons]]\n  text = \"B\"\n  url = \"/b\"\n  color = \"primary\"\n+++\n",
		"content/_index/hro.md":    "+++\nfragment = \"hero\"\nweight = 60\nbackground = \"primary\"\ntitle = \"H\"\n[[buttons]]\n  text = \"HB\"\n  url = \"/hb\"\n  color = \"primary\"\n+++\n",
		"content/_index/itm.md":    "+++\nfragment = \"item\"\nweight = 70\nbackground = \"primary\"\ntitle = \"I\"\n[[buttons]]\n  text = \"IB\"\n  url = \"/ib\"\n  color = \"primary\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params.colors]\n  primary = \"#002244\"\n"))
	darkDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, darkPub, "index.html"))
	for _, tc := range []struct{ tag, id, btnTag string }{
		{"section", "cnt", "button"},
		{"nav", "navp", "button"},
		{"section", "srch", "button"},
		{"section", "prc", "a"},
		{"section", "btns", "a"},
		{"header", "hro", "a"},
		{"section", "itm", "a"},
	} {
		btn := darkDOM.FindOne(testkit.Query{Tag: tc.tag, ID: tc.id}).FindOne(testkit.Query{Tag: tc.btnTag, Class: "btn"})
		if btn == nil || !btn.HasClass("btn-light") {
			t.Fatalf("#%s expected btn-light flip on dark custom primary, got %+v", tc.id, btn)
		}
	}
	darkErrDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, darkPub, "404.html"))
	if btn := darkErrDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Class: "btn"}); btn == nil || !btn.HasClass("btn-light") {
		t.Fatalf("#404 expected btn-light flip on dark custom primary, got %+v", btn)
	}
}
