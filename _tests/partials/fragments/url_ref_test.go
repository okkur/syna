package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestFrontMatterURLRefAcrossFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/docs/guide/index.md":   "+++\ntitle = \"Guide\"\n+++\n",
		"content/docs/guide/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Guide Heading\"\n+++\n",
		"content/about/index.md":        "+++\ntitle = \"About\"\n+++\n",
		"content/about/content.md":      "+++\nfragment = \"content\"\nweight = 10\n+++\nAbout\n",
		"content/_global/index.md":      "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\nredirect_url_ref = \"docs/guide\"\nbutton_text = \"GoGuide\"\n+++\n",
		"content/_index/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Brand\"\n" +
			"[[prepend]]\n  name = \"PrepGuide\"\n  url_ref = \"docs/guide\"\n" +
			"[[postpend]]\n  name = \"PostAbout\"\n  url_ref = \"about#content\"\n" +
			"[repo_button]\n  text = \"RepoGuide\"\n  url_ref = \"docs/guide\"\n" +
			"[[buttons]]\n  title = \"GitLab\"\n  text = \"NavBtnAbout\"\n  url_ref = \"about\"\n+++\n",
		"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n[[buttons]]\n  text = \"BtnsRef\"\n  url_ref = \"docs/guide\"\n+++\n",
		"content/_index/hero.md":    "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HERO\"\n[[buttons]]\n  text = \"HeroRef\"\n  url_ref = \"about\"\n+++\n",
		"content/_index/item.md": "+++\nfragment = \"item\"\nweight = 30\ntitle = \"ITEM\"\n" +
			"[asset]\n  icon = \"fas fa-book\"\n  url_ref = \"docs/guide\"\n" +
			"[[buttons]]\n  text = \"ItemBtnRef\"\n  url_ref = \"about\"\n+++\n",
		"content/_index/items.md":    "+++\nfragment = \"items\"\nweight = 40\ntitle = \"ITEMS\"\n+++\n",
		"content/_index/items/c1.md": "+++\nweight = 10\ntitle = \"ItemsColRef\"\n[asset]\n  icon = \"fas fa-star\"\n  url_ref = \"docs/guide\"\n+++\n",
		"content/_index/table.md": "+++\nfragment = \"table\"\nweight = 50\n[header]\n  [[header.values]]\n    text = \"A\"\n  [[header.values]]\n    text = \"B\"\n" +
			"[[rows]]\n  [[rows.values]]\n    button = \"TblBtnRef\"\n    url_ref = \"docs/guide\"\n  [[rows.values]]\n    icon = \"fas fa-link\"\n    url_ref = \"about\"\n+++\n",
		"content/_index/pricing.md":    "+++\nfragment = \"pricing\"\nweight = 60\n+++\n",
		"content/_index/pricing/p1.md": "+++\nweight = 10\ntitle = \"Plan\"\nprice = \"$9\"\nbutton_text = \"PricingRef\"\nbutton_url_ref = \"about\"\n+++\n",
		"content/_index/member.md":     "+++\nfragment = \"member\"\nweight = 70\n+++\n",
		"content/_index/member/m1.md":  "+++\nweight = 10\ntitle = \"Solo\"\n[[icons]]\n  icon = \"fas fa-user\"\n  text = \"SoloRef\"\n  url_ref = \"about\"\n+++\n",
		"content/_index/author.md":     "+++\nfragment = \"author\"\nweight = 75\ntitle = \"Auth\"\n[[icons]]\n  icon = \"fas fa-pen\"\n  text = \"AuthRef\"\n  url_ref = \"docs/guide\"\n+++\n",
		"content/_index/portfolio.md":  "+++\nfragment = \"portfolio\"\nweight = 80\n+++\n",
		"content/_index/portfolio/p1.md": "+++\nweight = 10\ntitle = \"Proj\"\nitem_url_ref = \"docs/guide\"\n[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/carousel.md":    "+++\nfragment = \"carousel\"\nweight = 82\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"Slide\"\nbutton_text = \"CarRef\"\nbutton_url_ref = \"docs/guide\"\n+++\n",
		"content/_index/cookie.md": "+++\nfragment = \"cookie\"\nweight = 84\nposition = \"static\"\n" +
			"[link]\n  text = \"CookieLinkRef\"\n  url_ref = \"about\"\n" +
			"[[buttons]]\n  text = \"CookieBtnRef\"\n  url_ref = \"docs/guide\"\n+++\nNotice.\n",
		"content/_index/stats.md": "+++\nfragment = \"stats\"\nweight = 86\n" +
			"[[metrics]]\n  value = \"100\"\n  label = \"StatRef\"\n  url_ref = \"about\"\n+++\n",
		"content/_index/embed.md": "+++\nfragment = \"embed\"\nweight = 88\ntitle = \"EmbedRef\"\nmedia_source_ref = \"docs/guide\"\n+++\n",
		"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 90\n[asset]\n  text = \"FooterRef\"\n  url_ref = \"about\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "url_ref/index.html")
	homeDOM := testkit.ParseHTML(homeHTML)

	countHref := func(href string) int {
		return len(homeDOM.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": href}}))
	}
	if n := countHref("/docs/guide/"); n != 12 {
		t.Fatalf("expected 12 resolved /docs/guide/ links across fragments, got %d", n)
	}
	if n := countHref("/about/"); n != 9 {
		t.Fatalf("expected 9 resolved /about/ links across fragments, got %d", n)
	}
	if ifr := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "embed"}).FindOne(testkit.Query{Tag: "iframe"}); ifr == nil || ifr.Attr("src") != "/docs/guide/" {
		t.Fatalf("embed media_source_ref did not resolve iframe src to /docs/guide/: %+v", ifr)
	}
	if n := countHref("/about/#content"); n != 1 {
		t.Fatalf("expected 1 resolved /about/#content anchor link, got %d", n)
	}
	postAbout := homeDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/about/#content"}})
	if postAbout == nil || !postAbout.HasClass("anchor") || postAbout.HasClass("active") || postAbout.HasClass("default-active") {
		t.Fatalf("expected anchor class and no active/default-active on /about/#content nav link, got %+v", postAbout)
	}

	nfDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
	if nfDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/docs/guide/"}}) == nil {
		t.Fatal("404 redirect_url_ref did not resolve to /docs/guide/")
	}
}

