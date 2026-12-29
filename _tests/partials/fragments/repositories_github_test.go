package fragments

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestRepositoriesGitHubFragmentCardsForkFilteringAndError(t *testing.T) {
	t.Parallel()

	origBytes, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "repositories_github.html"))
	if err != nil {
		t.Fatalf("read repositories_github.html: %v", err)
	}
	origTpl := string(origBytes)
	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

	// 1. Success path: renders non-fork repo card, filters out fork when display_forks=false,
	//    and verifies display_forks=true, allowlist, count, and sort.
	okBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", testkit.DefaultMockGitHubReposJSON())
	patchedOK := strings.ReplaceAll(origTpl, "https://api.github.com/users/%s/repos", okBase+"/users/%s/repos")
	if patchedOK == origTpl {
		t.Fatal("failed to patch GitHub API URL in repositories_github.html")
	}
	pub := testkit.BuildSite(t, map[string]string{
		"layouts/partials/fragments/repositories_github_local.html": patchedOK,
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md":      "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md":      "+++\nfragment = \"repositories_github_local\"\nweight = 30\nuser = \"okkur\"\ndisplay_forks = false\n+++\n",
		"content/doc/repos_all.md":  "+++\nfragment = \"repositories_github_local\"\nweight = 40\nuser = \"okkur\"\ndisplay_forks = true\nsort = \"name\"\n+++\n",
		"content/doc/repos_flt.md":  "+++\nfragment = \"repositories_github_local\"\nweight = 50\nuser = \"okkur\"\ndisplay_forks = true\nallowlist = [\"forked-repo\"]\ncount = 1\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg))

	html := testkit.ReadPublicFile(t, pub, "doc/index.html")
	testkit.AssertBalancedHTML(t, html, "doc/index.html")
	dom := testkit.ParseHTML(html)
	reposSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos"}, "#repos")
	cards := reposSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(cards) != 1 {
		t.Fatalf("expected 1 repository card, got %d", len(cards))
	}
	card := cards[0]
	if strings.TrimSpace(testkit.MustFindOne(t, card, testkit.Query{Tag: "h2", Class: "card-title"}, "card title").Text()) != "syna-core" {
		t.Fatal("unexpected card title")
	}
	starLink := testkit.MustFindOne(t, card, testkit.Query{Tag: "a"}, "star link")
	if starLink.Attr("href") != "https://example.test/syna-core" || starLink.Attr("target") != "_blank" ||
		starLink.Attr("rel") != "noopener noreferrer" ||
		!strings.Contains(starLink.Text(), "42") || !strings.Contains(starLink.Text(), "Stars") {
		t.Fatalf("unexpected star link: %+v", starLink.Attrs)
	}
	if icon := testkit.MustFindOne(t, starLink, testkit.Query{Tag: "i"}, "gh icon"); icon.Attr("aria-hidden") != "true" {
		t.Fatalf("expected aria-hidden=true on repository GitHub icon, got %+v", icon.Attrs)
	}
	if !strings.Contains(testkit.MustFindOne(t, card, testkit.Query{Tag: "div", Class: "card-subtitle"}, "subtitle").Text(), "Last updated on: 2026-01-15") ||
		strings.TrimSpace(testkit.MustFindOne(t, card, testkit.Query{Tag: "p", Class: "card-text"}, "card text").Text()) != "Primary non-fork repo" ||
		strings.Contains(reposSec.Text(), "forked-repo") {
		t.Fatal("unexpected repository card body or leaked fork")
	}

	// display_forks=true + sort="name" desc -> syna-core before forked-repo
	allSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_all"}, "#repos_all")
	allCards := allSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(allCards) != 2 ||
		!strings.Contains(allCards[0].Text(), "syna-core") ||
		!strings.Contains(allCards[1].Text(), "forked-repo") {
		t.Fatalf("display_forks=true sort=name expected [syna-core, forked-repo], got %d cards", len(allCards))
	}

	// allowlist + count=1 -> only forked-repo
	fltSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_flt"}, "#repos_flt")
	fltCards := fltSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(fltCards) != 1 || !strings.Contains(fltCards[0].Text(), "forked-repo") {
		t.Fatalf("allowlist+count expected only forked-repo, got %d cards", len(fltCards))
	}

	// Custom Site.Params.date_format
	pubFmt := testkit.BuildSite(t, map[string]string{
		"layouts/partials/fragments/repositories_github_local.html": patchedOK,
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md": "+++\nfragment = \"repositories_github_local\"\nweight = 30\nuser = \"okkur\"\ndisplay_forks = false\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg+"\n[params]\n  date_format = \"02.01.2006\"\n"))
	fmtHTML := testkit.ReadPublicFile(t, pubFmt, "doc/index.html")
	if !strings.Contains(fmtHTML, "Last updated on: 15.01.2026") {
		t.Fatal("expected custom Site.Params.date_format to format repositories_github date as 15.01.2026")
	}

	// 2. Error path: HTTP 404 fails build cleanly
	errBase := testkit.StartMockHTTPServer(t, http.StatusNotFound, "text/plain", []byte("not found"))
	patchedErr := strings.ReplaceAll(origTpl, "https://api.github.com/users/%s/repos", errBase+"/users/%s/repos")
	if patchedErr == origTpl {
		t.Fatal("failed to patch GitHub API URL for error case")
	}
	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"layouts/partials/fragments/repositories_github_local.html": patchedErr,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/repos.md": "+++\nfragment = \"repositories_github_local\"\nweight = 10\nuser = \"okkur\"\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg))
	if !strings.Contains(errOut, "Unable to load GitHub repositories") {
		t.Fatalf("expected GitHub error message, got:\n%s", errOut)
	}
}
