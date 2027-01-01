package e2e

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestModal(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/portfolio/")
	b.WaitForResource("syna-main", "script", 10*time.Second)

	b.WaitCount(".modal.show", 0)
	b.WaitNotHasClass("body", "modal-open")

	// No empty-src images may be injected before a modal is shown.
	var emptySrc, withSrc int
	b.Eval(`document.querySelectorAll('img[src=""]').length`, &emptySrc)
	b.Eval(`document.querySelectorAll('.modal img[src]').length`, &withSrc)
	if emptySrc != 0 || withSrc != 0 {
		t.Fatalf("img[src=\"\"] = %d, .modal img[src] = %d before showModal; want 0, 0", emptySrc, withSrc)
	}

	var itemInfo struct {
		Title    string `json:"title"`
		Subtitle string `json:"subtitle"`
	}
	b.Eval(`(() => {
		const item = document.querySelector('.portfolio-item.has-modal');
		return {
			title: (item.querySelector('.title')?.textContent || '').trim(),
			subtitle: (item.querySelector('.subtitle')?.textContent || '').trim()
		};
	})()`, &itemInfo)

	if itemInfo.Title != "Second Title" {
		t.Fatalf("first modal item title = %q, want %q", itemInfo.Title, "Second Title")
	}
	if itemInfo.Subtitle == "" {
		t.Fatal("expected non-empty subtitle on first modal item")
	}

	b.Click(".portfolio-item.has-modal")
	b.WaitHasClass("body", "modal-open")
	b.WaitCount(".modal.show", 1)
	b.WaitTextEquals(".modal.show .title", itemInfo.Title)
	b.WaitTextEquals(".modal.show .subtitle", itemInfo.Subtitle)
	b.WaitAttrNotEmpty(".modal.show .modal-background-image", "src")
	b.WaitHasClass(".modal.show .modal-asset-image", "hidden")
	var imgAlts struct {
		BgAlt    string `json:"bgAlt"`
		AssetAlt string `json:"assetAlt"`
		HasSrc   bool   `json:"hasSrc"`
	}
	b.Eval(`(() => {
		const bg = document.querySelector('.modal.show .modal-background-image');
		const asset = document.querySelector('.modal.show .modal-asset-image');
		return {
			bgAlt: bg.alt,
			assetAlt: asset.alt,
			hasSrc: asset.hasAttribute('src'),
		};
	})()`, &imgAlts)
	if imgAlts.HasSrc {
		t.Fatal(".modal-asset-image should not retain src when background image is shown")
	}
	if imgAlts.BgAlt != "Second Title" || imgAlts.AssetAlt != "" {
		t.Fatalf("unexpected modal image alt text: %+v", imgAlts)
	}
	b.WaitNotHasClass(".modal.show .badge-container", "hidden")
	var badges []string
	b.Eval(`Array.from(document.querySelectorAll('.modal.show .badge-container .badge')).map(el => el.textContent.trim())`, &badges)
	if !slices.Equal(badges, []string{"Animal", "Cat"}) {
		t.Fatalf(".modal.show badges = %v, want [Animal Cat]", badges)
	}
	b.WaitHasClass(".modal.show .modal-dialog", "md")
	b.WaitNotHasClass(".modal.show .modal-dialog", "lg")
	b.WaitNotHasClass(".modal.show .modal-body .content", "hidden")
	b.WaitTextContains(".modal.show .modal-body .content", "Ante in nibh")

	// Clicking inside .modal-dialog must not close the modal.
	b.Click(".modal.show .modal-dialog .modal-body")
	b.WaitCount(".modal.show", 1)

	// Dismiss via close button.
	b.Click(`.modal.show [data-dismiss="modal"]`)
	b.WaitCount(".modal.show", 0)
	b.WaitNotHasClass("body", "modal-open")

	// Reopen and dismiss via backdrop click outside .modal-dialog.
	b.Click(".portfolio-item.has-modal")
	b.WaitCount(".modal.show", 1)
	b.ClickTopLeft(".modal.show")
	b.WaitCount(".modal.show", 0)
	b.WaitNotHasClass("body", "modal-open")

	// Open icon-only modal after image modal: stale img src/subtitle/badges must be cleared/hidden.
	b.Eval(`(() => {
		const items = Array.from(document.querySelectorAll('.portfolio-item.has-modal'));
		const iconItem = items.find(el => el.querySelector('.portfolio-icon') && !el.querySelector('img'));
		if (!iconItem) throw new Error('missing icon-only portfolio item');
		iconItem.click();
	})()`, nil)
	b.WaitCount(".modal.show", 1)
	b.WaitHasClass(".modal.show .modal-background-image", "hidden")
	b.WaitHasClass(".modal.show .modal-asset-image", "hidden")
	b.WaitTextEquals(".modal.show .subtitle", "")
	b.WaitHasClass(".modal.show .badge-container", "hidden")
	b.WaitNotHasClass(".modal.show .icon-container", "hidden")
	var modalState struct {
		ModalImgSrc  int    `json:"modalImgSrc"`
		EmptyImgSrc  int    `json:"emptyImgSrc"`
		IconNoInvert bool   `json:"iconNoInvert"`
		BgAlt        string `json:"bgAlt"`
		AssetAlt     string `json:"assetAlt"`
	}
	b.Eval(`({
		modalImgSrc: document.querySelectorAll('.modal img[src]').length,
		emptyImgSrc: document.querySelectorAll('img[src=""]').length,
		iconNoInvert: Boolean(document.querySelector('.modal.show .icon-container .fa-github:not(.fa-inverse)')),
		bgAlt: document.querySelector('.modal.show .modal-background-image').alt,
		assetAlt: document.querySelector('.modal.show .modal-asset-image').alt,
	})`, &modalState)
	if modalState.ModalImgSrc != 0 || modalState.EmptyImgSrc != 0 || !modalState.IconNoInvert ||
		modalState.BgAlt != "" || modalState.AssetAlt != "" {
		t.Fatalf("unexpected icon-only modal state: %+v", modalState)
	}
}

