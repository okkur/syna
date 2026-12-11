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
