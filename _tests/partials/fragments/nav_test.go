package fragments

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestNavFragmentMenusDropdownsButtonsStickyAndBreadcrumbs(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"FeaturesMenu\"\n    url = \"#items\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"DocsParent\"\n    identifier = \"docs_parent\"\n    weight = 20\n" +
		"  [[menu.main]]\n    name = \"GuideChild\"\n    pageRef = \"/docs/guide\"\n    url = \"/docs/guide/\"\n    parent = \"docs_parent\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md": "+++\nfragment = \"nav\"\nweight = 2\nsearch = true\nsticky = true\n" +
			"background = \"dark\"\n" +
			"[asset]\n  text = \"SYNA_NAV\"\n" +
			"[[prepend]]\n  name = \"PrepLink\"\n  url = \"/prep/\"\n" +
			"[[prepend]]\n  name = \"PrepAnchor\"\n  url = \"#prep-anchor\"\n" +
			"[[postpend]]\n  name = \"PostLink\"\n  url = \"/post/\"\n" +
			"[[postpend]]\n  name = \"PostAnchor\"\n  url = \"#post-anchor\"\n" +
			"[repo_button]\n  text = \"RepoBtn\"\n  icon = \"fab fa-github\"\n  url = \"https://github.com/okkur/syna\"\n" +
			"[[buttons]]\n  title = \"GitLab\"\n  url = \"https://gitlab.example/syna\"\n" +
			"[[buttons]]\n  title = \"EmptyText\"\n  text = \"\"\n  icon = \"fas fa-code\"\n  url = \"https://code.example\"\n+++\n",
		"content/docs/_index.md":      "+++\ntitle = \"Docs Section\"\n+++\n",
		"content/docs/guide/index.md": "+++\ntitle = \"Guide Page\"\n+++\n",
		"content/docs/guide/nav_bc.md": "+++\nfragment = \"nav\"\nweight = 1\n" +
			"[asset]\n  text = \"BC_NAV\"\n" +
			"[[prepend]]\n  name = \"PrepGuide\"\n  url = \"https://example.test/docs/guide\"\n" +
			"[[postpend]]\n  name = \"PostOther\"\n  url = \"/other/\"\n" +
			"[repo_button]\n  no_text = true\n  url = \"https://github.com/okkur/syna\"\n" +
			"[breadcrumb]\n  display = true\n  level = 1\n  background = \"secondary\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "nav/index.html")
	if strings.Contains(strings.ToLower(homeHTML), "zgotmplz") {
		t.Fatal("index.html contains ZgotmplZ")
	}
	dom := testkit.ParseHTML(homeHTML)
	head := dom.FindOne(testkit.Query{Tag: "head"})
	body := dom.FindOne(testkit.Query{Tag: "body"})

	nav := dom.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	if nav == nil || !nav.HasClass("bg-dark") || !nav.HasClass("navbar-dark") || !strings.Contains(nav.Attr("style"), "position: sticky") {
		t.Fatalf("unexpected #nav element")
	}
	hasStyleText := func(node *testkit.HTMLNode, substr string) bool {
		if node == nil {
			return false
		}
		for _, s := range node.FindAll(testkit.Query{Tag: "style"}) {
			if strings.Contains(s.Text(), substr) {
				return true
			}
		}
		return false
	}
	if !hasStyleText(head, "--header-height: 56px;") {
		t.Fatal("missing --header-height: 56px; in <head>")
	}
	if hasStyleText(body, "--header-height:") {
		t.Fatal("--header-height style must not be emitted inside <body>")
	}
	if got := strings.TrimSpace(nav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Text()); got != "SYNA_NAV" {
		t.Fatalf("navbar-brand = %q, want SYNA_NAV", got)
	}

	var navHrefs []string
	for _, a := range nav.FindAll(testkit.Query{Tag: "a", Class: "nav-link"}) {
		navHrefs = append(navHrefs, a.Attr("href"))
	}
	for _, want := range []string{"/prep/", "#items", "/post/"} {
		if !slices.Contains(navHrefs, want) {
			t.Fatalf("nav-links %v missing %q", navHrefs, want)
		}
	}
	itemsLink := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#items"}})
	if itemsLink == nil || !itemsLink.HasClass("anchor") {
		t.Fatal("expected anchor class on #items")
	}
	for _, anchorHref := range []string{"#prep-anchor", "#post-anchor"} {
		a := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": anchorHref}})
		if a == nil || !a.HasClass("anchor") {
			t.Fatalf("expected anchor class on %s", anchorHref)
		}
	}

	dropdown := nav.FindOne(testkit.Query{Tag: "a", ID: "navbarDropdown"})
	if dropdown == nil || dropdown.Attr("data-toggle") != "dropdown" || strings.TrimSpace(dropdown.Text()) != "DocsParent" {
		t.Fatalf("unexpected dropdown toggle: %+v", dropdown)
	}
	ddItems := nav.FindAll(testkit.Query{Tag: "a", Class: "dropdown-item"})
	if len(ddItems) != 1 || strings.TrimSpace(ddItems[0].Text()) != "GuideChild" || ddItems[0].Attr("href") != "/docs/guide/" {
		t.Fatalf("unexpected dropdown items: %d", len(ddItems))
	}

	if nav.FindOne(testkit.Query{Tag: "input", ID: "search-query-nav"}) == nil {
		t.Fatal("missing #search-query-nav")
	}
	searchBtn := nav.FindOne(testkit.Query{Tag: "button", Class: "btn-primary"})
	if searchBtn == nil || searchBtn.Attr("aria-label") != "Search" {
		t.Fatalf("expected aria-label=Search on nav search button, got %+v", searchBtn)
	}
	searchSVG := searchBtn.FindOne(testkit.Query{Tag: "svg"})
	if searchSVG == nil || searchSVG.Attr("aria-hidden") != "true" {
		t.Fatalf("expected inline <svg aria-hidden=\"true\"> inside nav search button, got %+v", searchBtn)
	}

	repoLink := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/okkur/syna"}})
	if repoLink == nil || strings.TrimSpace(repoLink.Text()) != "RepoBtn" || repoLink.HasAttr("target") || repoLink.HasAttr("rel") || !repoLink.HasClass("text-nowrap") {
		t.Fatalf("unexpected repo_button link: %+v", repoLink)
	}
	if ri := repoLink.FindOne(testkit.Query{Tag: "i"}); ri == nil || ri.Attr("aria-hidden") != "true" || ri.HasClass("mr-2") {
		t.Fatalf("expected aria-hidden=true without mr-2 on repo_button icon, got %+v", ri)
	}
	if rs := repoLink.FindOne(testkit.Query{Tag: "span"}); rs == nil || strings.TrimSpace(rs.Text()) != "RepoBtn" {
		t.Fatalf("expected <span>RepoBtn</span> in repo_button, got %+v", rs)
	}

	gitlabBtn := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://gitlab.example/syna"}})
	if gitlabBtn == nil || strings.TrimSpace(gitlabBtn.Text()) != "GitLab" || !gitlabBtn.HasClass("text-nowrap") {
		t.Fatal("unexpected GitLab button")
	}
	glIcon := gitlabBtn.FindOne(testkit.Query{Tag: "i"})
	if glIcon == nil || !glIcon.HasClass("fa-gitlab") || glIcon.HasClass("mr-2") || glIcon.Attr("aria-hidden") != "true" {
		t.Fatal("unexpected GitLab icon")
	}
	if glSpan := gitlabBtn.FindOne(testkit.Query{Tag: "span"}); glSpan == nil || strings.TrimSpace(glSpan.Text()) != "GitLab" {
		t.Fatalf("expected <span>GitLab</span> in GitLab button, got %+v", glSpan)
	}

	emptyBtn := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://code.example"}})
	if emptyBtn == nil || strings.TrimSpace(emptyBtn.Text()) != "" || emptyBtn.Attr("aria-label") != "EmptyText" || !emptyBtn.HasClass("text-nowrap") {
		t.Fatal("unexpected empty text button")
	}
	emptyIcon := emptyBtn.FindOne(testkit.Query{Tag: "i"})
	if emptyIcon == nil || !emptyIcon.HasClass("fa-code") || emptyIcon.HasClass("mr-2") || emptyIcon.Attr("aria-hidden") != "true" {
		t.Fatal("unexpected empty text button icon")
	}
	if emptyBtn.FindOne(testkit.Query{Tag: "span"}) != nil {
		t.Fatal("icon-only button must not emit <span>")
	}

	// Verify navbar-collapse alignment, ul.navbar-nav mr-lg-auto (with search), and .nav-buttons placement.
	homeCollapse := testkit.MustFindOne(t, nav, testkit.Query{Tag: "div", Class: "navbar-collapse"}, "#nav .navbar-collapse")
	if !homeCollapse.HasClass("justify-content-end") || homeCollapse.HasClass("justify-content-between") {
		t.Fatalf("expected justify-content-end (not justify-content-between) on #nav .navbar-collapse, got %q", homeCollapse.Attr("class"))
	}
	homeUL := testkit.MustFindOne(t, homeCollapse, testkit.Query{Tag: "ul", Class: "navbar-nav"}, "#nav .navbar-nav")
	if !homeUL.HasClass("mr-2") || !homeUL.HasClass("mr-lg-auto") {
		t.Fatalf("expected mr-2 mr-lg-auto on #nav .navbar-nav with search=true, got %q", homeUL.Attr("class"))
	}
	homeBtnGroup := testkit.MustFindOne(t, homeCollapse, testkit.Query{Tag: "div", Class: "nav-buttons"}, "#nav .navbar-collapse .nav-buttons")
	if len(homeBtnGroup.FindAll(testkit.Query{Tag: "a", Class: "btn"})) != 3 {
		t.Fatalf("expected 3 buttons inside #nav .navbar-collapse .nav-buttons")
	}
	for _, ch := range nav.ElementChildren() {
		if ch.Tag == "div" && !ch.HasClass("container") {
			t.Fatalf("unexpected non-.container direct child <div> under #nav: class=%q", ch.Attr("class"))
		}
	}

	// Breadcrumb & repo_button no_text on /docs/guide/
	guideHTML := testkit.ReadPublicFile(t, pub, "docs/guide/index.html")
	testkit.AssertBalancedHTML(t, guideHTML, "docs/guide/index.html")
	if strings.Contains(strings.ToLower(guideHTML), "zgotmplz") {
		t.Fatal("docs/guide/index.html contains ZgotmplZ")
	}
	guideDOM := testkit.ParseHTML(guideHTML)
	guideNav := guideDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav_bc"})
	guideDropdown := guideNav.FindOne(testkit.Query{Tag: "a", ID: "navbarDropdown"})
	if guideDropdown == nil || !guideDropdown.HasClass("active") || !guideDropdown.HasClass("default-active") {
		t.Fatalf("expected active default-active on parent dropdown on /docs/guide/: %+v", guideDropdown)
	}
	guideChild := guideNav.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item"})
	if guideChild == nil || !guideChild.HasClass("active") {
		t.Fatalf("expected active on matching dropdown child on /docs/guide/: %+v", guideChild)
	}
	prepGuide := guideNav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/docs/guide"}})
	if prepGuide == nil || !prepGuide.HasClass("active") || !prepGuide.HasClass("default-active") {
		t.Fatalf("expected active default-active on trailing-slash-free prepend link: %+v", prepGuide)
	}
	postOther := guideNav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/other/"}})
	if postOther == nil || postOther.HasClass("active") {
		t.Fatalf("did not expect active on non-matching /other/ postpend link")
	}
	noTextRepo := guideNav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/okkur/syna"}})
	if noTextRepo == nil || strings.TrimSpace(noTextRepo.Text()) != "" || noTextRepo.Attr("aria-label") != "GitHub" ||
		!noTextRepo.HasClass("text-nowrap") || noTextRepo.FindOne(testkit.Query{Tag: "span"}) != nil ||
		noTextRepo.FindOne(testkit.Query{Tag: "i"}).HasClass("mr-2") || noTextRepo.FindOne(testkit.Query{Tag: "i"}).Attr("aria-hidden") != "true" {
		t.Fatal("unexpected no_text repo_button")
	}
	guideCollapse := testkit.MustFindOne(t, guideNav, testkit.Query{Tag: "div", Class: "navbar-collapse"}, "#nav_bc .navbar-collapse")
	if !guideCollapse.HasClass("justify-content-end") || guideCollapse.HasClass("justify-content-between") {
		t.Fatalf("expected justify-content-end on #nav_bc .navbar-collapse, got %q", guideCollapse.Attr("class"))
	}
	guideUL := testkit.MustFindOne(t, guideCollapse, testkit.Query{Tag: "ul", Class: "navbar-nav"}, "#nav_bc .navbar-nav")
	if !guideUL.HasClass("mr-2") || guideUL.HasClass("mr-lg-auto") {
		t.Fatalf("expected mr-2 without mr-lg-auto on #nav_bc .navbar-nav (search=false), got %q", guideUL.Attr("class"))
	}
	testkit.MustFindOne(t, guideCollapse, testkit.Query{Tag: "div", Class: "nav-buttons"}, "#nav_bc .navbar-collapse .nav-buttons")
	for _, ch := range guideNav.ElementChildren() {
		if ch.Tag == "div" && !ch.HasClass("container") {
			t.Fatalf("unexpected non-.container direct child <div> under #nav_bc: class=%q", ch.Attr("class"))
		}
	}

	bcNav := guideDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav_bc-breadcrumb"})
	if bcNav == nil || !bcNav.HasClass("bg-secondary") {
		t.Fatal("missing #nav_bc-breadcrumb.bg-secondary")
	}
	crumbs := bcNav.FindAll(testkit.Query{Tag: "li", Class: "breadcrumb-item"})
	if len(crumbs) != 2 {
		t.Fatalf("expected 2 breadcrumbs, got %d", len(crumbs))
	}
	if crumbs[0].HasClass("active") || crumbs[0].HasAttr("aria-current") {
		t.Fatalf("ancestor breadcrumb should not be active or have aria-current: %+v", crumbs[0].Attrs)
	}
	c0Link := crumbs[0].FindOne(testkit.Query{Tag: "a"})
	if c0Link == nil || strings.TrimSpace(c0Link.Text()) != "Docs Section" || c0Link.Attr("href") != "/docs/" {
		t.Fatalf("unexpected first breadcrumb: %+v", c0Link)
	}
	if !crumbs[1].HasClass("active") || crumbs[1].Attr("aria-current") != "page" {
		t.Fatalf("current breadcrumb should have active class and aria-current=\"page\": %+v", crumbs[1].Attrs)
	}
	if strings.TrimSpace(crumbs[1].Text()) != "Guide Page" || crumbs[1].FindOne(testkit.Query{Tag: "a"}) != nil {
		t.Fatalf("unexpected second breadcrumb")
	}
}

