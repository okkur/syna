package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEmbedFragmentIframeDefaultVideoAndStaticHTML(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/embed.md": "+++\nfragment = \"embed\"\nweight = 30\ntitle = \"EMBED_VIDEO\"\n" +
			"media_source = \"https://example.test/video\"\nratio = \"16by9\"\nsize = \"100\"\n+++\n",
		"content/_index/embed_default.md": "+++\nfragment = \"embed\"\nweight = 32\ntitle = \"EMBED_DEFAULT\"\n" +
			"media = \"<video src=\\\"/clip.mp4\\\"></video>\"\n+++\n",
		"content/_index/embed_static.md": "+++\nfragment = \"embed\"\nweight = 34\ntitle = \"EMBED_STATIC\"\n" +
			"responsive = false\nsize = \"50\"\nmedia = \"<div class=\\\"raw-embed\\\">RAW</div>\"\n+++\n",
		"content/_index/embed_empty.md": "+++\nfragment = \"embed\"\nweight = 36\ntitle = \"EMBED_EMPTY\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "embed/index.html")
	testkit.AssertNoBadArtifacts(t, html, "embed/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "embed/index.html")

	embed := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "embed"}, "#embed")
	wrap := testkit.MustFindOne(t, embed, testkit.Query{Tag: "div", Class: "embed-responsive-16by9"}, "#embed responsive wrap")
	if !wrap.HasClass("w-100") || !wrap.HasClass("h-100") {
		t.Fatalf("unexpected #embed responsive wrapper: %v", wrap.Classes())
	}
	iframe := testkit.MustFindOne(t, wrap, testkit.Query{Tag: "iframe", Class: "embed-responsive-item"}, "#embed iframe")
	if iframe.Attr("src") != "/video" || iframe.Attr("title") != "EMBED_VIDEO" || !iframe.HasAttr("allowfullscreen") {
		t.Fatalf("unexpected embed iframe: %+v", iframe.Attrs)
	}

	embedDef := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "embed_default"}, "#embed_default")
	defWrap := testkit.MustFindOne(t, embedDef, testkit.Query{Tag: "div", Class: "embed-responsive-4by3"}, "#embed_default wrap")
	if !defWrap.HasClass("w-75") || testkit.MustFindOne(t, defWrap, testkit.Query{Tag: "video"}, "#embed_default video").Attr("src") != "/clip.mp4" {
		t.Fatal("unexpected #embed_default")
	}

	embedStatic := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "embed_static"}, "#embed_static")
	if embedStatic.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive"}) != nil ||
		embedStatic.FindOne(testkit.Query{Tag: "iframe"}) != nil {
		t.Fatal("responsive=false embed should omit responsive wrapper and iframe")
	}
	w50 := testkit.MustFindOne(t, embedStatic, testkit.Query{Tag: "div", Class: "w-50"}, "#embed_static w-50")
	if strings.TrimSpace(testkit.MustFindOne(t, w50, testkit.Query{Tag: "div", Class: "raw-embed"}, "raw-embed").Text()) != "RAW" {
		t.Fatal("unexpected #embed_static")
	}

	embedEmpty := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "embed_empty"}, "#embed_empty")
	if embedEmpty.FindOne(testkit.Query{Tag: "iframe"}) != nil || embedEmpty.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive"}) != nil {
		t.Fatal("empty embed fragment should omit responsive wrapper and iframe")
	}
}

func TestEmbedIntSizeAndMediaSourceRef(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/target/index.md": "+++\ntitle = \"Target\"\n+++\n",
		"content/_index/e_int.md": "+++\nfragment = \"embed\"\nweight = 10\nsize = 100\nmedia_source_ref = \"target/index.md\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "embed-int/index.html")
	testkit.AssertNoBadArtifacts(t, html, "embed-int/index.html")
	dom := testkit.ParseHTML(html)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "e_int"}, "#e_int")
	wrap := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "embed-responsive"}, "#e_int wrap")
	if !wrap.HasClass("w-100") || !wrap.HasClass("h-100") {
		t.Fatalf("expected w-100 h-100 for integer size=100, got %v", wrap.Classes())
	}
	iframe := testkit.MustFindOne(t, wrap, testkit.Query{Tag: "iframe"}, "#e_int iframe")
	if iframe.Attr("src") != "/target/" || !iframe.HasAttr("allowfullscreen") || strings.TrimSpace(iframe.Attr("title")) == "" {
		t.Fatalf("expected media_source_ref /target/ with title & allowfullscreen, got %+v", iframe.Attrs)
	}
}

