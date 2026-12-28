package fragments

import (
	"fmt"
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
}
