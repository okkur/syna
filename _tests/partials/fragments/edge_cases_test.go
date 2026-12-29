package fragments

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCommit10PartialEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("publish-date omits zero undated page", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/list.md":   "+++\nfragment = \"list\"\nweight = 10\nsection = \"notes\"\ndisplay_date = true\n+++\n",
			"content/notes/_index.md":  "+++\ntitle = \"Notes\"\n+++\n",
			"content/notes/undated.md": "+++\nfragment = \"content\"\ntitle = \"Undated Note\"\n+++\nNo date here.\n",
		})
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "undated/index.html")
		listSec := testkit.MustFindOne(t, testkit.ParseHTML(html), testkit.Query{Tag: "section", ID: "list"})
		if !strings.Contains(listSec.Text(), "Undated Note") {
			t.Fatal("expected Undated Note to render inside #list")
		}
		if strings.Contains(html, "0001-01-01") || listSec.FindOne(testkit.Query{Class: "publish-date"}) != nil || listSec.FindOne(testkit.Query{Tag: "time"}) != nil {
			t.Fatalf("expected undated page to omit publish-date badge and zero time")
		}
	})

	t.Run("head monolingual BCP 47 locale", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"hugo.toml":               "baseURL = \"https://example.test/\"\ntheme = \"" + filepath.Base(testkit.RepoRoot()) + "\"\ntitle = \"PT Site\"\nlocale = \"pt-BR\"\ndefaultContentLanguage = \"pt\"\ndisableKinds = [\"rss\", \"taxonomy\"]\n[params.custom]\n  favicon = \"favicon.ico\"\n",
			"content/_index.md":       "+++\ntitle = \"Inicio\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Ola\"\n+++\n",
		})
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "pt-BR/index.html")
		htmlNode := testkit.MustFindOne(t, testkit.ParseHTML(html), testkit.Query{Tag: "html"})
		if htmlNode.Attr("lang") != "pt-BR" {
			t.Fatalf("expected <html lang=\"pt-BR\">, got %q", htmlNode.Attr("lang"))
		}
	})

	t.Run("warning helper safely handles literal percent signs", func(t *testing.T) {
		t.Parallel()
		siteDir := testkit.NewSiteDir(t)
		testkit.WriteSiteFiles(t, siteDir, map[string]string{
			"hugo.toml":               testkit.BaseConfig("", "") + "\n[params]\n  debug = true\n",
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/w.md":     "+++\nfragment = \"pctwarn\"\nweight = 10\n+++\n",
			"layouts/partials/fragments/pctwarn.html": `{{- partial "helpers/warning.html" (dict "Site" .Site "message" "100% done %s %d") -}}`,
		}, nil)
		out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
			ExtraEnv:    map[string]string{"PATH": ""},
			ExpectError: true,
		})
		if err != nil {
			t.Fatalf("unexpected runner error: %v", err)
		}
		if !strings.Contains(out, "100% done %s %d") || strings.Contains(out, "%!(") {
			t.Fatalf("warning.html mangled literal percent signs:\n%s", out)
		}
	})

	t.Run("embed responsive=false with media_source", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/embed.md":  "+++\nfragment = \"embed\"\nweight = 10\nresponsive = false\nsize = 50\nmedia_source = \"embeds/frame.html\"\ntitle = \"Frame\"\n+++\n",
			"static/embeds/frame.html": "<!doctype html><title>Frame</title><body>ok</body>",
		})
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		sec := dom.FindOne(testkit.Query{Tag: "section", ID: "embed"})
		if sec == nil || sec.FindOne(testkit.Query{Tag: "div", Class: "embed-responsive"}) != nil {
			t.Fatalf("expected responsive=false to omit .embed-responsive wrapper")
		}
		ifr := sec.FindOne(testkit.Query{Tag: "iframe"})
		if ifr == nil || !ifr.HasClass("w-100") || !strings.Contains(ifr.Attr("src"), "embeds/frame.html") {
			t.Fatalf("unexpected non-responsive iframe: %+v", ifr)
		}
	})

	t.Run("repositories_github missing user emits graceful warning", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/repos.md": "+++\nfragment = \"repositories_github\"\nweight = 10\n+++\n",
		}, testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "repos missing user")
		testkit.AssertNoBadArtifacts(t, html, "repos missing user")
		if dom := testkit.ParseHTML(html); dom.FindOne(testkit.Query{Tag: "section", ID: "repos"}) != nil {
			t.Fatal("expected repositories_github without user to omit fragment section")
		}
	})

	t.Run("pagination page 1 sets aria-disabled on prev/first", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Blog\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/list.md":  "+++\nfragment = \"list\"\nweight = 10\nsection = \"posts\"\n+++\n",
			"content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/p1.md":     "+++\nfragment = \"content\"\ntitle = \"P1\"\ndate = \"2025-01-01\"\n+++\n1\n",
			"content/posts/p2.md":     "+++\nfragment = \"content\"\ntitle = \"P2\"\ndate = \"2025-01-02\"\n+++\n2\n",
			"content/posts/p3.md":     "+++\nfragment = \"content\"\ntitle = \"P3\"\ndate = \"2025-01-03\"\n+++\n3\n",
		}, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "pagination-p1/index.html")
		dom := testkit.ParseHTML(html)
		disabled := dom.FindAll(testkit.Query{Tag: "li", Class: "disabled"})
		if len(disabled) < 1 {
			t.Fatalf("expected disabled pagination item(s) on page 1")
		}
		for _, li := range disabled {
			sp := li.FindOne(testkit.Query{Tag: "span", Class: "page-link"})
			if sp == nil || sp.Attr("aria-disabled") != "true" {
				t.Fatalf("expected disabled pagination <li> to contain <span class=\"page-link\" aria-disabled=\"true\">, got %+v", sp)
			}
		}
	})

	t.Run("section-header respects explicit bg override", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/hdr.md":   "+++\nfragment = \"hdrtest\"\nweight = 10\ntitle = \"Explicit BG\"\n+++\n",
			"layouts/partials/fragments/hdrtest.html": `{{- .self.Store.Set "bg" "light" -}}<section>{{- partial "helpers/section-header.html" (dict "self" .self "root" .root "bg" "dark" "params" .Params "page_scratch" .page_scratch) -}}</section>`,
		})
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		title := dom.FindOne(testkit.Query{Tag: "div", Class: "title"})
		if title == nil || !title.HasClass("text-white") {
			t.Fatalf("expected section-header explicit bg=\"dark\" to emit text-white, got %+v", title)
		}
	})
}
