package e2e

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func makeSolidPNG(t *testing.T, w, h int, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode %dx%d PNG: %v", w, h, err)
	}
	return buf.String()
}

func TestPortfolioForegroundImageContainment(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"static/images/wide-logo.png":  makeSolidPNG(t, 1400, 209, color.RGBA{0x11, 0x22, 0x33, 0xff}),
		"static/images/std-logo.png":   makeSolidPNG(t, 350, 190, color.RGBA{0x22, 0x44, 0x66, 0xff}),
		"static/images/small-logo.png": makeSolidPNG(t, 200, 80, color.RGBA{0x33, 0x66, 0x99, 0xff}),
		"static/images/tall-logo.png":  makeSolidPNG(t, 120, 360, color.RGBA{0x44, 0x88, 0xaa, 0xff}),
		"static/images/photo-bg.png":   makeSolidPNG(t, 640, 480, color.RGBA{0x55, 0x77, 0x44, 0xff}),
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md":  "+++\nfragment = \"portfolio\"\nweight = 10\nheight = \"190px\"\ntitle = \"Logos\"\n+++\n",
		"content/_index/portfolio/wide.md": "+++\nweight = 10\ntitle = \"Wide\"\n[asset]\n  image = \"wide-logo.png\"\n+++\n",
		"content/_index/portfolio/std.md":  "+++\nweight = 20\ntitle = \"Std\"\n[asset]\n  image = \"std-logo.png\"\n+++\n",
		"content/_index/portfolio/small.md": "+++\nweight = 30\ntitle = \"Small\"\n[asset]\n  image = \"small-logo.png\"\n+++\n",
		"content/_index/portfolio/tall.md": "+++\nweight = 40\ntitle = \"Tall\"\n[asset]\n  image = \"tall-logo.png\"\n+++\n",
		"content/_index/portfolio/bg.md": "+++\nweight = 50\ntitle = \"BgPhoto\"\n[background_asset]\n  image = \"photo-bg.png\"\n+++\n",
		"content/_index/portfolio/cover.md": "+++\nweight = 60\ntitle = \"CoverOptIn\"\nimage_fit = \"cover\"\n[asset]\n  image = \"photo-bg.png\"\n+++\n",
	}, "")

	viewports := []struct {
		name string
		w, h int
	}{
		{"desktop", 1280, 800},
		{"tablet", 768, 1024},
		{"mobile", 375, 667},
	}

	type imgMetrics struct {
		Title         string  `json:"title"`
		ObjectFit     string  `json:"objectFit"`
		Width         float64 `json:"width"`
		Height        float64 `json:"height"`
		NaturalWidth  float64 `json:"naturalWidth"`
		NaturalHeight float64 `json:"naturalHeight"`
		CardWidth     float64 `json:"cardWidth"`
		CardHeight    float64 `json:"cardHeight"`
	}

	t.Run("synthetic", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		for _, vp := range viewports {
			t.Run(vp.name, func(t *testing.T) {
				b.SetViewport(vp.w, vp.h)
				b.Visit("/")
				b.WaitCount(".portfolio-item", 6)
				b.WaitUntil("all portfolio images loaded", 5*time.Second, func() (bool, string) {
					var ready bool
					b.Eval(`(() => {
						const imgs = Array.from(document.querySelectorAll('.portfolio-item img'));
						return imgs.length === 6 && imgs.every((img) => img.complete && img.naturalWidth > 0);
					})()`, &ready)
					return ready, "images still loading"
				})

				var metrics []imgMetrics
				b.Eval(`Array.from(document.querySelectorAll('.portfolio-item')).map((card) => {
					const img = card.querySelector('img');
					const r = img.getBoundingClientRect();
					return {
						title: (card.querySelector('.title')?.textContent || '').trim(),
						objectFit: getComputedStyle(img).objectFit,
						width: r.width,
						height: r.height,
						naturalWidth: img.naturalWidth,
						naturalHeight: img.naturalHeight,
						cardWidth: card.clientWidth,
						cardHeight: card.clientHeight,
					};
				})`, &metrics)

				if len(metrics) != 6 {
					t.Fatalf("expected 6 portfolio image metrics, got %d", len(metrics))
				}

				for _, m := range metrics {
					switch m.Title {
					case "Wide", "Std", "Small", "Tall":
						if m.ObjectFit != "contain" {
							t.Errorf("%s at %s: objectFit = %q, want contain", m.Title, vp.name, m.ObjectFit)
						}
						if m.Width > m.CardWidth+1 || m.Height > m.CardHeight+1 {
							t.Errorf("%s at %s: image %.1fx%.1f overflows card %.1fx%.1f", m.Title, vp.name, m.Width, m.Height, m.CardWidth, m.CardHeight)
						}
						natRatio := m.NaturalWidth / m.NaturalHeight
						renRatio := m.Width / m.Height
						if math.Abs(renRatio-natRatio) >= 0.05 {
							t.Errorf("%s at %s: aspect ratio distorted: rendered=%.3f natural=%.3f (%.1fx%.1f vs %.0fx%.0f)",
								m.Title, vp.name, renRatio, natRatio, m.Width, m.Height, m.NaturalWidth, m.NaturalHeight)
						}
						if m.Title == "Small" && (m.Width > 201 || m.Height > 81) {
							t.Errorf("Small logo upscaled at %s: %.1fx%.1f (natural 200x80)", vp.name, m.Width, m.Height)
						}
					case "BgPhoto", "CoverOptIn":
						if m.ObjectFit != "cover" {
							t.Errorf("%s at %s: objectFit = %q, want cover", m.Title, vp.name, m.ObjectFit)
						}
						if math.Abs(m.Width-m.CardWidth) > 2 || math.Abs(m.Height-m.CardHeight) > 2 {
							t.Errorf("%s at %s: cover image %.1fx%.1f does not fill card %.1fx%.1f",
								m.Title, vp.name, m.Width, m.Height, m.CardWidth, m.CardHeight)
						}
					default:
						t.Errorf("unexpected portfolio item %q", m.Title)
					}
				}
			})
		}
	})

	// Verify exampleSite /fragments/portfolio/ images load with non-zero rects on desktop and mobile.
	t.Run("exampleSite", func(t *testing.T) {
		ex := newBrowser(t)
		for _, vp := range []struct {
			name string
			w, h int
		}{
			{"desktop", 1280, 800},
			{"mobile", 375, 667},
		} {
			t.Run(vp.name, func(t *testing.T) {
				ex.SetViewport(vp.w, vp.h)
				ex.Visit("/fragments/portfolio/")
				ex.WaitUntil("exampleSite portfolio images loaded", 5*time.Second, func() (bool, string) {
					var ok bool
					ex.Eval(`(() => {
						const imgs = Array.from(document.querySelectorAll('.portfolio-image, .portfolio-background'));
						return imgs.length > 0 && imgs.every((img) => img.complete && img.naturalWidth > 0);
					})()`, &ok)
					return ok, "exampleSite portfolio images not loaded"
				})
				var bad []string
				ex.Eval(`Array.from(document.querySelectorAll('.portfolio-image, .portfolio-background')).flatMap((img) => {
					const r = img.getBoundingClientRect();
					return (img.naturalWidth > 0 && r.width > 0 && r.height > 0) ? [] : [img.src + ' (' + r.width + 'x' + r.height + ')'];
				})`, &bad)
				if len(bad) > 0 {
					t.Fatalf("%s invalid portfolio images: %s", vp.name, fmt.Sprint(bad))
				}
			})
		}
	})
}