func TestNavScrollToTopSVGIndependentOfFontAwesome(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"BRAND\"\n+++\n",
	}
	cases := []struct {
		name     string
		extraCfg string
		args     []string
	}{
		{"default", "", nil},
		{"brands_subset", "\n[params.fontawesome]\n  subsets = [\"brands\"]\n", []string{"--minify"}},
		{"disabled", "\n[params.fontawesome]\n  disabled = true\n", nil},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var opts []testkit.SiteOption
			if tc.extraCfg != "" {
				opts = append(opts, testkit.WithExtraConfig(tc.extraCfg))
			}
			if len(tc.args) > 0 {
				opts = append(opts, testkit.WithArgs(tc.args...))
			}
			pub := testkit.BuildSite(t, files, opts...)
			html := testkit.ReadPublicFile(t, pub, "index.html")
			if strings.Contains(html, "fa-angle-up") {
				t.Fatal("scroll-to-top should not use fa-angle-up")
			}
			dom := testkit.ParseHTML(html)
			scrollNodes := dom.FindAll(testkit.Query{Tag: "div", Class: "scroll-to-top"})
			if len(scrollNodes) != 1 {
				t.Fatalf("expected 1 .scroll-to-top, got %d", len(scrollNodes))
			}
			scroll := scrollNodes[0]
			if scroll.HasClass("has-font-icon") || scroll.Attr("title") != "Back to top" || strings.TrimSpace(scroll.Text()) != "Back to top" {
				t.Fatalf("unexpected scroll-to-top attrs/text: %+v", scroll.Attrs)
			}
			var svgs, srOnly []*testkit.HTMLNode
			for _, ch := range scroll.ElementChildren() {
				if ch.Tag == "svg" {
					svgs = append(svgs, ch)
				}
				if ch.Tag == "span" && ch.HasClass("sr-only") {
					srOnly = append(srOnly, ch)
				}
			}
			if len(svgs) != 1 || svgs[0].Attr("aria-hidden") != "true" || svgs[0].Attr("stroke") != "currentColor" {
				t.Fatalf("unexpected svg in scroll-to-top")
			}
			pathCount := 0
			for _, ch := range svgs[0].ElementChildren() {
				if ch.Tag == "path" {
					pathCount++
				}
			}
			if pathCount != 1 {
				t.Fatalf("expected 1 <path> in scroll-to-top svg, got %d", pathCount)
			}
			if len(srOnly) != 1 || strings.TrimSpace(srOnly[0].Text()) != "Back to top" {
				t.Fatalf("unexpected sr-only span in scroll-to-top")
			}
		})
	}
}

