package e2e

import "testing"

func TestEditorJSONSchemaBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/editor/")
	b.WaitCount("#editor [data-portal] form", 1)

	var info struct {
		Legend       string `json:"legend"`
		HasFirstName bool   `json:"hasFirstName"`
		HasLastName  bool   `json:"hasLastName"`
		HasPassword  bool   `json:"hasPassword"`
		HasTel       bool   `json:"hasTel"`
	}
	b.Eval(`(() => ({
		legend: document.querySelector('#editor [data-portal] form legend')?.textContent?.trim() || '',
		hasFirstName: Boolean(document.querySelector('#editor [data-portal] #root_firstName')),
		hasLastName: Boolean(document.querySelector('#editor [data-portal] #root_lastName')),
		hasPassword: Boolean(document.querySelector('#editor [data-portal] input[type="password"]')),
		hasTel: Boolean(document.querySelector('#editor [data-portal] input[type="tel"]')),
	}))()`, &info)
	if info.Legend != "A registration form" || !info.HasFirstName || !info.HasLastName || !info.HasPassword || !info.HasTel {
		t.Fatalf("unexpected editor form state: %+v", info)
	}

	var hasWindowReact bool
	b.Eval(`Boolean(window.React && typeof window.React.createElement === 'function')`, &hasWindowReact)
	if !hasWindowReact {
		t.Fatal("expected window.React to be exposed on editor page")
	}
}
