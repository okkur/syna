package helpers

import (
	"path/filepath"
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
			"[[config]]\n  type = \"css\"\n" +
			"[[config]]\n  type = \"meta\"\n  html = \"<meta name=\\\"custom-meta\\\" content=\\\"ok\\\">\"\n" +
			"[[config]]\n  type = \"css\"\n  block = false\n  resource = \"https://cdn.example.test/body.css\"\n" +
			"[[config]]\n  type = \"js\"\n  block = false\n  resource = \"https://cdn.example.test/body.js\"\n" +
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

	countLink := func(node *testkit.HTMLNode, rel, href string) int {
		n := 0
		for _, l := range node.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == rel && l.Attr("href") == href {
				n++
			}
		}
		return n
	}
	for _, l := range dom.FindAll(testkit.Query{Tag: "link"}) {
		if strings.TrimSpace(l.Attr("href")) == "" {
			t.Fatalf("empty config entry emitted <link> with empty href: %+v", l.Attrs)
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.HasAttr("src") && strings.TrimSpace(s.Attr("src")) == "" {
			t.Fatalf("empty config entry emitted <script> with empty src: %+v", s.Attrs)
		}
	}
	if countLink(head, "icon", "/custom-icon.png") != 1 || countLink(body, "icon", "/custom-icon.png") != 0 {
		t.Fatal("icon link must appear exactly once in <head> only")
	}
	if countLink(head, "stylesheet", "/demo/local.css") != 1 || countLink(head, "stylesheet", "https://cdn.example.test/ext.css") != 1 {
		t.Fatal("missing or duplicated expected stylesheet links in <head>")
	}
	if countLink(body, "stylesheet", "/demo/local.css") != 0 || countLink(body, "stylesheet", "https://cdn.example.test/ext.css") != 0 {
		t.Fatal("head stylesheet resources must not be duplicated in <body>")
	}
	if countLink(body, "stylesheet", "https://cdn.example.test/body.css") != 1 || countLink(head, "stylesheet", "https://cdn.example.test/body.css") != 0 {
		t.Fatal("css resource with block=false must appear exactly once in <body> only")
	}

	countScript := func(node *testkit.HTMLNode, src string) int {
		n := 0
		for _, s := range node.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("src") == src {
				n++
			}
		}
		return n
	}
	if countScript(head, "/scripts/app.js") != 1 || countScript(head, "https://cdn.example.test/ext.js") != 1 {
		t.Fatal("missing or duplicated expected script tags in <head>")
	}
	if countScript(body, "/scripts/app.js") != 0 || countScript(body, "https://cdn.example.test/ext.js") != 0 {
		t.Fatal("head script resources must not be duplicated in <body>")
	}
	if countScript(body, "https://cdn.example.test/body.js") != 1 || countScript(head, "https://cdn.example.test/body.js") != 0 {
		t.Fatal("js resource with block=false must appear exactly once in <body> only")
	}
	hasMeta := func(node *testkit.HTMLNode, name, content string) bool {
		for _, m := range node.FindAll(testkit.Query{Tag: "meta"}) {
			if m.Attr("name") == name && m.Attr("content") == content {
				return true
			}
		}
		return false
	}
	if !hasMeta(head, "custom-meta", "ok") || hasMeta(body, "custom-meta", "ok") {
		t.Fatal("meta html entry must appear in <head> only")
	}

	hasTagText := func(node *testkit.HTMLNode, tag, substr string) bool {
		for _, el := range node.FindAll(testkit.Query{Tag: tag}) {
			if strings.Contains(el.Text(), substr) {
				return true
			}
		}
		return false
	}
	if !hasTagText(head, "style", ".head-inline{color:red}") || hasTagText(head, "style", ".body-inline{color:blue}") {
		t.Fatal("unexpected inline style placement in <head>")
	}
	if !hasTagText(body, "style", ".body-inline{color:blue}") || hasTagText(body, "style", ".head-inline{color:red}") {
		t.Fatal("unexpected inline style placement in <body>")
	}
	if !hasTagText(head, "script", "window.__HEAD_BLOCK=1;") || hasTagText(head, "script", "window.__BODY_BLOCK=1;") {
		t.Fatal("unexpected inline script placement in <head>")
	}
	if !hasTagText(body, "script", "window.__BODY_BLOCK=1;") || hasTagText(body, "script", "window.__HEAD_BLOCK=1;") {
		t.Fatal("unexpected inline script placement in <body>")
	}
	if strings.Contains(html, "IGNORED") {
		t.Fatal("unknown config type should be ignored")
	}
}

