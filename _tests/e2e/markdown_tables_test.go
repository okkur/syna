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

	// Removed table fragment route must return 404
	b.VisitStatus("/fragments/table/", 404)

	// Dedicated Markdown Tables documentation page
	b.SetViewport(1280, 900)
	b.Visit("/docs/markdown-tables/")
	for _, id := range []string{
		"basic-syntax-and-column-alignment",
		"inline-shortcodes",
		"responsive-scrolling-and-smart-cell-wrapping",
		"asciidoc-tables",
		"migrating-from-the-removed-table-fragment",
	} {
		b.WaitCount("#"+id, 1)
	}
	b.WaitCountGreaterThan(".content-body .table-responsive > table.table.table-bordered", 0)
	var docsDesktop struct {
		PreBtnCount  int  `json:"preBtnCount"`
		LiveBtnCount int  `json:"liveBtnCount"`
		HasEscapedSC bool `json:"hasEscapedSC"`
	}
	b.Eval(`(() => {
		const body = document.querySelector('.content-body');
		const preCodes = Array.from(body.querySelectorAll('pre code'));
		return {
			preBtnCount: body.querySelectorAll('pre code a.btn').length,
			liveBtnCount: body.querySelectorAll('table a.btn').length,
			hasEscapedSC: preCodes.some(el => el.textContent.includes('{{< button')),
		};
	})()`, &docsDesktop)
	if docsDesktop.PreBtnCount != 0 || docsDesktop.LiveBtnCount < 2 || !docsDesktop.HasEscapedSC {
		t.Fatalf("unexpected /docs/markdown-tables/ desktop state: %+v", docsDesktop)
	}

	b.SetViewport(375, 812)
	var docsMobile struct {
		PageScrollW int  `json:"pageScrollW"`
		PageInnerW  int  `json:"pageInnerW"`
		HiddenCount int  `json:"hiddenCount"`
		AllHidden   bool `json:"allHidden"`
		VisibleOK   bool `json:"visibleOK"`
	}
	b.Eval(`(() => {
		const hidden = Array.from(document.querySelectorAll('.content-body table th:has(> .hide-on-mobile)'));
		const tds = Array.from(document.querySelectorAll('.content-body table td'));
		const hiddenCells = Array.from(document.querySelectorAll('.content-body table td')).filter(el => getComputedStyle(el).display === 'none');
		const visibleCells = tds.filter(el => getComputedStyle(el).display === 'table-cell');
		return {
			pageScrollW: document.documentElement.scrollWidth,
			pageInnerW: window.innerWidth,
			hiddenCount: hidden.length + hiddenCells.length,
			allHidden: hidden.length > 0 && hidden.every(el => getComputedStyle(el).display === 'none') && hiddenCells.length > 0,
			visibleOK: visibleCells.length > 0,
		};
	})()`, &docsMobile)
	if docsMobile.PageScrollW > docsMobile.PageInnerW || docsMobile.HiddenCount == 0 || !docsMobile.AllHidden || !docsMobile.VisibleOK {
		t.Fatalf("unexpected /docs/markdown-tables/ mobile state: %+v", docsMobile)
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

func TestMarkdownTableOverflowWrappingAndScrollAffordance(t *testing.T) {
	t.Run("ExampleSite", func(t *testing.T) {
		b := newBrowser(t)

		// /fragments/issues/ at desktop and tablet viewports: zero overflow, Notes fits completely, endpoint text intact, short codes unbroken.
		for _, vp := range [][2]int{{1280, 900}, {992, 900}, {768, 900}} {
			b.SetViewport(vp[0], vp[1])
			b.Visit("/fragments/issues/")
			b.WaitCount("#docs .table-responsive table", 1)
			var st struct {
				ScrollW     int      `json:"scrollW"`
				ClientW     int      `json:"clientW"`
				NotesRight  float64  `json:"notesRight"`
				WrapRight   float64  `json:"wrapRight"`
				ShortBroken []string `json:"shortBroken"`
				Endpoints   []string `json:"endpoints"`
			}
			b.Eval(`(() => {
			const wrap = document.querySelector('#docs .table-responsive');
			const table = wrap.querySelector('table');
			const notesTh = table.querySelector('thead th:nth-child(3)');
			const shortBroken = [];
			table.querySelectorAll('tbody tr td:first-child code').forEach(c => {
				if (c.getClientRects().length > 1) {
					shortBroken.push(c.textContent.trim() + '(' + c.getClientRects().length + ')');
				}
			});
			const endpoints = Array.from(table.querySelectorAll('tbody tr td:nth-child(2) code')).map(c => c.textContent);
			return {
				scrollW: wrap.scrollWidth,
				clientW: wrap.clientWidth,
				notesRight: notesTh.getBoundingClientRect().right,
				wrapRight: wrap.getBoundingClientRect().right,
				shortBroken,
				endpoints,
			};
		})()`, &st)
			if st.ScrollW > st.ClientW {
				t.Fatalf("/fragments/issues/ at %dx%d overflowed: scrollW=%d clientW=%d", vp[0], vp[1], st.ScrollW, st.ClientW)
			}
			if st.NotesRight > st.WrapRight+0.5 {
				t.Fatalf("/fragments/issues/ at %dx%d Notes column clipped: notesRight=%.1f wrapRight=%.1f", vp[0], vp[1], st.NotesRight, st.WrapRight)
			}
			if len(st.ShortBroken) > 0 {
				t.Fatalf("/fragments/issues/ at %dx%d broke short code tokens: %v", vp[0], vp[1], st.ShortBroken)
			}
			if len(st.Endpoints) != 3 ||
				!strings.Contains(st.Endpoints[0], "/repos/<owner>/<name>/issues?state=<state>&sort=updated&direction=desc&per_page=50") ||
				!strings.Contains(st.Endpoints[1], "/projects/<enc-repo>/issues?state=<opened|closed|all>&order_by=updated_at&sort=desc&with_labels_details=true&per_page=50") ||
				!strings.Contains(st.Endpoints[2], "/repos/<owner>/<name>/issues?state=<state>&type=issues&sort=recentupdate&limit=50") {
				t.Fatalf("/fragments/issues/ at %dx%d unexpected endpoint textContent: %v", vp[0], vp[1], st.Endpoints)
			}
		}

		// /fragments/events/ at 1280x900 and 992x900: zero overflow, short codes stay 1 line, PullRequestReviewCommentEvent wraps cleanly at 992px.
		for _, vp := range [][2]int{{1280, 900}, {992, 900}} {
			b.SetViewport(vp[0], vp[1])
			b.Visit("/fragments/events/")
			b.WaitCount("#docs .table-responsive table", 1)
			var ev struct {
				ScrollW     int `json:"scrollW"`
				ClientW     int `json:"clientW"`
				CommentRect int `json:"commentRect"`
				ReleaseRect int `json:"releaseRect"`
				PRReviewRec int `json:"prReviewRect"`
			}
			b.Eval(`(() => {
			const wrap = document.querySelector('#docs .table-responsive');
			const codes = Array.from(wrap.querySelectorAll('code'));
			const rectsOf = (txt) => {
				const el = codes.find(c => c.textContent.trim() === txt);
				return el ? el.getClientRects().length : -1;
			};
			return {
				scrollW: wrap.scrollWidth,
				clientW: wrap.clientWidth,
				commentRect: rectsOf('comment'),
				releaseRect: rectsOf('release'),
				prReviewRect: rectsOf('PullRequestReviewCommentEvent'),
			};
		})()`, &ev)
			if ev.ScrollW > ev.ClientW {
				t.Fatalf("/fragments/events/ at %dx%d overflowed: scrollW=%d clientW=%d", vp[0], vp[1], ev.ScrollW, ev.ClientW)
			}
			if ev.CommentRect != 1 || ev.ReleaseRect != 1 {
				t.Fatalf("/fragments/events/ at %dx%d short codes wrapped: comment=%d release=%d", vp[0], vp[1], ev.CommentRect, ev.ReleaseRect)
			}
			if ev.PRReviewRec < 1 || ev.PRReviewRec > 2 {
				t.Fatalf("/fragments/events/ at %dx%d PullRequestReviewCommentEvent rects=%d, want 1 or 2", vp[0], vp[1], ev.PRReviewRec)
			}
		}

		// /fragments/repositories/ at 1280x900, 992x900, 768x900: zero overflow.
		for _, vp := range [][2]int{{1280, 900}, {992, 900}, {768, 900}} {
			b.SetViewport(vp[0], vp[1])
			b.Visit("/fragments/repositories/")
			b.WaitCount("#docs .table-responsive table", 1)
			var rp struct {
				ScrollW int `json:"scrollW"`
				ClientW int `json:"clientW"`
			}
			b.Eval(`(() => {
			const wrap = document.querySelector('#docs .table-responsive');
			return { scrollW: wrap.scrollWidth, clientW: wrap.clientWidth };
		})()`, &rp)
			if rp.ScrollW > rp.ClientW {
				t.Fatalf("/fragments/repositories/ at %dx%d overflowed: scrollW=%d clientW=%d", vp[0], vp[1], rp.ScrollW, rp.ClientW)
			}
		}

		// /fragments/issues/ at mobile 375x812: internal horizontal scroll, no page overflow, short codes intact, scroll affordance styles active.
		b.SetViewport(375, 812)
		b.Visit("/fragments/issues/")
		b.WaitCount("#docs .table-responsive table", 1)
		var mob struct {
			WrapScrollW int      `json:"wrapScrollW"`
			WrapClientW int      `json:"wrapClientW"`
			PageScrollW int      `json:"pageScrollW"`
			PageInnerW  int      `json:"pageInnerW"`
			WrapMB      float64  `json:"wrapMB"`
			TableMB     float64  `json:"tableMB"`
			BgAttach    string   `json:"bgAttach"`
			ShortBroken []string `json:"shortBroken"`
		}
		b.Eval(`(() => {
		const wrap = document.querySelector('#docs .table-responsive');
		const table = wrap.querySelector('table');
		const shortBroken = [];
		table.querySelectorAll('tbody tr td:first-child code').forEach(c => {
			if (c.getClientRects().length > 1) {
				shortBroken.push(c.textContent.trim() + '(' + c.getClientRects().length + ')');
			}
		});
		const wcs = getComputedStyle(wrap);
		const tcs = getComputedStyle(table);
		return {
			wrapScrollW: wrap.scrollWidth,
			wrapClientW: wrap.clientWidth,
			pageScrollW: document.documentElement.scrollWidth,
			pageInnerW: window.innerWidth,
			wrapMB: parseFloat(wcs.marginBottom),
			tableMB: parseFloat(tcs.marginBottom),
			bgAttach: wcs.backgroundAttachment,
			shortBroken,
		};
	})()`, &mob)
		if !(mob.WrapScrollW > mob.WrapClientW) || mob.PageScrollW > mob.PageInnerW {
			t.Fatalf("/fragments/issues/ mobile scroll state failed: %+v", mob)
		}
		if len(mob.ShortBroken) > 0 {
			t.Fatalf("/fragments/issues/ mobile broke short codes: %v", mob.ShortBroken)
		}
		if !(mob.WrapMB > 0) || mob.TableMB != 0 ||
			!strings.Contains(mob.BgAttach, "local") || !strings.Contains(mob.BgAttach, "scroll") {
			t.Fatalf("/fragments/issues/ scroll affordance computed styles unexpected: %+v", mob)
		}
	})

	t.Run("SyntheticUndelimitedAndAutolink", func(t *testing.T) {
		// Synthetic site with 64-char undelimited hash code, long autolinked URL, and long plain token.
		hex64 := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		autoURL := "https://very-long-subdomain.example.org/docs/path?a=1&b=2"
		plainLong := "abcdefghijklmnopqrstuvwxyz0123456789abcdefghijklmnopqrstuvwxyz"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Table Wrap\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Wrap\"\n[sidebar]\n  sticky = true\n+++\n" +
				"| Kind | Value | Notes |\n" +
				"| --- | --- | --- |\n" +
				"| Hash | `" + hex64 + "` | Digest |\n" +
				"| URL | " + autoURL + " | Link |\n" +
				"| Plain | " + plainLong + " | Token |\n",
		}, "")
		sb := testkit.NewSession(t, sharedDriver, srv)
		sb.SetViewport(1280, 900)
		sb.Visit("/")
		sb.WaitCount(".table-responsive table code.syna-code-wrap", 1)
		var syn struct {
			ScrollW  int    `json:"scrollW"`
			ClientW  int    `json:"clientW"`
			CodeOW   string `json:"codeOW"`
			PlainOW  string `json:"plainOW"`
			LinkHref string `json:"linkHref"`
		}
		sb.Eval(`(() => {
		const wrap = document.querySelector('.table-responsive');
		const codeEl = wrap.querySelector('code.syna-code-wrap');
		const plainEl = wrap.querySelector('.syna-wrap-anywhere');
		const linkEl = wrap.querySelector('a');
		return {
			scrollW: wrap.scrollWidth,
			clientW: wrap.clientWidth,
			codeOW: codeEl ? getComputedStyle(codeEl).overflowWrap : '',
			plainOW: plainEl ? getComputedStyle(plainEl).overflowWrap : '',
			linkHref: linkEl ? linkEl.getAttribute('href') : '',
		};
	})()`, &syn)
		if syn.ScrollW > syn.ClientW {
			t.Fatalf("synthetic table overflowed at 1280x900: scrollW=%d clientW=%d", syn.ScrollW, syn.ClientW)
		}
		if syn.CodeOW != "anywhere" || syn.PlainOW != "anywhere" {
			t.Fatalf("expected overflow-wrap: anywhere on syna-code-wrap/syna-wrap-anywhere, got %+v", syn)
		}
		if syn.LinkHref != autoURL {
			t.Fatalf("autolink href mutated: got %q, want %q", syn.LinkHref, autoURL)
		}
	})
}
