package architecture

import (
	stdhtml "html"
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
		"content/_index/slides.md":          "+++\nfragment = \"carousel\"\nweight = 30\ntitle = \"HOME_CAROUSEL\"\n+++\n",
		"content/_index/slides/s1.md":       "+++\nweight = 10\ntitle = \"SlideImg\"\n[asset]\n  image = \"slide.png\"\n  text = \"SlideAlt\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/static-only.png":        testkit.PNG1x1,
		"content/_global/partners/partner.png": testkit.PNG1x1,
		"content/_index/page-avatar.png":       testkit.PNG1x1,
		"content/_index/team/alice.png":        testkit.PNG1x1,
		"content/_index/slides/slide.png":      testkit.PNG1x1,
		"content/sec/_index/sec-bg.png":        testkit.PNG1x1,
		"content/sec/_index/portfolio/shot.png": testkit.PNG1x1,
		"content/a/b/_index/team/nested.png":   testkit.PNG1x1,
	}))

	// Verify this test covers every fragment using both helpers/subitems.html and helpers/image.html.
	subConsumers := testkit.DiscoverFragmentsMatching(t, "helpers/subitems.html")
	imgConsumers := testkit.DiscoverFragmentsMatching(t, "helpers/image.html")
	testedSubImg := map[string]bool{"carousel": true, "items": true, "member": true, "portfolio": true}
	for _, f := range subConsumers {
		if slices.Contains(imgConsumers, f) && !testedSubImg[f] {
			t.Fatalf("fragment %q uses both helpers/subitems.html and helpers/image.html but is not covered in TestSubitemImageFallthroughOnHeadlessIndexAndGlobalBundles", f)
		}
	}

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
		homeImgs["ClientStatic"] != "/images/static-only.png" ||
		homeImgs["SlideAlt"] != "/_index/slides/slide.png" {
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
		got = append(got, strings.TrimSpace(c.FindOne(testkit.Query{Tag: "h2"}).Text()))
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

type subitemConsumerSpec struct {
	subitemExtra string
	itemQuery    testkit.Query
}

func allSubitemConsumerSpecs(t *testing.T) ([]string, map[string]subitemConsumerSpec) {
	t.Helper()
	specs := map[string]subitemConsumerSpec{
		"carousel":  {itemQuery: testkit.Query{Tag: "div", Class: "carousel-item"}},
		"faq":       {itemQuery: testkit.Query{Tag: "div", Class: "card"}},
		"items":     {itemQuery: testkit.Query{Tag: "div", Class: "items-column"}},
		"member":    {itemQuery: testkit.Query{Tag: "div", Class: "card"}}, // 1 active subitem -> single-member card
		"portfolio": {itemQuery: testkit.Query{Tag: "div", Class: "portfolio-item"}},
		"pricing":   {subitemExtra: "price = \"$10\"\n", itemQuery: testkit.Query{Tag: "div", Class: "pricing-plan"}},
		"stats":     {subitemExtra: "value = \"42\"\n", itemQuery: testkit.Query{Tag: "li", Class: "syna-stats__item"}},
	}
	consumers := testkit.DiscoverFragmentsMatching(t, "helpers/subitems.html")
	if len(consumers) == 0 {
		t.Fatal("expected at least one helpers/subitems.html consumer")
	}
	for _, c := range consumers {
		if _, ok := specs[c]; !ok {
			t.Fatalf("fragment %q calls helpers/subitems.html but is missing from allSubitemConsumerSpecs", c)
		}
	}
	return consumers, specs
}

func TestDisabledSubitemsAcrossAllConsumingFragments(t *testing.T) {
	t.Parallel()

	consumers, specs := allSubitemConsumerSpecs(t)
	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
	}
	for i, frag := range consumers {
		spec := specs[frag]
		upper := strings.ToUpper(frag)
		files["content/_index/"+frag+".md"] = "+++\nfragment = \"" + frag + "\"\nweight = " + itoa((i+1)*10) + "\n+++\n"
		files["content/_index/"+frag+"/s_on.md"] = "+++\ntitle = \"" + upper + "_ACTIVE\"\nweight = 10\n" + spec.subitemExtra + "+++\nActive body\n"
		files["content/_index/"+frag+"/s_off.md"] = "+++\ntitle = \"" + upper + "_DISABLED\"\ndisabled = true\nweight = 20\n" + spec.subitemExtra + "+++\nHidden body\n"
	}

	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))
	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "disabled-subitems/index.html")
	testkit.AssertNoBadArtifacts(t, html, "disabled-subitems/index.html")
	dom := testkit.ParseHTML(html)

	for _, frag := range consumers {
		spec := specs[frag]
		upper := strings.ToUpper(frag)
		if strings.Contains(html, upper+"_DISABLED") {
			t.Errorf("disabled subitem %s_DISABLED leaked into rendered HTML", upper)
		}
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: frag}, "#"+frag)
		if !strings.Contains(sec.Text(), upper+"_ACTIVE") {
			t.Errorf("#%s missing active subitem %s_ACTIVE", frag, upper)
		}
		if got := len(sec.FindAll(spec.itemQuery)); got != 1 {
			t.Errorf("#%s expected 1 active item matching %+v, got %d", frag, spec.itemQuery, got)
		}
	}
}

