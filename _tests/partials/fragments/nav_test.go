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
	dom := testkit.ParseHTML(homeHTML)

	nav := dom.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	if nav == nil || !nav.HasClass("bg-dark") || !nav.HasClass("navbar-dark") || !strings.Contains(nav.Attr("style"), "position: sticky") {
		t.Fatalf("unexpected #nav element")
	}
	if !strings.Contains(homeHTML, "--header-height: 56px;") {
		t.Fatal("missing --header-height: 56px;")
	}
	if got := strings.TrimSpace(nav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Text()); got != "SYNA_NAV" {
		t.Fatalf("navbar-brand = %q, want SYNA_NAV", got)
	}

	var navHrefs []string
	for _, a := range nav.FindAll(testkit.Query{Tag: "a", Class: "nav-link"}) {
		navHrefs = append(navHrefs, a.Attr("href"))
	}
	for _, want := range []string{"/prep/", "/#items", "/post/"} {
		if !slices.Contains(navHrefs, want) {
			t.Fatalf("nav-links %v missing %q", navHrefs, want)
		}
	}
	itemsLink := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#items"}})
	if itemsLink == nil || !itemsLink.HasClass("anchor") {
		t.Fatal("expected anchor class on /#items")
	}
	for _, anchorHref := range []string{"/#prep-anchor", "/#post-anchor"} {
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
	var searchIcons []*testkit.HTMLNode
	for _, icon := range nav.FindAll(testkit.Query{Tag: "i"}) {
		if icon.HasClass("fa-search") {
			searchIcons = append(searchIcons, icon)
		}
	}
	if len(searchIcons) != 1 || !searchIcons[0].HasClass("fas") || searchIcons[0].HasClass("fa") {
		t.Fatalf("unexpected nav search icons: %d", len(searchIcons))
	}

	repoLink := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/okkur/syna"}})
	if repoLink == nil || strings.TrimSpace(repoLink.Text()) != "RepoBtn" || repoLink.HasAttr("target") || repoLink.HasAttr("rel") {
		t.Fatalf("unexpected repo_button link: %+v", repoLink)
	}

	gitlabBtn := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://gitlab.example/syna"}})
	if gitlabBtn == nil || strings.TrimSpace(gitlabBtn.Text()) != "GitLab" {
		t.Fatal("unexpected GitLab button")
	}
	glIcon := gitlabBtn.FindOne(testkit.Query{Tag: "i"})
	if glIcon == nil || !glIcon.HasClass("fa-gitlab") || !glIcon.HasClass("mr-2") {
		t.Fatal("unexpected GitLab icon")
	}

	emptyBtn := nav.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://code.example"}})
	if emptyBtn == nil || strings.TrimSpace(emptyBtn.Text()) != "" {
		t.Fatal("unexpected empty text button")
	}
	emptyIcon := emptyBtn.FindOne(testkit.Query{Tag: "i"})
	if emptyIcon == nil || !emptyIcon.HasClass("fa-code") || emptyIcon.HasClass("mr-2") {
		t.Fatal("unexpected empty text button icon")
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
	if noTextRepo == nil || strings.TrimSpace(noTextRepo.Text()) != "" || noTextRepo.FindOne(testkit.Query{Tag: "i"}).HasClass("mr-2") {
		t.Fatal("unexpected no_text repo_button")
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
