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
	if n := countHref("/docs/guide/"); n != 10 {
		t.Fatalf("expected 10 resolved /docs/guide/ links across fragments, got %d", n)
	}
	if n := countHref("/about/"); n != 7 {
		t.Fatalf("expected 7 resolved /about/ links across fragments, got %d", n)
	}
	if n := countHref("/about/#content"); n != 1 {
		t.Fatalf("expected 1 resolved /about/#content anchor link, got %d", n)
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
		"  [[menu.footer]]\n    name = \"LocalFoot\"\n    url = \"#local-foot\"\n    weight = 10\n" +
		"  [[menu.copyright_footer]]\n    name = \"LocalCopy\"\n    url = \"#local-copy\"\n    weight = 10\n"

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
			"[[buttons]]\n  text = \"ToHomeHash\"\n  url = \"/#home-sec\"\n+++\n",
		"content/sub/footer.md":    "+++\nfragment = \"footer\"\nweight = 90\n+++\n",
		"content/sub/copyright.md": "+++\nfragment = \"copyright\"\nweight = 95\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	subHTML := testkit.ReadPublicFile(t, pub, "sub/index.html")
	testkit.AssertBalancedHTML(t, subHTML, "sub/index.html")
	dom := testkit.ParseHTML(subHTML)

	wantHrefs := []string{"#local-nav", "/#home-nav", "#prep-local", "/#post-home", "#docs", "#", "/#home-sec", "#local-foot", "#local-copy"}
	for _, href := range wantHrefs {
		if dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": href}}) == nil {
			t.Errorf("sub/index.html missing link with href=%q", href)
		}
	}
	for _, bad := range []string{"/#local-nav", "/#prep-local", "/#docs", "/#", "/#local-foot", "/#local-copy"} {
		if dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": bad}}) != nil {
			t.Errorf("sub/index.html unexpectedly rewrote relative hash link to %q", bad)
		}
	}
}
