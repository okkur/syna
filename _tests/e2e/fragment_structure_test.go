package e2e

import "testing"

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

		b.Visit("/fragments/faq/")
		b.WaitTextContains("#faq h2", "Frequently Asked Questions")
	})
}
