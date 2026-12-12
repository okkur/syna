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

	var showcaseLayout struct {
		Count             int     `json:"count"`
		AllVisibleColor   bool    `json:"allVisibleColor"`
		NoOverlap         bool    `json:"noOverlap"`
		MaxDescHeightDiff float64 `json:"maxDescHeightDiff"`
	}
	b.Eval(`(() => {
		const cards = Array.from(document.querySelectorAll('#showcase .portfolio-item.has-modal'));
		const descHeights = [];
		let allVisibleColor = cards.length === 3;
		let noOverlap = cards.length === 3;
		for (const card of cards) {
			const iconSpan = card.querySelector('.portfolio-icon');
			const iconGlyph = iconSpan && iconSpan.querySelector('i');
			const badges = card.querySelector('.badge-container');
			const descWrap = card.querySelector('.description-container');
			const desc = card.querySelector('.description');
			if (!iconSpan || !iconGlyph || !badges || !descWrap || !desc) {
				allVisibleColor = false;
				noOverlap = false;
				continue;
			}
			const color = getComputedStyle(iconGlyph).color;
			if (color === 'rgb(255, 255, 255)' || color === 'rgba(0, 0, 0, 0)') {
				allVisibleColor = false;
			}
			const iRect = iconSpan.getBoundingClientRect();
			const bRect = badges.getBoundingClientRect();
			const dRect = descWrap.getBoundingClientRect();
			if (iRect.width <= 0 || iRect.height <= 0 || iRect.top < bRect.bottom || iRect.bottom > dRect.top) {
				noOverlap = false;
			}
			descHeights.push(desc.getBoundingClientRect().height);
		}
		const maxDescHeightDiff = descHeights.length ? Math.max(...descHeights) - Math.min(...descHeights) : 999;
		return { count: cards.length, allVisibleColor, noOverlap, maxDescHeightDiff };
	})()`, &showcaseLayout)
	if !showcaseLayout.AllVisibleColor {
		t.Fatalf("expected all #showcase portfolio icons to have visible non-white color, got %+v", showcaseLayout)
	}
	if !showcaseLayout.NoOverlap {
		t.Fatalf("expected #showcase portfolio icons not to overlap badges or descriptions, got %+v", showcaseLayout)
	}
	if showcaseLayout.MaxDescHeightDiff > 1.5 {
		t.Fatalf("expected #showcase description boxes to align in height, max diff = %.2fpx", showcaseLayout.MaxDescHeightDiff)
	}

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
