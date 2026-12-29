package fragments

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestBoolVsMapGuardsDoNotPanic(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":         "+++\nfragment = \"nav\"\nweight = 1\nasset = false\nrepo_button = false\nbreadcrumb = false\n+++\n",
		"content/_index/hero.md":        "+++\nfragment = \"hero\"\nweight = 5\nheader = false\nasset = false\nminHeight = \"bad;color:red\"\n+++\n",
		"content/_index/content.md":     "+++\nfragment = \"content\"\nweight = 10\nsidebar = false\nasset = false\nbackground_asset = false\n+++\nBody\n",
		"content/_index/item.md":        "+++\nfragment = \"item\"\nweight = 15\nasset = false\n+++\n",
		"content/_index/items.md":       "+++\nfragment = \"items\"\nweight = 20\n+++\n",
		"content/_index/items/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/items/i1.md":    "+++\nweight = 10\ntitle = \"I1\"\nasset = false\n+++\n",
		"content/_index/author.md":      "+++\nfragment = \"author\"\nweight = 25\nname = \"A\"\nasset = false\n+++\n",
		"content/_index/member.md":      "+++\nfragment = \"member\"\nweight = 30\n+++\n",
		"content/_index/member/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/member/m1.md":   "+++\nweight = 10\ntitle = \"M1\"\nasset = false\n+++\n",
		"content/_index/port.md":        "+++\nfragment = \"portfolio\"\nweight = 35\n+++\n",
		"content/_index/port/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/port/p1.md":     "+++\nweight = 10\ntitle = \"P1\"\nasset = false\nbackground = false\n+++\n",
		"content/_index/contact.md":     "+++\nfragment = \"contact\"\nweight = 40\nfields = false\nmessage = false\n+++\n",
		"content/_index/cookie.md":      "+++\nfragment = \"cookie\"\nweight = 45\nlink = false\n+++\nNotice\n",
		"content/_index/footer.md":      "+++\nfragment = \"footer\"\nweight = 50\ntitle = \"FOOTER_NO_ASSET\"\nasset = false\n+++\n",
		"content/_index/table.md":       "+++\nfragment = \"table\"\nweight = 55\nheader = false\n+++\n",
	}, testkit.WithExtraConfig("\n[menu]\n  [[menu.footer]]\n    name = \"Link\"\n    url = \"/l\"\n    weight = 10\n"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "guards/index.html")
	if !strings.Contains(html, "FOOTER_NO_ASSET") {
		t.Fatal("footer should render title even when asset is false/absent")
	}
	if strings.Contains(html, "display-5") {
		t.Fatal("footer should not emit invalid Bootstrap 4 class display-5")
	}
	if strings.Contains(html, "bad;color:red") {
		t.Fatal("hero should sanitize invalid minHeight")
	}
}

