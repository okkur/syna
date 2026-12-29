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

	// 1. Success path: renders non-fork repo card, filters out fork when display_forks=false
	okBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", testkit.DefaultMockGitHubReposJSON())
	patchedOK := strings.ReplaceAll(origTpl, "https://api.github.com/users/%s/repos", okBase+"/users/%s/repos")
	pub := testkit.BuildSite(t, map[string]string{
		"layouts/partials/fragments/repositories_github_local.html": patchedOK,
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md": "+++\nfragment = \"repositories_github_local\"\nweight = 30\nuser = \"okkur\"\ndisplay_forks = false\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg))

	html := testkit.ReadPublicFile(t, pub, "doc/index.html")
	testkit.AssertBalancedHTML(t, html, "doc/index.html")
	dom := testkit.ParseHTML(html)
	reposSec := dom.FindOne(testkit.Query{Tag: "section", ID: "repos"})
	if reposSec == nil {
		t.Fatal("missing section #repos")
	}
	cards := reposSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(cards) != 1 {
		t.Fatalf("expected 1 repository card, got %d", len(cards))
	}
	card := cards[0]
	if strings.TrimSpace(card.FindOne(testkit.Query{Tag: "h2", Class: "card-title"}).Text()) != "syna-core" {
		t.Fatal("unexpected card title")
	}
	starLink := card.FindOne(testkit.Query{Tag: "a"})
	if starLink.Attr("href") != "https://example.test/syna-core" || starLink.Attr("target") != "_blank" ||
		!strings.Contains(starLink.Text(), "42") || !strings.Contains(starLink.Text(), "Stars") {
		t.Fatalf("unexpected star link: %+v", starLink)
	}
	if icon := starLink.FindOne(testkit.Query{Tag: "i"}); icon == nil || icon.Attr("aria-hidden") != "true" {
		t.Fatalf("expected aria-hidden=true on repository GitHub icon, got %+v", icon)
	}
	if !strings.Contains(card.FindOne(testkit.Query{Tag: "div", Class: "card-subtitle"}).Text(), "Last updated on: 2026-01-15") ||
		strings.TrimSpace(card.FindOne(testkit.Query{Tag: "p", Class: "card-text"}).Text()) != "Primary non-fork repo" ||
		strings.Contains(html, "forked-repo") {
		t.Fatal("unexpected repository card body or leaked fork")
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