func TestConfigHelperJSXDeferredInBodyAndUsesReactShim(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"assets/js/widget.jsx": "import * as React from 'react';\nwindow.synaPortals.widget = { component: () => <div>Hi</div>, container: '#portal [data-portal]' };\n",
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"js\"\n  block = true\n  resource = \"js/widget.jsx\"\n+++\n",
		"content/_index/portal.md": "+++\nfragment = \"react-portal\"\nweight = 10\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	dom := testkit.ParseHTML(html)
	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, "<body>")

	for _, s := range head.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "widget") {
			t.Fatalf("JSX config script (even with block=true) must not be emitted in <head>: %s", s.Attr("src"))
		}
	}

	var reactIdx, widgetIdx = -1, -1
	var widgetSrc string
	for i, s := range body.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		switch {
		case strings.Contains(src, "syna-react"):
			reactIdx = i
		case strings.Contains(src, "widget"):
			widgetIdx = i
			widgetSrc = src
			if !s.HasAttr("defer") || s.HasAttr("async") {
				t.Fatalf("JSX config script must have defer without async: %v", s.Attrs)
			}
		}
	}
	if reactIdx == -1 || widgetIdx == -1 {
		t.Fatalf("missing syna-react (%d) or widget (%d) script in <body>", reactIdx, widgetIdx)
	}
	if reactIdx >= widgetIdx {
		t.Fatalf("expected syna-react (idx %d) before widget (idx %d) in <body>", reactIdx, widgetIdx)
	}

	widgetJS := testkit.ReadPublicFile(t, pub, strings.TrimPrefix(widgetSrc, "/"))
	if !strings.Contains(widgetJS, "window.React") {
		t.Fatal("built JSX config script must use window.React shim")
	}
	if strings.Contains(widgetJS, "react.production.min.js") {
		t.Fatal("built JSX config script should not bundle React runtime")
	}
}

func TestConfigHelperMultilingualStaticAndCustomContentDir(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	cfg := "contentDir = \"pages\"\n" + testkit.BaseConfig(
		"\n[languages]\n"+
			"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n"+
			"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n",
		"",
	)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                cfg,
		"static/scripts/app.js":    "console.log('static');\n",
		"pages/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"pages/_index.de.md":       "+++\ntitle = \"Start\"\n+++\n",
		"pages/demo/index.de.md":   "+++\ntitle = \"Demo DE\"\n+++\n",
		"pages/demo/local.de.css":  ".local { color: green; }\n",
		"pages/demo/cfg.de.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"local.de.css\"\n" +
			"[[config]]\n  type = \"js\"\n  resource = \"scripts/app.js\"\n" +
			"+++\n",
		"pages/demo/body.de.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DEMO_DE\"\n+++\nBody\n",
	}, nil)
	if _, err := testkit.RunHugo(siteDir, nil, nil); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	pub := filepath.Join(siteDir, "public")

	html := testkit.ReadPublicFile(t, pub, "de/demo/index.html")
	dom := testkit.ParseHTML(html)
	head := dom.FindOne(testkit.Query{Tag: "head"})
	var cssHrefs, jsSrcs []string
	for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
		if l.Attr("rel") == "stylesheet" {
			cssHrefs = append(cssHrefs, l.Attr("href"))
		}
	}
	for _, s := range head.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("src") != "" {
			jsSrcs = append(jsSrcs, s.Attr("src"))
		}
	}
	hasLocalCSS := false
	for _, h := range cssHrefs {
		if h == "/de/demo/local.de.css" {
			hasLocalCSS = true
		}
	}
	if !hasLocalCSS {
		t.Fatalf("expected /de/demo/local.de.css in %v", cssHrefs)
	}
	hasStaticJS := false
	for _, s := range jsSrcs {
		if s == "/scripts/app.js" {
			hasStaticJS = true
		}
		if s == "/de/scripts/app.js" {
			t.Fatalf("static asset must not have language prefix: %v", jsSrcs)
		}
	}
	if !hasStaticJS {
		t.Fatalf("expected /scripts/app.js in %v", jsSrcs)
	}
}

