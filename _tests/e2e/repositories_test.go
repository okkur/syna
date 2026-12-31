package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestRepositoriesFragmentVisualsAndContrastE2E(t *testing.T) {
	t.Run("ExampleSiteShowcaseAndDevColors", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(1280, 900)

		for _, route := range []string{"/fragments/repositories/", "/dev/colors/dev-repositories/"} {
			b.Visit(route)

			var res struct {
				CardCount int      `json:"cardCount"`
				Failures  []string `json:"failures"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+`
				const failures = [];
				const cards = Array.from(document.querySelectorAll('.repositories .repository .card'));
				for (const [idx, card] of cards.entries()) {
					const sec = card.closest('section');
					const label = (sec && sec.id ? '#' + sec.id : 'card') + '[' + idx + ']';
					const titleEl = card.querySelector('.card-title');
					const titleLink = card.querySelector('a.repository-title-link');
					const starLink = card.querySelector('a.repository-stars');
					const badges = Array.from(card.querySelectorAll('.repository-language.badge.badge-primary'));
					const badge = badges[0];
					const badgeTexts = badges.map(el => el.textContent.trim()).join(',');
					const desc = card.querySelector('.card-text');
					const updated = card.querySelector('.repository-updated');

					if (badgeTexts !== 'HTML,CSS,Go') {
						failures.push(label + ': expected top 3 badges HTML,CSS,Go, got ' + badgeTexts);
					}

					for (const [name, link] of [['titleLink', titleLink], ['starLink', starLink]]) {
						if (!link) {
							failures.push(label + ': missing ' + name);
							continue;
						}
						const href = link.getAttribute('href') || '';
						if (!/^https?:\/\//.test(href)) {
							failures.push(label + ': invalid ' + name + ' href=' + href);
						}
						if (link.getAttribute('target') !== '_blank' || link.getAttribute('rel') !== 'noopener noreferrer') {
							failures.push(label + ': ' + name + ' missing target/rel');
						}
					}

					if (!titleEl || !badge) {
						failures.push(label + ': missing titleEl or language badge');
					} else {
						const titleRect = titleEl.getBoundingClientRect();
						const badgeRect = badge.getBoundingClientRect();
						if (badgeRect.top < titleRect.bottom - 1) {
							failures.push(label + ': badge not below title (badgeTop=' + badgeRect.top.toFixed(1) + ' titleBottom=' + titleRect.bottom.toFixed(1) + ')');
						}
						if (Math.abs(badgeRect.left - titleRect.left) > 2) {
							failures.push(label + ': badge not left-aligned with title (badgeLeft=' + badgeRect.left.toFixed(1) + ' titleLeft=' + titleRect.left.toFixed(1) + ')');
						}
						if (desc) {
							const descRect = desc.getBoundingClientRect();
							if (badgeRect.bottom > descRect.top + 1) {
								failures.push(label + ': badge overlaps description (badgeBottom=' + badgeRect.bottom.toFixed(1) + ' descTop=' + descRect.top.toFixed(1) + ')');
							}
						}
					}

					if (!updated || !desc) {
						failures.push(label + ': missing updated or description');
					} else {
						const updatedStyle = getComputedStyle(updated);
						const bodyStyle = getComputedStyle(desc);
						const updatedSize = parseFloat(updatedStyle.fontSize);
						const bodySize = parseFloat(bodyStyle.fontSize);
						if (!(updatedSize < bodySize)) {
							failures.push(label + ': updated font-size (' + updatedSize + ') not smaller than body (' + bodySize + ')');
						}
						const updatedRect = updated.getBoundingClientRect();
						const descRect = desc.getBoundingClientRect();
						if (updatedRect.top < descRect.bottom - 1) {
							failures.push(label + ': updated not below description (updatedTop=' + updatedRect.top.toFixed(1) + ' descBottom=' + descRect.bottom.toFixed(1) + ')');
						}
						if (updatedStyle.color === 'rgb(33, 37, 41)') {
							failures.push(label + ': updated color is default dark body text rgb(33, 37, 41)');
						}
					}

					for (const [name, el] of [['titleLink', titleLink], ['updated', updated]]) {
						if (!el) continue;
						const bg = effectiveBg(el);
						const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
						const r = ratio(fg, bg);
						if (r < 4.5) {
							failures.push(label + ': ' + name + ' contrast ratio=' + r.toFixed(2) + ' < 4.50');
						}
					}
					for (const [bi, bEl] of badges.entries()) {
						const bg = effectiveBg(bEl);
						const fg = blend(parseRGBA(getComputedStyle(bEl).color), bg);
						const r = ratio(fg, bg);
						if (r < 4.5) {
							failures.push(label + ': badge[' + bi + '] contrast ratio=' + r.toFixed(2) + ' < 4.50');
						}
					}
				}
				return { cardCount: cards.length, failures };
			})()`, &res)

			if route == "/dev/colors/dev-repositories/" && res.CardCount < 5 {
				t.Fatalf("%s: expected at least 5 dev-color repository cards, got %d", route, res.CardCount)
			}
			if route == "/fragments/repositories/" && res.CardCount < 1 {
				t.Fatalf("%s: expected at least 1 repository card, got %d", route, res.CardCount)
			}
			if len(res.Failures) > 0 {
				t.Fatalf("%s visual/contrast failures:\n%v", route, res.Failures)
			}
		}
	})

	t.Run("MultiLanguageMultiPaletteContrastAndMobileOverflow", func(t *testing.T) {
		mockBody, _ := json.Marshal([]map[string]any{
			{
				"name":             "superlongrepositorynamewithoutanybreaksforlayouttesting",
				"full_name":        "okkur/superlongrepositorynamewithoutanybreaksforlayouttesting",
				"fork":             false,
				"archived":         false,
				"html_url":         "https://example.test/okkur/long-repo",
				"stargazers_count": 30,
				"updated_at":       "2026-03-01T12:00:00Z",
				"language":         "Go",
				"description":      "Single language repository with a long unbroken name",
			},
			{
				"name":             "multi-lang-app",
				"full_name":        "okkur/multi-lang-app",
				"fork":             false,
				"archived":         false,
				"html_url":         "https://example.test/okkur/multi-lang-app",
				"stargazers_count": 20,
				"updated_at":       "2026-02-15T12:00:00Z",
				"description":      "Multiple language badges repository",
			},
			{
				"name":             "minimal-repo",
				"full_name":        "okkur/minimal-repo",
				"fork":             false,
				"archived":         false,
				"html_url":         "https://example.test/okkur/minimal-repo",
				"stargazers_count": 10,
				"updated_at":       "2026-01-10T12:00:00Z",
			},
		})
		mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/repos/okkur/superlongrepositorynamewithoutanybreaksforlayouttesting/languages":
				_, _ = w.Write([]byte(`{"Go":90000}`))
			case "/repos/okkur/multi-lang-app/languages":
				_, _ = w.Write([]byte(`{"TypeScript":55000,"CSS":25000,"HTML":12000,"Shell":3000,"Makefile":200}`))
			case "/repos/okkur/minimal-repo/languages":
				_, _ = w.Write([]byte(`{}`))
			default:
				_, _ = w.Write(mockBody)
			}
		}))
		t.Cleanup(mockSrv.Close)
		mockBase := mockSrv.URL
		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

		palettes := []struct {
			name      string
			primary   string
			secondary string
		}{
			{"lightCustom", "#ffe066", "#e2e8f0"},
			{"darkCustom", "#002244", "#0f172a"},
		}
		surfaces := []string{"white", "light", "primary", "secondary", "dark", "black"}

		for _, pal := range palettes {
			pal := pal
			t.Run(pal.name, func(t *testing.T) {
				files := map[string]string{
					"content/_index.md":       "+++\ntitle = \"Repositories Palette\"\n+++\n",
					"content/_index/index.md": "+++\nheadless = true\n+++\n",
				}
				for i, s := range surfaces {
					files[fmt.Sprintf("content/_index/repos-%s.md", s)] = fmt.Sprintf(
						"+++\nfragment = \"repositories\"\nweight = %d\nbackground = %q\nuser = \"okkur\"\napi_url = %q\ncount = 3\n+++\n",
						(i+1)*10, s, mockBase,
					)
				}
				extraCfg := fmt.Sprintf("%s\n[params.colors]\n  primary = %q\n  secondary = %q\n", httpAllowCfg, pal.primary, pal.secondary)
				srv := buildAndServeE2ESite(t, "", files, extraCfg)

				b := testkit.NewSession(t, sharedDriver, srv)
				b.SetViewport(1280, 900)
				b.Visit("/")

				var res struct {
					SurfaceCount int      `json:"surfaceCount"`
					Checked      int      `json:"checked"`
					Failures     []string `json:"failures"`
				}
				b.Eval(`(() => {`+contrastHelpersJS+`
					const surfaces = ['white', 'light', 'primary', 'secondary', 'dark', 'black'];
					const failures = [];
					let checked = 0;

					for (const s of surfaces) {
						const sec = document.querySelector('#repos-' + s);
						if (!sec) { failures.push(s + ': missing section'); continue; }
						const cards = Array.from(sec.querySelectorAll('.repositories .repository .card'));
						if (cards.length !== 3) {
							failures.push(s + ': expected 3 cards, got ' + cards.length);
							continue;
						}

						// Multi-language card (second card by star count desc: 20)
						const multiBadges = Array.from(cards[1].querySelectorAll('.repository-languages .repository-language'));
						const badgeTexts = multiBadges.map(el => el.textContent.trim()).join(',');
						if (badgeTexts !== 'TypeScript,CSS,HTML') {
							failures.push(s + ': unexpected multi-language badges: ' + badgeTexts);
						}

						// No-language card (third card by star count desc: 10)
						if (cards[2].querySelectorAll('.repository-languages').length !== 0) {
							failures.push(s + ': expected no .repository-languages on minimal-repo');
						}

						for (const [ci, card] of cards.entries()) {
							const prefix = s + '[' + ci + ']';
							const titleLink = card.querySelector('a.repository-title-link');
							const badges = Array.from(card.querySelectorAll('.repository-language'));
							const updated = card.querySelector('.repository-updated');

							const checkContrast = (name, el, min) => {
								if (!el) { failures.push(prefix + ':' + name + ' missing'); return; }
								const bg = effectiveBg(el);
								const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
								const r = ratio(fg, bg);
								checked++;
								if (r < min) {
									failures.push(prefix + ':' + name + ' ratio=' + r.toFixed(2) + ' < ' + min.toFixed(2));
								}
							};

							checkContrast('titleLink', titleLink, 4.5);
							checkContrast('updated', updated, 4.5);
							for (const [bi, badge] of badges.entries()) {
								checkContrast('badge' + bi, badge, 4.5);
							}

							if (titleLink) {
								titleLink.focus();
								const oc = parseRGBA(getComputedStyle(titleLink).outlineColor);
								const sbg = effectiveBg(titleLink);
								const or = ratio(blend(oc, sbg), sbg);
								checked++;
								if (or < 3.0) {
									failures.push(prefix + ':titleFocusOutline ratio=' + or.toFixed(2) + ' < 3.00');
								}
							}
						}
					}
					return { surfaceCount: surfaces.length, checked, failures };
				})()`, &res)

				if res.SurfaceCount != 6 || res.Checked == 0 {
					t.Fatalf("%s: unexpected check counts surfaceCount=%d checked=%d", pal.name, res.SurfaceCount, res.Checked)
				}
				if len(res.Failures) > 0 {
					t.Fatalf("%s failures:\n%v", pal.name, res.Failures)
				}

				b.SetViewport(375, 812)
				var overflow struct {
					ScrollWidth int `json:"scrollWidth"`
					ClientWidth int `json:"clientWidth"`
				}
				b.Eval(`({
					scrollWidth: document.documentElement.scrollWidth,
					clientWidth: document.documentElement.clientWidth
				})`, &overflow)
				if math.Abs(float64(overflow.ScrollWidth-overflow.ClientWidth)) > 0 && overflow.ScrollWidth > overflow.ClientWidth {
					t.Fatalf("%s mobile horizontal overflow: scrollWidth=%d > clientWidth=%d", pal.name, overflow.ScrollWidth, overflow.ClientWidth)
				}
			})
		}
	})
}