func TestNavCustomMenuNameAndNonexistentFallback(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"DefaultMain\"\n    url = \"/default\"\n    weight = 10\n" +
		"  [[menu.docs_nav]]\n    name = \"DocsGuide\"\n    url = \"/docs/guide/\"\n    weight = 10\n" +
		"  [[menu.docs_nav]]\n    name = \"DocsGroup\"\n    identifier = \"docs_group\"\n    weight = 20\n" +
		"  [[menu.docs_nav]]\n    name = \"ChildPage\"\n    url = \"/docs/guide/\"\n    parent = \"docs_group\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/nav_def.md":   "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Def\"\n+++\n",
		"content/_index/nav_empty.md": "+++\nfragment = \"nav\"\nweight = 2\nmenu = \"missing_menu\"\n[asset]\n  text = \"Empty\"\n+++\n",
		"content/docs/guide/index.md": "+++\ntitle = \"Guide\"\n+++\n",
		"content/docs/guide/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nmenu = \"docs_nav\"\n[asset]\n  text = \"Docs\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	if homeDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav_def"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/default"}}) == nil {
		t.Fatal("default nav should render menu.main")
	}
	emptyNav := homeDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav_empty"})
	if emptyNav == nil || len(emptyNav.FindAll(testkit.Query{Tag: "li", Class: "nav-item"})) != 0 {
		t.Fatal("nonexistent custom menu should render empty nav list cleanly")
	}

	guideDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/guide/index.html"))
	docsNav := guideDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	if docsNav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/default"}}) != nil {
		t.Fatal("custom menu nav should not render menu.main")
	}
	guideLink := docsNav.FindOne(testkit.Query{Tag: "a", Class: "nav-link", Attrs: map[string]string{"href": "/docs/guide/"}})
	if guideLink == nil || !guideLink.HasClass("active") {
		t.Fatalf("custom menu link should be active on /docs/guide/: %+v", guideLink)
	}
	childLink := docsNav.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item", Attrs: map[string]string{"href": "/docs/guide/"}})
	if childLink == nil {
		t.Fatal("missing dropdown child from custom docs_nav menu")
	}
}

