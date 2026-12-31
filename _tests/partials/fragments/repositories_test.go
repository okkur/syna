package fragments

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestRepositoriesFragmentBackendsFilteringAndSorting(t *testing.T) {
	t.Parallel()

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

	// GitHub mock server supporting both /users/ and /orgs/ paths
	ghBody, _ := json.Marshal([]map[string]any{
		{
			"name":             "syna-core",
			"full_name":        "okkur/syna-core",
			"fork":             false,
			"archived":         false,
			"html_url":         "https://example.test/okkur/syna-core",
			"stargazers_count": 42,
			"updated_at":       "2026-01-15T12:00:00Z",
			"language":         "Go",
			"description":      "Primary non-fork repo",
		},
		{
			"name":             "alpha-archived",
			"full_name":        "okkur/alpha-archived",
			"fork":             false,
			"archived":         true,
			"html_url":         "https://example.test/okkur/alpha-archived",
			"stargazers_count": 99,
			"updated_at":       "2026-03-01T12:00:00Z",
			"language":         "CSS",
			"description":      "Archived repo",
		},
		{
			"name":             "forked-repo",
			"full_name":        "okkur/forked-repo",
			"fork":             true,
			"archived":         false,
			"html_url":         "https://example.test/okkur/forked-repo",
			"stargazers_count": 100,
			"updated_at":       "2026-02-01T12:00:00Z",
			"language":         "JS",
			"description":      "Forked repo",
		},
	})
	ghBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", ghBody)

	// GitLab mock server (subgroups encoded as %2F)
	glBody, _ := json.Marshal([]map[string]any{
		{
			"name":                "gl-app",
			"path_with_namespace": "acme/team/gl-app",
			"description":         "GitLab project",
			"web_url":             "https://gl.example.test/acme/team/gl-app",
			"star_count":          17,
			"last_activity_at":    "2026-04-10T09:00:00Z",
			"forked_from_project": nil,
			"archived":            false,
		},
		{
			"name":                "gl-fork",
			"path_with_namespace": "acme/team/gl-fork",
			"description":         "GitLab fork",
			"web_url":             "https://gl.example.test/acme/team/gl-fork",
			"star_count":          80,
			"last_activity_at":    "2026-05-01T09:00:00Z",
			"forked_from_project": map[string]any{"id": 123},
			"archived":            false,
		},
	})
	glBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", glBody)

	// Forgejo / Gitea / Codeberg mock server
	fjBody, _ := json.Marshal([]map[string]any{
		{
			"name":        "fj-tool",
			"full_name":   "forge/fj-tool",
			"description": "Forgejo utility",
			"html_url":    "https://fj.example.test/forge/fj-tool",
			"stars_count": 23,
			"updated_at":  "2026-06-20T14:00:00Z",
			"language":    "Rust",
			"fork":        false,
			"archived":    false,
		},
	})
	fjBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", fjBody)

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 10\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = false\n+++\n",
			ghBase,
		),
		"content/doc/repos_all.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 20\norg = \"okkur\"\napi_url = %q\ndisplay_forks = true\ndisplay_archived = true\nsort = \"name\"\ncount = 10\n+++\n",
			ghBase,
		),
		"content/doc/repos_updated.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 30\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = true\ndisplay_archived = true\nsort = \"updated\"\ncount = 2\n+++\n",
			ghBase,
		),
		"content/doc/repos_allow.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 40\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = true\nallowlist = [\"okkur/forked-repo\"]\n+++\n",
			ghBase,
		),
		"content/doc/repos_gl.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 50\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\norg = \"acme/team\"\n+++\n",
			glBase,
		),
		"content/doc/repos_fj.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 60\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nuser = \"forge\"\nicon = \"fas fa-code\"\n+++\n",
			fjBase,
		),
		"content/doc/repos_cb.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 70\nbackend = \"codeberg\"\napi_url = %q\norg = \"forge\"\n+++\n",
			fjBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg))

	html := testkit.ReadPublicFile(t, pub, "doc/index.html")
	testkit.AssertBalancedHTML(t, html, "doc/index.html")
	dom := testkit.ParseHTML(html)

	// Default filters exclude both forks and archived repos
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
	if starLink.Attr("href") != "https://example.test/okkur/syna-core" || starLink.Attr("target") != "_blank" ||
		starLink.Attr("rel") != "noopener noreferrer" ||
		!strings.Contains(starLink.Text(), "42") || !strings.Contains(starLink.Text(), "Stars") {
		t.Fatalf("unexpected star link: %+v", starLink.Attrs)
	}
	if icon := testkit.MustFindOne(t, starLink, testkit.Query{Tag: "i"}, "icon"); icon.Attr("aria-hidden") != "true" || !strings.Contains(icon.Attr("class"), "fa-github") {
		t.Fatalf("unexpected GitHub icon: %+v", icon.Attrs)
	}
	sub := testkit.MustFindOne(t, card, testkit.Query{Tag: "div", Class: "card-subtitle"}, "subtitle")
	if !strings.Contains(sub.Text(), "Last updated on: 2026-01-15") || !strings.Contains(sub.Text(), "Go") {
		t.Fatalf("unexpected subtitle text: %q", sub.Text())
	}
	if strings.TrimSpace(testkit.MustFindOne(t, card, testkit.Query{Tag: "p", Class: "card-text"}, "card text").Text()) != "Primary non-fork repo" {
		t.Fatal("unexpected card description")
	}

	// sort="name" is ascending: alpha-archived, forked-repo, syna-core
	allSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_all"}, "#repos_all")
	allCards := allSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(allCards) != 3 ||
		!strings.Contains(allCards[0].Text(), "alpha-archived") ||
		!strings.Contains(allCards[1].Text(), "forked-repo") ||
		!strings.Contains(allCards[2].Text(), "syna-core") {
		t.Fatalf("expected ascending name sort [alpha-archived, forked-repo, syna-core], got %d cards", len(allCards))
	}

	// sort="updated" desc: alpha-archived (2026-03-01), forked-repo (2026-02-01)
	updSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_updated"}, "#repos_updated")
	updCards := updSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(updCards) != 2 ||
		!strings.Contains(updCards[0].Text(), "alpha-archived") ||
		!strings.Contains(updCards[1].Text(), "forked-repo") {
		t.Fatalf("expected updated desc sort [alpha-archived, forked-repo], got %d cards", len(updCards))
	}

	// allowlist matches full_name
	allowSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_allow"}, "#repos_allow")
	allowCards := allowSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(allowCards) != 1 || !strings.Contains(allowCards[0].Text(), "forked-repo") {
		t.Fatalf("expected allowlist full_name match for forked-repo, got %d cards", len(allowCards))
	}

	// GitLab normalizes star_count, web_url, last_activity_at, forked_from_project
	glSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_gl"}, "#repos_gl")
	glCards := glSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(glCards) != 1 || !strings.Contains(glCards[0].Text(), "gl-app") || !strings.Contains(glCards[0].Text(), "17 Stars") ||
		!strings.Contains(glCards[0].Text(), "2026-04-10") || strings.Contains(glSec.Text(), "gl-fork") {
		t.Fatalf("unexpected GitLab repository card output: %q", glSec.Text())
	}
	if icon := testkit.MustFindOne(t, glCards[0], testkit.Query{Tag: "i"}, "gitlab icon"); !strings.Contains(icon.Attr("class"), "fa-gitlab") {
		t.Fatalf("expected fa-gitlab icon, got %+v", icon.Attrs)
	}

	// Forgejo with custom icon override + Codeberg preset
	fjSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_fj"}, "#repos_fj")
	fjCard := testkit.MustFindOne(t, fjSec, testkit.Query{Tag: "div", Class: "repository"}, "forgejo card")
	if !strings.Contains(fjCard.Text(), "fj-tool") || !strings.Contains(fjCard.Text(), "23 Stars") || !strings.Contains(fjCard.Text(), "Rust") {
		t.Fatalf("unexpected Forgejo card output: %q", fjCard.Text())
	}
	if icon := testkit.MustFindOne(t, fjCard, testkit.Query{Tag: "i"}, "custom icon"); !strings.Contains(icon.Attr("class"), "fa-code") {
		t.Fatalf("expected custom fa-code icon override, got %+v", icon.Attrs)
	}
	cbSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_cb"}, "#repos_cb")
	cbCard := testkit.MustFindOne(t, cbSec, testkit.Query{Tag: "div", Class: "repository"}, "codeberg card")
	if icon := testkit.MustFindOne(t, cbCard, testkit.Query{Tag: "i"}, "codeberg icon"); !strings.Contains(icon.Attr("class"), "fa-git-alt") {
		t.Fatalf("expected fa-git-alt default icon for codeberg, got %+v", icon.Attrs)
	}

	// Custom Site.Params.date_format
	pubFmt := testkit.BuildSite(t, map[string]string{
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 30\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = false\n+++\n",
			ghBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg+"\n[params]\n  date_format = \"02.01.2006\"\n"))
	fmtHTML := testkit.ReadPublicFile(t, pubFmt, "doc/index.html")
	if !strings.Contains(fmtHTML, "Last updated on: 15.01.2026") {
		t.Fatal("expected custom Site.Params.date_format to format repositories date as 15.01.2026")
	}

	// Validation errors: missing user/org, unsupported backend, forgejo missing url
	for name, fm := range map[string]struct {
		content string
		want    string
	}{
		"missing_target":      {"fragment = \"repositories\"\nweight = 10\n", "requires 'user' or 'org'"},
		"unsupported_backend": {"fragment = \"repositories\"\nweight = 10\nbackend = \"svn\"\nuser = \"okkur\"\n", "unsupported backend"},
		"forgejo_missing_url": {"fragment = \"repositories\"\nweight = 10\nbackend = \"forgejo\"\nuser = \"okkur\"\n", "requires 'base_url'"},
		"gitea_missing_url":   {"fragment = \"repositories\"\nweight = 10\nbackend = \"gitea\"\nuser = \"okkur\"\n", "requires 'base_url'"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out := testkit.BuildSiteExpectError(t, map[string]string{
				"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md": "+++\nheadless = true\n+++\n",
				"content/_index/repos.md": "+++\n" + fm.content + "+++\n",
			})
			if !strings.Contains(out, fm.want) {
				t.Fatalf("%s: expected error containing %q, got:\n%s", name, fm.want, out)
			}
		})
	}

	// Error path: HTTP 404 fails build cleanly with backend label
	errBase := testkit.StartMockHTTPServer(t, http.StatusNotFound, "text/plain", []byte("not found"))
	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/repos.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\norg = \"acme\"\n+++\n",
			errBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg))
	if !strings.Contains(errOut, "Unable to load GitLab repositories") {
		t.Fatalf("expected GitLab error message, got:\n%s", errOut)
	}
}
