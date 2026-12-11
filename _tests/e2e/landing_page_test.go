package e2e

import (
	"slices"
	"testing"
)

func TestLandingPageStructureAndShowcaseModal(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/")

	var order []string
	b.Eval(`Array.from(document.querySelectorAll('body > header.fragment[id], body > section.fragment[id]')).map(el => el.id)`, &order)
	wantOrder := []string{"hero", "overview", "features", "showcase", "cta", "footer"}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("landing page section order = %v, want %v", order, wantOrder)
	}

	b.WaitCount("#features .items-column", 6)
	b.WaitCount("#showcase .portfolio-item.has-modal", 3)

	var ctaHref, overviewHeading string
	b.Eval(`document.querySelector('#cta a.btn')?.getAttribute('href') || ''`, &ctaHref)
	b.Eval(`(document.querySelector('#overview h2')?.textContent || '').trim()`, &overviewHeading)
	if ctaHref == "" || overviewHeading == "" {
		t.Fatalf("expected non-empty #overview heading (%q) and #cta button href (%q)", overviewHeading, ctaHref)
	}

	var firstTitle string
	b.Eval(`(document.querySelector('#showcase .portfolio-item.has-modal .title')?.textContent || '').trim()`, &firstTitle)
	if firstTitle == "" {
		t.Fatal("expected non-empty title on first #showcase modal item")
	}

	b.Click("#showcase .portfolio-item.has-modal")
	b.WaitCount(".modal.show", 1)
	b.WaitTextEquals(".modal.show .title", firstTitle)

	var modalContent string
	b.Eval(`(document.querySelector('.modal.show .modal-body .content')?.textContent || '').trim()`, &modalContent)
	if modalContent == "" {
		t.Fatal("expected non-empty .modal.show .modal-body .content for showcase modal")
	}

	b.Click(`.modal.show [data-dismiss="modal"]`)
	b.WaitCount(".modal.show", 0)
}
