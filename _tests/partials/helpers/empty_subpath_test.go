package helpers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEmptySubpathAcrossCollectionFragments(t *testing.T) {
	t.Parallel()

	// Dynamically discover every fragment calling helpers/empty-subpath.html so any
	// future collection fragment is automatically covered.
	frags := testkit.DiscoverFragmentsMatching(t, "helpers/empty-subpath.html")
	if len(frags) == 0 {
		t.Fatal("discovered 0 fragments calling helpers/empty-subpath.html")
	}

	for _, frag := range frags {
		frag := frag
		t.Run(frag, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{
				"assets/scripts/syna-head.js":                   "window.syna=window.syna||{};\n",
				"content/_index.md":                             "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md":                       "+++\nheadless = true\n+++\n",
				fmt.Sprintf("content/_index/empty_%s.md", frag): fmt.Sprintf("+++\nfragment = %q\nweight = 10\ntitle = \"EMPTY\"\n+++\n", frag),
			}
			expectedMsg := fmt.Sprintf(
				"Currently there is no configured %s content files present. To add new %s items add a content file within _index/empty_%s",
				frag, frag, frag,
			)

			// 1. Strict mode fails build with actionable message.
			errOut := testkit.BuildSiteExpectError(t, files)
			if !strings.Contains(errOut, expectedMsg) {
				t.Fatalf("expected error %q, got:\n%s", expectedMsg, errOut)
			}

			// 2. Demo mode + debug=true renders balanced HTML with exact .alert-danger.
			pub := testkit.BuildSite(
				t,
				files,
				testkit.WithExtraConfig("\n[params]\n  debug = true\n"),
				testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}),
			)
			debugHTML := testkit.ReadPublicFile(t, pub, "index.html")
			testkit.AssertBalancedHTML(t, debugHTML, frag+"/debug/index.html")
			dom := testkit.ParseHTML(debugHTML)
			alerts := dom.FindAll(testkit.Query{Tag: "div", Class: "alert-danger"})
			if len(alerts) != 1 || strings.TrimSpace(alerts[0].Text()) != expectedMsg {
				t.Fatalf("expected 1 alert with %q, got %d", expectedMsg, len(alerts))
			}

			// 3. Demo mode + debug=false suppresses .alert-danger.
			pubNoDebug := testkit.BuildSite(
				t,
				files,
				testkit.WithExtraConfig("\n[params]\n  debug = false\n"),
				testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}),
			)
			noDebugHTML := testkit.ReadPublicFile(t, pubNoDebug, "index.html")
			testkit.AssertBalancedHTML(t, noDebugHTML, frag+"/nodebug/index.html")
			if gotAlerts := testkit.ParseHTML(noDebugHTML).FindAll(testkit.Query{Tag: "div", Class: "alert-danger"}); len(gotAlerts) != 0 {
				t.Fatalf("debug=false expected 0 .alert-danger, got %d", len(gotAlerts))
			}

			// 4. All subitems hidden (hide=true) also triggers empty-subpath error in strict mode.
			allHiddenFiles := make(map[string]string, len(files)+2)
			for k, v := range files {
				allHiddenFiles[k] = v
			}
			allHiddenFiles[fmt.Sprintf("content/_index/empty_%s/index.md", frag)] = "+++\nheadless = true\n+++\n"
			allHiddenFiles[fmt.Sprintf("content/_index/empty_%s/h.md", frag)] = "+++\nweight = 10\ntitle = \"Hidden\"\nhide = true\n+++\n"
			hiddenErrOut := testkit.BuildSiteExpectError(t, allHiddenFiles)
			if !strings.Contains(hiddenErrOut, expectedMsg) {
				t.Fatalf("all-hidden subitems expected error %q, got:\n%s", expectedMsg, hiddenErrOut)
			}
		})
	}
}
