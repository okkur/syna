package e2e

import "testing"

func TestReactPortalBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/react-portal/")

	b.WaitCountGreaterThan("#counter [data-portal] button", 0)
	b.WaitTextEquals("#counter [data-portal] p", "Counter:  0")

	b.Click("#counter [data-portal] button.increment")
	b.WaitTextEquals("#counter [data-portal] p", "Counter:  1")

	b.Click("#counter [data-portal] button.increment")
	b.WaitTextEquals("#counter [data-portal] p", "Counter:  2")

	var hasWindowReact bool
	b.Eval(`Boolean(window.React && typeof window.React.createElement === 'function')`, &hasWindowReact)
	if !hasWindowReact {
		t.Fatal("expected window.React to be exposed on react-portal page")
	}

	// Also verify dev-react-portal renders all 5 color variants via deferred counter.jsx + DOMContentLoaded
	b.Visit("/dev/colors/dev-react-portal/")
	for _, bg := range []string{"white", "light", "secondary", "dark", "primary"} {
		sel := "#counter-" + bg + " [data-portal]"
		b.WaitCountGreaterThan(sel+" button", 0)
		b.WaitTextEquals(sel+" p", "Counter:  0")
	}
}