func TestMultipleNavFooterCopyrightFragmentsPerPage(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"MainParent\"\n    identifier = \"main_parent\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"MainChild\"\n    url = \"/about/\"\n    parent = \"main_parent\"\n    weight = 10\n" +
		"  [[menu.sec_nav]]\n    name = \"SecParent\"\n    identifier = \"sec_parent\"\n    weight = 10\n" +
		"  [[menu.sec_nav]]\n    name = \"SecChild\"\n    url = \"/docs/\"\n    parent = \"sec_parent\"\n    weight = 10\n" +
		"  [[menu.footer_a]]\n    name = \"AnchorLink\"\n    url = \"#top\"\n    weight = 10\n" +
		"  [[menu.footer_b]]\n    name = \"OtherLink\"\n    url = \"/about/\"\n    weight = 10\n" +
		"  [[menu.copy_a]]\n    name = \"LegalA\"\n    url = \"/legal-a/\"\n    weight = 10\n" +
		"  [[menu.copy_b]]\n    name = \"LegalB\"\n    url = \"/legal-b/\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/docs/_index.md":      "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/sub/index.md":   "+++\ntitle = \"Sub\"\n+++\n",
		"content/docs/sub/nav1.md":    "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\nmenu = \"main\"\nsearch = true\n[asset]\n  text = \"Nav1\"\n+++\n",
		"content/docs/sub/nav2.md":    "+++\nfragment = \"nav\"\nweight = 2\nsticky = true\nmenu = \"sec_nav\"\nsearch = true\n[asset]\n  text = \"Nav2\"\n[breadcrumb]\n  display = true\n  level = 1\n+++\n",
		"content/docs/sub/footer1.md": "+++\nfragment = \"footer\"\nweight = 90\nmenu = \"footer_a\"\n+++\n",
		"content/docs/sub/footer2.md": "+++\nfragment = \"footer\"\nweight = 91\nmenu = \"footer_b\"\n+++\n",
		"content/docs/sub/copy1.md":   "+++\nfragment = \"copyright\"\nweight = 95\nmenu = \"copy_a\"\ncopyright = \"Copy A\"\n+++\n",
		"content/docs/sub/copy2.md":   "+++\nfragment = \"copyright\"\nweight = 96\nmenu = \"copy_b\"\ncopyright = \"Copy B\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	html := testkit.ReadPublicFile(t, pub, "docs/sub/index.html")
	testkit.AssertBalancedHTML(t, html, "docs/sub/index.html")
	if strings.Contains(strings.ToLower(html), "zgotmplz") {
		t.Fatal("docs/sub/index.html contains ZgotmplZ")
	}
	dom := testkit.ParseHTML(html)

	if sc := dom.FindAll(testkit.Query{Tag: "div", Class: "scroll-to-top"}); len(sc) != 1 {
		t.Fatalf("expected exactly 1 .scroll-to-top across multiple navs, got %d", len(sc))
	}

	nav1 := dom.FindOne(testkit.Query{Tag: "nav", ID: "nav1"})
	nav2 := dom.FindOne(testkit.Query{Tag: "nav", ID: "nav2"})
	if nav1 == nil || nav2 == nil {
		t.Fatal("missing nav1 or nav2")
	}
	if !strings.Contains(nav1.Attr("style"), "top: 0;") || !strings.Contains(nav2.Attr("style"), "top: 56px;") {
		t.Fatalf("unexpected sticky top offsets: nav1=%q nav2=%q", nav1.Attr("style"), nav2.Attr("style"))
	}
	if !strings.Contains(html, "--header-height: 112px;") {
		t.Fatal("expected --header-height: 112px; for 2 sticky navs")
	}
	if nav1.FindOne(testkit.Query{Tag: "div", ID: "navbarCollapse"}) == nil ||
		nav2.FindOne(testkit.Query{Tag: "div", ID: "navbarCollapse-nav2"}) == nil {
		t.Fatal("expected unique navbarCollapse IDs across nav1 and nav2")
	}
	dd1 := nav1.FindOne(testkit.Query{Tag: "a", Class: "dropdown-toggle"})
	dd2 := nav2.FindOne(testkit.Query{Tag: "a", Class: "dropdown-toggle"})
	if dd1 == nil || dd2 == nil || dd1.Attr("id") == "" || dd2.Attr("id") == "" || dd1.Attr("id") == dd2.Attr("id") {
		t.Fatalf("expected distinct dropdown IDs across nav1 and nav2: dd1=%+v dd2=%+v", dd1, dd2)
	}
	if !strings.Contains(html, `"@type":"BreadcrumbList"`) {
		t.Fatal("expected BreadcrumbList JSON-LD when second nav enables breadcrumbs")
	}
	f1 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer1"}, "#footer1")
	f2 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer2"}, "#footer2")
	c1 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "copy1"}, "#copy1")
	c2 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "copy2"}, "#copy2")
	if !testkit.MustFindOne(t, f1, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#top"}}, "f1 #top").HasClass("nav-link") {
		t.Fatal("expected nav-link class on footer1 anchor link")
	}
	if f1.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/about/"}}) != nil ||
		f2.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/about/"}}) == nil {
		t.Fatal("footer1/footer2 should render their distinct footer_a and footer_b menus")
	}
	if c1.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/legal-a/"}}) == nil ||
		c1.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/legal-b/"}}) != nil ||
		c2.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/legal-b/"}}) == nil ||
		c2.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/legal-a/"}}) != nil {
		t.Fatal("copy1/copy2 should render their distinct copy_a and copy_b menus")
	}

	// Single nav with 2 dropdown parents and nested directory-bundle nav/footer/copyright IDs
	multiDDCfg := "\n[menu]\n" +
		"  [[menu.two_dd]]\n    name = \"ParentOne\"\n    identifier = \"p1\"\n    weight = 10\n" +
		"  [[menu.two_dd]]\n    name = \"ChildOne\"\n    url = \"/c1/\"\n    parent = \"p1\"\n    weight = 10\n" +
		"  [[menu.two_dd]]\n    name = \"ParentTwo\"\n    identifier = \"p2\"\n    weight = 20\n" +
		"  [[menu.two_dd]]\n    name = \"ChildTwo\"\n    url = \"/c2/\"\n    parent = \"p2\"\n    weight = 10\n"

	nestedPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":            "+++\nheadless = true\n+++\n",
		"content/_index/sub/nav/index.md":    "+++\nfragment = \"nav\"\nweight = 1\nmenu = \"two_dd\"\nsearch = true\n[asset]\n  text = \"Nested\"\n+++\n",
		"content/_index/sub/footer/index.md": "+++\nfragment = \"footer\"\nweight = 90\n+++\n",
		"content/_index/sub/copy/index.md":   "+++\nfragment = \"copyright\"\nweight = 95\ncopyright = \"Nested\"\n+++\n",
	}, testkit.WithExtraConfig(multiDDCfg))

	nestedHTML := testkit.ReadPublicFile(t, nestedPub, "index.html")
	testkit.AssertBalancedHTML(t, nestedHTML, "nested-multi/index.html")
	nestedDOM := testkit.ParseHTML(nestedHTML)
	if nestedDOM.FindOne(testkit.Query{Tag: "nav", ID: "sub-nav"}) == nil ||
		nestedDOM.FindOne(testkit.Query{Tag: "section", ID: "sub-footer"}) == nil ||
		nestedDOM.FindOne(testkit.Query{Tag: "footer", ID: "sub-copy"}) == nil {
		t.Fatal("expected sanitized slash-free IDs for nested nav/footer/copyright fragments")
	}
	ddLinks := nestedDOM.FindAll(testkit.Query{Tag: "a", Class: "dropdown-toggle"})
	if len(ddLinks) != 2 || ddLinks[0].Attr("id") == ddLinks[1].Attr("id") {
		t.Fatalf("expected 2 distinct dropdown IDs in single nav, got %+v", ddLinks)
	}
}

