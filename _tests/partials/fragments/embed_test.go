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
	dom := testkit.ParseHTML(html)

	embed := dom.FindOne(testkit.Query{Tag: "section", ID: "embed"})
	wrap := embed.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive-16by9"})
	if wrap == nil || !wrap.HasClass("w-100") || !wrap.HasClass("h-100") {
		t.Fatal("unexpected #embed responsive wrapper")
	}
	iframe := wrap.FindOne(testkit.Query{Tag: "iframe", Class: "embed-responsive-item"})
	if iframe == nil || iframe.Attr("src") != "/video" || iframe.Attr("title") != "EMBED_VIDEO" || !iframe.HasAttr("allowfullscreen") {
		t.Fatalf("unexpected embed iframe: %+v", iframe)
	}

	embedDef := dom.FindOne(testkit.Query{Tag: "section", ID: "embed_default"})
	defWrap := embedDef.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive-4by3"})
	if defWrap == nil || !defWrap.HasClass("w-75") || defWrap.FindOne(testkit.Query{Tag: "video"}).Attr("src") != "/clip.mp4" {
		t.Fatal("unexpected #embed_default")
	}

	embedStatic := dom.FindOne(testkit.Query{Tag: "section", ID: "embed_static"})
	if embedStatic.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive"}) != nil ||
		embedStatic.FindOne(testkit.Query{Tag: "iframe"}) != nil {
		t.Fatal("responsive=false embed should omit responsive wrapper and iframe")
	}
	w50 := embedStatic.FindOne(testkit.Query{Tag: "div", Class: "w-50"})
	if w50 == nil || strings.TrimSpace(w50.FindOne(testkit.Query{Tag: "div", Class: "raw-embed"}).Text()) != "RAW" {
		t.Fatal("unexpected #embed_static")
	}

	embedEmpty := dom.FindOne(testkit.Query{Tag: "section", ID: "embed_empty"})
	if embedEmpty == nil || embedEmpty.FindOne(testkit.Query{Tag: "iframe"}) != nil {
		t.Fatal("empty embed fragment should omit iframe")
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

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "e_int"})
	wrap := sec.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive"})
	if wrap == nil || !wrap.HasClass("w-100") || !wrap.HasClass("h-100") {
		t.Fatalf("expected w-100 h-100 for integer size=100, got %+v", wrap)
	}
	iframe := wrap.FindOne(testkit.Query{Tag: "iframe"})
	if iframe == nil || iframe.Attr("src") != "/target/" {
		t.Fatalf("expected media_source_ref to resolve to /target/, got %+v", iframe)
	}
}