func TestModalShortViewportTopAndCloseReachable(t *testing.T) {
	b := newBrowser(t)
	b.SetViewport(800, 280)
	b.Visit("/fragments/portfolio/")
	b.WaitForResource("syna-main", "script", 10*time.Second)

	b.Click(".portfolio-item.has-modal")
	b.WaitHasClass("body", "modal-open")
	b.WaitCount(".modal.show", 1)

	b.WaitUntil("modal dialog transform transition settles", 0, func() (bool, string) {
		var tr string
		b.Eval(`getComputedStyle(document.querySelector('.modal.show .modal-dialog')).transform`, &tr)
		return tr == "none", "transform=" + tr
	})

	var st struct {
		ScrollHeight int     `json:"scrollHeight"`
		ClientHeight int     `json:"clientHeight"`
		DialogTop    float64 `json:"dialogTop"`
		CloseTop     float64 `json:"closeTop"`
		CloseBottom  float64 `json:"closeBottom"`
		InnerHeight  int     `json:"innerHeight"`
	}
	b.Eval(`(() => {
		const modal = document.querySelector('.modal.show');
		const dialog = modal.querySelector('.modal-dialog');
		const closeBtn = modal.querySelector('[data-dismiss="modal"]');
		const dr = dialog.getBoundingClientRect();
		const cr = closeBtn.getBoundingClientRect();
		return {
			scrollHeight: modal.scrollHeight,
			clientHeight: modal.clientHeight,
			dialogTop: dr.top,
			closeTop: cr.top,
			closeBottom: cr.bottom,
			innerHeight: window.innerHeight,
		};
	})()`, &st)

	if st.ScrollHeight <= st.ClientHeight {
		t.Fatalf("expected overflowing modal on 800x280 viewport, got scrollHeight=%d clientHeight=%d", st.ScrollHeight, st.ClientHeight)
	}
	if st.DialogTop < 0 {
		t.Fatalf("modal dialog top clipped above viewport: dialogTop=%v", st.DialogTop)
	}
	if st.CloseTop < 0 || st.CloseBottom > float64(st.InnerHeight) {
		t.Fatalf("modal close button not reachable in viewport: closeTop=%v closeBottom=%v innerHeight=%d", st.CloseTop, st.CloseBottom, st.InnerHeight)
	}

	var scrolledTop float64
	b.Eval(`(() => {
		const modal = document.querySelector('.modal.show');
		modal.scrollTop = 100;
		return modal.scrollTop;
	})()`, &scrolledTop)
	if scrolledTop <= 0 {
		t.Fatalf("expected overflowing modal to be scrollable, got scrollTop=%v", scrolledTop)
	}

	b.Click(`.modal.show [data-dismiss="modal"]`)
	b.WaitCount(".modal.show", 0)

	b.Click(".portfolio-item.has-modal")
	b.WaitCount(".modal.show", 1)
	var reopenedTop float64
	b.Eval(`document.querySelector('.modal.show').scrollTop`, &reopenedTop)
	if reopenedTop != 0 {
		t.Fatalf("expected reopened modal scrollTop to reset to 0, got %v", reopenedTop)
	}

	b.Click(`.modal.show [data-dismiss="modal"]`)
	b.WaitCount(".modal.show", 0)
}

func TestModalEmptySizeEscapeAndKeyboard(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/portfolio/")
	b.WaitForResource("syna-main", "script", 10*time.Second)

	// Empty/default size must not throw DOMException; Escape must close modal and restore trigger focus.
	var state struct {
		HasMD      bool   `json:"hasMd"`
		HasLG      bool   `json:"hasLg"`
		AriaHidden string `json:"ariaHidden"`
	}
	b.Eval(`(() => {
		const btn = document.createElement('button');
		btn.id = 'e2e-modal-trigger';
		btn.textContent = 'Open';
		document.body.appendChild(btn);
		btn.focus();
		window.syna.showModal({ title: 'Dynamic Modal', content: '<p>Hello</p>' });
		const modal = document.querySelector('.modal.show');
		const dialog = modal.querySelector('.modal-dialog');
		return {
			hasMd: dialog.classList.contains('md'),
			hasLg: dialog.classList.contains('lg'),
			ariaHidden: modal.getAttribute('aria-hidden') || '',
		};
	})()`, &state)
	if state.HasMD || state.HasLG || state.AriaHidden != "false" {
		t.Fatalf("unexpected default-size modal state: %+v", state)
	}
	b.WaitUntil("focus moves to modal close button", 0, func() (bool, string) {
		var focused bool
		b.Eval(`document.activeElement === document.querySelector('.modal.show [data-dismiss="modal"]')`, &focused)
		return focused, "close button not focused"
	})

	b.PressKey("Escape", false)
	b.WaitCount(".modal.show", 0)

	var afterClose struct {
		AriaHidden     string `json:"ariaHidden"`
		FocusRestored  bool   `json:"focusRestored"`
	}
	b.Eval(`(() => {
		const modal = document.querySelector('.modal');
		const btn = document.getElementById('e2e-modal-trigger');
		return {
			ariaHidden: modal.getAttribute('aria-hidden') || '',
			focusRestored: document.activeElement === btn,
		};
	})()`, &afterClose)
	if afterClose.AriaHidden != "true" || !afterClose.FocusRestored {
		t.Fatalf("unexpected modal state after Escape: %+v", afterClose)
	}

	// Re-calling showModal while already open must preserve the original trigger and clear body on close.
	b.Eval(`(() => {
		const btn = document.getElementById('e2e-modal-trigger');
		btn.focus();
		window.syna.showModal({ title: 'First', content: '<p class="media-probe">M1</p>' });
		window.syna.showModal({ title: 'Second', content: '' });
	})()`, nil)
	b.WaitCount(".modal.show .media-probe", 0)
	b.PressKey("Escape", false)
	b.WaitCount(".modal.show", 0)
	var restoredAfterDouble bool
	b.Eval(`document.activeElement === document.getElementById('e2e-modal-trigger')`, &restoredAfterDouble)
	if !restoredAfterDouble {
		t.Fatal("focus was not restored to original trigger after calling showModal twice")
	}

	// Real keyboard Enter and Space on .portfolio-item.has-modal .portfolio-trigger open the modal.
	for _, key := range []string{"Enter", " "} {
		b.Focus(`.portfolio-item.has-modal .portfolio-trigger`)
		b.PressKey(key, false)
		b.WaitCount(".modal.show", 1)
		b.PressKey("Escape", false)
		b.WaitCount(".modal.show", 0)
		b.WaitFocused(`.portfolio-item.has-modal .portfolio-trigger`)
	}
}

