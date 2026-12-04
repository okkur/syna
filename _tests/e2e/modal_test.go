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
}
