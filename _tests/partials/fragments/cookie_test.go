package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCookieFragmentPositionsLinksButtonsAndCSSJS(t *testing.T) {
	t.Parallel()

	// Page-local cookie variants (no _global cookie masking conditional CSS/JS loading).
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cookie_bottom.md": "+++\nfragment = \"cookie\"\nweight = 10\nbackground = \"dark\"\n" +
			"title = \"Notice\"\naccept_text = \"OK\"\nstorage_key = \"custom-key\"\n" +
			"[link]\n  text = \"Privacy\"\n  url_ref = \"privacy\"\n  target = \"_blank\"\n+++\nBody copy.\n",
		"content/top/index.md": "+++\ntitle = \"Top\"\n+++\n",
		"content/top/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"top\"\nbackground = \"primary\"\n" +
			"description = \"Description fallback.\"\n" +
			"[[buttons]]\n  text = \"Details\"\n  url = \"/privacy/\"\n  target = \"_blank\"\n  color = \"secondary\"\n" +
			"[[buttons]]\n  text = \"Agree\"\n  dismiss = true\n  color = \"light\"\n+++\n",
		"content/static/index.md":       "+++\ntitle = \"Static\"\n+++\n",
		"content/static/cookie.md":      "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"inline\"\nbackground = \"light\"\n+++\n",
		"content/invalid/index.md":      "+++\ntitle = \"Invalid\"\n+++\n",
		"content/invalid/cookie.md":     "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"unknown\"\n+++\n",
		"content/nojs/index.md":         "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/cookie.md":        "+++\nfragment = \"cookie\"\nweight = 10\n+++\nNoJS body.\n",
		"content/nojs_static/index.md":  "+++\ntitle = \"NoJSStatic\"\ndisable_js = true\n+++\n",
		"content/nojs_static/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"static\"\n+++\nNoJS static body.\n",
		"content/privacy/index.md":      "+++\ntitle = \"Privacy\"\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)

	aside := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "aside", ID: "cookie_bottom"}, "#cookie_bottom")
	if !aside.HasClass("cookie-banner--bottom") || !aside.HasClass("d-none") || !aside.HasClass("bg-dark") ||
		aside.Attr("data-storage-key") != "custom-key" || aside.Attr("data-position") != "bottom" {
		t.Fatalf("unexpected bottom cookie banner: %+v", aside.Attrs)
	}
	if !strings.Contains(aside.Text(), "Body copy.") {
		t.Fatalf("bottom cookie banner missing body copy: %q", aside.Text())
	}
	link := testkit.MustFindOne(t, aside, testkit.Query{Tag: "a", Class: "cookie-banner__link"}, "privacy link")
	if link.Attr("href") != "/privacy/" || link.Attr("target") != "_blank" ||
		link.Attr("rel") != "noopener noreferrer" || strings.TrimSpace(link.Text()) != "Privacy" {
		t.Fatalf("unexpected privacy link: %+v", link.Attrs)
	}
	btn := testkit.MustFindOne(t, aside, testkit.Query{Tag: "button", Class: "cookie-banner__accept"}, "accept btn")
	if strings.TrimSpace(btn.Text()) != "OK" {
		t.Fatalf("unexpected accept button text: %q", btn.Text())
	}
	testkit.AssertNoBodyNoscriptStyle(t, homeDOM, "cookie/index.html")
	if homeDOM.FindOne(testkit.Query{Tag: "noscript"}) != nil {
		t.Fatal("cookie fragment should not emit <noscript>")
	}
	head := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "head"}, "<head>")
	var hasCSS, hasJS bool
	for _, l := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/cookie") {
			hasCSS = true
		}
	}
	for _, s := range homeDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "scripts/syna-cookie") {
			hasJS = true
		}
	}
	if !hasCSS || !hasJS {
		t.Fatalf("expected conditional cookie.css (%v) and syna-cookie.js (%v)", hasCSS, hasJS)
	}

	topHTML := testkit.ReadPublicFile(t, pub, "top/index.html")
	testkit.AssertBalancedHTML(t, topHTML, "top/index.html")
	topAside := testkit.MustFindOne(t, testkit.ParseHTML(topHTML), testkit.Query{Tag: "aside", ID: "cookie"}, "top #cookie")
	if !topAside.HasClass("cookie-banner--top") || !topAside.HasClass("bg-primary") || !strings.Contains(topAside.Text(), "Description fallback.") {
		t.Fatalf("expected top cookie banner with bg-primary and description fallback: attrs=%v text=%q", topAside.Attrs, topAside.Text())
	}
	detLink := testkit.MustFindOne(t, topAside, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/privacy/"}}, "top Details link")
	if detLink.Attr("target") != "_blank" || detLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("missing custom link button with rel=noopener noreferrer in top banner: %+v", detLink.Attrs)
	}
	testkit.MustFindOne(t, topAside, testkit.Query{Tag: "button", Attrs: map[string]string{"data-cookie-accept": ""}}, "top dismiss btn")

	staticHTML := testkit.ReadPublicFile(t, pub, "static/index.html")
	testkit.AssertBalancedHTML(t, staticHTML, "static/index.html")
	staticAside := testkit.MustFindOne(t, testkit.ParseHTML(staticHTML), testkit.Query{Tag: "aside", ID: "cookie"}, "static #cookie")
	if !staticAside.HasClass("cookie-banner--static") || staticAside.HasClass("d-none") {
		t.Fatalf("inline/static cookie banner should be visible by default without d-none: %+v", staticAside.Attrs)
	}
	if !strings.Contains(staticAside.Text(), "This website uses cookies") {
		t.Fatal("expected default i18n cookie message when content and description are empty")
	}

	invalidHTML := testkit.ReadPublicFile(t, pub, "invalid/index.html")
	testkit.AssertBalancedHTML(t, invalidHTML, "invalid/index.html")
	invalidAside := testkit.MustFindOne(t, testkit.ParseHTML(invalidHTML), testkit.Query{Tag: "aside", ID: "cookie"}, "invalid #cookie")
	if !invalidAside.HasClass("cookie-banner--bottom") {
		t.Fatalf("unknown position should fall back to cookie-banner--bottom: %+v", invalidAside.Attrs)
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, s := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("nojs/index.html unexpectedly emitted <script>: %+v", s.Attrs)
		}
	}
	if aside := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "aside", ID: "cookie"}, "nojs #cookie"); !aside.HasClass("d-none") {
		t.Fatalf("fixed bottom cookie banner should stay hidden (d-none) when disable_js = true: %+v", aside.Attrs)
	}

	nojsStaticHTML := testkit.ReadPublicFile(t, pub, "nojs_static/index.html")
	testkit.AssertBalancedHTML(t, nojsStaticHTML, "nojs_static/index.html")
	nojsStaticDOM := testkit.ParseHTML(nojsStaticHTML)
	for _, s := range nojsStaticDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("nojs_static/index.html unexpectedly emitted <script>: %+v", s.Attrs)
		}
	}
	if aside := testkit.MustFindOne(t, nojsStaticDOM, testkit.Query{Tag: "aside", ID: "cookie"}, "nojs_static #cookie"); aside.HasClass("d-none") || !strings.Contains(aside.Text(), "NoJS static body.") {
		t.Fatalf("static cookie banner should remain visible with body when disable_js = true: attrs=%v text=%q", aside.Attrs, aside.Text())
	}

	// Separate global cookie build verifying hide=true suppresses markup, CSS, and JS.
	globalPub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/_global/cookie_global.md": "+++\nfragment = \"cookie\"\nweight = 999\n+++\nGlobal cookie.\n",
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/body.md":           "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/hidden/index.md":          "+++\ntitle = \"Hidden\"\n+++\n",
		"content/hidden/cookie_global.md":  "+++\nfragment = \"cookie\"\nweight = 999\nhide = true\n+++\n",
		"content/hidden/body.md":           "+++\nfragment = \"content\"\nweight = 10\n+++\nHidden body\n",
	})
	testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, globalPub, "index.html")), testkit.Query{Tag: "aside", ID: "cookie_global"}, "global #cookie_global")
	hiddenHTML := testkit.ReadPublicFile(t, globalPub, "hidden/index.html")
	testkit.AssertBalancedHTML(t, hiddenHTML, "hidden/index.html")
	hiddenDOM := testkit.ParseHTML(hiddenHTML)
	if hiddenDOM.FindOne(testkit.Query{Tag: "aside"}) != nil {
		t.Fatal("hide = true must not render <aside> cookie banner")
	}
	if strings.Contains(hiddenHTML, "/styles/syna/cookie") || strings.Contains(hiddenHTML, "scripts/syna-cookie") {
		t.Fatal("hide = true should suppress cookie.css and syna-cookie.js")
	}
}
