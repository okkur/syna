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
}
