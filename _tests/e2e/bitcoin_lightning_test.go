package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func encodeBech32Lnurl(rawURL string) string {
	const charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	gen := []uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	polymod := func(vals []int) uint32 {
		chk := uint32(1)
		for _, v := range vals {
			top := chk >> 25
			chk = ((chk & 0x1ffffff) << 5) ^ uint32(v)
			for i := 0; i < 5; i++ {
				if (top>>uint(i))&1 != 0 {
					chk ^= gen[i]
				}
			}
		}
		return chk
	}

	// Convert 8-bit bytes to 5-bit words
	var words []int
	acc, bits := 0, 0
	for _, b := range []byte(rawURL) {
		acc = (acc << 8) | int(b)
		bits += 8
		for bits >= 5 {
			bits -= 5
			words = append(words, (acc>>bits)&31)
		}
	}
	if bits > 0 {
		words = append(words, (acc<<(5-bits))&31)
	}

	hrp := "lnurl"
	expand := make([]int, 0, len(hrp)*2+1+len(words)+6)
	for i := 0; i < len(hrp); i++ {
		expand = append(expand, int(hrp[i]>>5))
	}
	expand = append(expand, 0)
	for i := 0; i < len(hrp); i++ {
		expand = append(expand, int(hrp[i]&31))
	}
	expand = append(expand, words...)
	expand = append(expand, 0, 0, 0, 0, 0, 0)
	mod := polymod(expand) ^ 1

	var out strings.Builder
	out.WriteString(hrp)
	out.WriteByte('1')
	for _, w := range words {
		out.WriteByte(charset[w])
	}
	for i := 0; i < 6; i++ {
		out.WriteByte(charset[(mod>>uint(5*(5-i)))&31])
	}
	return out.String()
}

type mockLnurlServer struct {
	baseURL string
	host    string

	mu           sync.Mutex
	metaCalls    int
	cbCalls      int
	lastAmount   int64
	lastComment  string
	settled      bool
	forceCBError bool
	forceCB502   bool
	prefixPR     bool
	verifyDelay  time.Duration
	invoiceDelay time.Duration
}

func startMockLnurlServer(t *testing.T) *mockLnurlServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock lnurl: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	m := &mockLnurlServer{
		baseURL: fmt.Sprintf("http://127.0.0.1:%d", port),
		host:    fmt.Sprintf("127.0.0.1:%d", port),
	}

	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			switch r.URL.Path {
			case "/.well-known/lnurlp/satoshi", "/lnurlp/raw":
				m.mu.Lock()
				m.metaCalls++
				m.mu.Unlock()
				_ = json.NewEncoder(w).Encode(map[string]any{
					"tag":            "payRequest",
					"callback":       m.baseURL + "/lnurlp/callback",
					"minSendable":    int64(100000),   // 100 sats
					"maxSendable":    int64(50000000), // 50,000 sats
					"commentAllowed": 120,
					"metadata":       `[["text/plain","Mock Syna LNURL"]]`,
				})
			case "/lnurlp/callback":
				amt, _ := strconv.ParseInt(r.URL.Query().Get("amount"), 10, 64)
				comment := r.URL.Query().Get("comment")
				m.mu.Lock()
				m.cbCalls++
				m.lastAmount = amt
				m.lastComment = comment
				forceErr := m.forceCBError
				force502 := m.forceCB502
				prefixPR := m.prefixPR
				invDelay := m.invoiceDelay
				m.mu.Unlock()

				if invDelay > 0 {
					time.Sleep(invDelay)
				}

				if force502 {
					w.Header().Set("Content-Type", "text/html")
					w.WriteHeader(http.StatusBadGateway)
					_, _ = w.Write([]byte("<html><body>502 Bad Gateway</body></html>"))
					return
				}
				if forceErr {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"status": "ERROR",
						"reason": "Simulated node offline",
					})
					return
				}
				pr := fmt.Sprintf("lnbc%dn1p0mockinvoice", amt/100)
				if prefixPR {
					pr = "lightning:" + pr
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"pr":            pr,
					"verify":        m.baseURL + "/lnurlp/verify",
					"routes":        []any{},
					"successAction": map[string]any{"tag": "message", "message": "Thanks for the sats!"},
				})
			case "/lnurlp/verify":
				m.mu.Lock()
				settled := m.settled
				delay := m.verifyDelay
				m.mu.Unlock()
				if delay > 0 {
					time.Sleep(delay)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"status":  "OK",
					"settled": settled,
					"pr":      "lnbc10mock",
				})
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}),
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})
	return m
}

