package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestMultiInstanceInteractiveIsolation(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":             "+++\ntitle = \"Multi\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav1.md":        "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Nav1\"\n+++\n",
		"content/_index/nav2.md":        "+++\nfragment = \"nav\"\nweight = 2\n[asset]\n  text = \"Nav2\"\n+++\n",
		"content/_index/faq1.md":        "+++\nfragment = \"faq\"\nweight = 10\ntitle = \"FAQ 1\"\n+++\n",
		"content/_index/faq1/q1.md":     "+++\ntitle = \"Q1\"\nweight = 10\n+++\nAnswer 1\n",
		"content/_index/faq2.md":        "+++\nfragment = \"faq\"\nweight = 20\ntitle = \"FAQ 2\"\n+++\n",
		"content/_index/faq2/q1.md":     "+++\ntitle = \"Q2\"\nweight = 10\n+++\nAnswer 2\n",
		"content/_index/carousel1.md":   "+++\nfragment = \"carousel\"\nweight = 30\nautoplay = false\n+++\n",
		"content/_index/carousel1/s1.md": "+++\ntitle = \"C1S1\"\nweight = 10\n+++\n",
		"content/_index/carousel1/s2.md": "+++\ntitle = \"C1S2\"\nweight = 20\n+++\n",
		"content/_index/carousel2.md":   "+++\nfragment = \"carousel\"\nweight = 40\nautoplay = false\n+++\n",
		"content/_index/carousel2/s1.md": "+++\ntitle = \"C2S1\"\nweight = 10\n+++\n",
		"content/_index/carousel2/s2.md": "+++\ntitle = \"C2S2\"\nweight = 20\n+++\n",
		"content/_index/contact1.md":    "+++\nfragment = \"contact\"\nweight = 50\ntitle = \"Contact 1\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/contact2.md":    "+++\nfragment = \"contact\"\nweight = 60\ntitle = \"Contact 2\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/toc1.md":        "+++\nfragment = \"toc\"\nweight = 70\ntitle = \"TOC 1\"\n+++\n",
		"content/_index/toc2.md":        "+++\nfragment = \"toc\"\nweight = 75\ntitle = \"TOC 2\"\n+++\n",
		"content/_index/editor1/index.md": "+++\nfragment = \"editor\"\nweight = 80\ntitle = \"Editor 1\"\n+++\n",
		"content/_index/editor1/schema.json": `{"type":"object","properties":{"name":{"type":"string"}}}`,
		"content/_index/editor1/ui.json":     `{}`,
		"content/_index/editor2/index.md": "+++\nfragment = \"editor\"\nweight = 85\ntitle = \"Editor 2\"\n+++\n",
		"content/_index/editor2/schema.json": `{"type":"object","properties":{"name":{"type":"string"}}}`,
		"content/_index/editor2/ui.json":     `{}`,
		"content/_index/list1.md":       "+++\nfragment = \"list\"\nweight = 90\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/_index/list2.md":       "+++\nfragment = \"list\"\nweight = 95\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"Post One\"\ndate = \"2025-01-01\"\n+++\nSummary one.\n",
	}, "")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")

	// Verify unique IDs across all multi-instance fragments.
	var dupIDs []string
	b.Eval(`(() => {
		const seen = new Set();
		const dups = [];
		for (const el of document.querySelectorAll('[id]')) {
			if (seen.has(el.id)) dups.push(el.id);
			seen.add(el.id);
		}
		return dups;
	})()`, &dupIDs)
	if len(dupIDs) > 0 {
		t.Fatalf("duplicate IDs on multi-instance page: %v", dupIDs)
	}

	// Expanding FAQ 1 must not expand FAQ 2.
	b.Click(`#faq1 [data-toggle="collapse"]`)
	b.WaitAttr(`#faq1 [data-toggle="collapse"]`, "aria-expanded", "true")
	b.WaitAttr(`#faq2 [data-toggle="collapse"]`, "aria-expanded", "false")

	// Advancing carousel 1 must not advance carousel 2.
	b.Click(`#carousel1 .carousel-control-next`)
	b.WaitHasClass(`#carousel1 .carousel-item:nth-child(2)`, "active")
	b.WaitHasClass(`#carousel2 .carousel-item:nth-child(1)`, "active")

	// Contact forms have distinct form IDs and distinct email field IDs.
	var contactDistinct bool
	b.Eval(`(() => {
		const f1 = document.querySelector('#contact1 form');
		const f2 = document.querySelector('#contact2 form');
		const e1 = f1 && f1.querySelector('input[name="email"]');
		const e2 = f2 && f2.querySelector('input[name="email"]');
		return Boolean(f1 && f2 && e1 && e2 && f1.id !== f2.id && e1.id !== e2.id);
	})()`, &contactDistinct)
	if !contactDistinct {
		t.Fatal("expected distinct form and email input IDs across two contact fragments")
	}

	// Nav collapse targets are distinct.
	var navDistinct bool
	b.Eval(`(() => {
		const t1 = document.querySelector('#nav1 .navbar-toggler');
		const t2 = document.querySelector('#nav2 .navbar-toggler');
		return Boolean(t1 && t2 && t1.getAttribute('data-target') !== t2.getAttribute('data-target'));
	})()`, &navDistinct)
	if !navDistinct {
		t.Fatal("expected distinct collapse data-target across two nav fragments")
	}

	// Collapsible lists have distinct collapse controls and expand independently.
	b.Click(`#list1 .collapse-toggle`)
	b.WaitAttr(`#list1 .collapse-toggle`, "aria-expanded", "true")
	b.WaitAttr(`#list2 .collapse-toggle`, "aria-expanded", "false")
}
