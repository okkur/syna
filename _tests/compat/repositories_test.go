package compat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func runRepositoriesFixture(t *testing.T, body []byte, status int, params string, expectErr bool) string {
	t.Helper()
	endpoint := testkit.StartMockHTTPServer(t, status, "application/json", body)
	endpointPat := regexp.QuoteMeta(endpoint)

	siteDir := testkit.NewSiteDir(t)
	for _, rel := range []string{
		"fragments/repositories.html",
		"helpers/codehosting/backend.html",
		"helpers/codehosting/repositories.html",
		"helpers/codehosting/repository-languages.html",
		"helpers/container.html",
		"helpers/background-asset.html",
		"helpers/section-heading-level.html",
		"helpers/section-header.html",
		"helpers/text-color.html",
		"helpers/page-title.html",
		"helpers/safe-str.html",
		"helpers/safe-markdown.html",
		"helpers/warning.html",
	} {
		testkit.CopyThemePartial(t, siteDir, rel)
	}

	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.toml": fmt.Sprintf(
			"baseURL = \"https://example.invalid/\"\ntimeout = \"1s\"\ndisableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n"+
				"[params.repositories]\nuser = \"synthetic\"\napi_url = %q\n%s\n"+
				"[security.http]\nurls = ['^%s/users/synthetic/repos\\?per_page=100$']\n",
			endpoint, params, endpointPat,
		),
		"layouts/index.html": `{{- partial "fragments/repositories.html" (dict "self" . "page_scratch" .Store "Params" .Site.Params.repositories "Name" "repositories") -}}`,
		"content/_index.md":  "+++\ntitle = 'Synthetic'\n+++\n",
	}, nil)

	out, code, runErr := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		SkipTheme:   true,
		ExpectError: expectErr,
	})
	if expectErr {
		if code <= 0 {
			t.Fatalf("expected Hugo build to fail with positive exit code, got code=%d:\n%s", code, out)
		}
		return out
	}
	if runErr != nil {
		t.Fatalf("hugo build failed: %v", runErr)
	}
	html := testkit.ReadPublicFile(t, filepath.Join(siteDir, "public"), "index.html")
	testkit.AssertBalancedHTML(t, html, "repositories/index.html")
	testkit.AssertNoBadArtifacts(t, html, "repositories/index.html")
	return html
}

func TestRepositoriesSortCountAndForks(t *testing.T) {
	t.Parallel()

	data, _ := json.Marshal([]map[string]any{
		{"name": "low", "fork": false, "archived": false, "stargazers_count": 1, "html_url": "https://example.invalid/low", "updated_at": "2020-01-01T00:00:00Z", "description": "Description for low"},
		{"name": "fork", "fork": true, "archived": false, "stargazers_count": 100, "html_url": "https://example.invalid/fork", "updated_at": "2020-01-01T00:00:00Z", "description": "Description for fork"},
		{"name": "archived", "fork": false, "archived": true, "stargazers_count": 50, "html_url": "https://example.invalid/archived", "updated_at": "2025-01-01T00:00:00Z", "description": "Description for archived"},
		{"name": "high", "fork": false, "archived": false, "stargazers_count": 9, "html_url": "https://example.invalid/high", "updated_at": "2022-01-01T00:00:00Z", "description": "Description for high"},
	})

	html := runRepositoriesFixture(t, data, http.StatusOK, "count = 1", false)
	cards := testkit.ParseHTML(html).FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(cards))
	}
	titleEl := cards[0].FindOne(testkit.Query{Tag: "h2", Class: "card-title"})
	titleLink := cards[0].FindOne(testkit.Query{Tag: "a", Class: "repository-title-link"})
	starLink := cards[0].FindOne(testkit.Query{Tag: "a", Class: "repository-stars"})
	if titleEl == nil || titleLink == nil || starLink == nil ||
		strings.TrimSpace(titleEl.Text()) != "high" ||
		titleLink.Attr("href") != "https://example.invalid/high" ||
		titleLink.Attr("target") != "_blank" ||
		titleLink.Attr("rel") != "noopener noreferrer" ||
		strings.TrimSpace(titleLink.Text()) != "high" ||
		!strings.Contains(starLink.Text(), "9") ||
		starLink.Attr("href") != "https://example.invalid/high" ||
		starLink.Attr("target") != "_blank" ||
		starLink.Attr("rel") != "noopener noreferrer" ||
		!strings.Contains(cards[0].Text(), "Last updated on: 2022-01-01") ||
		!strings.Contains(cards[0].Text(), "Description for high") ||
		strings.Contains(html, `href="https://example.invalid/low"`) ||
		strings.Contains(html, `href="https://example.invalid/fork"`) ||
		strings.Contains(html, `href="https://example.invalid/archived"`) {
		t.Fatal("unexpected count=1 repository output")
	}

	titles := func(doc string) []string {
		var out []string
		for _, c := range testkit.ParseHTML(doc).FindAll(testkit.Query{Tag: "div", Class: "repository"}) {
			out = append(out, strings.TrimSpace(c.FindOne(testkit.Query{Tag: "h2", Class: "card-title"}).Text()))
		}
		return out
	}

	if got := titles(runRepositoriesFixture(t, data, http.StatusOK, "count = 2", false)); !slices.Equal(got, []string{"high", "low"}) {
		t.Fatalf("stars sort = %v, want [high low]", got)
	}
	if got := titles(runRepositoriesFixture(t, data, http.StatusOK, "count = 2\nsort = \"name\"", false)); !slices.Equal(got, []string{"high", "low"}) {
		t.Fatalf("name sort (asc) = %v, want [high low]", got)
	}
	if got := titles(runRepositoriesFixture(t, data, http.StatusOK, "count = 3\ndisplay_archived = true\nsort = \"updated\"", false)); !slices.Equal(got, []string{"archived", "high", "low"}) {
		t.Fatalf("updated sort (desc) = %v, want [archived high low]", got)
	}
}

