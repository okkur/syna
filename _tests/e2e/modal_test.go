package e2e

import (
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

	b.Eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`, nil)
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
	b.Eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`, nil)
	b.WaitCount(".modal.show", 0)
	var restoredAfterDouble bool
	b.Eval(`document.activeElement === document.getElementById('e2e-modal-trigger')`, &restoredAfterDouble)
	if !restoredAfterDouble {
		t.Fatal("focus was not restored to original trigger after calling showModal twice")
	}

	// Keyboard Enter on .portfolio-item.has-modal opens the modal.
	b.Eval(`document.querySelector('.portfolio-item.has-modal').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))`, nil)
	b.WaitCount(".modal.show", 1)
	b.Eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`, nil)
	b.WaitCount(".modal.show", 0)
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
			"[background]\n  image = \"bg.png\"\n  text = \"Office Backdrop\"\n" +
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
		b.Eval(`document.querySelectorAll('.portfolio-item.has-modal')[1].click()`, nil)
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
			t.Fatalf("expected portfolio.css without modal.css on static-only portfolio page, got %+v", st)
		}
	})
}

func TestModalFocusTrapAndAriaModal(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/portfolio/")
	b.WaitForResource("syna-portfolio", "script", 10*time.Second)

	b.Focus(".portfolio-item.has-modal")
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

	// Add a second focusable control inside the modal body so Tab cycles through multiple elements.
	b.Eval(`(() => {
		const a = document.createElement('a');
		a.href = '#trap-test';
		a.textContent = 'Trap link';
		document.querySelector('.modal.show .modal-body').appendChild(a);
	})()`, nil)

	for i := 0; i < 3; i++ {
		b.PressKey("Tab", false)
		var inside bool
		b.Eval(`document.querySelector('.modal.show').contains(document.activeElement)`, &inside)
		if !inside {
			t.Fatalf("Tab #%d escaped modal focus trap", i+1)
		}
	}
	for i := 0; i < 2; i++ {
		b.PressKey("Tab", true)
		var inside bool
		b.Eval(`document.querySelector('.modal.show').contains(document.activeElement)`, &inside)
		if !inside {
			t.Fatalf("Shift+Tab #%d escaped modal focus trap", i+1)
		}
	}

	b.PressKey("Escape", false)
	b.WaitCount(".modal.show", 0)
}
