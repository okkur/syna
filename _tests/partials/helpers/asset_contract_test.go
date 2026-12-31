package helpers

import (
	"fmt"
	stdhtml "html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

const assetPreviewProbeTemplate = `{{- $self := . -}}
{{- $bg := .self.Store.Get "bg" -}}
{{- partial "helpers/container.html" (dict "start" true "root" . "in_slot" .in_slot "bg" $bg "id" (.id | default .Name) "Params" .Params) -}}
  {{- if and (reflect.IsMap .Params.consent) (reflect.IsMap .Params.consent.preview) .Params.consent.preview.image -}}
    {{- $p_img := partial "helpers/image.html" (dict "root" $self "asset" .Params.consent.preview) -}}
    {{- if ne $p_img "" -}}
      <img class="consent-preview-img" src="{{ $p_img }}" alt="{{ partial "helpers/plain-text.html" .Params.consent.preview.text }}">
    {{- end -}}
  {{- end -}}
{{- partial "helpers/container.html" (dict "end" true "in_slot" .in_slot) -}}
`

var reCSSBgURL = regexp.MustCompile(`background-image:\s*url\(['"]?([^'")]+)['"]?\)`)

func resolveAgainst(t testing.TB, pageURL, rawRef string) string {
	t.Helper()
	if strings.HasPrefix(strings.ToLower(rawRef), "data:") {
		return rawRef
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		t.Fatalf("parse base URL %q: %v", pageURL, err)
	}
	ref, err := url.Parse(rawRef)
	if err != nil {
		t.Fatalf("parse ref URL %q: %v", rawRef, err)
	}
	return base.ResolveReference(ref).String()
}

func extractBgImageRaw(t testing.TB, node *testkit.HTMLNode, label string) string {
	t.Helper()
	for _, el := range node.FindAll(testkit.Query{HasAttrs: []string{"style"}}) {
		style := stdhtml.UnescapeString(el.Attr("style"))
		if m := reCSSBgURL.FindStringSubmatch(style); len(m) == 2 {
			return m[1]
		}
	}
	t.Fatalf("%s missing background-image: url(...) style", label)
	return ""
}

func TestAssetObjectKeyParity(t *testing.T) {
	t.Parallel()

	t.Run("FallthroughPrecedenceAndURLForms", func(t *testing.T) {
		t.Parallel()

		const (
			altMD    = "**Bold** [Link](https://example.test)"
			wantAlt  = "Bold Link"
			dataURI  = "data:image/gif;base64,R0lGODlhAQABAAAAACw="
			extURL   = "https://cdn.example.org/pic.png"
			protoURL = "//cdn.example.org/pic.png"
			rootRel  = "/media/pic.png"
		)

		files := map[string]string{
			"layouts/partials/fragments/asset-preview-probe.html": assetPreviewProbeTemplate,
			"content/_index.md":                                   "+++\ntitle = \"Home\"\n+++\n",
			"content/_global/index.md":                            "+++\nheadless = true\n+++\n",
			"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
				"[asset]\n  image = \"static-only.png\"\n  text = \"" + altMD + "\"\n" +
				"[background_asset]\n  image = \"static-only.png\"\n+++\n",
			"content/prec/index.md": "+++\ntitle = \"Prec\"\n+++\n",
			// Fragment-local override: each fragment directory holds its own shared.png beating page-local and static.
			"content/prec/frag_content/index.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FragContent\"\n" +
				"[asset]\n  image = \"shared.png\"\n  text = \"" + altMD + "\"\n" +
				"[background_asset]\n  image = \"shared.png\"\n+++\nBody\n",
			"content/prec/frag_hero/index.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"FragHero\"\n" +
				"[background_asset]\n  image = \"shared.png\"\n+++\n",
			"content/prec/frag_preview/index.md": "+++\nfragment = \"asset-preview-probe\"\nweight = 30\n" +
				"[consent.preview]\n  image = \"shared.png\"\n  text = \"" + altMD + "\"\n+++\n",
		}
		binFiles := map[string][]byte{
			"content/prec/frag_content/shared.png": testkit.PNG1x1,
			"content/prec/frag_hero/shared.png":    testkit.PNG1x1,
			"content/prec/frag_preview/shared.png": testkit.PNG1x1,
			"content/prec/shared.png":              testkit.PNG1x1,
			"content/prec/page-only.png":           testkit.PNG1x1,
			"content/_global/global-only.png":      testkit.PNG1x1,
			"assets/images/asset-only.png":         testkit.PNG1x1,
			"static/images/shared.png":             testkit.PNG1x1,
			"static/images/static-only.png":        testkit.PNG1x1,
		}

		cases := []struct {
			slug     string
			image    string
			wantURL  string
			selfHost string
		}{
			{"page", "page-only.png", "https://example.test/sub/prec/page-only.png", ""},
			{"global", "global-only.png", "https://example.test/sub/_global/global-only.png", ""},
			{"assets", "asset-only.png", "https://example.test/sub/images/asset-only.png", ""},
			{"static", "static-only.png", "https://example.test/sub/images/static-only.png", ""},
			{"ext", extURL, extURL, "  self_host = false\n"},
			{"proto", protoURL, "https://cdn.example.org/pic.png", "  self_host = false\n"},
			{"rootrel", rootRel, "https://example.test/sub/media/pic.png", ""},
		}
		weight := 40
		for _, tc := range cases {
			body := fmt.Sprintf("  image = %q\n  text = %q\n%s", tc.image, altMD, tc.selfHost)
			files[fmt.Sprintf("content/prec/c_%s.md", tc.slug)] = fmt.Sprintf(
				"+++\nfragment = \"content\"\nweight = %d\ntitle = \"C %s\"\n[asset]\n%s[background_asset]\n%s+++\nBody\n",
				weight, tc.slug, body, body,
			)
			files[fmt.Sprintf("content/prec/h_%s.md", tc.slug)] = fmt.Sprintf(
				"+++\nfragment = \"hero\"\nweight = %d\ntitle = \"H %s\"\n[background_asset]\n%s+++\n",
				weight+1, tc.slug, body,
			)
			files[fmt.Sprintf("content/prec/p_%s.md", tc.slug)] = fmt.Sprintf(
				"+++\nfragment = \"asset-preview-probe\"\nweight = %d\n[consent.preview]\n%s+++\n",
				weight+2, body,
			)
			weight += 10
		}

		pub := testkit.BuildSite(t, files,
			testkit.WithBaseURL("https://example.test/sub/"),
			testkit.WithBinaryFiles(binFiles),
			testkit.WithExpectedWarnings(regexp.MustCompile(`loaded directly from a third-party host`)),
		)

		precHTML := testkit.ReadPublicFile(t, pub, "prec/index.html")
		testkit.AssertBalancedHTML(t, precHTML, "prec/index.html")
		testkit.AssertNoBadArtifacts(t, precHTML, "prec/index.html")
		dom := testkit.ParseHTML(precHTML)
		const pageURL = "https://example.test/sub/prec/"

		// Fragment-local override beats page-local and static across all keys.
		fc := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "frag_content"}, "#frag_content")
		fcImg := testkit.MustFindOne(t, fc, testkit.Query{Tag: "img"}, "#frag_content img")
		if got := resolveAgainst(t, pageURL, fcImg.Attr("src")); got != "https://example.test/sub/prec/frag_content/shared.png" || fcImg.Attr("alt") != wantAlt {
			t.Fatalf("frag_content [asset]: url=%q alt=%q", got, fcImg.Attr("alt"))
		}
		if got := resolveAgainst(t, pageURL, extractBgImageRaw(t, fc, "#frag_content bg")); got != "https://example.test/sub/prec/frag_content/shared.png" {
			t.Fatalf("frag_content [background_asset]: url=%q", got)
		}
		fh := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "frag_hero"}, "#frag_hero")
		if got := resolveAgainst(t, pageURL, extractBgImageRaw(t, fh, "#frag_hero bg")); got != "https://example.test/sub/prec/frag_hero/shared.png" {
			t.Fatalf("frag_hero [background_asset]: url=%q", got)
		}
		fp := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "frag_preview"}, "#frag_preview")
		fpImg := testkit.MustFindOne(t, fp, testkit.Query{Tag: "img", Class: "consent-preview-img"}, "#frag_preview img")
		if got := resolveAgainst(t, pageURL, fpImg.Attr("src")); got != "https://example.test/sub/prec/frag_preview/shared.png" || fpImg.Attr("alt") != wantAlt {
			t.Fatalf("frag_preview [consent.preview]: url=%q alt=%q", got, fpImg.Attr("alt"))
		}

		// Remaining 7 inputs must resolve identically across [asset], [background_asset] (content & hero), and [consent.preview].
		for _, tc := range cases {
			cSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "c_" + tc.slug}, "#c_"+tc.slug)
			cImg := testkit.MustFindOne(t, cSec, testkit.Query{Tag: "img"}, "#c_"+tc.slug+" img")
			cBgRaw := extractBgImageRaw(t, cSec, "#c_"+tc.slug+" bg")

			hSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "h_" + tc.slug}, "#h_"+tc.slug)
			hBgRaw := extractBgImageRaw(t, hSec, "#h_"+tc.slug+" bg")

			pSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "p_" + tc.slug}, "#p_"+tc.slug)
			pImg := testkit.MustFindOne(t, pSec, testkit.Query{Tag: "img", Class: "consent-preview-img"}, "#p_"+tc.slug+" img")

			got := map[string]string{
				"content.asset":            resolveAgainst(t, pageURL, cImg.Attr("src")),
				"content.background_asset": resolveAgainst(t, pageURL, cBgRaw),
				"hero.background_asset":    resolveAgainst(t, pageURL, hBgRaw),
				"consent.preview":          resolveAgainst(t, pageURL, pImg.Attr("src")),
			}
			for slot, u := range got {
				if u != tc.wantURL {
					t.Errorf("%s (%s): got %q, want %q", tc.slug, slot, u, tc.wantURL)
				}
			}
			if cImg.Attr("alt") != wantAlt || pImg.Attr("alt") != wantAlt {
				t.Errorf("%s alt mismatch: content.asset=%q consent.preview=%q want=%q", tc.slug, cImg.Attr("alt"), pImg.Attr("alt"), wantAlt)
			}
			if tc.slug == "proto" {
				for slot, raw := range map[string]string{
					"content.asset":            cImg.Attr("src"),
					"content.background_asset": cBgRaw,
					"hero.background_asset":    hBgRaw,
					"consent.preview":          pImg.Attr("src"),
				} {
					if raw != protoURL {
						t.Errorf("proto (%s) raw URL = %q, want %q", slot, raw, protoURL)
					}
				}
			}
		}

		// 404 keeps identical root-relative URLs for [asset] and [background_asset].
		errHTML := testkit.ReadPublicFile(t, pub, "404.html")
		testkit.AssertBalancedHTML(t, errHTML, "404.html")
		errSec := testkit.MustFindOne(t, testkit.ParseHTML(errHTML), testkit.Query{Tag: "section", ID: "404"}, "#404")
		errImg := testkit.MustFindOne(t, errSec, testkit.Query{Tag: "img"}, "#404 img")
		errBgRaw := extractBgImageRaw(t, errSec, "#404 bg")
		const want404 = "/sub/images/static-only.png"
		if errImg.Attr("src") != want404 || errBgRaw != want404 || errImg.Attr("alt") != wantAlt {
			t.Fatalf("404 parity mismatch: img=%q bg=%q alt=%q want=%q/%q", errImg.Attr("src"), errBgRaw, errImg.Attr("alt"), want404, wantAlt)
		}

		// data: URIs are filtered by Go html/template in <img src>, so verify helper-level parity directly.
		dataPub := testkit.BuildSite(t, map[string]string{
			"content/_index.md": fmt.Sprintf(
				"+++\ntitle = \"DataURI\"\n[asset]\n  image = %q\n[background_asset]\n  image = %q\n[consent.preview]\n  image = %q\n+++\n",
				dataURI, dataURI, dataURI,
			),
			"layouts/index.html": `{{- $ctx := dict "page" . "Site" .Site "page_scratch" .Store -}}` +
				`asset={{ partial "helpers/image.html" (dict "root" $ctx "asset" .Params.asset) }}|` +
				`bg={{ (partial "helpers/background-asset.html" (dict "Params" .Params "root" $ctx)).url }}|` +
				`preview={{ partial "helpers/image.html" (dict "root" $ctx "asset" .Params.consent.preview) }}|`,
		})
		dataGot := testkit.ParseKeyValuePipes(t, testkit.ReadPublicFile(t, dataPub, "index.html"))
		for _, slot := range []string{"asset", "bg", "preview"} {
			if dataGot[slot] != dataURI {
				t.Errorf("data URI (%s): got %q, want %q", slot, dataGot[slot], dataURI)
			}
		}
	})

	t.Run("MultilingualDefaultLanguageFallback", func(t *testing.T) {
		t.Parallel()

		langCfg := "\n[languages]\n" +
			"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
			"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"
		pub := testkit.BuildSite(t, map[string]string{
			"layouts/partials/fragments/asset-preview-probe.html": assetPreviewProbeTemplate,
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index.de.md":     "+++\ntitle = \"Start\"\n+++\n",
			"content/guide/index.md":   "+++\ntitle = \"Guide\"\n+++\n",
			"content/guide/index.de.md": "+++\ntitle = \"Anleitung\"\n+++\n",
			"content/guide/c.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"C\"\n" +
				"[asset]\n  image = \"ml.png\"\n  text = \"ML Alt\"\n" +
				"[background_asset]\n  image = \"ml.png\"\n+++\nBody\n",
			"content/guide/h.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"H\"\n" +
				"[background_asset]\n  image = \"ml.png\"\n+++\n",
			"content/guide/p.md": "+++\nfragment = \"asset-preview-probe\"\nweight = 30\n" +
				"[consent.preview]\n  image = \"ml.png\"\n  text = \"ML Alt\"\n+++\n",
		}, testkit.WithExtraConfig(langCfg), testkit.WithBinaryFiles(map[string][]byte{
			"content/guide/ml.png": testkit.PNG1x1,
		}))

		deHTML := testkit.ReadPublicFile(t, pub, "de/guide/index.html")
		testkit.AssertBalancedHTML(t, deHTML, "de/guide/index.html")
		dom := testkit.ParseHTML(deHTML)
		const pageURL = "https://example.test/de/guide/"
		const wantURL = "https://example.test/guide/ml.png"

		cSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "c"}, "#c")
		hSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "h"}, "#h")
		pSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "p"}, "#p")

		got := map[string]string{
			"content.asset":            resolveAgainst(t, pageURL, testkit.MustFindOne(t, cSec, testkit.Query{Tag: "img"}, "#c img").Attr("src")),
			"content.background_asset": resolveAgainst(t, pageURL, extractBgImageRaw(t, cSec, "#c bg")),
			"hero.background_asset":    resolveAgainst(t, pageURL, extractBgImageRaw(t, hSec, "#h bg")),
			"consent.preview":          resolveAgainst(t, pageURL, testkit.MustFindOne(t, pSec, testkit.Query{Tag: "img", Class: "consent-preview-img"}, "#p img").Attr("src")),
		}
		for slot, u := range got {
			if u != wantURL {
				t.Errorf("de/guide (%s): got %q, want %q", slot, u, wantURL)
			}
		}
	})

	t.Run("SubitemAssetAndBackgroundAssetParityAndCoexistence", func(t *testing.T) {
		t.Parallel()

		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/portfolio.md":   "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"Port\"\n+++\n",
			"content/_index/portfolio/only_fg.md": "+++\nweight = 10\ntitle = \"FG\"\n" +
				"[asset]\n  image = \"pic.png\"\n  text = \"**Bold** [Link](https://example.test)\"\n+++\n",
			"content/_index/portfolio/only_bg.md": "+++\nweight = 20\ntitle = \"BG\"\n" +
				"[background_asset]\n  image = \"pic.png\"\n  text = \"**Bold** [Link](https://example.test)\"\n+++\n",
			"content/_index/portfolio/both.md": "+++\nweight = 30\ntitle = \"Both\"\n" +
				"[asset]\n  image = \"fg.png\"\n  text = \"FG **Alt**\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n  text = \"BG **Alt**\"\n+++\n",
			"content/_index/coexist_content.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"CC\"\n" +
				"[asset]\n  image = \"fg.png\"\n  text = \"Content FG\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n+++\nBody\n",
			"content/_index/coexist_hero.md": "+++\nfragment = \"hero\"\nweight = 30\ntitle = \"CH\"\n" +
				"[asset]\n  image = \"fg.png\"\n  text = \"Hero FG\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{
			"content/_index/pic.png": testkit.PNG1x1,
			"content/_index/fg.png":  testkit.PNG1x1,
			"content/_index/bg.png":  testkit.PNG1x1,
		}))

		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		items := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "portfolio"}, "#portfolio").
			FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
		if len(items) != 3 {
			t.Fatalf("expected 3 portfolio items, got %d", len(items))
		}

		fgImg := testkit.MustFindOne(t, items[0], testkit.Query{Tag: "img", Class: "portfolio-image"}, "only_fg img")
		bgImg := testkit.MustFindOne(t, items[1], testkit.Query{Tag: "img", Class: "portfolio-background"}, "only_bg img")
		if !strings.Contains(fgImg.Attr("src"), "_hu_") || fgImg.Attr("src") != bgImg.Attr("src") {
			t.Fatalf("portfolio [asset] and [background_asset] must produce identical resized src: fg=%q bg=%q", fgImg.Attr("src"), bgImg.Attr("src"))
		}
		if fgImg.Attr("alt") != "Bold Link" || bgImg.Attr("alt") != "Bold Link" {
			t.Fatalf("portfolio alt mismatch: fg=%q bg=%q want=\"Bold Link\"", fgImg.Attr("alt"), bgImg.Attr("alt"))
		}

		bothFG := testkit.MustFindOne(t, items[2], testkit.Query{Tag: "img", Class: "portfolio-image"}, "both fg")
		bothBG := testkit.MustFindOne(t, items[2], testkit.Query{Tag: "img", Class: "portfolio-background"}, "both bg")
		if !strings.Contains(bothFG.Attr("src"), "fg") || bothFG.Attr("alt") != "FG Alt" ||
			!strings.Contains(bothBG.Attr("src"), "bg") || bothBG.Attr("alt") != "BG Alt" {
			t.Fatalf("portfolio coexistence mismatch: fg=%+v bg=%+v", bothFG.Attrs, bothBG.Attrs)
		}

		cc := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "coexist_content"}, "#coexist_content")
		ccImg := testkit.MustFindOne(t, cc, testkit.Query{Tag: "img"}, "#coexist_content img")
		ccBg := extractBgImageRaw(t, cc, "#coexist_content bg")
		if !strings.Contains(ccImg.Attr("src"), "fg.png") || ccImg.Attr("alt") != "Content FG" || !strings.Contains(ccBg, "bg.png") {
			t.Fatalf("content coexistence mismatch: img=%+v bg=%q", ccImg.Attrs, ccBg)
		}

		ch := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "coexist_hero"}, "#coexist_hero")
		chImg := testkit.MustFindOne(t, ch, testkit.Query{Tag: "img", Class: "hero-image"}, "#coexist_hero img")
		chBg := extractBgImageRaw(t, ch, "#coexist_hero bg")
		if !strings.Contains(chImg.Attr("src"), "fg.png") || chImg.Attr("alt") != "Hero FG" || !strings.Contains(chBg, "bg.png") {
			t.Fatalf("hero coexistence mismatch: img=%+v bg=%q", chImg.Attrs, chBg)
		}
	})

	t.Run("MalformedAndNonMapValuesGuardedIdentically", func(t *testing.T) {
		t.Parallel()

		badShapes := []struct {
			name string
			toml string
		}{
			{"bool_false", "false"},
			{"bare_string", `"bare.png"`},
			{"int", "42"},
			{"slice", `["a"]`},
			{"empty_map", `{}`},
			{"empty_image", `{ image = "" }`},
		}

		files := map[string]string{
			"layouts/partials/fragments/asset-preview-probe.html": assetPreviewProbeTemplate,
			"static/images/logo.svg":                              testkit.SVGSample,
			"content/_index.md":                                   "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":                             "+++\nheadless = true\n+++\n",
			"content/_index/port.md":                              "+++\nfragment = \"portfolio\"\nweight = 5\n+++\n",
			"content/_global/index.md":                            "+++\nheadless = true\n+++\n",
			"content/_global/404.md":                              "+++\nfragment = \"404\"\nweight = 10\nasset = false\nbackground_asset = \"bare.png\"\n+++\n",
		}
		w := 10
		for _, s := range badShapes {
			files["content/_index/c_"+s.name+".md"] = fmt.Sprintf(
				"+++\nfragment = \"content\"\nweight = %d\ntitle = \"C %s\"\nasset = %s\nbackground_asset = %s\n+++\nBody\n",
				w, s.name, s.toml, s.toml,
			)
			files["content/_index/h_"+s.name+".md"] = fmt.Sprintf(
				"+++\nfragment = \"hero\"\nweight = %d\ntitle = \"H %s\"\nasset = %s\nbackground_asset = %s\n+++\n",
				w+1, s.name, s.toml, s.toml,
			)
			files["content/_index/p_"+s.name+".md"] = fmt.Sprintf(
				"+++\nfragment = \"asset-preview-probe\"\nweight = %d\n[consent]\n  preview = %s\n+++\n",
				w+2, s.toml,
			)
			files["content/_index/port/"+s.name+".md"] = fmt.Sprintf(
				"+++\nweight = %d\ntitle = \"P %s\"\nasset = %s\nbackground_asset = %s\n+++\n",
				w, s.name, s.toml, s.toml,
			)
			w += 10
		}

		pub := testkit.BuildSite(t, files)
		for _, rel := range []string{"index.html", "404.html"} {
			html := testkit.ReadPublicFile(t, pub, rel)
			testkit.AssertBalancedHTML(t, html, rel)
			testkit.AssertNoBadArtifacts(t, html, rel)
			for _, bad := range []string{`src="/images/"`, `src=""`, `url('')`, "bare.png"} {
				if strings.Contains(html, bad) {
					t.Errorf("%s leaked malformed asset artifact %q", rel, bad)
				}
			}
			dom := testkit.ParseHTML(html)
			if imgs := dom.FindAll(testkit.Query{Tag: "img"}); len(imgs) != 0 {
				t.Errorf("%s expected 0 <img> elements for malformed assets, got %d", rel, len(imgs))
			}
			if bgs := dom.FindAll(testkit.Query{Class: "fragment-bg-image"}); len(bgs) != 0 {
				t.Errorf("%s expected 0 .fragment-bg-image wrappers for malformed assets, got %d", rel, len(bgs))
			}
		}

		// Also verify whitespace-only image strings directly against both helpers.
		directPub := testkit.BuildSite(t, map[string]string{
			"content/_index.md": "+++\ntitle = \"Direct\"\n+++\n",
			"layouts/index.html": `img={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "   ")) }}|` +
				`bg={{ (partial "helpers/background-asset.html" (dict "Params" (dict "background_asset" (dict "image" "   ")) "root" (dict "page" . "Site" .Site "page_scratch" .Store))).active }}|`,
		})
		got := testkit.ParseKeyValuePipes(t, testkit.ReadPublicFile(t, directPub, "index.html"))
		if got["img"] != "" || got["bg"] != "false" {
			t.Fatalf("whitespace-only image guards diverged: got=%v want img=\"\" bg=\"false\"", got)
		}
	})
}