func TestModalImageAltAndStaticOptOut(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"static/images/logo.png": string(testkit.PNG1x1),
		"static/images/bg.png":   string(testkit.PNG1x1),
		"content/_index.md":      "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/_index/portfolio/untitled.md": "+++\nweight = 10\n" +
			"[asset]\n  image = \"logo.png\"\n  text = \"Acme Wordmark\"\n+++\nUntitled item body\n",
		"content/_index/portfolio/dual.md": "+++\nweight = 20\ntitle = \"Dual Item\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n  text = \"Office Backdrop\"\n" +
			"[asset]\n  image = \"logo.png\"\n  text = \"Overlay Logo\"\n+++\nDual item body\n",
		"content/_index/portfolio/static.md": "+++\nweight = 30\nmodal = false\n" +
			"[asset]\n  image = \"logo.png\"\n  text = \"Static Logo\"\n+++\n",
	}, "")

	staticOnlySrv := buildAndServeE2ESite(t, "", map[string]string{
		"static/images/logo.png":      string(testkit.PNG1x1),
		"content/_index.md":           "+++\ntitle = \"Static Only\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/_index/portfolio/a.md": "+++\nweight = 10\n[asset]\n  image = \"logo.png\"\n  text = \"Static Logo\"\n+++\n",
	}, "")

	t.Run("alt_and_static_card", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitForResource("syna-portfolio", "script", 10*time.Second)

		// Untitled modal item with only [asset].text passes alt text into .modal-background-image.
		b.Click(".portfolio-item.has-modal")
		b.WaitCount(".modal.show", 1)
		var untitledAlts struct {
			BgAlt    string `json:"bgAlt"`
			AssetAlt string `json:"assetAlt"`
		}
		b.Eval(`({
			bgAlt: document.querySelector('.modal.show .modal-background-image').alt,
			assetAlt: document.querySelector('.modal.show .modal-asset-image').alt,
		})`, &untitledAlts)
		if untitledAlts.BgAlt != "Acme Wordmark" || untitledAlts.AssetAlt != "" {
			t.Fatalf("unexpected untitled modal alts: %+v", untitledAlts)
		}
		b.Click(`.modal.show [data-dismiss="modal"]`)
		b.WaitCount(".modal.show", 0)

		// Dual-image item propagates both backgroundAlt and imageAlt.
		b.Click(`#portfolio .row > div:nth-child(2) .portfolio-item.has-modal`)
		b.WaitCount(".modal.show", 1)
		var dualAlts struct {
			BgAlt    string `json:"bgAlt"`
			AssetAlt string `json:"assetAlt"`
		}
		b.Eval(`({
			bgAlt: document.querySelector('.modal.show .modal-background-image').alt,
			assetAlt: document.querySelector('.modal.show .modal-asset-image').alt,
		})`, &dualAlts)
		if dualAlts.BgAlt != "Office Backdrop" || dualAlts.AssetAlt != "Overlay Logo" {
			t.Fatalf("unexpected dual modal alts: %+v", dualAlts)
		}
		b.Click(`.modal.show [data-dismiss="modal"]`)
		b.WaitCount(".modal.show", 0)

		// Static opt-out card does not open a modal, has no button role/tabindex, and does not show pointer cursor.
		var staticInfo struct {
			Role     string `json:"role"`
			TabIndex string `json:"tabIndex"`
			HasModal bool   `json:"hasModal"`
			Cursor   string `json:"cursor"`
		}
		b.Eval(`(() => {
			const card = document.querySelector('.portfolio-item.portfolio-static');
			const img = card.querySelector('img');
			card.click();
			return {
				role: card.getAttribute('role') || '',
				tabIndex: card.getAttribute('tabindex') || '',
				hasModal: card.classList.contains('has-modal'),
				cursor: getComputedStyle(img).cursor,
			};
		})()`, &staticInfo)
		b.WaitCount(".modal.show", 0)
		if staticInfo.Role != "" || staticInfo.TabIndex != "" || staticInfo.HasModal || staticInfo.Cursor == "pointer" {
			t.Fatalf("unexpected static portfolio card behavior: %+v", staticInfo)
		}
	})

	t.Run("static_only_skips_portfolio_js", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, staticOnlySrv)
		b.Visit("/")
		b.WaitCount(".portfolio-item.portfolio-static", 1)
		var st struct {
			LoadedPortfolioJS  bool `json:"loadedPortfolioJS"`
			LoadedPortfolioCSS bool `json:"loadedPortfolioCSS"`
			LoadedModalCSS     bool `json:"loadedModalCSS"`
		}
		b.Eval(`(() => {
			const sheets = Array.from(document.querySelectorAll('link[rel="stylesheet"]')).map((l) => l.href);
			return {
				loadedPortfolioJS: Array.from(document.querySelectorAll('script[src]')).some((s) => s.src.includes('syna-portfolio')),
				loadedPortfolioCSS: sheets.some((h) => h.includes('styles/syna/portfolio')),
				loadedModalCSS: sheets.some((h) => h.includes('styles/syna/modal')),
			};
		})()`, &st)
		if st.LoadedPortfolioJS {
			t.Fatal("did not expect syna-portfolio script on static-only portfolio page")
		}
		if !st.LoadedPortfolioCSS || st.LoadedModalCSS {
			t.Fatalf("expected portfolio.css without separate modal.css link on static-only portfolio page, got %+v", st)
		}

		// Direct showModal() still works visibly on static-only portfolio pages because modal.css is bundled site-wide.
		b.WaitForResource("syna-main", "script", 10*time.Second)
		b.Eval(`window.syna.showModal({ title: 'Direct on static portfolio', content: '<p>Visible</p>' })`, nil)
		b.WaitCount(".modal.show", 1)
		b.WaitUntil("modal dialog transform settles", 5*time.Second, func() (bool, string) {
			var tr string
			b.Eval(`getComputedStyle(document.querySelector('.modal.show .modal-dialog')).transform`, &tr)
			return tr == "none", "transform=" + tr
		})
		var directState struct {
			Display string  `json:"display"`
			Width   float64 `json:"width"`
			Height  float64 `json:"height"`
		}
		b.Eval(`(() => {
			const modal = document.querySelector('.modal.show');
			const r = modal.querySelector('.modal-dialog').getBoundingClientRect();
			return { display: getComputedStyle(modal).display, width: r.width, height: r.height };
		})()`, &directState)
		if directState.Display != "flex" || directState.Width <= 0 || directState.Height <= 0 {
			t.Fatalf("expected visible flex modal on static-only portfolio page, got %+v", directState)
		}
		b.PressKey("Escape", false)
		b.WaitCount(".modal.show", 0)
	})
}

