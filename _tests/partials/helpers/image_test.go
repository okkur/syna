package helpers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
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
		"content/_index/port/assetitem.md":  "+++\nweight = 30\ntitle = \"Asset\"\n[asset]\n  image = \"global-asset.png\"\n+++\n",
		"content/_index/fallback.md":        "+++\nfragment = \"content\"\nweight = 30\n[asset]\n  image = \"static-logo.png\"\n+++\n",
		"content/prec/index.md":             "+++\ntitle = \"Precedence\"\n+++\n",
		"content/prec/c1/index.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FragDir\"\n[asset]\n  image = \"shared.png\"\n+++\n",
		"content/prec/c2.md":                "+++\nfragment = \"content\"\nweight = 20\ntitle = \"PageDir\"\n[asset]\n  image = \"shared.png\"\n+++\n",
		"content/prec/c3.md":                "+++\nfragment = \"content\"\nweight = 30\ntitle = \"AssetsDir\"\n[asset]\n  image = \"only-asset.png\"\n+++\n",
		"content/prec/c4.md":                "+++\nfragment = \"content\"\nweight = 40\ntitle = \"StaticDir\"\n[asset]\n  image = \"only-static.png\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"), testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/hero.png":       testkit.PNG1x1,
		"content/_index/port/vec.svg":   []byte(testkit.SVGSample),
		"content/_index/port/photo.png": testkit.PNG1x1,
		"assets/images/global-asset.png": testkit.PNG1x1,
		"assets/images/only-asset.png":   testkit.PNG1x1,
		"assets/images/shared.png":       testkit.PNG1x1,
		"static/images/static-logo.png":  testkit.PNG1x1,
		"static/images/only-asset.png":   testkit.PNG1x1,
		"content/prec/c1/shared.png":     testkit.PNG1x1,
		"content/prec/shared.png":        testkit.PNG1x1,
		"static/images/shared.png":       testkit.PNG1x1,
		"static/images/only-static.png":  testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "image-helper/index.html")
	dom := testkit.ParseHTML(html)

	// (a) SVG stays .svg without _hu_, while raster PNGs (bundle and assets/images/) get resized with _hu_
	portSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "port"}, "#port")
	portImgs := portSec.FindAll(testkit.Query{Tag: "img"})
	if len(portImgs) != 3 {
		t.Fatalf("expected 3 portfolio images (svg + bundle raster + asset raster), got %d", len(portImgs))
	}
	if !strings.HasSuffix(portImgs[0].Attr("src"), ".svg") || strings.Contains(portImgs[0].Attr("src"), "_hu_") {
		t.Fatalf("expected unprocessed .svg src for portfolio SVG asset, got %q", portImgs[0].Attr("src"))
	}
	if !strings.Contains(portImgs[1].Attr("src"), "_hu_") || !strings.HasSuffix(portImgs[1].Attr("src"), ".png") {
		t.Fatalf("expected Hugo-resized raster PNG (_hu_) for portfolio raster asset, got %q", portImgs[1].Attr("src"))
	}
	if !strings.Contains(portImgs[2].Attr("src"), "_hu_") || !strings.HasSuffix(portImgs[2].Attr("src"), ".png") {
		t.Fatalf("expected Hugo-resized raster PNG (_hu_) for assets/images/ asset, got %q", portImgs[2].Attr("src"))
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

	// (d) Resolution precedence: fragment-local > page-local > assets/images/ > static/images/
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
	if c3Src != "/sub/images/only-asset.png" {
		t.Fatalf("#c3 assets/images/ image = %q, want /sub/images/only-asset.png", c3Src)
	}
	c4Src := testkit.MustFindOne(t, testkit.MustFindOne(t, precDOM, testkit.Query{Tag: "section", ID: "c4"}, "#c4"), testkit.Query{Tag: "img"}, "#c4 img").Attr("src")
	if c4Src != "/sub/images/only-static.png" {
		t.Fatalf("#c4 static fallback image = %q, want /sub/images/only-static.png", c4Src)
	}
}