func TestCollectionDirectoryBundleExcludesControllerIndexAndOverridesGlobal(t *testing.T) {
	t.Parallel()

	consumers, specs := allSubitemConsumerSpecs(t)
	files := map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/about/index.md":   "+++\ntitle = \"About\"\n+++\n",
	}
	for i, frag := range consumers {
		spec := specs[frag]
		upper := strings.ToUpper(frag)
		w := itoa((i + 1) * 10)
		files["content/_global/"+frag+".md"] = "+++\nfragment = \"" + frag + "\"\nweight = " + w + "\n+++\n"
		files["content/_global/"+frag+"/g1.md"] = "+++\ntitle = \"GLOBAL_" + upper + "_1\"\nweight = 10\n" + spec.subitemExtra + "+++\nG1\n"
		files["content/_global/"+frag+"/g2.md"] = "+++\ntitle = \"GLOBAL_" + upper + "_2\"\nweight = 20\n" + spec.subitemExtra + "+++\nG2\n"
		files["content/about/"+frag+"/index.md"] = "+++\nfragment = \"" + frag + "\"\nweight = " + w + "\ntitle = \"CTRL_" + upper + "\"\n+++\n"
		files["content/about/"+frag+"/only.md"] = "+++\ntitle = \"LOCAL_" + upper + "\"\nweight = 10\n" + spec.subitemExtra + "+++\nLocal\n"
	}

	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))
	aboutHTML := testkit.ReadPublicFile(t, pub, "about/index.html")
	testkit.AssertBalancedHTML(t, aboutHTML, "bundle-override/about/index.html")
	dom := testkit.ParseHTML(aboutHTML)

	for _, frag := range consumers {
		spec := specs[frag]
		upper := strings.ToUpper(frag)
		if strings.Contains(aboutHTML, "GLOBAL_"+upper) {
			t.Errorf("about/%s/index.md failed to override _global/%s.md", frag, frag)
		}
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: frag}, "about #"+frag)
		if !strings.Contains(sec.Text(), "LOCAL_"+upper) {
			t.Errorf("about #%s missing LOCAL_%s", frag, upper)
		}
		if got := len(sec.FindAll(spec.itemQuery)); got != 1 {
			t.Errorf("about #%s directory bundle item count = %d, want 1 (controller index.md must be excluded)", frag, got)
		}
	}
}