func TestNavRegressionsRepoIconDropdownAnchorBreadcrumbTermAndDisableJS(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"HomeSec\"\n    url = \"/#home-sec\"\n    weight = 5\n" +
		"  [[menu.main]]\n    name = \"Parent\"\n    identifier = \"p\"\n    url = \"#\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"HashChild\"\n    url = \"#details\"\n    parent = \"p\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"RootHashChild\"\n    url = \"/#child-sec\"\n    parent = \"p\"\n    weight = 20\n" +
		"  [[menu.main]]\n    name = \"ExtHashChild\"\n    url = \"https://other.example/#ext\"\n    parent = \"p\"\n    weight = 30\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\nsearch = true\nbackground = \"dark\"\n" +
			"[asset]\n  text = \"BRAND\"\n" +
			"[repo_button]\n  url = \"https://github.com/okkur/syna\"\n" +
			"[breadcrumb]\n  display = true\n  level = 0\n  background = \"light\"\n+++\n",
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/hello.md":    "+++\ntitle = \"Hello\"\ncategories = [\"guides\"]\n+++\nHi\n",
		"content/nojs/index.md":     "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/content.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"NoJS\"\n+++\nBody\n",
	}, testkit.WithExtraConfig(cfg))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	if strings.Contains(strings.ToLower(homeHTML), "zgotmplz") || strings.Contains(homeHTML, "%!s(") {
		t.Fatal("index.html contains zgotmplz or %!s format error")
	}
	homeDOM := testkit.ParseHTML(homeHTML)
	repoIcon := homeDOM.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/okkur/syna"}}).FindOne(testkit.Query{Tag: "i"})
	if repoIcon == nil || !repoIcon.HasClass("fab") || !repoIcon.HasClass("fa-github") {
		t.Fatalf("expected default fab fa-github on repo_button without icon, got %+v", repoIcon)
	}
	homeSecLink := homeDOM.FindOne(testkit.Query{Tag: "a", Class: "nav-link", Attrs: map[string]string{"href": "/#home-sec"}})
	if homeSecLink == nil || !homeSecLink.HasClass("anchor") || homeSecLink.HasClass("active") || homeSecLink.HasClass("default-active") {
		t.Fatalf("expected anchor class and no active/default-active on /#home-sec, got %+v", homeSecLink)
	}
	ddParent := homeDOM.FindOne(testkit.Query{Tag: "a", ID: "navbarDropdown"})
	if ddParent == nil || !ddParent.HasClass("dropdown-toggle") || ddParent.Attr("data-toggle") != "dropdown" || ddParent.HasClass("anchor") {
		t.Fatalf("dropdown parent with url=# should keep dropdown-toggle and not have anchor, got %+v", ddParent)
	}
	hashChild := homeDOM.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item", Attrs: map[string]string{"href": "#details"}})
	if hashChild == nil || !hashChild.HasClass("anchor") || hashChild.HasClass("active") {
		t.Fatalf("expected anchor class and no active on #details dropdown child, got %+v", hashChild)
	}
	rootHashChild := homeDOM.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item", Attrs: map[string]string{"href": "/#child-sec"}})
	if rootHashChild == nil || !rootHashChild.HasClass("anchor") || rootHashChild.HasClass("active") {
		t.Fatalf("expected anchor class and no active on /#child-sec dropdown child, got %+v", rootHashChild)
	}
	extHashChild := homeDOM.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item", Attrs: map[string]string{"href": "https://other.example/#ext"}})
	if extHashChild == nil || extHashChild.HasClass("anchor") {
		t.Fatalf("external hash dropdown child should not have anchor class, got %+v", extHashChild)
	}
	scroll := homeDOM.FindOne(testkit.Query{Tag: "div", Class: "scroll-to-top"})
	if scroll == nil || scroll.Attr("role") != "button" || scroll.Attr("tabindex") != "0" {
		t.Fatalf("expected role=button tabindex=0 on .scroll-to-top, got %+v", scroll)
	}

	termHTML := testkit.ReadPublicFile(t, pub, "categories/guides/index.html")
	termDOM := testkit.ParseHTML(termHTML)
	bc := termDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav-breadcrumb"})
	if bc == nil || !bc.HasClass("bg-light") || !bc.HasClass("navbar-light") {
		t.Fatalf("expected bg-light navbar-light on light breadcrumb inside dark nav, got %+v", bc)
	}
	crumbs := bc.FindAll(testkit.Query{Tag: "li", Class: "breadcrumb-item"})
	if len(crumbs) < 2 || !crumbs[len(crumbs)-1].HasClass("active") || crumbs[len(crumbs)-1].Attr("aria-current") != "page" || !strings.Contains(strings.ToLower(crumbs[len(crumbs)-1].Text()), "guides") {
		t.Fatalf("expected active Guides crumb with ancestor trail on taxonomy term page, got %d crumbs", len(crumbs))
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "nav-nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	nojsNav := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "nav", ID: "nav"}, "nojs #nav")
	nojsCollapse := testkit.MustFindOne(t, nojsNav, testkit.Query{Tag: "div", Class: "navbar-collapse"}, "nojs .navbar-collapse")
	if !nojsCollapse.HasClass("show") {
		t.Fatal("disable_js=true nav should expand .navbar-collapse.show by default")
	}
	testkit.MustFindOne(t, nojsNav, testkit.Query{Tag: "details", Class: "nav-dropdown-nojs"}, "nojs details.nav-dropdown-nojs")
	if strings.Contains(nojsHTML, "window.syna.api.register") || nojsDOM.FindOne(testkit.Query{Class: "scroll-to-top"}) != nil {
		t.Fatal("disable_js=true leaf bundle should omit nav search script and scroll-to-top")
	}
}

