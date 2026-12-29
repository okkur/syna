package helpers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEmptySubpathAcrossCollectionFragments(t *testing.T) {
	t.Parallel()

	for _, frag := range []string{"carousel", "items", "faq", "member", "portfolio", "pricing", "stats"} {
		frag := frag
		t.Run(frag, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{
				"assets/scripts/syna-head.js":                "window.syna=window.syna||{};\n",
				"content/_index.md":                          "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md":                    "+++\nheadless = true\n+++\n",
				fmt.Sprintf("content/_index/empty_%s.md", frag): fmt.Sprintf("+++\nfragment = %q\nweight = 10\ntitle = \"EMPTY\"\n+++\n", frag),
			}
			expectedMsg := fmt.Sprintf(
				"Currently there is no configured %s content files present. To add new %s items add a content file within _index/empty_%s",
				frag, frag, frag,
			)

			errOut := testkit.BuildSiteExpectError(t, files)
			if !strings.Contains(errOut, expectedMsg) {
				t.Fatalf("expected error %q, got:\n%s", expectedMsg, errOut)
			}

			pub := testkit.BuildSite(
				t,
				files,
				testkit.WithExtraConfig("\n[params]\n  debug = true\n"),
				testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}),
			)
			dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
			alerts := dom.FindAll(testkit.Query{Tag: "div", Class: "alert-danger"})
			if len(alerts) != 1 || strings.TrimSpace(alerts[0].Text()) != expectedMsg {
				t.Fatalf("expected 1 alert with %q, got %d", expectedMsg, len(alerts))
			}
		})
	}
}
