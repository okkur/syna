package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestFragmentStructure(t *testing.T) {
	t.Run("DisplayGlobalFragmentsAndSuppressHidden", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/fragment-fallthrough/")

		b.WaitCount("#nav", 1)
		b.WaitCount("#hero", 1)
		b.WaitCount("#content", 1)
		b.WaitCount("#copyright", 1)
		b.WaitCount("#footer", 1)
		b.WaitCount("#hidden", 0)
		b.WaitTextNotContains("body", "If you're seeing this")
	})

	t.Run("FragmentAndConfigFallthrough", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/fragment-fallthrough/")

		b.WaitTextContains("#hero .hero-subtitle", "If you see this, directory fragment fallthrough is working")
		b.WaitTextContains("#content h2", "Content fragment from Page")
		b.WaitNotCSS("#content .title-container h2", "color", "rgb(255, 0, 0)")
		b.WaitTextContains("#copyright .copyright-notice", "This is loaded from globals of the current section")
	})

	t.Run("LeftSidebarMovesBelowArticleOnMobile", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/docs/installation/")
		b.WaitCount(".content-sidebar", 1)
		b.SetViewport(1200, 800)

		var desk struct {
			SidebarLeft float64 `json:"sidebarLeft"`
			ArticleLeft float64 `json:"articleLeft"`
		}
		b.Eval(`(() => {
			const s = document.querySelector('.content-sidebar').getBoundingClientRect();
			const a = document.querySelector('.content-fragment article.col-md-9').getBoundingClientRect();
			return { sidebarLeft: s.left, articleLeft: a.left };
		})()`, &desk)
		if !(desk.SidebarLeft < desk.ArticleLeft) {
			t.Fatalf("expected desktop left sidebar (%v) < article (%v)", desk.SidebarLeft, desk.ArticleLeft)
		}

		b.SetViewport(375, 667)
		var mob struct {
			ArticleBottom float64 `json:"articleBottom"`
			SidebarTop    float64 `json:"sidebarTop"`
		}
		b.Eval(`(() => {
			const s = document.querySelector('.content-sidebar').getBoundingClientRect();
			const a = document.querySelector('.content-fragment article.col-md-9').getBoundingClientRect();
			return { articleBottom: a.bottom, sidebarTop: s.top };
		})()`, &mob)
		if !(mob.ArticleBottom <= mob.SidebarTop+1) {
			t.Fatalf("expected mobile article bottom (%v) <= sidebar top (%v)", mob.ArticleBottom, mob.SidebarTop)
		}
	})

	t.Run("ShowcaseContentSlotsListSlotsCustomPartialAndFAQHeader", func(t *testing.T) {
		b := newBrowser(t)

		b.Visit("/fragments/content/")
		b.WaitCount("#content-slots .content-sidebar #slot-content-sidebar", 1)
		b.WaitCount("#content-slots .content-body #slot-content-before", 1)
		b.WaitCount("#content-slots .content-body #slot-content-after", 1)

		b.Visit("/fragments/list/")
		b.WaitCount("#list-slots #slot-list-before", 1)
		b.WaitCount("#list-slots #slot-list-after", 1)

		b.Visit("/docs/fragments-implementation/")
		b.WaitCount("#custom-callout.custom-callout-fragment", 1)
		b.WaitTextContains("#custom-callout h2", "Live Custom Fragment Example")
		var diagramOK bool
		b.Eval(`(() => {
			const img = document.querySelector('img[src*="fragments-flow.svg"]');
			return Boolean(img && img.getAttribute('alt') && img.getAttribute('alt').trim().length > 0 && img.complete && img.naturalWidth > 0);
		})()`, &diagramOK)
		if !diagramOK {
			t.Fatalf("expected fragments-flow.svg diagram to load with non-empty alt text on /docs/fragments-implementation/")
		}

		b.Visit("/docs/global-variables/")
		for _, id := range []string{
			"fragment", "weight", "background", "title_align", "title_page",
			"heading", "heading_level", "slot", "asset", "background_asset",
			"parallax", "disabled", "hide", "consent", "disable_js",
			"privacy", "rss", "rss_full_content",
		} {
			b.WaitCount("#"+id, 1)
		}
		b.WaitTextNotContains(".content-body", "fab fab-github")
		b.WaitTextContains(".content-body", "fab fa-github")
		b.WaitCount(`.content-body a[href*="/docs/fragments/#global-fragments"]`, 1)

		b.Visit("/docs/installation/")
		for _, id := range []string{
			"prerequisites", "adding-syna-to-your-site", "option-1-hugo-modules-recommended",
			"option-2-git-submodule", "using-the-starter", "minimal-site-configuration",
			"minimal-content-structure", "updating-syna", "git-ignore",
			"asciidoc-support", "next-steps",
		} {
			b.WaitCount("#"+id, 1)
		}
		b.WaitTextContains(".content-body", ">= 0.170.1")
		b.WaitTextContains(".content-body", `theme = "syna"`)
		b.WaitTextContains(".content-body", "headless = true")
		b.WaitTextContains(".content-body", "assets/jsconfig.json")
		b.WaitTextNotContains(".content-body", "git submodule init")
		b.WaitCountGreaterThan(`.content-body a[href*="/docs/fragments/"]`, 0)
		b.WaitCountGreaterThan(`.content-body a[href*="/docs/privacy/"]`, 0)
		b.WaitCountGreaterThan(`.content-body a[href*="/docs/rss/"]`, 0)

		b.Visit("/fragments/faq/")
		b.WaitTextContains("#faq h2", "Frequently Asked Questions")
	})

	t.Run("SidebarMobileOrderTopKeepsSidebarAboveArticle", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/content_left_top.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Left Top Article\"\n" +
				"[sidebar]\n  align = \"left\"\n  mobile_order = \"top\"\n  title = \"Contact\"\n  content = \"Primary metadata\"\n+++\nLong article body\n",
			"content/_index/content_right_top.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Right Top Article\"\n" +
				"[sidebar]\n  align = \"right\"\n  mobile_order = \"top\"\n  title = \"Summary\"\n  content = \"Right metadata\"\n+++\nLong article body\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#content_left_top .content-sidebar", 1)
		b.WaitCount("#content_right_top .content-sidebar", 1)

		b.SetViewport(1200, 800)
		var desk struct {
			LeftSidebarX  float64 `json:"leftSidebarX"`
			LeftArticleX  float64 `json:"leftArticleX"`
			RightSidebarX float64 `json:"rightSidebarX"`
			RightArticleX float64 `json:"rightArticleX"`
		}
		b.Eval(`(() => {
			const ls = document.querySelector('#content_left_top .content-sidebar').getBoundingClientRect();
			const la = document.querySelector('#content_left_top article.col-md-9').getBoundingClientRect();
			const rs = document.querySelector('#content_right_top .content-sidebar').getBoundingClientRect();
			const ra = document.querySelector('#content_right_top article.col-md-9').getBoundingClientRect();
			return {
				leftSidebarX: ls.left,
				leftArticleX: la.left,
				rightSidebarX: rs.left,
				rightArticleX: ra.left,
			};
		})()`, &desk)
		if !(desk.LeftSidebarX < desk.LeftArticleX) {
			t.Fatalf("expected desktop left sidebar (%v) < article (%v)", desk.LeftSidebarX, desk.LeftArticleX)
		}
		if !(desk.RightSidebarX > desk.RightArticleX) {
			t.Fatalf("expected desktop right sidebar (%v) > article (%v)", desk.RightSidebarX, desk.RightArticleX)
		}

		b.SetViewport(375, 667)
		var mob struct {
			LeftSidebarBottom  float64 `json:"leftSidebarBottom"`
			LeftArticleTop     float64 `json:"leftArticleTop"`
			RightSidebarBottom float64 `json:"rightSidebarBottom"`
			RightArticleTop    float64 `json:"rightArticleTop"`
		}
		b.Eval(`(() => {
			const ls = document.querySelector('#content_left_top .content-sidebar').getBoundingClientRect();
			const la = document.querySelector('#content_left_top article.col-md-9').getBoundingClientRect();
			const rs = document.querySelector('#content_right_top .content-sidebar').getBoundingClientRect();
			const ra = document.querySelector('#content_right_top article.col-md-9').getBoundingClientRect();
			return {
				leftSidebarBottom: ls.bottom,
				leftArticleTop: la.top,
				rightSidebarBottom: rs.bottom,
				rightArticleTop: ra.top,
			};
		})()`, &mob)
		if !(mob.LeftSidebarBottom <= mob.LeftArticleTop+1) {
			t.Fatalf("expected mobile left top sidebar bottom (%v) <= article top (%v)", mob.LeftSidebarBottom, mob.LeftArticleTop)
		}
		if !(mob.RightSidebarBottom <= mob.RightArticleTop+1) {
			t.Fatalf("expected mobile right top sidebar bottom (%v) <= article top (%v)", mob.RightSidebarBottom, mob.RightArticleTop)
		}
	})
}