func TestEmbedConsentFacadeAndOptOut(t *testing.T) {
	t.Parallel()

	t.Run("external_youtube_calendly_and_opt_out", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/yt.md": "+++\nfragment = \"embed\"\nweight = 10\ntitle = \"Video\"\n" +
				"media_source = \"https://www.youtube-nocookie.com/embed/abc\"\n+++\n",
			"content/_index/cal.md": "+++\nfragment = \"embed\"\nweight = 20\ntitle = \"Book\"\n" +
				"media = \"<div class=\\\"cal-widget\\\"></div>\"\n[consent]\n  provider = \"Calendly\"\n+++\n",
			"content/_index/ungated.md": "+++\nfragment = \"embed\"\nweight = 30\ntitle = \"Direct\"\n" +
				"media_source = \"https://vimeo.com/123\"\nconsent = false\n+++\n",
		})
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "embed-consent/index.html")
		dom := testkit.ParseHTML(html)
		testkit.AssertNoBodyNoscriptStyle(t, dom, "embed-consent/index.html")
		testkit.AssertUniqueIDs(t, dom, "embed-consent/index.html")

		if dom.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
			t.Fatal("inline-only embed page must stay Tier 0 (no global banner)")
		}

		ytSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "yt"}, "#yt")
		if ytSec.FindOne(testkit.Query{Tag: "iframe"}) != nil && strings.Contains(ytSec.FindOne(testkit.Query{Tag: "iframe"}).Attr("src"), "youtube-nocookie.com") {
			// Check whether it is actually inside <template> or outside!
			if !strings.Contains(html, "<template data-consent-template>") {
				t.Fatal("external YouTube iframe must be inside <template data-consent-template>")
			}
		}
		ytFacade := testkit.MustFindOne(t, ytSec, testkit.Query{Attrs: map[string]string{"data-consent-service": "youtube"}}, "yt facade")
		if !ytFacade.HasAttr("data-consent-facade") || !strings.Contains(ytFacade.Text(), "YouTube") {
			t.Fatalf("unexpected yt facade: %+v text=%q", ytFacade.Attrs, ytFacade.Text())
		}
		ytTpl := testkit.MustFindOne(t, ytFacade, testkit.Query{Tag: "template", HasAttrs: []string{"data-consent-template"}}, "yt template")
		ytIfr := testkit.MustFindOne(t, ytTpl, testkit.Query{Tag: "iframe"}, "yt template iframe")
		if ytIfr.Attr("src") != "https://www.youtube-nocookie.com/embed/abc" {
			t.Fatalf("unexpected template iframe src: %q", ytIfr.Attr("src"))
		}
		ytNS := testkit.MustFindOne(t, ytFacade, testkit.Query{Tag: "noscript"}, "yt noscript")
		if a := ytNS.FindOne(testkit.Query{Tag: "a"}); a == nil || a.Attr("href") != "https://www.youtube-nocookie.com/embed/abc" {
			t.Fatalf("expected direct external link in yt <noscript>, got %+v", ytNS)
		}

		calSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "cal"}, "#cal")
		calFacade := testkit.MustFindOne(t, calSec, testkit.Query{Attrs: map[string]string{"data-consent-service": "calendly"}}, "cal facade")
		if !strings.Contains(calFacade.Text(), "Calendly") {
			t.Fatalf("expected Calendly provider label in facade text: %q", calFacade.Text())
		}

		ungatedSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ungated"}, "#ungated")
		if ungatedSec.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
			t.Fatal("consent = false embed must not emit facade")
		}
		if ifr := ungatedSec.FindOne(testkit.Query{Tag: "iframe"}); ifr == nil || ifr.Attr("src") != "https://vimeo.com/123" {
			t.Fatalf("expected ungated vimeo iframe, got %+v", ifr)
		}
	})

	t.Run("disable_js_static_fallback_link", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\ndisable_js = true\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/yt.md":    "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/xyz\"\n+++\n",
		})
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "embed-nojs/index.html")
		dom := testkit.ParseHTML(html)
		if dom.FindOne(testkit.Query{Tag: "iframe"}) != nil {
			t.Fatal("disable_js=true external embed must not render live iframe")
		}
		staticCard := testkit.MustFindOne(t, dom, testkit.Query{HasAttrs: []string{"data-consent-facade-static"}}, "static facade")
		link := testkit.MustFindOne(t, staticCard, testkit.Query{Tag: "a"}, "static fallback link")
		if link.Attr("href") != "https://www.youtube.com/embed/xyz" {
			t.Fatalf("unexpected static fallback href: %q", link.Attr("href"))
		}
	})

	t.Run("custom_cmp_and_auto_gate_off_explicit_opt_in", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/yt.md":    "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/cmp\"\n+++\n",
		}, testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"custom\"\n[params.privacy.external]\n  script_attr = \"data-usercentrics\"\n  value_mode = \"service\"\n"))
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		testkit.MustFindOne(t, dom, testkit.Query{HasAttrs: []string{"data-consent-embed-slot"}}, "custom cmp embed slot")
		found := false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("type") == "text/plain" && s.Attr("data-usercentrics") == "youtube" && strings.Contains(s.Text(), "youtube.com/embed/cmp") {
				found = true
			}
		}
		if !found {
			t.Fatal("expected custom CMP gated script injecting YouTube embed")
		}

		optInPub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/yt.md":    "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/optin\"\nconsent = \"external\"\n+++\n",
		}, testkit.WithExtraConfig("\n[params.privacy]\n  auto_gate = \"off\"\n"))
		optInDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, optInPub, "index.html"))
		testkit.MustFindOne(t, optInDOM, testkit.Query{Attrs: map[string]string{"data-consent-service": "youtube"}}, "explicit opt-in facade with auto_gate=off")
		if optInDOM.FindOne(testkit.Query{ID: "syna-consent-dialog"}) == nil {
			t.Fatal("explicit consent=\"external\" with auto_gate=off must emit consent dialog & assets")
		}
	})
}
