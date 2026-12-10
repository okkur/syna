package e2e

import "testing"

func TestGeneralJS(t *testing.T) {
	t.Run("OpenAndCloseDropdowns", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/general/")

		var parentShow bool
		b.Eval("document.querySelector('#dropdown .dropdown-toggle').parentElement.classList.contains('show')", &parentShow)
		if parentShow {
			t.Fatal("expected dropdown parent not to have .show initially")
		}

		b.Click("#dropdown .dropdown-toggle")
		b.WaitUntil("dropdown parent and menu have .show", 0, func() (bool, string) {
			var st struct {
				Parent bool `json:"parent"`
				Menu   bool `json:"menu"`
			}
			b.Eval(`(() => {
				const p = document.querySelector('#dropdown .dropdown-toggle').parentElement;
				return { parent: p.classList.contains('show'), menu: p.querySelector('.dropdown-menu').classList.contains('show') };
			})()`, &st)
			return st.Parent && st.Menu, "dropdown not open"
		})

		b.Click("#dropdown .dropdown-toggle")
		b.WaitUntil("dropdown parent and menu lack .show", 0, func() (bool, string) {
			var st struct {
				Parent bool `json:"parent"`
				Menu   bool `json:"menu"`
			}
			b.Eval(`(() => {
				const p = document.querySelector('#dropdown .dropdown-toggle').parentElement;
				return { parent: p.classList.contains('show'), menu: p.querySelector('.dropdown-menu').classList.contains('show') };
			})()`, &st)
			return !st.Parent && !st.Menu, "dropdown still open"
		})
	})

	t.Run("SelectItemFromDropdown", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/general/")

		var parentShow bool
		b.Eval("document.querySelector('#dropdown .dropdown-toggle').parentElement.classList.contains('show')", &parentShow)
		if parentShow {
			t.Fatal("expected dropdown parent not to have .show initially")
		}

		b.Click("#dropdown .dropdown-toggle")
		b.WaitTextEquals("#dropdown .dropdown-toggle", "$")
		b.Click("#dropdown .currency-menu .dropdown-item:nth-child(2)")

		b.WaitUntil("dropdown closes after item selection", 0, func() (bool, string) {
			var st struct {
				Parent bool `json:"parent"`
				Menu   bool `json:"menu"`
			}
			b.Eval(`(() => {
				const p = document.querySelector('#dropdown .dropdown-toggle').parentElement;
				return { parent: p.classList.contains('show'), menu: p.querySelector('.dropdown-menu').classList.contains('show') };
			})()`, &st)
			return !st.Parent && !st.Menu, "dropdown still open"
		})

		b.WaitTextEquals("#dropdown .dropdown-toggle", "€")
		b.WaitAttr("#dropdown .dropdown-toggle", "data-value", "eur")
	})

	t.Run("SelectButtonsInButtonGroup", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/general/")

		b.WaitHasClass("#button-group .btn-group .btn:nth-child(1)", "active")
		b.WaitNotHasClass("#button-group .btn-group .btn:nth-child(2)", "active")
		b.WaitCount("#button-group .btn-group .btn.active", 1)

		b.Click("#button-group .btn-group .btn:nth-child(2)")

		b.WaitNotHasClass("#button-group .btn-group .btn:nth-child(1)", "active")
		b.WaitHasClass("#button-group .btn-group .btn:nth-child(2)", "active")
		b.WaitCount("#button-group .btn-group .btn.active", 1)

		// Real coordinate mouse click tests pointer-events: none on the overlaid <input>.
		b.ClickTopLeft("#button-group .btn-group .btn:nth-child(3)")
		b.WaitNotHasClass("#button-group .btn-group .btn:nth-child(2)", "active")
		b.WaitHasClass("#button-group .btn-group .btn:nth-child(3)", "active")
		b.WaitCount("#button-group .btn-group .btn.active", 1)
	})
}
