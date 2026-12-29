package fragments

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestLinkTargetAttributeAcrossFragments(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"DefaultMain\"\n    url = \"/default-main\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"BlankMain\"\n    url = \"https://external.example/main-blank\"\n    weight = 20\n" +
		"    [menu.main.params]\n      target = \"_blank\"\n" +
		"  [[menu.main]]\n    name = \"ParentMenu\"\n    identifier = \"parent_menu\"\n    weight = 30\n" +
		"  [[menu.main]]\n    name = \"ChildBlank\"\n    url = \"https://external.example/child-blank\"\n    parent = \"parent_menu\"\n    weight = 10\n" +
		"    [menu.main.params]\n      target = \"_blank\"\n" +
		"  [[menu.footer]]\n    name = \"FooterBlank\"\n    url = \"https://external.example/footer-link\"\n    weight = 10\n" +
		"    [menu.footer.params]\n      target = \"_blank\"\n" +
		"  [[menu.footer_social]]\n    name = \"SocialBlank\"\n    url = \"https://external.example/social\"\n    pre = \"fab fa-github\"\n    weight = 10\n" +
		"    [menu.footer_social.params]\n      target = \"_blank\"\n" +
		"  [[menu.copyright_footer]]\n    name = \"CopyrightBlank\"\n    url = \"https://external.example/legal\"\n    weight = 10\n" +
		"    [menu.copyright_footer.params]\n      target = \"_blank\"\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"NAV_BRAND\"\n" +
			"[[prepend]]\n  name = \"PrepDefault\"\n  url = \"/prep-default\"\n" +
			"[[prepend]]\n  name = \"PrepBlank\"\n  url = \"https://external.example/prep\"\n  target = \"_blank\"\n" +
			"[[postpend]]\n  name = \"PostSelf\"\n  url = \"/post-self\"\n  target = \"_self\"\n" +
			"[repo_button]\n  text = \"RepoBlank\"\n  url = \"https://external.example/repo\"\n  target = \"_blank\"\n" +
			"[[buttons]]\n  title = \"GitLab\"\n  text = \"NavBtnBlank\"\n  url = \"https://external.example/nav-btn-blank\"\n  target = \"_blank\"\n" +
			"[[buttons]]\n  title = \"Bitbucket\"\n  text = \"NavBtnDefault\"\n  url = \"/nav-btn-default\"\n+++\n",
		"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n" +
			"[[buttons]]\n  text = \"BtnsFragDefault\"\n  url = \"/btns-default\"\n" +
			"[[buttons]]\n  text = \"BtnsFragBlank\"\n  url = \"https://external.example/btns-blank\"\n  target = \"_blank\"\n+++\n",
		"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HERO\"\n" +
			"[[buttons]]\n  text = \"HeroDefault\"\n  url = \"/hero-default\"\n" +
			"[[buttons]]\n  text = \"HeroBlank\"\n  url = \"https://external.example/hero-blank\"\n  target = \"_blank\"\n+++\n",
		"content/_index/item_buttons.md": "+++\nfragment = \"item\"\nweight = 30\nalign = \"left\"\ntitle = \"ITEM_NO_ASSET\"\n" +
			"[[buttons]]\n  text = \"ItemNoAssetDefault\"\n  url = \"/item-default\"\n" +
			"[[buttons]]\n  text = \"ItemNoAssetBlank\"\n  url = \"https://external.example/item-blank\"\n  target = \"_blank\"\n+++\n",
		"content/_index/item_asset.md": "+++\nfragment = \"item\"\nweight = 35\nalign = \"left\"\ntitle = \"ITEM_WITH_ASSET\"\n" +
			"[asset]\n  image = \"sample.png\"\n  text = \"ItemAssetImg\"\n  url = \"https://external.example/item-asset\"\n  target = \"_blank\"\n" +
			"[[buttons]]\n  text = \"ItemWithAssetBlank\"\n  url = \"https://external.example/item-with-asset-btn\"\n  target = \"_blank\"\n+++\n",
		"content/_index/items.md": "+++\nfragment = \"items\"\nweight = 40\ntitle = \"ITEMS\"\n+++\n",
		"content/_index/items/c1.md": "+++\nweight = 10\ntitle = \"ItemColBlank\"\n" +
			"[asset]\n  icon = \"fas fa-star\"\n  url = \"https://external.example/items-c1\"\n  target = \"_blank\"\n+++\n",
		"content/_index/table.md": "+++\nfragment = \"table\"\nweight = 50\ntitle = \"TABLE\"\n" +
			"[header]\n  [[header.values]]\n    text = \"A\"\n  [[header.values]]\n    text = \"B\"\n  [[header.values]]\n    text = \"C\"\n" +
			"[[rows]]\n" +
			"  [[rows.values]]\n    button = \"TableBtnDefault\"\n    url = \"/tbl-default\"\n" +
			"  [[rows.values]]\n    button = \"TableBtnBlank\"\n    url = \"https://external.example/tbl-btn\"\n    target = \"_blank\"\n" +
			"  [[rows.values]]\n    icon = \"fas fa-link\"\n    url = \"https://external.example/tbl-icon\"\n    target = \"_blank\"\n+++\n",
		"content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 60\ntitle = \"PRICING\"\n+++\n",
		"content/_index/pricing/default_plan.md": "+++\nweight = 10\ntitle = \"Default Plan\"\nprice = \"$9\"\n" +
			"button_text = \"PricingDefault\"\nbutton_url = \"/pricing-default\"\n" +
			"[[features]]\n  text = \"Base\"\n  icon = \"fas fa-check\"\n+++\n",
		"content/_index/pricing/blank_plan.md": "+++\nweight = 20\ntitle = \"Blank Plan\"\nprice = \"$19\"\n" +
			"button_text = \"PricingBlank\"\nbutton_url = \"https://external.example/pricing-blank\"\nbutton_target = \"_blank\"\n" +
			"[[features]]\n  text = \"Pro\"\n  icon = \"fas fa-check\"\n+++\n",
		"content/_index/pricing/target_fallback_plan.md": "+++\nweight = 30\ntitle = \"Fallback Plan\"\nprice = \"$29\"\n" +
			"button_text = \"PricingFallback\"\nbutton_url = \"https://external.example/pricing-fallback\"\ntarget = \"_blank\"\n+++\n",
		"content/_index/author.md": "+++\nfragment = \"author\"\nweight = 65\nname = \"Auth\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"AuthorIcon\"\n  url = \"https://external.example/author-icon\"\n  target = \"_blank\"\n+++\n",
		"content/_index/carousel.md": "+++\nfragment = \"carousel\"\nweight = 66\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"Slide\"\nbutton_text = \"CarBlank\"\nbutton_url = \"https://external.example/carousel-blank\"\nbutton_target = \"_blank\"\n+++\n",
		"content/_index/cookie.md": "+++\nfragment = \"cookie\"\nweight = 67\nposition = \"static\"\n" +
			"[link]\n  text = \"CookieLink\"\n  url = \"https://external.example/cookie-link\"\n  target = \"_blank\"\n" +
			"[[buttons]]\n  text = \"CookieBtn\"\n  url = \"https://external.example/cookie-btn\"\n  target = \"_blank\"\n+++\nNotice.\n",
		"content/_index/stats.md": "+++\nfragment = \"stats\"\nweight = 68\n" +
			"[[metrics]]\n  value = \"99\"\n  label = \"Uptime\"\n  url = \"https://external.example/stats-blank\"\n  target = \"_blank\"\n+++\n",
		"content/_index/shortcodes.md": "+++\nfragment = \"content\"\nweight = 69\ntitle = \"Shortcodes\"\n+++\n" +
			"{{< button text=\"SCBtnBlank\" url=\"https://external.example/sc-btn\" target=\"_blank\" />}} " +
			"{{< icon icon=\"fas fa-star\" title=\"SCIconBlank\" url=\"https://external.example/sc-icon\" target=\"_blank\" >}}\n",
		"content/_index/member_multi.md": "+++\nfragment = \"member\"\nweight = 70\ntitle = \"TEAM_MULTI\"\n+++\n",
		"content/_index/member_multi/alice.md": "+++\nweight = 10\ntitle = \"Alice\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"AliceIcon\"\n  url = \"https://external.example/alice\"\n  target = \"_blank\"\n+++\n",
		"content/_index/member_multi/bob.md": "+++\nweight = 20\ntitle = \"Bob\"\n" +
			"[[icons]]\n  icon = \"fab fa-twitter\"\n  text = \"BobIcon\"\n  url = \"https://external.example/bob\"\n  target = \"_blank\"\n+++\n",
		"content/_index/member_single.md": "+++\nfragment = \"member\"\nweight = 75\ntitle = \"TEAM_SINGLE\"\n+++\n",
		"content/_index/member_single/solo.md": "+++\nweight = 10\ntitle = \"Solo\"\n" +
			"[[icons]]\n  icon = \"fab fa-linkedin\"\n  text = \"SoloIcon\"\n  url = \"https://external.example/solo\"\n  target = \"_blank\"\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 80\ntitle = \"PORTFOLIO\"\n+++\n",
		"content/_index/portfolio/proj.md": "+++\nweight = 10\ntitle = \"PortfolioProj\"\n" +
			"item_url = \"https://external.example/portfolio-proj\"\nitem_target = \"_blank\"\n" +
			"[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 90\n" +
			"[asset]\n  text = \"FooterAssetBlank\"\n  url = \"https://external.example/footer-asset\"\n  target = \"_blank\"\n+++\n",
		"content/_index/copyright.md": "+++\nfragment = \"copyright\"\nweight = 100\n+++\n",
		"content/_global/index.md":    "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"redirect_url = \"https://external.example/home\"\n" +
			"button_target = \"_blank\"\nbutton_text = \"NotFoundBlank\"\n" +
			"[asset]\n  image = \"sample.png\"\n+++\n",
	}, testkit.WithExtraConfig(cfg), testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	notFoundDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
	anchors := homeDOM.FindAll(testkit.Query{Tag: "a"})

	byHref := func(href string) []*testkit.HTMLNode {
		var out []*testkit.HTMLNode
		for _, a := range anchors {
			if a.Attr("href") == href {
				out = append(out, a)
			}
		}
		return out
	}
	assertBlank := func(nodes []*testkit.HTMLNode, wantCount int, label string) {
		t.Helper()
		if len(nodes) != wantCount {
			t.Fatalf("%s: got %d links, want %d", label, len(nodes), wantCount)
		}
		for _, n := range nodes {
			if n.Attr("target") != "_blank" || n.Attr("rel") != "noopener noreferrer" {
				t.Fatalf("%s: target=%q rel=%q", label, n.Attr("target"), n.Attr("rel"))
			}
		}
	}
	assertUnset := func(nodes []*testkit.HTMLNode, wantCount int, label string) {
		t.Helper()
		if len(nodes) != wantCount {
			t.Fatalf("%s: got %d links, want %d", label, len(nodes), wantCount)
		}
		for _, n := range nodes {
			if n.HasAttr("target") || n.HasAttr("rel") {
				t.Fatalf("%s: expected no target/rel, got target=%q rel=%q", label, n.Attr("target"), n.Attr("rel"))
			}
		}
	}

	assertUnset(byHref("/prep-default"), 1, "prep-default")
	assertBlank(byHref("https://external.example/prep"), 1, "prep-blank")
	postSelf := byHref("/post-self")
	if len(postSelf) != 1 || postSelf[0].Attr("target") != "_self" || postSelf[0].HasAttr("rel") {
		t.Fatalf("unexpected post-self link: %+v", postSelf)
	}

	assertUnset(byHref("/default-main"), 1, "default-main")
	assertBlank(byHref("https://external.example/main-blank"), 1, "main-blank")
	assertBlank(byHref("https://external.example/child-blank"), 1, "child-blank")
	var dropdowns []*testkit.HTMLNode
	for _, a := range anchors {
		if a.Attr("data-toggle") == "dropdown" {
			dropdowns = append(dropdowns, a)
		}
	}
	assertUnset(dropdowns, 1, "dropdown")

	assertBlank(byHref("https://external.example/repo"), 1, "repo")
	assertBlank(byHref("https://external.example/nav-btn-blank"), 1, "nav-btn-blank")
	assertUnset(byHref("/nav-btn-default"), 1, "nav-btn-default")

	assertUnset(byHref("/btns-default"), 1, "btns-default")
	assertBlank(byHref("https://external.example/btns-blank"), 1, "btns-blank")
	assertUnset(byHref("/hero-default"), 1, "hero-default")
	assertBlank(byHref("https://external.example/hero-blank"), 1, "hero-blank")

	assertUnset(byHref("/item-default"), 1, "item-default")
	assertBlank(byHref("https://external.example/item-blank"), 1, "item-blank")
	assertBlank(byHref("https://external.example/item-asset"), 2, "item-asset")
	assertBlank(byHref("https://external.example/item-with-asset-btn"), 1, "item-with-asset-btn")

	assertBlank(byHref("https://external.example/items-c1"), 2, "items-c1")

	assertUnset(byHref("/tbl-default"), 1, "tbl-default")
	assertBlank(byHref("https://external.example/tbl-btn"), 1, "tbl-btn")
	assertBlank(byHref("https://external.example/tbl-icon"), 1, "tbl-icon")

	assertUnset(byHref("/pricing-default"), 1, "pricing-default")
	assertBlank(byHref("https://external.example/pricing-blank"), 1, "pricing-blank")
	assertBlank(byHref("https://external.example/pricing-fallback"), 1, "pricing-target-fallback")

	assertBlank(byHref("https://external.example/author-icon"), 1, "author-icon")
	assertBlank(byHref("https://external.example/carousel-blank"), 1, "carousel-blank")
	assertBlank(byHref("https://external.example/cookie-link"), 1, "cookie-link")
	assertBlank(byHref("https://external.example/cookie-btn"), 1, "cookie-btn")
	assertBlank(byHref("https://external.example/stats-blank"), 1, "stats-blank")
	assertBlank(byHref("https://external.example/sc-btn"), 1, "shortcode-btn")
	assertBlank(byHref("https://external.example/sc-icon"), 1, "shortcode-icon")

	assertBlank(byHref("https://external.example/alice"), 1, "alice")
	assertBlank(byHref("https://external.example/bob"), 1, "bob")
	assertBlank(byHref("https://external.example/solo"), 1, "solo")

	assertBlank(byHref("https://external.example/portfolio-proj"), 1, "portfolio-proj")

	assertBlank(byHref("https://external.example/footer-asset"), 1, "footer-asset")
	assertBlank(byHref("https://external.example/footer-link"), 1, "footer-link")
	assertBlank(byHref("https://external.example/social"), 1, "social")
	assertBlank(byHref("https://external.example/legal"), 1, "legal")

	nfLinks := notFoundDOM.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://external.example/home"}})
	assertBlank(nfLinks, 1, "404-home")
}
