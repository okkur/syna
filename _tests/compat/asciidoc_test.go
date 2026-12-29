package compat

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestAsciiDocPagesFragmentsSubitemsAndCSS(t *testing.T) {
	t.Parallel()

	binDir := t.TempDir()
	stub := filepath.Join(binDir, "asciidoctor")
	script := `#!/bin/sh
cat >/dev/null
cat <<'EOF'
<div class="paragraph"><p>AsciiDoc rendered body.</p></div>
<div class="admonitionblock note"><table><tr><td class="icon"><div class="title">Note</div></td><td class="content">AsciiDoc note</td></tr></table></div>
<table class="tableblock"><tbody><tr><td class="tableblock halign-right">42</td></tr></tbody></table>
EOF
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatalf("write asciidoctor stub: %v", err)
	}

	extraCfg := "\n[security.exec]\n  allow = ['^asciidoctor$']\n" +
		"[languages]\n  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	subSpecs := map[string]struct {
		extra string
		q     testkit.Query
	}{
		"carousel":  {q: testkit.Query{Tag: "div", Class: "carousel-item"}},
		"faq":       {q: testkit.Query{Tag: "div", Class: "card"}},
		"items":     {q: testkit.Query{Tag: "div", Class: "items-column"}},
		"member":    {q: testkit.Query{Tag: "div", Class: "member-column"}},
		"portfolio": {q: testkit.Query{Tag: "div", Class: "portfolio-item"}},
		"pricing":   {extra: "price = \"$10\"\n", q: testkit.Query{Tag: "div", Class: "pricing-plan"}},
		"stats":     {extra: "value = \"42\"\n", q: testkit.Query{Tag: "li", Class: "syna-stats__item"}},
	}
	subConsumers := testkit.DiscoverFragmentsMatching(t, "helpers/subitems.html")
	for _, c := range subConsumers {
		if _, ok := subSpecs[c]; !ok {
			t.Fatalf("fragment %q uses helpers/subitems.html but is missing from TestAsciiDocPagesFragmentsSubitemsAndCSS", c)
		}
	}

	files := map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":          "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/guide/index.adoc":        "+++\ntitle = \"AsciiDoc Guide\"\n+++\n",
		"content/guide/content.adoc":      "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"diagram.png\"\n+++\nGuide body\n",
		"content/guide/dir_items/index.adoc": "+++\nfragment = \"items\"\nweight = 90\ntitle = \"Adoc Dir Bundle\"\n+++\n",
		"content/guide/dir_items/d1.adoc": "+++\nweight = 10\ntitle = \"Adoc Dir Subitem\"\n+++\nDir subitem\n",
		"content/guide/index.de.adoc":     "+++\ntitle = \"AsciiDoc Leitfaden\"\n+++\n",
		"content/guide/content.de.adoc":   "+++\nfragment = \"content\"\nweight = 10\n+++\nDeutscher Inhalt\n",
	}
	for i, frag := range subConsumers {
		sp := subSpecs[frag]
		upper := strings.ToUpper(frag)
		files["content/guide/"+frag+".adoc"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Adoc %s\"\n+++\n", frag, 20+i*5, upper)
		files["content/guide/"+frag+"/s1.adoc"] = fmt.Sprintf("+++\nweight = 10\ntitle = \"%s_ADOC_1\"\n%s+++\nFirst adoc item\n", upper, sp.extra)
		files["content/guide/"+frag+"/s2.adoc"] = fmt.Sprintf("+++\nweight = 20\ntitle = \"%s_ADOC_2\"\n%s+++\nSecond adoc item\n", upper, sp.extra)
	}

	pub := testkit.BuildSite(t, files,
		testkit.WithExtraConfig(extraCfg),
		testkit.WithArgs("--environment", "development"),
		testkit.WithEnv(map[string]string{"PATH": binDir + ":" + os.Getenv("PATH")}),
		testkit.WithBinaryFiles(map[string][]byte{
			"content/guide/diagram.png": testkit.PNG1x1,
		}),
	)

	enHTML := testkit.ReadPublicFile(t, pub, "guide/index.html")
	testkit.AssertBalancedHTML(t, enHTML, "guide/index.html")
	testkit.AssertNoBadArtifacts(t, enHTML, "guide/index.html")
	enDOM := testkit.ParseHTML(enHTML)
	testkit.AssertUniqueIDs(t, enDOM, "guide/index.html")

	contentSec := testkit.MustFindOne(t, enDOM, testkit.Query{Tag: "section", ID: "content"}, "#content")
	if !strings.Contains(contentSec.Text(), "AsciiDoc rendered body.") ||
		contentSec.FindOne(testkit.Query{Tag: "div", Class: "admonitionblock"}) == nil ||
		contentSec.FindOne(testkit.Query{Tag: "table", Class: "tableblock"}) == nil ||
		testkit.MustFindOne(t, contentSec, testkit.Query{Tag: "img"}, "diagram img").Attr("src") != "/guide/diagram.png" {
		t.Fatalf("unexpected AsciiDoc content rendering in guide/index.html")
	}

	for _, frag := range subConsumers {
		sp := subSpecs[frag]
		upper := strings.ToUpper(frag)
		sec := testkit.MustFindOne(t, enDOM, testkit.Query{Tag: "section", ID: frag}, "#"+frag)
		if got := len(sec.FindAll(sp.q)); got != 2 {
			t.Errorf("AsciiDoc #%s expected 2 subitems matching %+v, got %d", frag, sp.q, got)
		}
		if !strings.Contains(sec.Text(), upper+"_ADOC_1") || !strings.Contains(sec.Text(), upper+"_ADOC_2") {
			t.Errorf("AsciiDoc #%s missing expected subitem titles", frag)
		}
	}

	dirSec := testkit.MustFindOne(t, enDOM, testkit.Query{Tag: "section", ID: "dir_items"}, "#dir_items")
	if cols := dirSec.FindAll(testkit.Query{Tag: "div", Class: "items-column"}); len(cols) != 1 || !strings.Contains(dirSec.Text(), "Adoc Dir Subitem") {
		t.Fatalf("unexpected AsciiDoc directory bundle #dir_items (cols=%d)", len(cols))
	}

	faqSec := testkit.MustFindOne(t, enDOM, testkit.Query{Tag: "section", ID: "faq"}, "#faq")
	hdr := testkit.MustFindOne(t, faqSec, testkit.Query{Tag: "button", Class: "card-header"}, "faq header")
	ariaCtrl := hdr.Attr("aria-controls")
	if ariaCtrl == "" || strings.ContainsAny(ariaCtrl, "./") || hdr.Attr("data-target") != "#"+ariaCtrl {
		t.Fatalf("invalid AsciiDoc faq collapse attrs: %+v", hdr.Attrs)
	}
	testkit.MustFindOne(t, faqSec, testkit.Query{Tag: "div", ID: ariaCtrl, Class: "collapse"}, "faq collapse panel #"+ariaCtrl)

	deHTML := testkit.ReadPublicFile(t, pub, "de/guide/index.html")
	testkit.AssertBalancedHTML(t, deHTML, "de/guide/index.html")
	testkit.AssertNoBadArtifacts(t, deHTML, "de/guide/index.html")
	deDOM := testkit.ParseHTML(deHTML)
	if !strings.Contains(deHTML, "AsciiDoc Leitfaden") ||
		!strings.Contains(testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "section", ID: "content"}, "de #content").Text(), "AsciiDoc rendered body.") ||
		!strings.Contains(testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "section", ID: "items"}, "de #items").Text(), "ITEMS_ADOC_1") ||
		!strings.Contains(testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "section", ID: "faq"}, "de #faq").Text(), "FAQ_ADOC_1") {
		t.Fatal("de/guide/index.html missing German AsciiDoc title, rendered body, or untranslated subitem fallback")
	}

	styleCSS := testkit.ReadPublicFile(t, pub, "style.css")
	for _, tok := range []string{".admonitionblock", "table.tableblock", ".halign-right"} {
		if !strings.Contains(styleCSS, tok) {
			t.Fatalf("style.css missing AsciiDoc rule %q", tok)
		}
	}
}
