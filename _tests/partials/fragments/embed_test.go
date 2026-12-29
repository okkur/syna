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
