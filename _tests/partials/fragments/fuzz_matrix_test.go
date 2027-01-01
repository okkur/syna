package fragments

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestFragmentFuzzAndGuardMatrix(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Fuzz\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/posts/_index.md":   "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":       "+++\nfragment = \"content\"\ntitle = \"P1\"\ndate = \"2025-01-01\"\n+++\nBody\n",
		"content/_index/hero_css.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero\"\nminHeight = \"10px;background:url(evil)\"\n[background_asset]\n  image = \"bad')url(evil\"\n[asset]\n  width = \"10px;color:red\"\n  height = \"bad\"\n+++\n",
		"content/_index/graph_css.md": "+++\nfragment = \"graph\"\nweight = 20\ntitle = \"Graph\"\nwidth = \"10px;background:red\"\nheight = \"invalid\"\n+++\n",
		"content/_index/stats_fuzz.md": "+++\nfragment = \"stats\"\nweight = 30\ntitle = \"Stats\"\nmetrics = false\n+++\n",
		"content/_index/stats_idx/index.md": "+++\nfragment = \"stats\"\nweight = 31\ntitle = \"StatsIdx\"\n+++\n",
		"content/_index/stats_idx/price-index.md": "+++\nweight = 10\nvalue = \"100\"\nlabel = \"Price Index\"\n+++\n",
		"content/_index/stats_idx/hidden.md": "+++\nweight = 20\nhide = true\nvalue = \"999\"\nlabel = \"HIDDEN_STAT\"\n+++\n",
		"content/_index/stats_idx/disabled.md": "+++\nweight = 30\ndisabled = true\nvalue = \"888\"\nlabel = \"DISABLED_STAT\"\n+++\n",
		"content/_index/nav_fuzz.md": "+++\nfragment = \"nav\"\nweight = 1\nbreadcrumb = true\n[[buttons]]\n  url = \"/posts/\"\n+++\n",
		"content/_index/portfolio_fuzz/index.md": "+++\nfragment = \"portfolio\"\nweight = 40\ntitle = \"Portfolio\"\n+++\n",
		"content/_index/portfolio_fuzz/item.md": "+++\nweight = 10\ntitle = \"Item\"\nbackground = \"dark\"\n+++\nBody\n",
		"content/_index/repos_fuzz.md": "+++\nfragment = \"repositories\"\nweight = 50\nuser = \"okkur\"\ncount = -1\nallowlist = false\n+++\n",
		"content/_index/events_fuzz.md": "+++\nfragment = \"events\"\nweight = 55\nrepo = \"okkur/syna\"\ncount = -2\nallowlist = false\nprepopulate = false\n+++\n",
		"content/_index/issues_fuzz.md": "+++\nfragment = \"issues\"\nweight = 56\nrepo = \"okkur/syna\"\ncount = -2\nlabels = false\nprepopulate = false\n+++\n",
		"content/_index/list_fuzz.md": "+++\nfragment = \"list\"\nweight = 60\nsection = \"posts\"\ncount = -3\n+++\n",
		"content/_index/ln_fuzz.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 65\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\nprices = false\nmessage = false\n+++\n",
		"content/_index/contact_fuzz.md": "+++\nfragment = \"contact\"\nweight = 70\nfields = false\ncustom = false\nhidden = false\n+++\n",
		"content/_index/content_fuzz.md": "+++\nfragment = \"content\"\nweight = 75\nsidebar = true\n[asset]\n  text = \"Empty asset table\"\n+++\nContent body.\n",
		"content/_index/member_fuzz.md": "+++\nfragment = \"member\"\nweight = 80\ntitle = \"M\"\nscope = \"Ops\"\n[asset]\n  text = \"No image\"\n+++\n",
		"content/_index/embed_fuzz.md": "+++\nfragment = \"embed\"\nweight = 85\nsize = 75\nratio = \"evil\"\nmedia_source = \"https://example.test/embed\"\n+++\n",
		"content/_index/stripe_zero.md": "+++\nfragment = \"stripe\"\nweight = 90\nprice = 0\nbuy_button_id = \"buy_btn_zero\"\npublishable_key = \"pk_test_zero\"\n+++\n",
		"content/_index/buttons_fuzz.md": "+++\nfragment = \"buttons\"\nweight = 95\n[[buttons]]\n  text = \"Go\"\n  url = \"#top\"\n  icon = \"\"\n+++\n",
		"content/_index/item_empty_asset.md": "+++\nfragment = \"item\"\nweight = 98\ntitle = \"NoImgItem\"\n[asset]\n  url = \"#top\"\n+++\n",
		"content/_index/author_bad_icons.md": "+++\nfragment = \"author\"\nweight = 100\nname = \"BadAuthor\"\nicons = [\"fab fa-github\"]\n+++\n",
		"content/_index/member_bad_icons/index.md": "+++\nfragment = \"member\"\nweight = 101\ntitle = \"BadMember\"\n+++\n",
		"content/_index/member_bad_icons/m1.md": "+++\nweight = 10\ntitle = \"M1\"\nicons = true\n+++\n",
		"content/_index/member_bad_icons/m2.md": "+++\nweight = 20\ntitle = \"M2\"\nicons = [\"fab fa-github\"]\n+++\n",
		"content/_index/buttons_bad.md": "+++\nfragment = \"buttons\"\nweight = 102\nbuttons = [\"Click\"]\n+++\n",
		"content/_index/hero_bad_btns.md": "+++\nfragment = \"hero\"\nweight = 103\nbuttons = true\n+++\n",
		"content/_index/item_bad_btns.md": "+++\nfragment = \"item\"\nweight = 104\ntitle = \"BadItem\"\nbuttons = [\"Nope\"]\n+++\n",
		"content/_index/carousel_bad/index.md": "+++\nfragment = \"carousel\"\nweight = 106\ninterval = \"bad\"\nminHeight = 0\n+++\n",
		"content/_index/carousel_bad/s1.md": "+++\nweight = 10\ntitle = \"SlideBad\"\nbuttons = [\"BadBtn\"]\n+++\n",
		"content/_index/portfolio_bad/index.md": "+++\nfragment = \"portfolio\"\nweight = 107\nheight = 0\n+++\n",
		"content/_index/portfolio_bad/p1.md": "+++\nweight = 10\nlabels = [\"featured\"]\n+++\n",
		"content/_index/pricing_bad/index.md": "+++\nfragment = \"pricing\"\nweight = 108\n+++\n",
		"content/_index/pricing_bad/p1.md": "+++\nweight = 10\ntitle = \"BadPlan\"\nfeatures = [\"10GB\"]\n+++\n",
		"content/_index/nav_bad.md": "+++\nfragment = \"nav\"\nweight = 2\nprepend = [\"bad\"]\npostpend = true\nbreadcrumb = { display = true, level = \"bad\" }\n+++\n",
		"content/_index/nav_ordered.md": "+++\nfragment = \"nav\"\nweight = 3\n[[prepend]]\n  name = \"PreLate\"\n  url = \"/pre-late\"\n  weight = 20\n[[prepend]]\n  name = \"PreEarly\"\n  url = \"/pre-early\"\n  weight = 10\n[[postpend]]\n  name = \"PostLate\"\n  url = \"/post-late\"\n  weight = 20\n[[postpend]]\n  name = \"PostEarly\"\n  url = \"/post-early\"\n  weight = 10\n+++\n",
		"content/_index/table_bad.md": "+++\nfragment = \"table\"\nweight = 109\n[header]\n  values = [\"bad\"]\nrows = [\"bad\"]\n+++\n",
		"content/_index/contact_bad_items.md": "+++\nfragment = \"contact\"\nweight = 110\n[fields]\n  custom = [\"bad\"]\n  hidden = [\"bad\"]\n+++\n",
		"content/_index/ln_bad_prices.md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 111\naddress = \"satoshi@example.test\"\nprices = [1000, 5000]\n[user_input]\n  min = 0\n  default = 0\n+++\n",
		"content/_index/config_bad.md": "+++\nfragment = \"config\"\nconfig = true\n+++\n",
		"content/_index/list_str_count.md": "+++\nfragment = \"list\"\nweight = 112\nsection = \"posts\"\ncount = \"5\"\n+++\n",
		"content/_index/stats_str_cols.md": "+++\nfragment = \"stats\"\nweight = 113\ncolumns = \"bad\"\n[[metrics]]\n  value = \"1\"\n  label = \"M\"\n+++\n",
		"content/_index/events_str_count.md": "+++\nfragment = \"events\"\nweight = 114\nrepo = \"okkur/syna\"\ncount = \"bad\"\nprepopulate = false\n+++\n",
		"content/_index/issues_str_count.md": "+++\nfragment = \"issues\"\nweight = 114\nrepo = \"okkur/syna\"\ncount = \"bad\"\nprepopulate = false\n+++\n",
		"content/_index/repos_str_count.md": "+++\nfragment = \"repositories\"\nweight = 115\nuser = \"okkur\"\ncount = \"bad\"\n+++\n",
	}

	cfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n[params]\n  style = \"bad\"\n  colors = \"bad\"\n  fontawesome = \"bad\"\n"
	httpCfg := withMockCodehosting(t, files)
	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(cfg+httpCfg), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "fuzz matrix")
	assertNoBadArtifacts(t, html, "fuzz matrix")

	for _, forbidden := range []string{
		"background:url(evil)",
		"color:red",
		"HIDDEN_STAT",
		"DISABLED_STAT",
		`src="/images/"`,
	} {
		if strings.Contains(html, forbidden) {
			t.Errorf("fuzz matrix HTML contains forbidden output %q", forbidden)
		}
	}
	if !strings.Contains(html, "Price Index") {
		t.Error("expected stats price-index.md subitem to render")
	}
	if !strings.Contains(html, "syna-stripe-price") {
		t.Error("expected stripe price = 0 to render .syna-stripe-price")
	}
	if preE, preL := strings.Index(html, "PreEarly"), strings.Index(html, "PreLate"); preE < 0 || preL < 0 || preE >= preL {
		t.Errorf("expected nav prepend weight ordering PreEarly (%d) before PreLate (%d)", preE, preL)
	}
	if postE, postL := strings.Index(html, "PostEarly"), strings.Index(html, "PostLate"); postE < 0 || postL < 0 || postE >= postL {
		t.Errorf("expected nav postpend weight ordering PostEarly (%d) before PostLate (%d)", postE, postL)
	}
	if !strings.Contains(html, `value="0"`) {
		t.Error("expected bitcoin-lightning user_input.default = 0 to be preserved")
	}
	idxRaw := testkit.ReadPublicFile(t, pub, "index.json")
	var parsed []map[string]any
	if err := json.Unmarshal([]byte(idxRaw), &parsed); err != nil {
		t.Fatalf("fuzz matrix index.json invalid JSON: %v\nraw: %s", err, idxRaw)
	}
}

