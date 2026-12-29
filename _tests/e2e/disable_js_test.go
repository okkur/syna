package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestDisableJSBrowserDegradation(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":             "+++\ntitle = \"NoJS\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":         "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index/faq.md":         "+++\nfragment = \"faq\"\nweight = 10\ntitle = \"FAQ\"\n+++\n",
		"content/_index/faq/q1.md":      "+++\nweight = 10\ntitle = \"Question One\"\n+++\nAnswer One visible without JS.\n",
		"content/_index/carousel.md":    "+++\nfragment = \"carousel\"\nweight = 20\nfade = true\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"Slide One\"\n+++\n",
		"content/_index/carousel/s2.md": "+++\nweight = 20\ntitle = \"Slide Two\"\n+++\n",
		"content/_index/list.md":        "+++\nfragment = \"list\"\nweight = 30\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/_index/search.md":      "+++\nfragment = \"search\"\nweight = 40\n+++\n",
		"content/_index/graph.md":       "+++\nfragment = \"graph\"\nweight = 50\n+++\n",
		"content/_index/editor/index.md": "+++\nfragment = \"editor\"\nweight = 60\n+++\n",
		"content/_index/editor/schema.json": `{"type":"object"}`,
		"content/_index/editor/ui.json":     `{}`,
		"content/_index/rp.md":          "+++\nfragment = \"react-portal\"\nweight = 70\n+++\n",
		"content/_index/contact.md":     "+++\nfragment = \"contact\"\nweight = 80\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"Post One\"\ndate = \"2025-01-01\"\n+++\nPost summary visible without JS.\n",
	}, "\n[params]\n  disable_js = true\n[[menu.main]]\n  name = \"Menu\"\n  identifier = \"m\"\n  weight = 10\n[[menu.main]]\n  name = \"Child\"\n  parent = \"m\"\n  url = \"/posts/\"\n  weight = 11\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(375, 812)
	b.Visit("/")

	var state struct {
		HasDetails       bool `json:"hasDetails"`
		HasToggler       bool `json:"hasToggler"`
		FaqVisible       bool `json:"faqVisible"`
		SlidesVisible    int  `json:"slidesVisible"`
		SlidesNonOverlap bool `json:"slidesNonOverlap"`
		SlidesOpaque     bool `json:"slidesOpaque"`
		ListVisible      bool `json:"listVisible"`
		SearchFallback   bool `json:"searchFallback"`
		GraphFallback    bool `json:"graphFallback"`
		EditorFallback   bool `json:"editorFallback"`
		PortalFallback   bool `json:"portalFallback"`
		ContactFallback  bool `json:"contactFallback"`
		ScriptCount      int  `json:"scriptCount"`
	}
	b.Eval(`(() => {
		const isVis = (el) => el && getComputedStyle(el).display !== 'none' && getComputedStyle(el).visibility !== 'hidden';
		const hasNotice = (sel, needle) => {
			const el = document.querySelector(sel);
			return Boolean(el && isVis(el) && (el.textContent || '').includes(needle));
		};
		const slides = Array.from(document.querySelectorAll('.syna-carousel--nojs .carousel-item'));
		const rects = slides.map(s => s.getBoundingClientRect());
		const nonOverlap = rects.length === 2 && rects[1].top >= rects[0].bottom - 1;
		const allOpaque = slides.length === 2 && slides.every(s => getComputedStyle(s).opacity === '1');
		return {
			hasDetails: Boolean(document.querySelector('#nav details.nav-dropdown-nojs')),
			hasToggler: Boolean(document.querySelector('#nav .navbar-toggler')),
			faqVisible: isVis(document.querySelector('#faq .collapse.show')),
			slidesVisible: slides.filter(isVis).length,
			slidesNonOverlap: nonOverlap,
			slidesOpaque: allOpaque,
			listVisible: isVis(document.querySelector('#list .collapse.show')),
			searchFallback: hasNotice('#search p', 'JavaScript is required') && !document.querySelector('#search input'),
			graphFallback: hasNotice('#graph p', 'JavaScript is required') && !document.querySelector('#graph canvas'),
			editorFallback: hasNotice('#editor p', 'JavaScript is required') && !document.querySelector('#editor [data-portal]'),
			portalFallback: hasNotice('#rp p', 'JavaScript is required') && !document.querySelector('#rp [data-portal]'),
			contactFallback: Boolean(isVis(document.querySelector('#contact .alert-warning[role="status"]')) && !document.querySelector('#contact button.submit-btn')),
			scriptCount: document.querySelectorAll('script[src*="syna-"]').length,
		};
	})()`, &state)

	if !state.HasDetails || state.HasToggler || !state.FaqVisible || state.SlidesVisible != 2 || !state.SlidesNonOverlap || !state.SlidesOpaque || !state.ListVisible ||
		!state.SearchFallback || !state.GraphFallback || !state.EditorFallback || !state.PortalFallback || !state.ContactFallback || state.ScriptCount != 0 {
		t.Fatalf("unexpected disable_js browser degradation state: %+v", state)
	}
}