func TestNavFooterCopyrightSubpathMultilingualMenuURLs(t *testing.T) {
	t.Parallel()

	cfg := "\n[languages.en]\n  locale = \"en-US\"\n  weight = 1\n" +
		"[languages.de]\n  locale = \"de-DE\"\n  weight = 2\n" +
		"[menu]\n" +
		"  [[menu.main]]\n    name = \"HomeSec\"\n    url = \"/#sec\"\n    weight = 10\n" +
		"  [[menu.main]]\n    name = \"SubPage\"\n    url = \"/sub/\"\n    weight = 20\n" +
		"  [[menu.main]]\n    name = \"Group\"\n    identifier = \"grp\"\n    url = \"#\"\n    weight = 30\n" +
		"  [[menu.main]]\n    name = \"ChildSec\"\n    url = \"/#child\"\n    parent = \"grp\"\n    weight = 10\n" +
		"  [[menu.footer]]\n    name = \"FootSec\"\n    url = \"/#sec\"\n    weight = 10\n" +
		"  [[menu.footer]]\n    name = \"FootSub\"\n    url = \"/sub/\"\n    weight = 20\n" +
		"  [[menu.copyright_footer]]\n    name = \"CopySec\"\n    url = \"/#sec\"\n    weight = 10\n" +
		"  [[menu.copyright_footer]]\n    name = \"CopySub\"\n    url = \"/sub/\"\n    weight = 20\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":     "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":       "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"BRAND\"\n+++\n",
		"content/_global/footer.md":    "+++\nfragment = \"footer\"\nweight = 90\n+++\n",
		"content/_global/copyright.md": "+++\nfragment = \"copyright\"\nweight = 95\n+++\n",
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":         "+++\ntitle = \"Start\"\n+++\n",
		"content/sub/index.md":         "+++\ntitle = \"Sub\"\n+++\n",
		"content/sub/index.de.md":      "+++\ntitle = \"Unter\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/app/"), testkit.WithExtraConfig(cfg))

	enSubHTML := testkit.ReadPublicFile(t, pub, "sub/index.html")
	enSubDOM := testkit.ParseHTML(enSubHTML)
	enNav := enSubDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	if enNav.FindOne(testkit.Query{Tag: "a", Class: "anchor", Attrs: map[string]string{"href": "/app/#sec"}}) == nil {
		t.Fatal("EN nav missing anchor link /app/#sec")
	}
	if enNav.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item", Attrs: map[string]string{"href": "/app/#child"}}) == nil {
		t.Fatal("EN nav dropdown missing /app/#child")
	}
	if enSub := enNav.FindOne(testkit.Query{Tag: "a", Class: "nav-link", Attrs: map[string]string{"href": "/app/sub/"}}); enSub == nil || !enSub.HasClass("active") || !enSub.HasClass("default-active") {
		t.Fatalf("EN nav /app/sub/ should be active default-active, got %+v", enSub)
	}
	enFoot := testkit.MustFindOne(t, enSubDOM, testkit.Query{Tag: "section", ID: "footer"}, "EN #footer")
	if enFoot.FindOne(testkit.Query{Tag: "a", Class: "anchor", Attrs: map[string]string{"href": "/app/#sec"}}) == nil ||
		enFoot.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/app/sub/"}}) == nil {
		t.Fatal("EN footer missing /app/#sec or /app/sub/")
	}
	enCopy := testkit.MustFindOne(t, enSubDOM, testkit.Query{Tag: "footer", ID: "copyright"}, "EN #copyright")
	if enCopy.FindOne(testkit.Query{Tag: "a", Class: "anchor", Attrs: map[string]string{"href": "/app/#sec"}}) == nil ||
		enCopy.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/app/sub/"}}) == nil {
		t.Fatal("EN copyright missing /app/#sec or /app/sub/")
	}

	deSubHTML := testkit.ReadPublicFile(t, pub, "de/sub/index.html")
	if strings.Contains(deSubHTML, "/de/app/") {
		t.Fatal("de/sub/index.html contains inverted /de/app/ URL")
	}
	deSubDOM := testkit.ParseHTML(deSubHTML)
	deNav := deSubDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	if deSec := deNav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/app/de/#sec"}}); deSec == nil || !deSec.HasClass("anchor") {
		t.Fatalf("DE nav missing anchor /app/de/#sec, got %+v", deSec)
	}
	if deChild := deNav.FindOne(testkit.Query{Tag: "a", Class: "dropdown-item", Attrs: map[string]string{"href": "/app/de/#child"}}); deChild == nil || !deChild.HasClass("anchor") {
		t.Fatalf("DE nav dropdown missing anchor /app/de/#child, got %+v", deChild)
	}
	if deSub := deNav.FindOne(testkit.Query{Tag: "a", Class: "nav-link", Attrs: map[string]string{"href": "/app/de/sub/"}}); deSub == nil || !deSub.HasClass("active") || !deSub.HasClass("default-active") {
		t.Fatalf("DE nav /app/de/sub/ should be active default-active, got %+v", deSub)
	}
	deFoot := deSubDOM.FindOne(testkit.Query{Tag: "section", ID: "footer"})
	if deFoot.FindOne(testkit.Query{Tag: "a", Class: "anchor", Attrs: map[string]string{"href": "/app/de/#sec"}}) == nil ||
		deFoot.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/app/de/sub/"}}) == nil {
		t.Fatal("DE footer missing /app/de/#sec or /app/de/sub/")
	}
	deCopy := deSubDOM.FindOne(testkit.Query{Tag: "footer", ID: "copyright"})
	if deCopy.FindOne(testkit.Query{Tag: "a", Class: "anchor", Attrs: map[string]string{"href": "/app/de/#sec"}}) == nil ||
		deCopy.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/app/de/sub/"}}) == nil {
		t.Fatal("DE copyright missing /app/de/#sec or /app/de/sub/")
	}
}