func TestBitcoinLightningBolt12OnlyAndDynamicLNURLFlows(t *testing.T) {
	t.Run("Bolt12OnlyLoadsMinimalBundleAndRendersStaticQR", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"BOLT12\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
				"title = \"BOLT12\"\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#ln [data-ln-bolt12-qr] svg", 1)

		var bundleCheck struct {
			HasBolt12 bool `json:"hasBolt12"`
			HasFull   bool `json:"hasFull"`
		}
		b.Eval(`(() => {
			const srcs = Array.from(document.querySelectorAll('script[src]')).map(s => s.getAttribute('src'));
			return {
				hasBolt12: srcs.some(s => s.includes('syna-bitcoin-lightning-bolt12')),
				hasFull: srcs.some(s => /syna-bitcoin-lightning\./.test(s)),
			};
		})()`, &bundleCheck)
		if !bundleCheck.HasBolt12 || bundleCheck.HasFull {
			t.Fatalf("unexpected BOLT12-only script bundles: %+v", bundleCheck)
		}

		b.Click(`#ln [data-action="copy-ln"]`)
		b.WaitTextEquals(`#ln [data-action="copy-ln"]`, "Copied!")
	})

	t.Run("DynamicAddressBech32LnurlWebLNVerifyAndErrors", func(t *testing.T) {
		mock := startMockLnurlServer(t)
		bech32Lnurl := encodeBech32Lnurl(mock.baseURL + "/lnurlp/raw")

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"LN\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ln_addr.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n"+
				"title = \"ADDR\"\naddress = \"satoshi@%s\"\nallow_comment = true\n"+
				"[[prices]]\n  text = \"1,000 sats\"\n  amount = 1000\n"+
				"[[prices]]\n  text = \"5,000 sats\"\n  amount = 5000\n"+
				"[user_input]\n  default = 2100\n  min = 10\n  max = 100000\n+++\n", mock.host),
			"content/_index/ln_bech.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 20\n"+
				"title = \"BECH32\"\nlnurl = %q\n"+
				"[[prices]]\n  text = \"500 sats\"\n  amount = 500\n+++\n", bech32Lnurl),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#ln_addr form", 1)

		// Zero LNURL requests before user clicks Generate Invoice
		mock.mu.Lock()
		initialMeta := mock.metaCalls
		mock.mu.Unlock()
		if initialMeta != 0 {
			t.Fatalf("expected 0 LNURL fetches on page load, got %d", initialMeta)
		}

		// Custom amount validation: invalid input disables submit, valid generates invoice
		b.Click(`#ln_addr [data-action="toggle-price-change"]`)
		b.Eval(`(() => {
			const inp = document.querySelector('#ln_addr input[name="custom_sats"]');
			inp.value = '5';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitDisabled("#ln_addr button.submit-btn", true)

		// Out-of-range for LNURL server minSendable (100 sats) -> error alert
		b.Eval(`(() => {
			const inp = document.querySelector('#ln_addr input[name="custom_sats"]');
			inp.value = '50';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitDisabled("#ln_addr button.submit-btn", false)
		b.Click("#ln_addr button.submit-btn")
		b.WaitNotHasClass("#ln_addr [data-ln-error]", "d-none")
		b.WaitTextContains("#ln_addr [data-ln-error]", "100")

		// Valid amount + comment -> generates BOLT11 QR + verify polling
		b.Eval(`(() => {
			const inp = document.querySelector('#ln_addr input[name="custom_sats"]');
			inp.value = '1500';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
			document.querySelector('#ln_addr input[name="comment"]').value = 'Keep building!';
		})()`, nil)
		b.Click("#ln_addr button.submit-btn")
		b.WaitCount("#ln_addr [data-ln-qr] svg", 1)
		b.WaitValue("#ln_addr [data-ln-invoice-text]", "lnbc15000n1p0mockinvoice")

		mock.mu.Lock()
		gotAmt := mock.lastAmount
		gotComment := mock.lastComment
		mock.mu.Unlock()
		if gotAmt != 1500000 || gotComment != "Keep building!" {
			t.Fatalf("unexpected callback params: amount=%d comment=%q", gotAmt, gotComment)
		}

		// LUD-21 verify polling flips to success when settled = true
		mock.mu.Lock()
		mock.settled = true
		mock.mu.Unlock()
		b.WaitNotHasClass("#ln_addr [data-ln-success]", "d-none")
		b.WaitTextEquals("#ln_addr [data-ln-success-action]", "Thanks for the sats!")

		// Return resets form
		b.Click(`#ln_addr [data-action="return-form"]`)
		b.WaitHasClass("#ln_addr [data-ln-success]", "d-none")

		// Bech32 lnurl1... + WebLN one-click payment
		b.Eval(`window.webln = { enable: () => Promise.resolve(), sendPayment: (pr) => { window.__weblnPaid = pr; return Promise.resolve({ preimage: 'abc' }); } };`, nil)
		b.Click("#ln_bech button.submit-btn")
		b.WaitCount("#ln_bech [data-ln-qr] svg", 1)
		b.WaitNotHasClass(`#ln_bech [data-action="pay-webln"]`, "d-none")
		b.Click(`#ln_bech [data-action="pay-webln"]`)
		b.WaitNotHasClass("#ln_bech [data-ln-success]", "d-none")

		var paidPr string
		b.Eval(`window.__weblnPaid || ''`, &paidPr)
		if paidPr != "lnbc5000n1p0mockinvoice" {
			t.Fatalf("webln paid pr = %q, want lnbc5000n1p0mockinvoice", paidPr)
		}

		// LNURL { status: "ERROR", reason } surfaces error message
		mock.mu.Lock()
		mock.forceCBError = true
		mock.mu.Unlock()
		b.Click(`#ln_bech [data-action="return-form"]`)
		b.Click("#ln_bech button.submit-btn")
		b.WaitTextContains("#ln_bech [data-ln-error]", "Simulated node offline")
	})

	t.Run("DualModeTabsPricingChangeAndFiatSafety", func(t *testing.T) {
		mock := startMockLnurlServer(t)
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Dual\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 10\ntitle = \"Plans\"\n+++\n",
			"content/_index/pricing/p1.md": "+++\ntitle = \"Sat Plan\"\nweight = 10\nprice = \"2500\"\ncurrency = \"SAT\"\nbutton_text = \"Pay Sats\"\n+++\n",
			"content/_index/pricing/p2.md": "+++\ntitle = \"BTC Plan\"\nweight = 20\nprice = \"0.0005\"\ncurrency = \"BTC\"\nbutton_text = \"Pay BTC\"\n+++\n",
			"content/_index/pricing/p3.md": "+++\ntitle = \"Fiat Plan\"\nweight = 30\nprice = \"$9.99/mo\"\ncurrency = \"USD\"\nbutton_text = \"Pay USD\"\n+++\n",
			"content/_index/ln.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 20\n"+
				"title = \"Dual\"\naddress = \"satoshi@%s\"\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n"+
				"[user_input]\n  default = 1000\n+++\n", mock.host),
		}, "\n[params]\n  unsafeEvents = true\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/?event=pricing:change&product=URL%20Plan&price=3000&currency=SAT")
		b.WaitTextEquals(`#ln [data-render="product-name"]`, "URL Plan")
		b.WaitValue(`#ln input[name="custom_sats"]`, "3000")

		// Switch to BOLT12 tab via click and back via ArrowLeft keyboard
		b.Click(`#ln [data-ln-tab="bolt12"]`)
		b.WaitHasClass(`#ln [data-ln-panel="dynamic"]`, "d-none")
		b.WaitNotHasClass(`#ln [data-ln-panel="bolt12"]`, "d-none")
		b.WaitCount(`#ln [data-ln-bolt12-qr] svg`, 1)

		b.Focus(`#ln [data-ln-tab="bolt12"]`)
		b.PressKey("ArrowLeft", false)
		b.WaitNotHasClass(`#ln [data-ln-panel="dynamic"]`, "d-none")

		// BTC pricing card switches to dynamic tab and converts 0.0005 BTC -> 50000 sats
		b.Click(`#ln [data-ln-tab="bolt12"]`)
		b.Eval(`document.querySelectorAll('#pricing .pricing-plan .btn')[1].click()`, nil)
		b.WaitNotHasClass(`#ln [data-ln-panel="dynamic"]`, "d-none")
		b.WaitTextEquals(`#ln [data-render="product-name"]`, "BTC Plan")
		b.WaitValue(`#ln input[name="custom_sats"]`, "50000")

		// Fiat pricing card shows notice and disables submit instead of mischarging
		b.Eval(`document.querySelectorAll('#pricing .pricing-plan .btn')[2].click()`, nil)
		b.WaitNotHasClass(`#ln [data-ln-fiat-notice]`, "d-none")
		b.WaitDisabled("#ln button.submit-btn", true)
	})

	t.Run("NonJSON502PrefixStripVerifyCancelFiatISOAndRadioReset", func(t *testing.T) {
		mock := startMockLnurlServer(t)
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"EdgeCases\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ln_a.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n"+
				"title = \"A\"\naddress = \"satoshi@%s\"\n"+
				"[[prices]]\n  text = \"1,000 sats\"\n  amount = 1000\n"+
				"[[prices]]\n  text = \"2,000 sats\"\n  amount = 2000\n"+
				"[user_input]\n  default = 1000\n+++\n", mock.host),
			"content/_index/ln_b.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 20\n"+
				"title = \"B\"\naddress = \"satoshi@%s\"\n"+
				"[[prices]]\n  text = \"500 sats\"\n  amount = 500\n"+
				"[[prices]]\n  text = \"900 sats\"\n  amount = 900\n+++\n", mock.host),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#ln_a form", 1)

		// Non-JSON 502 HTML error falls back to default error message.
		mock.mu.Lock()
		mock.forceCB502 = true
		mock.mu.Unlock()
		b.Click("#ln_a button.submit-btn")
		b.WaitNotHasClass("#ln_a [data-ln-error]", "d-none")
		b.WaitTextContains("#ln_a [data-ln-error]", "Unable to generate Lightning invoice")

		// Returned lightning:-prefixed invoice is stripped cleanly (no double lightning:lightning:).
		mock.mu.Lock()
		mock.forceCB502 = false
		mock.prefixPR = true
		mock.settled = false
		mock.verifyDelay = 0
		mock.mu.Unlock()
		b.Click("#ln_a button.submit-btn")
		b.WaitValue("#ln_a [data-ln-invoice-text]", "lnbc10000n1p0mockinvoice")
		b.WaitAttr("#ln_a [data-ln-wallet-link]", "href", "lightning:lnbc10000n1p0mockinvoice")

		// Verify poller cancellation: changing preset cancels in-flight verify so stale settled response must not show success.
		b.Eval(`(() => {
			window.__origFetch = window.fetch;
			window.__resolveVerify = null;
			window.fetch = (url, opts) => {
				if (String(url).includes('/lnurlp/verify')) {
					return new Promise(resolve => {
						window.__resolveVerify = () => resolve(new Response(JSON.stringify({ status: 'OK', settled: true }), {
							status: 200,
							headers: { 'Content-Type': 'application/json' },
						}));
					});
				}
				return window.__origFetch(url, opts);
			};
		})()`, nil)
		// Switch preset radio to cancel previous invoice/poll, then submit a fresh invoice.
		b.Eval(`(() => {
			const r = document.querySelectorAll('#ln_a input[name="price_text"]')[1];
			r.checked = true;
			r.dispatchEvent(new Event('change', { bubbles: true }));
		})()`, nil)
		b.Click("#ln_a button.submit-btn")
		b.WaitCount("#ln_a [data-ln-qr] svg", 1)
		b.WaitUntil("verify fetch intercepted", 6*time.Second, func() (bool, string) {
			var pending bool
			b.Eval(`typeof window.__resolveVerify === 'function'`, &pending)
			return pending, "verify fetch not yet called"
		})
		// Cancel active verify loop by switching preset radio, then resolve the stale in-flight fetch.
		b.Eval(`(() => {
			const r = document.querySelectorAll('#ln_a input[name="price_text"]')[0];
			r.checked = true;
			r.dispatchEvent(new Event('change', { bubbles: true }));
			window.__resolveVerify && window.__resolveVerify();
			window.fetch = window.__origFetch;
		})()`, nil)
		b.Eval(`new Promise(r => setTimeout(r, 150))`, nil)
		b.WaitHasClass("#ln_a [data-ln-success]", "d-none")

		// Targeted pricing:change with "9.99 USD" (no explicit currency) triggers fiat notice & unchecks radios ONLY on ln_a.
		b.Eval(`window.syna.stream.publish('pricing:change', { fragment: 'ln_a', product: 'ISO Fiat', price: '9.99 USD' })`, nil)
		b.WaitNotHasClass("#ln_a [data-ln-fiat-notice]", "d-none")
		b.WaitHasClass("#ln_b [data-ln-fiat-notice]", "d-none")
		var radioState struct {
			AChecked int `json:"aChecked"`
			BChecked int `json:"bChecked"`
		}
		b.Eval(`({
			aChecked: document.querySelectorAll('#ln_a input[name="price_text"]:checked').length,
			bChecked: document.querySelectorAll('#ln_b input[name="price_text"]:checked').length,
		})`, &radioState)
		if radioState.AChecked != 0 || radioState.BChecked != 1 {
			t.Fatalf("expected ln_a radios unchecked and ln_b untouched, got %+v", radioState)
		}
	})

	t.Run("StaleInvoiceDiscardedWhenAmountChangesInFlight", func(t *testing.T) {
		mock := startMockLnurlServer(t)

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"LN Race\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ln_a.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n"+
				"title = \"A\"\naddress = \"satoshi@%s\"\n"+
				"[[prices]]\n  text = \"1,000 sats\"\n  amount = 1000\n"+
				"[[prices]]\n  text = \"2,000 sats\"\n  amount = 2000\n+++\n", mock.host),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		// Intercept /lnurlp/callback deterministically with a deferred Promise instead of sleeping.
		b.Eval(`(() => {
			window.__origLnFetch = window.fetch;
			window.__resolveStaleInvoice = null;
			window.fetch = (url, opts) => {
				if (String(url).includes('/lnurlp/callback')) {
					return new Promise(resolve => {
						window.__resolveStaleInvoice = () => resolve(new Response(JSON.stringify({
							pr: 'lnbc10000n1p0staleinvoice',
							routes: [],
						}), {
							status: 200,
							headers: { 'Content-Type': 'application/json' },
						}));
					});
				}
				return window.__origLnFetch(url, opts);
			};
		})()`, nil)
		b.Click("#ln_a button.submit-btn")
		b.WaitUntil("invoice callback fetch intercepted", 5*time.Second, func() (bool, string) {
			var pending bool
			b.Eval(`typeof window.__resolveStaleInvoice === 'function'`, &pending)
			return pending, "callback fetch not yet called"
		})
		// Switch preset radio while invoice request is in flight, then resolve the stale response.
		b.Eval(`(() => {
			const r = document.querySelectorAll('#ln_a input[name="price_text"]')[1];
			r.checked = true;
			r.dispatchEvent(new Event('change', { bubbles: true }));
			window.__resolveStaleInvoice();
			window.fetch = window.__origLnFetch;
		})()`, nil)
		b.Eval(`new Promise(r => setTimeout(r, 80))`, nil)
		b.WaitHasClass("#ln_a [data-ln-invoice]", "d-none")
		b.WaitValue("#ln_a [data-ln-invoice-text]", "")
	})

	t.Run("SinglePresetAmountRowHiddenAndFormCSSDoesNotLeak", func(t *testing.T) {
		mock := startMockLnurlServer(t)
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"LN Coexist\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\ntitle = \"Contact\"\n" +
				"[fields.email]\n  text = \"Email\"\n+++\n",
			"content/_index/ln_single.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 20\n"+
				"title = \"Single\"\naddress = \"satoshi@%s\"\n"+
				"[[prices]]\n  text = \"500 sats\"\n  amount = 500\n+++\n", mock.host),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#ln_single [data-ln-amount-row]", 1)

		var st struct {
			AmountRowDisplay string `json:"amountRowDisplay"`
			LnSuccessPos     string `json:"lnSuccessPos"`
			ContactSuccessPos string `json:"contactSuccessPos"`
		}
		b.Eval(`(() => ({
			amountRowDisplay: getComputedStyle(document.querySelector('#ln_single [data-ln-amount-row]')).display,
			lnSuccessPos: getComputedStyle(document.querySelector('#ln_single .generic-success')).position,
			contactSuccessPos: getComputedStyle(document.querySelector('#contact .generic-success')).position,
		}))()`, &st)
		if st.AmountRowDisplay != "none" {
			t.Fatalf("expected hidden single-preset [data-ln-amount-row] display=none, got %q", st.AmountRowDisplay)
		}
		if st.LnSuccessPos != "static" {
			t.Fatalf("form.css leaked onto bitcoin-lightning .generic-success: position=%q, want static", st.LnSuccessPos)
		}
		if st.ContactSuccessPos != "absolute" {
			t.Fatalf("expected contact .generic-success position=absolute, got %q", st.ContactSuccessPos)
		}
	})

	t.Run("ParseIncomingAmountHandlesDecimalsSeparatorsUnitsAndRejectsAmbiguous", func(t *testing.T) {
		mock := startMockLnurlServer(t)
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Amounts\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ln.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n"+
				"address = \"satoshi@%s\"\n[user_input]\n  default = 1000\n+++\n", mock.host),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		cases := []struct {
			price      string
			currency   string
			wantVal    string
			wantFiat   bool
			wantSubmit bool
		}{
			{"1000.00", "SAT", "1000", false, false},
			{"1,000", "SAT", "1000", false, false},
			{"1000 sats / 30 days", "", "1000", false, false},
			{"$5/mo (10000 sats)", "", "10000", false, false},
			{"1,000.5 BTC", "BTC", "100050000000", false, false},
			{"0.001 BTC / 30 days", "", "100000", false, false},
			{"0,001 BTC", "", "100000", false, false},
			{"₿0.001", "", "100000", false, false},
			{"$50 (0.0005 BTC)", "", "50000", false, false},
			{"-500", "SAT", "", false, true},
			{"19.99", "SAT", "", false, true},
			{"100 / 30 days", "SAT", "", false, true},
			{"1.000.5", "BTC", "", false, true},
			{"$9.99/mo", "USD", "", true, true},
		}
		for _, tc := range cases {
			var got struct {
				Val      string `json:"val"`
				Fiat     bool   `json:"fiat"`
				Disabled bool   `json:"disabled"`
			}
			b.Eval(fmt.Sprintf(`(async () => {
				window.syna.stream.publish('pricing:change', { product: 'Test', price: %q, currency: %q });
				await new Promise(r => setTimeout(r, 20));
				return {
					val: document.querySelector('#ln input[name="custom_sats"]').value,
					fiat: !document.querySelector('#ln [data-ln-fiat-notice]').classList.contains('d-none'),
					disabled: document.querySelector('#ln button.submit-btn').disabled,
				};
			})()`, tc.price, tc.currency), &got)
			if got.Val != tc.wantVal || got.Fiat != tc.wantFiat || got.Disabled != tc.wantSubmit {
				t.Errorf("price=%q currency=%q: got val=%q fiat=%v disabled=%v, want val=%q fiat=%v disabled=%v",
					tc.price, tc.currency, got.Val, got.Fiat, got.Disabled, tc.wantVal, tc.wantFiat, tc.wantSubmit)
			}
		}
	})

	t.Run("UrlEventFixedPriceProtectionAndMinMaxBounds", func(t *testing.T) {
		mock := startMockLnurlServer(t)
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"LN Guards\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ln_fixed.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n"+
				"address = \"satoshi@%s\"\nproduct = \"Fixed Plan\"\n"+
				"[[prices]]\n  text = \"50,000 sats\"\n  amount = 50000\n+++\n", mock.host),
			"content/_index/ln_bounded.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 20\n"+
				"address = \"satoshi@%s\"\nproduct = \"Bounded Plan\"\n"+
				"[[prices]]\n  text = \"10,000 sats\"\n  amount = 10000\n"+
				"[[prices]]\n  text = \"20,000 sats\"\n  amount = 20000\n"+
				"[user_input]\n  min = 5000\n  max = 100000\n+++\n", mock.host),
			"content/_index/ln_optin.md": fmt.Sprintf("+++\nfragment = \"bitcoin-lightning\"\nweight = 30\n"+
				"allow_url_events = true\n"+
				"address = \"satoshi@%s\"\nproduct = \"OptIn Fixed\"\n"+
				"[[prices]]\n  text = \"50,000 sats\"\n  amount = 50000\n+++\n", mock.host),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		// Base64 of "?event=pricing:change&product=Override&price=100&currency=SAT"
		b.Visit("/?e=P2V2ZW50PXByaWNpbmc6Y2hhbmdlJnByb2R1Y3Q9T3ZlcnJpZGUmcHJpY2U9MTAwJmN1cnJlbmN5PVNBVA==")

		// Fixed fragment ignores URL event by default; opt-in fixed accepts it.
		b.WaitTextEquals(`#ln_fixed [data-render="product-name"]`, "Fixed Plan")
		b.WaitTextEquals(`#ln_optin [data-render="product-name"]`, "Override")
		b.WaitTextEquals(`#ln_optin [data-render="price-value"]`, "100 sats")

		// Bounded fragment rejects dynamicPriceOverride=100 (< min=5000) and disables submit.
		b.WaitDisabled("#ln_bounded button.submit-btn", true)

		// In-range dynamicPriceOverride=6000 enables submit again.
		b.Eval(`window.syna.stream.publish('pricing:change', { fragment: 'ln_bounded', price: '6000', currency: 'SAT' })`, nil)
		b.WaitDisabled("#ln_bounded button.submit-btn", false)
		b.WaitTextEquals(`#ln_bounded [data-render="price-value"]`, "6000 sats")

		// Out-of-range high dynamicPriceOverride=200000 (> max=100000) disables submit.
		b.Eval(`window.syna.stream.publish('pricing:change', { fragment: 'ln_bounded', price: '200000', currency: 'SAT' })`, nil)
		b.WaitDisabled("#ln_bounded button.submit-btn", true)
	})
}
