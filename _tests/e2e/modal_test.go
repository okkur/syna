package e2e

import (
	"slices"
	"testing"
	"time"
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
	var assetHasSrc bool
	b.Eval(`document.querySelector('.modal.show .modal-asset-image').hasAttribute('src')`, &assetHasSrc)
	if assetHasSrc {
		t.Fatal(".modal-asset-image should not retain src when background image is shown")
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
		ModalImgSrc  int  `json:"modalImgSrc"`
		EmptyImgSrc  int  `json:"emptyImgSrc"`
		IconNoInvert bool `json:"iconNoInvert"`
	}
	b.Eval(`({
		modalImgSrc: document.querySelectorAll('.modal img[src]').length,
		emptyImgSrc: document.querySelectorAll('img[src=""]').length,
		iconNoInvert: Boolean(document.querySelector('.modal.show .icon-container .fa-github:not(.fa-inverse)'))
	})`, &modalState)
	if modalState.ModalImgSrc != 0 || modalState.EmptyImgSrc != 0 || !modalState.IconNoInvert {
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

	// Keyboard Enter on .portfolio-item.has-modal opens the modal.
	b.Eval(`document.querySelector('.portfolio-item.has-modal').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))`, nil)
	b.WaitCount(".modal.show", 1)
	b.Eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`, nil)
	b.WaitCount(".modal.show", 0)
}
