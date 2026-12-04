package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConfigHelperResourcesAndHeadVsBodyPlacement(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
		"static/scripts/app.js":       "console.log('static');\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/demo/index.md":       "+++\ntitle = \"Demo\"\n+++\n",
		"content/demo/local.css":      ".local { color: green; }\n",
		"content/demo/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"icon\"\n  resource = \"custom-icon.png\"\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"local.css\"\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"https://cdn.example.test/ext.css\"\n" +
			"[[config]]\n  type = \"css\"\n  block = true\n  html = \"<style>.head-inline{color:red}</style>\"\n" +
			"[[config]]\n  type = \"css\"\n  block = false\n  html = \"<style>.body-inline{color:blue}</style>\"\n" +
			"[[config]]\n  type = \"js\"\n  resource = \"scripts/app.js\"\n" +
			"[[config]]\n  type = \"js\"\n  resource = \"https://cdn.example.test/ext.js\"\n" +
			"[[config]]\n  type = \"js\"\n  block = true\n  html = \"<script>window.__HEAD_BLOCK=1;</script>\"\n" +
			"[[config]]\n  type = \"js\"\n  block = false\n  html = \"<script>window.__BODY_BLOCK=1;</script>\"\n" +
			"[[config]]\n  type = \"unknown\"\n  html = \"<div id=ignored>IGNORED</div>\"\n" +
			"[[config]]\n  type = \"js\"\n  resource = \"\"\n" +
			"+++\n",
		"content/demo/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DEMO\"\n+++\nBody\n",
	})

	html := testkit.ReadPublicFile(t, pub, "demo/index.html")
	testkit.AssertBalancedHTML(t, html, "demo/index.html")
	dom := testkit.ParseHTML(html)
	head := dom.FindOne(testkit.Query{Tag: "head"})
	body := dom.FindOne(testkit.Query{Tag: "body"})
	if head == nil || body == nil {
		t.Fatal("missing head or body")
	}

	hasLink := func(node *testkit.HTMLNode, rel, href string) bool {
		for _, l := range node.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == rel && l.Attr("href") == href {
				return true
			}
		}
		return false
	}
	if !hasLink(head, "icon", "/custom-icon.png") || hasLink(body, "icon", "/custom-icon.png") {
		t.Fatal("icon link must appear in <head> only")
	}
	if !hasLink(head, "stylesheet", "/demo/local.css") || !hasLink(head, "stylesheet", "https://cdn.example.test/ext.css") {
		t.Fatal("missing expected stylesheet links in <head>")
	}

	hasScript := func(node *testkit.HTMLNode, src string) bool {
		for _, s := range node.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("src") == src {
				return true
			}
		}
		return false
	}
	if !hasScript(head, "/scripts/app.js") || !hasScript(head, "https://cdn.example.test/ext.js") {
		t.Fatal("missing expected script tags in <head>")
	}

	headText := head.Text()
	bodyText := body.Text()
	if !strings.Contains(headText, ".head-inline{color:red}") || strings.Contains(headText, ".body-inline{color:blue}") {
		t.Fatal("unexpected inline style placement in <head>")
	}
	if !strings.Contains(bodyText, ".body-inline{color:blue}") || strings.Contains(bodyText, ".head-inline{color:red}") {
		t.Fatal("unexpected inline style placement in <body>")
	}
	if !strings.Contains(headText, "window.__HEAD_BLOCK=1;") || strings.Contains(headText, "window.__BODY_BLOCK=1;") {
		t.Fatal("unexpected inline script placement in <head>")
	}
	if !strings.Contains(bodyText, "window.__BODY_BLOCK=1;") || strings.Contains(bodyText, "window.__HEAD_BLOCK=1;") {
		t.Fatal("unexpected inline script placement in <body>")
	}
	if strings.Contains(html, "IGNORED") {
		t.Fatal("unknown config type should be ignored")
	}
}
