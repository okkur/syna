package fragments

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func allFragmentNames(t *testing.T) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "*.html"))
	if err != nil || len(matches) < 30 {
		t.Fatalf("glob fragments: %v (count=%d)", err, len(matches))
	}
	var names []string
	for _, m := range matches {
		name := strings.TrimSuffix(filepath.Base(m), ".html")
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// fragmentFixture writes a minimal valid fragment file (plus any required subitems/assets)
// into files/binFiles at content/_index/<filename>.md.
func fragmentFixture(files map[string]string, binFiles map[string][]byte, frag, fileBase string, weight int, extraFM string) {
	dir := "content/_index/" + fileBase
	switch frag {
	case "config":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\n%s+++\n", frag, weight, extraFM)
	case "404":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Not Found %s\"\n[asset]\n  image = \"logo.svg\"\n  text = \"Logo\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "nav", "navigation":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Nav %s\"\nsearch = true\n[asset]\n  text = \"Brand\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "carousel", "faq", "items", "member", "portfolio", "pricing", "stats":
		files[dir+"/index.md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Title %s\"\n%s+++\n", frag, weight, fileBase, extraFM)
		subExtra := ""
		switch frag {
		case "portfolio":
			subExtra = "modal = true\n[asset]\n  image = \"sample.png\"\n  text = \"Sample\"\n"
			binFiles[dir+"/sample.png"] = testkit.PNG1x1
		case "stats":
			subExtra = "value = \"42\"\nlabel = \"Metric\"\n"
		case "pricing":
			subExtra = "price = \"$10\"\nbutton_text = \"Buy\"\n"
		case "member":
			subExtra = "position = \"Role\"\n"
		}
		files[dir+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = \"Sub One %s\"\n%s+++\nSub body one.\n", fileBase, subExtra)
		files[dir+"/item2.md"] = fmt.Sprintf("+++\nweight = 20\ntitle = \"Sub Two %s\"\n%s+++\nSub body two.\n", fileBase, subExtra)
	case "embed":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Embed %s\"\nmedia_source = \"embeds/test.html\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "events_github":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Events %s\"\nrepo = \"okkur/syna\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "repositories_github":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Repos %s\"\nuser = \"okkur\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "bitcoin-lightning":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"LN %s\"\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "stripe":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Stripe %s\"\nbuy_button_id = \"buy_btn_test\"\npublishable_key = \"pk_test_123\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "contact":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Contact %s\"\npost_url = \"https://example.test/submit\"\n[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Message\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "buttons":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Buttons %s\"\n[[buttons]]\n  text = \"Go\"\n  url = \"#top\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "table":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Table %s\"\n[header]\n  [[header.values]]\n    text = \"Col\"\n[[rows]]\n  [[rows.values]]\n    text = \"Val\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "cookie":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Cookie %s\"\nposition = \"static\"\n%s+++\nCookie notice.\n", frag, weight, fileBase, extraFM)
	case "list":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"List %s\"\nsection = \"posts\"\ncollapsible = true\n%s+++\n", frag, weight, fileBase, extraFM)
	case "section_nav":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"SecNav %s\"\nsection = \"posts\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "editor":
		files[dir+"/index.md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Editor %s\"\n%s+++\n", frag, weight, fileBase, extraFM)
		files[dir+"/schema.json"] = `{"type":"object","properties":{"name":{"type":"string"}}}`
		files[dir+"/ui.json"] = `{}`
	case "graph":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Graph %s\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "toc":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"TOC %s\"\n%s+++\n", frag, weight, fileBase, extraFM)
	case "author":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\nname = \"Author %s\"\n%s+++\nBio text.\n", frag, weight, fileBase, extraFM)
	case "hero":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Hero %s\"\n%s+++\n", frag, weight, fileBase, extraFM)
	default:
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Title %s\"\n%s+++\nBody %s.\n", frag, weight, fileBase, extraFM, fileBase)
	}
}

