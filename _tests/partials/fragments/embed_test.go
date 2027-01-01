package fragments

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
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
		}, testkit.WithExtraConfig("\nignoreLogs = [\"syna-external-media-fetch\"]\n"))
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
		}, testkit.WithExtraConfig("\nignoreLogs = [\"syna-external-media-fetch\"]\n"))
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
		}, testkit.WithExtraConfig("\nignoreLogs = [\"syna-external-media-fetch\"]\n[params.privacy]\n  provider = \"custom\"\n[params.privacy.external]\n  script_attr = \"data-usercentrics\"\n  value_mode = \"service\"\n"))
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
		}, testkit.WithExtraConfig("\nignoreLogs = [\"syna-external-media-fetch\"]\n[params.privacy]\n  auto_gate = \"off\"\n"))
		optInDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, optInPub, "index.html"))
		testkit.MustFindOne(t, optInDOM, testkit.Query{Attrs: map[string]string{"data-consent-service": "youtube"}}, "explicit opt-in facade with auto_gate=off")
		if optInDOM.FindOne(testkit.Query{ID: "syna-consent-dialog"}) == nil {
			t.Fatal("explicit consent=\"external\" with auto_gate=off must emit consent dialog & assets")
		}
	})
}

func TestEmbedConsentPreviewAndEnforce(t *testing.T) {
	t.Parallel()

	t.Run("local_preview_assets_and_disable_js", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/bundle_prev.md": "+++\nfragment = \"embed\"\nweight = 10\n" +
				"media_source = \"https://www.youtube.com/embed/lXpf4kIxygU\"\n" +
				"[consent.preview]\n  image = \"poster.png\"\n  text = \"Bundle **poster**\"\n+++\n",
			"content/_index/assets_prev.md": "+++\nfragment = \"embed\"\nweight = 20\n" +
				"media_source = \"https://vimeo.com/123456789\"\n" +
				"[consent.preview]\n  image = \"shared-poster.png\"\n  text = \"Shared poster\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{
			"content/_index/poster.png":       testkit.PNG1x1,
			"assets/images/shared-poster.png": testkit.PNG1x1,
		}))

		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		bundleSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "bundle_prev"}, "#bundle_prev")
		bundleFacade := testkit.MustFindOne(t, bundleSec, testkit.Query{Class: "syna-consent-facade--has-preview"}, "bundle preview facade")
		bundleImg := testkit.MustFindOne(t, bundleFacade, testkit.Query{Tag: "img", Class: "syna-consent-facade__preview"}, "bundle preview img")
		if bundleImg.Attr("src") != "/_index/poster.png" || bundleImg.Attr("alt") != "Bundle poster" {
			t.Fatalf("unexpected bundle preview img: %+v", bundleImg.Attrs)
		}

		assetsSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "assets_prev"}, "#assets_prev")
		assetsImg := testkit.MustFindOne(t, assetsSec, testkit.Query{Tag: "img", Class: "syna-consent-facade__preview"}, "assets preview img")
		if assetsImg.Attr("src") != "/images/shared-poster.png" || assetsImg.Attr("alt") != "Shared poster" {
			t.Fatalf("unexpected assets preview img: %+v", assetsImg.Attrs)
		}

		nojsPub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/prev.md": "+++\nfragment = \"embed\"\nweight = 10\n" +
				"media_source = \"https://www.youtube.com/embed/lXpf4kIxygU\"\n" +
				"[consent.preview]\n  image = \"poster.png\"\n  text = \"Static poster\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{
			"content/_index/poster.png": testkit.PNG1x1,
		}))
		nojsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, nojsPub, "index.html"))
		nojsCard := testkit.MustFindOne(t, nojsDOM, testkit.Query{HasAttrs: []string{"data-consent-facade-static"}}, "nojs static preview")
		if !nojsCard.HasClass("syna-consent-facade--has-preview") {
			t.Fatalf("expected static facade to carry syna-consent-facade--has-preview: %v", nojsCard.Classes())
		}
		nojsImg := testkit.MustFindOne(t, nojsCard, testkit.Query{Tag: "img", Class: "syna-consent-facade__preview"}, "nojs preview img")
		if nojsImg.Attr("src") != "/_index/poster.png" || nojsImg.Attr("alt") != "Static poster" {
			t.Fatalf("unexpected nojs preview img: %+v", nojsImg.Attrs)
		}
	})

	t.Run("external_preview_self_host_fail_and_never_leak", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/ok.png", "/ytimg/vi/lXpf4kIxygU/maxresdefault.jpg", "/ytimg/vimeo.png":
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(testkit.PNG1x1)
			case "/vimeo/oembed.json":
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"thumbnail_url":"http://%s/ytimg/vimeo.png"}`, r.Host)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer srv.Close()

		siteDir := testkit.NewSiteDir(t)
		themeRoot := testkit.RepoRoot()
		previewSrc, err := os.ReadFile(filepath.Join(themeRoot, "layouts", "partials", "helpers", "consent-preview.html"))
		if err != nil {
			t.Fatalf("read consent-preview.html: %v", err)
		}
		previewPatched := strings.ReplaceAll(string(previewSrc), "https://i.ytimg.com", srv.URL+"/ytimg")
		previewPatched = strings.ReplaceAll(previewPatched, "https://vimeo.com/api/oembed.json", srv.URL+"/vimeo/oembed.json")

		testkit.WriteSiteFiles(t, siteDir, map[string]string{
			"hugo.toml":                                    testkit.BaseConfig("\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n", "https://example.test/"),
			"layouts/partials/helpers/consent-preview.html": previewPatched,
			"content/_index.md":                            "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":                      "+++\nheadless = true\n+++\n",
			"content/_index/ext_ok.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\n"+
				"media_source = \"https://example.org/player\"\n"+
				"[consent.preview]\n  image = %q\n  text = \"Remote OK\"\n+++\n", srv.URL+"/ok.png"),
			"content/_index/ext_fail.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 20\n"+
				"media_source = \"https://example.org/player2\"\n"+
				"[consent.preview]\n  image = %q\n+++\n", srv.URL+"/missing.png"),
			"content/_index/ext_nosh.md": "+++\nfragment = \"embed\"\nweight = 30\n" +
				"media_source = \"https://example.org/player3\"\n" +
				"[consent.preview]\n  image = \"https://cdn.example.org/leak.png\"\n  self_host = false\n+++\n",
			"content/_index/yt_auto.md": "+++\nfragment = \"embed\"\nweight = 40\n" +
				"media_source = \"https://www.youtube.com/embed/lXpf4kIxygU\"\n+++\n",
			"content/_index/yt_fail.md": "+++\nfragment = \"embed\"\nweight = 50\n" +
				"media_source = \"https://www.youtube.com/embed/MISSING1234\"\n+++\n",
			"content/_index/vimeo_auto.md": "+++\nfragment = \"embed\"\nweight = 60\n" +
				"media_source = \"https://vimeo.com/123456789\"\n+++\n",
		}, nil)

		out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
			ExpectedWarnings: []*regexp.Regexp{
				regexp.MustCompile(`Failed to self-host external image`),
				regexp.MustCompile(`cannot be loaded directly inside a consent preview facade`),
				regexp.MustCompile(`Failed to self-host automatic YouTube preview thumbnail`),
			},
		})
		if err != nil {
			t.Fatalf("hugo build failed: %v\nout:\n%s", err, out)
		}

		rawHTML := testkit.ReadPublicFile(t, filepath.Join(siteDir, "public"), "index.html")
		dom := testkit.ParseHTML(rawHTML)

		extOKImg := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ext_ok"}, "#ext_ok"), testkit.Query{Tag: "img", Class: "syna-consent-facade__preview"}, "ext_ok img")
		if strings.Contains(extOKImg.Attr("src"), "127.0.0.1") || !strings.HasPrefix(extOKImg.Attr("src"), "/") {
			t.Fatalf("ext_ok img must be self-hosted locally, got %q", extOKImg.Attr("src"))
		}

		extFailSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ext_fail"}, "#ext_fail")
		if extFailSec.FindOne(testkit.Query{Tag: "img"}) != nil {
			t.Fatal("ext_fail must omit <img> when remote fetch fails")
		}

		extNoSHSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ext_nosh"}, "#ext_nosh")
		if extNoSHSec.FindOne(testkit.Query{Tag: "img"}) != nil || strings.Contains(rawHTML, "leak.png") {
			t.Fatal("ext_nosh must NEVER leak external preview URL inside consent facade")
		}

		ytAutoImg := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "yt_auto"}, "#yt_auto"), testkit.Query{Tag: "img", Class: "syna-consent-facade__preview"}, "yt_auto img")
		if strings.Contains(ytAutoImg.Attr("src"), "127.0.0.1") || !strings.HasPrefix(ytAutoImg.Attr("src"), "/") {
			t.Fatalf("yt_auto img must be self-hosted locally, got %q", ytAutoImg.Attr("src"))
		}

		ytFailSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "yt_fail"}, "#yt_fail")
		if ytFailSec.FindOne(testkit.Query{Tag: "img"}) != nil {
			t.Fatal("yt_fail must fall back to plain text facade when thumbnail fetch fails")
		}

		vimeoAutoImg := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "vimeo_auto"}, "#vimeo_auto"), testkit.Query{Tag: "img", Class: "syna-consent-facade__preview"}, "vimeo_auto img")
		if strings.Contains(vimeoAutoImg.Attr("src"), "127.0.0.1") || !strings.HasPrefix(vimeoAutoImg.Attr("src"), "/") {
			t.Fatalf("vimeo_auto img must be self-hosted locally, got %q", vimeoAutoImg.Attr("src"))
		}
	})

	t.Run("enforce_mode_gated_and_ungated", func(t *testing.T) {
		t.Parallel()
		gatedPub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gated.md": "+++\nfragment = \"embed\"\nweight = 10\n" +
				"media_source = \"https://www.youtube.com/embed/lXpf4kIxygU\"\n" +
				"[consent.preview]\n  enforce = true\n  image = \"poster.png\"\n+++\n",
			"content/_index/same.md": "+++\nfragment = \"embed\"\nweight = 20\n" +
				"media_source = \"/local-player/\"\n" +
				"[consent.preview]\n  enforce = true\n  image = \"poster.png\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"content/_index/poster.png": testkit.PNG1x1}))
		gatedDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, gatedPub, "index.html"))

		gatedSec := testkit.MustFindOne(t, gatedDOM, testkit.Query{Tag: "section", ID: "gated"}, "#gated")
		gatedFacade := testkit.MustFindOne(t, gatedSec, testkit.Query{HasAttrs: []string{"data-consent-enforce-preview"}}, "gated enforce facade")
		if gatedFacade.Attr("data-consent-enforce-preview") != "true" || gatedFacade.HasAttr("data-consent-preview-only") {
			t.Fatalf("unexpected gated enforce attrs: %+v", gatedFacade.Attrs)
		}
		testkit.MustFindOne(t, gatedFacade, testkit.Query{HasAttrs: []string{"data-consent-gate"}}, "consent gate")
		testkit.MustFindOne(t, gatedFacade, testkit.Query{HasAttrs: []string{"data-consent-enforced-play"}}, "enforced play")

		sameSec := testkit.MustFindOne(t, gatedDOM, testkit.Query{Tag: "section", ID: "same"}, "#same")
		sameFacade := testkit.MustFindOne(t, sameSec, testkit.Query{HasAttrs: []string{"data-consent-preview-only"}}, "same preview-only facade")
		testkit.MustFindOne(t, sameFacade, testkit.Query{HasAttrs: []string{"data-consent-load-once"}}, "load once button")

		// provider = "off" with enforce = true must emit NO banner, dialog, or manifest JSON, yet still include consent JS.
		offPub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/p.md": "+++\nfragment = \"embed\"\nweight = 10\n" +
				"media_source = \"/local-player/\"\n" +
				"[consent.preview]\n  enforce = true\n  image = \"poster.png\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"content/_index/poster.png": testkit.PNG1x1}),
			testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"off\"\n"))
		offHTML := testkit.ReadPublicFile(t, offPub, "index.html")
		offDOM := testkit.ParseHTML(offHTML)
		if offDOM.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil ||
			offDOM.FindOne(testkit.Query{ID: "syna-consent-dialog"}) != nil ||
			offDOM.FindOne(testkit.Query{ID: "syna-consent-manifest"}) != nil {
			t.Fatal("provider=off enforced preview page must not emit banner, dialog, or manifest")
		}
		testkit.MustFindOne(t, offDOM, testkit.Query{HasAttrs: []string{"data-consent-preview-only"}}, "provider=off preview-only facade")
		if !strings.Contains(offHTML, "consent") {
			t.Fatal("provider=off enforced preview page must include consent JS asset")
		}
	})

	t.Run("multi_url_and_unquoted_src_gating", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/multi.md": "+++\nfragment = \"embed\"\nweight = 10\ntitle = \"Multi\"\n" +
				"media = '<img src=\"/poster.png\" alt=\"\"><iframe id=\"live-yt\" src=\"https://www.youtube-nocookie.com/embed/abc\"></iframe>'\n" +
				"+++\n",
			"content/_index/unq.md": "+++\nfragment = \"embed\"\nweight = 20\ntitle = \"Unq\"\n" +
				"media = '<iframe id=\"live-vimeo\" src=https://player.vimeo.com/video/456></iframe>'\n" +
				"+++\n",
		}, testkit.WithExpectedWarnings(regexp.MustCompile(`Failed to self-host automatic Vimeo preview thumbnail`)))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "embed-multi-unq/index.html")
		dom := testkit.ParseHTML(html)

		ytFacade := testkit.MustFindOne(t, dom, testkit.Query{Attrs: map[string]string{"data-consent-service": "youtube"}}, "youtube facade")
		vimeoFacade := testkit.MustFindOne(t, dom, testkit.Query{Attrs: map[string]string{"data-consent-service": "vimeo"}}, "vimeo facade")
		ytTpl := testkit.MustFindOne(t, ytFacade, testkit.Query{Tag: "template", HasAttrs: []string{"data-consent-template"}}, "youtube template")
		vimeoTpl := testkit.MustFindOne(t, vimeoFacade, testkit.Query{Tag: "template", HasAttrs: []string{"data-consent-template"}}, "vimeo template")
		testkit.MustFindOne(t, ytTpl, testkit.Query{ID: "live-yt"}, "live-yt inside youtube template")
		testkit.MustFindOne(t, vimeoTpl, testkit.Query{ID: "live-vimeo"}, "live-vimeo inside vimeo template")
		outsideTemplates := regexp.MustCompile(`(?is)<template\b[^>]*>.*?</template>`).ReplaceAllString(html, "")
		if strings.Contains(outsideTemplates, `id="live-yt"`) || strings.Contains(outsideTemplates, `id="live-vimeo"`) {
			t.Fatal("multi-URL same-origin-first and unquoted external embed iframes leaked outside <template data-consent-template>")
		}
	})
}