func TestAllAssetConsumersRegisteredInContract(t *testing.T) {
	t.Parallel()

	imgFrags := testkit.DiscoverFragmentsMatching(t, "helpers/image.html")
	wantImgFrags := []string{"404", "author", "carousel", "content", "footer", "hero", "item", "items", "member", "nav", "portfolio"}
	if !slices.Equal(imgFrags, wantImgFrags) {
		t.Fatalf("fragments calling helpers/image.html changed!\ndiscovered: %v\ncovered:    %v\nRegister new asset consumers (e.g. embed with [consent.preview]) in asset_contract_test.go and verify key-parity.", imgFrags, wantImgFrags)
	}

	bgFrags := testkit.DiscoverFragmentsMatching(t, "helpers/background-asset.html")
	wantBgFrags := []string{"404", "hero", "portfolio"}
	if !slices.Equal(bgFrags, wantBgFrags) {
		t.Fatalf("fragments calling helpers/background-asset.html changed!\ndiscovered: %v\ncovered:    %v\nRegister new background_asset consumers in asset_contract_test.go and verify key-parity.", bgFrags, wantBgFrags)
	}

	files := map[string]string{
		"content/_index.md":        "+++\ntitle = \"Contract\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md":   "+++\nfragment = \"404\"\nweight = 10\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/hero.md":   "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"H\"\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"C\"\n[asset]\n  image = \"contract.png\"\n+++\nBody\n",
		"content/_index/item.md":   "+++\nfragment = \"item\"\nweight = 30\ntitle = \"I\"\n[asset]\n  image = \"contract.png\"\n+++\nBody\n",
		"content/_index/author.md": "+++\nfragment = \"author\"\nweight = 40\nname = \"A\"\n[asset]\n  image = \"contract.png\"\n+++\nBio\n",
		"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 50\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/member.md": "+++\nfragment = \"member\"\nweight = 60\ntitle = \"M\"\n+++\n",
		"content/_index/member/m1.md": "+++\nweight = 10\ntitle = \"Member One\"\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/items.md":  "+++\nfragment = \"items\"\nweight = 70\n+++\n",
		"content/_index/items/i1.md": "+++\nweight = 10\ntitle = \"It1\"\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/carousel.md": "+++\nfragment = \"carousel\"\nweight = 80\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"S1\"\n[asset]\n  image = \"contract.png\"\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 90\n+++\n",
		"content/_index/portfolio/p1.md": "+++\nweight = 10\ntitle = \"P1\"\n[asset]\n  image = \"contract.png\"\n+++\n",
	}
	pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/contract.png": testkit.PNG1x1,
	}))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	for _, frag := range wantImgFrags {
		if frag == "404" {
			errDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
			sec := testkit.MustFindOne(t, errDOM, testkit.Query{Tag: "section", ID: "404"}, "#404")
			img := testkit.MustFindOne(t, sec, testkit.Query{Tag: "img"}, "#404 img")
			if !strings.Contains(img.Attr("src"), "contract.png") {
				t.Errorf("404 [asset] src = %q, expected contract.png", img.Attr("src"))
			}
			continue
		}
		sec := testkit.MustFindOne(t, homeDOM, testkit.Query{ID: frag}, "#"+frag)
		img := testkit.MustFindOne(t, sec, testkit.Query{Tag: "img"}, "#"+frag+" img")
		if !strings.Contains(img.Attr("src"), "contract.png") {
			t.Errorf("%s [asset] src = %q, expected contract.png", frag, img.Attr("src"))
		}
	}
}