func basePostsForMatrix(files map[string]string) {
	files["content/_index.md"] = "+++\ntitle = \"Matrix Home\"\n+++\n"
	files["content/_index/index.md"] = "+++\nheadless = true\n+++\n"
	files["content/posts/_index.md"] = "+++\ntitle = \"Posts\"\n+++\n"
	files["content/posts/p1.md"] = "+++\nfragment = \"content\"\ntitle = \"Post One\"\ndate = \"2025-01-01\"\n+++\nBody one.\n"
	files["content/posts/p2.md"] = "+++\nfragment = \"content\"\ntitle = \"Post Two\"\ndate = \"2025-01-02\"\n+++\nBody two.\n"
	files["static/embeds/test.html"] = "<!doctype html><html><title>Embed</title><body>ok</body></html>"
	files["static/images/logo.svg"] = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"></svg>`
}

func assertNoBadArtifacts(t *testing.T, html, label string) {
	t.Helper()
	low := strings.ToLower(html)
	for _, bad := range []string{"zgotmplz", "<no value>", "%!(", "<nil>"} {
		if strings.Contains(low, bad) {
			t.Errorf("%s contains template artifact %q", label, bad)
		}
	}
}

func TestAllFragmentsMatrix(t *testing.T) {
	t.Parallel()
	frags := allFragmentNames(t)

	t.Run("HeadingsAndTitlePage", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		for i, f := range frags {
			if f == "404" {
				// 404.html unconditionally emits <h1> for the 404 page; skip in normal heading-outline matrix.
				continue
			}
			extra := ""
			w := (i + 1) * 10
			if f == "hero" {
				extra = "title_page = true\n"
				w = 5
			}
			fragmentFixture(files, binFiles, f, "h-"+f, w, extra)
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "headings matrix")
		assertNoBadArtifacts(t, html, "headings matrix")
		dom := testkit.ParseHTML(html)
		h1s := 0
		prev := 0
		var walk func(*testkit.HTMLNode, bool)
		walk = func(n *testkit.HTMLNode, inBody bool) {
			if n == nil || n.IsText {
				return
			}
			nb := inBody || n.Tag == "body"
			if nb && len(n.Tag) == 2 && n.Tag[0] == 'h' && n.Tag[1] >= '1' && n.Tag[1] <= '6' {
				lvl := int(n.Tag[1] - '0')
				if lvl == 1 {
					h1s++
				}
				if prev > 0 && lvl > prev+1 {
					t.Errorf("heading skip h%d -> h%d (%q)", prev, lvl, strings.TrimSpace(n.Text()))
				}
				prev = lvl
			}
			for _, ch := range n.Children {
				walk(ch, nb)
			}
		}
		walk(dom, false)
		if h1s != 1 {
			t.Errorf("expected exactly 1 <h1> across all-fragment page, got %d", h1s)
		}
	})

	t.Run("DisableJS", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		for i, f := range frags {
			fragmentFixture(files, binFiles, f, "nojs-"+f, (i+1)*10, "")
		}
		cfg := "\n[params]\n  disable_js = true\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(cfg))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "disable_js matrix")
		assertNoBadArtifacts(t, html, "disable_js matrix")
		if strings.Contains(html, "syna-main.") || strings.Contains(html, "syna-collapse.") || strings.Contains(html, "syna-carousel.") {
			t.Errorf("disable_js = true emitted Syna JS bundle reference")
		}
		dom := testkit.ParseHTML(html)
		for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"data-toggle"}}) {
			t.Errorf("disable_js = true left data-toggle=%q on <%s id=%q>", el.Attr("data-toggle"), el.Tag, el.ID())
		}
	})

	t.Run("SubpathAndRelativeURLs", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		for i, f := range frags {
			fragmentFixture(files, binFiles, f, "rel-"+f, (i+1)*10, "")
		}
		cfg := "\nrelativeURLs = true\ncanonifyURLs = false\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
			"\n[[menu.main]]\n  name = \"Posts\"\n  url = \"/posts/\"\n  weight = 10\n" +
			"\n[[menu.footer]]\n  name = \"Posts\"\n  url = \"/posts/\"\n  weight = 10\n" +
			"\n[[menu.footer_social]]\n  name = \"Home\"\n  pre = \"fas fa-home\"\n  url = \"/\"\n  weight = 10\n"
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithBaseURL("https://example.test/sub/"), testkit.WithExtraConfig(cfg))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "subpath+relativeURLs matrix")
		assertNoBadArtifacts(t, html, "subpath+relativeURLs matrix")
		dom := testkit.ParseHTML(html)
		for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"href"}}) {
			if u := el.Attr("href"); strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") && !strings.HasPrefix(u, "/sub/") && u != "/sub" {
				t.Errorf("subpath/relativeURLs leaked unprefixed root-relative href=%q on <%s>", u, el.Tag)
			}
		}
		for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"src"}}) {
			if u := el.Attr("src"); strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") && !strings.HasPrefix(u, "/sub/") && u != "/sub" {
				t.Errorf("subpath/relativeURLs leaked unprefixed root-relative src=%q on <%s>", u, el.Tag)
			}
		}
	})

	t.Run("MultiInstanceUniqueIDsAndIDREFs", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		for i, f := range frags {
			fragmentFixture(files, binFiles, f, "m1-"+f, (i+1)*10, "")
			fragmentFixture(files, binFiles, f, "m2-"+f, 1000+(i+1)*10, "")
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "multi-instance matrix")
		assertNoBadArtifacts(t, html, "multi-instance matrix")
		dom := testkit.ParseHTML(html)
		seen := map[string]string{}
		var refs [][3]string
		var walk func(*testkit.HTMLNode)
		walk = func(n *testkit.HTMLNode) {
			if n == nil || n.IsText {
				return
			}
			if id := n.ID(); id != "" {
				if prev, dup := seen[id]; dup {
					t.Errorf("duplicate ID %q on <%s> and <%s>", id, prev, n.Tag)
				}
				seen[id] = n.Tag
			}
			for _, a := range []string{"aria-controls", "aria-labelledby", "aria-describedby"} {
				for _, tok := range strings.Fields(n.Attr(a)) {
					refs = append(refs, [3]string{n.Tag, a, tok})
				}
			}
			if n.Tag == "label" && n.Attr("for") != "" {
				refs = append(refs, [3]string{n.Tag, "for", n.Attr("for")})
			}
			for _, ch := range n.Children {
				walk(ch)
			}
		}
		walk(dom)
		for _, r := range refs {
			if _, ok := seen[r[2]]; !ok {
				t.Errorf("<%s %s=%q> references missing ID", r[0], r[1], r[2])
			}
		}
	})

	t.Run("SpecialCharAndDigitLeadingIDs", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		for i, f := range []string{"hero", "nav", "faq", "editor", "list", "contact", "pricing", "graph", "search", "carousel", "bitcoin-lightning"} {
			fragmentFixture(files, binFiles, f, fmt.Sprintf("%d.%s item", i+1, f), (i+1)*10, "")
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "special char IDs")
		assertNoBadArtifacts(t, html, "special char IDs")
		dom := testkit.ParseHTML(html)
		reBadID := regexp.MustCompile(`[\s+:()@\[\]]`)
		for _, n := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
			if id := n.ID(); reBadID.MatchString(id) {
				t.Errorf("unsanitized id %q on <%s>", id, n.Tag)
			}
		}
	})

	t.Run("AllFragmentsInSlot", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		files["content/_index/host.md"] = "+++\nfragment = \"content\"\nweight = 100\nbackground = \"dark\"\ntitle = \"Host Page\"\n+++\nHost body.\n"
		idx := 0
		for _, f := range frags {
			if f == "config" || f == "navigation" {
				continue
			}
			idx++
			extra := ""
			if f == "nav" {
				extra += "sticky = true\n[breadcrumb]\n  display = true\n"
			} else if f == "hero" {
				extra += "[header]\n  image = \"logo.svg\"\n"
			}
			fileBase := fmt.Sprintf("slot_%02d_%s", idx, strings.ReplaceAll(f, "-", "_"))
			if f == "cookie" {
				files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"host/after:cookie\"\nslot = \"host/after\"\nweight = %d\ntitle = \"Cookie %s\"\nposition = \"bottom\"\n+++\nCookie notice.\n", idx, fileBase)
				continue
			}
			if f == "404" {
				files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"host/after:404\"\nslot = \"host/after\"\nweight = %d\ntitle = \"Not Found %s\"\n[asset]\n  image = \"logo.svg\"\n  text = \"Logo\"\n+++\n", idx, fileBase)
				continue
			}
			if f == "nav" || f == "navigation" {
				files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"host/after:%s\"\nslot = \"host/after\"\nweight = %d\ntitle = \"Nav %s\"\nsearch = true\nsticky = true\n[breadcrumb]\n  display = true\n[asset]\n  text = \"Brand\"\n+++\n", f, idx, fileBase)
				continue
			}
			fragmentFixture(files, binFiles, f, fileBase, idx, extra)
			// Rewrite fragment = "<f>" to fragment = "host/after:<f>" with top-level slot key
			for k, v := range files {
				if strings.Contains(k, fileBase) && strings.HasSuffix(k, ".md") {
					files[k] = strings.Replace(v, fmt.Sprintf("fragment = %q", f), fmt.Sprintf("fragment = %q\nslot = \"host/after\"", "host/after:"+f), 1)
				}
			}
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "all-fragments-in-slot")
		assertNoBadArtifacts(t, html, "all-fragments-in-slot")

		dom := testkit.ParseHTML(html)
		h1s := dom.FindAll(testkit.Query{Tag: "h1"})
		if len(h1s) != 1 {
			t.Errorf("expected exactly 1 <h1> from host fragment, got %d", len(h1s))
		}
		if strings.Contains(html, "scroll-to-top") {
			t.Error("slotted nav must not emit .scroll-to-top")
		}
		if strings.Contains(html, "data-sticky-nav") {
			t.Error("slotted nav must not emit data-sticky-nav")
		}
		if strings.Contains(html, "cookie-banner--bottom") || strings.Contains(html, "cookie-banner--top") {
			t.Error("slotted cookie must render static, not fixed bottom/top")
		}
		seenIDs := map[string]string{}
		for _, n := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
			id := n.ID()
			if id == "" {
				continue
			}
			if prev, dup := seenIDs[id]; dup {
				t.Errorf("duplicate id %q on <%s> and <%s>", id, prev, n.Tag)
			}
			seenIDs[id] = n.Tag
			if strings.HasPrefix(id, "slot_") && n.FindOne(testkit.Query{Class: "container-fluid"}) != nil {
				t.Errorf("slotted fragment #%s must not emit nested .container-fluid", id)
			}
		}
	})

	t.Run("AllFragmentsAdversarialTypeAndInjectionFuzz", func(t *testing.T) {
		t.Parallel()
		fuzzCases := []struct {
			label string
			val   string
		}{
			{"slice", `["a", "b"]`},
			{"map", `{ k = "v" }`},
			{"bool", `true`},
			{"int", `42`},
			{"inject", `"dark injected-cls"`},
		}
		for _, fc := range fuzzCases {
			fc := fc
			t.Run(fc.label, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{}
				binFiles := map[string][]byte{}
				basePostsForMatrix(files)
				for i, f := range frags {
					if f == "config" || f == "navigation" {
						continue
					}
					extra := fmt.Sprintf("subtitle = %s\nalign = %s\ntitle_align = %s\nbackground = %s\npadding = %s\nbutton_color = %s\ntile_background = %s\naria_label = %s\n",
						fc.val, fc.val, fc.val, fc.val, fc.val, fc.val, fc.val, fc.val)
					switch f {
					case "cookie":
						extra += fmt.Sprintf("position = %s\nstorage_key = %s\ndescription = %s\n", fc.val, fc.val, fc.val)
					case "embed":
						extra += fmt.Sprintf("size = %s\nratio = %s\n", fc.val, fc.val)
					case "section_nav", "list":
						extra += fmt.Sprintf("sort = %s\nsort_order = %s\ncount = %s\n", fc.val, fc.val, fc.val)
					case "nav", "footer":
						extra += fmt.Sprintf("menu = %s\nsocial_menu = %s\n", fc.val, fc.val)
					case "copyright":
						extra += fmt.Sprintf("menu = %s\n", fc.val)
					case "item":
						extra += fmt.Sprintf("pre = %s\npost = %s\n", fc.val, fc.val)
					case "author":
						extra += fmt.Sprintf("name = %s\nposition = %s\n", fc.val, fc.val)
					case "bitcoin-lightning":
						extra += fmt.Sprintf("product = %s\n", fc.val)
					case "events_github":
						extra += fmt.Sprintf("count = %s\ncache_ttl = %s\n", fc.val, fc.val)
					case "repositories_github":
						extra += fmt.Sprintf("count = %s\nsort = %s\n", fc.val, fc.val)
					case "carousel":
						extra += fmt.Sprintf("interval = %s\nminHeight = %s\n", fc.val, fc.val)
					case "graph":
						extra += fmt.Sprintf("height = %s\nwidth = %s\n", fc.val, fc.val)
					case "hero":
						extra += fmt.Sprintf("minHeight = %s\n", fc.val)
					case "stats":
						extra += fmt.Sprintf("style = %s\ncolumns = %s\n", fc.val, fc.val)
					}
					if f == "cookie" {
						// override default position = "static" set by fragmentFixture
						files[fmt.Sprintf("content/_index/fz_%02d.md", i)] = fmt.Sprintf("+++\nfragment = \"cookie\"\nweight = %d\n%s+++\nNotice.\n", (i+1)*10, extra)
						continue
					}
					if f == "author" {
						files[fmt.Sprintf("content/_index/fz_%02d_author.md", i)] = fmt.Sprintf("+++\nfragment = \"author\"\nweight = %d\n%s+++\nBio.\n", (i+1)*10, extra)
						continue
					}
					fileBase := fmt.Sprintf("fz_%02d_%s", i, strings.ReplaceAll(f, "-", "_"))
					fragmentFixture(files, binFiles, f, fileBase, (i+1)*10, extra)
					if f == "pricing" {
						files["content/_index/"+fileBase+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = \"P1\"\nheader_bg = %s\nbg = %s\nheader_text_color = %s\nsubtitle = %s\n+++\n", fc.val, fc.val, fc.val, fc.val)
					}
					if f == "buttons" {
						iconVal := fc.val
						if fc.label == "inject" {
							iconVal = `"fas fa-check"`
						}
						files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"buttons\"\nweight = %d\n%s[[buttons]]\n  text = \"Go\"\n  url = \"/x\"\n  color = %s\n  icon = %s\n+++\n", (i+1)*10, extra, fc.val, iconVal)
					}
				}
				pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
				for _, page := range []string{"index.html", "posts/p1/index.html"} {
					html := testkit.ReadPublicFile(t, pub, page)
					testkit.AssertBalancedHTML(t, html, fc.label+"/"+page)
					assertNoBadArtifacts(t, html, fc.label+"/"+page)
					dom := testkit.ParseHTML(html)
					for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"class"}}) {
						if strings.Contains(el.Attr("class"), "injected-cls") {
							t.Errorf("%s/%s: unvalidated class injection 'injected-cls' on <%s class=%q>", fc.label, page, el.Tag, el.Attr("class"))
						}
					}
				}
			})
		}
	})

	t.Run("AllFragmentsMarkdownAttributesStripped", func(t *testing.T) {
		t.Parallel()
		md := `**Bold** [Link](https://example.test)`
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		files["hugo.toml"] = testkit.BaseConfig("", "https://example.test/") + "\n"
		files["hugo.toml"] = strings.Replace(files["hugo.toml"], `title = "Syna Test"`, `title = "`+md+`"`, 1)
		for i, f := range frags {
			if f == "config" || f == "navigation" {
				continue
			}
			fileBase := fmt.Sprintf("md_%02d_%s", i, strings.ReplaceAll(f, "-", "_"))
			extra := fmt.Sprintf("aria_label = %q\n", md)
			switch f {
			case "404":
				files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"404\"\nweight = %d\ntitle = %q\n[asset]\n  image = \"logo.svg\"\n  text = %q\n+++\n", (i+1)*10, md, md)
			case "hero":
				fragmentFixture(files, binFiles, f, fileBase, (i+1)*10, fmt.Sprintf("[asset]\n  image = \"logo.svg\"\n  text = %q\n[[buttons]]\n  title = %q\n  url = \"/x\"\n", md, md))
			case "footer":
				fragmentFixture(files, binFiles, f, fileBase, (i+1)*10, fmt.Sprintf("[asset]\n  image = \"logo.svg\"\n  text = %q\n", md))
			case "nav":
				fragmentFixture(files, binFiles, f, fileBase, (i+1)*10, fmt.Sprintf("[[buttons]]\n  title = %q\n  text = \"\"\n  url = \"/x\"\n", md))
			case "author":
				files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"author\"\nweight = %d\nname = %q\n[[icons]]\n  icon = \"fab fa-github\"\n  text = %q\n  url = \"/x\"\n+++\nBio.\n", (i+1)*10, md, md)
			case "table":
				files["content/_index/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"table\"\nweight = %d\n[[rows]]\n  [[rows.values]]\n    button = \"\"\n    title = %q\n    url = \"/x\"\n  [[rows.values]]\n    icon = \"fas fa-star\"\n    text = %q\n    url = \"/y\"\n+++\n", (i+1)*10, md, md)
			case "section_nav":
				files["content/posts/_global/index.md"] = "+++\nheadless = true\n+++\n"
				files["content/posts/_global/snav.md"] = fmt.Sprintf("+++\nfragment = \"section_nav\"\nweight = 90\naria_label = %q\n+++\n", md)
			default:
				fragmentFixture(files, binFiles, f, fileBase, (i+1)*10, extra)
			}
			// Inject markdown into portfolio/member subitems
			if f == "portfolio" {
				files["content/_index/"+fileBase+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = %q\n[asset]\n  image = \"sample.png\"\n  text = %q\n[background]\n  image = \"sample.png\"\n  text = %q\n+++\n", md, md, md)
			}
			if f == "member" {
				files["content/_index/"+fileBase+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = %q\n[[icons]]\n  icon = \"fab fa-github\"\n  text = %q\n  url = \"/x\"\n+++\n", md, md)
			}
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		for _, page := range []string{"index.html", "posts/p1/index.html", "404.html"} {
			dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, page))
			var walk func(*testkit.HTMLNode)
			walk = func(n *testkit.HTMLNode) {
				if n == nil || n.IsText {
					return
				}
				for _, attr := range []string{"alt", "title", "aria-label"} {
					if v := n.Attr(attr); v != "" {
						if strings.Contains(v, "**") || strings.Contains(v, "](") || strings.Contains(strings.ToLower(v), "<p>") {
							t.Errorf("%s <%s %s=%q> leaked raw Markdown/HTML", page, n.Tag, attr, v)
						}
					}
				}
				for _, ch := range n.Children {
					walk(ch)
				}
			}
			walk(dom)
		}
	})

	t.Run("AllCollectionFragmentsMultilingualWeightSort", func(t *testing.T) {
		t.Parallel()
		// Dynamically discover all fragments that call helpers/subitems.html
		var collections []string
		for _, f := range frags {
			raw, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", f+".html"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), "helpers/subitems.html") {
				collections = append(collections, f)
			}
		}
		if len(collections) < 7 {
			t.Fatalf("expected at least 7 collection fragments, found %v", collections)
		}
		langCfg := "\n[languages]\n" +
			"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
			"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"
		files := map[string]string{
			"content/_index.md":          "+++\ntitle = \"EN\"\n+++\n",
			"content/_index.de.md":       "+++\ntitle = \"DE\"\n+++\n",
			"content/_index/index.md":    "+++\nheadless = true\n+++\n",
			"content/_index/index.de.md": "+++\nheadless = true\n+++\n",
		}
		for i, c := range collections {
			dir := fmt.Sprintf("content/_index/col_%02d_%s", i, c)
			files[dir+"/index.md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\n+++\n", c, (i+1)*10)
			extra := ""
			if c == "stats" {
				extra = "value = \"1\"\n"
			} else if c == "pricing" {
				extra = "price = \"$1\"\n"
			}
			files[dir+"/a_heavy.md"] = fmt.Sprintf("+++\nweight = 30\ntitle = \"COL_%s_A30\"\n%s+++\nBody\n", c, extra)
			files[dir+"/b_mid.md"] = fmt.Sprintf("+++\nweight = 20\ntitle = \"COL_%s_B20\"\n%s+++\nBody\n", c, extra)
			files[dir+"/b_mid.de.md"] = fmt.Sprintf("+++\nweight = 5\ntitle = \"COL_%s_BDE05\"\n%s+++\nBody\n", c, extra)
			files[dir+"/c_noweight.md"] = fmt.Sprintf("+++\ntitle = \"COL_%s_CNW\"\n%s+++\nBody\n", c, extra)
		}
		pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(langCfg))
		deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
		for _, c := range collections {
			i05 := strings.Index(deHTML, fmt.Sprintf("COL_%s_BDE05", c))
			i30 := strings.Index(deHTML, fmt.Sprintf("COL_%s_A30", c))
			iNW := strings.Index(deHTML, fmt.Sprintf("COL_%s_CNW", c))
			if i05 < 0 || i30 < 0 || iNW < 0 || !(i05 < i30 && i30 < iNW) {
				t.Errorf("collection fragment %s DE weight order wrong: B_DE(w=5)=%d A(w=30)=%d NW=%d", c, i05, i30, iNW)
			}
		}
	})

	t.Run("AllFragmentsDirectPartialOmittedID", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Direct\"\n+++\n",
			"content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/p1.md":     "+++\nfragment = \"content\"\ntitle = \"P1\"\nweight = 10\n+++\nBody\n",
			"content/posts/p2.md":     "+++\nfragment = \"content\"\ntitle = \"P2\"\nweight = 20\n+++\nBody\n",
		}
		var tpl strings.Builder
		tpl.WriteString("<!doctype html><html><body>\n")
		for _, f := range frags {
			if f == "config" || f == "navigation" || f == "events_github" || f == "repositories_github" {
				continue
			}
			pdict := fmt.Sprintf(`dict "fragment" %q "title" "T %s"`, f, f)
			switch f {
			case "list":
				pdict = `dict "fragment" "list" "title" "T list" "section" "posts" "collapsible" true`
			case "section_nav":
				pdict = `dict "fragment" "section_nav" "section" "posts"`
			case "bitcoin-lightning":
				pdict = `dict "fragment" "bitcoin-lightning" "address" "a@b.test"`
			case "stripe":
				pdict = `dict "fragment" "stripe" "publishable_key" "pk_1" "pricing_table_id" "pt_1"`
			case "embed":
				pdict = `dict "fragment" "embed" "media_source" "https://example.test"`
			case "contact":
				pdict = `dict "fragment" "contact" "post_url" "https://example.test"`
			}
			tpl.WriteString(fmt.Sprintf(
				`{{- $ps := newScratch -}}{{- $s := newScratch -}}{{- $s.Set "bg" "light" -}}{{- $self := dict "Name" "direct-%s" "Title" "T %s" "Content" "" "Params" (%s) "Store" $s "Site" .Site "Language" .Language "File" nil "Resources" (slice) -}}{{ partial "fragments/%s.html" (dict "Name" "direct-%s" "self" $self "Params" $self.Params "page_scratch" $ps "root" . "page" . "Site" .Site "resources" .Resources) }}`+"\n",
				f, f, pdict, f, f,
			))
		}
		tpl.WriteString("</body></html>\n")
		files["layouts/index.html"] = tpl.String()

		pub := testkit.BuildSite(t, files, testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		assertNoBadArtifacts(t, html, "direct-partial omitted-id")
		if strings.Contains(html, `id=""`) {
			t.Error("direct partial render emitted empty id=\"\"")
		}
	})
}
