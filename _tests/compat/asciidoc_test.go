package compat

import (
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

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":         "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/guide/index.adoc":       "+++\ntitle = \"AsciiDoc Guide\"\n+++\n",
		"content/guide/content.adoc":     "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"diagram.png\"\n+++\nGuide body\n",
		"content/guide/items.adoc":       "+++\nfragment = \"items\"\nweight = 20\ntitle = \"Adoc Items\"\n+++\n",
		"content/guide/items/c1.adoc":    "+++\nweight = 10\ntitle = \"Item One\"\n+++\nFirst adoc item\n",
		"content/guide/items/c2.adoc":    "+++\nweight = 20\ntitle = \"Item Two\"\n+++\nSecond adoc item\n",
		"content/guide/faq.adoc":         "+++\nfragment = \"faq\"\nweight = 30\ntitle = \"Adoc FAQ\"\n+++\n",
		"content/guide/faq/q1.adoc":      "+++\nweight = 10\ntitle = \"Adoc Question?\"\n+++\nAdoc answer\n",
		"content/guide/index.de.adoc":    "+++\ntitle = \"AsciiDoc Leitfaden\"\n+++\n",
		"content/guide/content.de.adoc":  "+++\nfragment = \"content\"\nweight = 10\n+++\nDeutscher Inhalt\n",
	},
		testkit.WithExtraConfig(extraCfg),
		testkit.WithArgs("--environment", "development"),
		testkit.WithEnv(map[string]string{"PATH": binDir + ":" + os.Getenv("PATH")}),
		testkit.WithBinaryFiles(map[string][]byte{
			"content/guide/diagram.png": testkit.PNG1x1,
		}),
	)

	enHTML := testkit.ReadPublicFile(t, pub, "guide/index.html")
	testkit.AssertBalancedHTML(t, enHTML, "guide/index.html")
	enDOM := testkit.ParseHTML(enHTML)

	contentSec := enDOM.FindOne(testkit.Query{Tag: "section", ID: "content"})
	if contentSec == nil || !strings.Contains(contentSec.Text(), "AsciiDoc rendered body.") ||
		contentSec.FindOne(testkit.Query{Tag: "div", Class: "admonitionblock"}) == nil ||
		contentSec.FindOne(testkit.Query{Tag: "table", Class: "tableblock"}) == nil ||
		contentSec.FindOne(testkit.Query{Tag: "img"}).Attr("src") != "/guide/diagram.png" {
		t.Fatalf("unexpected AsciiDoc content rendering in guide/index.html")
	}

	itemsSec := enDOM.FindOne(testkit.Query{Tag: "section", ID: "items"})
	if itemsSec == nil || len(itemsSec.FindAll(testkit.Query{Tag: "div", Class: "items-column"})) != 2 ||
		!strings.Contains(itemsSec.Text(), "Item One") || !strings.Contains(itemsSec.Text(), "Item Two") {
		t.Fatalf("unexpected AsciiDoc items subitems rendering")
	}

	faqSec := enDOM.FindOne(testkit.Query{Tag: "section", ID: "faq"})
	if faqSec == nil || len(faqSec.FindAll(testkit.Query{Tag: "div", Class: "card"})) != 1 ||
		!strings.Contains(faqSec.Text(), "Adoc Question?") {
		t.Fatalf("unexpected AsciiDoc faq subitem rendering")
	}
	hdr := faqSec.FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	if hdr == nil || hdr.Attr("data-target") != "#"+hdr.Attr("aria-controls") {
		t.Fatalf("unexpected AsciiDoc faq collapse target: %+v", hdr)
	}

	deHTML := testkit.ReadPublicFile(t, pub, "de/guide/index.html")
	testkit.AssertBalancedHTML(t, deHTML, "de/guide/index.html")
	if !strings.Contains(deHTML, "AsciiDoc Leitfaden") {
		t.Fatal("de/guide/index.html missing German AsciiDoc title")
	}

	styleCSS := testkit.ReadPublicFile(t, pub, "style.css")
	for _, tok := range []string{".admonitionblock", "table.tableblock", ".halign-right"} {
		if !strings.Contains(styleCSS, tok) {
			t.Fatalf("style.css missing AsciiDoc rule %q", tok)
		}
	}
}
