package architecture

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestImageResourceFallthroughPriorityAndResize(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME_BUNDLE_HERO\"\n[asset]\n  image = \"home.png\"\n+++\n",
		"content/sec/_index.md":   "+++\ntitle = \"Sec\"\n+++\n",
		"content/sec/p1/index.md": "+++\ntitle = \"P1\"\n+++\n",
		"content/sec/p1/from_page.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FROM_PAGE\"\n[asset]\n  image = \"shared.png\"\n+++\n",
		"content/sec/p1/from_frag/index.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"FROM_FRAG\"\n[asset]\n  image = \"shared.png\"\n+++\n",
		"content/sec/p1/from_static.md": "+++\nfragment = \"content\"\nweight = 30\ntitle = \"FROM_STATIC\"\n[asset]\n  image = \"static-only.png\"\n+++\n",
		"content/sec/p1/member.md":       "+++\nfragment = \"member\"\nweight = 40\ntitle = \"TEAM\"\n+++\n",
		"content/sec/p1/member/alice.md": "+++\nweight = 10\ntitle = \"Alice\"\n[asset]\n  image = \"page-only.png\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/static-only.png":        testkit.PNG1x1,
		"content/_index/home.png":              testkit.PNG1x1,
		"content/sec/p1/shared.png":            testkit.PNG1x1,
		"content/sec/p1/page-only.png":         testkit.PNG1x1,
		"content/sec/p1/from_frag/shared.png":  testkit.PNG1x1,
	}))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	if !strings.Contains(homeHTML, "/_index/home.png") {
		t.Fatal("missing /_index/home.png")
	}

	p1DOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "sec/p1/index.html"))
	var imgs []string
	for _, img := range p1DOM.FindAll(testkit.Query{Tag: "img"}) {
		imgs = append(imgs, img.Attr("src"))
	}
	if len(imgs) < 4 {
		t.Fatalf("expected >= 4 images, got %v", imgs)
	}
	if !slices.Equal(imgs[:3], []string{"/sec/p1/shared.png", "/sec/p1/from_frag/shared.png", "/images/static-only.png"}) {
		t.Fatalf("imgs[:3] = %v", imgs[:3])
	}
	if !regexp.MustCompile(`^/sec/p1/page-only_hu_.*\.png$`).MatchString(imgs[3]) {
		t.Fatalf("expected resized member image, got %q", imgs[3])
	}
}