func TestBrokenURLRefFailsHugoBuild(t *testing.T) {
	t.Parallel()

	out := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n" +
			"[[buttons]]\n  text = \"Broken\"\n  url_ref = \"does/not/exist\"\n+++\n",
	})
	if !strings.Contains(out, "REF_NOT_FOUND") {
		t.Fatalf("expected REF_NOT_FOUND in Hugo error output, got:\n%s", out)
	}
}

func TestRelativeHashURLPreservedAcrossFragments(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"LocalNav\"\n    url = \"#local-nav\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"HomeNav\"\n    url = \"/#home-nav\"\n    weight = 20\n" +
		"  [[menu.main]]\n    name = \"DropParent\"\n    identifier = \"drop_parent\"\n    url = \"#\"\n    weight = 25\n" +
		"  [[menu.main]]\n    name = \"DropHashChild\"\n    url = \"/#child-hash\"\n    parent = \"drop_parent\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"ExtNav\"\n    url = \"https://other.example/#ext\"\n    weight = 30\n" +
		"  [[menu.footer]]\n    name = \"LocalFoot\"\n    url = \"#local-foot\"\n    weight = 10\n" +
		"  [[menu.footer]]\n    name = \"HomeFoot\"\n    url = \"/#home-foot\"\n    weight = 20\n" +
		"  [[menu.copyright_footer]]\n    name = \"LocalCopy\"\n    url = \"#local-copy\"\n    weight = 10\n" +
		"  [[menu.copyright_footer]]\n    name = \"HomeCopy\"\n    url = \"/#home-copy\"\n    weight = 20\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/sub/index.md":    "+++\ntitle = \"Sub\"\n+++\n",
		"content/sub/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Brand\"\n" +
			"[[prepend]]\n  name = \"PrepHash\"\n  url = \"#prep-local\"\n" +
			"[[postpend]]\n  name = \"PostHome\"\n  url = \"/#post-home\"\n+++\n",
		"content/sub/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n" +
			"[[buttons]]\n  text = \"ToDocs\"\n  url = \"#docs\"\n" +
			"[[buttons]]\n  text = \"ToTop\"\n  url = \"#\"\n" +
			"[[buttons]]\n  text = \"ToHomeHash\"\n  url = \"/#home-sec\"\n" +
			"[[buttons]]\n  text = \"ExtHash\"\n  url = \"https://other.example/#ext\"\n+++\n",
		"content/sub/hero.md": "+++\nfragment = \"hero\"\nweight = 15\ntitle = \"Hero\"\n" +
			"[[buttons]]\n  text = \"HeroHome\"\n  url = \"/#hero-sec\"\n+++\n",
		"content/sub/item.md": "+++\nfragment = \"item\"\nweight = 20\ntitle = \"Item\"\n" +
			"[[buttons]]\n  text = \"ItemHome\"\n  url = \"/#item-sec\"\n+++\n",
		"content/sub/carousel.md":    "+++\nfragment = \"carousel\"\nweight = 25\n+++\n",
		"content/sub/carousel/s1.md": "+++\nweight = 10\ntitle = \"Slide\"\nbutton_text = \"CarHome\"\nbutton_url = \"/#car-sec\"\n+++\n",
		"content/sub/table.md": "+++\nfragment = \"table\"\nweight = 30\n" +
			"[header]\n  [[header.values]]\n    text = \"Col\"\n" +
			"[[rows]]\n  [[rows.values]]\n    button = \"TblHome\"\n    url = \"/#tbl-sec\"\n+++\n",
		"content/sub/pricing.md":    "+++\nfragment = \"pricing\"\nweight = 35\n+++\n",
		"content/sub/pricing/p1.md": "+++\nweight = 10\ntitle = \"Plan\"\nprice = \"$9\"\nbutton_text = \"PriceHash\"\nbutton_url = \"#pricing-signup\"\n+++\n",
		"content/sub/stats.md": "+++\nfragment = \"stats\"\nweight = 40\n" +
			"[[metrics]]\n  value = \"1\"\n  label = \"StatHash\"\n  url = \"#stat-anchor\"\n+++\n",
		"content/sub/footer.md": "+++\nfragment = \"footer\"\nweight = 90\n" +
			"[asset]\n  text = \"FooterAssetHash\"\n  url = \"#footer-asset\"\n+++\n",
		"content/sub/copyright.md": "+++\nfragment = \"copyright\"\nweight = 95\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	subHTML := testkit.ReadPublicFile(t, pub, "sub/index.html")
	testkit.AssertBalancedHTML(t, subHTML, "sub/index.html")
	dom := testkit.ParseHTML(subHTML)

	wantHrefs := []string{
		"#local-nav", "/#home-nav", "#prep-local", "/#post-home", "/#child-hash",
		"#docs", "#", "/#home-sec", "/#hero-sec", "/#item-sec", "/#car-sec", "/#tbl-sec",
		"#pricing-signup", "#stat-anchor", "#footer-asset",
		"#local-foot", "/#home-foot", "#local-copy", "/#home-copy",
	}
	for _, href := range wantHrefs {
		a := dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": href}})
		if a == nil {
			t.Errorf("sub/index.html missing link with href=%q", href)
			continue
		}
		if href != "#" && !a.HasClass("anchor") {
			t.Errorf("sub/index.html link href=%q missing anchor class (classes=%v)", href, a.Classes())
		}
	}
	nav := dom.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	for _, navHref := range []string{"#local-nav", "/#home-nav", "#prep-local", "/#post-home", "/#child-hash"} {
		a := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": navHref}})
		if a == nil || !a.HasClass("anchor") || a.HasClass("active") || a.HasClass("default-active") {
			t.Errorf("nav link href=%q unexpected classes: %+v", navHref, a)
		}
	}
	btnToTop := dom.FindOne(testkit.Query{Tag: "section", ID: "buttons"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#"}})
	if btnToTop == nil || !btnToTop.HasClass("anchor") {
		t.Errorf("buttons href=# missing anchor class: %+v", btnToTop)
	}
	for _, ext := range dom.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://other.example/#ext"}}) {
		if ext.HasClass("anchor") {
			t.Errorf("external hash link unexpectedly has anchor class: %+v", ext.Attrs)
		}
	}
	for _, bad := range []string{"/#local-nav", "/#prep-local", "/#docs", "/#", "/#local-foot", "/#local-copy"} {
		if dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": bad}}) != nil {
			t.Errorf("sub/index.html unexpectedly rewrote relative hash link to %q", bad)
		}
	}
}

