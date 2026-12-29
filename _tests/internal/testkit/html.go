package testkit

import (
	"fmt"
	"html"
	"strings"
	"testing"
)

var voidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

var rawTextTags = map[string]bool{
	"script": true,
	"style":  true,
}

var rcdataTags = map[string]bool{
	"textarea": true,
	"title":    true,
}

// HTMLNode represents a parsed HTML element or text node in a lightweight DOM tree.
type HTMLNode struct {
	Tag      string
	Attrs    map[string]string
	Children []*HTMLNode
	TextVal  string
	IsText   bool
}

// ID returns the node's id attribute or empty string.
func (n *HTMLNode) ID() string {
	if n == nil || n.Attrs == nil {
		return ""
	}
	return n.Attrs["id"]
}

// Attr returns the value of attribute name (or empty string if absent).
func (n *HTMLNode) Attr(name string) string {
	if n == nil || n.Attrs == nil {
		return ""
	}
	return n.Attrs[strings.ToLower(name)]
}

// HasAttr reports whether attribute name is present on the node (including boolean attributes).
func (n *HTMLNode) HasAttr(name string) bool {
	if n == nil || n.Attrs == nil {
		return false
	}
	_, ok := n.Attrs[strings.ToLower(name)]
	return ok
}

// Classes returns the whitespace-separated CSS class tokens on the node.
func (n *HTMLNode) Classes() []string {
	return strings.Fields(n.Attr("class"))
}

// HasClass reports whether the node has the CSS class cls.
func (n *HTMLNode) HasClass(cls string) bool {
	for _, c := range n.Classes() {
		if c == cls {
			return true
		}
	}
	return false
}

// Text returns the concatenated text content of the node and all its descendants,
// skipping <script> and <style> descendants (while still returning the raw text
// when called directly on a <script> or <style> node).
func (n *HTMLNode) Text() string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var walk func(*HTMLNode)
	walk = func(cur *HTMLNode) {
		if cur.IsText {
			b.WriteString(cur.TextVal)
			return
		}
		if cur != n && rawTextTags[cur.Tag] {
			return
		}
		for _, ch := range cur.Children {
			walk(ch)
		}
	}
	walk(n)
	return b.String()
}

// ElementChildren returns only the direct element children (skipping text nodes).
func (n *HTMLNode) ElementChildren() []*HTMLNode {
	if n == nil {
		return nil
	}
	var out []*HTMLNode
	for _, ch := range n.Children {
		if !ch.IsText {
			out = append(out, ch)
		}
	}
	return out
}

// Query specifies matching criteria for FindAll and FindOne.
type Query struct {
	Tag      string
	Class    string
	ID       string
	Attrs    map[string]string
	HasAttrs []string
}

func (n *HTMLNode) matches(q Query) bool {
	if n.IsText {
		return false
	}
	if q.Tag != "" && n.Tag != strings.ToLower(q.Tag) {
		return false
	}
	if q.ID != "" && n.ID() != q.ID {
		return false
	}
	if q.Class != "" && !n.HasClass(q.Class) {
		return false
	}
	for _, attr := range q.HasAttrs {
		if !n.HasAttr(attr) {
			return false
		}
	}
	for k, v := range q.Attrs {
		got, ok := n.Attrs[strings.ToLower(k)]
		if !ok || got != v {
			return false
		}
	}
	return true
}

// FindAll returns all descendant element nodes matching q in document order.
func (n *HTMLNode) FindAll(q Query) []*HTMLNode {
	if n == nil {
		return nil
	}
	var out []*HTMLNode
	var walk func(*HTMLNode)
	walk = func(cur *HTMLNode) {
		for _, ch := range cur.Children {
			if ch.IsText {
				continue
			}
			if ch.matches(q) {
				out = append(out, ch)
			}
			walk(ch)
		}
	}
	walk(n)
	return out
}

