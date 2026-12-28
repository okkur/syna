package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestReactPortalFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/react.md": "+++\nfragment = \"react-portal\"\nweight = 25\ncomponent = \"counter\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "react-portal/index.html")
	dom := testkit.ParseHTML(html)

	react := dom.FindOne(testkit.Query{Tag: "section", ID: "react"})
	if react == nil || react.FindOne(testkit.Query{HasAttrs: []string{"data-portal"}}) == nil {
		t.Fatal("missing #react section or [data-portal]")
	}
	if reactRoot := dom.FindAll(testkit.Query{ID: "syna-react-root"}); len(reactRoot) != 1 || reactRoot[0].Tag != "div" {
		t.Fatalf("expected exactly one #syna-react-root <div>, got %d", len(reactRoot))
	}
	var reactScript *testkit.HTMLNode
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-react") {
			reactScript = s
			break
		}
	}
	if reactScript == nil {
		t.Fatal("missing syna-react script")
	}
	if !reactScript.HasAttr("defer") || reactScript.HasAttr("async") {
		t.Fatalf("syna-react script must have defer without async: %v", reactScript.Attrs)
	}
}

func TestTwoReactPortalsSingleGuardAndBundle(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/counter_a.md": "+++\nfragment = \"react-portal\"\nweight = 10\ncomponent = \"counter\"\n+++\n",
		"content/_index/counter_b.md": "+++\nfragment = \"react-portal\"\nweight = 20\ncomponent = \"counter\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "two-react-portals/index.html")
	dom := testkit.ParseHTML(html)
	for _, id := range []string{"counter_a", "counter_b"} {
		sec := dom.FindOne(testkit.Query{Tag: "section", ID: id})
		if sec == nil || len(sec.FindAll(testkit.Query{HasAttrs: []string{"data-portal"}})) != 1 {
			t.Fatalf("expected 1 [data-portal] inside #%s", id)
		}
	}
	guardCount, bundleCount := 0, 0
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-react") {
			bundleCount++
		}
		if s.Attr("src") == "" && strings.Contains(s.Text(), "if (!window.synaPortals)") {
			guardCount++
		}
	}
	if guardCount != 1 || bundleCount != 1 {
		t.Fatalf("expected 1 synaPortals guard and 1 syna-react bundle, got guard=%d bundle=%d", guardCount, bundleCount)
	}
}