func TestModalFocusTrapAndAriaModal(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/portfolio/")
	b.WaitForResource("syna-portfolio", "script", 10*time.Second)

	b.Focus(".portfolio-item.has-modal .portfolio-trigger")
	b.PressKey("Enter", false)
	b.WaitCount(".modal.show", 1)
	b.WaitFocused(`.modal.show [data-dismiss="modal"]`)

	var meta struct {
		AriaModal      string `json:"ariaModal"`
		AriaLabelledBy string `json:"ariaLabelledBy"`
		HasTitleEl     bool   `json:"hasTitleEl"`
	}
	b.Eval(`(() => {
		const m = document.querySelector('.modal.show');
		const id = m.getAttribute('aria-labelledby') || '';
		return {
			ariaModal: m.getAttribute('aria-modal') || '',
			ariaLabelledBy: id,
			hasTitleEl: Boolean(id && m.querySelector('#' + id)),
		};
	})()`, &meta)
	if meta.AriaModal != "true" || !meta.HasTitleEl {
		t.Fatalf("unexpected modal aria attributes: %+v", meta)
	}

	// Add a second focusable control inside the modal body so Tab/Shift+Tab cycles deterministically.
	b.Eval(`(() => {
		const a = document.createElement('a');
		a.id = 'e2e-trap-link';
		a.href = '#trap-test';
		a.textContent = 'Trap link';
		document.querySelector('.modal.show .modal-body').appendChild(a);
	})()`, nil)

	const closeSel = `.modal.show [data-dismiss="modal"]`
	const trapSel = `#e2e-trap-link`
	b.WaitFocused(closeSel)
	b.PressKey("Tab", false)
	b.WaitFocused(trapSel)
	b.PressKey("Tab", false)
	b.WaitFocused(closeSel)
	b.PressKey("Tab", true)
	b.WaitFocused(trapSel)
	b.PressKey("Tab", true)
	b.WaitFocused(closeSel)

	b.PressKey("Escape", false)
	b.WaitCount(".modal.show", 0)
}

