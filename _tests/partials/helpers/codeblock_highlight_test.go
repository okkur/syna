package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestDefaultCodeBlockSyntaxHighlightOverride(t *testing.T) {
	t.Parallel()

	content := "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Code\"\n+++\n\n" +
		"```sh\n# a comment\necho \"hello\"\n```\n\n" +
		"```toml\n# toml comment\nkey = \"value\"\n```\n\n" +
		"```sh {style=\"monokai\"}\n# explicit monokai\n```\n\n" +
		"```sh {hl_lines=[2]}\n# line 1\necho \"hi\"\n```\n\n" +
		"```sh {id=\"cb1\" class=\"extra\"}\n# attrs\n```\n\n" +
		"```\nplain block\n```\n\n" +
		"```unknownlang123\nfoo bar\n```\n"

	files := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": content,
	}

	// 1. Default site (no [markup.highlight]) upgrades monokai -> github-dark
	defaultPub := testkit.BuildSite(t, files)
	defaultHTML := testkit.ReadPublicFile(t, defaultPub, "index.html")
	if !strings.Contains(defaultHTML, "background-color:#0d1117") || !strings.Contains(defaultHTML, "color:#8b949e") {
		t.Fatalf("default site should render github-dark (#0d1117 / #8b949e), got:\n%s", defaultHTML)
	}
	// Check explicit per-block {style="monokai"} is honored while default blocks are not monokai
	if count := strings.Count(defaultHTML, "background-color:#272822"); count != 1 {
		t.Fatalf("expected exactly 1 monokai block (from explicit {style=\"monokai\"}), got %d", count)
	}
	if count := strings.Count(defaultHTML, "color:#75715e"); count != 1 {
		t.Fatalf("expected exactly 1 monokai comment color (from explicit {style=\"monokai\"}), got %d", count)
	}
	// Check {hl_lines=[2]} preserves line highlighting background on github-dark
	if !strings.Contains(defaultHTML, "background-color:#6e7681") {
		t.Fatal("expected {hl_lines=[2]} to preserve highlighted line background under github-dark")
	}
	// Check {id="cb1" class="extra"} attributes preserved
	if !strings.Contains(defaultHTML, `class="highlight extra" id="cb1"`) {
		t.Fatal("expected codeblock wrapper attributes id=\"cb1\" and class=\"extra\" to be preserved")
	}
	// Check plain block and unknown language remain unhighlighted
	if !strings.Contains(defaultHTML, "<pre tabindex=\"0\"><code>plain block</code></pre>") {
		t.Fatal("expected plain fenced code block without language to remain unhighlighted")
	}
	if !strings.Contains(defaultHTML, `<pre tabindex="0"><code class="language-unknownlang123" data-lang="unknownlang123">foo bar</code></pre>`) {
		t.Fatal("expected unknown language fenced code block to remain unhighlighted")
	}

	// 2. Explicit [markup.highlight] style = "dracula" is preserved
	draculaPub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.highlight]\n  style = \"dracula\"\n"))
	draculaHTML := testkit.ReadPublicFile(t, draculaPub, "index.html")
	if !strings.Contains(draculaHTML, "background-color:#282a36") {
		t.Fatal("explicit style = \"dracula\" should be preserved (#282a36)")
	}
	if strings.Contains(draculaHTML, "background-color:#0d1117") {
		t.Fatal("explicit style = \"dracula\" must not be overridden by github-dark")
	}

	// 3. Explicit [markup.highlight] noClasses = false emits class="chroma" without inline colors
	classPub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.highlight]\n  noClasses = false\n"))
	classHTML := testkit.ReadPublicFile(t, classPub, "index.html")
	if !strings.Contains(classHTML, `class="chroma"`) {
		t.Fatal("explicit noClasses = false should emit class=\"chroma\"")
	}
	if strings.Contains(classHTML, "background-color:#0d1117") || strings.Contains(classHTML, "color:#8b949e") {
		t.Fatal("explicit noClasses = false must not inject inline github-dark styles")
	}

	// 4. Explicit [markup.highlight] codeFences = false leaves fenced blocks unhighlighted
	noFencePub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.highlight]\n  codeFences = false\n"))
	noFenceHTML := testkit.ReadPublicFile(t, noFencePub, "index.html")
	if !strings.Contains(noFenceHTML, `<pre><code class="language-sh">`) {
		t.Fatal("explicit codeFences = false should emit plain <pre><code class=\"language-sh\">")
	}
	if strings.Contains(noFenceHTML, "background-color:#0d1117") || strings.Contains(noFenceHTML, `class="highlight"`) {
		t.Fatal("explicit codeFences = false must not highlight code fences")
	}
}
