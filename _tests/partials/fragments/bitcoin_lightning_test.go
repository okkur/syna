package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestBitcoinLightningBolt12OnlyCodeSplittingAndStaticHTML(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
			"title = \"BOLT12_ONLY\"\noffer = \"lightning:lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "bitcoin-lightning/bolt12.html")

	if !strings.Contains(html, "syna-bitcoin-lightning-bolt12") {
		t.Fatalf("expected BOLT12-only page to load syna-bitcoin-lightning-bolt12 script")
	}
	if strings.Contains(html, "syna-bitcoin-lightning.js") && !strings.Contains(html, "syna-bitcoin-lightning-bolt12") {
		t.Fatalf("unexpected full bundle")
	}
	if strings.Contains(html, `src="/scripts/syna-bitcoin-lightning.`) {
		t.Fatalf("BOLT12-only page must NOT load full syna-bitcoin-lightning.js bundle:\n%s", html)
	}
	if !strings.Contains(html, "styles/syna/bitcoin-lightning") {
		t.Fatalf("expected bitcoin-lightning.css stylesheet on page")
	}
	if strings.Contains(html, "styles/syna/form") {
		t.Fatalf("bitcoin-lightning must not pull in legacy form.css")
	}

	dom := testkit.ParseHTML(html)
	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "ln"})
	if sec == nil {
		t.Fatal("missing section#ln")
	}
	if sec.FindOne(testkit.Query{Attrs: map[string]string{"role": "tablist"}}) != nil {
		t.Fatal("BOLT12-only mode must not render tabs")
	}
	offerIn := sec.FindOne(testkit.Query{Tag: "input", ID: "ln-offer-input-ln"})
	if offerIn == nil || offerIn.Attr("value") != "lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9" {
		t.Fatalf("unexpected BOLT12 offer input: %+v", offerIn)
	}
	walletA := sec.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "lightning:lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9"}})
	if walletA == nil {
		t.Fatal("missing lightning: wallet link for BOLT12 offer")
	}
}