func TestFragmentNonStringParamsMalformedURLsAndSubpageBreadcrumbLevel(t *testing.T) {
	t.Parallel()

	badURL := "http://[::1"
	files := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/sub/_index.md":     "+++\ntitle = \"Sub\"\n+++\n",
		"content/sub/page/index.md": "+++\ntitle = \"Page\"\n+++\n",
		"content/sub/page/nav_bad.md": "+++\nfragment = \"nav\"\nweight = 1\nbreadcrumb = { display = true, level = \"bad\" }\n+++\n",
		"content/sub/neg/index.md":  "+++\ntitle = \"Neg\"\n+++\n",
		"content/sub/neg/nav_neg.md": "+++\nfragment = \"nav\"\nweight = 1\nbreadcrumb = { display = true, level = -5 }\n+++\n",
		"content/_index/toc_bool.md": "+++\nfragment = \"toc\"\nweight = 5\ncontent = true\n+++\n",
		"content/_index/toc_int.md":  "+++\nfragment = \"toc\"\nweight = 6\ncontent = 123\n+++\n",
		"content/_index/author_bad_url.md": "+++\nfragment = \"author\"\nweight = 10\nname = \"Auth\"\n[[icons]]\n  icon = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/buttons_bad_url.md": "+++\nfragment = \"buttons\"\nweight = 11\n[[buttons]]\n  text = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/carousel_bad_url/index.md": "+++\nfragment = \"carousel\"\nweight = 12\n+++\n",
		"content/_index/carousel_bad_url/s1.md": "+++\nweight = 10\ntitle = \"S\"\n[[buttons]]\n  text = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/hero_bad_url.md": "+++\nfragment = \"hero\"\nweight = 13\ntitle = \"H\"\n[[buttons]]\n  text = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/item_bad_url.md": "+++\nfragment = \"item\"\nweight = 14\n[asset]\n  icon = \"fas fa-star\"\n  url = \"" + badURL + "\"\n[[buttons]]\n  text = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/items_bad_url/index.md": "+++\nfragment = \"items\"\nweight = 15\n+++\n",
		"content/_index/items_bad_url/i1.md": "+++\nweight = 10\n[asset]\n  icon = \"\"\n  image = \"sample.png\"\n  text = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/member_bad_url/index.md": "+++\nfragment = \"member\"\nweight = 16\n+++\n",
		"content/_index/member_bad_url/m1.md": "+++\nweight = 10\ntitle = \"M1\"\n[[icons]]\n  icon = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/member_bad_url/m2.md": "+++\nweight = 20\ntitle = \"M2\"\n[[icons]]\n  icon = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/member_solo_bad_url/index.md": "+++\nfragment = \"member\"\nweight = 17\n+++\n",
		"content/_index/member_solo_bad_url/m1.md": "+++\nweight = 10\ntitle = \"Solo\"\n[[icons]]\n  icon = \"\"\n  url = \"" + badURL + "\"\n+++\n",
		"content/_index/table_bad_url.md": "+++\nfragment = \"table\"\nweight = 18\n[[rows]]\n  [[rows.values]]\n    button = \" \"\n    url = \"" + badURL + "\"\n  [[rows.values]]\n    icon = \" \"\n    url = \"" + badURL + "\"\n+++\n",
		"content/_index/shortcodes_bad_url.md": "+++\nfragment = \"content\"\nweight = 19\ntitle = \"SC\"\n+++\n" +
			"{{< button url=\"" + badURL + "\" />}}\n\n{{< icon icon=\"\" url=\"" + badURL + "\" >}}\n",
		"content/_index/events_non_str.md": "+++\nfragment = \"events\"\nweight = 20\nuser = true\nrepo = 123\ncache_ttl = \"bad\"\nprepopulate = false\n+++\n",
		"content/_index/events_bad_ttl.md": "+++\nfragment = \"events\"\nweight = 21\nrepo = \"okkur/syna\"\ncache_ttl = \"bad\"\nprepopulate = false\n+++\n",
		"content/_index/issues_non_str.md": "+++\nfragment = \"issues\"\nweight = 21\nrepo = 123\ncache_ttl = \"bad\"\nprepopulate = false\n+++\n",
		"content/_index/issues_bad_ttl.md": "+++\nfragment = \"issues\"\nweight = 21\nrepo = \"okkur/syna\"\ncache_ttl = \"bad\"\nprepopulate = false\n+++\n",
		"content/_index/ln_non_str.md":     "+++\nfragment = \"bitcoin-lightning\"\nweight = 22\naddress = true\noffer = 123\n+++\n",
		"content/_index/ln_bad_cur.md":     "+++\nfragment = \"bitcoin-lightning\"\nweight = 23\naddress = \"satoshi@example.test\"\n[[prices]]\n  amount = 100\n  currency = true\n+++\n",
	}

	hugoCfg := strings.Replace(
		testkit.BaseConfig("", "https://example.test/"),
		"  favicon = \"favicon.ico\"\n",
		"  favicon = true\n  favicon_png = 123\n",
		1,
	) + "\n[params]\n  image = true\n  debug = true\n"
	files["hugo.toml"] = hugoCfg
	pub := testkit.BuildSite(t, files,
		testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}),
		testkit.WithBinaryFiles(map[string][]byte{"static/images/sample.png": testkit.PNG1x1}),
	)

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "fuzz-nonstring/index.html")
	assertNoBadArtifacts(t, homeHTML, "fuzz-nonstring/index.html")

	for _, forbidden := range []string{
		`https://example.test/true`,
		`href="/true"`,
		`href="/123"`,
		`data-user="true"`,
		`data-address="true"`,
		`data-offer="123"`,
		`data-cache-ttl="bad"`,
	} {
		if strings.Contains(homeHTML, forbidden) {
			t.Errorf("home HTML contains forbidden non-string artifact %q", forbidden)
		}
	}
	homeDOM := testkit.ParseHTML(homeHTML)
	if ev := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "events_bad_ttl"}).FindOne(testkit.Query{Class: "codehosting-events"}); ev == nil || ev.Attr("data-cache-ttl") != "300" {
		t.Errorf("expected #events_bad_ttl cache_ttl='bad' to fall back to 300, got %+v", ev)
	}
	if iss := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "issues_bad_ttl"}).FindOne(testkit.Query{Class: "codehosting-issues"}); iss == nil || iss.Attr("data-cache-ttl") != "300" {
		t.Errorf("expected #issues_bad_ttl cache_ttl='bad' to fall back to 300, got %+v", iss)
	}
	if ln := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "ln_bad_cur"}).FindOne(testkit.Query{HasAttrs: []string{"data-currency"}}); ln == nil || ln.Attr("data-currency") != "SAT" {
		t.Errorf("expected #ln_bad_cur currency=true to fall back to SAT, got %+v", ln)
	}

	assertHasBreadcrumbLD := func(page string) {
		t.Helper()
		html := testkit.ReadPublicFile(t, pub, page)
		testkit.AssertBalancedHTML(t, html, page)
		assertNoBadArtifacts(t, html, page)
		dom := testkit.ParseHTML(html)
		found := false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script", Attrs: map[string]string{"type": "application/ld+json"}}) {
			var obj map[string]any
			if err := json.Unmarshal([]byte(s.Text()), &obj); err != nil {
				t.Errorf("%s: invalid JSON-LD: %v", page, err)
				continue
			}
			if obj["@type"] == "BreadcrumbList" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: expected BreadcrumbList JSON-LD script", page)
		}
	}
	assertHasBreadcrumbLD("sub/page/index.html")
	assertHasBreadcrumbLD("sub/neg/index.html")
}