func TestImageHelperExternalAndRootRelativeURLs(t *testing.T) {
	t.Parallel()

	imgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok.png" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(testkit.PNG1x1)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer imgSrv.Close()

	tpl := fmt.Sprintf(
		`data={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "data:image/gif;base64,R0lGODlhAQABAAAAACw=")) }}|`+
			`rootrel={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "/media/pic.png")) }}|`+
			`sameorig={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "https://example.test/sub/same.png")) }}|`+
			`absstatic={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "logo.png") "absolute" true) }}|`+
			`selfhost={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" %q) "resize" "8x8") }}|`+
			`selfhost_safestr={{ partial "helpers/safe-str.html" (partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" %q) "resize" "8x8")) }}|`+
			`static_safestr={{ partial "helpers/safe-str.html" (partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "logo.png"))) }}|`+
			`extfail={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "https://cdn.example.org/missing.png")) }}|`+
			`extallow={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "https://cdn.example.org/pic.png" "self_host" false)) }}|`+
			`protoallow={{ partial "helpers/image.html" (dict "root" (dict "page" . "Site" .Site "page_scratch" .Store) "asset" (dict "image" "//cdn.example.org/pic.png" "self_host" false)) }}|`,
		imgSrv.URL+"/ok.png",
		imgSrv.URL+"/ok.png",
	)

	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":          testkit.BaseConfig("\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n", "https://example.test/sub/"),
		"layouts/index.html": tpl,
		"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
	}, nil)
	out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		ExpectedWarnings: []*regexp.Regexp{
			regexp.MustCompile(`Failed to self-host external image`),
			regexp.MustCompile(`loaded directly from a third-party host`),
		},
	})
	if err != nil {
		t.Fatalf("hugo build failed: %v\nout:\n%s", err, out)
	}
	pub := filepath.Join(siteDir, "public")
	got := testkit.ParseKeyValuePipes(t, testkit.ReadPublicFile(t, pub, "index.html"))

	if got["data"] != "data:image/gif;base64,R0lGODlhAQABAAAAACw=" {
		t.Errorf("data = %q", got["data"])
	}
	if got["rootrel"] != "/sub/media/pic.png" {
		t.Errorf("rootrel = %q, want /sub/media/pic.png", got["rootrel"])
	}
	if got["sameorig"] != "https://example.test/sub/same.png" {
		t.Errorf("sameorig = %q", got["sameorig"])
	}
	if got["absstatic"] != "https://example.test/sub/images/logo.png" {
		t.Errorf("absstatic = %q", got["absstatic"])
	}
	if !strings.HasPrefix(got["selfhost"], "/sub/") || strings.Contains(got["selfhost"], "127.0.0.1") || !strings.Contains(got["selfhost"], "_hu_") {
		t.Errorf("expected self-hosted resized local PNG path, got %q", got["selfhost"])
	}
	if got["selfhost_safestr"] != got["selfhost"] {
		t.Errorf("safe-str(image.html) for selfhost = %q, want %q (must return plain string, not template.HTML)", got["selfhost_safestr"], got["selfhost"])
	}
	if got["static_safestr"] != "/sub/images/logo.png" {
		t.Errorf("safe-str(image.html) for static = %q, want /sub/images/logo.png (must return plain string, not template.HTML)", got["static_safestr"])
	}
	if got["extfail"] != "" {
		t.Errorf("expected failed self-host image to return empty string, got %q", got["extfail"])
	}
	if got["extallow"] != "https://cdn.example.org/pic.png" || got["protoallow"] != "//cdn.example.org/pic.png" {
		t.Errorf("expected self_host=false passthrough URLs, got extallow=%q protoallow=%q", got["extallow"], got["protoallow"])
	}

	// Verify site-wide self_host_media = false vs per-asset self_host = true override,
	// and verify omitted failed image renders no <img> in content fragment.
	siteDir2 := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir2, map[string]string{
		"hugo.toml": testkit.BaseConfig("\n[params.privacy]\n  self_host_media = false\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n", "https://example.test/"),
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/ext_ok.md":  "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"https://cdn.example.org/ext.png\"\n+++\nAllowed\n",
		"content/_index/ext_ov.md":  "+++\nfragment = \"content\"\nweight = 20\n[asset]\n  image = \"https://cdn.example.org/blocked.png\"\n  self_host = true\n+++\nBlocked\n",
	}, nil)
	out2, _, err := testkit.RunHugoOpts(siteDir2, testkit.RunOptions{
		ExpectedWarnings: []*regexp.Regexp{
			regexp.MustCompile(`loaded directly from a third-party host`),
			regexp.MustCompile(`Failed to self-host external image`),
		},
	})
	if err != nil {
		t.Fatalf("site2 hugo build failed: %v\nout:\n%s", err, out2)
	}
	dom2 := testkit.ParseHTML(testkit.ReadPublicFile(t, filepath.Join(siteDir2, "public"), "index.html"))
	okImg := testkit.MustFindOne(t, testkit.MustFindOne(t, dom2, testkit.Query{Tag: "section", ID: "ext_ok"}), testkit.Query{Tag: "img"})
	if okImg.Attr("src") != "https://cdn.example.org/ext.png" {
		t.Errorf("expected site self_host_media=false passthrough, got %q", okImg.Attr("src"))
	}
	if testkit.MustFindOne(t, dom2, testkit.Query{Tag: "section", ID: "ext_ov"}).FindOne(testkit.Query{Tag: "img"}) != nil {
		t.Error("expected per-asset self_host=true failing fetch to omit <img>")
	}
}
