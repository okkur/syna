package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEventsFragmentE2E(t *testing.T) {
	t.Run("ExampleSiteShowcaseFetchesAndFiltersMockEvents", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/events/")
		b.WaitCount(".codehosting-event-card", 3)
		var allowlist string
		b.Eval(`(document.querySelector('.codehosting-events') || {}).getAttribute ? document.querySelector('.codehosting-events').getAttribute('data-allowlist') || '' : ''`, &allowlist)
		if allowlist != "release,comment,issue" {
			t.Fatalf("expected data-allowlist=%q, got %q", "release,comment,issue", allowlist)
		}
		b.WaitTextContains(".codehosting-events", "Published release v0.19.0")
		b.WaitTextContains(".codehosting-events", "Commented on #902")
		b.WaitTextContains(".codehosting-events", "Opened issue #902: Filter noisy events")
		b.WaitTextNotContains(".codehosting-events", "Pushed 2 commits")
		b.WaitTextNotContains(".codehosting-events", "Opened pull request")
		b.WaitTextNotContains(".codehosting-events", "Starred")
		b.WaitTextContains("#code-events pre code", `allowlist = ["release", "comment", "issue"]`)
	})

	t.Run("MultiBackendNormalizationAndForgejoRepoFiltering", func(t *testing.T) {
		glSrv := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":1,"action_name":"accepted","target_type":"MergeRequest","target_iid":12,"target_title":"Ship unified events","author":{"username":"glbot"},"created_at":"2026-12-10T00:00:00Z"},
			{"id":2,"action_name":"pushed to","author":{"username":"glbot"},"push_data":{"commit_count":3,"ref":"main","ref_type":"branch","action":"pushed"},"created_at":"2026-12-09T00:00:00Z"},
			{"id":3,"action_name":"created","target_type":"Issue","target_iid":7,"target_title":"Hidden issue","author":{"username":"glbot"},"created_at":"2026-12-08T00:00:00Z"}
		]`))
		fjSrv := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":1,"op_type":"commit_repo","act_user":{"login":"other"},"repo":{"full_name":"acme/other","html_url":"https://fj.example.test/acme/other"},"ref_name":"refs/heads/main","content":"{\"Len\":1}","created":"2026-12-11T00:00:00Z"},
			{"id":2,"op_type":"create_pull_request","act_user":{"login":"alice"},"repo":{"full_name":"acme/target","html_url":"https://fj.example.test/acme/target"},"content":"55|Add Forgejo support","created":"2026-12-10T00:00:00Z"},
			{"id":3,"op_type":"star_repo","act_user":{"login":"bob"},"repo":{"full_name":"acme/target","html_url":"https://fj.example.test/acme/target"},"created":"2026-12-09T00:00:00Z"}
		]`))

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gl.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nallowlist = [\"mr\", \"push\"]\nprepopulate = false\ncache_ttl = 0\n+++\n",
				glSrv,
			),
			"content/_index/fj.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"acme/target\"\nallowlist = [\"pr\"]\nprepopulate = false\ncache_ttl = 0\n+++\n",
				fjSrv,
			),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click("#gl [data-consent-load-once]")
		b.Click("#fj [data-consent-load-once]")
		b.WaitCount("#gl .codehosting-event-card", 2)
		b.WaitTextContains("#gl", "Merged pull request #12: Ship unified events")
		b.WaitTextContains("#gl", "Pushed 3 commits to main")
		b.WaitTextNotContains("#gl", "Hidden issue")

		b.WaitCount("#fj .codehosting-event-card", 1)
		b.WaitTextContains("#fj", "Opened pull request #55: Add Forgejo support")
		b.WaitTextNotContains("#fj", "acme/other")
		b.WaitTextNotContains("#fj", "Starred")
	})

	t.Run("PrepopulatedStaleFallbackAndLiveFalse", func(t *testing.T) {
		var reqCount atomic.Int32
		flakySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			// First request comes from Hugo build-time prepopulation -> 200 OK
			// Subsequent browser requests -> 403 rate limit to trigger stale-data fallback
			if reqCount.Add(1) == 1 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[
					{"id":"1","type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","size":2},"created_at":"2026-12-11T00:00:00Z"}
				]`))
				return
			}
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"rate limit"}`))
		}))
		t.Cleanup(flakySrv.Close)

		var staticHits atomic.Int32
		staticSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			staticHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"id":"2","type":"ReleaseEvent","actor":{"login":"bob"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v1.2.3","html_url":"https://example.test/r/1.2.3"}},"created_at":"2026-12-10T00:00:00Z"}
			]`))
		}))
		t.Cleanup(staticSrv.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/stale.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nbackground = \"dark\"\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				flakySrv.URL,
			),
			"content/_index/static.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nbackground = \"light\"\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\ncache_ttl = 0\n+++\n",
				staticSrv.URL,
			),
		}, httpAllowCfg)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		// live = false renders prepopulated card + cached banner immediately WITHOUT facade and zero browser fetch()
		b.WaitCount("#static [data-consent-facade]", 0)
		b.WaitCount("#static .codehosting-event-card", 1)
		b.WaitCount("#static .codehosting-events__stale", 1)
		b.WaitTextContains("#static", "Published release v1.2.3")
		b.WaitTextContains("#static .codehosting-events__stale", "Showing cached activity from")
		b.WaitTextNotContains("#static .codehosting-events__stale", "live data unavailable")
		if hits := staticHits.Load(); hits != 1 {
			t.Fatalf("expected live=false to make only 1 build-time fetch and 0 browser fetches, got %d", hits)
		}

		// Pre-consent: #stale already showcases the prepopulated card alongside the compact live-updates consent bar with 0 browser fetches.
		b.WaitCount("#stale [data-consent-facade][data-events-live-facade]", 1)
		b.WaitCount("#stale .codehosting-event-card", 1)
		b.WaitTextContains("#stale", "Pushed 2 commits to main")
		if hits := reqCount.Load(); hits != 1 {
			t.Fatalf("expected only 1 build-time fetch on #stale before consent, got %d", hits)
		}

		// Clicking Load live updates hides the bar, hits 403 rate limit, and switches to live-unavailable stale banner.
		b.Click("#stale [data-consent-load-once]")
		b.WaitCount("#stale .codehosting-event-card", 1)
		b.WaitCount("#stale .codehosting-events__stale", 1)
		b.WaitTextContains("#stale", "Pushed 2 commits to main")
		b.WaitTextContains("#stale .codehosting-events__stale", "live data unavailable")
		var staleBarHidden bool
		b.Eval(`getComputedStyle(document.querySelector('#stale [data-events-live-facade]')).display === 'none'`, &staleBarHidden)
		if !staleBarHidden {
			t.Fatal("expected live-updates consent bar to hide after clicking Load live updates")
		}

		var contrast struct {
			DarkStaleRatio      float64 `json:"darkStaleRatio"`
			DarkStaleLinkRatio  float64 `json:"darkStaleLinkRatio"`
			LightStaleRatio     float64 `json:"lightStaleRatio"`
			LightStaleLinkRatio float64 `json:"lightStaleLinkRatio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const calc = el => {
				if (!el) return 0;
				const bg = effectiveBg(el);
				return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
			};
			return {
				darkStaleRatio: calc(document.querySelector('#stale .codehosting-events__stale')),
				darkStaleLinkRatio: calc(document.querySelector('#stale .codehosting-events__stale a')),
				lightStaleRatio: calc(document.querySelector('#static .codehosting-events__stale')),
				lightStaleLinkRatio: calc(document.querySelector('#static .codehosting-events__stale a')),
			};
		})()`, &contrast)
		if contrast.DarkStaleRatio < 4.5 || contrast.DarkStaleLinkRatio < 4.5 ||
			contrast.LightStaleRatio < 4.5 || contrast.LightStaleLinkRatio < 4.5 {
			t.Fatalf("stale banner contrast below WCAG AA 4.5: %+v", contrast)
		}
	})

	t.Run("GatedPrepopulatedShowcaseLiveUpdatesRevocationAndCustomCMP", func(t *testing.T) {
		var buildHits, liveHits, buildAvatarHits, liveAvatarHits atomic.Int32
		var mockURL string
		srvAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.URL.Path == "/avatar.png" {
				if r.Header.Get("User-Agent") == "Syna-Hugo" {
					buildAvatarHits.Add(1)
				} else {
					liveAvatarHits.Add(1)
				}
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(testkit.PNG1x1)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("User-Agent") == "Syna-Hugo" {
				buildHits.Add(1)
				_, _ = w.Write([]byte(fmt.Sprintf(`[
					{"id":"1","type":"PushEvent","actor":{"login":"alice","avatar_url":"%s/avatar.png"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","size":1},"created_at":"2026-12-10T00:00:00Z"}
				]`, mockURL)))
				return
			}
			liveHits.Add(1)
			_, _ = w.Write([]byte(fmt.Sprintf(`[
				{"id":"2","type":"ReleaseEvent","actor":{"login":"bob","avatar_url":"%s/avatar.png"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v2.0.0","html_url":"https://example.test/r/2.0.0"}},"created_at":"2026-12-11T00:00:00Z"}
			]`, mockURL)))
		}))
		t.Cleanup(srvAPI.Close)
		mockURL = srvAPI.URL

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Showcase\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/intro.md": "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Intro\"\n+++\n<a id=\"open-prefs\" href=\"#consent-settings\">Privacy</a>\n",
		}
		surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
		for i, bg := range surfaces {
			files[fmt.Sprintf("content/_index/ev_%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				(i+1)*10, bg, srvAPI.URL,
			)
		}

		srv := buildAndServeE2ESite(t, "", files, httpAllowCfg+"\n[markup.goldmark.renderer]\n  unsafe = true\n[params.privacy]\n  storage_key = \"e2e-ev-showcase\"\n  privacy_policy_url = \"/privacy/\"\n")
		if buildAvatarHits.Load() < 1 {
			t.Fatalf("expected build-time avatar self-hosting hit, got %d", buildAvatarHits.Load())
		}
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 900)
		b.Visit("/")

		checkSelfHostedAvatar := func(label string) {
			t.Helper()
			var av struct {
				Loaded     bool `json:"loaded"`
				SameOrigin bool `json:"sameOrigin"`
			}
			b.Eval(`(() => {
				const img = document.querySelector('#ev_white img.codehosting-event-card__avatar');
				if (!img) return { loaded: false, sameOrigin: false };
				return {
					loaded: Boolean(img.complete && img.naturalWidth > 0),
					sameOrigin: new URL(img.src, window.location.href).origin === window.location.origin,
				};
			})()`, &av)
			if !av.Loaded || !av.SameOrigin {
				t.Fatalf("%s: expected loaded same-origin self-hosted avatar, got %+v", label, av)
			}
		}

		// 1. Pre-consent: prepopulated card #1 visible immediately with live-updates bar and self-hosted avatar; 0 live fetches, 0 external avatar fetches.
		b.WaitCount("#ev_white [data-consent-facade][data-events-live-facade]", 1)
		b.WaitCount("#ev_white .codehosting-event-card", 1)
		b.WaitTextContains("#ev_white", "Pushed 1 commit to main")
		b.WaitTextContains("#ev_white [data-events-live-facade]", "Load live updates")
		b.WaitTextContains("#ev_white [data-events-live-facade]", "Always allow GitHub")
		b.WaitCount("#ev_white img.codehosting-event-card__avatar", 1)
		checkSelfHostedAvatar("pre-consent")
		if liveHits.Load() != 0 || liveAvatarHits.Load() != 0 {
			t.Fatalf("expected 0 pre-consent live/avatar hits, got live=%d avatar=%d", liveHits.Load(), liveAvatarHits.Load())
		}

		// 2. Contrast check across all 6 surfaces for live-updates consent bar and event cards, plus 375px mobile fit.
		for _, bg := range surfaces {
			sel := fmt.Sprintf("#ev_%s", bg)
			var res struct {
				Checked  int      `json:"checked"`
				Failures []string `json:"failures"`
			}
			b.Eval(`((sel) => {`+contrastHelpersJS+`
				let checked = 0;
				const failures = [];
				for (const el of document.querySelectorAll(sel + ' .syna-consent-facade--events-live .syna-consent-facade__notice, ' + sel + ' .syna-consent-facade--events-live .syna-consent-link, ' + sel + ' .syna-consent-facade--events-live .btn, ' + sel + ' .codehosting-event-card a, ' + sel + ' .codehosting-event-card__meta')) {
					const cs = getComputedStyle(el);
					if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
					const rect = el.getBoundingClientRect();
					if (rect.width === 0 && rect.height === 0) continue;
					if (!(el.textContent || '').trim()) continue;
					checked++;
					const bg = effectiveBg(el);
					const fg = blend(parseRGBA(cs.color), bg);
					const r = ratio(fg, bg);
					if (r < 4.5) failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2));
				}
				return { checked, failures };
			})(`+fmt.Sprintf("%q", sel)+`)`, &res)
			if res.Checked == 0 || len(res.Failures) > 0 {
				t.Errorf("%s events live-facade/card contrast failed (checked=%d): %v", bg, res.Checked, res.Failures)
			}
		}

		b.SetViewport(375, 667)
		var mob struct {
			Overflow bool     `json:"overflow"`
			Clipped  []string `json:"clipped"`
		}
		b.Eval(`(() => {
			const clipped = [];
			for (const f of document.querySelectorAll('.syna-consent-facade--events-live')) {
				const fr = f.getBoundingClientRect();
				for (const btn of f.querySelectorAll('.btn')) {
					const br = btn.getBoundingClientRect();
					if (br.bottom > fr.bottom + 2 || br.right > fr.right + 2) {
						clipped.push(btn.textContent.trim());
					}
				}
			}
			return { overflow: document.documentElement.scrollWidth > window.innerWidth, clipped };
		})()`, &mob)
		if mob.Overflow || len(mob.Clipped) > 0 {
			t.Fatalf("mobile live-updates events layout check failed: %+v", mob)
		}
		b.SetViewport(1280, 900)

		// 3. Load once: replaces card #1 with live card #2 and loads live external avatar; does NOT persist across reload.
		b.Click("#ev_white [data-consent-load-once]")
		b.WaitTextContains("#ev_white", "Published release v2.0.0")
		b.WaitCount("#ev_white .codehosting-events__stale", 0)
		b.WaitCount("#ev_white img.codehosting-event-card__avatar", 1)
		var liveAvatarOrigin string
		b.Eval(`new URL(document.querySelector('#ev_white img.codehosting-event-card__avatar').src, window.location.href).origin`, &liveAvatarOrigin)
		if liveAvatarOrigin != mockURL {
			t.Fatalf("expected live avatar src origin %q, got %q", mockURL, liveAvatarOrigin)
		}
		if liveHits.Load() < 1 || liveAvatarHits.Load() < 1 {
			t.Fatalf("expected live and avatar requests after Load live updates, got live=%d avatar=%d", liveHits.Load(), liveAvatarHits.Load())
		}

		prevLive := liveHits.Load()
		prevLiveAvatar := liveAvatarHits.Load()
		b.Visit("/")
		b.WaitCount("#ev_white [data-consent-facade][data-events-live-facade]:not([data-consent-revealed])", 1)
		b.WaitTextContains("#ev_white", "Pushed 1 commit to main")
		b.WaitCount("#ev_white img.codehosting-event-card__avatar", 1)
		checkSelfHostedAvatar("after Load once reload")
		if liveHits.Load() != prevLive || liveAvatarHits.Load() != prevLiveAvatar {
			t.Fatalf("Load once must not persist across reload: live %d->%d avatar %d->%d", prevLive, liveHits.Load(), prevLiveAvatar, liveAvatarHits.Load())
		}

		// 4. Always allow persists across reload (script-order-safe auto-reveal).
		b.Click(`#ev_white [data-consent-allow-service="github"]`)
		b.WaitTextContains("#ev_white", "Published release v2.0.0")
		b.Visit("/")
		b.WaitTextContains("#ev_white", "Published release v2.0.0")
		b.WaitCount("#ev_white img.codehosting-event-card__avatar", 1)
		b.WaitUntil("reloaded live avatar loaded", 0, func() (bool, string) {
			var st struct {
				Loaded bool   `json:"loaded"`
				Origin string `json:"origin"`
			}
			b.Eval(`(() => {
				const img = document.querySelector('#ev_white img.codehosting-event-card__avatar');
				if (!img) return { loaded: false, origin: '' };
				return {
					loaded: Boolean(img.complete && img.naturalWidth > 0),
					origin: new URL(img.src, window.location.href).origin,
				};
			})()`, &st)
			return st.Loaded && st.Origin == mockURL, fmt.Sprintf("loaded=%v origin=%q", st.Loaded, st.Origin)
		})

		// 5. Revoke github in preferences dialog -> restores prepopulated card #1 with self-hosted avatar and re-shows consent bar immediately.
		prevRevokeAvatar := liveAvatarHits.Load()
		b.Click("#open-prefs")
		b.WaitUntil("dialog opens", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.Click(`#syna-consent-dialog [data-consent-service-toggle="github"]`)
		b.Click(`#syna-consent-dialog [data-consent-save]`)
		b.WaitCount("#ev_white [data-consent-facade][data-events-live-facade]:not([data-consent-revealed])", 1)
		b.WaitTextContains("#ev_white", "Pushed 1 commit to main")
		b.WaitTextNotContains("#ev_white", "Published release v2.0.0")
		b.WaitCount("#ev_white img.codehosting-event-card__avatar", 1)
		checkSelfHostedAvatar("after revoke")
		if liveAvatarHits.Load() != prevRevokeAvatar {
			t.Fatalf("revoke must not trigger external avatar fetches: before=%d after=%d", prevRevokeAvatar, liveAvatarHits.Load())
		}
	})

	t.Run("SelfHostMediaFalseStripsPrepopulatedAvatars", func(t *testing.T) {
		var avatarHits atomic.Int32
		var mockURL string
		srvAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.URL.Path == "/avatar.png" {
				avatarHits.Add(1)
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(testkit.PNG1x1)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("User-Agent") == "Syna-Hugo" {
				_, _ = w.Write([]byte(fmt.Sprintf(`[
					{"id":"1","type":"PushEvent","actor":{"login":"alice","avatar_url":"%s/avatar.png"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","size":1},"created_at":"2026-12-10T00:00:00Z"}
				]`, mockURL)))
				return
			}
			_, _ = w.Write([]byte(fmt.Sprintf(`[
				{"id":"2","type":"ReleaseEvent","actor":{"login":"bob","avatar_url":"%s/avatar.png"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v2.0.0","html_url":"https://example.test/r/2.0.0"}},"created_at":"2026-12-11T00:00:00Z"}
			]`, mockURL)))
		}))
		t.Cleanup(srvAPI.Close)
		mockURL = srvAPI.URL

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"NoSelfHost\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/intro.md": "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Intro\"\n+++\n<a id=\"open-prefs\" href=\"#consent-settings\">Privacy</a>\n",
			"content/_index/ev.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				srvAPI.URL,
			),
		}, httpAllowCfg+"\n[markup.goldmark.renderer]\n  unsafe = true\n[params.privacy]\n  self_host_media = false\n  storage_key = \"e2e-ev-noselfhost\"\n")

		if avatarHits.Load() != 0 {
			t.Fatalf("expected 0 build-time avatar hits when self_host_media=false, got %d", avatarHits.Load())
		}

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#ev .codehosting-event-card", 1)
		b.WaitCount("#ev img", 0)
		if avatarHits.Load() != 0 {
			t.Fatalf("expected 0 pre-consent avatar hits when self_host_media=false, got %d", avatarHits.Load())
		}

		// Load once reveals live card #2 and loads live avatar.
		b.Click("#ev [data-consent-load-once]")
		b.WaitTextContains("#ev", "Published release v2.0.0")
		b.WaitCount("#ev img.codehosting-event-card__avatar", 1)
		if avatarHits.Load() < 1 {
			t.Fatalf("expected live avatar fetch after Load once, got %d", avatarHits.Load())
		}

		// Reload -> Always allow -> revoke restores card #1 with external avatar stripped.
		b.Visit("/")
		b.Click(`#ev [data-consent-allow-service="github"]`)
		b.WaitTextContains("#ev", "Published release v2.0.0")
		b.Click("#open-prefs")
		b.WaitUntil("dialog opens", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.Click(`#syna-consent-dialog [data-consent-service-toggle="github"]`)
		b.Click(`#syna-consent-dialog [data-consent-save]`)
		b.WaitTextContains("#ev", "Pushed 1 commit to main")
		b.WaitCount("#ev img", 0)
	})

	t.Run("CustomCMPDeferredLiveRefresh", func(t *testing.T) {
		var liveHits atomic.Int32
		srvAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("User-Agent") == "Syna-Hugo" {
				_, _ = w.Write([]byte(`[
					{"id":"1","type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","size":1},"created_at":"2026-12-10T00:00:00Z"}
				]`))
				return
			}
			liveHits.Add(1)
			_, _ = w.Write([]byte(`[
				{"id":"2","type":"ReleaseEvent","actor":{"login":"bob"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v2.0.0","html_url":"https://example.test/r/2.0.0"}},"created_at":"2026-12-11T00:00:00Z"}
			]`))
		}))
		t.Cleanup(srvAPI.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		customSrv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Custom CMP\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ev.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				srvAPI.URL,
			),
		}, httpAllowCfg+"\n[params.privacy]\n  provider = \"custom\"\n")
		bCustom := testkit.NewSession(t, sharedDriver, customSrv)
		bCustom.Visit("/")
		bCustom.WaitCount("#ev .codehosting-event-card", 1)
		bCustom.WaitTextContains("#ev", "Pushed 1 commit to main")
		bCustom.WaitTextContains("#ev .codehosting-events__stale", "Showing cached activity from")
		if liveHits.Load() != 0 {
			t.Fatalf("expected 0 pre-CMP live hits under provider=custom, got %d", liveHits.Load())
		}
		bCustom.Eval(`(() => {
			const c = document.querySelector('#ev .codehosting-events');
			c.removeAttribute('data-consent-defer');
			document.dispatchEvent(new CustomEvent('syna:consent:reveal', { detail: { container: c } }));
		})()`, nil)
		bCustom.WaitTextContains("#ev", "Published release v2.0.0")
		bCustom.WaitCount("#ev .codehosting-events__stale", 0)
		if liveHits.Load() < 1 {
			t.Fatalf("expected live fetch after simulated CMP activation, got %d", liveHits.Load())
		}
	})

	t.Run("UserModeCachingEmptyXSSEscapingAndErrorFallback", func(t *testing.T) {
		var okHits atomic.Int32
		okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			okHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"id":"1","type":"WatchEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"action":"started"},"created_at":"2026-12-11T00:00:00Z"},
				{"id":"2","type":"PullRequestEvent","actor":{"login":"bob"},"repo":{"name":"okkur/syna"},"payload":{"action":"opened","pull_request":{"number":42,"title":"<img src=x onerror=window.__xss=1>","html_url":"https://example.test/pr/42"}},"created_at":"2026-12-10T00:00:00Z"}
			]`))
		}))
		t.Cleanup(okSrv.Close)

		emptyURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[]`))
		errURL := testkit.StartMockHTTPServer(t, 403, "application/json", []byte(`{"message":"rate limit"}`))

		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ok.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nuser = \"alice\"\napi_url = %q\ncount = 2\ncache_ttl = 60\nprepopulate = false\n+++\n",
				okSrv.URL,
			),
			"content/_index/empty.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 15\nuser = \"nobody\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				emptyURL,
			),
			"content/_index/fail.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				errURL,
			),
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		if hits := okHits.Load(); hits != 0 {
			t.Fatalf("expected 0 pre-consent hits to okSrv, got %d", hits)
		}
		b.Click(`#ok [data-consent-allow-service="github"]`)
		b.WaitCount("#ok .codehosting-event-card", 2)
		b.WaitTextContains("#ok", "Starred okkur/syna")
		b.WaitTextContains("#ok", "<img src=x onerror=window.__xss=1>")
		b.WaitCount("#ok img[onerror]", 0)
		b.WaitCount("#empty .codehosting-events__empty", 1)
		b.WaitTextContains("#empty", "No recent activity found.")
		b.WaitCount("#fail .codehosting-events__error", 1)
		b.WaitTextContains("#fail", "Unable to load recent activity right now.")

		var lightChecks struct {
			EmptyColor    string  `json:"emptyColor"`
			EmptyRatio    float64 `json:"emptyRatio"`
			ErrorColor    string  `json:"errorColor"`
			ErrorRatio    float64 `json:"errorRatio"`
			LinkColor     string  `json:"linkColor"`
			LinkRatio     float64 `json:"linkRatio"`
			FallbackHref  string  `json:"fallbackHref"`
			FallbackRatio float64 `json:"fallbackRatio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const empty = document.querySelector('#empty .codehosting-events__empty');
			const errEl = document.querySelector('#fail .codehosting-events__error');
			const fbLink = document.querySelector('#fail .codehosting-events__error a');
			const link = document.querySelector('#ok .codehosting-event-card a');
			const calc = el => {
				const bg = effectiveBg(el);
				return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
			};
			return {
				emptyColor: getComputedStyle(empty).color,
				emptyRatio: calc(empty),
				errorColor: getComputedStyle(errEl).color,
				errorRatio: calc(errEl),
				linkColor: getComputedStyle(link).color,
				linkRatio: calc(link),
				fallbackHref: fbLink ? fbLink.getAttribute('href') || '' : '',
				fallbackRatio: fbLink ? calc(fbLink) : 0,
			};
		})()`, &lightChecks)
		if lightChecks.EmptyColor != "rgb(33, 37, 41)" || lightChecks.EmptyRatio < 4.5 {
			t.Fatalf("light empty state leaked body.bg-secondary styles: %+v", lightChecks)
		}
		if lightChecks.ErrorColor != "rgb(33, 37, 41)" || lightChecks.ErrorRatio < 4.5 {
			t.Fatalf("light error state leaked body.bg-secondary styles: %+v", lightChecks)
		}
		if lightChecks.LinkColor == "rgb(255, 255, 255)" || lightChecks.LinkRatio < 4.5 {
			t.Fatalf("light event card link contrast/color check failed: %+v", lightChecks)
		}
		if lightChecks.FallbackHref != "https://github.com/okkur/syna" || lightChecks.FallbackRatio < 4.5 {
			t.Fatalf("light error fallback link check failed: %+v", lightChecks)
		}

		var xssTriggered bool
		b.Eval(`Boolean(window.__xss)`, &xssTriggered)
		if xssTriggered {
			t.Fatal("XSS payload executed in events summary")
		}
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected 1 fetch to okSrv before cache, got %d", hits)
		}

		// Revisit should serve from sessionStorage cache without another HTTP request
		b.Visit("/")
		b.WaitCount("#ok .codehosting-event-card", 2)
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected sessionStorage cache hit (1 total request), got %d", hits)
		}
	})

	t.Run("DarkAndColoredBackgroundsKeepHighContrast", func(t *testing.T) {
		okURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":"1","type":"WatchEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"action":"started"},"created_at":"2026-12-11T00:00:00Z"}
		]`))
		emptyURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[]`))
		errURL := testkit.StartMockHTTPServer(t, 403, "application/json", []byte(`{"message":"rate limit"}`))

		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
		}
		weight := 10
		bgs := []string{"secondary", "dark", "black", "primary"}
		for _, bg := range bgs {
			files[fmt.Sprintf("content/_index/ok-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nuser = \"alice\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight, bg, okURL,
			)
			files[fmt.Sprintf("content/_index/empty-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nuser = \"nobody\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight+1, bg, emptyURL,
			)
			files[fmt.Sprintf("content/_index/fail-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight+2, bg, errURL,
			)
			weight += 10
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click(`#ok-secondary [data-consent-allow-service="github"]`)

		for _, bg := range bgs {
			b.WaitCount(fmt.Sprintf("#ok-%s .codehosting-event-card", bg), 1)
			b.WaitCount(fmt.Sprintf("#empty-%s .codehosting-events__empty", bg), 1)
			b.WaitCount(fmt.Sprintf("#fail-%s .codehosting-events__error", bg), 1)

			var res struct {
				LinkColor  string  `json:"linkColor"`
				LinkRatio  float64 `json:"linkRatio"`
				MetaRatio  float64 `json:"metaRatio"`
				EmptyColor string  `json:"emptyColor"`
				EmptyRatio float64 `json:"emptyRatio"`
				ErrorColor string  `json:"errorColor"`
				ErrorRatio float64 `json:"errorRatio"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+fmt.Sprintf(`
				const link = document.querySelector('#ok-%s .codehosting-event-card a');
				const meta = document.querySelector('#ok-%s .codehosting-event-card__meta');
				const empty = document.querySelector('#empty-%s .codehosting-events__empty');
				const errEl = document.querySelector('#fail-%s .codehosting-events__error');
				const calc = el => {
					const bg = effectiveBg(el);
					return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
				};
				return {
					linkColor: getComputedStyle(link).color,
					linkRatio: calc(link),
					metaRatio: meta ? calc(meta) : 0,
					emptyColor: getComputedStyle(empty).color,
					emptyRatio: calc(empty),
					errorColor: getComputedStyle(errEl).color,
					errorRatio: calc(errEl),
				};
			})()`, bg, bg, bg, bg), &res)
			if res.LinkRatio < 4.5 || res.LinkColor == "rgb(255, 255, 255)" {
				t.Errorf("%s event card link contrast check failed: %+v", bg, res)
			}
			if res.MetaRatio < 4.5 {
				t.Errorf("%s event card meta contrast check failed: %+v", bg, res)
			}
			if res.EmptyColor != "rgb(255, 255, 255)" || res.EmptyRatio < 4.5 {
				t.Errorf("%s empty state contrast check failed: %+v", bg, res)
			}
			if res.ErrorColor != "rgb(255, 255, 255)" || res.ErrorRatio < 4.5 {
				t.Errorf("%s error state contrast check failed: %+v", bg, res)
			}
		}
	})

	t.Run("PrepopulatedMatchesLiveUpdateWithoutHydrationDrift", func(t *testing.T) {
		var useCurrent atomic.Bool
		var liveHits atomic.Int32
		mux := http.NewServeMux()
		cors := func(w http.ResponseWriter, r *http.Request) bool {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return true
			}
			if r.Header.Get("User-Agent") != "Syna-Hugo" {
				liveHits.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "public, max-age=300")
			return false
		}
		mux.HandleFunc("/gh/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			if !useCurrent.Load() {
				_, _ = w.Write([]byte(`[{"id":"old","type":"ReleaseEvent","actor":{"login":"stale"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v0.0.1","html_url":"https://example.test/r/0.0.1"}},"created_at":"2026-12-01T00:00:00Z"}]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"id":"1","type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","before":"01cb6040da34b2b7ac6426ee8cd9282ef169f54f","head":"e45242617d318a2601cdc27124a051a80edab555"},"created_at":"2026-12-12T13:53:51Z"},
				{"id":"2","type":"IssueCommentEvent","actor":{"login":"bob"},"repo":{"name":"okkur/syna"},"payload":{"issue":{"number":42,"html_url":"https://example.test/issues/42"},"comment":{"html_url":"javascript:alert(1)"}},"created_at":"2026-12-11T08:05:00Z"},
				{"id":"3","type":"ReleaseEvent","actor":{"login":"carol"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v2.1.0","html_url":"https://example.test/r/2.1.0"}},"created_at":"2026-12-10"}
			]`))
		})
		mux.HandleFunc("/gl/projects/acme%2Fapp/events", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			if !useCurrent.Load() {
				_, _ = w.Write([]byte(`[{"id":1,"action_name":"pushed new","author":{"username":"stale"},"push_data":{"ref_type":"tag","ref":"v0.0.1"},"created_at":"2026-12-01T00:00:00Z"}]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"id":1,"action_name":"pushed to","author":{"username":"glbot"},"push_data":{"commit_count":2,"ref":"refs/heads/main","commit_from":"50d4420237a9de7be1304607147aec22e4a14af7","commit_to":"c5feabde2d8cd023215af4d2ceeb7a64839fc428","commit_title":"Ship compare links\nextra"},"created_at":"2026-12-12T10:20:30Z"},
				{"id":2,"action_name":"pushed new","author":{"username":"glbot"},"push_data":{"ref_type":"tag","ref":"v1.5.0"},"created_at":"2026-12-11T00:00:00Z"},
				{"id":3,"action_name":"accepted","target_type":"MergeRequest","target_iid":7,"target_title":"Match live","author":{"username":"glbot"},"push_data":{},"created_at":"2026-12-10T00:00:00Z"}
			]`))
		})
		mux.HandleFunc("/fj/users/forge/activities/feeds", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			if !useCurrent.Load() {
				_, _ = w.Write([]byte(`[{"id":1,"op_type":"create_pull_request","act_user":{"login":"stale"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"1|Old","created":"2026-12-01T00:00:00Z"}]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"id":1,"op_type":"commit_repo","act_user":{"login":"carol"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"ref_name":"refs/heads/main","content":"{\"Len\":1,\"CompareURL\":\"forge/tool/compare/9cbfd5d54d8d012e4c6775cfea56973d7c1bbd9c...38126a73f8d3effdcd7229321e9cd832268f81ba\",\"HeadCommit\":{\"Sha1\":\"38126a73f8d3effdcd7229321e9cd832268f81ba\",\"Message\":\"Update tag\\nbody\",\"AuthorEmail\":\"secret@example.test\"}}","created":"2026-12-12T14:09:04+01:00"},
				{"id":2,"op_type":"create_pull_request","act_user":{"login":"alice"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"55|   ","created":"2026-12-12T00:00:00Z"},
				{"id":3,"op_type":"create_issue","act_user":{"login":"bob"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"56|Valid title","created":"2026-12-11T00:00:00Z"}
			]`))
		})
		apiSrv := httptest.NewServer(mux)
		t.Cleanup(apiSrv.Close)

		cacheDir := t.TempDir()
		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Parity\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gh.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 5\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/gh",
			),
			"content/_index/gl.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\ncount = 5\nallowlist = [\"push\", \"release\", \"pr\"]\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/gl",
			),
			"content/_index/fj.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 30\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\ncount = 5\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/fj",
			),
		}

		// Warm persistent cache with stale data, then rebuild with current data using the same cacheDir (no --ignoreCache).
		_ = testkit.BuildSite(t, files, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
		useCurrent.Store(true)
		pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir), testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		type cardSnap struct {
			Icon      string `json:"icon"`
			Href      string `json:"href"`
			Summary   string `json:"summary"`
			SHA       string `json:"sha"`
			Detail    string `json:"detail"`
			Date      string `json:"date"`
			Datetime  string `json:"datetime"`
			DateTitle string `json:"dateTitle"`
			MetaHTML  string `json:"metaHTML"`
			MetaText  string `json:"metaText"`
			Avatar    string `json:"avatar"`
		}
		snapshotJS := `(sel) => Array.from(document.querySelectorAll(sel + ' .codehosting-event-card')).map((card) => {
			const iconEl = card.querySelector('i[aria-hidden="true"]');
			const titleEl = card.querySelector('a.font-weight-bold, span.font-weight-bold');
			const shaEl = card.querySelector('.codehosting-event-card__sha');
			const detailEl = card.querySelector('.codehosting-event-card__detail');
			const timeEl = card.querySelector('time');
			const dateEl = card.querySelector('small');
			const metaEl = card.querySelector('.codehosting-event-card__meta');
			const img = card.querySelector('img.codehosting-event-card__avatar');
			return {
				icon: iconEl ? iconEl.className : '',
				href: titleEl && titleEl.tagName === 'A' ? (titleEl.getAttribute('href') || '') : '',
				summary: titleEl ? titleEl.textContent : '',
				sha: shaEl ? shaEl.textContent : '',
				detail: detailEl ? detailEl.textContent : '',
				date: dateEl ? dateEl.textContent : '',
				datetime: timeEl ? (timeEl.getAttribute('datetime') || '') : '',
				dateTitle: timeEl ? (timeEl.getAttribute('title') || '') : '',
				metaHTML: metaEl ? metaEl.innerHTML : '',
				metaText: metaEl ? metaEl.textContent : '',
				avatar: img ? [img.getAttribute('alt') || '', img.getAttribute('width') || '', img.getAttribute('height') || ''].join('|') : '',
			};
		})`

		for _, id := range []string{"gh", "gl", "fj"} {
			sel := "#" + id
			var before []cardSnap
			b.Eval(`(`+snapshotJS+`)(`+fmt.Sprintf("%q", sel)+`)`, &before)
			if len(before) == 0 {
				t.Fatalf("%s expected prepopulated SSR event cards before live update", sel)
			}
			prevLive := liveHits.Load()
			b.Click(sel + " [data-consent-load-once]")
			b.WaitUntil(sel+" live fetch completes", 0, func() (bool, string) {
				var revealed bool
				b.Eval(`Boolean(document.querySelector('`+sel+` [data-events-live-facade][data-consent-revealed="true"]'))`, &revealed)
				return revealed && liveHits.Load() > prevLive, fmt.Sprintf("revealed=%v liveHits=%d->%d", revealed, prevLive, liveHits.Load())
			})
			// Wait a tick for fetch promise microtasks to render updated cards.
			b.Eval(`new Promise(r => setTimeout(r, 150))`, nil)
			var after []cardSnap
			b.Eval(`(`+snapshotJS+`)(`+fmt.Sprintf("%q", sel)+`)`, &after)
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("%s prepopulated SSR events differed from live update:\n  before: %#v\n  after:  %#v", sel, before, after)
			}
		}
	})

	t.Run("OutOfOrderEventsSortedDescendingWithSSRAndLiveParity", func(t *testing.T) {
		var liveHits atomic.Int32
		mux := http.NewServeMux()
		cors := func(w http.ResponseWriter, r *http.Request) bool {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return true
			}
			if r.Header.Get("User-Agent") != "Syna-Hugo" {
				liveHits.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			return false
		}
		mux.HandleFunc("/gh/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			_, _ = w.Write([]byte(`[
				{"id":"1","type":"PushEvent","actor":{"login":"old"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/old","size":1},"created_at":"2027-01-01T12:41:07Z"},
				{"id":"2","type":"PushEvent","actor":{"login":"newest"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/newest","size":1},"created_at":"2027-01-01T13:53:51Z"},
				{"id":"3","type":"PushEvent","actor":{"login":"yesterday"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/yesterday","size":1},"created_at":"2026-12-31T19:20:49Z"},
				{"id":"4","type":"IssuesEvent","actor":{"login":"iss"},"repo":{"name":"okkur/syna"},"payload":{"action":"opened","issue":{"number":99,"title":"Newer issue","html_url":"https://example.test/issues/99"}},"created_at":"2027-01-01T12:49:59Z"},
				{"id":"5","type":"PushEvent","actor":{"login":"second"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/second","size":1},"created_at":"2027-01-01T12:50:05Z"}
			]`))
		})
		mux.HandleFunc("/fj/users/forge/activities/feeds", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			_, _ = w.Write([]byte(`[
				{"id":1,"op_type":"create_issue","act_user":{"login":"inv"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"1|Invalid date","created":"2027-02-31T10:00:00Z"},
				{"id":2,"op_type":"create_issue","act_user":{"login":"tz"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"2|TZ plus one","created":"2027-01-01T14:09:04+01:00"},
				{"id":3,"op_type":"create_issue","act_user":{"login":"t1"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"3|Tie first","created":"2027-01-01T13:53:51Z"},
				{"id":4,"op_type":"create_issue","act_user":{"login":"t2"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"4|Tie second","created":"2027-01-01T13:53:51Z"},
				{"id":5,"op_type":"create_issue","act_user":{"login":"miss"},"repo":{"full_name":"forge/tool","html_url":"https://fj.example.test/forge/tool"},"content":"5|Missing date","created":""}
			]`))
		})
		apiSrv := httptest.NewServer(mux)
		t.Cleanup(apiSrv.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Sort\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gh.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 3\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/gh",
			),
			"content/_index/fj.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\ncount = 5\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/fj",
			),
		}, httpAllowCfg)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		readTitles := func(sel string) []string {
			var titles []string
			b.Eval(`Array.from(document.querySelectorAll('`+sel+` .codehosting-event-card .font-weight-bold')).map(el => el.textContent)`, &titles)
			return titles
		}

		wantGH := []string{
			"Pushed 1 commit to newest",
			"Pushed 1 commit to second",
			"Opened issue #99: Newer issue",
		}
		wantFJ := []string{
			"Opened issue #3: Tie first",
			"Opened issue #4: Tie second",
			"Opened issue #2: TZ plus one",
			"Opened issue #1: Invalid date",
			"Opened issue #5: Missing date",
		}

		if got := readTitles("#gh"); !reflect.DeepEqual(got, wantGH) {
			t.Fatalf("#gh SSR order = %#v, want %#v", got, wantGH)
		}
		if got := readTitles("#fj"); !reflect.DeepEqual(got, wantFJ) {
			t.Fatalf("#fj SSR order = %#v, want %#v", got, wantFJ)
		}

		for _, tc := range []struct {
			sel  string
			want []string
		}{
			{"#gh", wantGH},
			{"#fj", wantFJ},
		} {
			prev := liveHits.Load()
			b.Click(tc.sel + " [data-consent-load-once]")
			b.WaitUntil(tc.sel+" live fetch completes", 0, func() (bool, string) {
				var revealed bool
				b.Eval(`Boolean(document.querySelector('`+tc.sel+` [data-events-live-facade][data-consent-revealed="true"]'))`, &revealed)
				return revealed && liveHits.Load() > prev, fmt.Sprintf("revealed=%v liveHits=%d->%d", revealed, prev, liveHits.Load())
			})
			b.Eval(`new Promise(r => setTimeout(r, 150))`, nil)
			if got := readTitles(tc.sel); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s live order = %#v, want %#v", tc.sel, got, tc.want)
			}
		}
	})

	t.Run("PushDetailsContrastMobileXSSAndGermanPushRef", func(t *testing.T) {
		glPushURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":1,"action_name":"pushed to","author":{"username":"glbot"},"push_data":{"commit_count":2,"ref":"main","ref_type":"branch","action":"pushed","commit_from":"50d4420237a9de7be1304607147aec22e4a14af7","commit_to":"c5feabde2d8cd023215af4d2ceeb7a64839fc428","commit_title":"Refine push card layout and badge contrast"},"created_at":"2027-01-01T13:53:51Z"}
		]`))
		xssURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":1,"op_type":"commit_repo","act_user":{"login":"eve"},"repo":{"full_name":"acme/tool","html_url":"https://fj.example.test/acme/tool"},"ref_name":"refs/heads/main","content":"{\"Len\":1,\"CompareURL\":\"javascript:alert(1)\",\"HeadCommit\":{\"Sha1\":\"38126a73f8d3effdcd7229321e9cd832268f81ba\",\"Message\":\"<img src=x onerror=window.__pushXss=1>\"}}","created":"2027-01-01T12:00:00Z"}
		]`))
		deURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":"1","type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","before":"01cb6040da34b2b7ac6426ee8cd9282ef169f54f","head":"e45242617d318a2601cdc27124a051a80edab555"},"created_at":"2027-01-01T13:53:51Z"}
		]`))

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		deCfg := httpAllowCfg + "\n[languages.en]\n  locale = \"en-US\"\n  weight = 1\n  contentDir = \"content/en\"\n[languages.de]\n  locale = \"de-DE\"\n  weight = 2\n  contentDir = \"content/de\"\n"
		files := map[string]string{
			"content/en/_index.md":       "+++\ntitle = \"PushDetails\"\n+++\n",
			"content/en/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/en/_index/xss.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 5\nbackground = \"light\"\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"acme/tool\"\ncache_ttl = 0\n+++\n",
				xssURL,
			),
			"content/de/_index.md":       "+++\ntitle = \"Ereignisse\"\n+++\n",
			"content/de/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/de/_index/ev.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				deURL,
			),
		}
		surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
		for i, bg := range surfaces {
			files[fmt.Sprintf("content/en/_index/ev_%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\ncache_ttl = 0\n+++\n",
				(i+1)*10, bg, glPushURL,
			)
		}

		srv := buildAndServeE2ESite(t, "", files, deCfg)
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 900)
		b.Visit("/")

		// Contrast across all 6 surfaces for SHA badge, commit detail, and minute-precision date.
		for _, bg := range surfaces {
			sel := fmt.Sprintf("#ev_%s", bg)
			var res struct {
				Checked  int      `json:"checked"`
				Failures []string `json:"failures"`
			}
			b.Eval(`((sel) => {`+contrastHelpersJS+`
				let checked = 0;
				const failures = [];
				for (const el of document.querySelectorAll(sel + ' .codehosting-event-card__sha, ' + sel + ' .codehosting-event-card__detail, ' + sel + ' .codehosting-event-card__date')) {
					const cs = getComputedStyle(el);
					const bg = effectiveBg(el);
					const fg = blend(parseRGBA(cs.color), bg);
					const r = ratio(fg, bg);
					checked++;
					if (r < 4.5) failures.push(el.className + ' ratio=' + r.toFixed(2) + ' fg=' + cs.color);
				}
				return { checked, failures };
			})(`+fmt.Sprintf("%q", sel)+`)`, &res)
			if res.Checked != 3 || len(res.Failures) > 0 {
				t.Errorf("%s push card detail contrast failed (checked=%d): %v", bg, res.Checked, res.Failures)
			}
		}

		// XSS escaping & rejected javascript: CompareURL.
		b.WaitTextContains("#xss .codehosting-event-card__detail", "<img src=x onerror=window.__pushXss=1>")
		b.WaitCount("#xss img[onerror]", 0)
		var xssState struct {
			Ran  bool   `json:"ran"`
			Href string `json:"href"`
		}
		b.Eval(`({
			ran: Boolean(window.__pushXss),
			href: (document.querySelector('#xss .codehosting-event-card a.font-weight-bold') || {}).getAttribute ? document.querySelector('#xss .codehosting-event-card a.font-weight-bold').getAttribute('href') : '',
		})`, &xssState)
		if xssState.Ran || xssState.Href != "https://fj.example.test/acme/tool/commit/38126a73f8d3effdcd7229321e9cd832268f81ba" {
			t.Fatalf("unexpected XSS / CompareURL fallback state: %+v", xssState)
		}

		// Mobile 375px overflow check.
		b.SetViewport(375, 667)
		var overflow bool
		b.Eval(`document.documentElement.scrollWidth > window.innerWidth`, &overflow)
		if overflow {
			t.Fatal("push event card with SHA badge, commit subject, and HH:MM timestamp overflowed 375px viewport")
		}

		// Localized German push_ref string.
		b.SetViewport(1280, 900)
		b.Visit("/de/")
		b.WaitTextContains("#ev .codehosting-event-card a.font-weight-bold", "Nach main gepusht")
		b.WaitTextContains("#ev .codehosting-event-card__sha", "01cb604…e452426")
		b.WaitTextContains("#ev .codehosting-event-card__date time", "2027-01-01 13:53")
	})
}
