package e2e

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestMarkdownTablesStylingResponsiveAndMobileHiding(t *testing.T) {
	b := newBrowser(t)

	// Content fragment Markdown table, code example escaping, and responsive mobile hiding
	b.Visit("/fragments/content/")
	b.WaitCount("#content-table table.table.table-bordered", 1)

	var desktop struct {
		OverflowX    string  `json:"overflowX"`
		PadTop       float64 `json:"padTop"`
		Th3Display   string  `json:"th3Display"`
		Th4Display   string  `json:"th4Display"`
		Td3Display   string  `json:"td3Display"`
		Td4Display   string  `json:"td4Display"`
		CodeText     string  `json:"codeText"`
		CodeBtnCount int     `json:"codeBtnCount"`
	}
	b.Eval(`(() => {
		const wrap = document.querySelector('#content-table .table-responsive');
		const table = wrap.querySelector('table.table.table-bordered');
		const th1 = table.querySelector('thead th:nth-child(1)');
		const th3 = table.querySelector('thead th:nth-child(3)');
		const th4 = table.querySelector('thead th:nth-child(4)');
		const td3 = table.querySelector('tbody tr:first-child td:nth-child(3)');
		const td4 = table.querySelector('tbody tr:first-child td:nth-child(4)');
		const codeEl = document.querySelector('#code-content-table details code');
		return {
			overflowX: getComputedStyle(wrap).overflowX,
			padTop: parseFloat(getComputedStyle(th1).paddingTop),
			th3Display: getComputedStyle(th3).display,
			th4Display: getComputedStyle(th4).display,
			td3Display: getComputedStyle(td3).display,
			td4Display: getComputedStyle(td4).display,
			codeText: codeEl ? codeEl.textContent : '',
			codeBtnCount: codeEl ? codeEl.querySelectorAll('a.btn').length : -1,
		};
	})()`, &desktop)
	if desktop.OverflowX != "auto" || desktop.PadTop <= 0 ||
		desktop.Th3Display != "table-cell" || desktop.Th4Display != "table-cell" ||
		desktop.Td3Display != "table-cell" || desktop.Td4Display != "table-cell" ||
		!strings.Contains(desktop.CodeText, "{{< button") || desktop.CodeBtnCount != 0 {
		t.Fatalf("unexpected desktop markdown table state: %+v", desktop)
	}

	b.SetViewport(375, 812)
	var mobile struct {
		Th1 string `json:"th1"`
		Th2 string `json:"th2"`
		Th3 string `json:"th3"`
		Th4 string `json:"th4"`
		Td1 string `json:"td1"`
		Td3 string `json:"td3"`
		Td4 string `json:"td4"`
	}
	b.Eval(`(() => {
		const table = document.querySelector('#content-table table');
		return {
			th1: getComputedStyle(table.querySelector('thead th:nth-child(1)')).display,
			th2: getComputedStyle(table.querySelector('thead th:nth-child(2)')).display,
			th3: getComputedStyle(table.querySelector('thead th:nth-child(3)')).display,
			th4: getComputedStyle(table.querySelector('thead th:nth-child(4)')).display,
			td1: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(1)')).display,
			td3: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(3)')).display,
			td4: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(4)')).display,
		};
	})()`, &mobile)
	if mobile.Th1 != "table-cell" || mobile.Th2 != "table-cell" || mobile.Td1 != "table-cell" ||
		mobile.Th3 != "none" || mobile.Th4 != "none" || mobile.Td3 != "none" || mobile.Td4 != "none" {
		t.Fatalf("unexpected mobile markdown table state: %+v", mobile)
	}

	// Item fragment Markdown table
	b.SetViewport(1280, 900)
	b.Visit("/fragments/item/")
	b.WaitCount("#item_image-table-left .table-responsive > table.table.table-bordered", 1)
	var itemCode struct {
		Text     string `json:"text"`
		BtnCount int    `json:"btnCount"`
	}
	b.Eval(`(() => {
		const codeEl = document.querySelector('#code-item_image-table-left details code');
		return {
			text: codeEl ? codeEl.textContent : '',
			btnCount: codeEl ? codeEl.querySelectorAll('a.btn').length : -1,
		};
	})()`, &itemCode)
	if !strings.Contains(itemCode.Text, "{{< button") || itemCode.BtnCount != 0 {
		t.Fatalf("unexpected item code example: %+v", itemCode)
	}

	// Dark background contrast on content and item Markdown tables
	b.Visit("/dev/colors/dev-content/")
	b.WaitCSS("#content-table-dark table", "color", "rgb(255, 255, 255)")

	b.Visit("/dev/colors/dev-item/")
	b.WaitCSS("#item_image-table-left-dark table", "color", "rgb(255, 255, 255)")

	// Deprecated table fragment still renders with warning notice and mobile column hiding
	b.Visit("/fragments/table/")
	b.WaitCount("#table table.table.table-bordered", 1)
	b.WaitTextContains(".alert.alert-warning", "Deprecated")

	b.SetViewport(375, 812)
	var tblMob struct {
		HiddenCount int  `json:"hiddenCount"`
		AllHidden   bool `json:"allHidden"`
		VisibleOK   bool `json:"visibleOK"`
	}
	b.Eval(`(() => {
		const hidden = Array.from(document.querySelectorAll('#table th.hide-on-mobile, #table td.hide-on-mobile'));
		const visible = Array.from(document.querySelectorAll('#table th:not(.hide-on-mobile), #table td:not(.hide-on-mobile)'));
		return {
			hiddenCount: hidden.length,
			allHidden: hidden.every(el => getComputedStyle(el).display === 'none'),
			visibleOK: visible.length > 0 && visible.every(el => getComputedStyle(el).display === 'table-cell'),
		};
	})()`, &tblMob)
	if tblMob.HiddenCount == 0 || !tblMob.AllHidden || !tblMob.VisibleOK {
		t.Fatalf("unexpected #table mobile hiding state: %+v", tblMob)
	}

	b.SetViewport(1280, 900)
	b.Visit("/fragments/content/")
	var imgState struct {
		MaxWidth  string  `json:"maxWidth"`
		ImgWidth  float64 `json:"imgWidth"`
		BodyWidth float64 `json:"bodyWidth"`
	}
	b.Eval(`(() => {
		const body = document.querySelector('article .content');
		const img = document.createElement('img');
		img.style.width = '5000px';
		body.appendChild(img);
		const res = {
			maxWidth: getComputedStyle(img).maxWidth,
			imgWidth: img.getBoundingClientRect().width,
			bodyWidth: body.getBoundingClientRect().width,
		};
		img.remove();
		return res;
	})()`, &imgState)
	if imgState.MaxWidth != "100%" || imgState.ImgWidth <= 0 || imgState.ImgWidth > imgState.BodyWidth+0.5 {
		t.Fatalf("article .content img max-width/containment check failed: %+v", imgState)
	}
}