func TestModalImageAndIconAlignment(t *testing.T) {
	type rect struct {
		Left   float64 `json:"left"`
		Right  float64 `json:"right"`
		Top    float64 `json:"top"`
		Bottom float64 `json:"bottom"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	}
	waitModalSettled := func(b *testkit.BrowserSession) {
		t.Helper()
		b.WaitUntil("modal dialog transform settles", 5*time.Second, func() (bool, string) {
			var tr string
			b.Eval(`getComputedStyle(document.querySelector('.modal.show .modal-dialog')).transform`, &tr)
			return tr == "none", "transform=" + tr
		})
	}
	waitImgReady := func(b *testkit.BrowserSession, sel string) {
		t.Helper()
		b.WaitUntil("image ready: "+sel, 5*time.Second, func() (bool, string) {
			var ok bool
			b.Eval(`(() => {
				const img = document.querySelector(`+"`"+sel+"`"+`);
				return Boolean(img && img.complete && img.naturalWidth > 0 && img.getBoundingClientRect().width > 0 && img.getBoundingClientRect().height > 0);
			})()`, &ok)
			return ok, sel + " not loaded"
		})
	}
	checkIconCentered := func(t *testing.T, b *testkit.BrowserSession, label string) {
		t.Helper()
		var st struct {
			BG   rect `json:"bg"`
			Icon rect `json:"icon"`
		}
		b.Eval(`(() => {
			const bg = document.querySelector('.modal.show .modal-background').getBoundingClientRect();
			const icon = document.querySelector('.modal.show .modal-asset-icon i').getBoundingClientRect();
			return {
				bg: { left: bg.left, right: bg.right, top: bg.top, bottom: bg.bottom, width: bg.width, height: bg.height },
				icon: { left: icon.left, right: icon.right, top: icon.top, bottom: icon.bottom, width: icon.width, height: icon.height },
			};
		})()`, &st)
		bgCX := (st.BG.Left + st.BG.Right) / 2
		bgCY := (st.BG.Top + st.BG.Bottom) / 2
		iconCX := (st.Icon.Left + st.Icon.Right) / 2
		iconCY := (st.Icon.Top + st.Icon.Bottom) / 2
		if math.Abs(iconCX-bgCX) > 2.5 || math.Abs(iconCY-bgCY) > 2.5 {
			t.Errorf("%s: icon center (%.2f, %.2f) misaligned from modal-background center (%.2f, %.2f)",
				label, iconCX, iconCY, bgCX, bgCY)
		}
	}

	t.Run("exampleSite", func(t *testing.T) {
		b := newBrowser(t)
		for _, vp := range []struct {
			name string
			w, h int
		}{
			{"desktop", 1280, 800},
			{"mobile", 375, 667},
		} {
			t.Run(vp.name, func(t *testing.T) {
				b.SetViewport(vp.w, vp.h)
				b.Visit("/fragments/portfolio/")
				b.WaitForResource("syna-portfolio", "script", 10*time.Second)

				// item2: "Second Title" (image_fit = "cover", resized 500x380 cat-2.jpeg)
				b.Click(".portfolio-item.has-modal")
				b.WaitCount(".modal.show", 1)
				waitModalSettled(b)
				waitImgReady(b, ".modal.show .modal-background-image")

				var item2 struct {
					HasContain   bool    `json:"hasContain"`
					BG           rect    `json:"bg"`
					Img          rect    `json:"img"`
					NatW         float64 `json:"natW"`
					NatH         float64 `json:"natH"`
					BadgeW       float64 `json:"badgeW"`
					BodyContentW float64 `json:"bodyContentW"`
				}
				b.Eval(`(() => {
					const bgEl = document.querySelector('.modal.show .modal-background');
					const imgEl = bgEl.querySelector('.modal-background-image');
					const bodyEl = document.querySelector('.modal.show .modal-body');
					const badgeEl = bodyEl.querySelector('.badge-container');
					const bcs = getComputedStyle(bodyEl);
					const bgr = bgEl.getBoundingClientRect();
					const imr = imgEl.getBoundingClientRect();
					return {
						hasContain: bgEl.classList.contains('modal-background-contain'),
						bg: { left: bgr.left, right: bgr.right, top: bgr.top, bottom: bgr.bottom, width: bgr.width, height: bgr.height },
						img: { left: imr.left, right: imr.right, top: imr.top, bottom: imr.bottom, width: imr.width, height: imr.height },
						natW: imgEl.naturalWidth,
						natH: imgEl.naturalHeight,
						badgeW: badgeEl.getBoundingClientRect().width,
						bodyContentW: bodyEl.clientWidth - parseFloat(bcs.paddingLeft) - parseFloat(bcs.paddingRight),
					};
				})()`, &item2)
				if item2.HasContain {
					t.Errorf("%s item2: unexpected .modal-background-contain on cover item", vp.name)
				}
				if math.Abs(item2.Img.Left-item2.BG.Left) > 1.5 || math.Abs(item2.Img.Right-item2.BG.Right) > 1.5 {
					t.Errorf("%s item2: image [%.2f, %.2f] does not span modal-background [%.2f, %.2f]",
						vp.name, item2.Img.Left, item2.Img.Right, item2.BG.Left, item2.BG.Right)
				}
				if item2.Img.Width <= 0 || item2.Img.Height <= 0 {
					t.Errorf("%s item2: zero image dimensions: %+v", vp.name, item2.Img)
				} else if math.Abs((item2.Img.Width/item2.Img.Height)-(item2.NatW/item2.NatH)) >= 0.05 {
					t.Errorf("%s item2: aspect ratio mismatch: rendered=%.3f natural=%.3f",
						vp.name, item2.Img.Width/item2.Img.Height, item2.NatW/item2.NatH)
				}
				if math.Abs(item2.BadgeW-item2.BodyContentW) > 1.5 {
					t.Errorf("%s item2: badge-container width %.2f != modal-body content width %.2f",
						vp.name, item2.BadgeW, item2.BodyContentW)
				}
				b.Click(`.modal.show [data-dismiss="modal"]`)
				b.WaitCount(".modal.show", 0)

				// item3: "Third Title" ([background_asset] cat-1.jpeg + GitHub icon)
				b.Eval(`(() => {
					const items = Array.from(document.querySelectorAll('.portfolio-item.has-modal'));
					const target = items.find(el => el.querySelector('.portfolio-background') && el.querySelector('.portfolio-icon'));
					if (!target) throw new Error('missing background+icon portfolio item');
					target.click();
				})()`, nil)
				b.WaitCount(".modal.show", 1)
				waitModalSettled(b)
				waitImgReady(b, ".modal.show .modal-background-image")
				var item3 struct {
					BG  rect `json:"bg"`
					Img rect `json:"img"`
				}
				b.Eval(`(() => {
					const bgr = document.querySelector('.modal.show .modal-background').getBoundingClientRect();
					const imr = document.querySelector('.modal.show .modal-background-image').getBoundingClientRect();
					return {
						bg: { left: bgr.left, right: bgr.right, top: bgr.top, bottom: bgr.bottom, width: bgr.width, height: bgr.height },
						img: { left: imr.left, right: imr.right, top: imr.top, bottom: imr.bottom, width: imr.width, height: imr.height },
					};
				})()`, &item3)
				if math.Abs(item3.Img.Left-item3.BG.Left) > 1.5 || math.Abs(item3.Img.Right-item3.BG.Right) > 1.5 {
					t.Errorf("%s item3: background image [%.2f, %.2f] does not span modal-background [%.2f, %.2f]",
						vp.name, item3.Img.Left, item3.Img.Right, item3.BG.Left, item3.BG.Right)
				}
				checkIconCentered(t, b, vp.name+" item3")
				b.Click(`.modal.show [data-dismiss="modal"]`)
				b.WaitCount(".modal.show", 0)

				// item5: icon-only
				b.Eval(`(() => {
					const items = Array.from(document.querySelectorAll('.portfolio-item.has-modal'));
					const target = items.find(el => el.querySelector('.portfolio-icon') && !el.querySelector('img'));
					if (!target) throw new Error('missing icon-only portfolio item');
					target.click();
				})()`, nil)
				b.WaitCount(".modal.show", 1)
				waitModalSettled(b)
				checkIconCentered(t, b, vp.name+" item5")
				b.Click(`.modal.show [data-dismiss="modal"]`)
				b.WaitCount(".modal.show", 0)
			})
		}
	})

	t.Run("synthetic_fit_and_dual", func(t *testing.T) {
		const viewboxSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="48" fill="#0f766e"/></svg>`
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"static/images/small-logo.png":   makeSolidPNG(t, 200, 80, color.RGBA{0x11, 0x33, 0x55, 0xff}),
			"static/images/wide-logo.png":    makeSolidPNG(t, 1400, 209, color.RGBA{0x22, 0x44, 0x66, 0xff}),
			"static/images/tall-logo.png":    makeSolidPNG(t, 120, 360, color.RGBA{0x33, 0x55, 0x77, 0xff}),
			"static/images/photo-sm.png":     makeSolidPNG(t, 350, 190, color.RGBA{0x44, 0x66, 0x88, 0xff}),
			"static/images/logo-viewbox.svg": viewboxSVG,
			"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":        "+++\nheadless = true\n+++\n",
			"content/_index/portfolio.md":    "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"Fit Matrix\"\n+++\n",
			"content/_index/portfolio/small.md": "+++\nweight = 10\ntitle = \"Small\"\n[asset]\n  image = \"small-logo.png\"\n+++\nBody\n",
			"content/_index/portfolio/wide.md":  "+++\nweight = 20\ntitle = \"Wide\"\n[asset]\n  image = \"wide-logo.png\"\n+++\nBody\n",
			"content/_index/portfolio/tall.md":  "+++\nweight = 30\ntitle = \"Tall\"\n[asset]\n  image = \"tall-logo.png\"\n+++\nBody\n",
			"content/_index/portfolio/viewbox.md": "+++\nweight = 40\ntitle = \"ViewBox\"\n[asset]\n  image = \"logo-viewbox.svg\"\n+++\nBody\n",
			"content/_index/portfolio/cover.md": "+++\nweight = 50\ntitle = \"Cover\"\nimage_fit = \"cover\"\n[asset]\n  image = \"photo-sm.png\"\n+++\nBody\n",
			"content/_index/portfolio/dual.md": "+++\nweight = 60\ntitle = \"Dual\"\n" +
				"[background_asset]\n  image = \"wide-logo.png\"\n" +
				"[asset]\n  image = \"small-logo.png\"\n+++\nBody\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		for _, vp := range []struct {
			name string
			w, h int
		}{
			{"desktop", 1280, 800},
			{"mobile", 375, 667},
		} {
			t.Run(vp.name, func(t *testing.T) {
				b.SetViewport(vp.w, vp.h)
				b.Visit("/")
				b.WaitForResource("syna-portfolio", "script", 10*time.Second)

				openByTitle := func(title string) {
					b.Eval(`(() => {
						const cards = Array.from(document.querySelectorAll('.portfolio-item.has-modal'));
						const card = cards.find(el => (el.querySelector('.title')?.textContent || '').trim() === `+"`"+title+"`"+`);
						if (!card) throw new Error('missing card: ' + `+"`"+title+"`"+`);
						card.click();
					})()`, nil)
					b.WaitCount(".modal.show", 1)
					waitModalSettled(b)
					waitImgReady(b, ".modal.show .modal-background-image")
				}
				closeModal := func() {
					b.Click(`.modal.show [data-dismiss="modal"]`)
					b.WaitCount(".modal.show", 0)
				}
				type modalImgState struct {
					HasContain bool    `json:"hasContain"`
					HasLG      bool    `json:"hasLg"`
					ObjectFit  string  `json:"objectFit"`
					BG         rect    `json:"bg"`
					Img        rect    `json:"img"`
					NatW       float64 `json:"natW"`
					NatH       float64 `json:"natH"`
					Asset      rect    `json:"asset"`
				}
				readState := func() modalImgState {
					var st modalImgState
					b.Eval(`(() => {
						const dlg = document.querySelector('.modal.show .modal-dialog');
						const bgEl = dlg.querySelector('.modal-background');
						const imgEl = bgEl.querySelector('.modal-background-image');
						const assetEl = bgEl.querySelector('.modal-asset-image');
						const bgr = bgEl.getBoundingClientRect();
						const imr = imgEl.getBoundingClientRect();
						const asr = assetEl.getBoundingClientRect();
						return {
							hasContain: bgEl.classList.contains('modal-background-contain'),
							hasLg: dlg.classList.contains('lg'),
							objectFit: getComputedStyle(imgEl).objectFit,
							bg: { left: bgr.left, right: bgr.right, top: bgr.top, bottom: bgr.bottom, width: bgr.width, height: bgr.height },
							img: { left: imr.left, right: imr.right, top: imr.top, bottom: imr.bottom, width: imr.width, height: imr.height },
							natW: imgEl.naturalWidth,
							natH: imgEl.naturalHeight,
							asset: { left: asr.left, right: asr.right, top: asr.top, bottom: asr.bottom, width: asr.width, height: asr.height },
						};
					})()`, &st)
					return st
				}

				// 1. Small logo (200x80, contain)
				openByTitle("Small")
				st := readState()
				if !st.HasContain {
					t.Errorf("%s small: expected .modal-background-contain", vp.name)
				}
				if st.Img.Width > 201 || st.Img.Height > 81 {
					t.Errorf("%s small: upscaled to %.1fx%.1f (natural 200x80)", vp.name, st.Img.Width, st.Img.Height)
				}
				if math.Abs((st.Img.Width/st.Img.Height)-(st.NatW/st.NatH)) >= 0.05 {
					t.Errorf("%s small: aspect ratio mismatch: %.3f vs %.3f", vp.name, st.Img.Width/st.Img.Height, st.NatW/st.NatH)
				}
				if math.Abs((st.Img.Left-st.BG.Left)-(st.BG.Right-st.Img.Right)) > 1.5 ||
					math.Abs((st.Img.Top-st.BG.Top)-(st.BG.Bottom-st.Img.Bottom)) > 1.5 {
					t.Errorf("%s small: image not centered in modal-background: img=%+v bg=%+v", vp.name, st.Img, st.BG)
				}
				closeModal()

				// 2. Wide logo (1400x209, contain)
				openByTitle("Wide")
				st = readState()
				if !st.HasContain {
					t.Errorf("%s wide: expected .modal-background-contain", vp.name)
				}
				if st.Img.Left < st.BG.Left+14 || st.Img.Right > st.BG.Right-14 {
					t.Errorf("%s wide: image overflows padded modal-background: img=[%.1f, %.1f] bg=[%.1f, %.1f]",
						vp.name, st.Img.Left, st.Img.Right, st.BG.Left, st.BG.Right)
				}
				if math.Abs((st.Img.Left-st.BG.Left)-(st.BG.Right-st.Img.Right)) > 1.5 ||
					math.Abs((st.Img.Top-st.BG.Top)-(st.BG.Bottom-st.Img.Bottom)) > 1.5 {
					t.Errorf("%s wide: image not centered in modal-background: img=%+v bg=%+v", vp.name, st.Img, st.BG)
				}
				if math.Abs((st.Img.Width/st.Img.Height)-(st.NatW/st.NatH)) >= 0.05 {
					t.Errorf("%s wide: aspect ratio mismatch: %.3f vs %.3f", vp.name, st.Img.Width/st.Img.Height, st.NatW/st.NatH)
				}
				closeModal()

				// 3. Tall logo (120x360, contain)
				openByTitle("Tall")
				st = readState()
				if !st.HasContain {
					t.Errorf("%s tall: expected .modal-background-contain", vp.name)
				}
				if st.Img.Width > 121 || st.Img.Height > 361 {
					t.Errorf("%s tall: upscaled to %.1fx%.1f (natural 120x360)", vp.name, st.Img.Width, st.Img.Height)
				}
				if math.Abs((st.Img.Left-st.BG.Left)-(st.BG.Right-st.Img.Right)) > 1.5 {
					t.Errorf("%s tall: image not horizontally centered: img=%+v bg=%+v", vp.name, st.Img, st.BG)
				}
				if math.Abs((st.Img.Width/st.Img.Height)-(st.NatW/st.NatH)) >= 0.05 {
					t.Errorf("%s tall: aspect ratio mismatch: %.3f vs %.3f", vp.name, st.Img.Width/st.Img.Height, st.NatW/st.NatH)
				}
				closeModal()

				// 4. ViewBox-only SVG (contain)
				openByTitle("ViewBox")
				st = readState()
				if !st.HasContain {
					t.Errorf("%s viewbox: expected .modal-background-contain", vp.name)
				}
				if st.Img.Width < 60 || st.Img.Height < 60 {
					t.Errorf("%s viewbox: SVG collapsed to %.1fx%.1f", vp.name, st.Img.Width, st.Img.Height)
				}
				if st.Img.Left < st.BG.Left-1 || st.Img.Right > st.BG.Right+1 {
					t.Errorf("%s viewbox: SVG overflows modal-background: img=[%.1f, %.1f] bg=[%.1f, %.1f]",
						vp.name, st.Img.Left, st.Img.Right, st.BG.Left, st.BG.Right)
				}
				if math.Abs((st.Img.Left-st.BG.Left)-(st.BG.Right-st.Img.Right)) > 1.5 {
					t.Errorf("%s viewbox: SVG not horizontally centered: img=%+v bg=%+v", vp.name, st.Img, st.BG)
				}
				closeModal()

				// 5. Cover item (350x190, cover) after contain item must clear .modal-background-contain
				openByTitle("Cover")
				st = readState()
				if st.HasContain {
					t.Errorf("%s cover: expected .modal-background-contain to be cleared", vp.name)
				}
				if math.Abs(st.Img.Left-st.BG.Left) > 1.5 || math.Abs(st.Img.Right-st.BG.Right) > 1.5 {
					t.Errorf("%s cover: image [%.2f, %.2f] does not span modal-background [%.2f, %.2f]",
						vp.name, st.Img.Left, st.Img.Right, st.BG.Left, st.BG.Right)
				}
				if st.Img.Height < 179 {
					t.Errorf("%s cover: image height %.1f < 179", vp.name, st.Img.Height)
				}
				closeModal()

				// 6. Dual image (background_asset wide-logo + asset small-logo)
				openByTitle("Dual")
				waitImgReady(b, ".modal.show .modal-asset-image")
				st = readState()
				if st.HasContain {
					t.Errorf("%s dual: unexpected .modal-background-contain", vp.name)
				}
				if st.ObjectFit != "cover" {
					t.Errorf("%s dual: background objectFit = %q, want cover", vp.name, st.ObjectFit)
				}
				if math.Abs(st.Img.Left-st.BG.Left) > 1.5 || math.Abs(st.Img.Right-st.BG.Right) > 1.5 || st.Img.Height < 179 {
					t.Errorf("%s dual: background image does not fill modal-background: img=%+v bg=%+v", vp.name, st.Img, st.BG)
				}
				if st.Asset.Width > 201 || st.Asset.Height > 81 {
					t.Errorf("%s dual: asset image upscaled to %.1fx%.1f (natural 200x80)", vp.name, st.Asset.Width, st.Asset.Height)
				}
				if math.Abs((st.Asset.Left-st.BG.Left)-(st.BG.Right-st.Asset.Right)) > 1.5 ||
					math.Abs((st.Asset.Top-st.BG.Top)-(st.BG.Bottom-st.Asset.Bottom)) > 1.5 {
					t.Errorf("%s dual: asset image not centered in modal-background: asset=%+v bg=%+v", vp.name, st.Asset, st.BG)
				}
				closeModal()

				// 7. Direct showModal(..., size: 'lg') without imageFit
				b.Eval(`window.syna.showModal({ title: 'Large', image: '/images/photo-sm.png', size: 'lg' })`, nil)
				b.WaitCount(".modal.show", 1)
				waitModalSettled(b)
				waitImgReady(b, ".modal.show .modal-background-image")
				st = readState()
				if !st.HasLG || st.HasContain {
					t.Errorf("%s direct lg: unexpected classes hasLg=%v hasContain=%v", vp.name, st.HasLG, st.HasContain)
				}
				if math.Abs(st.Img.Left-st.BG.Left) > 1.5 || math.Abs(st.Img.Right-st.BG.Right) > 1.5 {
					t.Errorf("%s direct lg: image [%.2f, %.2f] does not span modal-background [%.2f, %.2f]",
						vp.name, st.Img.Left, st.Img.Right, st.BG.Left, st.BG.Right)
				}
				if vp.name == "desktop" && st.Img.Width < 790 {
					t.Errorf("desktop direct lg: expected image width >= 790, got %.1f", st.Img.Width)
				}
				closeModal()
			})
		}
	})
}

