package fragments

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reFooterLogoResized = regexp.MustCompile(`^/_index/footer_logo_hu_.*\.png$`)

func TestFooterFragment(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.footer]]\n    name = \"DocsMenu\"\n    url = \"/docs/\"\n    weight = 10\n" +
		"  [[menu.footer]]\n    name = \"FooterAnchor\"\n    url = \"#contact\"\n    weight = 20\n" +
		"  [[menu.footer]]\n    name = \"FooterHomeAnchor\"\n    url = \"/#home-footer\"\n    weight = 30\n" +
		"  [[menu.footer]]\n    name = \"FooterExtAnchor\"\n    url = \"https://other.example/#ext\"\n    weight = 40\n" +
		"  [[menu.footer_social]]\n    pre = \"fab fa-github\"\n    name = \"GitHub\"\n    url = \"https://github.com/okkur/syna\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 80\ntitle = \"FooterBrand\"\nmenu_title = \"LINKS_COL\"\n" +
			"background = \"primary\"\n" +
			"[asset]\n  image = \"footer_logo.png\"\n  text = \"BrandAlt\"\n  url = \"/home\"\n+++\nFOOTER_DESC **bold** [link](/a)\n\nSecond paragraph\n",
		"content/_index/footer_text_asset.md": "+++\nfragment = \"footer\"\nweight = 82\ntitle = \"TextOnlyFooter\"\n" +
			"[asset]\n  text = \"TextBrandLink\"\n  url = \"/brand\"\n+++\n",
	}, testkit.WithExtraConfig(cfg), testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/footer_logo.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "footer/index.html")
	testkit.AssertNoBadArtifacts(t, html, "footer/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "footer/index.html")

	footer := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer"}, "#footer")
	if len(footer.FindAll(testkit.Query{Tag: "h4"})) > 0 {
		t.Fatalf("expected no h4 elements in #footer")
	}
	var h5s []string
	for _, h := range footer.FindAll(testkit.Query{Tag: "h2", Class: "h5"}) {
		if !h.HasClass("text-uppercase") {
			t.Fatalf("footer h2.h5 %q missing text-uppercase class", strings.TrimSpace(h.Text()))
		}
		h5s = append(h5s, strings.TrimSpace(h.Text()))
	}
	if !slices.Contains(h5s, "FooterBrand") || !slices.Contains(h5s, "LINKS_COL") {
		t.Fatalf("footer h2.h5s = %v", h5s)
	}
	if !strings.Contains(footer.Text(), "FOOTER_DESC") ||
		footer.FindOne(testkit.Query{Tag: "strong"}) == nil ||
		footer.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/a"}}) == nil ||
		strings.Contains(html, "raw HTML omitted") {
		t.Fatal("missing FOOTER_DESC formatted markdown")
	}
	if len(footer.FindAll(testkit.Query{Tag: "p"})) < 2 {
		t.Fatal("expected multi-paragraph markdown <p> elements inside footer")
	}
	logoLink := testkit.MustFindOne(t, footer, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/home"}}, "footer logo link")
	footerImg := testkit.MustFindOne(t, logoLink, testkit.Query{Tag: "img"}, "footer img")
	if !reFooterLogoResized.MatchString(footerImg.Attr("src")) || footerImg.Attr("alt") != "BrandAlt" {
		t.Fatalf("unexpected footer img: %+v", footerImg.Attrs)
	}

	socialLink := testkit.MustFindOne(t, footer, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/okkur/syna"}}, "footer social link")
	socialCircle := testkit.MustFindOne(t, socialLink, testkit.Query{Tag: "i", Class: "fa-circle"}, "footer social circle")
	if !socialCircle.HasClass("text-light") ||
		strings.TrimSpace(testkit.MustFindOne(t, socialLink, testkit.Query{Tag: "span", Class: "sr-only"}, "social sr-only").Text()) != "GitHub" {
		t.Fatal("unexpected footer social link")
	}
	for _, ic := range socialLink.FindAll(testkit.Query{Tag: "i"}) {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on footer social icon: %+v", ic.Attrs)
		}
	}
	testkit.MustFindOne(t, footer, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/docs/"}}, "/docs/ link")
	testkit.MustFindOne(t, footer, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#contact"}}, "#contact link")
	if homeFoot := testkit.MustFindOne(t, footer, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#home-footer"}}, "/#home-footer"); !homeFoot.HasClass("anchor") {
		t.Fatalf("expected anchor class on /#home-footer, got %+v", homeFoot.Attrs)
	}
	if extFoot := testkit.MustFindOne(t, footer, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://other.example/#ext"}}, "external hash"); extFoot.HasClass("anchor") {
		t.Fatalf("external footer hash link should not have anchor class, got %+v", extFoot.Attrs)
	}

	// Text-only [asset] fallback (no <img>)
	footerText := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer_text_asset"}, "#footer_text_asset")
	if footerText.FindOne(testkit.Query{Tag: "img"}) != nil {
		t.Fatal("unexpected <img> in text-only footer")
	}
	brandLink := testkit.MustFindOne(t, footerText, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/brand"}}, "text-only brand link")
	if strings.TrimSpace(brandLink.Text()) != "TextBrandLink" {
		t.Fatalf("unexpected text-only footer brand link text %q", strings.TrimSpace(brandLink.Text()))
	}
}

func TestFooterSocialRelativeURLUsesAbsLangURLWithSubpath(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n" +
		"  [[languages.de.menu.footer_social]]\n    pre = \"fas fa-rss\"\n    name = \"RSS\"\n    url = \"feed.xml\"\n    weight = 10\n" +
		"[menu]\n" +
		"  [[menu.footer_social]]\n    pre = \"fas fa-rss\"\n    name = \"RSS\"\n    url = \"feed.xml\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":    "+++\nheadless = true\n+++\n",
		"content/_global/footer.md":   "+++\nfragment = \"footer\"\nweight = 80\ntitle = \"Footer\"\n+++\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":        "+++\ntitle = \"Start\"\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"), testkit.WithExtraConfig(langCfg))

	enHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, enHTML, "footer-subpath/index.html")
	testkit.AssertNoBadArtifacts(t, enHTML, "footer-subpath/index.html")
	enDOM := testkit.ParseHTML(enHTML)
	testkit.MustFindOne(t, enDOM, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/sub/feed.xml"}}, "EN /sub/feed.xml")
	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	testkit.AssertBalancedHTML(t, deHTML, "footer-subpath/de/index.html")
	testkit.AssertNoBadArtifacts(t, deHTML, "footer-subpath/de/index.html")
	deDOM := testkit.ParseHTML(deHTML)
	testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/sub/de/feed.xml"}}, "DE /sub/de/feed.xml")
}

func TestFooterSocialIconContrastClassesAcrossBackgrounds(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.footer_social]]\n    pre = \"fab fa-github\"\n    name = \"GitHub\"\n    url = \"https://syna.okkur.org/\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/f_primary.md":  "+++\nfragment = \"footer\"\nweight = 10\nbackground = \"primary\"\n+++\n",
		"content/_index/f_secondary.md": "+++\nfragment = \"footer\"\nweight = 20\nbackground = \"secondary\"\n+++\n",
		"content/_index/f_dark.md":     "+++\nfragment = \"footer\"\nweight = 30\nbackground = \"dark\"\n+++\n",
		"content/_index/f_light.md":    "+++\nfragment = \"footer\"\nweight = 40\nbackground = \"light\"\n+++\n",
		"content/_index/f_white.md":    "+++\nfragment = \"footer\"\nweight = 50\nbackground = \"white\"\n+++\n",
		"content/_index/f_black.md":    "+++\nfragment = \"footer\"\nweight = 60\nbackground = \"black\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "footer-contrast/index.html")
	dom := testkit.ParseHTML(html)
	cases := []struct {
		id         string
		wantOuter  string
		absentOut  string
		wantInner  string
	}{
		{"f_primary", "text-light", "text-dark", "text-dark"},
		{"f_secondary", "text-light", "text-dark", "text-dark"},
		{"f_dark", "text-light", "text-dark", "text-dark"},
		{"f_black", "text-light", "text-dark", "text-dark"},
		{"f_light", "text-primary", "text-dark", "text-on-primary"},
		{"f_white", "text-primary", "text-light", "text-on-primary"},
	}
	for _, tc := range cases {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: tc.id}, "#"+tc.id)
		link := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://syna.okkur.org/"}}, tc.id+" social link")
		circle := testkit.MustFindOne(t, link, testkit.Query{Tag: "i", Class: "fa-circle"}, tc.id+" fa-circle")
		if tc.wantOuter != "" && !circle.HasClass(tc.wantOuter) {
			t.Fatalf("#%s social circle classes = %v, want %q", tc.id, circle.Classes(), tc.wantOuter)
		}
		if tc.absentOut != "" && circle.HasClass(tc.absentOut) {
			t.Fatalf("#%s social circle classes = %v, did not want %q", tc.id, circle.Classes(), tc.absentOut)
		}
		inner := testkit.MustFindOne(t, link, testkit.Query{Tag: "i", Class: "fa-stack-1x"}, tc.id+" fa-stack-1x")
		if !inner.HasClass(tc.wantInner) {
			t.Fatalf("#%s social inner icon classes = %v, want %q", tc.id, inner.Classes(), tc.wantInner)
		}
	}

	// Custom light primary/secondary colors flip social icon contrast to dark outer / light inner.
	lightCfg := cfg + "\n[params.colors]\n  primary = \"#ffd54f\"\n  secondary = \"#868e96\"\n"
	lightPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/f_primary.md":   "+++\nfragment = \"footer\"\nweight = 10\nbackground = \"primary\"\n+++\n",
		"content/_index/f_secondary.md": "+++\nfragment = \"footer\"\nweight = 20\nbackground = \"secondary\"\n+++\n",
	}, testkit.WithExtraConfig(lightCfg))
	lightHTML := testkit.ReadPublicFile(t, lightPub, "index.html")
	testkit.AssertBalancedHTML(t, lightHTML, "footer-contrast-light/index.html")
	lightDOM := testkit.ParseHTML(lightHTML)
	for _, id := range []string{"f_primary", "f_secondary"} {
		sec := testkit.MustFindOne(t, lightDOM, testkit.Query{Tag: "section", ID: id}, "light #"+id)
		link := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://syna.okkur.org/"}}, "light "+id+" link")
		circle := testkit.MustFindOne(t, link, testkit.Query{Tag: "i", Class: "fa-circle"}, "light "+id+" circle")
		if !circle.HasClass("text-dark") || circle.HasClass("text-light") {
			t.Fatalf("light custom #%s social circle classes = %v, want text-dark", id, circle.Classes())
		}
		inner := testkit.MustFindOne(t, link, testkit.Query{Tag: "i", Class: "fa-stack-1x"}, "light "+id+" inner")
		if !inner.HasClass("fa-inverse") {
			t.Fatalf("light custom #%s social inner icon classes = %v, want fa-inverse", id, inner.Classes())
		}
	}
}

