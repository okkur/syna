package e2e

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var badTemplateArtifacts = []string{"zgotmplz", "<no value>", "%!(", "<nil>", "hugomore"}

func TestExampleSiteBuiltHTMLInvariants(t *testing.T) {
	checkHTMLDirInvariants(t, sharedPubDir, strings.TrimRight(sharedServer.BaseURL(), "/"), "shared")
}

func checkHTMLDirInvariants(t *testing.T, pubDir, baseOrigin, label string) {
	t.Helper()
	var htmlFiles []string
	if err := filepath.WalkDir(pubDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(p) == ".html" {
			htmlFiles = append(htmlFiles, p)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk %s pubDir: %v", label, err)
	}
	if len(htmlFiles) < 150 {
		t.Fatalf("expected at least 150 HTML files in %s pubDir, found %d", label, len(htmlFiles))
	}

	verBytes, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	wantThemeVersion := strings.TrimSpace(string(verBytes))

	type pageData struct {
		rel  string
		ids  map[string]bool
		refs [][2]string // [attr, val]
	}
	pages := make(map[string]pageData, len(htmlFiles))

	for _, fullPath := range htmlFiles {
		relPath, _ := filepath.Rel(pubDir, fullPath)
		rel := filepath.ToSlash(relPath)
		rawBytes, err := os.ReadFile(fullPath)
		if err != nil {
			t.Fatalf("%s read %s: %v", label, rel, err)
		}
		html := string(rawBytes)
		if err := testkit.CheckBalancedHTML(html); err != nil {
			t.Errorf("%s %s: unbalanced HTML: %v", label, rel, err)
		}
		low := strings.ToLower(html)
		for _, bad := range badTemplateArtifacts {
			if strings.Contains(low, bad) {
				t.Errorf("%s %s: contains template artifact %q", label, rel, bad)
			}
		}
		for _, legacyExt := range []string{"bootswatch.com", "wiki-devel.sugarlabs.org", "landing.mailerlite.com"} {
			if strings.Contains(low, legacyExt) {
				t.Errorf("%s %s: contains removed external demo host %q", label, rel, legacyExt)
			}
		}

		isDevPage := strings.HasPrefix(rel, "dev/")
		isGeneratedDevPage := strings.HasPrefix(rel, "dev/colors/") || strings.HasPrefix(rel, "dev/alignments/")
		dom := testkit.ParseHTML(html)
		allIDs := make(map[string]bool)
		seenIDs := make(map[string]string)
		labelFor := make(map[string]bool)
		var idRefs [][3]string // [tag, attr, targetID]
		var refs [][2]string   // [attr, val]
		var h1Count int
		var prevHeadingLevel int

		isHeadingTag := func(tag string) bool {
			switch tag {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				return true
			}
			return false
		}
		isInteractive := func(node *testkit.HTMLNode) bool {
			switch node.Tag {
			case "a":
				return node.HasAttr("href")
			case "button", "select", "textarea":
				return true
			case "input":
				return strings.ToLower(node.Attr("type")) != "hidden"
			}
			return strings.ToLower(node.Attr("role")) == "button"
		}
		var collectLabels func(n *testkit.HTMLNode)
		collectLabels = func(n *testkit.HTMLNode) {
			if n == nil || n.IsText {
				return
			}
			if n.Tag == "label" {
				if f := strings.TrimSpace(n.Attr("for")); f != "" {
					labelFor[f] = true
				}
			}
			for _, ch := range n.Children {
				collectLabels(ch)
			}
		}
		collectLabels(dom)
		var hasImgAlt func(n *testkit.HTMLNode) bool
		hasImgAlt = func(n *testkit.HTMLNode) bool {
			if n == nil || n.IsText {
				return false
			}
			if n.Tag == "img" && strings.TrimSpace(n.Attr("alt")) != "" {
				return true
			}
			for _, ch := range n.Children {
				if hasImgAlt(ch) {
					return true
				}
			}
			return false
		}
		hasAccName := func(n *testkit.HTMLNode) bool {
			if strings.TrimSpace(n.Attr("aria-label")) != "" ||
				strings.TrimSpace(n.Attr("aria-labelledby")) != "" ||
				strings.TrimSpace(n.Attr("title")) != "" ||
				strings.TrimSpace(n.Text()) != "" ||
				hasImgAlt(n) {
				return true
			}
			return false
		}

		var walk func(n *testkit.HTMLNode, inBody bool, noscriptDepth int, inLabel bool, inInteractive bool, inRoleBtn bool, inCodeOrRaw bool)
		walk = func(n *testkit.HTMLNode, inBody bool, noscriptDepth int, inLabel bool, inInteractive bool, inRoleBtn bool, inCodeOrRaw bool) {
			if n == nil {
				return
			}
			if n.IsText {
				if inBody && noscriptDepth == 0 && !inCodeOrRaw && strings.Contains(n.TextVal, "`") {
					t.Errorf("%s %s: stray literal backtick in visible prose outside <code>/<pre>: %q", label, rel, strings.TrimSpace(n.TextVal))
				}
				return
			}
			nextBody := inBody || n.Tag == "body"
			nextNS := noscriptDepth
			if nextBody && n.Tag == "noscript" {
				nextNS++
			}
			nextInLabel := inLabel || n.Tag == "label"
			nextInCodeOrRaw := inCodeOrRaw || n.Tag == "code" || n.Tag == "pre" || n.Tag == "script" || n.Tag == "style" || n.Tag == "textarea" || n.Tag == "template"
			if nextBody && nextNS > 0 && n.Tag == "style" {
				t.Errorf("%s %s: <style> found inside <noscript> in <body>", label, rel)
			}
			if !isDevPage && nextBody && isHeadingTag(n.Tag) {
				lvl := int(n.Tag[1] - '0')
				if lvl == 1 {
					h1Count++
				}
				if prevHeadingLevel > 0 && lvl > prevHeadingLevel+1 {
					t.Errorf("%s %s: heading hierarchy skip from <h%d> to <h%d> (%q)", label, rel, prevHeadingLevel, lvl, strings.TrimSpace(n.Text()))
				}
				prevHeadingLevel = lvl
				if inRoleBtn {
					t.Errorf("%s %s: heading <%s> nested inside [role=\"button\"]", label, rel, n.Tag)
				}
			}
			curInteractive := nextBody && nextNS == 0 && isInteractive(n)
			if curInteractive && inInteractive {
				t.Errorf("%s %s: nested interactive <%s> inside interactive ancestor", label, rel, n.Tag)
			}
			if nextBody && nextNS == 0 && n.Tag == "input" && n.HasAttr("aria-expanded") && strings.ToLower(n.Attr("role")) != "combobox" {
				t.Errorf("%s %s: <input> has prohibited aria-expanded without role=\"combobox\" (id=%q)", label, rel, n.ID())
			}
			if id := n.ID(); id != "" {
				allIDs[id] = true
				if prev, exists := seenIDs[id]; exists {
					bothHeadings := isHeadingTag(prev) && isHeadingTag(n.Tag)
					if !bothHeadings || !isGeneratedDevPage {
						t.Errorf("%s %s: duplicate id %q on <%s> and <%s>", label, rel, id, prev, n.Tag)
					}
				} else {
					seenIDs[id] = n.Tag
				}
			}
			if nextBody && nextNS == 0 {
				for _, refAttr := range []string{"aria-controls", "aria-labelledby", "aria-describedby"} {
					if v := strings.TrimSpace(n.Attr(refAttr)); v != "" {
						for _, tok := range strings.Fields(v) {
							idRefs = append(idRefs, [3]string{n.Tag, refAttr, tok})
						}
					}
				}
				if n.Tag == "label" {
					if v := strings.TrimSpace(n.Attr("for")); v != "" {
						idRefs = append(idRefs, [3]string{n.Tag, "for", v})
					}
				}
			}
			if n.Tag == "img" && !n.HasAttr("alt") {
				t.Errorf("%s %s: <img> missing alt attribute (src=%q)", label, rel, n.Attr("src"))
			}
			if nextBody && nextNS == 0 {
				if n.Tag == "a" && n.HasAttr("href") && strings.TrimSpace(n.Attr("href")) != "" {
					if !hasAccName(n) {
						t.Errorf("%s %s: <a> missing accessible name (href=%q)", label, rel, n.Attr("href"))
					}
					if n.Attr("target") == "_blank" {
						relTokens := strings.Fields(strings.ToLower(n.Attr("rel")))
						hasNoopener, hasNoreferrer := false, false
						for _, tok := range relTokens {
							if tok == "noopener" {
								hasNoopener = true
							} else if tok == "noreferrer" {
								hasNoreferrer = true
							}
						}
						if !hasNoopener || !hasNoreferrer {
							t.Errorf("%s %s: <a target=\"_blank\"> missing rel=\"noopener noreferrer\" (href=%q rel=%q)", label, rel, n.Attr("href"), n.Attr("rel"))
						}
					}
				}
				if n.Tag == "button" && !hasAccName(n) {
					t.Errorf("%s %s: <button> missing accessible name (id=%q class=%q)", label, rel, n.ID(), n.Attr("class"))
				}
				if n.Tag == "iframe" && strings.TrimSpace(n.Attr("title")) == "" {
					t.Errorf("%s %s: <iframe> missing non-empty title (src=%q)", label, rel, n.Attr("src"))
				}
				if (n.Tag == "input" && strings.ToLower(n.Attr("type")) != "hidden") || n.Tag == "textarea" || n.Tag == "select" {
					id := n.ID()
					hasLabel := nextInLabel || (id != "" && labelFor[id]) ||
						strings.TrimSpace(n.Attr("aria-label")) != "" ||
						strings.TrimSpace(n.Attr("aria-labelledby")) != "" ||
						strings.TrimSpace(n.Attr("title")) != ""
					if !hasLabel {
						t.Errorf("%s %s: <%s> missing accessible label (id=%q name=%q)", label, rel, n.Tag, id, n.Attr("name"))
					}
				}
			}
			if n.Tag == "i" {
				for _, faPrefix := range []string{"fa", "fas", "far", "fab", "fal", "fad", "fa-solid", "fa-regular", "fa-brands", "fa-light", "fa-duotone", "fa-thin", "fa-sharp"} {
					if n.HasClass(faPrefix) {
						hasHidden := n.Attr("aria-hidden") == "true"
						hasImgLabel := n.Attr("role") == "img" && strings.TrimSpace(n.Attr("aria-label")) != ""
						if !hasHidden && !hasImgLabel {
							t.Errorf("%s %s: Font Awesome <i> missing aria-hidden=\"true\" or role=\"img\" aria-label (class=%q)", label, rel, n.Attr("class"))
						}
						break
					}
				}
			}
			for _, attr := range []string{"src", "href"} {
				if n.HasAttr(attr) {
					val := strings.TrimSpace(n.Attr(attr))
					if val == "" {
						t.Errorf("%s %s: <%s> has empty %s attribute", label, rel, n.Tag, attr)
					} else {
						refs = append(refs, [2]string{attr, val})
					}
				}
			}
			nextInRoleBtn := inRoleBtn || (nextBody && nextNS == 0 && strings.ToLower(n.Attr("role")) == "button")
			for _, ch := range n.Children {
				walk(ch, nextBody, nextNS, nextInLabel, inInteractive || curInteractive, nextInRoleBtn, nextInCodeOrRaw)
			}
		}
		walk(dom, false, 0, false, false, false, false)
		isRedirectAlias := strings.Contains(low, `http-equiv="refresh"`) || strings.Contains(low, `http-equiv=refresh`)
		isStaticEmbed := strings.HasPrefix(rel, "embeds/")
		if !isRedirectAlias && !isStaticEmbed {
			verMeta := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "theme-version"}})
			if verMeta == nil || strings.TrimSpace(verMeta.Attr("content")) != wantThemeVersion {
				gotVer := ""
				if verMeta != nil {
					gotVer = verMeta.Attr("content")
				}
				t.Errorf("%s %s: meta[name=theme-version] content = %q, want %q", label, rel, gotVer, wantThemeVersion)
			}
		}
		if !isDevPage && !isRedirectAlias && h1Count != 1 {
			t.Errorf("%s %s: expected exactly 1 <h1>, found %d", label, rel, h1Count)
		}
		for _, ir := range idRefs {
			if !allIDs[ir[2]] {
				t.Errorf("%s %s: <%s %s=%q> references missing id", label, rel, ir[0], ir[1], ir[2])
			}
		}
		if strings.HasPrefix(rel, "fragments/") && strings.HasSuffix(rel, "/index.html") && strings.Count(rel, "/") == 2 {
			if body := dom.FindOne(testkit.Query{Tag: "body"}); body != nil {
				var topIDs []string
				topIDSet := make(map[string]bool)
				for _, ch := range body.ElementChildren() {
					if ch.HasClass("fragment") {
						if id := ch.ID(); id != "" {
							topIDs = append(topIDs, id)
							topIDSet[id] = true
						}
					}
				}
				for i, id := range topIDs {
					if i > 0 && strings.HasPrefix(topIDs[i-1], "code-") && strings.HasPrefix(id, "code-") {
						t.Errorf("%s %s: consecutive top-level code fragments %q and %q", label, rel, topIDs[i-1], id)
					}
					if stem, ok := strings.CutPrefix(id, "code-"); ok && topIDSet[stem] {
						if i == 0 || topIDs[i-1] != stem {
							prev := ""
							if i > 0 {
								prev = topIDs[i-1]
							}
							t.Errorf("%s %s: code fragment %q follows %q, expected %q", label, rel, id, prev, stem)
						}
					}
				}
			}
		}
		if rel == "docs/rss/index.html" {
			descMeta := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "description"}})
			if descMeta == nil {
				t.Errorf("%s %s: missing meta[name=description]", label, rel)
			} else {
				desc := descMeta.Attr("content")
				if strings.Contains(desc, "`") || strings.Contains(desc, "Fragment-Aware Metadata") {
					t.Errorf("%s %s: meta[name=description] appears corrupted by summary divider: %q", label, rel, desc)
				}
			}
			contentSec := dom.FindOne(testkit.Query{ID: "content"})
			var contentBody *testkit.HTMLNode
			if contentSec != nil {
				contentBody = contentSec.FindOne(testkit.Query{Class: "content-body"})
			}
			if contentBody == nil {
				t.Errorf("%s %s: missing #content .content-body", label, rel)
			} else {
				elems := contentBody.ElementChildren()
				h2Idx := -1
				for i, el := range elems {
					if el.Tag == "h2" && el.ID() == "fragment-aware-metadata" {
						h2Idx = i
						break
					}
				}
				if h2Idx < 0 || h2Idx+3 >= len(elems) {
					t.Errorf("%s %s: could not locate #fragment-aware-metadata followed by <p>, <ul>, <h2 id=\"head-autodiscovery\">", label, rel)
				} else {
					pEl, ulEl, nextH2 := elems[h2Idx+1], elems[h2Idx+2], elems[h2Idx+3]
					if pEl.Tag != "p" || ulEl.Tag != "ul" || nextH2.Tag != "h2" || nextH2.ID() != "head-autodiscovery" {
						t.Errorf("%s %s: unexpected siblings after #fragment-aware-metadata: <%s>, <%s>, <%s id=%q>",
							label, rel, pEl.Tag, ulEl.Tag, nextH2.Tag, nextH2.ID())
					} else {
						items := ulEl.ElementChildren()
						if len(items) != 7 {
							t.Errorf("%s %s: #fragment-aware-metadata <ul> has %d items, want 7", label, rel, len(items))
						} else {
							for i, li := range items {
								if li.Tag != "li" {
									t.Errorf("%s %s: #fragment-aware-metadata <ul> child[%d] is <%s>, want <li>", label, rel, i, li.Tag)
								}
							}
							foundMoreCode := false
							for _, codeEl := range items[2].FindAll(testkit.Query{Tag: "code"}) {
								if codeEl.Text() == "<!--more-->" {
									foundMoreCode = true
									break
								}
							}
							if !foundMoreCode {
								t.Errorf("%s %s: 3rd <li> under #fragment-aware-metadata missing <code><!--more--></code> (exact ASCII); got %q", label, rel, items[2].Text())
							}
						}
					}
				}
			}
		}
		pages[rel] = pageData{rel: rel, ids: allIDs, refs: refs}
	}

	for rel, pd := range pages {
		pageURL := "/" + rel
		if strings.HasSuffix(pageURL, "/index.html") {
			pageURL = strings.TrimSuffix(pageURL, "index.html")
		}
		baseU, err := url.Parse(baseOrigin + pageURL)
		if err != nil {
			t.Fatalf("%s parse base URL for %s: %v", label, rel, err)
		}
		isDevMissingImages := strings.HasPrefix(rel, "dev/missing-images/")
		isGeneratedDevPage := strings.HasPrefix(rel, "dev/colors/") || strings.HasPrefix(rel, "dev/alignments/")

		for _, ref := range pd.refs {
			rawVal := ref[1]
			lowVal := strings.ToLower(rawVal)
			if strings.HasPrefix(lowVal, "javascript:") {
				t.Errorf("%s %s: forbidden javascript: URL in %s=%q", label, rel, ref[0], rawVal)
				continue
			}
			if strings.ContainsAny(rawVal, " \t\r\n") {
				t.Errorf("%s %s: raw whitespace in URL %s=%q", label, rel, ref[0], rawVal)
				continue
			}
			if strings.Contains(rawVal, "//#") {
				t.Errorf("%s %s: malformed //# URL in %s=%q", label, rel, ref[0], rawVal)
				continue
			}
			if strings.HasPrefix(lowVal, "mailto:") ||
				strings.HasPrefix(lowVal, "tel:") ||
				strings.HasPrefix(lowVal, "data:") ||
				strings.HasPrefix(lowVal, "lightning:") ||
				strings.HasPrefix(lowVal, "blob:") ||
				strings.HasPrefix(rawVal, "//") {
				continue
			}
			u, err := url.Parse(rawVal)
			if err != nil {
				t.Errorf("%s %s: invalid URL %s=%q: %v", label, rel, ref[0], rawVal, err)
				continue
			}
			if strings.HasPrefix(rawVal, "http://") || strings.HasPrefix(rawVal, "https://") {
				if !strings.HasPrefix(rawVal, baseOrigin) {
					continue
				}
			}
			resolved := baseU.ResolveReference(u)
			if !strings.HasPrefix(resolved.String(), baseOrigin) {
				continue
			}
			unescPath, err := url.PathUnescape(resolved.Path)
			if err != nil {
				unescPath = resolved.Path
			}
			cleanPath := strings.TrimPrefix(path.Clean("/"+unescPath), "/")
			if strings.HasPrefix(cleanPath, "__mock__/") {
				continue
			}
			cand1 := filepath.Join(pubDir, filepath.FromSlash(cleanPath))
			cand2 := filepath.Join(pubDir, filepath.FromSlash(cleanPath), "index.html")
			var targetRel string
			if info, err := os.Stat(cand1); err == nil && !info.IsDir() {
				if filepath.Ext(cand1) == ".html" {
					r, _ := filepath.Rel(pubDir, cand1)
					targetRel = filepath.ToSlash(r)
				}
			} else if info, err := os.Stat(cand2); err == nil && !info.IsDir() {
				r, _ := filepath.Rel(pubDir, cand2)
				targetRel = filepath.ToSlash(r)
			} else if !isDevMissingImages {
				t.Errorf("%s %s: broken local %s %q (resolved to %q)", label, rel, ref[0], rawVal, cleanPath)
				continue
			}

			if !isGeneratedDevPage && resolved.Fragment != "" && targetRel != "" {
				frag, err := url.PathUnescape(resolved.Fragment)
				if err != nil {
					frag = resolved.Fragment
				}
				if targetPage, ok := pages[targetRel]; ok && !targetPage.ids[frag] {
					if frag == "consent-settings" && targetPage.ids["syna-consent-dialog"] {
						continue
					}
					t.Errorf("%s %s: broken local anchor %q (id %q missing in %s)", label, rel, rawVal, frag, targetRel)
				}
			}
		}
	}
}