func TestConfigHelperEscapesQuotesInResourceURLs(t *testing.T) {
	t.Parallel()

	tricky := "https://cdn.example.test/x?a=' onload='alert(1)&b=\"2"
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"icon\"\n  block = true\n  resource = " + `"` + strings.ReplaceAll(tricky, `"`, `\"`) + `"` + "\n" +
			"[[config]]\n  type = \"css\"\n  block = true\n  resource = " + `"` + strings.ReplaceAll(tricky, `"`, `\"`) + `"` + "\n" +
			"[[config]]\n  type = \"js\"\n  block = false\n  resource = " + `"` + strings.ReplaceAll(tricky, `"`, `\"`) + `"` + "\n" +
			"[[config]]\n  type = \"js\"\n  block = true\n  resource = " + `"` + strings.ReplaceAll(tricky, `"`, `\"`) + `"` + "\n" +
			"+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)
	wantEncoded := "https://cdn.example.test/x?a=%27%20onload=%27alert%281%29&b=%222"
	matched := 0
	for _, l := range dom.FindAll(testkit.Query{Tag: "link"}) {
		if l.HasAttr("onload") {
			t.Fatalf("quote injection created onload attr on link: %+v", l)
		}
		if strings.Contains(l.Attr("href"), "cdn.example.test") {
			if l.Attr("href") != wantEncoded {
				t.Fatalf("link href = %q, want %q", l.Attr("href"), wantEncoded)
			}
			matched++
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.HasAttr("onload") {
			t.Fatalf("quote injection created onload attr on script: %+v", s)
		}
		if strings.Contains(s.Attr("src"), "cdn.example.test") {
			if s.Attr("src") != wantEncoded {
				t.Fatalf("script src = %q, want %q", s.Attr("src"), wantEncoded)
			}
			matched++
		}
	}
	if matched != 4 {
		t.Fatalf("matched %d config tags, want 4", matched)
	}
}

func TestConfigHelperGlobalAssetsCSSAndIconFallthrough(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"assets/styles/extra.css": ".extra-asset { color: purple; }\n",
		"assets/styles/shared.css": ".shared { color: navy; }\n",
		"assets/icons/brand.svg":  testkit.SVGSample,
		"static/styles/static-only.css": ".static-only { color: gray; }\n",
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/shared.css":     ".shared { color: teal; }\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"styles/extra.css\"\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"shared.css\"\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"styles/static-only.css\"\n" +
			"[[config]]\n  type = \"icon\"\n  resource = \"icons/brand.svg\"\n" +
			"+++\n",
	}

	devPub := testkit.BuildSite(t, files, testkit.WithArgs("--environment", "development"))
	devHead := testkit.ParseHTML(testkit.ReadPublicFile(t, devPub, "index.html")).FindOne(testkit.Query{Tag: "head"})
	hasLink := func(node *testkit.HTMLNode, rel, href string) bool {
		for _, l := range node.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == rel && l.Attr("href") == href {
				return true
			}
		}
		return false
	}
	if !hasLink(devHead, "stylesheet", "/styles/extra.css") {
		t.Fatal("expected /styles/extra.css from assets/ in dev build")
	}
	if !hasLink(devHead, "stylesheet", "/_index/shared.css") {
		t.Fatal("expected /_index/shared.css from _index page bundle to take precedence")
	}
	if !hasLink(devHead, "stylesheet", "/styles/static-only.css") {
		t.Fatal("expected /styles/static-only.css fallback from static/")
	}
	if !hasLink(devHead, "icon", "/icons/brand.svg") {
		t.Fatal("expected /icons/brand.svg from assets/ in dev build")
	}

	prodPub := testkit.BuildSite(t, files, testkit.WithArgs("--environment", "production"))
	prodHead := testkit.ParseHTML(testkit.ReadPublicFile(t, prodPub, "index.html")).FindOne(testkit.Query{Tag: "head"})
	foundMinified := false
	for _, l := range prodHead.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		href := l.Attr("href")
		if strings.HasPrefix(href, "/styles/extra.min.") && strings.HasSuffix(href, ".css") {
			foundMinified = true
		}
	}
	if !foundMinified {
		t.Fatal("expected minified & fingerprinted /styles/extra.min.<hash>.css in production build")
	}
}

func TestConfigHelperExternalUppercaseAndLeadingSlashSubpath(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"static/assets/local.css": ".l { color: blue; }\n",
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"HTTPS://cdn.example.org/a.css\"\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"//cdn.example.org/b.css\"\n" +
			"[[config]]\n  type = \"css\"\n  resource = \"/assets/local.css\"\n" +
			"+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	for _, want := range []string{
		`href="HTTPS://cdn.example.org/a.css"`,
		`href="//cdn.example.org/b.css"`,
		`href="/sub/assets/local.css"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %s in:\n%s", want, html)
		}
	}
}