func TestNavBrandAccessibleNameFallbacksAndBreadcrumbDefault(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":    testkit.SVGSample,
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/1-nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  image = \"logo.svg\"\n+++\n",
		"content/_index/nav_text.md": "+++\nfragment = \"nav\"\nweight = 2\n+++\n",
		"content/docs/_index.md":    "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/guide/index.md": "+++\ntitle = \"Guide\"\n+++\n",
		"content/docs/guide/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n[breadcrumb]\n  level = 0\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	nav1 := homeDOM.FindOne(testkit.Query{Tag: "nav", ID: "1-nav"})
	if img := nav1.FindOne(testkit.Query{Tag: "img"}); img == nil || img.Attr("alt") != "Syna Test" {
		t.Fatalf("expected nav logo alt fallback \"Syna Test\", got %+v", img)
	}
	if !strings.Contains(homeHTML, "document.getElementById(fragmentName)") || strings.Contains(homeHTML, "`#${fragmentName} ") {
		t.Fatal("nav inline search script should use document.getElementById instead of #fragmentName querySelector")
	}
	if inp := nav1.FindOne(testkit.Query{Tag: "input", ID: "search-query-1-nav"}); inp == nil || inp.Attr("aria-expanded") != "false" {
		t.Fatalf("expected aria-expanded=\"false\" on nav search input, got %+v", inp)
	}
	if res := nav1.FindOne(testkit.Query{Tag: "div", Class: "search-results-container"}); res == nil || res.Attr("aria-live") != "polite" {
		t.Fatalf("expected aria-live=\"polite\" on nav search results container, got %+v", res)
	}
	navText := homeDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav_text"})
	if brand := navText.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}); brand == nil || strings.TrimSpace(brand.Text()) != "Syna Test" {
		t.Fatalf("expected empty nav brand fallback \"Syna Test\", got %+v", brand)
	}

	guideHTML := testkit.ReadPublicFile(t, pub, "docs/guide/index.html")
	testkit.AssertBalancedHTML(t, guideHTML, "docs/guide/index.html")
	guideDOM := testkit.ParseHTML(guideHTML)
	testkit.MustFindOne(t, guideDOM, testkit.Query{Tag: "nav", ID: "nav"}, "guide #nav")
	if guideDOM.FindOne(testkit.Query{Tag: "nav", ID: "nav-breadcrumb"}) != nil {
		t.Fatal("[breadcrumb] without display=true should not render breadcrumbs")
	}
	if strings.Contains(guideHTML, `"@type":"BreadcrumbList"`) {
		t.Fatal("[breadcrumb] without display=true should not emit BreadcrumbList JSON-LD")
	}
}

func TestNavSearchResultTemplateUsesWhiteSurfaceTextColor(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/nav-dark.md":     "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\nbackground = \"dark\"\n+++\n",
		"content/_index/nav-sec.md":      "+++\nfragment = \"nav\"\nweight = 2\nsearch = true\nbackground = \"secondary\"\n+++\n",
		"content/_index/nav-primary.md":  "+++\nfragment = \"nav\"\nweight = 3\nsearch = true\nbackground = \"primary\"\n+++\n",
		"content/_index/nav-light.md":    "+++\nfragment = \"nav\"\nweight = 4\nsearch = true\nbackground = \"light\"\n+++\n",
		"content/_index/nav-white.md":    "+++\nfragment = \"nav\"\nweight = 5\nsearch = true\nbackground = \"white\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	for _, id := range []string{"nav-dark", "nav-sec", "nav-primary", "nav-light", "nav-white"} {
		tpl := dom.FindOne(testkit.Query{Tag: "script", ID: "search-result-template-" + id})
		if tpl == nil {
			t.Fatalf("missing #search-result-template-%s", id)
		}
		frag := testkit.ParseHTML(tpl.Text())
		p := frag.FindOne(testkit.Query{Tag: "p"})
		if p == nil {
			t.Fatalf("%s: missing snippet <p> in template %q", id, tpl.Text())
		}
		if !p.HasClass("text-body") {
			t.Errorf("%s: snippet <p> class = %q, want text-body", id, p.Attr("class"))
		}
		for _, forbidden := range []string{"text-secondary", "text-on-secondary", "text-white"} {
			if p.HasClass(forbidden) {
				t.Errorf("%s: snippet <p> class = %q must not contain %s", id, p.Attr("class"), forbidden)
			}
		}
	}
}