// FindOne returns the first descendant element node matching q, or nil if none exists.
func (n *HTMLNode) FindOne(q Query) *HTMLNode {
	matches := n.FindAll(q)
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

// MustFindOne returns the first descendant element node matching q, or fails t immediately.
func MustFindOne(t testing.TB, n *HTMLNode, q Query, label ...string) *HTMLNode {
	t.Helper()
	prefix := ""
	if len(label) > 0 && label[0] != "" {
		prefix = strings.Join(label, " ") + ": "
	}
	if n == nil {
		t.Fatalf("%sMustFindOne(%+v) called on nil node", prefix, q)
	}
	found := n.FindOne(q)
	if found == nil {
		t.Fatalf("%sMustFindOne: no descendant matching %+v", prefix, q)
	}
	return found
}

type htmlTokenKind int

const (
	tokText htmlTokenKind = iota
	tokStartTag
	tokSelfClosingTag
	tokEndTag
)

type htmlToken struct {
	kind  htmlTokenKind
	tag   string
	attrs map[string]string
	text  string
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isTagNameChar(b byte) bool {
	return isASCIIAlpha(b) || (b >= '0' && b <= '9') || b == '-' || b == ':' || b == '_'
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

// tokenizeHTML scans HTML5 markup, handling comments, declarations, raw text elements
// (<script>, <style>), void tags, self-closing tags, and quoted/unquoted/boolean attributes.
func tokenizeHTML(src string) []htmlToken {
	toks, _, _ := tokenizeHTMLStrict(src)
	return toks
}

func tokenizeHTMLStrict(src string) (tokens []htmlToken, dupAttrs []string, unclosedComment bool) {
	n := len(src)
	i := 0

	appendText := func(s string) {
		if s == "" {
			return
		}
		if len(tokens) > 0 && tokens[len(tokens)-1].kind == tokText {
			tokens[len(tokens)-1].text += s
			return
		}
		tokens = append(tokens, htmlToken{kind: tokText, text: s})
	}

	for i < n {
		lt := strings.IndexByte(src[i:], '<')
		if lt < 0 {
			appendText(html.UnescapeString(src[i:]))
			break
		}
		if lt > 0 {
			appendText(html.UnescapeString(src[i : i+lt]))
			i += lt
		}

		// Now src[i] == '<'
		if i+1 >= n {
			appendText("<")
			break
		}
		next := src[i+1]

		// Comment <!-- ... --> or declaration <!DOCTYPE ...>
		if next == '!' {
			if strings.HasPrefix(src[i:], "<!--") {
				end := strings.Index(src[i+4:], "-->")
				if end < 0 {
					unclosedComment = true
					break
				}
				i += 4 + end + 3
				continue
			}
			end := strings.IndexByte(src[i+2:], '>')
			if end < 0 {
				break
			}
			i += 2 + end + 1
			continue
		}

		// Processing instruction <? ... ?>
		if next == '?' {
			end := strings.IndexByte(src[i+2:], '>')
			if end < 0 {
				break
			}
			i += 2 + end + 1
			continue
		}

		// Closing tag </tag>
		if next == '/' {
			j := i + 2
			for j < n && isSpace(src[j]) {
				j++
			}
			nameStart := j
			for j < n && isTagNameChar(src[j]) {
				j++
			}
			tag := strings.ToLower(src[nameStart:j])
			end := strings.IndexByte(src[j:], '>')
			if end < 0 {
				break
			}
			i = j + end + 1
			if tag != "" {
				tokens = append(tokens, htmlToken{kind: tokEndTag, tag: tag})
			}
			continue
		}

		// Opening tag <tag ...>
		if !isASCIIAlpha(next) {
			appendText("<")
			i++
			continue
		}

		j := i + 1
		for j < n && isTagNameChar(src[j]) {
			j++
		}
		tag := strings.ToLower(src[i+1 : j])
		attrs := make(map[string]string)
		selfClosing := false

		for j < n {
			for j < n && isSpace(src[j]) {
				j++
			}
			if j >= n {
				break
			}
			if src[j] == '>' {
				j++
				break
			}
			if src[j] == '/' {
				if j+1 < n && src[j+1] == '>' {
					selfClosing = true
					j += 2
					break
				}
				j++
				continue
			}

			// Attribute name
			attrStart := j
			for j < n && !isSpace(src[j]) && src[j] != '=' && src[j] != '>' && src[j] != '/' {
				j++
			}
			attrName := strings.ToLower(src[attrStart:j])
			for j < n && isSpace(src[j]) {
				j++
			}
			var attrVal string
			if j < n && src[j] == '=' {
				j++
				for j < n && isSpace(src[j]) {
					j++
				}
				if j < n && (src[j] == '"' || src[j] == '\'') {
					quote := src[j]
					j++
					valStart := j
					for j < n && src[j] != quote {
						j++
					}
					attrVal = html.UnescapeString(src[valStart:j])
					if j < n && src[j] == quote {
						j++
					}
				} else {
					valStart := j
					for j < n && !isSpace(src[j]) && src[j] != '>' {
						j++
					}
					attrVal = html.UnescapeString(src[valStart:j])
				}
			}
			if attrName != "" {
				if _, exists := attrs[attrName]; exists {
					dupAttrs = append(dupAttrs, fmt.Sprintf("<%s %s>", tag, attrName))
				}
				attrs[attrName] = attrVal
			}
		}

		i = j
		if selfClosing {
			tokens = append(tokens, htmlToken{kind: tokSelfClosingTag, tag: tag, attrs: attrs})
			continue
		}
		tokens = append(tokens, htmlToken{kind: tokStartTag, tag: tag, attrs: attrs})

		// Raw text / RCDATA elements (<script>, <style>, <textarea>, <title>): consume verbatim until matching </tag>
		if rawTextTags[tag] || rcdataTags[tag] {
			isRCDATA := rcdataTags[tag]
			closePrefix := "</" + tag
			lower := strings.ToLower(src[i:])
			searchFrom := 0
			foundIdx := -1
			for {
				idx := strings.Index(lower[searchFrom:], closePrefix)
				if idx < 0 {
					break
				}
				absIdx := searchFrom + idx
				after := absIdx + len(closePrefix)
				if after < len(lower) && (lower[after] == '>' || isSpace(lower[after]) || lower[after] == '/') {
					foundIdx = absIdx
					break
				}
				searchFrom = absIdx + len(closePrefix)
			}
			if foundIdx < 0 {
				if i < n {
					raw := src[i:]
					if isRCDATA {
						raw = html.UnescapeString(raw)
					}
					tokens = append(tokens, htmlToken{kind: tokText, text: raw})
				}
				i = n
			} else {
				if foundIdx > 0 {
					raw := src[i : i+foundIdx]
					if isRCDATA {
						raw = html.UnescapeString(raw)
					}
					tokens = append(tokens, htmlToken{kind: tokText, text: raw})
				}
				i += foundIdx
			}
		}
	}

	return tokens, dupAttrs, unclosedComment
}

// ParseHTML parses htmlText into a lightweight DOM tree rooted at a synthetic "document" node.
func ParseHTML(htmlText string) *HTMLNode {
	root := &HTMLNode{Tag: "document", Attrs: map[string]string{}}
	stack := []*HTMLNode{root}

	for _, tok := range tokenizeHTML(htmlText) {
		switch tok.kind {
		case tokText:
			stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, &HTMLNode{
				IsText:  true,
				TextVal: tok.text,
			})
		case tokSelfClosingTag:
			node := &HTMLNode{Tag: tok.tag, Attrs: tok.attrs}
			stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, node)
		case tokStartTag:
			node := &HTMLNode{Tag: tok.tag, Attrs: tok.attrs}
			stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, node)
			if !voidTags[tok.tag] {
				stack = append(stack, node)
			}
		case tokEndTag:
			for idx := len(stack) - 1; idx >= 1; idx-- {
				if stack[idx].Tag == tok.tag {
					stack = stack[:idx]
					break
				}
			}
		}
	}
	return root
}