func TestExampleSiteMinifiedBuildNoArtifacts(t *testing.T) {
	pubDir, srv, err := testkit.BuildOfflineExampleSiteOpts(t.TempDir(), testkit.RepoRoot(), testkit.ExampleSiteOptions{
		Minify: true,
	})
	if err != nil {
		t.Fatalf("minified offline exampleSite build failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	checkHTMLDirInvariants(t, pubDir, strings.TrimRight(srv.BaseURL(), "/"), "minified")
}

func TestExampleSiteFragmentPagesLoadCleanly(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join(sharedPubDir, "fragments", "*", "index.html"))
	if err != nil {
		t.Fatalf("glob fragment pages: %v", err)
	}
	var gotNames []string
	for _, m := range matches {
		gotNames = append(gotNames, filepath.Base(filepath.Dir(m)))
	}
	slices.Sort(gotNames)
	var wantNames []string
	for _, frag := range testkit.DiscoverFragments(t) {
		if frag != "navigation" {
			wantNames = append(wantNames, frag)
		}
	}
	slices.Sort(wantNames)
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("exampleSite /fragments/*/ pages = %v (len=%d), want %v (len=%d)", gotNames, len(gotNames), wantNames, len(wantNames))
	}
	for _, m := range matches {
		name := filepath.Base(filepath.Dir(m))
		t.Run(name, func(t *testing.T) {
			b := newBrowser(t)
			b.Visit("/fragments/" + name + "/")
			var leaked []string
			b.Eval(`['fragmentName', 'messages'].filter((k) => typeof window[k] !== 'undefined')`, &leaked)
			if len(leaked) > 0 {
				t.Errorf("/fragments/%s/ leaked global JS variable(s): %v", name, leaked)
			}
			var metaDesc string
			b.Eval(`(() => { const m = document.querySelector('meta[name="description"]'); return m ? (m.getAttribute('content') || '') : ''; })()`, &metaDesc)
			if n := utf8.RuneCountInString(metaDesc); metaDesc == "" || n < 80 || n > 155 || !strings.HasSuffix(metaDesc, ".") {
				t.Errorf("/fragments/%s/ meta description invalid (len=%d): %q", name, n, metaDesc)
			}
			var brokenAnchors []string
			b.Eval(`Array.from(document.querySelectorAll('#index a[href^="#"]')).map(a => a.getAttribute('href').slice(1)).filter(id => id && !document.getElementById(id))`, &brokenAnchors)
			if len(brokenAnchors) > 0 {
				t.Errorf("/fragments/%s/ #index contains broken local anchor(s): %v", name, brokenAnchors)
			}
			var introState struct {
				HasIntro      bool `json:"hasIntro"`
				HasTitle      bool `json:"hasTitle"`
				SubtitleCount int  `json:"subtitleCount"`
			}
			b.Eval(`(() => {
				const intro = document.querySelector('section#index.content-fragment');
				return {
					hasIntro: Boolean(intro),
					hasTitle: Boolean(intro && intro.querySelector('.title h1, .title h2')),
					subtitleCount: intro ? intro.querySelectorAll('.subtitle-container').length : -1,
				};
			})()`, &introState)
			if !introState.HasIntro || !introState.HasTitle || introState.SubtitleCount != 0 {
				t.Errorf("/fragments/%s/ intro fragment invariant failed: %+v (want hasIntro=true hasTitle=true subtitleCount=0)", name, introState)
			}
			switch name {
			case "graph":
				var hasDemoSubtitle bool
				b.Eval(`document.querySelector('#graph .subtitle-container') !== null`, &hasDemoSubtitle)
				if !hasDemoSubtitle {
					t.Errorf("/fragments/graph/ expected live demo fragment #graph to render .subtitle-container")
				}
			case "stats":
				var hasDemoSubtitle bool
				b.Eval(`document.querySelector('#stats .subtitle-container') !== null`, &hasDemoSubtitle)
				if !hasDemoSubtitle {
					t.Errorf("/fragments/stats/ expected live demo fragment #stats to render .subtitle-container")
				}
			case "config":
				var primary string
				b.Eval(`getComputedStyle(document.documentElement).getPropertyValue('--syna-primary').trim()`, &primary)
				if primary != "#9a3412" {
					t.Errorf("/fragments/config/ expected local custom-theme.css --syna-primary=#9a3412, got %q", primary)
				}
				var cursorState struct {
					InlineCursor   string `json:"inlineCursor"`
					ComputedCursor string `json:"computedCursor"`
					DecodedCursor  string `json:"decodedCursor"`
					CodeSnippet    string `json:"codeSnippet"`
				}
				b.Eval(`(() => {
					const inlineCursor = document.body.style.cursor || '';
					const computedCursor = getComputedStyle(document.body).cursor || '';
					let decodedCursor = computedCursor;
					try { decodedCursor = decodeURIComponent(computedCursor); } catch (_) {}
					const codeEl = document.querySelector('#code-config pre code') || document.querySelector('details pre code');
					return {
						inlineCursor,
						computedCursor,
						decodedCursor,
						codeSnippet: codeEl ? codeEl.textContent : ''
					};
				})()`, &cursorState)
				if !strings.Contains(cursorState.InlineCursor, "data:image/svg+xml") || !strings.Contains(cursorState.ComputedCursor, "data:image/svg+xml") {
					t.Errorf("/fragments/config/ expected inline SVG data URI cursor, got inline=%q computed=%q", cursorState.InlineCursor, cursorState.ComputedCursor)
				}
				if !strings.Contains(strings.ToLower(cursorState.DecodedCursor), "fill='#dc1200'") {
					t.Errorf("/fragments/config/ expected red (#dc1200) custom cursor, got computed=%q (decoded=%q)", cursorState.ComputedCursor, cursorState.DecodedCursor)
				}
				if !strings.Contains(cursorState.CodeSnippet, "fill=%27%23dc1200%27") || strings.Contains(cursorState.CodeSnippet, "%23222") {
					t.Errorf("/fragments/config/ expected code-config snippet to match red cursor %q, got %q", "fill=%27%23dc1200%27", cursorState.CodeSnippet)
				}
			case "embed":
				var embedState struct {
					HasLocalForm      bool   `json:"hasLocalForm"`
					LiveYouTubeCount  int    `json:"liveYouTubeCount"`
					TplYouTubeSrc     string `json:"tplYouTubeSrc"`
				}
				b.Eval(`(() => {
					const local = document.querySelector('iframe[src="/embeds/newsletter.html"]');
					const liveYTs = document.querySelectorAll('iframe[src*="youtube-nocookie.com"]').length;
					const tpl = document.querySelector('[data-consent-facade][data-consent-service="youtube"] template[data-consent-template]');
					const yt = tpl && tpl.content ? tpl.content.querySelector('iframe[src*="youtube-nocookie.com"]') : null;
					const form = local && local.contentDocument && local.contentDocument.getElementById('newsletter-demo-form');
					return {
						hasLocalForm: Boolean(form),
						liveYouTubeCount: liveYTs,
						tplYouTubeSrc: yt ? yt.getAttribute('src') : ''
					};
				})()`, &embedState)
				if !embedState.HasLocalForm {
					t.Errorf("/fragments/embed/ expected local /embeds/newsletter.html iframe with #newsletter-demo-form")
				}
				if embedState.LiveYouTubeCount != 0 {
					t.Errorf("/fragments/embed/ must not render live YouTube iframe pre-consent, got %d", embedState.LiveYouTubeCount)
				}
				if embedState.TplYouTubeSrc != "https://www.youtube-nocookie.com/embed/lXpf4kIxygU?rel=0" {
					t.Errorf("/fragments/embed/ unexpected gated YouTube iframe src: %q", embedState.TplYouTubeSrc)
				}
			case "item":
				var itemState struct {
					HasBgLight      bool     `json:"hasBgLight"`
					HasBgDark       bool     `json:"hasBgDark"`
					HasLayer        bool     `json:"hasLayer"`
					BgURL           string   `json:"bgURL"`
					IDs             []string `json:"ids"`
					CodeSnippet     string   `json:"codeSnippet"`
					HasParallaxLink bool     `json:"hasParallaxLink"`
					CodeCount       int      `json:"codeCount"`
					Checks          []struct {
						Label   string  `json:"label"`
						Missing bool    `json:"missing"`
						Color   string  `json:"color"`
						Ratio   float64 `json:"ratio"`
					} `json:"checks"`
				}
				b.Eval(`(async () => {`+contrastHelpersJS+`
					const sampleBgCenter = async (bgEl) => {
						const raw = getComputedStyle(bgEl).backgroundImage || '';
						const m = raw.match(/url\(\s*(['"]?)(.*?)\1\s*\)/);
						if (!m || !m[2]) throw new Error('missing background-image url(): ' + raw);
						const img = new Image();
						await new Promise((resolve, reject) => {
							img.onload = resolve;
							img.onerror = () => reject(new Error('failed to load background image: ' + m[2]));
							img.src = m[2];
						});
						const canvas = document.createElement('canvas');
						canvas.width = 64;
						canvas.height = 32;
						const ctx = canvas.getContext('2d');
						ctx.drawImage(img, 0, 0, 64, 32);
						const data = ctx.getImageData(16, 8, 32, 16).data;
						let r = 0, g = 0, b = 0, count = 0;
						for (let i = 0; i < data.length; i += 4) {
							r += data[i]; g += data[i + 1]; b += data[i + 2];
							count++;
						}
						return { url: m[2], color: [r / count, g / count, b / count, 1] };
					};
					const checkContrast = (label, el, imgBg) => {
						if (!el) return { label, missing: true, color: '', ratio: 0 };
						const cs = getComputedStyle(el);
						const effBg = blend(parseRGBA(cs.backgroundColor), imgBg);
						const fg = blend(parseRGBA(cs.color), effBg);
						return { label, missing: false, color: cs.color, ratio: Math.round(ratio(fg, effBg) * 100) / 100 };
					};
					const wrap = document.querySelector('#item-parallax .container-fluid');
					const layer = document.querySelector('#item-parallax [data-parallax="50"] .fragment-bg-layer');
					const sampled = layer ? await sampleBgCenter(layer) : { url: '', color: [255, 255, 255, 1] };
					const codeEls = Array.from(document.querySelectorAll('#item-parallax p code'));
					const checks = [
						checkContrast('#item-parallax h2', document.querySelector('#item-parallax h2'), sampled.color),
						checkContrast('#item-parallax .h5', document.querySelector('#item-parallax .h5'), sampled.color),
						checkContrast('#item-parallax p', document.querySelector('#item-parallax p'), sampled.color),
					];
					codeEls.forEach((el, idx) => {
						checks.push(checkContrast('#item-parallax p code[' + idx + ']', el, sampled.color));
					});
					const codeEl = document.querySelector('#code-item-parallax pre code');
					return {
						hasBgLight: Boolean(wrap && wrap.classList.contains('bg-light')),
						hasBgDark: Boolean(wrap && wrap.classList.contains('bg-dark')),
						hasLayer: Boolean(layer),
						bgURL: sampled.url,
						ids: Array.from(document.querySelectorAll('body > .fragment')).map(el => el.id),
						codeSnippet: codeEl ? codeEl.textContent : '',
						hasParallaxLink: Boolean(document.querySelector('#index a[href$="#item-parallax"]')),
						codeCount: codeEls.length,
						checks,
					};
				})()`, &itemState)
				startIdx := slices.Index(itemState.IDs, "index")
				endIdx := slices.Index(itemState.IDs, "docs")
				wantOrder := []string{
					"index",
					"item_image-right", "code-item_image-right",
					"item_image-only", "code-item_image-only",
					"item_image-table-left", "code-item_image-table-left",
					"item_image-button-left", "code-item_image-button-left",
					"item_image-center", "code-item_image-center",
					"item_button-right", "code-item_button-right",
					"item_button-left", "code-item_button-left",
					"item_button-center", "code-item_button-center",
					"item_icon-right", "code-item_icon-right",
					"item_icon-left", "code-item_icon-left",
					"item_icon-center", "code-item_icon-center",
					"item-parallax", "code-item-parallax",
					"docs",
				}
				if startIdx < 0 || endIdx < startIdx {
					t.Errorf("/fragments/item/ missing expected index..docs fragment range in %v", itemState.IDs)
				} else if gotOrder := itemState.IDs[startIdx : endIdx+1]; !slices.Equal(gotOrder, wantOrder) {
					t.Errorf("/fragments/item/ fragment order mismatch:\ngot:  %v\nwant: %v", gotOrder, wantOrder)
				}
				if !strings.Contains(itemState.CodeSnippet, "weight = 200") || strings.Contains(itemState.CodeSnippet, "weight = 160") {
					t.Errorf("/fragments/item/ expected #code-item-parallax snippet to contain weight = 200 (and not 160), got %q", itemState.CodeSnippet)
				}
				if !itemState.HasParallaxLink {
					t.Errorf("/fragments/item/ expected #index to link to #item-parallax")
				}
				if !itemState.HasBgLight || itemState.HasBgDark || !itemState.HasLayer || !strings.Contains(itemState.BgURL, "header.jpg") {
					t.Errorf("/fragments/item/ unexpected #item-parallax wrapper state: %+v", itemState)
				}
				if itemState.CodeCount == 0 {
					t.Errorf("/fragments/item/ expected inline <code> elements inside #item-parallax p")
				}
				for _, c := range itemState.Checks {
					if c.Missing || c.Ratio < 4.5 {
						t.Errorf("/fragments/item/ %s contrast failed: %+v", c.Label, c)
					}
				}
				if !strings.Contains(itemState.CodeSnippet, `background = "light"`) || strings.Contains(itemState.CodeSnippet, `background = "dark"`) {
					t.Errorf("/fragments/item/ expected #code-item-parallax snippet to have background = \"light\", got %q", itemState.CodeSnippet)
				}
			case "hero":
				var heroState struct {
					HeroBgLight     bool   `json:"heroBgLight"`
					HeroBgSecondary bool   `json:"heroBgSecondary"`
					HeroBgURL       string `json:"heroBgURL"`
					ParBgDark       bool   `json:"parBgDark"`
					ParBgURL        string `json:"parBgURL"`
					CodeSnippet     string `json:"codeSnippet"`
					Checks          []struct {
						Label   string  `json:"label"`
						Missing bool    `json:"missing"`
						Color   string  `json:"color"`
						Ratio   float64 `json:"ratio"`
					} `json:"checks"`
				}
				b.Eval(`(async () => {`+contrastHelpersJS+`
					const sampleBgCenter = async (bgEl) => {
						const raw = getComputedStyle(bgEl).backgroundImage || '';
						const m = raw.match(/url\(\s*(['"]?)(.*?)\1\s*\)/);
						if (!m || !m[2]) throw new Error('missing background-image url(): ' + raw);
						const img = new Image();
						await new Promise((resolve, reject) => {
							img.onload = resolve;
							img.onerror = () => reject(new Error('failed to load background image: ' + m[2]));
							img.src = m[2];
						});
						const canvas = document.createElement('canvas');
						canvas.width = 64;
						canvas.height = 32;
						const ctx = canvas.getContext('2d');
						ctx.drawImage(img, 0, 0, 64, 32);
						const data = ctx.getImageData(16, 8, 32, 16).data;
						let r = 0, g = 0, b = 0, count = 0;
						for (let i = 0; i < data.length; i += 4) {
							r += data[i]; g += data[i + 1]; b += data[i + 2];
							count++;
						}
						return { url: m[2], color: [r / count, g / count, b / count, 1] };
					};
					const checkContrast = (label, el, imgBg) => {
						if (!el) return { label, missing: true, color: '', ratio: 0 };
						const cs = getComputedStyle(el);
						const effBg = blend(parseRGBA(cs.backgroundColor), imgBg);
						const fg = blend(parseRGBA(cs.color), effBg);
						return { label, missing: false, color: cs.color, ratio: Math.round(ratio(fg, effBg) * 100) / 100 };
					};
					const heroJumbo = document.querySelector('#hero .jumbotron.header-image');
					const parJumbo = document.querySelector('#hero-parallax .jumbotron.header-image');
					const heroSample = heroJumbo ? await sampleBgCenter(heroJumbo) : { url: '', color: [255, 255, 255, 1] };
					const parSample = parJumbo ? await sampleBgCenter(parJumbo) : { url: '', color: [0, 0, 0, 1] };
					const checks = [
						checkContrast('#hero .hero-subtitle', document.querySelector('#hero .hero-subtitle'), heroSample.color),
						checkContrast('#hero-parallax .hero-title', document.querySelector('#hero-parallax .hero-title'), parSample.color),
						checkContrast('#hero-parallax .hero-subtitle', document.querySelector('#hero-parallax .hero-subtitle'), parSample.color),
					];
					const codeEl = document.querySelector('#code-hero pre code');
					return {
						heroBgLight: Boolean(heroJumbo && heroJumbo.classList.contains('bg-light')),
						heroBgSecondary: Boolean(heroJumbo && heroJumbo.classList.contains('bg-secondary')),
						heroBgURL: heroSample.url,
						parBgDark: Boolean(parJumbo && parJumbo.classList.contains('bg-dark')),
						parBgURL: parSample.url,
						codeSnippet: codeEl ? codeEl.textContent : '',
						checks,
					};
				})()`, &heroState)
				if !heroState.HeroBgLight || heroState.HeroBgSecondary || !strings.Contains(heroState.HeroBgURL, "header.jpg") {
					t.Errorf("/fragments/hero/ unexpected #hero wrapper state: %+v", heroState)
				}
				if !heroState.ParBgDark || !strings.Contains(heroState.ParBgURL, "parallax.svg") {
					t.Errorf("/fragments/hero/ unexpected #hero-parallax wrapper state: %+v", heroState)
				}
				for _, c := range heroState.Checks {
					if c.Missing || c.Ratio < 4.5 {
						t.Errorf("/fragments/hero/ %s contrast failed: %+v", c.Label, c)
					}
				}
				if !strings.Contains(heroState.CodeSnippet, `background = "light"`) || strings.Contains(heroState.CodeSnippet, `background = "secondary"`) {
					t.Errorf("/fragments/hero/ expected #code-hero snippet to have background = \"light\", got %q", heroState.CodeSnippet)
				}
			}
		})
	}

	t.Run("site_routes_crawl", func(t *testing.T) {
		var routes []string
		for _, fixed := range []string{"/", "/about/", "/search/", "/categories/", "/tags/"} {
			routes = append(routes, fixed)
		}
		for _, glob := range []string{
			"docs/*/index.html",
			"blog/*/index.html",
			"dev/colors/dev-*/index.html",
		} {
			ms, _ := filepath.Glob(filepath.Join(sharedPubDir, filepath.FromSlash(glob)))
			for _, p := range ms {
				rel, _ := filepath.Rel(sharedPubDir, p)
				routes = append(routes, "/"+strings.TrimSuffix(filepath.ToSlash(rel), "index.html"))
			}
		}
		b := newBrowser(t)
		for _, route := range routes {
			b.Visit(route)
			var leaked []string
			b.Eval(`['fragmentName', 'messages'].filter((k) => typeof window[k] !== 'undefined')`, &leaked)
			if len(leaked) > 0 {
				t.Errorf("%s leaked global JS variable(s): %v", route, leaked)
			}
			if route == "/docs/rss/" {
				var rssState struct {
					OK       bool     `json:"ok"`
					Err      string   `json:"err"`
					LICount  int      `json:"liCount"`
					AllLI    bool     `json:"allLI"`
					HasMore  bool     `json:"hasMore"`
					StrayBTs []string `json:"strayBackticks"`
				}
				b.Eval(`(() => {
					const h2 = document.getElementById('fragment-aware-metadata');
					if (!h2) return { ok: false, err: 'missing #fragment-aware-metadata' };
					const p = h2.nextElementSibling;
					const ul = p ? p.nextElementSibling : null;
					const nextH2 = ul ? ul.nextElementSibling : null;
					if (!p || p.tagName !== 'P' || !ul || ul.tagName !== 'UL' || !nextH2 || nextH2.id !== 'head-autodiscovery') {
						return {
							ok: false,
							err: 'unexpected siblings: ' + [p && p.tagName, ul && ul.tagName, nextH2 && (nextH2.tagName + '#' + nextH2.id)].join(', ')
						};
					}
					const children = Array.from(ul.children);
					const allLI = children.every((el) => el.tagName === 'LI');
					const thirdLI = children[2];
					const hasMore = Boolean(thirdLI && Array.from(thirdLI.querySelectorAll('code')).some((c) => c.textContent === '<!--more-->'));
					const strayBackticks = [];
					const body = document.querySelector('#content .content-body');
					if (body) {
						const walker = document.createTreeWalker(body, NodeFilter.SHOW_TEXT);
						let node;
						while ((node = walker.nextNode())) {
							if (!node.nodeValue || !node.nodeValue.includes('\x60')) continue;
							const parent = node.parentElement;
							if (parent && parent.closest('code, pre, script, style, textarea')) continue;
							strayBackticks.push(node.nodeValue.trim());
						}
					}
					return { ok: true, err: '', liCount: children.length, allLI, hasMore, strayBackticks };
				})()`, &rssState)
				if !rssState.OK || rssState.LICount != 7 || !rssState.AllLI || !rssState.HasMore || len(rssState.StrayBTs) > 0 {
					t.Errorf("/docs/rss/ Fragment-Aware Metadata DOM invariant failed: %+v", rssState)
				}
			}
		}
		b.Visit("/404.html")
		var leaked404 []string
		b.Eval(`['fragmentName', 'messages'].filter((k) => typeof window[k] !== 'undefined')`, &leaked404)
		if len(leaked404) > 0 {
			t.Errorf("/404.html leaked global JS variable(s): %v", leaked404)
		}
		b.VisitStatus("/nonexistent-route-check/", 404)
	})
}