func TestSubpathMultilingualFrontMatterAndShortcodeURLs(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages.en]\n  locale = \"en-US\"\n  weight = 1\n" +
		"[languages.de]\n  locale = \"de-DE\"\n  weight = 2\n"

	sharedFragments := func(title string) map[string]string {
		return map[string]string{
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"BRAND\"\n" +
				"[[prepend]]\n  name = \"PrepAction\"\n  url = \"/#action\"\n" +
				"[[prepend]]\n  name = \"PrepLocal\"\n  url = \"#local\"\n" +
				"[[postpend]]\n  name = \"PostAbout\"\n  url = \"/about/\"\n" +
				"[[postpend]]\n  name = \"PostExt\"\n  url = \"https://other.example/#ext\"\n" +
				"[[postpend]]\n  name = \"PostProto\"\n  url = \"//cdn.example.test/#x\"\n+++\n",
			"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\ntitle = \"NotFound\"\n+++\n",
			"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n" +
				"[[buttons]]\n  text = \"BtnAction\"\n  url = \"/#action\"\n" +
				"[[buttons]]\n  text = \"BtnAbout\"\n  url = \"/about/\"\n" +
				"[[buttons]]\n  text = \"BtnLocal\"\n  url = \"#local\"\n" +
				"[[buttons]]\n  text = \"BtnExt\"\n  url = \"https://other.example/#ext\"\n" +
				"[[buttons]]\n  text = \"BtnProto\"\n  url = \"//cdn.example.test/#x\"\n+++\n",
			"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"" + title + "\"\n" +
				"[[buttons]]\n  text = \"HeroAction\"\n  url = \"/#action\"\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 30\ntitle = \"SC\"\n+++\n" +
				"{{< button text=\"SCAction\" url=\"/#action\" />}} " +
				"{{< button text=\"SCAbout\" url=\"/about/\" />}} " +
				"{{< button text=\"SCLocal\" url=\"#local\" />}} " +
				"{{< button text=\"SCExt\" url=\"https://other.example/#ext\" />}} " +
				"{{< button text=\"SCProto\" url=\"//cdn.example.test/#x\" />}} " +
				"{{< icon title=\"IconAction\" icon=\"fas fa-link\" url=\"/#action\" >}} " +
				"{{< icon title=\"IconAbout\" icon=\"fas fa-link\" url=\"/about/\" >}} " +
				"{{< icon title=\"IconExt\" icon=\"fas fa-link\" url=\"https://other.example/#ext\" >}}\n",
		}
	}

	files := sharedFragments("Hero")
	files["static/images/logo.svg"] = testkit.SVGSample
	files["content/_index.md"] = "+++\ntitle = \"Home\"\n+++\n"
	files["content/_index.de.md"] = "+++\ntitle = \"Start\"\n+++\n"
	files["content/_index/index.md"] = "+++\nheadless = true\n+++\n"
	files["content/_index/index.de.md"] = "+++\nheadless = true\n+++\n"
	files["content/_index/buttons.de.md"] = files["content/_index/buttons.md"]
	files["content/_index/hero.de.md"] = strings.Replace(files["content/_index/hero.md"], "Hero", "Held", 1)
	files["content/_index/content.de.md"] = files["content/_index/content.md"]

	pub := testkit.BuildSite(t, files, testkit.WithBaseURL("https://example.test/sub/"), testkit.WithExtraConfig(langCfg))

	checkPage := func(rel, actionHref, aboutHref string) {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, rel))

		// /#action links across nav prepend, buttons, hero, button shortcode, icon shortcode (5 total)
		actionLinks := dom.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": actionHref}})
		if len(actionLinks) != 5 {
			t.Fatalf("%s: expected 5 links with href=%q, got %d", rel, actionHref, len(actionLinks))
		}
		for _, a := range actionLinks {
			if !a.HasClass("anchor") {
				t.Errorf("%s: link href=%q missing anchor class (%v)", rel, actionHref, a.Classes())
			}
		}

		// /about/ links across nav postpend, buttons, button shortcode, icon shortcode (4 total)
		aboutLinks := dom.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": aboutHref}})
		if len(aboutLinks) != 4 {
			t.Fatalf("%s: expected 4 links with href=%q, got %d", rel, aboutHref, len(aboutLinks))
		}
		for _, a := range aboutLinks {
			if a.HasClass("anchor") {
				t.Errorf("%s: non-hash link href=%q unexpectedly has anchor class (%v)", rel, aboutHref, a.Classes())
			}
		}

		// #local stays #local with anchor class (nav prepend, buttons, button shortcode)
		localLinks := dom.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#local"}})
		if len(localLinks) != 3 {
			t.Fatalf("%s: expected 3 #local links, got %d", rel, len(localLinks))
		}
		for _, a := range localLinks {
			if !a.HasClass("anchor") {
				t.Errorf("%s: #local link missing anchor class (%v)", rel, a.Classes())
			}
		}

		// External and protocol-relative hash links stay untouched without anchor class
		for _, extHref := range []string{"https://other.example/#ext", "//cdn.example.test/#x"} {
			extLinks := dom.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": extHref}})
			if len(extLinks) < 2 {
				t.Fatalf("%s: expected at least 2 links with href=%q, got %d", rel, extHref, len(extLinks))
			}
			for _, a := range extLinks {
				if a.HasClass("anchor") {
					t.Errorf("%s: external link href=%q unexpectedly has anchor class", rel, extHref)
				}
			}
		}

		// Ensure no link dropped /sub/
		if dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#action"}}) != nil ||
			dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/about/"}}) != nil ||
			dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/de/#action"}}) != nil ||
			dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/de/about/"}}) != nil {
			t.Errorf("%s: found link that dropped /sub/ subpath", rel)
		}
	}

	checkPage("index.html", "/sub/#action", "/sub/about/")
	checkPage("de/index.html", "/sub/de/#action", "/sub/de/about/")

	en404 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
	if en404.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/sub/"}}) == nil {
		t.Fatal("EN 404 default redirect button did not resolve to /sub/")
	}
	de404 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "de/404.html"))
	if de404.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/sub/de/"}}) == nil {
		t.Fatal("DE 404 default redirect button did not resolve to /sub/de/")
	}
}