func TestNavRepoAndButtonsURLRoutingAndGrouping(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n" +
			"[repo_button]\n  url = \"#repo\"\n  text = \"Repo\"\n" +
			"[[buttons]]\n  title = \"NoURL\"\n" +
			"[[buttons]]\n  title = \"Jump\"\n  url = \"#jump\"\n" +
			"+++\n",
		"content/_index/nav_empty_btns.md": "+++\nfragment = \"nav\"\nweight = 2\n" +
			"[repo_button]\n  text = \"NoRepoURL\"\n" +
			"[[buttons]]\n  title = \"NoURL\"\n" +
			"+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "nav-grouping/index.html")
	testkit.AssertNoBadArtifacts(t, html, "nav-grouping/index.html")
	if strings.Contains(html, "pl-auto") {
		t.Fatalf("nav emitted invalid pl-auto:\n%s", html)
	}
	if !strings.Contains(html, `aria-hidden="true"></i><span>Repo</span>`) {
		t.Fatalf("expected no stray whitespace between icon and label span in Repo button")
	}
	dom := testkit.ParseHTML(html)
	nav := testkit.MustFindOne(t, dom, testkit.Query{Tag: "nav", ID: "nav"}, "#nav")
	if strings.Contains(nav.Text(), "NoURL") {
		t.Fatal("button without URL (NoURL) must not be rendered")
	}
	if len(nav.FindAll(testkit.Query{Class: "ml-auto"})) != 0 || len(nav.FindAll(testkit.Query{Class: "d-none"})) != 0 {
		t.Fatalf("nav buttons must not use .ml-auto or .d-none wrappers")
	}
	collapse := testkit.MustFindOne(t, testkit.MustFindOne(t, nav, testkit.Query{Tag: "div", Class: "container"}, "#nav .container"), testkit.Query{Tag: "div", Class: "navbar-collapse"}, "#nav .container .navbar-collapse")
	groups := collapse.FindAll(testkit.Query{Tag: "div", Class: "nav-buttons"})
	if len(groups) != 1 {
		t.Fatalf("expected 1 .nav-buttons wrapper inside .navbar-collapse, got %d", len(groups))
	}
	links := groups[0].FindAll(testkit.Query{Tag: "a", Class: "btn"})
	if len(links) != 2 {
		t.Fatalf("expected 2 nav button links inside .nav-buttons (NoURL omitted), got %d", len(links))
	}
	repoLink := testkit.MustFindOne(t, groups[0], testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#repo"}}, "#repo")
	jumpLink := testkit.MustFindOne(t, groups[0], testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#jump"}}, "#jump")
	if !repoLink.HasClass("anchor") || !repoLink.HasClass("text-nowrap") || !jumpLink.HasClass("anchor") || !jumpLink.HasClass("text-nowrap") {
		t.Fatalf("expected .anchor and .text-nowrap on #repo and #jump nav buttons")
	}

	emptyNav := testkit.MustFindOne(t, dom, testkit.Query{Tag: "nav", ID: "nav_empty_btns"}, "#nav_empty_btns")
	if len(emptyNav.FindAll(testkit.Query{Class: "nav-buttons"})) != 0 {
		t.Fatal("nav with only URL-less repo_button/buttons must not emit empty .nav-buttons wrapper")
	}
}

func TestNavEmptyMenuURLsNotActiveAndDisabledSpan(t *testing.T) {
	t.Parallel()

	menuCfg := "\n[[menu.main]]\n  name = \"EmptyTop\"\n  url = \"\"\n  weight = 10\n" +
		"[[menu.main]]\n  identifier = \"parent\"\n  name = \"Parent\"\n  weight = 20\n" +
		"[[menu.main]]\n  parent = \"parent\"\n  name = \"EmptyChild\"\n  url = \"\"\n  weight = 10\n" +
		"[[menu.main]]\n  parent = \"parent\"\n  name = \"RealChild\"\n  url = \"/about/\"\n  weight = 20\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\n+++\n",
		"content/nojs/index.md":   "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/nav.md":     "+++\nfragment = \"nav\"\nweight = 1\n+++\n",
	}, testkit.WithExtraConfig(menuCfg))

	for _, tc := range []struct {
		page     string
		wantTop  string
		wantDrop string
	}{
		{"index.html", "nav-link", "dropdown-item"},
		{"nojs/index.html", "nav-link", "dropdown-item"},
	} {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, tc.page))
		nav := dom.FindOne(testkit.Query{Tag: "nav"})
		for _, a := range nav.FindAll(testkit.Query{Tag: "a"}) {
			if strings.TrimSpace(a.Text()) == "EmptyTop" || strings.TrimSpace(a.Text()) == "EmptyChild" {
				t.Errorf("%s: empty menu item %q must not render as <a>", tc.page, strings.TrimSpace(a.Text()))
			}
			if a.Attr("href") == "#" && !a.HasClass("dropdown-toggle") {
				t.Errorf("%s: non-dropdown link %q must not emit dead href=\"#\"", tc.page, strings.TrimSpace(a.Text()))
			}
		}
		if nav.FindOne(testkit.Query{Tag: "a", Class: "active"}) != nil || nav.FindOne(testkit.Query{Tag: "summary", Class: "active"}) != nil {
			t.Errorf("%s: empty menu URL must not mark itself or parent active", tc.page)
		}
		var sawTop, sawDrop bool
		for _, sp := range nav.FindAll(testkit.Query{Tag: "span", Class: "disabled"}) {
			if sp.Attr("aria-disabled") != "true" {
				t.Errorf("%s: disabled span missing aria-disabled=true: %+v", tc.page, sp)
			}
			if sp.HasClass(tc.wantTop) && strings.TrimSpace(sp.Text()) == "EmptyTop" {
				sawTop = true
			}
			if sp.HasClass(tc.wantDrop) && strings.TrimSpace(sp.Text()) == "EmptyChild" {
				sawDrop = true
			}
		}
		if !sawTop || !sawDrop {
			t.Errorf("%s: expected disabled spans for EmptyTop (%v) and EmptyChild (%v)", tc.page, sawTop, sawDrop)
		}
	}
}
