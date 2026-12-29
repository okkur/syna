package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestImageHelperSVGResizeSubpathAndOGImage(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/body.md":            "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Body\"\n[asset]\n  image = \"hero.png\"\n+++\nHi\n",
		"content/_index/port.md":            "+++\nfragment = \"portfolio\"\nweight = 20\n+++\n",
		"content/_index/port/svgitem.md":    "+++\nweight = 10\ntitle = \"SVG\"\n[asset]\n  image = \"vec.svg\"\n+++\n",
		"content/_index/port/rasteritem.md": "+++\nweight = 20\ntitle = \"Raster\"\n[asset]\n  image = \"photo.png\"\n+++\n",
		"content/_index/fallback.md":        "+++\nfragment = \"content\"\nweight = 30\n[asset]\n  image = \"static-logo.png\"\n+++\n",
		"content/prec/index.md":             "+++\ntitle = \"Precedence\"\n+++\n",
		"content/prec/c1/index.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FragDir\"\n[asset]\n  image = \"shared.png\"\n+++\n",
		"content/prec/c2.md":                "+++\nfragment = \"content\"\nweight = 20\ntitle = \"PageDir\"\n[asset]\n  image = \"shared.png\"\n+++\n",
		"content/prec/c3.md":                "+++\nfragment = \"content\"\nweight = 30\ntitle = \"StaticDir\"\n[asset]\n  image = \"only-static.png\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"), testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/hero.png":       testkit.PNG1x1,
		"content/_index/port/vec.svg":   []byte(testkit.SVGSample),
		"content/_index/port/photo.png": testkit.PNG1x1,
		"static/images/static-logo.png": testkit.PNG1x1,
		"content/prec/c1/shared.png":    testkit.PNG1x1,
		"content/prec/shared.png":       testkit.PNG1x1,
		"static/images/shared.png":      testkit.PNG1x1,
		"static/images/only-static.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "image-helper/index.html")
	dom := testkit.ParseHTML(html)

	// (a) SVG stays .svg without _hu_, while raster PNG in portfolio gets resized with _hu_
	portSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "port"}, "#port")
	portImgs := portSec.FindAll(testkit.Query{Tag: "img"})
	if len(portImgs) != 2 {
		t.Fatalf("expected 2 portfolio images (svg + raster), got %d", len(portImgs))
	}
	if !strings.HasSuffix(portImgs[0].Attr("src"), ".svg") || strings.Contains(portImgs[0].Attr("src"), "_hu_") {
		t.Fatalf("expected unprocessed .svg src for portfolio SVG asset, got %q", portImgs[0].Attr("src"))
	}
	if !strings.Contains(portImgs[1].Attr("src"), "_hu_") || !strings.HasSuffix(portImgs[1].Attr("src"), ".png") {
		t.Fatalf("expected Hugo-resized raster PNG (_hu_) for portfolio raster asset, got %q", portImgs[1].Attr("src"))
	}

	// (b) Static image fallback under subpath baseURL
	fbImg := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "fallback"}, "#fallback"), testkit.Query{Tag: "img"}, "#fallback img")
	if fbImg.Attr("src") != "/sub/images/static-logo.png" {
		t.Fatalf("expected /sub/images/static-logo.png, got %q", fbImg.Attr("src"))
	}

	// (c) og:image is exact absolute URL including subpath baseURL and co-located hero.png
	ogImg := testkit.MustFindOne(t, dom, testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:image"}}, "og:image")
	if ogImg.Attr("content") != "https://example.test/sub/_index/hero.png" {
		t.Fatalf("og:image = %q, want https://example.test/sub/_index/hero.png", ogImg.Attr("content"))
	}

	// (d) Resolution precedence: fragment-local > page-local > static/images/
	precDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "prec/index.html"))
	c1Src := testkit.MustFindOne(t, testkit.MustFindOne(t, precDOM, testkit.Query{Tag: "section", ID: "c1"}, "#c1"), testkit.Query{Tag: "img"}, "#c1 img").Attr("src")
	if c1Src != "/sub/prec/c1/shared.png" {
		t.Fatalf("#c1 fragment-dir image = %q, want /sub/prec/c1/shared.png", c1Src)
	}
	c2Src := testkit.MustFindOne(t, testkit.MustFindOne(t, precDOM, testkit.Query{Tag: "section", ID: "c2"}, "#c2"), testkit.Query{Tag: "img"}, "#c2 img").Attr("src")
	if c2Src != "/sub/prec/shared.png" {
		t.Fatalf("#c2 page-dir image = %q, want /sub/prec/shared.png", c2Src)
	}
	c3Src := testkit.MustFindOne(t, testkit.MustFindOne(t, precDOM, testkit.Query{Tag: "section", ID: "c3"}, "#c3"), testkit.Query{Tag: "img"}, "#c3 img").Attr("src")
	if c3Src != "/sub/images/only-static.png" {
		t.Fatalf("#c3 static fallback image = %q, want /sub/images/only-static.png", c3Src)
	}
}

func TestImageHelperExternalAndRootRelativeURLs(t *testing.T) {
	t.Parallel()

	tpl := `ext={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "https://cdn.example.org/pic.png")) }}|` +
		`proto={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "//cdn.example.org/pic.png")) }}|` +
		`data={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "data:image/gif;base64,R0lGODlhAQABAAAAACw=")) }}|` +
		`rootrel={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "/media/pic.png")) }}|` +
		`absstatic={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "logo.png") "absolute" true) }}|`
	pub := testkit.BuildSite(t, map[string]string{
		"layouts/index.html": tpl,
		"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"))

	got := testkit.ParseKeyValuePipes(t, testkit.ReadPublicFile(t, pub, "index.html"))
	want := map[string]string{
		"ext":       "https://cdn.example.org/pic.png",
		"proto":     "//cdn.example.org/pic.png",
		"data":      "data:image/gif;base64,R0lGODlhAQABAAAAACw=",
		"rootrel":   "/sub/media/pic.png",
		"absstatic": "https://example.test/sub/images/logo.png",
	}
	if len(got) != len(want) {
		t.Fatalf("parsed %d entries (%v), want %d", len(got), got, len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %q, want %q", k, got[k], w)
		}
	}
}