func TestPortfolioBadgeWrappingAndIconClearance(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"static/images/card.png":       makeSolidPNG(t, 640, 480, color.RGBA{0x22, 0x44, 0x66, 0xff}),
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md":  "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"Cards\"\n+++\n",
		"content/_index/portfolio/img.md": "+++\nweight = 10\ntitle = \"Image Card\"\nsubtitle = \"Three badges\"\n" +
			"[background_asset]\n  image = \"card.png\"\n" +
			"[[labels]]\n  title = \"Infrastructure\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Kubernetes\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Consulting\"\n  icon = \"fas fa-tag\"\n+++\n",
		"content/_index/portfolio/icon_desc.md": "+++\nweight = 20\ntitle = \"Icon Desc\"\nsubtitle = \"Four badges\"\n" +
			"[asset]\n  icon = \"fas fa-cubes\"\n" +
			"[[labels]]\n  title = \"Infrastructure\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Kubernetes\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Consulting\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Research\"\n  icon = \"fas fa-tag\"\n+++\n",
		"content/_index/portfolio/icon_only.md": "+++\nweight = 30\n" +
			"[asset]\n  icon = \"fas fa-cubes\"\n" +
			"[[labels]]\n  title = \"Infrastructure\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Kubernetes\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Consulting\"\n  icon = \"fas fa-tag\"\n" +
			"[[labels]]\n  title = \"Research\"\n  icon = \"fas fa-tag\"\n+++\n",
	}, "")

	b := testkit.NewSession(t, sharedDriver, srv)
	for _, vp := range []struct {
		name string
		w, h int
	}{
		{"lg_1024", 1024, 768},
		{"mobile_375", 375, 812},
	} {
		t.Run(vp.name, func(t *testing.T) {
			b.SetViewport(vp.w, vp.h)
			b.Visit("/")
			b.WaitCount(".portfolio-item", 3)

			type badgeRect struct {
				Left   float64 `json:"left"`
				Right  float64 `json:"right"`
				Top    float64 `json:"top"`
				Width  float64 `json:"width"`
				Text   string  `json:"text"`
			}
			type cardMetrics struct {
				Index           int         `json:"index"`
				HasIcon         bool        `json:"hasIcon"`
				HasDesc         bool        `json:"hasDesc"`
				CardLeft        float64     `json:"cardLeft"`
				CardRight       float64     `json:"cardRight"`
				BadgeBottom     float64     `json:"badgeBottom"`
				IconTop         float64     `json:"iconTop"`
				IconBottom      float64     `json:"iconBottom"`
				DescTop         float64     `json:"descTop"`
				Badges          []badgeRect `json:"badges"`
			}
			var cards []cardMetrics
			b.Eval(`Array.from(document.querySelectorAll('.portfolio-item')).map((card, index) => {
				const cr = card.getBoundingClientRect();
				const bc = card.querySelector('.badge-container');
				const bcr = bc ? bc.getBoundingClientRect() : null;
				const icon = card.querySelector('.portfolio-icon');
				const ir = icon ? icon.getBoundingClientRect() : null;
				const desc = card.querySelector('.description-container');
				const dr = desc ? desc.getBoundingClientRect() : null;
				return {
					index,
					hasIcon: !!icon,
					hasDesc: !!desc,
					cardLeft: cr.left,
					cardRight: cr.right,
					badgeBottom: bcr ? bcr.bottom : 0,
					iconTop: ir ? ir.top : 0,
					iconBottom: ir ? ir.bottom : 0,
					descTop: dr ? dr.top : 0,
					badges: Array.from(card.querySelectorAll('.badge')).map((bd) => {
						const r = bd.getBoundingClientRect();
						return { left: r.left, right: r.right, top: r.top, width: r.width, text: bd.textContent.trim() };
					}),
				};
			})`, &cards)

			if len(cards) != 3 {
				t.Fatalf("expected 3 portfolio cards, got %d", len(cards))
			}

			sawWrap := false
			for _, c := range cards {
				rows := map[int]bool{}
				for _, bd := range c.Badges {
					if bd.Width <= 0 {
						t.Errorf("%s card %d badge %q has zero width", vp.name, c.Index, bd.Text)
					}
					if bd.Left < c.CardLeft-1 || bd.Right > c.CardRight+1 {
						t.Errorf("%s card %d badge %q clips card horizontally: badge=[%.1f, %.1f] card=[%.1f, %.1f]",
							vp.name, c.Index, bd.Text, bd.Left, bd.Right, c.CardLeft, c.CardRight)
					}
					rows[int(math.Round(bd.Top))] = true
				}
				if len(rows) >= 2 {
					sawWrap = true
				}
				if c.HasIcon {
					if c.IconTop < c.BadgeBottom-0.5 {
						t.Errorf("%s card %d icon overlaps wrapped badges: iconTop=%.1f badgeBottom=%.1f",
							vp.name, c.Index, c.IconTop, c.BadgeBottom)
					}
					if c.HasDesc && c.IconBottom > c.DescTop+0.5 {
						t.Errorf("%s card %d icon overlaps description: iconBottom=%.1f descTop=%.1f",
							vp.name, c.Index, c.IconBottom, c.DescTop)
					}
				}
			}
			if !sawWrap {
				t.Fatalf("%s: expected at least one card to wrap badges onto 2+ rows, got %+v", vp.name, cards)
			}
		})
	}
}