func TestSubitemImageFallthroughOnHeadlessIndexAndGlobalBundles(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":       "+++\nheadless = true\n+++\n",
		"content/_global/partners.md":    "+++\nfragment = \"items\"\nweight = 90\ntitle = \"GLOBAL_PARTNERS\"\n+++\n",
		"content/_global/partners/p1.md": "+++\nweight = 10\ntitle = \"GlobalPartner\"\n[asset]\n  image = \"partner.png\"\n  text = \"GlobalPartner\"\n+++\n",
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/team.md":         "+++\nfragment = \"member\"\nweight = 10\ntitle = \"HOME_TEAM\"\n+++\n",
		"content/_index/team/alice.md":   "+++\nweight = 10\ntitle = \"Alice\"\n[asset]\n  image = \"alice.png\"\n+++\n",
		"content/_index/team/bob.md":     "+++\nweight = 20\ntitle = \"Bob\"\n[asset]\n  image = \"page-avatar.png\"\n+++\n",
		"content/_index/team/carol.md":   "+++\nweight = 30\ntitle = \"Carol\"\n[asset]\n  image = \"static-only.png\"\n+++\n",
		"content/_index/clients.md":      "+++\nfragment = \"items\"\nweight = 20\ntitle = \"HOME_CLIENTS\"\n+++\n",
		"content/_index/clients/logo.svg": testkit.SVGSample,
		"content/_index/clients/a.md":    "+++\nweight = 10\ntitle = \"ClientSVG\"\n[asset]\n  image = \"logo.svg\"\n  text = \"ClientSVG\"\n+++\n",
		"content/_index/clients/b.md":    "+++\nweight = 20\ntitle = \"ClientStatic\"\n[asset]\n  image = \"static-only.png\"\n  text = \"ClientStatic\"\n+++\n",
		"content/sec/_index.md":          "+++\ntitle = \"Sec\"\n+++\n",
		"content/sec/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/sec/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"SEC_PORTFOLIO\"\n+++\n",
		"content/sec/_index/portfolio/proj1.md": "+++\nweight = 10\ntitle = \"Proj1\"\n" +
			"[background]\n  image = \"sec-bg.png\"\n  text = \"SecBg\"\n" +
			"[asset]\n  image = \"shot.png\"\n  text = \"SecShot\"\n+++\n",
		"content/sec/leaf/index.md":         "+++\ntitle = \"Leaf\"\n+++\n",
		"content/sec/leaf/body.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"LEAF_BODY\"\n+++\n",
		"content/a/_index.md":               "+++\ntitle = \"A\"\n+++\n",
		"content/a/b/_index.md":             "+++\ntitle = \"B\"\n+++\n",
		"content/a/b/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/a/b/_index/team.md":        "+++\nfragment = \"member\"\nweight = 10\ntitle = \"NESTED_TEAM\"\n+++\n",
		"content/a/b/_index/team/nested.md": "+++\nweight = 10\ntitle = \"NestedSolo\"\n[asset]\n  image = \"nested.png\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/static-only.png":       testkit.PNG1x1,
		"content/_global/partners/partner.png": testkit.PNG1x1,
		"content/_index/page-avatar.png":      testkit.PNG1x1,
		"content/_index/team/alice.png":       testkit.PNG1x1,
		"content/sec/_index/sec-bg.png":       testkit.PNG1x1,
		"content/sec/_index/portfolio/shot.png": testkit.PNG1x1,
		"content/a/b/_index/team/nested.png":  testkit.PNG1x1,
	}))

	imgMap := func(relHTML string) map[string]string {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, relHTML))
		m := make(map[string]string)
		for _, img := range dom.FindAll(testkit.Query{Tag: "img"}) {
			m[img.Attr("alt")] = img.Attr("src")
		}
		return m
	}
	assertMatch := func(m map[string]string, alt, pattern string) {
		t.Helper()
		if !regexp.MustCompile(pattern).MatchString(m[alt]) {
			t.Fatalf("img alt=%q src=%q did not match %s", alt, m[alt], pattern)
		}
	}

	homeImgs := imgMap("index.html")
	assertMatch(homeImgs, "Alice", `^/_index/team/alice_hu_.*\.png$`)
	assertMatch(homeImgs, "Bob", `^/_index/page-avatar_hu_.*\.png$`)
	if homeImgs["Carol"] != "/images/static-only.png" ||
		homeImgs["ClientSVG"] != "/_index/clients/logo.svg" ||
		homeImgs["ClientStatic"] != "/images/static-only.png" {
		t.Fatalf("unexpected home imgs: %v", homeImgs)
	}
	assertMatch(homeImgs, "GlobalPartner", `^/_global/partners/partner_hu_.*\.png$`)

	secImgs := imgMap("sec/index.html")
	assertMatch(secImgs, "SecBg", `^/sec/_index/sec-bg_hu_.*\.png$`)
	assertMatch(secImgs, "SecShot", `^/sec/_index/portfolio/shot_hu_.*\.png$`)
	assertMatch(secImgs, "GlobalPartner", `^/_global/partners/partner_hu_.*\.png$`)

	leafImgs := imgMap("sec/leaf/index.html")
	assertMatch(leafImgs, "GlobalPartner", `^/_global/partners/partner_hu_.*\.png$`)

	nestedImgs := imgMap("a/b/index.html")
	assertMatch(nestedImgs, "NestedSolo", `^/a/b/_index/team/nested_hu_.*\.png$`)
}

func TestSubitemsDiscoveryWeightSortingAndDisabledFiltering(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/items.md":        "+++\nfragment = \"items\"\nweight = 10\ntitle = \"FEATURES\"\n+++\n",
		"content/_index/items/second.md": "+++\nweight = 20\ntitle = \"SECOND_ITEM\"\n+++\nSecond text\n",
		"content/_index/items/first.md":  "+++\nweight = 10\ntitle = \"FIRST_ITEM\"\n+++\nFirst text\n",
		"content/_index/items/hidden.md": "+++\nweight = 5\ndisabled = true\ntitle = \"DISABLED_ITEM\"\n+++\nHidden text\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	dom := testkit.ParseHTML(html)
	cols := dom.FindOne(testkit.Query{Tag: "section", ID: "items"}).FindAll(testkit.Query{Tag: "div", Class: "items-column"})
	var got []string
	for _, c := range cols {
		got = append(got, strings.TrimSpace(c.FindOne(testkit.Query{Tag: "h3"}).Text()))
	}
	if !slices.Equal(got, []string{"FIRST_ITEM", "SECOND_ITEM"}) || strings.Contains(html, "DISABLED_ITEM") {
		t.Fatalf("subitems = %v", got)
	}
}

func TestImageHelperCustomContentDir(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                 "contentDir = \"pages\"\n" + testkit.BaseConfig("", ""),
		"pages/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"pages/sec/p1/index.md":     "+++\ntitle = \"P1\"\n+++\n",
		"pages/sec/p1/page_frag.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"PAGE_RES\"\n[asset]\n  image = \"page.png\"\n+++\n",
		"pages/sec/p1/sub/index.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"FRAG_RES\"\n[asset]\n  image = \"frag.png\"\n+++\n",
	}, map[string][]byte{
		"pages/sec/p1/page.png":     testkit.PNG1x1,
		"pages/sec/p1/sub/frag.png": testkit.PNG1x1,
	})
	if _, err := testkit.RunHugo(siteDir, nil, nil); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	pub := filepath.Join(siteDir, "public")

	html := testkit.ReadPublicFile(t, pub, "sec/p1/index.html")
	if !strings.Contains(html, "/sec/p1/page.png") || !strings.Contains(html, "/sec/p1/sub/frag.png") {
		t.Fatalf("expected page-local and fragment-local images to resolve with custom contentDir")
	}
}

