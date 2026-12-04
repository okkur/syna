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
		t.Fatal("missing #react or [data-portal]")
	}
	hasReactJS := false
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-react") {
			hasReactJS = true
			break
		}
	}
	if !hasReactJS {
		t.Fatal("missing syna-react script")
	}
}
