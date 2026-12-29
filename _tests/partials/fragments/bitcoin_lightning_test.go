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
	dom := testkit.ParseHTML(html)

	var bolt12Scripts, fullScripts int
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if strings.Contains(src, "syna-bitcoin-lightning-bolt12") {
			bolt12Scripts++
		} else if strings.Contains(src, "syna-bitcoin-lightning") {
			fullScripts++
		}
	}
	if bolt12Scripts != 1 || fullScripts != 0 {
		t.Fatalf("BOLT12-only page script counts: bolt12=%d full=%d, want 1 and 0", bolt12Scripts, fullScripts)
	}
	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	var hasLNCSS, hasFormCSS bool
	for _, l := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/bitcoin-lightning") {
			hasLNCSS = true
		}
		if strings.Contains(l.Attr("href"), "/styles/syna/form") {
			hasFormCSS = true
		}
	}
	if !hasLNCSS || hasFormCSS {
		t.Fatalf("BOLT12 stylesheets: hasLNCSS=%v hasFormCSS=%v, want true/false", hasLNCSS, hasFormCSS)
	}

	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ln"}, "section#ln")
	if sec.FindOne(testkit.Query{Attrs: map[string]string{"role": "tablist"}}) != nil {
		t.Fatal("BOLT12-only mode must not render tabs")
	}
	offerIn := testkit.MustFindOne(t, sec, testkit.Query{Tag: "input", ID: "ln-offer-input-ln"}, "offer input")
	if offerIn.Attr("value") != "lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9" {
		t.Fatalf("unexpected BOLT12 offer input: %+v", offerIn.Attrs)
	}
	testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "lightning:lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9"}}, "wallet link")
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
		"content/plain/_index.md":         "+++\ntitle = \"Plain\"\n+++\n",
		"content/plain/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/plain/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Plain\"\n+++\nNo lightning.\n",
		"content/nojs/_index.md":          "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/nojs/_index/ln.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n" +
			"address = \"satoshi@example.com\"\noffer = \"lno1nojs\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "bitcoin-lightning/mixed.html")
	dom := testkit.ParseHTML(html)

	var fullCount, bolt12Count int
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if strings.Contains(src, "syna-bitcoin-lightning-bolt12") {
			bolt12Count++
		} else if strings.Contains(src, "syna-bitcoin-lightning.") {
			fullCount++
		}
	}
	if fullCount != 1 || bolt12Count != 0 {
		t.Fatalf("mixed page script counts: full=%d bolt12=%d, want 1 and 0", fullCount, bolt12Count)
	}

	seenIDs := testkit.AssertUniqueIDs(t, dom, "bitcoin-lightning/mixed.html")
	if len(seenIDs) <= 10 {
		t.Fatalf("expected > 10 elements with id attributes on mixed bitcoin-lightning page, got %d", len(seenIDs))
	}

	// Dual-mode tabs, secondary bg, user_input attrs, and BTC conversion on ln_multi
	multi := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ln_multi"}, "section#ln_multi")
	testkit.MustFindOne(t, multi, testkit.Query{Tag: "div", Class: "bg-secondary"}, "#ln_multi bg-secondary")
	testkit.MustFindOne(t, multi, testkit.Query{Tag: "button", ID: "ln-tab-dynamic-ln_multi"}, "dynamic tab")
	testkit.MustFindOne(t, multi, testkit.Query{Tag: "button", ID: "ln-tab-bolt12-ln_multi"}, "bolt12 tab")
	testkit.MustFindOne(t, multi, testkit.Query{Tag: "input", ID: "ln-comment-ln_multi"}, "comment input")
	customIn := testkit.MustFindOne(t, multi, testkit.Query{Tag: "input", ID: "ln-custom-sats-ln_multi"}, "custom sats input")
	if customIn.Attr("value") != "2100" || customIn.Attr("min") != "100" || customIn.Attr("max") != "500000" {
		t.Fatalf("unexpected ln_multi custom sats attrs: %+v", customIn.Attrs)
	}
	btcRadio := testkit.MustFindOne(t, multi, testkit.Query{Tag: "input", ID: "ln-price-ln_multi-1"}, "btc radio")
	if btcRadio.Attr("data-sats") != "100000" || btcRadio.Attr("data-currency") != "BTC" {
		t.Fatalf("expected 0.001 BTC -> 100000 sats, got %+v", btcRadio.Attrs)
	}
	box := testkit.MustFindOne(t, multi, testkit.Query{Attrs: map[string]string{"data-bitcoin-lightning": ""}}, "ln_multi box")
	if box.Attr("data-product") != `Pro "Lightning"` {
		t.Fatalf("unexpected escaped data-product: %+v", box.Attrs)
	}

	// Single-price hides amount row
	single := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ln_single"}, "section#ln_single")
	amtRow := testkit.MustFindOne(t, single, testkit.Query{Attrs: map[string]string{"data-ln-amount-row": ""}}, "single amount row")
	if !amtRow.HasClass("d-none") {
		t.Fatal("expected single-price ln_single to hide amount row")
	}

	// Minimal address-only defaults custom_sats to 1000
	addrOnly := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "ln_addr_only"}, "section#ln_addr_only")
	customSatsIn := testkit.MustFindOne(t, addrOnly, testkit.Query{Tag: "input", ID: "ln-custom-sats-ln_addr_only"}, "addr_only custom_sats")
	if customSatsIn.Attr("value") != "1000" {
		t.Fatalf("expected address-only custom_sats default 1000, got %+v", customSatsIn.Attrs)
	}

	// Plain page without bitcoin-lightning renders its body and must not include bitcoin-lightning CSS or JS
	plainHTML := testkit.ReadPublicFile(t, pub, "plain/index.html")
	if !strings.Contains(plainHTML, "No lightning.") {
		t.Fatal("plain/index.html did not render expected content body")
	}
	if strings.Contains(plainHTML, "bitcoin-lightning") {
		t.Fatal("plain page without fragment must not reference bitcoin-lightning CSS or JS")
	}

	// disable_js = true static fallback: verify ZERO non-LD <script> tags via DOM
	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "bitcoin-lightning/nojs.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, s := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js = true page unexpectedly emitted <script>: attrs=%v", s.Attrs)
		}
	}
	nojsSec := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "ln"}, "nojs section#ln")
	testkit.MustFindOne(t, nojsSec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "lightning:satoshi@example.com"}}, "nojs address link")
	testkit.MustFindOne(t, nojsSec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "lightning:lno1nojs"}}, "nojs offer link")
}