func TestDisabledSubitemsAcrossAllConsumingFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/faq.md":         "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/faq/q_on.md":    "+++\ntitle = \"FAQ_ACTIVE\"\nweight = 10\n+++\nActive\n",
		"content/_index/faq/q_off.md":   "+++\ntitle = \"FAQ_DISABLED\"\ndisabled = true\nweight = 20\n+++\nHidden\n",
		"content/_index/member.md":      "+++\nfragment = \"member\"\nweight = 20\n+++\n",
		"content/_index/member/m1.md":   "+++\ntitle = \"MEMBER_ACTIVE\"\nweight = 10\n+++\nBio\n",
		"content/_index/member/m2.md":   "+++\ntitle = \"MEMBER_DISABLED\"\ndisabled = true\nweight = 20\n+++\nHidden\n",
		"content/_index/portfolio.md":   "+++\nfragment = \"portfolio\"\nweight = 30\n+++\n",
		"content/_index/portfolio/p1.md": "+++\ntitle = \"PORT_ACTIVE\"\nweight = 10\n+++\n",
		"content/_index/portfolio/p2.md": "+++\ntitle = \"PORT_DISABLED\"\ndisabled = true\nweight = 20\n+++\n",
		"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 40\n+++\n",
		"content/_index/pricing/pl1.md": "+++\ntitle = \"PLAN_ACTIVE\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/_index/pricing/pl2.md": "+++\ntitle = \"PLAN_DISABLED\"\nprice = \"$99\"\nhighlight = true\ndisabled = true\nweight = 20\n+++\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	for _, absent := range []string{"FAQ_DISABLED", "MEMBER_DISABLED", "PORT_DISABLED", "PLAN_DISABLED", "$99"} {
		if strings.Contains(html, absent) {
			t.Fatalf("disabled subitem %q leaked into rendered HTML", absent)
		}
	}
	for _, want := range []string{"FAQ_ACTIVE", "MEMBER_ACTIVE", "PORT_ACTIVE", "PLAN_ACTIVE"} {
		if !strings.Contains(html, want) {
			t.Fatalf("active subitem %q missing from rendered HTML", want)
		}
	}
	dom := testkit.ParseHTML(html)
	memberSec := dom.FindOne(testkit.Query{Tag: "section", ID: "member"})
	if memberSec.FindOne(testkit.Query{Tag: "div", Class: "card"}) == nil {
		t.Fatalf("member with 1 active + 1 disabled subitem should render single-member card layout")
	}
	if len(dom.FindOne(testkit.Query{Tag: "section", ID: "portfolio"}).FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})) != 1 {
		t.Fatalf("expected 1 active portfolio item")
	}
	if len(dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"}).FindAll(testkit.Query{Tag: "div", Class: "pricing-plan"})) != 1 {
		t.Fatalf("expected 1 active pricing plan")
	}
}

func TestCollectionDirectoryBundleExcludesControllerIndexAndOverridesGlobal(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_global/index.md":      "+++\nheadless = true\n+++\n",
		"content/_global/team.md":       "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/_global/team/g1.md":    "+++\ntitle = \"GLOBAL_MEMBER_1\"\nweight = 10\n+++\n",
		"content/_global/team/g2.md":    "+++\ntitle = \"GLOBAL_MEMBER_2\"\nweight = 20\n+++\n",
		"content/about/index.md":        "+++\ntitle = \"About\"\n+++\n",
		"content/about/team/index.md":   "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/about/team/solo.md":    "+++\ntitle = \"SOLO_LOCAL\"\nweight = 10\n+++\nBio\n",
		"content/about/features/index.md": "+++\nfragment = \"items\"\nweight = 20\n+++\n",
		"content/about/features/f1.md":  "+++\ntitle = \"ONLY_FEATURE\"\nweight = 10\n+++\nDesc\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))

	aboutHTML := testkit.ReadPublicFile(t, pub, "about/index.html")
	if strings.Contains(aboutHTML, "GLOBAL_MEMBER") || !strings.Contains(aboutHTML, "SOLO_LOCAL") {
		t.Fatalf("about/team/index.md should override _global/team.md")
	}
	dom := testkit.ParseHTML(aboutHTML)
	if dom.FindOne(testkit.Query{Tag: "section", ID: "team"}).FindOne(testkit.Query{Tag: "div", Class: "card"}) == nil {
		t.Fatalf("team/index.md + solo.md should exclude index.md and render single-member card")
	}
	cols := dom.FindOne(testkit.Query{Tag: "section", ID: "features"}).FindAll(testkit.Query{Tag: "div", Class: "items-column"})
	if len(cols) != 1 {
		t.Fatalf("features/index.md + f1.md items-column count = %d, want 1", len(cols))
	}
}