// CheckBalancedHTML verifies that all non-void, non-self-closing HTML tags are properly balanced,
// no closing void tags appear, no element has duplicate attributes, and no HTML comment is unclosed.
func CheckBalancedHTML(htmlText string) error {
	var stack []string
	var unmatched []string
	var closingVoid []string

	tokens, dupAttrs, unclosedComment := tokenizeHTMLStrict(htmlText)
	for _, tok := range tokens {
		switch tok.kind {
		case tokStartTag:
			if !voidTags[tok.tag] {
				stack = append(stack, tok.tag)
			}
		case tokSelfClosingTag:
			// Self-closing tags do not push onto the stack.
		case tokEndTag:
			if voidTags[tok.tag] {
				closingVoid = append(closingVoid, fmt.Sprintf("</%s>", tok.tag))
				continue
			}
			if len(stack) == 0 || stack[len(stack)-1] != tok.tag {
				tail := stack
				if len(tail) > 3 {
					tail = tail[len(tail)-3:]
				}
				unmatched = append(unmatched, fmt.Sprintf("</%s> (stack=%v)", tok.tag, tail))
			} else {
				stack = stack[:len(stack)-1]
			}
		}
	}

	var errs []string
	if unclosedComment {
		errs = append(errs, "unclosed HTML comment")
	}
	if len(dupAttrs) > 0 {
		errs = append(errs, fmt.Sprintf("duplicate attributes: %v", dupAttrs))
	}
	if len(closingVoid) > 0 {
		errs = append(errs, fmt.Sprintf("closing void tags: %v", closingVoid))
	}
	if len(unmatched) > 0 {
		errs = append(errs, fmt.Sprintf("unmatched closing tags: %v", unmatched))
	}
	if len(stack) > 0 {
		errs = append(errs, fmt.Sprintf("unclosed tags: %v", stack))
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// AssertBalancedHTML fails t if htmlText contains any unmatched or unclosed HTML tags.
func AssertBalancedHTML(t testing.TB, htmlText, label string) {
	t.Helper()
	if err := CheckBalancedHTML(htmlText); err != nil {
		t.Fatalf("unbalanced HTML in %s: %v", label, err)
	}
}
