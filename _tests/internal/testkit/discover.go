package testkit

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	reGoTemplateComment = regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	baseSynaCSSFiles    = map[string]bool{
		"helpers.css": true,
		"header.css":  true,
		"table.css":   true,
		"syna.css":    true,
		"modal.css":   true,
	}
)

// DiscoverFragments returns the sorted list of all fragment names discovered from
// layouts/partials/fragments/*.html so tests automatically cover existing and future fragments.
func DiscoverFragments(t testing.TB) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(RepoRoot(), "layouts", "partials", "fragments", "*.html"))
	if err != nil || len(matches) < 30 {
		t.Fatalf("DiscoverFragments: glob failed: %v (count=%d)", err, len(matches))
	}
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, strings.TrimSuffix(filepath.Base(m), ".html"))
	}
	sort.Strings(names)
	return names
}

// DiscoverFragmentsMatching returns sorted fragment names whose comment-stripped
// template source in layouts/partials/fragments/<name>.html contains substr.
func DiscoverFragmentsMatching(t testing.TB, substr string) []string {
	t.Helper()
	return DiscoverFragmentsMatchingRegex(t, regexp.MustCompile(regexp.QuoteMeta(substr)))
}

// DiscoverFragmentsMatchingRegex returns sorted fragment names whose comment-stripped
// template source in layouts/partials/fragments/<name>.html matches re.
func DiscoverFragmentsMatchingRegex(t testing.TB, re *regexp.Regexp) []string {
	t.Helper()
	frags := DiscoverFragments(t)
	var matched []string
	for _, name := range frags {
		p := filepath.Join(RepoRoot(), "layouts", "partials", "fragments", name+".html")
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("DiscoverFragmentsMatchingRegex: read %s: %v", p, err)
		}
		stripped := reGoTemplateComment.ReplaceAllString(string(raw), "")
		if re.MatchString(stripped) {
			matched = append(matched, name)
		}
	}
	return matched
}

// DiscoverConditionalFragmentCSS returns sorted asset paths ("styles/syna/<name>.css")
// for all non-base fragment stylesheets in assets/styles/syna/*.css.
func DiscoverConditionalFragmentCSS(t testing.TB) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(RepoRoot(), "assets", "styles", "syna", "*.css"))
	if err != nil || len(matches) == 0 {
		t.Fatalf("DiscoverConditionalFragmentCSS: glob failed: %v (count=%d)", err, len(matches))
	}
	var out []string
	for _, m := range matches {
		base := filepath.Base(m)
		if baseSynaCSSFiles[base] {
			continue
		}
		out = append(out, "styles/syna/"+base)
	}
	sort.Strings(out)
	if len(out) < 10 {
		t.Fatalf("DiscoverConditionalFragmentCSS: expected >= 10 conditional CSS files, got %d (%v)", len(out), out)
	}
	return out
}

// DiscoverI18nLocales returns sorted locale codes discovered from i18n/*.yaml.
func DiscoverI18nLocales(t testing.TB) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(RepoRoot(), "i18n", "*.yaml"))
	if err != nil || len(matches) < 7 {
		t.Fatalf("DiscoverI18nLocales: glob failed: %v (count=%d)", err, len(matches))
	}
	locales := make([]string, 0, len(matches))
	for _, m := range matches {
		locales = append(locales, strings.TrimSuffix(filepath.Base(m), ".yaml"))
	}
	sort.Strings(locales)
	return locales
}

// AssertNoBadArtifacts fails t if html contains leaked Go/Hugo template error markers.
func AssertNoBadArtifacts(t testing.TB, html, label string) {
	t.Helper()
	low := strings.ToLower(html)
	for _, bad := range []string{"zgotmplz", "<no value>", "%!(", "<nil>"} {
		if strings.Contains(low, bad) {
			t.Errorf("%s contains template artifact %q", label, bad)
		}
	}
}

// AssertUniqueIDs verifies that every id attribute in dom is non-empty and unique,
// returning a map from id to element tag name.
func AssertUniqueIDs(t testing.TB, dom *HTMLNode, label string) map[string]string {
	t.Helper()
	seen := make(map[string]string)
	for _, el := range dom.FindAll(Query{HasAttrs: []string{"id"}}) {
		id := el.ID()
		if id == "" {
			t.Errorf("%s: element <%s> has empty id=\"\"", label, el.Tag)
			continue
		}
		if prev, dup := seen[id]; dup {
			t.Errorf("%s: duplicate id %q on <%s> and <%s>", label, id, prev, el.Tag)
			continue
		}
		seen[id] = el.Tag
	}
	return seen
}

// AssertNoNestedRow verifies no Bootstrap .row element directly contains another .row child.
func AssertNoNestedRow(t testing.TB, dom *HTMLNode, label string) {
	t.Helper()
	var walk func(n *HTMLNode)
	walk = func(n *HTMLNode) {
		if n == nil || n.IsText {
			return
		}
		if n.HasClass("row") {
			for _, ch := range n.ElementChildren() {
				if ch.HasClass("row") {
					t.Errorf("%s: invalid direct nested .row inside <%s class=%q> -> <%s class=%q>", label, n.Tag, n.Attr("class"), ch.Tag, ch.Attr("class"))
				}
			}
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(dom)
}

// AssertNoBodyNoscriptStyle verifies HTML5 validity: no <style> inside <noscript> in <body>.
func AssertNoBodyNoscriptStyle(t testing.TB, dom *HTMLNode, label string) {
	t.Helper()
	var walk func(n *HTMLNode, inBody bool, noscriptDepth int)
	walk = func(n *HTMLNode, inBody bool, noscriptDepth int) {
		if n == nil || n.IsText {
			return
		}
		nb := inBody || n.Tag == "body"
		ns := noscriptDepth
		if nb && n.Tag == "noscript" {
			ns++
		}
		if nb && ns > 0 && n.Tag == "style" {
			t.Errorf("%s: invalid <style> inside <noscript> in <body>", label)
		}
		for _, ch := range n.Children {
			walk(ch, nb, ns)
		}
	}
	walk(dom, false, 0)
}

// ParseKeyValuePipes parses pipe-delimited "key=value|" test output into an exact map,
// failing t on malformed segments or duplicate keys.
func ParseKeyValuePipes(t testing.TB, raw string) map[string]string {
	t.Helper()
	trimmed := strings.TrimSpace(raw)
	out := make(map[string]string)
	if trimmed == "" {
		t.Fatal("ParseKeyValuePipes: empty output")
	}
	for _, seg := range strings.Split(trimmed, "|") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		k, v, ok := strings.Cut(seg, "=")
		if !ok || k == "" {
			t.Fatalf("ParseKeyValuePipes: malformed segment %q in %q", seg, raw)
		}
		if prev, dup := out[k]; dup {
			t.Fatalf("ParseKeyValuePipes: duplicate key %q (prev=%q, cur=%q)", k, prev, v)
		}
		out[k] = v
	}
	return out
}