func TestRelativeURLsImagesHeaderStylesAndLinks(t *testing.T) {
	t.Parallel()

	cfg := "relativeURLs = true\n" + testkit.BaseConfig("", "https://example.test/ipfs/QmHash/")

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               cfg,
		"assets/styles/custom.css": ".custom-rel-test { color: inherit; }\n",
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":   "+++\nfragment = \"nav\"\nweight = 0\nsearch = true\n[asset]\n  image = \"static-bg.png\"\n+++\n",
		"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME\"\n" +
			"[header]\n  image = \"static-bg.png\"\n[asset]\n  image = \"static-bg.png\"\n+++\n",
		"content/_index/list.md": "+++\nfragment = \"list\"\nweight = 20\nsection = \"docs\"\nlayout = \"tiles\"\nread_more = true\n+++\n",
		"content/_index/search.md": "+++\nfragment = \"search\"\nweight = 30\n+++\n",
		"content/docs/_index.md":   "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/guide/index.md": "+++\ntitle = \"Guide\"\n+++\n",
		"content/docs/guide/nav.md": "+++\nfragment = \"nav\"\nweight = 0\nsearch = true\n[breadcrumb]\n  display = true\n  level = 0\n+++\n",
		"content/docs/guide/hero_local.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"LOCAL\"\n" +
			"[header]\n  image = \"local.png\"\n[asset]\n  image = \"local.png\"\n+++\n",
		"content/docs/guide/hero_static.md": "+++\nfragment = \"hero\"\nweight = 15\ntitle = \"STATIC\"\n" +
			"[header]\n  image = \"static-bg.png\"\n+++\n",
		"content/docs/guide/body.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Body\"\n[background_asset]\n  image = \"static-bg.png\"\n+++\n" +
			"## Section One\n\nText\n\n## Section Two\n\nMore\n",
		"content/docs/guide/toc.md": "+++\nfragment = \"toc\"\nweight = 25\ncontent = \"body.md\"\n+++\n",
		"content/docs/guide/faq.md": "+++\nfragment = \"faq\"\nweight = 30\n+++\n",
		"content/docs/guide/faq/q1.md": "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/static-bg.png":     testkit.PNG1x1,
		"content/docs/guide/local.png":    testkit.PNG1x1,
	}))

	assertRel := func(relPage, kind, val, wantPrefix string) {
		t.Helper()
		if val == "" {
			t.Fatalf("%s %s is unexpectedly empty", relPage, kind)
		}
		if strings.HasPrefix(val, "#") {
			return
		}
		if strings.HasPrefix(val, "/") || strings.Contains(val, "https://example.test") {
			t.Fatalf("%s %s = %q, expected relative URL without leading '/' or host", relPage, kind, val)
		}
		if wantPrefix != "" {
			if !strings.HasPrefix(val, wantPrefix) {
				t.Fatalf("%s %s = %q, want prefix %q", relPage, kind, val, wantPrefix)
			}
			return
		}
		if !strings.HasPrefix(val, "./") && !strings.HasPrefix(val, "../") {
			t.Fatalf("%s %s = %q, expected ./ or ../ prefix", relPage, kind, val)
		}
	}

	bgRe := regexp.MustCompile(`background-image:\s*url\(([^)]+)\)`)
	for _, tc := range []struct {
		relPage    string
		rootPrefix string
	}{
		{"index.html", "./"},
		{"docs/guide/index.html", "../../"},
	} {
		html := testkit.ReadPublicFile(t, pub, tc.relPage)
		testkit.AssertBalancedHTML(t, html, tc.relPage)
		dom := testkit.ParseHTML(html)

		var cssCount, favCount, scriptCount, imgCount, linkCount, bgCount int
		for _, link := range dom.FindAll(testkit.Query{Tag: "link"}) {
			rel := link.Attr("rel")
			if rel == "stylesheet" {
				cssCount++
				assertRel(tc.relPage, "stylesheet", link.Attr("href"), tc.rootPrefix)
			} else if strings.Contains(rel, "icon") {
				favCount++
				assertRel(tc.relPage, "favicon", link.Attr("href"), tc.rootPrefix)
			}
		}
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if s.HasAttr("src") {
				scriptCount++
				assertRel(tc.relPage, "script", s.Attr("src"), tc.rootPrefix)
			}
		}
		for _, img := range dom.FindAll(testkit.Query{Tag: "img"}) {
			imgCount++
			assertRel(tc.relPage, "img", img.Attr("src"), "")
		}
		for _, form := range dom.FindAll(testkit.Query{Tag: "form"}) {
			if action := form.Attr("action"); action != "" {
				assertRel(tc.relPage, "form.action", action, "")
			}
		}
		for _, a := range dom.FindAll(testkit.Query{Tag: "a"}) {
			linkCount++
			assertRel(tc.relPage, "a.href", a.Attr("href"), "")
		}
		for _, m := range bgRe.FindAllStringSubmatch(html, -1) {
			bgCount++
			assertRel(tc.relPage, "background-image", strings.Trim(stdhtml.UnescapeString(m[1]), `"'`), "")
		}
		if cssCount == 0 || favCount == 0 || scriptCount == 0 || imgCount == 0 || linkCount == 0 || bgCount == 0 {
			t.Fatalf("%s expected positive counts for all asset types, got css=%d fav=%d script=%d img=%d link=%d bg=%d",
				tc.relPage, cssCount, favCount, scriptCount, imgCount, linkCount, bgCount)
		}
	}

	rootHTML := stdhtml.UnescapeString(testkit.ReadPublicFile(t, pub, "index.html"))
	if !strings.Contains(rootHTML, "background-image:url('./images/static-bg.png')") {
		t.Fatalf("root index.html missing relative hero header background-image")
	}

	guideHTML := stdhtml.UnescapeString(testkit.ReadPublicFile(t, pub, "docs/guide/index.html"))
	if !strings.Contains(guideHTML, "background-image:url('./local.png')") {
		t.Fatalf("docs/guide/index.html missing relative page-local hero header background-image")
	}
	if !strings.Contains(guideHTML, "background-image:url('../../images/static-bg.png')") {
		t.Fatalf("docs/guide/index.html missing relative static hero header background-image")
	}
	if !strings.Contains(guideHTML, "background-image: url('../../images/static-bg.png')") {
		t.Fatalf("docs/guide/index.html missing relative container background_asset URL")
	}
}

func TestSubitemsWeightOrderingNonAlphabetical(t *testing.T) {
	t.Parallel()

	consumers, specs := allSubitemConsumerSpecs(t)
	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
	}
	for i, frag := range consumers {
		spec := specs[frag]
		upper := strings.ToUpper(frag)
		files["content/_index/"+frag+".md"] = "+++\nfragment = \"" + frag + "\"\nweight = " + itoa((i+1)*10) + "\n+++\n"
		files["content/_index/"+frag+"/z_first.md"] = "+++\nweight = 10\ntitle = \"" + upper + "_FIRST\"\n" + spec.subitemExtra + "+++\nA1\n"
		files["content/_index/"+frag+"/a_second.md"] = "+++\nweight = 20\ntitle = \"" + upper + "_SECOND\"\n" + spec.subitemExtra + "+++\nA2\n"
	}

	pub := testkit.BuildSite(t, files)
	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "subitems-order/index.html")
	for _, frag := range consumers {
		upper := strings.ToUpper(frag)
		first := strings.Index(html, upper+"_FIRST")
		second := strings.Index(html, upper+"_SECOND")
		if first < 0 || second < 0 || first >= second {
			t.Errorf("%s non-alphabetical weight order wrong: FIRST=%d SECOND=%d", frag, first, second)
		}
	}
}
