package testkit

import (
	"strings"
	"testing"
)

func TestParseHTMLAndQueries(t *testing.T) {
	t.Parallel()

	doc := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>Terms &amp; Conditions · nzt.ventures</title>
  <style>.a > .b { color: red; }</style>
</head>
<body class="bg-primary">
  <!-- comment with <div>unclosed -->
  <section id="hero" class="fragment hero">
    <svg aria-hidden="true"><path d="M0 0" /></svg>
    <a href="/docs/" target="_blank" rel="noopener noreferrer">Docs</a>
    <script id="tpl" type="text/x-js-template"><p class="text-center mt-4">${ if a < b }Hi${ end }</p></script>
    <script src="/syna-main.js" async defer></script>
    <input name="email" required />
  </section>
</body>
</html>`

	AssertBalancedHTML(t, doc, "sample doc")
	root := ParseHTML(doc)

	title := root.FindOne(Query{Tag: "title"})
	if title == nil || title.Text() != "Terms & Conditions · nzt.ventures" {
		t.Fatalf("title = %v, want decoded ampersand", title)
	}

	svg := root.FindOne(Query{Tag: "svg"})
	if svg == nil || len(svg.FindAll(Query{Tag: "path"})) != 1 {
		t.Fatalf("expected 1 <path> child inside <svg>")
	}

	link := root.FindOne(Query{Tag: "a", Attrs: map[string]string{"href": "/docs/"}})
	if link == nil || link.Attr("target") != "_blank" || link.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected link node: %+v", link)
	}

	tpl := root.FindOne(Query{Tag: "script", ID: "tpl"})
	if tpl == nil || !strings.Contains(tpl.Text(), `<p class="text-center mt-4">${ if a < b }Hi${ end }</p>`) {
		t.Fatalf("expected raw script template text, got %q", tpl.Text())
	}

	mainScript := root.FindOne(Query{Tag: "script", Attrs: map[string]string{"src": "/syna-main.js"}})
	if mainScript == nil || !mainScript.HasAttr("async") || !mainScript.HasAttr("defer") || mainScript.HasAttr("nomodule") {
		t.Fatalf("unexpected boolean attrs on script: %+v", mainScript)
	}

	inp := root.FindOne(Query{Tag: "input", HasAttrs: []string{"required"}})
	if inp == nil || inp.Attr("name") != "email" {
		t.Fatalf("expected required input, got %+v", inp)
	}

	// Text() on ancestor nodes skips <script> and <style> descendants,
	// while Text() directly on a <script> or <style> node returns its raw text.
	if got := root.Text(); strings.Contains(got, "color: red") || strings.Contains(got, "if a < b") {
		t.Fatalf("root.Text() should exclude <style>/<script> content, got %q", got)
	}
	if got := root.FindOne(Query{Tag: "section"}).Text(); strings.TrimSpace(got) != "Docs" {
		t.Fatalf("section.Text() = %q, want only visible text \"Docs\"", got)
	}
	style := root.FindOne(Query{Tag: "style"})
	if style == nil || style.Text() != ".a > .b { color: red; }" {
		t.Fatalf("style.Text() = %q, want raw style text", style.Text())
	}
}

func TestParseHTMLEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("UnterminatedComment", func(t *testing.T) {
		doc := `<div>visible</div><!-- unterminated <span>hidden`
		if err := CheckBalancedHTML(doc); err == nil || !strings.Contains(err.Error(), "unclosed HTML comment") {
			t.Fatalf("expected unclosed HTML comment error, got %v", err)
		}
		root := ParseHTML(doc)
		if got := root.Text(); got != "visible" {
			t.Fatalf("root.Text() = %q, want %q", got, "visible")
		}
		if span := root.FindOne(Query{Tag: "span"}); span != nil {
			t.Fatalf("expected no <span> inside unterminated comment, got %+v", span)
		}
		if err := CheckBalancedHTML(`<div>open<!-- unterminated`); err == nil ||
			!strings.Contains(err.Error(), "unclosed HTML comment") ||
			!strings.Contains(err.Error(), "unclosed tags: [div]") {
			t.Fatalf("expected both unclosed comment and unclosed <div> error, got %v", err)
		}
	})

	t.Run("GreaterThanInsideQuotedAttributes", func(t *testing.T) {
		doc := `<div id="expr" data-cmp="a > b" title='x > y'>content</div>`
		AssertBalancedHTML(t, doc, "greater-than in quoted attrs")
		root := ParseHTML(doc)
		div := root.FindOne(Query{Tag: "div", ID: "expr"})
		if div == nil {
			t.Fatal("missing div#expr")
		}
		if div.Attr("data-cmp") != "a > b" || div.Attr("title") != "x > y" || div.Text() != "content" {
			t.Fatalf("unexpected div attrs/text: attrs=%+v text=%q", div.Attrs, div.Text())
		}
	})

	t.Run("UnquotedMinifiedAttributes", func(t *testing.T) {
		doc := `<section id=main class=hero data-val=a&amp;b><img src=/img/logo.png alt=Logo><input type=email name=user required>Hello</section>`
		AssertBalancedHTML(t, doc, "unquoted minified attrs")
		root := ParseHTML(doc)
		sec := root.FindOne(Query{Tag: "section", ID: "main", Class: "hero"})
		if sec == nil || sec.Attr("data-val") != "a&b" || sec.Text() != "Hello" {
			t.Fatalf("unexpected section: %+v", sec)
		}
		img := sec.FindOne(Query{Tag: "img"})
		if img == nil || img.Attr("src") != "/img/logo.png" || img.Attr("alt") != "Logo" {
			t.Fatalf("unexpected img: %+v", img)
		}
		inp := sec.FindOne(Query{Tag: "input"})
		if inp == nil || inp.Attr("type") != "email" || inp.Attr("name") != "user" || !inp.HasAttr("required") {
			t.Fatalf("unexpected input: %+v", inp)
		}
	})
}

func TestCheckBalancedHTMLDetectsErrors(t *testing.T) {
	t.Parallel()

	if err := CheckBalancedHTML(`<div><span>ok</span></div>`); err != nil {
		t.Fatalf("expected balanced HTML, got %v", err)
	}
	if err := CheckBalancedHTML(`<div><span>mismatch</div></span>`); err == nil {
		t.Fatal("expected mismatch error")
	}
	if err := CheckBalancedHTML(`<div><span>unclosed</div>`); err == nil {
		t.Fatal("expected unclosed error")
	}
	if err := CheckBalancedHTML(`<div><p>unclosed`); err == nil {
		t.Fatal("expected unclosed error at EOF")
	}
	if err := CheckBalancedHTML(`<div><img src="/a.png" alt="a"></img></div>`); err == nil || !strings.Contains(err.Error(), "closing void tags") {
		t.Fatalf("expected closing void tag error, got %v", err)
	}
	if err := CheckBalancedHTML(`<div class="a" class="b">dup</div>`); err == nil || !strings.Contains(err.Error(), "duplicate attributes") {
		t.Fatalf("expected duplicate attribute error, got %v", err)
	}
	if err := CheckBalancedHTML(`<div><!-- unclosed</div>`); err == nil || !strings.Contains(err.Error(), "unclosed HTML comment") {
		t.Fatalf("expected unclosed comment error, got %v", err)
	}
}

func TestDiscoverAndAssertionHelpers(t *testing.T) {
	t.Parallel()

	frags := DiscoverFragments(t)
	if len(frags) < 30 {
		t.Fatalf("expected >= 30 discovered fragments, got %d", len(frags))
	}
	subitemFrags := DiscoverFragmentsMatching(t, "helpers/subitems.html")
	if len(subitemFrags) < 7 {
		t.Fatalf("expected >= 7 subitem fragments, got %v", subitemFrags)
	}
	condCSS := DiscoverConditionalFragmentCSS(t)
	if len(condCSS) < 10 {
		t.Fatalf("expected >= 10 conditional CSS files, got %v", condCSS)
	}
	locales := DiscoverI18nLocales(t)
	if len(locales) < 7 {
		t.Fatalf("expected >= 7 locales, got %v", locales)
	}

	kv := ParseKeyValuePipes(t, "a=1|empty=|b=x=y|")
	if kv["a"] != "1" || kv["empty"] != "" || kv["b"] != "x=y" || len(kv) != 3 {
		t.Fatalf("unexpected ParseKeyValuePipes result: %#v", kv)
	}

	goodDOM := ParseHTML(`<html><head><noscript><style>.ok{}</style></noscript></head><body><section id="s1"><div class="row"><div class="col"><div class="row"></div></div></div></section></body></html>`)
	seen := AssertUniqueIDs(t, goodDOM, "good")
	if seen["s1"] != "section" {
		t.Fatalf("expected s1 -> section, got %#v", seen)
	}
	AssertNoNestedRow(t, goodDOM, "good")
	AssertNoBodyNoscriptStyle(t, goodDOM, "good")
	AssertNoBadArtifacts(t, "<html><body>clean</body></html>", "good")
}
