package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestImageHelperSVGResizeSubpathAndOGImage(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/body.md":        "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Body\"\n[asset]\n  image = \"hero.png\"\n+++\nHi\n",
		"content/_index/port.md":        "+++\nfragment = \"portfolio\"\nweight = 20\n+++\n",
		"content/_index/port/svgitem.md": "+++\nweight = 10\ntitle = \"SVG\"\n[asset]\n  image = \"vec.svg\"\n+++\n",
		"content/_index/fallback.md":    "+++\nfragment = \"content\"\nweight = 30\n[asset]\n  image = \"static-logo.png\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"), testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/hero.png":       testkit.PNG1x1,
		"content/_index/port/vec.svg":   []byte(testkit.SVGSample),
		"static/images/static-logo.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "image-helper/index.html")
	dom := testkit.ParseHTML(html)

	// (a) SVG with resize stays .svg without Hugo raster processing _hu_
	svgImg := dom.FindOne(testkit.Query{Tag: "section", ID: "port"}).FindOne(testkit.Query{Tag: "img"})
	if svgImg == nil || !strings.HasSuffix(svgImg.Attr("src"), ".svg") || strings.Contains(svgImg.Attr("src"), "_hu_") {
		t.Fatalf("expected unprocessed .svg src for portfolio SVG asset, got %+v", svgImg)
	}

	// (b) Static image fallback under subpath baseURL
	fbImg := dom.FindOne(testkit.Query{Tag: "section", ID: "fallback"}).FindOne(testkit.Query{Tag: "img"})
	if fbImg == nil || fbImg.Attr("src") != "/sub/images/static-logo.png" {
		t.Fatalf("expected /sub/images/static-logo.png, got %+v", fbImg)
	}

	// (c) og:image is absolute URL including subpath baseURL
	ogImg := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:image"}})
	if ogImg == nil || !strings.HasPrefix(ogImg.Attr("content"), "https://example.test/sub/") {
		t.Fatalf("expected absolute og:image under https://example.test/sub/, got %+v", ogImg)
	}
}

func TestImageHelperExternalAndRootRelativeURLs(t *testing.T) {
	t.Parallel()

	tpl := `ext={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "https://cdn.example.org/pic.png")) }}|` +
		`proto={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "//cdn.example.org/pic.png")) }}|` +
		`data={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "data:image/gif;base64,R0lGODlhAQABAAAAACw=")) }}|` +
		`rootrel={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "/media/pic.png")) }}|`
	pub := testkit.BuildSite(t, map[string]string{
		"layouts/index.html": tpl,
		"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"))

	got := testkit.ReadPublicFile(t, pub, "index.html")
	for _, want := range []string{
		"ext=https://cdn.example.org/pic.png|",
		"proto=//cdn.example.org/pic.png|",
		"data=data:image/gif;base64,R0lGODlhAQABAAAAACw=|",
		"rootrel=/sub/media/pic.png|",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}