func TestFooterCustomMenuAndSocialMenuNames(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.footer]]\n    name = \"DefaultFooter\"\n    url = \"/def-footer\"\n    weight = 10\n" +
		"  [[menu.alt_footer]]\n    name = \"AltFooter\"\n    url = \"/alt-footer\"\n    weight = 10\n" +
		"  [[menu.alt_social]]\n    name = \"AltSocial\"\n    url = \"https://example.test/social\"\n    pre = \"fab fa-mastodon\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/footer_alt.md":  "+++\nfragment = \"footer\"\nweight = 10\nmenu = \"alt_footer\"\nsocial_menu = \"alt_social\"\n+++\n",
		"content/_index/footer_none.md": "+++\nfragment = \"footer\"\nweight = 20\nmenu = \"nonexistent\"\nsocial_menu = \"nonexistent_social\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "footer-menus/index.html")
	testkit.AssertNoBadArtifacts(t, html, "footer-menus/index.html")
	dom := testkit.ParseHTML(html)
	alt := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer_alt"}, "#footer_alt")
	testkit.MustFindOne(t, alt, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/alt-footer"}}, "/alt-footer")
	testkit.MustFindOne(t, alt, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/social"}}, "/social")
	if alt.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/def-footer"}}) != nil {
		t.Fatal("footer_alt must not render default footer menu")
	}
	none := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer_none"}, "#footer_none")
	if len(none.FindAll(testkit.Query{Tag: "a"})) != 0 {
		t.Fatal("footer_none with nonexistent menus should render no links")
	}
}