func TestBitcoinLightningValidationErrors(t *testing.T) {
	t.Parallel()

	missingFiles := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln.md":    "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n+++\n",
	}
	errMissing := testkit.BuildSiteExpectError(t, missingFiles)
	if !strings.Contains(errMissing, "requires 'address', 'lnurl', or 'offer'") {
		t.Fatalf("expected missing destination error, got:\n%s", errMissing)
	}
	demoMissingPub := testkit.BuildSite(t, missingFiles, testkit.WithExtraConfig("\n[params]\n  debug = true\n"), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
	demoAlert := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, demoMissingPub, "index.html")), testkit.Query{Tag: "div", Class: "alert-danger"}, "demo alert")
	alertText := demoAlert.Text()
	for _, want := range []string{"bitcoin-lightning", "requires", "address", "lnurl", "offer"} {
		if !strings.Contains(alertText, want) {
			t.Fatalf("unexpected demo alert text %q: missing %q", alertText, want)
		}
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
	testkit.AssertBalancedHTML(t, falseHTML, "bitcoin-lightning/user_input_false.html")
	falseDom := testkit.ParseHTML(falseHTML)
	falseSec := testkit.MustFindOne(t, falseDom, testkit.Query{Tag: "section", ID: "ln"}, "user_input_false #ln")
	if falseSec.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_sats"}}) != nil {
		t.Fatal("user_input = false must not render custom_sats input")
	}
	flag := testkit.MustFindOne(t, falseSec, testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_value"}}, "custom_value")
	if flag.Attr("value") != "false" {
		t.Fatalf("expected custom_value=false when user_input = false, got %+v", flag.Attrs)
	}
}
