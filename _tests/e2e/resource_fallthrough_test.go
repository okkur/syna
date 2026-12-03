package e2e

import (
	"fmt"
	"testing"
)

func TestResourceFallthrough(t *testing.T) {
	t.Run("ImageFromFragment", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/resource-fallthrough/fragment/")

		b.WaitCSS(
			"#hero .header-image",
			"background-image",
			fmt.Sprintf(`url("%s/dev/resource-fallthrough/fragment/hero/resource_logo.svg")`, b.BaseURL()),
		)
		b.WaitAttrContains("#nav img", "src", "/dev/resource-fallthrough/fragment/nav/resource_logo.svg")
		b.WaitAttrContains("#item img", "src", "/dev/resource-fallthrough/fragment/item/resource_logo.svg")
		b.WaitAttrContains("#footer img", "src", "/dev/resource-fallthrough/fragment/footer/resource_logo.svg")
	})

	t.Run("ImageFromPage", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/resource-fallthrough/page/")

		b.WaitCSS(
			"#hero .header-image",
			"background-image",
			fmt.Sprintf(`url("%s/dev/resource-fallthrough/page/resource_logo.svg")`, b.BaseURL()),
		)
		b.WaitAttrContains("#nav img", "src", "/dev/resource-fallthrough/page/resource_logo.svg")
		b.WaitAttrContains("#item img", "src", "/dev/resource-fallthrough/page/resource_logo.svg")
		b.WaitAttrContains("#footer img", "src", "/dev/resource-fallthrough/page/resource_logo.svg")
	})

	t.Run("ImageFromGlobal", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/resource-fallthrough/global/")

		b.WaitCSS(
			"#hero .header-image",
			"background-image",
			fmt.Sprintf(`url("%s/images/resource_logo.svg")`, b.BaseURL()),
		)
		b.WaitAttrContains("#nav img", "src", "/images/resource_logo.svg")
		b.WaitAttrContains("#item img", "src", "/images/resource_logo.svg")
		b.WaitAttrContains("#footer img", "src", "/images/resource_logo.svg")
	})
}