func TestFooterLinkedLogoFallbackAltAndAriaHiddenSocialIcons(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.footer_social]]\n    pre = \"fab fa-github\"\n    name = \"GitHub\"\n    url = \"https://syna.okkur.org/\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 10\ntitle = \"BrandT\"\n" +
			"[asset]\n  image = \"logo.png\"\n  url = \"/home\"\n+++\n",
	}, testkit.WithExtraConfig(cfg), testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/logo.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "footer-logo-alt/index.html")
	testkit.AssertNoBadArtifacts(t, html, "footer-logo-alt/index.html")
	dom := testkit.ParseHTML(html)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer"}, "#footer")
	logoLink := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/home"}}, "footer logo link")
	img := testkit.MustFindOne(t, logoLink, testkit.Query{Tag: "img"}, "footer logo img")
	if img.Attr("alt") != "BrandT" {
		t.Fatalf("expected linked footer logo alt fallback \"BrandT\", got %q", img.Attr("alt"))
	}
	socialIcons := sec.FindAll(testkit.Query{Tag: "i"})
	if len(socialIcons) != 2 {
		t.Fatalf("expected 2 social icons, got %d", len(socialIcons))
	}
	for _, ic := range socialIcons {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=\"true\" on footer social icon: %+v", ic.Attrs)
		}
	}
}

func TestFooterAnchorClassesOnSocialAndAssetLinks(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.footer_social]]\n    pre = \"fas fa-envelope\"\n    name = \"Contact\"\n    url = \"#contact\"\n    weight = 10\n"
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 10\n" +
			"[asset]\n  text = \"Top\"\n  url = \"#top\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "footer-anchors/index.html")
	testkit.AssertNoBadArtifacts(t, html, "footer-anchors/index.html")
	dom := testkit.ParseHTML(html)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "footer"}, "#footer")
	contactLink := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#contact"}}, "#contact link")
	topLink := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#top"}}, "#top link")
	if !contactLink.HasClass("anchor") || !topLink.HasClass("anchor") {
		t.Fatalf("expected .anchor class on #contact and #top footer links")
	}
}