func TestRepositoriesAllowlistAndDisplayForks(t *testing.T) {
	t.Parallel()

	data, _ := json.Marshal([]map[string]any{
		{"name": "selected", "fork": true, "stargazers_count": 1, "html_url": "https://example.invalid/selected", "updated_at": "2020-01-01T00:00:00Z", "description": "Desc selected"},
		{"name": "excluded", "fork": false, "stargazers_count": 1, "html_url": "https://example.invalid/excluded", "updated_at": "2020-01-01T00:00:00Z", "description": "Desc excluded"},
	})
	html := runRepositoriesFixture(t, data, http.StatusOK, "display_forks = true\nallowlist = [\"selected\"]", false)
	cards := testkit.ParseHTML(html).FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(cards))
	}
	titleEl := cards[0].FindOne(testkit.Query{Tag: "h2", Class: "card-title"})
	titleLink := cards[0].FindOne(testkit.Query{Tag: "a", Class: "repository-title-link"})
	starLink := cards[0].FindOne(testkit.Query{Tag: "a", Class: "repository-stars"})
	if titleEl == nil || titleLink == nil || starLink == nil ||
		strings.TrimSpace(titleEl.Text()) != "selected" ||
		titleLink.Attr("href") != "https://example.invalid/selected" ||
		titleLink.Attr("target") != "_blank" ||
		titleLink.Attr("rel") != "noopener noreferrer" ||
		strings.TrimSpace(titleLink.Text()) != "selected" ||
		starLink.Attr("href") != "https://example.invalid/selected" ||
		starLink.Attr("target") != "_blank" ||
		starLink.Attr("rel") != "noopener noreferrer" ||
		strings.Contains(html, `href="https://example.invalid/excluded"`) {
		t.Fatal("unexpected allowlist/display_forks output")
	}
}

func TestRepositoriesEmptyList(t *testing.T) {
	t.Parallel()

	html := runRepositoriesFixture(t, []byte("[]"), http.StatusOK, "", false)
	containers := testkit.ParseHTML(html).FindAll(testkit.Query{Tag: "div", Class: "repositories"})
	if len(containers) != 1 || len(containers[0].FindAll(testkit.Query{Tag: "div", Class: "repository"})) != 0 {
		t.Fatal("expected empty .repositories container")
	}
}

func TestRepositoriesNotFound(t *testing.T) {
	t.Parallel()

	out := runRepositoriesFixture(t, []byte("{}"), http.StatusNotFound, "", true)
	if !strings.Contains(out, "Unable to load GitHub repositories") || !strings.Contains(out, "resource not found") {
		t.Fatalf("unexpected 404 output:\n%s", out)
	}
}

func TestRepositoriesHTTPError(t *testing.T) {
	t.Parallel()

	out := runRepositoriesFixture(t, []byte("{}"), http.StatusInternalServerError, "", true)
	if !strings.Contains(out, "Unable to load GitHub repositories") ||
		!regexp.MustCompile(`(?i)(500\s+Internal Server Error|status code\s+500|\(500\))`).MatchString(out) {
		t.Fatalf("unexpected 500 output:\n%s", out)
	}
}

func TestRepositoriesInvalidJSON(t *testing.T) {
	t.Parallel()

	out := runRepositoriesFixture(t, []byte("invalid JSON"), http.StatusOK, "", true)
	if !strings.Contains(strings.ToLower(out), "unmarshal") {
		t.Fatalf("expected unmarshal error, got:\n%s", out)
	}
}
