package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCookieFragmentPositionsLinksButtonsAndCSSJS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/cookie_global.md": "+++\nfragment = \"cookie\"\nweight = 999\n+++\nGlobal cookie.\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/cookie_bottom.md": "+++\nfragment = \"cookie\"\nweight = 10\nbackground = \"dark\"\n" +
			"title = \"Notice\"\naccept_text = \"OK\"\nstorage_key = \"custom-key\"\n" +
			"[link]\n  text = \"Privacy\"\n  url_ref = \"privacy\"\n  target = \"_blank\"\n+++\nBody copy.\n",
		"content/top/index.md": "+++\ntitle = \"Top\"\n+++\n",
		"content/top/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"top\"\nbackground = \"primary\"\n" +
			"description = \"Description fallback.\"\n" +
			"[[buttons]]\n  text = \"Details\"\n  url = \"/privacy/\"\n  target = \"_blank\"\n  color = \"secondary\"\n" +
			"[[buttons]]\n  text = \"Agree\"\n  dismiss = true\n  color = \"light\"\n+++\n",
		"content/static/index.md": "+++\ntitle = \"Static\"\n+++\n",
		"content/static/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"inline\"\nbackground = \"light\"\n+++\n",
		"content/invalid/index.md": "+++\ntitle = \"Invalid\"\n+++\n",
		"content/invalid/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"unknown\"\n+++\n",
		"content/hidden/index.md": "+++\ntitle = \"Hidden\"\n+++\n",
		"content/hidden/cookie_global.md": "+++\nfragment = \"cookie\"\nweight = 999\nhide = true\n+++\n",
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\n+++\nNoJS body.\n",
		"content/nojs_static/index.md": "+++\ntitle = \"NoJSStatic\"\ndisable_js = true\n+++\n",
		"content/nojs_static/cookie.md": "+++\nfragment = \"cookie\"\nweight = 10\nposition = \"static\"\n+++\nNoJS static body.\n",
		"content/privacy/index.md": "+++\ntitle = \"Privacy\"\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)

	aside := homeDOM.FindOne(testkit.Query{Tag: "aside", ID: "cookie_bottom"})
	if aside == nil || !aside.HasClass("cookie-banner--bottom") || !aside.HasClass("d-none") ||
		aside.Attr("data-storage-key") != "custom-key" || aside.Attr("data-position") != "bottom" {
		t.Fatalf("unexpected bottom cookie banner: %+v", aside)
	}
	if link := aside.FindOne(testkit.Query{Tag: "a", Class: "cookie-banner__link"}); link == nil ||
		link.Attr("href") != "/privacy/" || link.Attr("target") != "_blank" ||
		link.Attr("rel") != "noopener noreferrer" || strings.TrimSpace(link.Text()) != "Privacy" {
		t.Fatalf("unexpected privacy link: %+v", link)
	}
	if btn := aside.FindOne(testkit.Query{Tag: "button", Class: "cookie-banner__accept"}); btn == nil || strings.TrimSpace(btn.Text()) != "OK" {
		t.Fatalf("unexpected accept button: %+v", btn)
	}
	if strings.Contains(homeHTML, "<noscript>") {
		t.Fatal("cookie fragment should not emit <noscript><style> inside <body>")
	}
	if !strings.Contains(homeHTML, "/styles/syna/cookie") || !strings.Contains(homeHTML, "scripts/syna-cookie") {
		t.Fatal("expected conditional cookie.css and syna-cookie.js on page with cookie fragment")
	}

	topDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "top/index.html"))
	topAside := topDOM.FindOne(testkit.Query{Tag: "aside", ID: "cookie"})
	if topAside == nil || !topAside.HasClass("cookie-banner--top") || !strings.Contains(topAside.Text(), "Description fallback.") {
		t.Fatalf("expected top cookie banner with description fallback: %+v", topAside)
	}
	detLink := topAside.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/privacy/"}})
	if detLink == nil || detLink.Attr("target") != "_blank" || detLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("missing custom link button with rel=noopener noreferrer in top banner: %+v", detLink)
	}
	if topAside.FindOne(testkit.Query{Tag: "button", Attrs: map[string]string{"data-cookie-accept": ""}}) == nil {
		t.Fatal("missing dismiss button in top banner")
	}

	staticDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "static/index.html"))
	staticAside := staticDOM.FindOne(testkit.Query{Tag: "aside", ID: "cookie"})
	if staticAside == nil || !staticAside.HasClass("cookie-banner--static") || staticAside.HasClass("d-none") {
		t.Fatalf("inline/static cookie banner should be visible by default without d-none: %+v", staticAside)
	}
	if !strings.Contains(staticAside.Text(), "This website uses cookies") {
		t.Fatal("expected default i18n cookie message when content and description are empty")
	}

	invalidDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "invalid/index.html"))
	invalidAside := invalidDOM.FindOne(testkit.Query{Tag: "aside", ID: "cookie"})
	if invalidAside == nil || !invalidAside.HasClass("cookie-banner--bottom") {
		t.Fatalf("unknown position should fall back to cookie-banner--bottom: %+v", invalidAside)
	}

	hiddenHTML := testkit.ReadPublicFile(t, pub, "hidden/index.html")
	if strings.Contains(hiddenHTML, "/styles/syna/cookie") || strings.Contains(hiddenHTML, "scripts/syna-cookie") {
		t.Fatal("hide = true should suppress cookie.css and syna-cookie.js")
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	if strings.Contains(nojsHTML, "scripts/syna-cookie") {
		t.Fatal("disable_js = true should suppress syna-cookie.js")
	}
	if aside := testkit.ParseHTML(nojsHTML).FindOne(testkit.Query{Tag: "aside", ID: "cookie"}); aside == nil || !aside.HasClass("d-none") {
		t.Fatalf("fixed bottom cookie banner should stay hidden (d-none) when disable_js = true: %+v", aside)
	}
	nojsStaticHTML := testkit.ReadPublicFile(t, pub, "nojs_static/index.html")
	if aside := testkit.ParseHTML(nojsStaticHTML).FindOne(testkit.Query{Tag: "aside", ID: "cookie"}); aside == nil || aside.HasClass("d-none") {
		t.Fatalf("static cookie banner should remain visible (no d-none) when disable_js = true: %+v", aside)
	}
}
