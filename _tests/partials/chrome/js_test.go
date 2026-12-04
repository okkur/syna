package chrome

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestJSPartialSynaPortalsGuardScriptAttrsAndDeduplication(t *testing.T) {
	t.Parallel()

	// Plain page without react/editor: no window.synaPortals, no syna-react, default async+defer on syna-main.js
	plainPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"PLAIN\"\n+++\nBody\n",
	})
	plainBody := testkit.ParseHTML(testkit.ReadPublicFile(t, plainPub, "index.html")).FindOne(testkit.Query{Tag: "body"})
	if strings.Contains(plainBody.Text(), "window.synaPortals") {
		t.Fatalf("plain page should not emit window.synaPortals")
	}
	var mainScripts []*testkit.HTMLNode
	for _, s := range plainBody.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if strings.Contains(src, "syna-main") {
			mainScripts = append(mainScripts, s)
		}
		if strings.Contains(src, "syna-react") {
			t.Fatalf("plain page should not load syna-react: %s", src)
		}
	}
	if len(mainScripts) != 1 || !mainScripts[0].HasAttr("async") || !mainScripts[0].HasAttr("defer") {
		t.Fatalf("expected 1 syna-main script with async and defer, got %d", len(mainScripts))
	}

	// Rich page with react-portal + stripe: window.synaPortals, syna-react, non-async/non-defer Stripe v3 URL
	richPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/portal.md": "+++\nfragment = \"react-portal\"\nweight = 10\ncomponent = \"counter\"\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 20\npost_url = \"/charge\"\n" +
			"stripe_token = \"pk_test_1\"\nproduct = \"W\"\n" +
			"[[prices]]\n  text = \"10$\"\n  currency = \"usd\"\n+++\n",
	})
	richBody := testkit.ParseHTML(testkit.ReadPublicFile(t, richPub, "index.html")).FindOne(testkit.Query{Tag: "body"})
	if !strings.Contains(richBody.Text(), "window.synaPortals = {};") {
		t.Fatalf("rich page missing window.synaPortals = {};")
	}
	hasReact := false
	var stripeV3 []*testkit.HTMLNode
	for _, s := range richBody.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if strings.Contains(src, "syna-react") {
			hasReact = true
		}
		if src == "https://js.stripe.com/v3/" {
			stripeV3 = append(stripeV3, s)
		}
	}
	if !hasReact {
		t.Fatalf("rich page missing syna-react script")
	}
	if len(stripeV3) != 1 || stripeV3[0].HasAttr("async") || stripeV3[0].HasAttr("defer") {
		t.Fatalf("expected 1 Stripe v3 script without async/defer, got %d", len(stripeV3))
	}
}
