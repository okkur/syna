package fragments

import (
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
	}

	cfg := "\n[params.fontawesome]\n  disabled = true\n"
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
}