func TestPortfolioBadgeWrappingAndImageClearance(t *testing.T) {
	const labelsTOML = "[[labels]]\n  title = \"Infrastructure\"\n  icon = \"fas fa-tag\"\n" +
		"[[labels]]\n  title = \"Kubernetes\"\n  icon = \"fas fa-tag\"\n" +
		"[[labels]]\n  title = \"Consulting\"\n  icon = \"fas fa-tag\"\n"
	const sizedSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="120" height="120" viewBox="0 0 120 120"><rect width="120" height="120" fill="#1d4ed8"/></svg>`
	const viewboxSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="48" fill="#0f766e"/></svg>`

	files := map[string]string{
		"static/images/card.png":         makeSolidPNG(t, 640, 480, color.RGBA{0x22, 0x44, 0x66, 0xff}),
		"static/images/logo-sized.svg":   sizedSVG,
		"static/images/logo-viewbox.svg": viewboxSVG,
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/auto.md":         "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"Auto\"\n+++\n",
		"content/_index/fixed.md":        "+++\nfragment = \"portfolio\"\nweight = 20\ntitle = \"Fixed\"\nheight = \"220px\"\n+++\n",
	}

	type cardSpec struct {
		file, kind, front string
	}
	specs := []cardSpec{
		{"1_sized.md", "fg_sized", "weight = 10\n[asset]\n  image = \"logo-sized.svg\"\n" + labelsTOML},
		{"2_viewbox.md", "fg_viewbox", "weight = 20\ntitle = \"ViewBox\"\nsubtitle = \"SVG\"\n[asset]\n  image = \"logo-viewbox.svg\"\n" + labelsTOML},
		{"3_linked.md", "fg_linked", "weight = 30\ntitle = \"Linked\"\nsubtitle = \"Logo\"\nitem_url = \"#project\"\n[asset]\n  image = \"logo-sized.svg\"\n" + labelsTOML},
		{"4_bg_logo.md", "bg_logo", "weight = 40\ntitle = \"BgLogo\"\nsubtitle = \"Sub\"\n[background_asset]\n  image = \"card.png\"\n[asset]\n  image = \"logo-sized.svg\"\n" + labelsTOML},
		{"5_bg_icon.md", "bg_icon", "weight = 50\n[background_asset]\n  image = \"card.png\"\n[asset]\n  icon = \"fas fa-cubes\"\n" + labelsTOML},
		{"6_cover.md", "cover", "weight = 60\nimage_fit = \"cover\"\n[asset]\n  image = \"card.png\"\n" + labelsTOML},
		{"7_bg_only.md", "bg_only", "weight = 70\n[background_asset]\n  image = \"card.png\"\n" + labelsTOML},
	}
	for _, sec := range []string{"auto", "fixed"} {
		for _, sp := range specs {
			files["content/_index/"+sec+"/"+sp.file] = "+++\n" + sp.front + "+++\n"
		}
	}

	srv := buildAndServeE2ESite(t, "", files, "")
	b := testkit.NewSession(t, sharedDriver, srv)

	for _, vp := range []struct {
		name      string
		w, h      int
		wantWrap  bool
	}{
		{"desktop_1440", 1440, 900, false},
		{"laptop_1024", 1024, 768, true},
		{"mobile_375", 375, 812, true},
	} {
		t.Run(vp.name, func(t *testing.T) {
			b.SetViewport(vp.w, vp.h)
			b.Visit("/")
			b.WaitCount("#auto .portfolio-item", len(specs))
			b.WaitCount("#fixed .portfolio-item", len(specs))
			b.WaitUntil("all portfolio images loaded", 5*time.Second, func() (bool, string) {
				var ok bool
				b.Eval(`(() => {
					const imgs = Array.from(document.querySelectorAll('.portfolio-item img'));
					return imgs.length > 0 && imgs.every((img) => img.complete && img.naturalWidth > 0);
				})()`, &ok)
				return ok, "images still loading"
			})

			for _, sec := range []string{"auto", "fixed"} {
				type badgeRect struct {
					Left  float64 `json:"left"`
					Right float64 `json:"right"`
					Top   float64 `json:"top"`
					Width float64 `json:"width"`
					Text  string  `json:"text"`
				}
				type rect struct {
					Left   float64 `json:"left"`
					Right  float64 `json:"right"`
					Top    float64 `json:"top"`
					Bottom float64 `json:"bottom"`
					Width  float64 `json:"width"`
					Height float64 `json:"height"`
				}
				type cardMetrics struct {
					Card       rect        `json:"card"`
					BadgeTop   float64     `json:"badgeTop"`
					BadgeBot   float64     `json:"badgeBottom"`
					HasDesc    bool        `json:"hasDesc"`
					DescTop    float64     `json:"descTop"`
					HasFgImg   bool        `json:"hasFgImg"`
					FgImg      rect        `json:"fgImg"`
					FgNatW     float64     `json:"fgNatW"`
					FgNatH     float64     `json:"fgNatH"`
					HasFgIcon  bool        `json:"hasFgIcon"`
					FgIcon     rect        `json:"fgIcon"`
					HasBg      bool        `json:"hasBg"`
					Bg         rect        `json:"bg"`
					Badges     []badgeRect `json:"badges"`
				}
				var cards []cardMetrics
				b.Eval(fmt.Sprintf(`Array.from(document.querySelectorAll('#%s .portfolio-item')).map((card) => {
					const toRect = (el) => {
						if (!el) return { left: 0, right: 0, top: 0, bottom: 0, width: 0, height: 0 };
						const r = el.getBoundingClientRect();
						return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width, height: r.height };
					};
					const bc = card.querySelector('.badge-container');
					const bcr = toRect(bc);
					const desc = card.querySelector('.description-container');
					const fgImg = card.querySelector('.portfolio-image');
					const fgIcon = card.querySelector('.portfolio-icon');
					const bg = card.querySelector('.portfolio-background');
					return {
						card: toRect(card),
						badgeTop: bcr.top,
						badgeBottom: bcr.bottom,
						hasDesc: !!desc,
						descTop: desc ? desc.getBoundingClientRect().top : 0,
						hasFgImg: !!fgImg,
						fgImg: toRect(fgImg),
						fgNatW: fgImg ? fgImg.naturalWidth : 0,
						fgNatH: fgImg ? fgImg.naturalHeight : 0,
						hasFgIcon: !!fgIcon,
						fgIcon: toRect(fgIcon),
						hasBg: !!bg,
						bg: toRect(bg),
						badges: Array.from(card.querySelectorAll('.badge')).map((bd) => {
							const r = bd.getBoundingClientRect();
							return { left: r.left, right: r.right, top: r.top, width: r.width, text: bd.textContent.trim() };
						}),
					};
				})`, sec), &cards)

				if len(cards) != len(specs) {
					t.Fatalf("%s/%s: got %d cards, want %d", vp.name, sec, len(cards), len(specs))
				}

				for i, c := range cards {
					sp := specs[i]
					rows := map[int]bool{}
					for _, bd := range c.Badges {
						if bd.Width <= 0 {
							t.Errorf("%s/%s/%s: badge %q has zero width", vp.name, sec, sp.kind, bd.Text)
						}
						if bd.Left < c.Card.Left-1 || bd.Right > c.Card.Right+1 {
							t.Errorf("%s/%s/%s: badge %q clips horizontally: badge=[%.1f, %.1f] card=[%.1f, %.1f]",
								vp.name, sec, sp.kind, bd.Text, bd.Left, bd.Right, c.Card.Left, c.Card.Right)
						}
						rows[int(math.Round(bd.Top))] = true
					}
					if vp.wantWrap && len(rows) < 2 {
						t.Errorf("%s/%s/%s: expected 2+ badge rows, got %d", vp.name, sec, sp.kind, len(rows))
					}
					if !vp.wantWrap && len(rows) != 1 {
						t.Errorf("%s/%s/%s: expected 1 badge row on 1440px, got %d", vp.name, sec, sp.kind, len(rows))
					}

					if c.HasBg {
						if math.Abs(c.Bg.Width-c.Card.Width) > 2 || math.Abs(c.Bg.Height-c.Card.Height) > 2 {
							t.Errorf("%s/%s/%s: background %.1fx%.1f does not fill card %.1fx%.1f",
								vp.name, sec, sp.kind, c.Bg.Width, c.Bg.Height, c.Card.Width, c.Card.Height)
						}
						if c.BadgeTop-c.Card.Top > 10 {
							t.Errorf("%s/%s/%s: badge container not pinned near top: badgeTop=%.1f cardTop=%.1f",
								vp.name, sec, sp.kind, c.BadgeTop, c.Card.Top)
						}
					}

					switch sp.kind {
					case "cover":
						if math.Abs(c.FgImg.Width-c.Card.Width) > 2 || math.Abs(c.FgImg.Height-c.Card.Height) > 2 {
							t.Errorf("%s/%s/%s: cover image %.1fx%.1f does not fill card %.1fx%.1f",
								vp.name, sec, sp.kind, c.FgImg.Width, c.FgImg.Height, c.Card.Width, c.Card.Height)
						}
					case "bg_only":
						// Background fill and badge bounds already checked above.
					case "bg_icon":
						if c.FgIcon.Width <= 0 || c.FgIcon.Height <= 0 {
							t.Errorf("%s/%s/%s: icon has zero dimensions: %+v", vp.name, sec, sp.kind, c.FgIcon)
						}
						if c.FgIcon.Top < c.BadgeBot-0.5 {
							t.Errorf("%s/%s/%s: icon overlaps badges: iconTop=%.1f badgeBottom=%.1f",
								vp.name, sec, sp.kind, c.FgIcon.Top, c.BadgeBot)
						}
						if c.FgIcon.Left < c.Card.Left-1 || c.FgIcon.Right > c.Card.Right+1 || c.FgIcon.Bottom > c.Card.Bottom+1 {
							t.Errorf("%s/%s/%s: icon overflows card: icon=%+v card=%+v",
								vp.name, sec, sp.kind, c.FgIcon, c.Card)
						}
					default:
						if c.FgImg.Width <= 0 || c.FgImg.Height <= 0 {
							t.Errorf("%s/%s/%s: foreground image has zero dimensions: %+v", vp.name, sec, sp.kind, c.FgImg)
						}
						if sec == "auto" && sp.kind == "fg_viewbox" && c.FgImg.Height < 60 {
							t.Errorf("%s/%s/%s: viewBox-only SVG collapsed: height=%.1f", vp.name, sec, sp.kind, c.FgImg.Height)
						}
						if c.FgImg.Top < c.BadgeBot-0.5 {
							t.Errorf("%s/%s/%s: foreground image overlaps badges: imgTop=%.1f badgeBottom=%.1f",
								vp.name, sec, sp.kind, c.FgImg.Top, c.BadgeBot)
						}
						if c.HasDesc && c.FgImg.Bottom > c.DescTop+0.5 {
							t.Errorf("%s/%s/%s: foreground image overlaps description: imgBottom=%.1f descTop=%.1f",
								vp.name, sec, sp.kind, c.FgImg.Bottom, c.DescTop)
						}
						if c.FgImg.Left < c.Card.Left-1 || c.FgImg.Right > c.Card.Right+1 || c.FgImg.Bottom > c.Card.Bottom+1 {
							t.Errorf("%s/%s/%s: foreground image overflows card: img=%+v card=%+v",
								vp.name, sec, sp.kind, c.FgImg, c.Card)
						}
						if c.FgNatW > 0 && c.FgNatH > 0 && c.FgImg.Height > 0 {
							natRatio := c.FgNatW / c.FgNatH
							renRatio := c.FgImg.Width / c.FgImg.Height
							if math.Abs(renRatio-natRatio) >= 0.05 {
								t.Errorf("%s/%s/%s: aspect ratio distorted: rendered=%.3f natural=%.3f (%.1fx%.1f vs %.0fx%.0f)",
									vp.name, sec, sp.kind, renRatio, natRatio, c.FgImg.Width, c.FgImg.Height, c.FgNatW, c.FgNatH)
							}
						}
					}
				}
			}
		})
	}
}