func TestBitcoinLightningMixedDynamicModesTabsUniqueIDsAndNoJS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln_bolt12.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
			"title = \"STATIC_FIRST\"\noffer = \"lno1first\"\n+++\n",
		"content/_index/ln_multi.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 20\nbackground = \"secondary\"\n" +
			"title = \"MULTI_LN\"\naddress = \"tips@example.com\"\noffer = \"lno1dual\"\n" +
			"product = 'Pro \"Lightning\"'\nallow_comment = true\n" +
			"[[prices]]\n  text = \"1,000 sats\"\n  amount = 1000\n" +
			"[[prices]]\n  text = \"0.001 BTC\"\n  amount = 0.001\n  currency = \"BTC\"\n" +
			"[user_input]\n  default = 2100\n  min = 100\n  max = 500000\n+++\n",
		"content/_index/ln_single.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 30\n" +
			"title = \"SINGLE_LN\"\nlnurl = \"lnurl1dp68gurn8ghj7\"\n" +
			"[[prices]]\n  text = \"500 sats\"\n  amount = 500\n+++\n",
		"content/_index/ln_addr_only.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 35\n" +
			"title = \"ADDR_ONLY\"\naddress = \"addr@example.com\"\n+++\n",
		"content/plain/_index.md":        "+++\ntitle = \"Plain\"\n+++\n",
		"content/plain/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/plain/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Plain\"\n+++\nNo lightning.\n",
		"content/nojs/_index.md":         "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/nojs/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
			"address = \"satoshi@example.com\"\noffer = \"lno1nojs\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "bitcoin-lightning/mixed.html")

	if strings.Count(html, "syna-bitcoin-lightning.") != 1 {
		t.Fatalf("expected syna-bitcoin-lightning.js once on mixed page")
	}
	if strings.Contains(html, "syna-bitcoin-lightning-bolt12") {
		t.Fatalf("mixed page must not load syna-bitcoin-lightning-bolt12 alongside syna-bitcoin-lightning")
	}

	dom := testkit.ParseHTML(html)
	// Unique IDs across multiple instances
	seenIDs := make(map[string]bool)
	for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
		id := el.Attr("id")
		if id == "" {
			continue
		}
		if seenIDs[id] {
			t.Fatalf("duplicate HTML id %q on mixed bitcoin-lightning page", id)
		}
		seenIDs[id] = true
	}
	if len(seenIDs) <= 10 {
		t.Fatalf("expected > 10 elements with id attributes on mixed bitcoin-lightning page, got %d", len(seenIDs))
	}

	// Dual-mode tabs and BTC conversion on ln_multi
	multi := dom.FindOne(testkit.Query{Tag: "section", ID: "ln_multi"})
	if multi == nil {
		t.Fatal("missing section#ln_multi")
	}
	if multi.FindOne(testkit.Query{Tag: "button", ID: "ln-tab-dynamic-ln_multi"}) == nil ||
		multi.FindOne(testkit.Query{Tag: "button", ID: "ln-tab-bolt12-ln_multi"}) == nil {
		t.Fatal("expected WAI-ARIA tabs on dual-mode ln_multi")
	}
	if multi.FindOne(testkit.Query{Tag: "input", ID: "ln-comment-ln_multi"}) == nil {
		t.Fatal("expected comment input when allow_comment = true")
	}
	btcRadio := multi.FindOne(testkit.Query{Tag: "input", ID: "ln-price-ln_multi-1"})
	if btcRadio == nil || btcRadio.Attr("data-sats") != "100000" || btcRadio.Attr("data-currency") != "BTC" {
		t.Fatalf("expected 0.001 BTC -> 100000 sats, got %+v", btcRadio)
	}
	box := multi.FindOne(testkit.Query{Attrs: map[string]string{"data-bitcoin-lightning": ""}})
	if box == nil || box.Attr("data-product") != `Pro "Lightning"` {
		t.Fatalf("unexpected escaped data-product: %+v", box)
	}

	// Single-price hides amount row
	single := dom.FindOne(testkit.Query{Tag: "section", ID: "ln_single"})
	amtRow := single.FindOne(testkit.Query{Attrs: map[string]string{"data-ln-amount-row": ""}})
	if amtRow == nil || !amtRow.HasClass("d-none") {
		t.Fatal("expected single-price ln_single to hide amount row")
	}

	// Minimal address-only defaults custom_sats to 1000
	addrOnly := dom.FindOne(testkit.Query{Tag: "section", ID: "ln_addr_only"})
	customSatsIn := addrOnly.FindOne(testkit.Query{Tag: "input", ID: "ln-custom-sats-ln_addr_only"})
	if customSatsIn == nil || customSatsIn.Attr("value") != "1000" {
		t.Fatalf("expected address-only custom_sats default 1000, got %+v", customSatsIn)
	}

	// Plain page without bitcoin-lightning must not include bitcoin-lightning.css or JS
	plainHTML := testkit.ReadPublicFile(t, pub, "plain/index.html")
	if strings.Contains(plainHTML, "bitcoin-lightning") {
		t.Fatal("plain page without fragment must not reference bitcoin-lightning CSS or JS")
	}

	// disable_js = true static fallback
	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "bitcoin-lightning/nojs.html")
	if strings.Contains(nojsHTML, "<script src") || strings.Contains(nojsHTML, "syna-bitcoin-lightning") {
		t.Fatal("disable_js = true page must not emit theme/fragment <script> tags")
	}
	if !strings.Contains(nojsHTML, `href="lightning:satoshi@example.com"`) ||
		!strings.Contains(nojsHTML, `href="lightning:lno1nojs"`) {
		t.Fatal("disable_js = true page missing static lightning: links")
	}
}

func TestBitcoinLightningValidationErrors(t *testing.T) {
	t.Parallel()

	errMissing := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln.md":    "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n+++\n",
	})
	if !strings.Contains(errMissing, "requires 'address', 'lnurl', or 'offer'") {
		t.Fatalf("expected missing destination error, got:\n%s", errMissing)
	}

	errConflict := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
			"address = \"tips@example.com\"\n" +
			"[user_input]\n  default = 1000\n" +
			"[[prices]]\n  text = \"1000 sats\"\n  amount = 1000\n+++\n",
	})
	if !strings.Contains(errConflict, "You have configured both") {
		t.Fatalf("expected single price + user_input conflict error, got:\n%s", errConflict)
	}

	// user_input = false must cleanly disable custom input without crashing or triggering the map conflict check.
	pubFalse := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
			"address = \"tips@example.com\"\n" +
			"user_input = false\n" +
			"[[prices]]\n  text = \"1000 sats\"\n  amount = 1000\n+++\n",
	})
	falseHTML := testkit.ReadPublicFile(t, pubFalse, "index.html")
	falseDom := testkit.ParseHTML(falseHTML)
	if falseDom.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_sats"}}) != nil {
		t.Fatal("user_input = false must not render custom_sats input")
	}
	if flag := falseDom.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_value"}}); flag == nil || flag.Attr("value") != "false" {
		t.Fatalf("expected custom_value=false when user_input = false, got %+v", flag)
	}
}