func TestModalWorksSiteWideWithoutPortfolio(t *testing.T) {
	b := newBrowser(t)
	b.SetViewport(1280, 800)
	b.Visit("/docs/")
	b.WaitForResource("syna-main", "script", 10*time.Second)

	var pageInfo struct {
		PortfolioCount int  `json:"portfolioCount"`
		HasModalLink   bool `json:"hasModalLink"`
	}
	b.Eval(`(() => ({
		portfolioCount: document.querySelectorAll('.portfolio-item').length,
		hasModalLink: Array.from(document.querySelectorAll('link[rel="stylesheet"]')).some((l) => l.href.includes('styles/syna/modal')),
	}))()`, &pageInfo)
	if pageInfo.PortfolioCount != 0 {
		t.Fatalf("expected non-portfolio page (/docs/) to have 0 .portfolio-item elements, got %d", pageInfo.PortfolioCount)
	}
	if pageInfo.HasModalLink {
		t.Fatal("did not expect separate styles/syna/modal stylesheet link (should be bundled in base style.css)")
	}

	b.Eval(`(() => {
		const btn = document.createElement('button');
		btn.id = 'e2e-sitewide-modal-trigger';
		btn.textContent = 'Open Modal';
		document.body.appendChild(btn);
		btn.focus();
		window.syna.showModal({
			title: 'Site-Wide Modal',
			subtitle: 'Available everywhere',
			content: '<p>Body text</p>',
			labels: '<span class="badge badge-dark">Global</span>',
			size: 'md',
		});
	})()`, nil)
	b.WaitCount(".modal.show", 1)
	b.WaitHasClass("body", "modal-open")
	b.WaitUntil("site-wide modal transition settles", 5*time.Second, func() (bool, string) {
		var tr, op string
		b.Eval(`getComputedStyle(document.querySelector('.modal.show .modal-dialog')).transform`, &tr)
		b.Eval(`getComputedStyle(document.querySelector('.modal.show')).opacity`, &op)
		return tr == "none" && op == "1", "transform=" + tr + " opacity=" + op
	})
	b.WaitFocused(`.modal.show [data-dismiss="modal"]`)

	var st struct {
		Display      string  `json:"display"`
		Visibility   string  `json:"visibility"`
		Opacity      string  `json:"opacity"`
		HasMD        bool    `json:"hasMd"`
		DialogW      float64 `json:"dialogW"`
		DialogH      float64 `json:"dialogH"`
		BadgeVisible bool    `json:"badgeVisible"`
		BadgeW       float64 `json:"badgeW"`
		BodyContentW float64 `json:"bodyContentW"`
	}
	b.Eval(`(() => {
		const modal = document.querySelector('.modal.show');
		const dlg = modal.querySelector('.modal-dialog');
		const bodyEl = modal.querySelector('.modal-body');
		const badgeEl = bodyEl.querySelector('.badge-container');
		const mcs = getComputedStyle(modal);
		const bcs = getComputedStyle(bodyEl);
		const dr = dlg.getBoundingClientRect();
		const br = badgeEl.getBoundingClientRect();
		return {
			display: mcs.display,
			visibility: mcs.visibility,
			opacity: mcs.opacity,
			hasMd: dlg.classList.contains('md'),
			dialogW: dr.width,
			dialogH: dr.height,
			badgeVisible: !badgeEl.classList.contains('hidden') && br.width > 0 && br.height > 0,
			badgeW: br.width,
			bodyContentW: bodyEl.clientWidth - parseFloat(bcs.paddingLeft) - parseFloat(bcs.paddingRight),
		};
	})()`, &st)
	if st.Display != "flex" || st.Visibility != "visible" || st.Opacity != "1" {
		t.Fatalf("unexpected site-wide modal computed style: %+v", st)
	}
	if !st.HasMD || st.DialogW < 580 || st.DialogW > 620 || st.DialogH <= 0 {
		t.Fatalf("unexpected site-wide modal dialog dimensions: %+v", st)
	}
	if !st.BadgeVisible || math.Abs(st.BadgeW-st.BodyContentW) > 1.5 {
		t.Fatalf("unexpected site-wide modal badge-container state: badgeVisible=%v badgeW=%.2f bodyContentW=%.2f",
			st.BadgeVisible, st.BadgeW, st.BodyContentW)
	}

	b.PressKey("Escape", false)
	b.WaitCount(".modal.show", 0)
	b.WaitNotHasClass("body", "modal-open")
	b.WaitFocused("#e2e-sitewide-modal-trigger")
	b.WaitUntil("hidden modal visibility settles", 5*time.Second, func() (bool, string) {
		var vis string
		b.Eval(`getComputedStyle(document.querySelector('.modal:not(.show)')).visibility`, &vis)
		return vis == "hidden", "visibility=" + vis
	})
}
