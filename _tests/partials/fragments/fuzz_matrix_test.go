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
		"content/_index/hero_css.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero\"\nminHeight = \"10px;background:url(evil)\"\n[header]\n  image = \"bad')url(evil\"\n[asset]\n  width = \"10px;color:red\"\n  height = \"bad\"\n+++\n",
		"content/_index/graph_css.md": "+++\nfragment = \"graph\"\nweight = 20\ntitle = \"Graph\"\nwidth = \"10px;background:red\"\nheight = \"invalid\"\n+++\n",
		"content/_index/stats_fuzz.md": "+++\nfragment = \"stats\"\nweight = 30\ntitle = \"Stats\"\nmetrics = false\n+++\n",
		"content/_index/stats_idx/index.md": "+++\nfragment = \"stats\"\nweight = 31\ntitle = \"StatsIdx\"\n+++\n",
		"content/_index/stats_idx/price-index.md": "+++\nweight = 10\nvalue = \"100\"\nlabel = \"Price Index\"\n+++\n",
		"content/_index/stats_idx/hidden.md": "+++\nweight = 20\nhide = true\nvalue = \"999\"\nlabel = \"HIDDEN_STAT\"\n+++\n",
		"content/_index/stats_idx/disabled.md": "+++\nweight = 30\ndisabled = true\nvalue = \"888\"\nlabel = \"DISABLED_STAT\"\n+++\n",
		"content/_index/nav_fuzz.md": "+++\nfragment = \"nav\"\nweight = 1\nbreadcrumb = true\n[[buttons]]\n  url = \"/posts/\"\n+++\n",
		"content/_index/portfolio_fuzz/index.md": "+++\nfragment = \"portfolio\"\nweight = 40\ntitle = \"Portfolio\"\n+++\n",
		"content/_index/portfolio_fuzz/item.md": "+++\nweight = 10\ntitle = \"Item\"\nbackground = \"dark\"\n+++\nBody\n",
		"content/_index/repos_fuzz.md": "+++\nfragment = \"repositories_github\"\nweight = 50\nuser = \"okkur\"\ncount = -1\nallowlist = false\n+++\n",
		"content/_index/events_fuzz.md": "+++\nfragment = \"events_github\"\nweight = 55\nrepo = \"okkur/syna\"\ncount = -2\nallowlist = false\n+++\n",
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
		"content/_index/cookie_bad_btns.md": "+++\nfragment = \"cookie\"\nweight = 105\nposition = \"static\"\nbuttons = [\"Dismiss\"]\n+++\n",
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
		"content/_index/events_str_count.md": "+++\nfragment = \"events_github\"\nweight = 114\nrepo = \"okkur/syna\"\ncount = \"bad\"\n+++\n",
		"content/_index/repos_str_count.md": "+++\nfragment = \"repositories_github\"\nweight = 115\nuser = \"okkur\"\ncount = \"bad\"\n+++\n",
	}

	cfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n[params]\n  style = \"bad\"\n  colors = \"bad\"\n  fontawesome = \"bad\"\n"
	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(cfg), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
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
