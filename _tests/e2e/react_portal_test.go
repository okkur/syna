package e2e

import "testing"

func TestReactPortalBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/react-portal/")

	b.WaitCountGreaterThan("#counter [data-portal] button", 0)
	b.WaitTextContains("#counter [data-portal]", "0")

	b.Click("#counter [data-portal] button")
	b.WaitTextContains("#counter [data-portal]", "1")

	b.Click("#counter [data-portal] button")
	b.WaitTextContains("#counter [data-portal]", "2")
}
