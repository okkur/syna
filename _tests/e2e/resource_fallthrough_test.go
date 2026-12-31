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
		b.WaitCSS(
			"#content .fragment-bg-image",
			"background-image",
			fmt.Sprintf(`url("%s/dev/resource-fallthrough/fragment/content/resource_logo.svg")`, b.BaseURL()),
		)
		for _, tc := range []struct {
			sel  string
			frag string
		}{
			{"#nav img", "nav"},
			{"#hero img.hero-image", "hero"},
			{"#author img", "author"},
			{"#carousel img", "carousel"},
			{"#items img", "items"},
			{"#item img", "item"},
			{"#content .content-image img", "content"},
			{"#portfolio img", "portfolio"},
			{"#member img", "member"},
			{"#footer img", "footer"},
		} {
			b.WaitAttrContains(tc.sel, "src", "/dev/resource-fallthrough/fragment/"+tc.frag+"/resource_logo.svg")
		}
	})

	t.Run("ImageFromPage", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/resource-fallthrough/page/")

		wantBG := fmt.Sprintf(`url("%s/dev/resource-fallthrough/page/resource_logo.svg")`, b.BaseURL())
		b.WaitCSS("#hero .header-image", "background-image", wantBG)
		b.WaitCSS("#content .fragment-bg-image", "background-image", wantBG)
		for _, sel := range []string{
			"#nav img",
			"#hero img.hero-image",
			"#author img",
			"#carousel img",
			"#items img",
			"#item img",
			"#content .content-image img",
			"#portfolio img",
			"#member img",
			"#footer img",
		} {
			b.WaitAttrContains(sel, "src", "/dev/resource-fallthrough/page/resource_logo.svg")
		}
	})

	t.Run("ImageFromGlobal", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/resource-fallthrough/global/")

		wantBG := fmt.Sprintf(`url("%s/images/resource_logo.svg")`, b.BaseURL())
		b.WaitCSS("#hero .header-image", "background-image", wantBG)
		b.WaitCSS("#content .fragment-bg-image", "background-image", wantBG)
		for _, sel := range []string{
			"#nav img",
			"#hero img.hero-image",
			"#author img",
			"#carousel img",
			"#items img",
			"#item img",
			"#content .content-image img",
			"#portfolio img",
			"#member img",
			"#footer img",
		} {
			b.WaitAttrContains(sel, "src", "/images/resource_logo.svg")
		}
	})

	t.Run("AllImagesLoadCleanlyAcrossFallthroughPages", func(t *testing.T) {
		b := newBrowser(t)
		for _, subpath := range []string{
			"/dev/resource-fallthrough/fragment/",
			"/dev/resource-fallthrough/page/",
			"/dev/resource-fallthrough/global/",
		} {
			b.Visit(subpath)
			var stats struct {
				Total  int      `json:"total"`
				Broken []string `json:"broken"`
			}
			b.Eval(`(() => {
				const imgs = Array.from(document.querySelectorAll('img')).filter(img => Boolean(img.getAttribute('src')));
				return {
					total: imgs.length,
					broken: imgs.filter(img => !img.complete || img.naturalWidth === 0).map(img => img.getAttribute('src')),
				};
			})()`, &stats)
			if stats.Total < 10 || len(stats.Broken) != 0 {
				t.Fatalf("%s image load stats = %+v, want >=10 loaded and 0 broken", subpath, stats)
			}
		}
	})
}
