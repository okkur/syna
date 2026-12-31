package e2e

import (
	"fmt"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConsentUIFlowsAcrossTiers(t *testing.T) {
	t.Run("Tier0CleanPageHasZeroBannerAndAssets", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Static\"\n+++\nClean.\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		var present bool
		b.Eval(`Boolean(document.getElementById('syna-consent-banner') || document.getElementById('syna-consent-dialog') || (window.syna && window.syna.consent))`, &present)
		if present {
			t.Fatal("Tier 0 page must not render consent UI or register window.syna.consent")
		}
	})

	t.Run("Tier1NoticeBottomAndTopPersistAcrossReload", func(t *testing.T) {
		for _, pos := range []string{"bottom", "top"} {
			pos := pos
			t.Run(pos, func(t *testing.T) {
				key := "e2e-t1-" + pos
				srv := buildAndServeE2ESite(t, "", map[string]string{
					"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
					"content/_index/index.md":   "+++\nheadless = true\n+++\n",
					"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"T1\"\n+++\nBody.\n",
				}, fmt.Sprintf("\n[params.privacy]\n  notice = true\n  position = %q\n  storage_key = %q\n", pos, key))

				b := testkit.NewSession(t, sharedDriver, srv)
				b.Visit("/")
				b.WaitVisible("#syna-consent-banner")
				b.WaitUntil("tier1 banner positioned at viewport edge", 0, func() (bool, string) {
					var diff float64
					if pos == "bottom" {
						b.Eval(`Math.abs(document.getElementById('syna-consent-banner').getBoundingClientRect().bottom - window.innerHeight)`, &diff)
					} else {
						b.Eval(`Math.abs(document.getElementById('syna-consent-banner').getBoundingClientRect().top)`, &diff)
					}
					return diff <= 2, fmt.Sprintf("edge diff=%.2f", diff)
				})
				b.Click("#syna-consent-banner [data-consent-acknowledge]")
				b.WaitHasClass("#syna-consent-banner", "d-none")
				b.Visit("/")
				b.WaitHasClass("#syna-consent-banner", "d-none")
			})
		}
	})

	t.Run("Tier2RejectDialogSaveChangeDiffAndKeyboard", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"T2\"\n+++\n<a id=\"open-prefs-link\" href=\"#consent-settings\">Manage Privacy</a>\n",
		}, `
[markup.goldmark.renderer]
  unsafe = true

[params.privacy]
  storage_key = "e2e-t2"
  background = "dark"
  privacy_policy_url = "/privacy/"

  [params.privacy.services.demo-svc]
    category = "analytics"
    label = "Demo Analytics"
    provider = "Example Org"
    description = "Measures page views."
`)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitVisible("#syna-consent-banner")
		b.WaitNotHasClass("#syna-consent-banner", "d-none")

		// Reject all hides banner, stores analytics=false, shows revoke button.
		b.Click("#syna-consent-banner [data-consent-reject]")
		b.WaitHasClass("#syna-consent-banner", "d-none")
		b.WaitVisible("#syna-consent-revoke")

		var stored string
		b.Eval(`window.localStorage.getItem('e2e-t2') || ''`, &stored)
		if !strings.Contains(stored, `"analytics":false`) || !strings.Contains(stored, `"demo-svc"`) {
			t.Fatalf("unexpected stored consent after reject: %s", stored)
		}

		// Open dialog via revoke button, toggle analytics on, save, verify event & persistence.
		b.Eval(`window.__consentEvents = []; window.addEventListener('syna:consent:change', (e) => window.__consentEvents.push(e.detail));`, nil)
		b.Click("#syna-consent-revoke")
		b.WaitUntil("dialog opens", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.Click("#syna-consent-cat-analytics")
		b.Click("#syna-consent-dialog [data-consent-save]")
		b.WaitUntil("dialog closes and event fired", 0, func() (bool, string) {
			var res struct {
				Open      bool `json:"open"`
				Analytics bool `json:"analytics"`
				Events    int  `json:"events"`
			}
			b.Eval(`(() => ({
				open: Boolean(document.getElementById('syna-consent-dialog').open),
				analytics: Boolean(window.syna.consent.has('analytics')),
				events: (window.__consentEvents || []).length,
			}))()`, &res)
			return !res.Open && res.Analytics && res.Events == 1, fmt.Sprintf("%+v", res)
		})

		// Open dialog via #consent-settings link and close with Escape.
		b.Click("#open-prefs-link")
		b.WaitUntil("dialog opens from hash link", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.PressKey("Escape", false)
		b.WaitUntil("dialog closes on Escape", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return !open, fmt.Sprintf("open=%v", open)
		})

		// Change-diff reconfirmation: seed older knownGlobalServices and reload.
		b.Eval(`window.localStorage.setItem('e2e-t2', JSON.stringify({
			v: 2, tier: 2, policyVersion: 1, hash: '00000000',
			categories: { necessary: true, analytics: true, external: false },
			services: {},
			knownGlobalServices: ['old-svc']
		}));`, nil)
		b.Visit("/")
		b.WaitVisible("#syna-consent-banner")
		b.WaitNotHasClass("#syna-consent-banner [data-consent-diff]", "d-none")
		b.WaitTextContains("#syna-consent-banner [data-consent-diff]", "Demo Analytics")
	})

	t.Run("BannerContrastAcrossBackgroundPalettes", func(t *testing.T) {
		const contrastCheckJS = `((selectors) => {` + contrastHelpersJS + `
			let checked = 0;
			const failures = [];
			for (const el of document.querySelectorAll(selectors)) {
				const cs = getComputedStyle(el);
				if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
				const rect = el.getBoundingClientRect();
				if (rect.width === 0 && rect.height === 0) continue;
				const txt = (el.textContent || '').trim();
				if (!txt) continue;
				checked++;
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(cs.color), bg);
				const r = ratio(fg, bg);
				const fs = parseFloat(cs.fontSize) || 16;
				const fw = parseInt(cs.fontWeight, 10) || 400;
				const minRatio = (fs >= 24 || (fw >= 700 && fs >= 18.66)) ? 3.0 : 4.5;
				if (r < minRatio) {
					failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2) + ' min=' + minRatio.toFixed(1) + ' text=' + txt.slice(0, 20));
				}
			}
			return { checked, failures };
		})`
		type contrastResult struct {
			Checked  int      `json:"checked"`
			Failures []string `json:"failures"`
		}
		for _, bg := range []string{"dark", "light", "primary", "secondary"} {
			bg := bg
			t.Run(bg, func(t *testing.T) {
				srv := buildAndServeE2ESite(t, "", map[string]string{
					"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
					"content/_index/index.md":   "+++\nheadless = true\n+++\n",
					"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"C\"\n+++\nBody.\n",
				}, fmt.Sprintf("\n[params.privacy]\n  background = %q\n  privacy_policy_url = \"/privacy/\"\n  [params.privacy.services.demo]\n    category = \"analytics\"\n    label = \"Demo\"\n", bg))

				b := testkit.NewSession(t, sharedDriver, srv)
				b.Visit("/")
				b.WaitVisible("#syna-consent-banner")
				var res contrastResult
				b.Eval(contrastCheckJS+`("#syna-consent-banner .btn, #syna-consent-banner .syna-consent-link")`, &res)
				if res.Checked == 0 || len(res.Failures) > 0 {
					t.Fatalf("consent banner bg-%s contrast check failed (checked=%d): %v", bg, res.Checked, res.Failures)
				}
			})
		}
	})
}
