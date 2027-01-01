package e2e

import (
	"fmt"
	"strings"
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

func TestDocsImageFallthroughShowcase(t *testing.T) {
	b := newBrowser(t)
	b.SetViewport(1280, 900)
	b.Visit("/docs/image-fallthrough/")

	b.WaitCount(`#content .content-body img[src*="fallthrough-diagram.svg"]`, 1)
	b.WaitCount(`#content a[href="#fallthrough-showcase"]`, 1)
	b.WaitCount(`#fallthrough-showcase`, 1)

	var diagram struct {
		Alt     string  `json:"alt"`
		Loaded  bool    `json:"loaded"`
		NatW    int     `json:"natW"`
		NatH    int     `json:"natH"`
		Right   float64 `json:"right"`
		InnerW  float64 `json:"innerW"`
	}
	b.Eval(`(() => {
		const img = document.querySelector('#content .content-body img[src*="fallthrough-diagram.svg"]');
		const r = img.getBoundingClientRect();
		return {
			alt: (img.getAttribute('alt') || '').trim(),
			loaded: Boolean(img.complete && img.naturalWidth > 0),
			natW: img.naturalWidth,
			natH: img.naturalHeight,
			right: r.right,
			innerW: window.innerWidth,
		};
	})()`, &diagram)
	if diagram.Alt == "" || !diagram.Loaded || diagram.NatW == 0 || diagram.NatH == 0 {
		t.Fatalf("unexpected fallthrough diagram state: %+v", diagram)
	}
	if diagram.Right > diagram.InnerW+0.5 {
		t.Fatalf("fallthrough diagram overflows desktop viewport: right=%v innerW=%v", diagram.Right, diagram.InnerW)
	}

	var cards []struct {
		Title  string `json:"title"`
		Src    string `json:"src"`
		Alt    string `json:"alt"`
		Loaded bool   `json:"loaded"`
		NatW   int    `json:"natW"`
		NatH   int    `json:"natH"`
	}
	b.Eval(`(() => {
		return Array.from(document.querySelectorAll('#fallthrough-showcase .items-column')).map(col => {
			const titleEl = col.querySelector('.items-title h3');
			const img = col.querySelector('img');
			return {
				title: titleEl ? titleEl.textContent.trim() : '',
				src: img ? (img.getAttribute('src') || '') : '',
				alt: img ? (img.getAttribute('alt') || '').trim() : '',
				loaded: Boolean(img && img.complete && img.naturalWidth > 0),
				natW: img ? img.naturalWidth : 0,
				natH: img ? img.naturalHeight : 0,
			};
		});
	})()`, &cards)

	wantTitles := []string{
		"1. Fragment Subdirectory",
		"2. Page Directory",
		"4. Inherited _global",
		"5. Global assets/images/",
		"6. Global static/images/",
		"Direct Root-Relative Path",
	}
	if len(cards) != len(wantTitles) {
		t.Fatalf("expected %d showcase cards, got %d: %+v", len(wantTitles), len(cards), cards)
	}
	for i, wantTitle := range wantTitles {
		c := cards[i]
		if c.Title != wantTitle {
			t.Errorf("card[%d] title = %q, want %q", i, c.Title, wantTitle)
		}
		if c.Alt == "" {
			t.Errorf("card[%d] (%s) missing alt text", i, c.Title)
		}
		if !c.Loaded {
			t.Errorf("card[%d] (%s) image failed to load (src=%q)", i, c.Title, c.Src)
		}
	}

	if !strings.HasSuffix(cards[0].Src, "/docs/image-fallthrough/fallthrough-showcase/fallthrough-fragment.svg") {
		t.Errorf("card[0] src = %q, want suffix /docs/image-fallthrough/fallthrough-showcase/fallthrough-fragment.svg", cards[0].Src)
	}
	if strings.HasSuffix(cards[0].Src, "/docs/image-fallthrough/fallthrough-fragment.svg") {
		t.Errorf("card[0] unexpectedly resolved to shadowed page-level decoy: %q", cards[0].Src)
	}
	if !strings.HasSuffix(cards[1].Src, "/docs/image-fallthrough/fallthrough-page.svg") {
		t.Errorf("card[1] src = %q, want suffix /docs/image-fallthrough/fallthrough-page.svg", cards[1].Src)
	}
	if !strings.HasSuffix(cards[2].Src, "/docs/_global/fallthrough-global.svg") {
		t.Errorf("card[2] src = %q, want suffix /docs/_global/fallthrough-global.svg", cards[2].Src)
	}
	if !strings.Contains(cards[3].Src, "/images/fallthrough-assets") || !strings.Contains(cards[3].Src, "_hu_") || !strings.HasSuffix(cards[3].Src, ".png") {
		t.Errorf("card[3] src = %q, want Hugo-resized /images/fallthrough-assets*_hu_*.png", cards[3].Src)
	}
	if cards[3].NatW != 300 || cards[3].NatH != 110 {
		t.Errorf("card[3] resized natural dimensions = %dx%d, want 300x110", cards[3].NatW, cards[3].NatH)
	}
	if !strings.HasSuffix(cards[4].Src, "/images/fallthrough-static.png") || strings.Contains(cards[4].Src, "_hu_") {
		t.Errorf("card[4] src = %q, want unresized /images/fallthrough-static.png", cards[4].Src)
	}
	if cards[4].NatW != 450 || cards[4].NatH != 250 {
		t.Errorf("card[4] unresized natural dimensions = %dx%d, want 450x250", cards[4].NatW, cards[4].NatH)
	}
	if !strings.HasSuffix(cards[5].Src, "/images/fallthrough-rootrel.svg") || strings.Contains(cards[5].Src, "_hu_") {
		t.Errorf("card[5] src = %q, want direct /images/fallthrough-rootrel.svg", cards[5].Src)
	}

	var contrastResults []struct {
		Label string  `json:"label"`
		Ratio float64 `json:"ratio"`
	}
	b.Eval(`(() => {`+contrastHelpersJS+`
		const out = [];
		const check = (label, sel) => {
			for (const el of document.querySelectorAll(sel)) {
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
				out.push({ label, ratio: Math.round(ratio(fg, bg) * 100) / 100 });
			}
		};
		check('title', '#fallthrough-showcase .title h2');
		check('subtitle', '#fallthrough-showcase .subtitle');
		check('card-title', '#fallthrough-showcase .items-title h3');
		check('card-body', '#fallthrough-showcase .items-description p');
		check('card-code', '#fallthrough-showcase .items-description code');
		return out;
	})()`, &contrastResults)
	if len(contrastResults) == 0 {
		t.Fatal("expected contrast checks inside #fallthrough-showcase, got none")
	}
	for _, r := range contrastResults {
		if r.Ratio < 4.5 {
			t.Errorf("#fallthrough-showcase %s contrast ratio = %.2f (want >= 4.50)", r.Label, r.Ratio)
		}
	}

	for _, vp := range [][2]int{{1280, 900}, {375, 667}} {
		b.SetViewport(vp[0], vp[1])
		var ov struct {
			ScrollW int     `json:"scrollW"`
			InnerW  int     `json:"innerW"`
			DiagR   float64 `json:"diagR"`
		}
		b.Eval(`(() => {
			const img = document.querySelector('#content .content-body img[src*="fallthrough-diagram.svg"]');
			return {
				scrollW: document.documentElement.scrollWidth,
				innerW: window.innerWidth,
				diagR: img ? img.getBoundingClientRect().right : 0,
			};
		})()`, &ov)
		if ov.ScrollW > ov.InnerW {
			t.Errorf("viewport %dx%d horizontal overflow: scrollWidth=%d > innerWidth=%d", vp[0], vp[1], ov.ScrollW, ov.InnerW)
		}
		if ov.DiagR > float64(ov.InnerW)+0.5 {
			t.Errorf("viewport %dx%d diagram overflow: right=%.1f > innerWidth=%d", vp[0], vp[1], ov.DiagR, ov.InnerW)
		}
	}
}
