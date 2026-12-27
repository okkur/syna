package e2e

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var badTemplateArtifacts = []string{"zgotmplz", "<no value>", "%!(", "<nil>"}

func TestExampleSiteBuiltHTMLInvariants(t *testing.T) {
	var htmlFiles []string
	if err := filepath.WalkDir(sharedPubDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(p) == ".html" {
			htmlFiles = append(htmlFiles, p)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk sharedPubDir: %v", err)
	}
	if len(htmlFiles) < 150 {
		t.Fatalf("expected at least 150 HTML files in sharedPubDir, found %d", len(htmlFiles))
	}

	type pageData struct {
		rel  string
		ids  map[string]bool
		refs [][2]string // [attr, val]
	}
	pages := make(map[string]pageData, len(htmlFiles))
	baseOrigin := strings.TrimRight(sharedServer.BaseURL(), "/")

	for _, fullPath := range htmlFiles {
		relPath, _ := filepath.Rel(sharedPubDir, fullPath)
		rel := filepath.ToSlash(relPath)
		rawBytes, err := os.ReadFile(fullPath)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		html := string(rawBytes)
		if err := testkit.CheckBalancedHTML(html); err != nil {
			t.Errorf("%s: unbalanced HTML: %v", rel, err)
		}
		low := strings.ToLower(html)
		for _, bad := range badTemplateArtifacts {
			if strings.Contains(low, bad) {
				t.Errorf("%s: contains template artifact %q", rel, bad)
			}
		}

		dom := testkit.ParseHTML(html)
		allIDs := make(map[string]bool)
		nonHeadingIDs := make(map[string]string)
		var refs [][2]string

		var walk func(n *testkit.HTMLNode, inBody bool, noscriptDepth int)
		walk = func(n *testkit.HTMLNode, inBody bool, noscriptDepth int) {
			if n == nil || n.IsText {
				return
			}
			nextBody := inBody || n.Tag == "body"
			nextNS := noscriptDepth
			if nextBody && n.Tag == "noscript" {
				nextNS++
			}
			if nextBody && nextNS > 0 && n.Tag == "style" {
				t.Errorf("%s: <style> found inside <noscript> in <body>", rel)
			}
			if id := n.ID(); id != "" {
				allIDs[id] = true
				switch n.Tag {
				case "h1", "h2", "h3", "h4", "h5", "h6":
				default:
					if prev, exists := nonHeadingIDs[id]; exists {
						t.Errorf("%s: duplicate non-heading id %q on <%s> and <%s>", rel, id, prev, n.Tag)
					} else {
						nonHeadingIDs[id] = n.Tag
					}
				}
			}
			if n.Tag == "img" && !n.HasAttr("alt") {
				t.Errorf("%s: <img> missing alt attribute (src=%q)", rel, n.Attr("src"))
			}
			for _, attr := range []string{"src", "href"} {
				if n.HasAttr(attr) {
					val := strings.TrimSpace(n.Attr(attr))
					if val == "" {
						t.Errorf("%s: <%s> has empty %s attribute", rel, n.Tag, attr)
					} else {
						refs = append(refs, [2]string{attr, val})
					}
				}
			}
			for _, ch := range n.Children {
				walk(ch, nextBody, nextNS)
			}
		}
		walk(dom, false, 0)
		pages[rel] = pageData{rel: rel, ids: allIDs, refs: refs}
	}

	for rel, pd := range pages {
		pageURL := "/" + rel
		if strings.HasSuffix(pageURL, "/index.html") {
			pageURL = strings.TrimSuffix(pageURL, "index.html")
		}
		baseU, err := url.Parse(baseOrigin + pageURL)
		if err != nil {
			t.Fatalf("parse base URL for %s: %v", rel, err)
		}
		isDevMissingImages := strings.HasPrefix(rel, "dev/missing-images/")
		isDevPage := strings.HasPrefix(rel, "dev/")
		isDemoTOC := rel == "fragments/toc/index.html"

		for _, ref := range pd.refs {
			rawVal := ref[1]
			lowVal := strings.ToLower(rawVal)
			if strings.HasPrefix(lowVal, "mailto:") ||
				strings.HasPrefix(lowVal, "tel:") ||
				strings.HasPrefix(lowVal, "javascript:") ||
				strings.HasPrefix(lowVal, "data:") ||
				strings.HasPrefix(lowVal, "lightning:") ||
				strings.HasPrefix(lowVal, "blob:") ||
				strings.HasPrefix(rawVal, "//") {
				continue
			}
			if strings.HasPrefix(rawVal, "http://") || strings.HasPrefix(rawVal, "https://") {
				if !strings.HasPrefix(rawVal, baseOrigin) {
					continue
				}
			}
			u, err := url.Parse(rawVal)
			if err != nil {
				continue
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
			cand1 := filepath.Join(sharedPubDir, filepath.FromSlash(cleanPath))
			cand2 := filepath.Join(sharedPubDir, filepath.FromSlash(cleanPath), "index.html")
			var targetRel string
			if info, err := os.Stat(cand1); err == nil && !info.IsDir() {
				if filepath.Ext(cand1) == ".html" {
					r, _ := filepath.Rel(sharedPubDir, cand1)
					targetRel = filepath.ToSlash(r)
				}
			} else if info, err := os.Stat(cand2); err == nil && !info.IsDir() {
				r, _ := filepath.Rel(sharedPubDir, cand2)
				targetRel = filepath.ToSlash(r)
			} else if !isDevMissingImages {
				t.Errorf("%s: broken local %s %q (resolved to %q)", rel, ref[0], rawVal, cleanPath)
				continue
			}

			if !isDevPage && !isDemoTOC && resolved.Fragment != "" && targetRel != "" {
				frag, err := url.PathUnescape(resolved.Fragment)
				if err != nil {
					frag = resolved.Fragment
				}
				if targetPage, ok := pages[targetRel]; ok && !targetPage.ids[frag] {
					t.Errorf("%s: broken local anchor %q (id %q missing in %s)", rel, rawVal, frag, targetRel)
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
	defer func() { _ = srv.Stop() }()

	checked := 0
	if err := filepath.WalkDir(pubDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".html" {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		relPath, _ := filepath.Rel(pubDir, p)
		rel := filepath.ToSlash(relPath)
		html := string(raw)
		checked++
		if err := testkit.CheckBalancedHTML(html); err != nil {
			t.Errorf("minified %s: unbalanced HTML: %v", rel, err)
		}
		low := strings.ToLower(html)
		for _, bad := range badTemplateArtifacts {
			if strings.Contains(low, bad) {
				t.Errorf("minified %s: contains template artifact %q", rel, bad)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walk minified pubDir: %v", err)
	}
	if checked < 150 {
		t.Fatalf("expected at least 150 minified HTML files, checked %d", checked)
	}
}

func TestExampleSiteFragmentPagesLoadCleanly(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join(sharedPubDir, "fragments", "*", "index.html"))
	if err != nil || len(matches) < 25 {
		t.Fatalf("glob fragment pages: %v (count=%d)", err, len(matches))
	}
	for _, m := range matches {
		name := filepath.Base(filepath.Dir(m))
		t.Run(name, func(t *testing.T) {
			b := newBrowser(t)
			if name == "config" {
				b.ExpectResourceError(regexp.MustCompile(`bootswatch\.com`))
			}
			b.Visit("/fragments/" + name + "/")
		})
	}
}