func TestFalsyZeroValuesAndSanitization(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/single/index.md":      "+++\ntitle = \"Single\"\n+++\n",
		"content/single/list0.md":      "+++\nfragment = \"list\"\nsection = \"posts\"\nweight = 10\ncount = 0\ncollapsible = false\n+++\n",
		"content/posts/p1.md":          "+++\ntitle = \"SHOULD_NOT_SHOW\"\n+++\nBody\n",
		"content/_index/stats.md":      "+++\nfragment = \"stats\"\nweight = 20\n" +
			"[[metrics]]\n  label = \"Zero\"\n  value = 0\n  prefix = 0\n  suffix = 0\n  trend = 0\n+++\n",
		"content/_index/stripe.md":     "+++\nfragment = \"stripe\"\nweight = 25\npublishable_key = \"pk_test\"\nbuy_button_id = \"btn\"\nprice = 0\n+++\n",
		"content/_index/btns.md":       "+++\nfragment = \"buttons\"\nweight = 30\n" +
			"[[buttons]]\n  text = \"NoIcon\"\n  url = \"/a\"\n  icon = false\n" +
			"[[buttons]]\n  text = \"\"\n  url = \"/b\"\n  icon = \"fas fa-star\"\n+++\n",
		"content/_index/tbl.md":        "+++\nfragment = \"table\"\nweight = 35\n" +
			"[[rows]]\n  [[rows.values]]\n    header = 0\n  [[rows.values]]\n    button = 0\n    url = \"/z\"\n+++\n",
		"content/_index/graph.md":      "+++\nfragment = \"graph\"\nweight = 40\nwidth = 320\nheight = \"bad;x\"\n+++\n",
		"content/_index/body.md":       "+++\nfragment = \"content\"\nweight = 45\ntitle = \"B\"\n+++\n{{< button \"/go\" >}}PosLabel{{< /button >}}\n",
		"content/_index/copy.md":       "+++\nfragment = \"copyright\"\nweight = 90\n+++\n",
		"content/_index/contact.md":    "+++\nfragment = \"contact\"\nweight = 50\n" +
			"[fields.name]\n  text = \"Name &amp; Co\"\n" +
			"[[fields.custom]]\n  name = \"Full Name\"\n  text = \"FN\"\n" +
			"[[fields.custom]]\n  name = \"name\"\n  text = \"DupName\"\n+++\n",
		"content/_global/index.md":     "+++\nheadless = true\n+++\n",
		"content/_global/404.md":       "+++\nfragment = \"404\"\nweight = 60\n[asset]\n  image = \"logo.svg\"\n  width = \"12.5px\"\n+++\n",
		"content/slotpage/index.md":    "+++\ntitle = \"SP\"\n+++\n",
		"content/slotpage/host.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"H\"\n[sidebar]\n  align = \"left\"\n+++\n## A\n\n## B\n",
		"content/slotpage/toc.md":      "+++\nfragment = \"toc\"\nslot = \"host/sidebar\"\nweight = 10\ncontent = \"host.md\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	dom := testkit.ParseHTML(html)
	singleHTML := testkit.ReadPublicFile(t, pub, "single/index.html")
	testkit.AssertBalancedHTML(t, singleHTML, "single/index.html")
	list0 := testkit.MustFindOne(t, testkit.ParseHTML(singleHTML), testkit.Query{Tag: "section", ID: "list0"})
	if len(list0.FindAll(testkit.Query{Tag: "article"})) != 0 || strings.Contains(singleHTML, "SHOULD_NOT_SHOW") {
		t.Fatal("list with count=0 on non-paginating page should render section with 0 items")
	}
	if !strings.Contains(html, `syna-stat__prefix">0<`) || !strings.Contains(html, `syna-stat__suffix">0<`) {
		t.Fatal("stats should render falsy 0 prefix/suffix")
	}
	if !strings.Contains(html, `data-render="price-value">0<`) {
		t.Fatal("stripe should render price=0")
	}
	btnSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "btns"})
	if testkit.MustFindOne(t, btnSec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/a"}}).FindOne(testkit.Query{Tag: "i"}) != nil {
		t.Fatal("buttons icon=false must not emit <i>")
	}
	if starI := testkit.MustFindOne(t, btnSec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/b"}}).FindOne(testkit.Query{Tag: "i"}); starI == nil || starI.HasClass("mr-2") {
		t.Fatal("buttons with empty text must not add mr-2 on <i>")
	}
	if !strings.Contains(html, `<th scope="row" class="align-middle">0</th>`) || !strings.Contains(html, `href="/z">0</a>`) {
		t.Fatal("table helper should render falsy 0 header and button text")
	}
	if !strings.Contains(html, `width: 320px; max-width: 100%; height: 400px;`) {
		t.Fatal("graph should coerce int width to px and reject invalid height")
	}
	if !strings.Contains(html, `href="/go">PosLabel</a>`) {
		t.Fatal("button shortcode should support positional URL with inner text")
	}
	if strings.Contains(testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "copy"}).Text(), "by ") {
		t.Fatal("copyright should omit 'by ' when Site.Params.name is empty")
	}
	if strings.Contains(html, `action=""`) {
		t.Fatal("contact form should omit empty action attribute")
	}
	if !strings.Contains(html, `placeholder="Name &amp; Co"`) || strings.Contains(html, `placeholder="Name &amp;amp; Co"`) {
		t.Fatal("contact placeholder should not be double-escaped")
	}
	nameCount := 0
	for _, inp := range testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "contact"}).FindAll(testkit.Query{Tag: "input"}) {
		if inp.ID() == "name-contact" {
			nameCount++
		}
	}
	if nameCount != 1 {
		t.Fatalf("expected custom field colliding with name to be deduplicated, got %d #name-contact", nameCount)
	}
	if strings.Contains(html, "mb-0 mb-3") {
		t.Fatal("contact generic-success should not have redundant mb-0")
	}
	spHTML := testkit.ReadPublicFile(t, pub, "slotpage/index.html")
	if !strings.Contains(spHTML, "TableOfContents") {
		t.Fatal("toc in slot with content= param should still render when data lacks content_fragment")
	}
	errHTML := testkit.ReadPublicFile(t, pub, "404.html")
	if !strings.Contains(errHTML, `style="width: 12.5px;"`) {
		t.Fatal("404 should preserve fractional px width in inline style")
	}
}

func TestRootDirFragmentScripts(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/hero.md":          "+++\nfragment = \"hero\"\nweight = 10\nparticles = true\n+++\n",
		"content/hero/config.json": `{"particles":{}}`,
		"content/g.md":             "+++\nfragment = \"graph\"\nweight = 20\n+++\n",
		"content/g/config.json":    `{"type":"bar"}`,
		"content/e.md":             "+++\nfragment = \"editor\"\nweight = 30\n+++\n",
		"content/e/schema.json":    `{"type":"object"}`,
	}, testkit.WithExpectedWarnings(regexp.MustCompile(`Using index\.md in your content's root directory`)))
	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	for _, want := range []string{`window.syna.api.register("hero"`, `window.syna.api.register('graph'`, `window.editors`} {
		if !strings.Contains(homeHTML, want) {
			t.Fatalf("root-dir fragment missing script registration %q", want)
		}
	}
}