func TestMobileWordWrapLongUnbreakableTokens(t *testing.T) {
	const (
		longFQDN   = "very-long-internal-production-cluster-node-01.eu-central-1.microservices.example.org"
		longURL    = "https://very-long-internal-production-cluster.example.org/api/v2/deployments/0123456789abcdef0123456789abcdef/artifacts/manifest.json"
		longHash   = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		longInline = "sha256_e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855_digest"
		longPre    = "curl -sS https://very-long-internal-production-cluster.example.org/api/v2/deployments/0123456789abcdef0123456789abcdef/artifacts/manifest.json"
	)

	t.Run("SyntheticLongTokensAcrossFragments", func(t *testing.T) {
		extraCfg := `
[[menu.footer]]
  name = "Docs"
  url = "/posts/"
  weight = 10
`
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Wrap Test\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/content-main.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Main\"\n+++\n" +
				longFQDN + "\n\n" +
				"[" + longURL + "](" + longURL + ")\n\n" +
				"- " + longHash + "\n\n" +
				"1. " + longURL + "\n\n" +
				"> " + longFQDN + "\n\n" +
				"## " + longHash + "\n\n" +
				"Inline token `" + longInline + "` inside prose.\n\n" +
				"```sh\n" + longPre + "\n```\n\n" +
				"Syna renders internationalization cleanly on narrow viewports.\n",
			"content/_index/content-sidebar.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"With Sidebar\"\n" +
				"[sidebar]\n  align = \"left\"\n  title = \"Endpoint\"\n  content = \"" + longFQDN + "\"\n+++\n" +
				longURL + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/item.md": "+++\nfragment = \"item\"\nweight = 30\ntitle = \"Item\"\n+++\n" +
				longFQDN + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/items.md": "+++\nfragment = \"items\"\nweight = 40\ntitle = \"Items\"\n+++\n",
			"content/_index/items/i1.md": "+++\nweight = 10\ntitle = \"Item One\"\n+++\n" +
				longURL + "\n\n" +
				"- " + longHash + "\n",
			"content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/p1.md": "+++\nfragment = \"content\"\ntitle = \"Post One\"\ndate = \"2025-02-01\"\n+++\n" +
				longFQDN + "\n\n" +
				"- " + longHash + "\n",
			"content/posts/p2.md": "+++\nfragment = \"content\"\ntitle = \"Post Two\"\ndate = \"2025-01-01\"\n+++\n" +
				longFQDN + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/list-plain.md": "+++\nfragment = \"list\"\nweight = 50\nsection = \"posts\"\nlayout = \"list\"\n+++\n",
			"content/_index/list-tiled.md": "+++\nfragment = \"list\"\nweight = 60\nsection = \"posts\"\nlayout = \"tiles\"\n+++\n",
			"content/_index/faq.md":        "+++\nfragment = \"faq\"\nweight = 70\ntitle = \"FAQ\"\n+++\n",
			"content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Endpoint details\"\n+++\n" +
				longURL + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/author.md": "+++\nfragment = \"author\"\nweight = 80\nname = \"Jane Doe\"\n+++\n" +
				longFQDN + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/member.md": "+++\nfragment = \"member\"\nweight = 90\ntitle = \"Team\"\n+++\n",
			"content/_index/member/m1.md": "+++\nweight = 10\ntitle = \"Alice\"\nposition = \"SRE\"\n+++\n" +
				longURL + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/member/m2.md": "+++\nweight = 20\ntitle = \"Bob\"\nposition = \"Dev\"\n+++\n" +
				longURL + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 100\ntitle = \"Pricing\"\n+++\n" +
				longFQDN + "\n",
			"content/_index/pricing/p1.md": "+++\nweight = 10\ntitle = \"Starter\"\nprice = \"$10\"\nbutton_text = \"Buy\"\nbutton_url = \"#pricing\"\n" +
				"[[features]]\n  icon = \"fas fa-check\"\n  text = \"" + longURL + "\"\n+++\n",
			"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 120\nmenu_title = \"Links\"\n+++\n" +
				longFQDN + "\n\n" +
				"- " + longHash + "\n",
			"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 5\ntitle = \"" + longFQDN + "\"\nsubtitle = \"" + longURL + "\"\n+++\n",
			"content/_index/stats.md": "+++\nfragment = \"stats\"\nweight = 112\ntitle = \"Stats\"\n" +
				"[[metrics]]\n  value = \"99.9%\"\n  label = \"" + longFQDN + "\"\n  description = \"" + longURL + "\"\n+++\n",
			"content/_index/carousel.md": "+++\nfragment = \"carousel\"\nweight = 114\ntitle = \"Slides\"\n+++\n",
			"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"" + longFQDN + "\"\n+++\n" + longURL + "\n",
			"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 116\ntitle = \"Actions\"\nsubtitle = \"" + longFQDN + "\"\n" +
				"[[buttons]]\n  text = \"Open\"\n  url = \"#buttons\"\n+++\n",
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 118\ntitle = \"" + longFQDN + "\"\n" +
				"[fields.email]\n  text = \"Email\"\n+++\n",
			"content/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 119\ntitle = \"Lightning\"\n" +
				"offer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		}, extraCfg)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#content-main .content-body", 1)

		checkNoHorizontalOverflow := func(label string) {
			t.Helper()
			var res struct {
				ScrollWidth int      `json:"scrollWidth"`
				InnerWidth  int      `json:"innerWidth"`
				Overflows   []string `json:"overflows"`
			}
			b.Eval(`(() => {
				const vw = window.innerWidth;
				const overflows = [];
				for (const el of document.querySelectorAll('section.fragment, section.fragment p, section.fragment li, section.fragment a, section.fragment .content-body, section.fragment .card, section.fragment h1, section.fragment h2, section.fragment h3, section.fragment h4, section.fragment h5, section.fragment .h5, header.fragment, header.fragment h1, header.fragment p, footer.fragment, footer.fragment p, footer.fragment li, footer.fragment .col-md')) {
					const cs = getComputedStyle(el);
					if (cs.display === 'none' || cs.visibility === 'hidden') continue;
					const r = el.getBoundingClientRect();
					if (r.width === 0 || r.height === 0) continue;
					if (r.right > vw + 0.5) {
						const sec = el.closest('[id]');
						overflows.push((sec ? '#' + sec.id + ' ' : '') + el.tagName.toLowerCase() + (el.id ? '#' + el.id : '') + (el.className && typeof el.className === 'string' ? '.' + el.className.trim().split(/\s+/).slice(0, 2).join('.') : '') + ' right=' + r.right.toFixed(1) + ' > ' + vw);
					}
					if (overflows.length >= 15) break;
				}
				return {
					scrollWidth: document.documentElement.scrollWidth,
					innerWidth: vw,
					overflows,
				};
			})()`, &res)
			if res.ScrollWidth > res.InnerWidth || len(res.Overflows) > 0 {
				t.Fatalf("%s: horizontal overflow scrollWidth=%d innerWidth=%d elements=%v", label, res.ScrollWidth, res.InnerWidth, res.Overflows)
			}
		}

		for _, vp := range [][2]int{{375, 667}, {320, 568}, {1280, 900}} {
			b.SetViewport(vp[0], vp[1])
			var styles []string
			b.Eval(`(() => {
				const sels = [
					'#content-main .content-body',
					'#content-main .content-body p',
					'#content-main .content-body li',
					'#item p',
					'#item li',
					'#items p',
					'#faq .card-body p',
					'#author p',
					'#footer p',
					'#footer li',
				];
				const bad = [];
				for (const sel of sels) {
					const el = document.querySelector(sel);
					if (!el) {
						bad.push(sel + ': missing');
						continue;
					}
					const ow = getComputedStyle(el).overflowWrap;
					if (ow !== 'break-word') {
						bad.push(sel + ': overflowWrap=' + ow);
					}
				}
				return bad;
			})()`, &styles)
			if len(styles) > 0 {
				t.Fatalf("viewport %dx%d: overflow-wrap check failed: %v", vp[0], vp[1], styles)
			}
			checkNoHorizontalOverflow(fmt.Sprintf("viewport %dx%d", vp[0], vp[1]))
		}

		b.SetViewport(375, 667)
		var wrapErrors []string
		b.Eval(fmt.Sprintf(`(() => {
			const vw = window.innerWidth;
			const tokens = [%q, %q, %q];
			const sections = [
				'#content-main',
				'#content-sidebar',
				'#item',
				'#items',
				'#list-plain',
				'#list-tiled',
				'#author',
				'#member',
				'#pricing',
				'#footer',
			];
			const errs = [];
			for (const secSel of sections) {
				const sec = document.querySelector(secSel);
				if (!sec) {
					errs.push(secSel + ': missing');
					continue;
				}
				const els = Array.from(sec.querySelectorAll('p, li, a'));
				const matching = els.filter(el => tokens.some(tok => (el.textContent || '').includes(tok)));
				if (matching.length === 0) {
					errs.push(secSel + ': no matching long-token element');
					continue;
				}
				for (const el of matching) {
					const r = el.getBoundingClientRect();
					if (r.right > vw + 0.5) {
						errs.push(secSel + ' ' + el.tagName.toLowerCase() + ' right=' + r.right.toFixed(1) + ' > ' + vw);
					}
					const cs = getComputedStyle(el);
					const lh = parseFloat(cs.lineHeight) || parseFloat(cs.fontSize) * 1.2;
					if (el.tagName === 'P' || el.tagName === 'LI') {
						if (!(r.height > lh * 1.5)) {
							errs.push(secSel + ' ' + el.tagName.toLowerCase() + ' did not wrap: height=' + r.height.toFixed(1) + ' lineHeight=' + lh.toFixed(1) + ' text=' + el.textContent.trim().slice(0, 40));
						}
					}
				}
			}
			return errs;
		})()`, longFQDN, longURL, longHash), &wrapErrors)
		if len(wrapErrors) > 0 {
			t.Fatalf("375x667 long-token wrapping checks failed: %v", wrapErrors)
		}

		// Normal words must not break mid-word.
		var normalWordRects int
		b.Eval(`(() => {
			const word = 'internationalization';
			const p = Array.from(document.querySelectorAll('#content-main .content-body p')).find(el => el.textContent.includes(word));
			if (!p) return -1;
			const walker = document.createTreeWalker(p, NodeFilter.SHOW_TEXT);
			let node;
			while ((node = walker.nextNode())) {
				const idx = node.textContent.indexOf(word);
				if (idx >= 0) {
					const range = document.createRange();
					range.setStart(node, idx);
					range.setEnd(node, idx + word.length);
					return range.getClientRects().length;
				}
			}
			return -1;
		})()`, &normalWordRects)
		if normalWordRects != 1 {
			t.Fatalf("expected normal word %q to stay on 1 line (1 client rect), got %d", "internationalization", normalWordRects)
		}

		// Fenced pre blocks keep horizontal scrolling instead of breaking lines or overflowing the viewport.
		var preSt struct {
			OverflowX   string  `json:"overflowX"`
			ScrollWidth int     `json:"scrollWidth"`
			ClientWidth int     `json:"clientWidth"`
			Right       float64 `json:"right"`
			InnerWidth  float64 `json:"innerWidth"`
		}
		b.Eval(`(() => {
			const pre = document.querySelector('#content-main pre');
			if (!pre) return { overflowX: 'missing' };
			return {
				overflowX: getComputedStyle(pre).overflowX,
				scrollWidth: pre.scrollWidth,
				clientWidth: pre.clientWidth,
				right: pre.getBoundingClientRect().right,
				innerWidth: window.innerWidth,
			};
		})()`, &preSt)
		if preSt.OverflowX != "auto" || !(preSt.ScrollWidth > preSt.ClientWidth) || preSt.Right > preSt.InnerWidth+0.5 {
			t.Fatalf("unexpected #content-main pre mobile scroll state: %+v", preSt)
		}

		// Expand FAQ and verify its answer <p> and <li> wrap without horizontal overflow.
		b.Click(`#faq [data-toggle="collapse"]`)
		b.WaitHasClass(`#faq .collapse`, "show")
		b.WaitUntil("FAQ answer expanded and wrapped", 0, func() (bool, string) {
			var faqSt struct {
				ScrollWidth int      `json:"scrollWidth"`
				InnerWidth  int      `json:"innerWidth"`
				Errs        []string `json:"errs"`
			}
			b.Eval(`(() => {
				const vw = window.innerWidth;
				const errs = [];
				for (const el of document.querySelectorAll('#faq .collapse.show .card-body p, #faq .collapse.show .card-body li')) {
					const r = el.getBoundingClientRect();
					const cs = getComputedStyle(el);
					const lh = parseFloat(cs.lineHeight) || parseFloat(cs.fontSize) * 1.2;
					if (r.right > vw + 0.5) {
						errs.push(el.tagName.toLowerCase() + ' right=' + r.right.toFixed(1) + ' > ' + vw);
					}
					if (!(r.height > lh * 1.5)) {
						errs.push(el.tagName.toLowerCase() + ' height=' + r.height.toFixed(1) + ' <= 1.5*' + lh.toFixed(1));
					}
				}
				return {
					scrollWidth: document.documentElement.scrollWidth,
					innerWidth: vw,
					errs,
				};
			})()`, &faqSt)
			return faqSt.ScrollWidth <= faqSt.InnerWidth && len(faqSt.Errs) == 0,
				fmt.Sprintf("scrollWidth=%d innerWidth=%d errs=%v", faqSt.ScrollWidth, faqSt.InnerWidth, faqSt.Errs)
		})
	})

	t.Run("ExampleSiteContentBodyComputedStyleAndMobileNoOverflow", func(t *testing.T) {
		b := newBrowser(t)
		for _, route := range []string{"/docs/installation/", "/fragments/content/"} {
			b.Visit(route)
			b.SetViewport(375, 667)
			b.WaitCountGreaterThan(".content-body", 0)
			var res struct {
				ScrollWidth int      `json:"scrollWidth"`
				InnerWidth  int      `json:"innerWidth"`
				BadStyles   []string `json:"badStyles"`
			}
			b.Eval(`(() => {
				const badStyles = [];
				for (const sel of ['.content-body', '.fragment p', '.fragment li']) {
					const el = document.querySelector(sel);
					if (!el) {
						badStyles.push(sel + ': missing');
						continue;
					}
					const ow = getComputedStyle(el).overflowWrap;
					if (ow !== 'break-word') {
						badStyles.push(sel + ': overflowWrap=' + ow);
					}
				}
				return {
					scrollWidth: document.documentElement.scrollWidth,
					innerWidth: window.innerWidth,
					badStyles,
				};
			})()`, &res)
			if len(res.BadStyles) > 0 || res.ScrollWidth > res.InnerWidth {
				t.Fatalf("%s at 375x667 failed word-wrap/overflow invariant: scrollWidth=%d innerWidth=%d badStyles=%v",
					route, res.ScrollWidth, res.InnerWidth, res.BadStyles)
			}
		}
	})
}
