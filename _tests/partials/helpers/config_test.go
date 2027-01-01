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
	countGatedCSS := func(node *testkit.HTMLNode, href string) int {
		n := 0
		for _, tpl := range node.FindAll(testkit.Query{Tag: "template"}) {
			if tpl.HasAttr("data-consent-stylesheet") && tpl.Attr("data-consent-href") == href && tpl.Attr("data-consent-category") == "external" {
				n++
			}
		}
		return n
	}
	if countLink(head, "stylesheet", "/demo/local.css") != 1 || countLink(head, "stylesheet", "https://cdn.example.test/ext.css") != 0 {
		t.Fatal("local.css must be live in <head> and external ext.css must be gated")
	}
	if countGatedCSS(head, "https://cdn.example.test/ext.css") != 1 || countGatedCSS(body, "https://cdn.example.test/ext.css") != 0 {
		t.Fatal("external ext.css must be gated exactly once in <head> only")
	}
	if countLink(body, "stylesheet", "/demo/local.css") != 0 || countLink(body, "stylesheet", "https://cdn.example.test/ext.css") != 0 {
		t.Fatal("head stylesheet resources must not be duplicated in <body>")
	}
	if countGatedCSS(body, "https://cdn.example.test/body.css") != 1 || countGatedCSS(head, "https://cdn.example.test/body.css") != 0 {
		t.Fatal("external css resource with block=false must be gated exactly once in <body> only")
	}
	if countLink(dom, "stylesheet", "https://cdn.example.test/body.css") != 0 {
		t.Fatal("external body.css must not emit live stylesheet link")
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
	countGatedScript := func(node *testkit.HTMLNode, src string) int {
		n := 0
		for _, s := range node.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("type") == "text/plain" && s.Attr("data-consent-src") == src && s.Attr("data-consent-category") == "external" {
				n++
			}
		}
		return n
	}
	if countScript(head, "/scripts/app.js") != 1 || countScript(head, "https://cdn.example.test/ext.js") != 0 {
		t.Fatal("local app.js must be live in <head> and external ext.js must be gated")
	}
	if countGatedScript(head, "https://cdn.example.test/ext.js") != 1 || countGatedScript(body, "https://cdn.example.test/ext.js") != 0 {
		t.Fatal("external ext.js must be gated exactly once in <head> only")
	}
	if countScript(body, "/scripts/app.js") != 0 || countScript(body, "https://cdn.example.test/ext.js") != 0 {
		t.Fatal("head script resources must not be duplicated in <body>")
	}
	if countGatedScript(body, "https://cdn.example.test/body.js") != 1 || countGatedScript(head, "https://cdn.example.test/body.js") != 0 {
		t.Fatal("external js resource with block=false must be gated exactly once in <body> only")
	}
	if countScript(dom, "https://cdn.example.test/body.js") != 0 {
		t.Fatal("external body.js must not emit live script src")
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
	wantURLEncoded := "https://cdn.example.test/x?a=%27%20onload=%27alert%281%29&b=%222"
	wantDataEscaped := tricky
	matched := 0
	for _, l := range dom.FindAll(testkit.Query{Tag: "link"}) {
		if l.HasAttr("onload") {
			t.Fatalf("quote injection created onload attr on link: %+v", l)
		}
		if strings.Contains(l.Attr("href"), "cdn.example.test") {
			if l.Attr("href") != wantURLEncoded {
				t.Fatalf("link href = %q, want %q", l.Attr("href"), wantURLEncoded)
			}
			matched++
		}
	}
	for _, tpl := range dom.FindAll(testkit.Query{Tag: "template"}) {
		if tpl.HasAttr("onload") {
			t.Fatalf("quote injection created onload attr on template: %+v", tpl)
		}
		if strings.Contains(tpl.Attr("data-consent-href"), "cdn.example.test") {
			if tpl.Attr("data-consent-href") != wantDataEscaped {
				t.Fatalf("template data-consent-href = %q, want %q", tpl.Attr("data-consent-href"), wantDataEscaped)
			}
			matched++
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.HasAttr("onload") {
			t.Fatalf("quote injection created onload attr on script: %+v", s)
		}
		if strings.Contains(s.Attr("data-consent-src"), "cdn.example.test") {
			if s.Attr("data-consent-src") != wantDataEscaped {
				t.Fatalf("script data-consent-src = %q, want %q", s.Attr("data-consent-src"), wantDataEscaped)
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
		`data-consent-href="HTTPS://cdn.example.org/a.css"`,
		`data-consent-href="//cdn.example.org/b.css"`,
		`href="/sub/assets/local.css"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %s in:\n%s", want, html)
		}
	}
}

func TestConfigHelperConsentShorthandMapAndCustomCMP(t *testing.T) {
	t.Parallel()

	t.Run("shorthand_map_exempt_and_raw_html", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"static/scripts/local-analytics.js": "window.__la=1;\n",
			"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":           "+++\nheadless = true\n+++\n",
			"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
				"[[config]]\n  type = \"js\"\n  resource = \"scripts/local-analytics.js\"\n  consent = \"analytics\"\n" +
				"[[config]]\n  type = \"js\"\n  resource = \"https://widgets.example.test/w.js\"\n  [config.consent]\n    category = \"external\"\n    service = \"my-widget\"\n    provider = \"Widget Inc\"\n    label = \"My Widget\"\n" +
				"[[config]]\n  type = \"js\"\n  consent = false\n  html = '<script async src=\"https://cmp.example.test/loader.js\"></script>'\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script defer integrity=\"sha256-abc\" crossorigin=\"anonymous\" src=\"https://cdn.example.test/raw.js\"></script>'\n" +
				"[[config]]\n  type = \"css\"\n  consent = \"external\"\n  html = '<style>.gated-inline{color:red}</style>'\n" +
				"+++\n",
		})
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "index.html")
		dom := testkit.ParseHTML(html)

		banner := testkit.MustFindOne(t, dom, testkit.Query{ID: "syna-consent-banner"}, "#syna-consent-banner")
		if banner.Attr("data-tier") != "2" {
			t.Fatalf("expected Tier 2 banner, got %q", banner.Attr("data-tier"))
		}

		// Local script with consent = "analytics" must be gated.
		foundLocalGated, foundWidget, foundCMP, foundRaw := false, false, false, false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			switch {
			case s.Attr("data-consent-src") == "/scripts/local-analytics.js" && s.Attr("data-consent-category") == "analytics":
				foundLocalGated = true
			case s.Attr("data-consent-src") == "https://widgets.example.test/w.js" && s.Attr("data-consent-service") == "my-widget":
				foundWidget = true
			case s.Attr("src") == "https://cmp.example.test/loader.js" && !s.HasAttr("data-consent-category"):
				foundCMP = true
			case s.Attr("data-consent-src") == "https://cdn.example.test/raw.js" &&
				s.Attr("data-consent-defer") == "true" &&
				s.Attr("data-consent-integrity") == "sha256-abc" &&
				s.Attr("data-consent-crossorigin") == "anonymous":
				foundRaw = true
			}
		}
		if !foundLocalGated || !foundWidget || !foundCMP || !foundRaw {
			t.Fatalf("script flags: local=%v widget=%v cmp=%v raw=%v", foundLocalGated, foundWidget, foundCMP, foundRaw)
		}

		foundInlineCSS := false
		for _, tpl := range dom.FindAll(testkit.Query{Tag: "template"}) {
			if tpl.HasAttr("data-consent-stylesheet") && tpl.Attr("data-consent-category") == "external" && strings.Contains(tpl.Text(), ".gated-inline") || strings.Contains(html, `<template data-consent-stylesheet data-consent-category="external" data-consent-service="custom-config"><style>.gated-inline{color:red}</style></template>`) {
				foundInlineCSS = true
			}
		}
		if !foundInlineCSS {
			t.Fatalf("expected inline <style> wrapped in <template data-consent-stylesheet> in:\n%s", html)
		}
	})

	t.Run("provider_off_leaves_external_ungated", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
				"[[config]]\n  type = \"css\"\n  resource = \"https://cdn.example.test/ext.css\"\n" +
				"[[config]]\n  type = \"js\"\n  resource = \"https://cdn.example.test/ext.js\"\n" +
				"+++\n",
		}, testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"off\"\n"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		if !strings.Contains(html, `href="https://cdn.example.test/ext.css"`) || !strings.Contains(html, `src="https://cdn.example.test/ext.js"`) {
			t.Fatalf("expected ungated external config resources when provider=off:\n%s", html)
		}
	})

	t.Run("provider_custom_css_and_js", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
				"[[config]]\n  type = \"css\"\n  resource = \"https://cdn.example.test/ext.css\"\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script src=\"https://cdn.example.test/ext.js\"></script>'\n" +
				"+++\n",
		}, testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"custom\"\n[params.privacy.external]\n  script_type = \"text/plain\"\n  script_attr = \"data-cookieconsent\"\n  value_mode = \"category\"\n"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		dom := testkit.ParseHTML(html)
		if dom.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
			t.Fatal("custom CMP must not emit built-in banner")
		}
		foundCSSInjector, foundJS := false, false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("data-cookieconsent") == "external" && s.Attr("type") == "text/plain" {
				if strings.Contains(s.Text(), "https://cdn.example.test/ext.css") && strings.Contains(s.Text(), "createElement('link')") {
					foundCSSInjector = true
				}
				if s.Attr("src") == "https://cdn.example.test/ext.js" {
					foundJS = true
				}
			}
		}
		if !foundCSSInjector || !foundJS {
			t.Fatalf("custom CMP flags: cssInjector=%v js=%v\n%s", foundCSSInjector, foundJS, html)
		}
	})

	t.Run("preserves_custom_script_attributes_and_module_type", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script defer type=\"module\" id=\"plausible-mod\" data-domain=\"mysite.example\" data-api=\"/api/event\" referrerpolicy=\"no-referrer\" nomodule src=\"https://plausible.io/js/script.js\"></script>'\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script async data-website-id=\"umami-uuid\" src=\"https://cloud.umami.is/script.js\"></script>'\n" +
				"+++\n",
		}

		// Builtin mode: preserves custom attrs, stores type/id in data-consent-* to prevent duplicate IDs.
		builtinHTML := testkit.ReadPublicFile(t, testkit.BuildSite(t, files), "index.html")
		testkit.AssertBalancedHTML(t, builtinHTML, "builtin-attrs/index.html")
		builtinDOM := testkit.ParseHTML(builtinHTML)
		testkit.AssertUniqueIDs(t, builtinDOM, "builtin-attrs/index.html")

		var plausible, umami *testkit.HTMLNode
		for _, s := range builtinDOM.FindAll(testkit.Query{Tag: "script"}) {
			switch s.Attr("data-consent-src") {
			case "https://plausible.io/js/script.js":
				plausible = s
			case "https://cloud.umami.is/script.js":
				umami = s
			}
		}
		if plausible == nil || umami == nil {
			t.Fatalf("missing gated plausible or umami script in:\n%s", builtinHTML)
		}
		if plausible.Attr("type") != "text/plain" ||
			plausible.Attr("data-consent-type") != "module" ||
			plausible.Attr("data-consent-id") != "plausible-mod" ||
			plausible.HasAttr("id") ||
			plausible.Attr("data-domain") != "mysite.example" ||
			plausible.Attr("data-api") != "/api/event" ||
			plausible.Attr("referrerpolicy") != "no-referrer" ||
			!plausible.HasAttr("nomodule") ||
			plausible.Attr("data-consent-defer") != "true" {
			t.Fatalf("unexpected builtin plausible attrs: %+v", plausible.Attrs)
		}
		if umami.Attr("data-website-id") != "umami-uuid" || umami.Attr("data-consent-async") != "true" {
			t.Fatalf("unexpected builtin umami attrs: %+v", umami.Attrs)
		}

		// Custom CMP mode: preserves data-domain, data-website-id, id, and data-orig-type directly.
		customHTML := testkit.ReadPublicFile(t, testkit.BuildSite(t, files, testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
[params.privacy.external]
  script_type = "text/plain"
  script_attr = "data-cookieconsent"
  value_mode = "category"
`)), "index.html")
		customDOM := testkit.ParseHTML(customHTML)
		testkit.AssertUniqueIDs(t, customDOM, "custom-attrs/index.html")
		var cPlausible, cUmami *testkit.HTMLNode
		for _, s := range customDOM.FindAll(testkit.Query{Tag: "script"}) {
			switch s.Attr("src") {
			case "https://plausible.io/js/script.js":
				cPlausible = s
			case "https://cloud.umami.is/script.js":
				cUmami = s
			}
		}
		if cPlausible == nil || cPlausible.Attr("data-domain") != "mysite.example" ||
			cPlausible.Attr("id") != "plausible-mod" || cPlausible.Attr("data-orig-type") != "module" ||
			!cPlausible.HasAttr("nomodule") {
			t.Fatalf("unexpected custom CMP plausible attrs: %+v", cPlausible)
		}
		if cUmami == nil || cUmami.Attr("data-website-id") != "umami-uuid" {
			t.Fatalf("unexpected custom CMP umami attrs: %+v", cUmami)
		}
	})

	t.Run("multi_url_unquoted_and_non_script_gating", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script src=\"https://site.example.test/local.js\"></script><script src=\"https://plausible.io/js/script.js\"></script>'\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script src=https://cloud.umami.is/script.js></script>'\n" +
				"[[config]]\n  type = \"js\"\n  consent = \"analytics\"\n  block = true\n  html = '<img id=\"gated-pixel\" src=\"https://pixel.example.test/p.gif\" alt=\"\">'\n" +
				"[[config]]\n  type = \"js\"\n  html = '<script src=\"https://plausible.io/js/multi.js\"></script><script src=\"https://www.googletagmanager.com/gtag/js?id=G-9\"></script><img id=\"mixed-pixel\" src=\"https://pixel.example.test/m.gif\" alt=\"\">'\n" +
				"+++\n",
		}
		pub := testkit.BuildSite(t, files, testkit.WithBaseURL("https://site.example.test/"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "multi-url/index.html")
		dom := testkit.ParseHTML(html)

		// Zero live external scripts or tracking pixels.
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			src := s.Attr("src")
			if strings.Contains(src, "plausible.io") || strings.Contains(src, "umami.is") || strings.Contains(src, "googletagmanager.com") {
				t.Fatalf("external script leaked ungated: %+v", s.Attrs)
			}
		}
		if dom.FindOne(testkit.Query{ID: "gated-pixel"}) != nil || dom.FindOne(testkit.Query{ID: "mixed-pixel"}) != nil {
			t.Fatal("non-script tracking pixel must not be emitted live when gated")
		}

		// Verify per-script service classification for multi-service html snippet.
		sawPlausible, sawUmami, sawGA, sawPixelInjector, sawMixedInjector := false, false, false, false, false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("type") != "text/plain" {
				continue
			}
			switch {
			case s.Attr("data-consent-src") == "https://plausible.io/js/script.js" && s.Attr("data-consent-service") == "plausible":
				sawPlausible = true
			case s.Attr("data-consent-src") == "https://cloud.umami.is/script.js" && s.Attr("data-consent-service") == "umami":
				sawUmami = true
			case s.Attr("data-consent-src") == "https://www.googletagmanager.com/gtag/js?id=G-9" && s.Attr("data-consent-service") == "google-analytics":
				sawGA = true
			case strings.Contains(s.Text(), "gated-pixel") && s.Attr("data-consent-category") == "analytics":
				sawPixelInjector = true
			case strings.Contains(s.Text(), "mixed-pixel"):
				sawMixedInjector = true
			}
		}
		if !sawPlausible || !sawUmami || !sawGA || !sawPixelInjector || !sawMixedInjector {
			t.Fatalf("missing gated entries: plausible=%v umami=%v ga=%v pixel=%v mixed=%v",
				sawPlausible, sawUmami, sawGA, sawPixelInjector, sawMixedInjector)
		}

		// Head (block = true) must not contain <template> for non-script JS fallback.
		head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
		if head.FindOne(testkit.Query{Tag: "template"}) != nil {
			t.Fatal("block=true non-script type=js must use consent script injector, not <template> in <head>")
		}

		// Custom CMP mode must also gate non-script type=js markup cleanly.
		customHTML := testkit.ReadPublicFile(t, testkit.BuildSite(t, files,
			testkit.WithBaseURL("https://site.example.test/"),
			testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
[params.privacy.external]
  script_attr = "data-cookieconsent"
  value_mode = "category"
`)), "index.html")
		customDOM := testkit.ParseHTML(customHTML)
		if customDOM.FindOne(testkit.Query{ID: "gated-pixel"}) != nil || customDOM.FindOne(testkit.Query{ID: "mixed-pixel"}) != nil {
			t.Fatal("custom CMP mode must not emit live non-script pixels")
		}
	})
}