func TestMarkdownImagesConstrainedAcrossFragmentsAndModals(t *testing.T) {
	widePNG := makeSolidPNG(t, 800, 400, color.RGBA{0x22, 0x55, 0x88, 0xff})
	logoPNG := makeSolidPNG(t, 120, 60, color.RGBA{0x88, 0x33, 0x22, 0xff})

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"static/images/wide.png": widePNG,
		"static/images/logo.png": logoPNG,
		"content/_index.md":      "+++\ntitle = \"Img Containment\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/nav.md": "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  image = \"logo.png\"\n  text = \"Logo\"\n+++\n",
		"content/_index/list.md": "+++\nfragment = \"list\"\nweight = 10\nsection = \"posts\"\nlayout = \"tiles\"\n+++\n",
		"content/_index/item.md": "+++\nfragment = \"item\"\nweight = 20\ntitle = \"Item\"\n+++\n![Wide](/images/wide.png)\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 30\ntitle = \"Content\"\n[sidebar]\n  align = \"left\"\n  title = \"Side\"\n  content = \"![Wide](/images/wide.png)\"\n+++\n<img src=\"/images/wide.png\" width=\"800\" height=\"400\" alt=\"Sized\">\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 40\ntitle = \"Portfolio\"\n+++\n",
		"content/_index/portfolio/p1.md": "+++\nweight = 10\ntitle = \"Modal Card\"\n+++\n![Wide](/images/wide.png)\n",
		"content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1/index.md": "+++\ntitle = \"Post One\"\ndate = \"2026-01-02\"\n+++\n",
		"content/posts/p1/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n![Wide](/images/wide.png)\n\n<!--more-->\n\nRest.\n",
		"content/posts/p2/index.md": "+++\ntitle = \"Post Two\"\ndate = \"2026-01-01\"\n+++\n",
		"content/posts/p2/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n![Wide](/images/wide.png)\n\n<!--more-->\n\nRest.\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

	for _, vp := range []struct {
		name string
		w, h int
	}{
		{"desktop", 1280, 900},
		{"mobile", 375, 667},
	} {
		t.Run(vp.name, func(t *testing.T) {
			b := testkit.NewSession(t, sharedDriver, srv)
			b.SetViewport(vp.w, vp.h)
			b.Visit("/")
			b.WaitCount("#list article.card img", 2)
			b.WaitUntil("images loaded", 5*time.Second, func() (bool, string) {
				var info struct {
					OK   bool     `json:"ok"`
					Imgs []string `json:"imgs"`
				}
				b.Eval(`(() => {
					const imgs = Array.from(document.querySelectorAll('img[src]'));
					return {
						ok: imgs.length > 0 && imgs.every((img) => img.complete && img.naturalWidth > 0),
						imgs: imgs.map((img) => img.getAttribute('src') + ' c=' + img.complete + ' w=' + img.naturalWidth),
					};
				})()`, &info)
				return info.OK, strings.Join(info.Imgs, ", ")
			})

			var st struct {
				ScrollWidth int     `json:"scrollWidth"`
				InnerWidth  int     `json:"innerWidth"`
				NavLogoH    float64 `json:"navLogoH"`
				SizedRatio  float64 `json:"sizedRatio"`
				Errors      []string `json:"errors"`
			}
			b.Eval(`(() => {
				const errors = [];
				const check = (sel, containerSel) => {
					const imgs = document.querySelectorAll(sel);
					if (!imgs.length) {
						errors.push(sel + ': missing');
						return;
					}
					imgs.forEach((img) => {
						const mw = getComputedStyle(img).maxWidth;
						if (mw !== '100%') errors.push(sel + ': maxWidth=' + mw);
						const box = containerSel ? img.closest(containerSel) : img.parentElement;
						if (box && img.getBoundingClientRect().right > box.getBoundingClientRect().right + 0.5) {
							errors.push(sel + ': overflows ' + containerSel + ' (' + img.getBoundingClientRect().right.toFixed(1) + ' > ' + box.getBoundingClientRect().right.toFixed(1) + ')');
						}
					});
				};
				check('#list article.card img', 'article.card');
				check('#item img', '#item');
				check('#content .content-sidebar img', '.content-sidebar');
				check('#content article img[width][height]', 'article');

				const navLogo = document.querySelector('nav.navbar .navbar-brand img');
				const sized = document.querySelector('#content article img[width][height]');
				const sr = sized.getBoundingClientRect();
				return {
					scrollWidth: document.documentElement.scrollWidth,
					innerWidth: window.innerWidth,
					navLogoH: navLogo ? navLogo.getBoundingClientRect().height : 0,
					sizedRatio: sr.height > 0 ? sr.width / sr.height : 0,
					errors,
				};
			})()`, &st)

			if len(st.Errors) > 0 {
				t.Fatalf("%s image containment errors: %v", vp.name, st.Errors)
			}
			if st.ScrollWidth > st.InnerWidth {
				t.Fatalf("%s horizontal overflow: scrollWidth=%d innerWidth=%d", vp.name, st.ScrollWidth, st.InnerWidth)
			}
			if math.Abs(st.NavLogoH-35) > 1.5 {
				t.Fatalf("%s navbar logo height = %.1f, want ~35px", vp.name, st.NavLogoH)
			}
			if math.Abs(st.SizedRatio-2.0) > 0.1 {
				t.Fatalf("%s sized [width][height] img aspect ratio = %.2f, want ~2.0", vp.name, st.SizedRatio)
			}

			// Portfolio modal Markdown image
			b.Click("#portfolio .portfolio-item.has-modal")
			b.WaitCount(".modal.show", 1)
			b.WaitUntil("modal content image loaded", 5*time.Second, func() (bool, string) {
				var ok bool
				b.Eval(`(() => {
					const img = document.querySelector('.modal.show .content img');
					return Boolean(img && img.complete && img.naturalWidth > 0);
				})()`, &ok)
				return ok, "waiting for modal content img"
			})
			var modalSt struct {
				MaxWidth string  `json:"maxWidth"`
				ImgRight float64 `json:"imgRight"`
				BoxRight float64 `json:"boxRight"`
			}
			b.Eval(`(() => {
				const img = document.querySelector('.modal.show .content img');
				const box = document.querySelector('.modal.show .content');
				return {
					maxWidth: getComputedStyle(img).maxWidth,
					imgRight: img.getBoundingClientRect().right,
					boxRight: box.getBoundingClientRect().right,
				};
			})()`, &modalSt)
			if modalSt.MaxWidth != "100%" || modalSt.ImgRight > modalSt.BoxRight+0.5 {
				t.Fatalf("%s modal content img overflow: %+v", vp.name, modalSt)
			}
			b.Click(`.modal.show [data-dismiss="modal"]`)
			b.WaitCount(".modal.show", 0)
		})
	}
}
