package architecture

import (
	"encoding/xml"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

type rssAtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssMediaContent struct {
	URL    string `xml:"url,attr"`
	Medium string `xml:"medium,attr"`
}

type rssGUID struct {
	IsPermaLink string `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

type rssItem struct {
	Title          string           `xml:"title"`
	Link           string           `xml:"link"`
	PubDate        string           `xml:"pubDate"`
	Author         string           `xml:"author"`
	Creator        string           `xml:"http://purl.org/dc/elements/1.1/ creator"`
	GUID           rssGUID          `xml:"guid"`
	Categories     []string         `xml:"category"`
	MediaContent   *rssMediaContent `xml:"http://search.yahoo.com/mrss/ content"`
	Description    string           `xml:"description"`
	ContentEncoded string           `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
}

type rssAnyLink struct {
	XMLName xml.Name
	Href    string `xml:"href,attr"`
	Rel     string `xml:"rel,attr"`
	Type    string `xml:"type,attr"`
	Value   string `xml:",chardata"`
}

type rssChannel struct {
	Title          string       `xml:"title"`
	Description    string       `xml:"description"`
	Generator      string       `xml:"generator"`
	Language       string       `xml:"language"`
	ManagingEditor string       `xml:"managingEditor"`
	WebMaster      string       `xml:"webMaster"`
	Copyright      string       `xml:"copyright"`
	LastBuildDate  string       `xml:"lastBuildDate"`
	RawLinks       []rssAnyLink `xml:"link"`
	Items          []rssItem    `xml:"item"`
}

func (c rssChannel) link() string {
	for _, l := range c.RawLinks {
		if l.XMLName.Space == "" {
			return l.Value
		}
	}
	return ""
}

func (c rssChannel) atomLink() rssAtomLink {
	for _, l := range c.RawLinks {
		if l.XMLName.Space == "http://www.w3.org/2005/Atom" {
			return rssAtomLink{Href: l.Href, Rel: l.Rel, Type: l.Type}
		}
	}
	return rssAtomLink{}
}

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

func parseRSSFile(t *testing.T, pubDir, relPath string) rssFeed {
	t.Helper()
	raw := testkit.ReadPublicFile(t, pubDir, relPath)
	testkit.AssertNoBadArtifacts(t, raw, relPath)
	if !strings.HasPrefix(strings.TrimSpace(raw), `<?xml version="1.0"`) {
		t.Fatalf("%s missing XML declaration: %.80q", relPath, raw)
	}
	var feed rssFeed
	if err := xml.Unmarshal([]byte(raw), &feed); err != nil {
		t.Fatalf("%s invalid XML: %v\n%s", relPath, err, raw)
	}
	if feed.Version != "2.0" {
		t.Fatalf("%s rss version = %q, want 2.0", relPath, feed.Version)
	}
	return feed
}

func findRSSItemByLink(t *testing.T, feed rssFeed, link, label string) rssItem {
	t.Helper()
	for _, it := range feed.Channel.Items {
		if it.Link == link {
			return it
		}
	}
	var got []string
	for _, it := range feed.Channel.Items {
		got = append(got, it.Link)
	}
	t.Fatalf("%s: item with link %q not found; got %v", label, link, got)
	return rssItem{}
}

func assertFileNotExists(t *testing.T, pubDir, relPath string) {
	t.Helper()
	p := filepath.Join(pubDir, filepath.FromSlash(relPath))
	if _, err := os.Stat(p); err == nil {
		t.Fatalf("expected %s NOT to exist in public/, but it does", relPath)
	}
}

func assertValidAbsHTTPURL(t *testing.T, raw, label string) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("%s: invalid URL %q: %v", label, raw, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		t.Fatalf("%s: URL %q must be an absolute http(s) URL with host", label, raw)
	}
}

func assertValidRSSFeed(t *testing.T, feed rssFeed, label string) {
	t.Helper()
	assertValidAbsHTTPURL(t, feed.Channel.link(), label+" channel <link>")
	al := feed.Channel.atomLink()
	if al.Rel != "self" || al.Type != "application/rss+xml" {
		t.Fatalf("%s channel <atom:link> = %+v, want rel=self type=application/rss+xml", label, al)
	}
	assertValidAbsHTTPURL(t, al.Href, label+" channel <atom:link href>")
	for i, it := range feed.Channel.Items {
		itemLabel := fmt.Sprintf("%s item[%d]", label, i)
		assertValidAbsHTTPURL(t, it.Link, itemLabel+" <link>")
		if it.GUID.Value == "" {
			t.Fatalf("%s <guid> is empty", itemLabel)
		}
		if it.GUID.IsPermaLink == "true" {
			assertValidAbsHTTPURL(t, it.GUID.Value, itemLabel+" <guid isPermaLink=true>")
		}
		if it.MediaContent != nil {
			assertValidAbsHTTPURL(t, it.MediaContent.URL, itemLabel+" <media:content url>")
		}
		if it.Author != "" && it.Creator != "" {
			t.Fatalf("%s must not emit both <author> (%q) and <dc:creator> (%q)", itemLabel, it.Author, it.Creator)
		}
	}
}

func rssTestConfig(extra string) string {
	return fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"RSS & Feed Site\"\n"+
			"copyright = \"© 2026 **Okkur**\"\n"+
			"theme = %q\n"+
			"locale = \"en-us\"\n"+
			"defaultContentLanguage = \"en\"\n"+
			"[outputs]\n"+
			"  home = [\"HTML\", \"JSON\", \"RSS\"]\n"+
			"  section = [\"HTML\"]\n"+
			"  taxonomy = [\"HTML\"]\n"+
			"  term = [\"HTML\", \"RSS\"]\n"+
			"[params]\n"+
			"  name = \"Site Org\"\n"+
			"  description = \"Site & RSS description\"\n"+
			"%s",
		filepath.Base(testkit.RepoRoot()),
		extra,
	)
}

func TestRSSFragmentAwareItemExtraction(t *testing.T) {
	t.Parallel()

	extra := "[params.author]\n  name = \"Default Author\"\n  email = \"team@example.test\"\n[markup.goldmark.renderer]\n  unsafe = true\n"
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                rssTestConfig(extra),
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":   "+++\ntitle = \"Blog & Notes\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/blog/_index/intro.md":   "+++\nfragment = \"content\"\nweight = 10\n+++\nBlog section **summary** description.\n",

		// Multi-fragment bundle: metadata on content.md, slotted author.md, bundle image
		"content/blog/bundle/index.md":   "+++\n+++\n",
		"content/blog/bundle/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Bundle **Post** & \\\"More\\\" < 2\"\ndate = \"2026-03-10\"\ncategories = [\"Guides & Tips\", \"Hugo\"]\nsummary = \"Custom **markdown** summary.\"\n[asset]\n  image = \"hero.png\"\n+++\nFull body of bundle post.\n",
		"content/blog/bundle/author.md":  "+++\nfragment = \"author\"\nslot = \"content/after-content\"\nweight = 20\nname = \"Jane Doe\"\n+++\nBio\n",

		// Single-file bundle with <!--more-->, page description override, static image, page author map
		"content/blog/single/index.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Single Post\"\ndescription = \"Explicit <desc> & override\"\ndate = \"2026-03-05\"\ncategories = [\"News\"]\n[author]\n  name = \"John Smith\"\n  email = \"john@example.test\"\n[asset]\n  image = \"static-card.png\"\n+++\nIntro before more.\n\n<!--more-->\n\nBody after more.\n",

		// Undated post with data: URI image (must omit pubDate and media:content)
		"content/blog/undated/index.md": "+++\ntitle = \"Undated Post\"\n+++\n",
		"content/blog/undated/content.md": "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"data:image/png;base64,iVBORw0KGgo=\"\n+++\nUndated summary text.\n",

		// More-marker summary without description override + hidden/disabled lower-weight content fragments
		"content/blog/more/index.md":    "+++\ntitle = \"More Marker Post\"\ndate = \"2026-03-01\"\n+++\n",
		"content/blog/more/hidden.md":   "+++\nfragment = \"content\"\nweight = 1\nhide = true\ntitle = \"HIDDEN\"\n+++\nShould not be used.\n",
		"content/blog/more/disabled.md": "+++\nfragment = \"content\"\nweight = 2\ndisabled = true\ntitle = \"DISABLED\"\n+++\nShould not be used.\n",
		"content/blog/more/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nVisible **lead**.\n\n<!--more-->\n\nRest of article.\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/blog/bundle/hero.png": testkit.PNG1x1,
		"static/images/static-card.png": testkit.PNG1x1,
	}))

	blogFeed := parseRSSFile(t, pub, "blog/index.xml")
	assertValidRSSFeed(t, blogFeed, "blog/index.xml")
	ch := blogFeed.Channel
	if ch.Title != "Blog & Notes \u00b7 RSS & Feed Site" {
		t.Fatalf("channel title = %q", ch.Title)
	}
	if ch.link() != "https://example.test/blog/" {
		t.Fatalf("channel link = %q", ch.link())
	}
	if ch.Description != "Blog section summary description." {
		t.Fatalf("channel description = %q", ch.Description)
	}
	if ch.Generator != "Hugo" || ch.Language != "en-us" {
		t.Fatalf("generator/language = (%q, %q)", ch.Generator, ch.Language)
	}
	if ch.ManagingEditor != "team@example.test (Default Author)" || ch.WebMaster != "team@example.test (Default Author)" {
		t.Fatalf("editor/webmaster = (%q, %q)", ch.ManagingEditor, ch.WebMaster)
	}
	if ch.Copyright != "© 2026 Okkur" {
		t.Fatalf("copyright = %q", ch.Copyright)
	}
	if !strings.Contains(ch.LastBuildDate, "10 Mar 2026") {
		t.Fatalf("lastBuildDate = %q, want 10 Mar 2026", ch.LastBuildDate)
	}
	if al := ch.atomLink(); al.Href != "https://example.test/blog/index.xml" || al.Rel != "self" || al.Type != "application/rss+xml" {
		t.Fatalf("atom:link = %+v", al)
	}
	if len(ch.Items) != 4 {
		t.Fatalf("got %d items, want 4", len(ch.Items))
	}

	// Sort order: bundle (Mar 10), single (Mar 5), more (Mar 1), undated (no pubDate)
	wantOrder := []string{
		"https://example.test/blog/bundle/",
		"https://example.test/blog/single/",
		"https://example.test/blog/more/",
		"https://example.test/blog/undated/",
	}
	for i, want := range wantOrder {
		if ch.Items[i].Link != want {
			t.Fatalf("item[%d].Link = %q, want %q", i, ch.Items[i].Link, want)
		}
	}

	bundle := ch.Items[0]
	if bundle.Title != "Bundle Post & \u201cMore\u201d < 2" {
		t.Fatalf("bundle title = %q", bundle.Title)
	}
	if bundle.GUID.Value != "https://example.test/blog/bundle/" || bundle.GUID.IsPermaLink != "true" {
		t.Fatalf("bundle guid = %+v", bundle.GUID)
	}
	if !strings.Contains(bundle.PubDate, "10 Mar 2026") {
		t.Fatalf("bundle pubDate = %q", bundle.PubDate)
	}
	if bundle.Creator != "" {
		t.Fatalf("bundle dc:creator = %q, want empty when <author> is emitted", bundle.Creator)
	}
	if bundle.Author != "team@example.test (Jane Doe)" {
		t.Fatalf("bundle author = %q", bundle.Author)
	}
	if !slices.Equal(bundle.Categories, []string{"Guides & Tips", "Hugo"}) {
		t.Fatalf("bundle categories = %v", bundle.Categories)
	}
	if bundle.MediaContent == nil || bundle.MediaContent.URL != "https://example.test/blog/bundle/hero.png" || bundle.MediaContent.Medium != "image" {
		t.Fatalf("bundle media:content = %+v", bundle.MediaContent)
	}
	if !strings.Contains(bundle.Description, "<strong>markdown</strong>") {
		t.Fatalf("bundle description = %q, want markdown HTML", bundle.Description)
	}
	if bundle.ContentEncoded != "" {
		t.Fatalf("bundle unexpectedly emitted content:encoded when full_content is false")
	}

	single := ch.Items[1]
	if single.Description != "Explicit <desc> & override" {
		t.Fatalf("single description = %q", single.Description)
	}
	if single.Creator != "" || single.Author != "john@example.test (John Smith)" {
		t.Fatalf("single author/creator = (%q, %q)", single.Author, single.Creator)
	}
	if single.MediaContent == nil || single.MediaContent.URL != "https://example.test/images/static-card.png" {
		t.Fatalf("single media:content = %+v", single.MediaContent)
	}

	more := ch.Items[2]
	if !strings.Contains(more.Description, "<strong>lead</strong>") || strings.Contains(more.Description, "Rest of article") || strings.Contains(more.Description, "Should not be used") {
		t.Fatalf("more description = %q", more.Description)
	}

	undated := ch.Items[3]
	if undated.PubDate != "" {
		t.Fatalf("undated item unexpectedly emitted pubDate = %q", undated.PubDate)
	}
	if undated.MediaContent != nil {
		t.Fatalf("undated item with data: URI unexpectedly emitted media:content = %+v", undated.MediaContent)
	}
	if undated.Creator != "" || undated.Author != "team@example.test (Default Author)" {
		t.Fatalf("undated author/creator = (%q, %q)", undated.Author, undated.Creator)
	}

	// Global feed matches section feed
	homeFeed := parseRSSFile(t, pub, "index.xml")
	assertValidRSSFeed(t, homeFeed, "index.xml")
	if homeFeed.Channel.Title != "RSS & Feed Site" {
		t.Fatalf("home title = %q", homeFeed.Channel.Title)
	}
	if homeFeed.Channel.Description != "Site & RSS description" {
		t.Fatalf("home description = %q", homeFeed.Channel.Description)
	}
	if len(homeFeed.Channel.Items) != 4 {
		t.Fatalf("home items = %d, want 4", len(homeFeed.Channel.Items))
	}
}

func TestRSSScopingGlobalAggregationAndOptOut(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                      rssTestConfig(""),
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_global/index.md":       "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":         "+++\nfragment = \"nav\"\nweight = 10\n+++\n",
		"content/about/index.md":         "+++\ntitle = \"About\"\ndate = \"2026-01-01\"\n+++\nStatic about page.\n",
		"content/release/index.md":       "+++\ntitle = \"Release Note\"\ndate = \"2026-03-20\"\nrss = true\n+++\nOpted-in standalone page.\n",
		"content/docs/_index.md":         "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/guide/index.md":    "+++\ntitle = \"Guide\"\ndate = \"2026-03-15\"\n+++\nDoc guide.\n",
		"content/blog/_index.md":         "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/p1/index.md":       "+++\ntitle = \"Post 1\"\ndate = \"2026-03-10\"\n+++\nP1.\n",
		"content/blog/hidden/index.md":   "+++\ntitle = \"Hidden Post\"\ndate = \"2026-03-12\"\nrss = false\n+++\nNo feed.\n",
		"content/blog/disabled/index.md": "+++\ntitle = \"Disabled Post\"\ndate = \"2026-03-13\"\ndisabled = true\n+++\nNo feed.\n",
		"content/blog/author-1/_index.md":      "+++\ntitle = \"Author 1\"\n+++\n",
		"content/blog/author-1/sub/index.md":   "+++\ntitle = \"Nested Post\"\ndate = \"2026-03-11\"\n+++\nNested.\n",
		"content/blog/private/_index.md":       "+++\ntitle = \"Private\"\nrss = false\n+++\n",
		"content/blog/private/secret/index.md": "+++\ntitle = \"Secret Post\"\ndate = \"2026-03-14\"\n+++\nExcluded by subsection.\n",
		"content/dev/blog/_index.md":           "+++\ntitle = \"Dev Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/dev/blog/d1/index.md":         "+++\ntitle = \"Dev Post\"\ndate = \"2026-03-09\"\n+++\nD1.\n",
		// Non-headless _index and _global bundles inside blog must still be filtered out.
		"content/blog/_index/index.md": "+++\ntitle = \"Should Exclude Index\"\n+++\n",
		"content/blog/_global/index.md": "+++\ntitle = \"Should Exclude Global\"\n+++\n",
	}, testkit.WithExpectedWarnings(regexp.MustCompile(`syna-non-headless-bundle|Page bundle "blog/_(global|index)/index\.md"`)))

	assertFileNotExists(t, pub, "docs/index.xml")
	assertFileNotExists(t, pub, "categories/index.xml")

	blogFeed := parseRSSFile(t, pub, "blog/index.xml")
	assertValidRSSFeed(t, blogFeed, "blog/index.xml")
	var blogLinks []string
	for _, it := range blogFeed.Channel.Items {
		blogLinks = append(blogLinks, it.Link)
	}
	wantBlog := []string{
		"https://example.test/blog/author-1/sub/",
		"https://example.test/blog/p1/",
	}
	if !slices.Equal(blogLinks, wantBlog) {
		t.Fatalf("blog/index.xml links = %v, want %v", blogLinks, wantBlog)
	}

	devBlogFeed := parseRSSFile(t, pub, "dev/blog/index.xml")
	assertValidRSSFeed(t, devBlogFeed, "dev/blog/index.xml")
	if len(devBlogFeed.Channel.Items) != 1 || devBlogFeed.Channel.Items[0].Link != "https://example.test/dev/blog/d1/" {
		t.Fatalf("dev/blog/index.xml items = %+v", devBlogFeed.Channel.Items)
	}

	homeFeed := parseRSSFile(t, pub, "index.xml")
	assertValidRSSFeed(t, homeFeed, "index.xml")
	var homeLinks []string
	for _, it := range homeFeed.Channel.Items {
		homeLinks = append(homeLinks, it.Link)
	}
	wantHome := []string{
		"https://example.test/release/",
		"https://example.test/blog/author-1/sub/",
		"https://example.test/blog/p1/",
		"https://example.test/dev/blog/d1/",
	}
	if !slices.Equal(homeLinks, wantHome) {
		t.Fatalf("index.xml links = %v, want %v", homeLinks, wantHome)
	}
}

func TestRSSParamsSectionsMainSectionsLimitAndFullContent(t *testing.T) {
	t.Parallel()

	// 1. [params.rss] sections (including nested section path), limit, full_content, CDATA escape, per-page & per-section overrides
	extra := "[markup.goldmark.renderer]\n  unsafe = true\n[services.rss]\n  limit = 2\n[params.rss]\n  sections = [\"dev/blog\"]\n  full_content = true\n"
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                   rssTestConfig(extra),
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":      "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/b1/index.md":    "+++\ntitle = \"Blog Post\"\ndate = \"2026-03-30\"\n+++\nNot in home feed.\n",
		"content/dev/blog/_index.md":  "+++\ntitle = \"Dev Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/dev/blog/d1/index.md": "+++\ntitle = \"D1\"\ndate = \"2026-03-20\"\n+++\n",
		"content/dev/blog/d1/p1.md":   "+++\nfragment = \"content\"\nweight = 10\n+++\nFirst fragment with marker.\n\n<pre>]]&gt;</pre>\n\n<script>/* ]]> */</script>\n",
		"content/dev/blog/d1/p2.md":   "+++\nfragment = \"content\"\nweight = 20\n+++\nSecond fragment.\n",
		"content/dev/blog/d1/slot.md": "+++\nfragment = \"content\"\nslot = \"p1/after-content\"\nweight = 5\n+++\nSLOTTED_MUST_NOT_APPEAR\n",
		"content/dev/blog/d2/index.md": "+++\ntitle = \"D2\"\ndate = \"2026-03-19\"\nrss_full_content = false\n+++\nOverride off.\n",
		"content/dev/blog/d3/index.md": "+++\ntitle = \"D3\"\ndate = \"2026-03-18\"\n+++\nShould be truncated by limit.\n",
	})

	homeFeed := parseRSSFile(t, pub, "index.xml")
	assertValidRSSFeed(t, homeFeed, "index.xml")
	if len(homeFeed.Channel.Items) != 2 {
		t.Fatalf("home feed with limit=2 got %d items, want 2", len(homeFeed.Channel.Items))
	}
	d1 := findRSSItemByLink(t, homeFeed, "https://example.test/dev/blog/d1/", "home")
	if !strings.Contains(d1.ContentEncoded, "First fragment") || !strings.Contains(d1.ContentEncoded, "Second fragment") {
		t.Fatalf("d1 content:encoded missing fragments: %q", d1.ContentEncoded)
	}
	if strings.Index(d1.ContentEncoded, "First fragment") > strings.Index(d1.ContentEncoded, "Second fragment") {
		t.Fatalf("d1 content:encoded fragments out of weight order: %q", d1.ContentEncoded)
	}
	if !strings.Contains(d1.ContentEncoded, "]]>") {
		t.Fatalf("d1 content:encoded did not round-trip literal ]]>: %q", d1.ContentEncoded)
	}
	if strings.Contains(d1.ContentEncoded, "SLOTTED_MUST_NOT_APPEAR") {
		t.Fatalf("d1 content:encoded leaked slotted content fragment: %q", d1.ContentEncoded)
	}
	d2 := findRSSItemByLink(t, homeFeed, "https://example.test/dev/blog/d2/", "home")
	if d2.ContentEncoded != "" {
		t.Fatalf("d2 with rss_full_content=false unexpectedly emitted content:encoded: %q", d2.ContentEncoded)
	}

	// 2. [params] mainSections fallback + section-level rss_full_content = true
	msExtra := "  mainSections = [\"news\"]\n"
	msPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               rssTestConfig(msExtra),
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/news/_index.md":  "+++\ntitle = \"News\"\noutputs = [\"HTML\", \"RSS\"]\nrss_full_content = true\n+++\n",
		"content/news/n1/index.md": "+++\ntitle = \"N1\"\ndate = \"2026-03-10\"\n+++\nFull news body.\n",
		"content/blog/_index.md":  "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/b1/index.md": "+++\ntitle = \"B1\"\ndate = \"2026-03-11\"\n+++\nNot in mainSections.\n",
	})
	msHome := parseRSSFile(t, msPub, "index.xml")
	assertValidRSSFeed(t, msHome, "mainSections index.xml")
	if len(msHome.Channel.Items) != 1 || msHome.Channel.Items[0].Link != "https://example.test/news/n1/" {
		t.Fatalf("mainSections home items = %+v", msHome.Channel.Items)
	}
	if !strings.Contains(msHome.Channel.Items[0].ContentEncoded, "Full news body.") {
		t.Fatalf("section rss_full_content=true did not emit content:encoded: %q", msHome.Channel.Items[0].ContentEncoded)
	}
}

func TestRSSTermFeedsEmptySectionMultilingualAndFuzz(t *testing.T) {
	t.Parallel()

	// 1. Term feeds respect rss = false, taxonomy index has no XML, empty section with date does not panic
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                  rssTestConfig(""),
		"content/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":     "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/p1/index.md":   "+++\ntitle = \"P1\"\ndate = \"2026-03-10\"\ncategories = [\"Guides\"]\n+++\nVisible.\n",
		"content/blog/p2/index.md":   "+++\ntitle = \"P2\"\ndate = \"2026-03-11\"\ncategories = [\"Guides\"]\nrss = false\n+++\nHidden.\n",
		"content/empty/_index.md":    "+++\ntitle = \"Empty\"\ndate = \"2026-03-01\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/nodate/_index.md":   "+++\ntitle = \"No Date\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
	})
	assertFileNotExists(t, pub, "categories/index.xml")
	termFeed := parseRSSFile(t, pub, "categories/guides/index.xml")
	assertValidRSSFeed(t, termFeed, "categories/guides/index.xml")
	if len(termFeed.Channel.Items) != 1 || termFeed.Channel.Items[0].Link != "https://example.test/blog/p1/" {
		t.Fatalf("categories/guides/index.xml items = %+v", termFeed.Channel.Items)
	}
	emptyFeed := parseRSSFile(t, pub, "empty/index.xml")
	assertValidRSSFeed(t, emptyFeed, "empty/index.xml")
	if len(emptyFeed.Channel.Items) != 0 {
		t.Fatalf("empty/index.xml expected 0 items, got %d", len(emptyFeed.Channel.Items))
	}
	if !strings.Contains(emptyFeed.Channel.LastBuildDate, "01 Mar 2026") {
		t.Fatalf("empty/index.xml lastBuildDate = %q", emptyFeed.Channel.LastBuildDate)
	}
	nodateFeed := parseRSSFile(t, pub, "nodate/index.xml")
	assertValidRSSFeed(t, nodateFeed, "nodate/index.xml")
	if nodateFeed.Channel.LastBuildDate != "" {
		t.Fatalf("nodate/index.xml expected empty lastBuildDate, got %q", nodateFeed.Channel.LastBuildDate)
	}

	// 2. Multilingual isolation & localized <language>
	mlCfg := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"ML Site\"\n"+
			"theme = %q\n"+
			"defaultContentLanguage = \"en\"\n"+
			"[outputs]\n"+
			"  home = [\"HTML\", \"JSON\", \"RSS\"]\n"+
			"  section = [\"HTML\"]\n"+
			"  taxonomy = [\"HTML\"]\n"+
			"  term = [\"HTML\"]\n"+
			"[languages.en]\n  label = \"English\"\n  locale = \"en-US\"\n  contentDir = \"content/en\"\n  weight = 1\n"+
			"[languages.de]\n  label = \"Deutsch\"\n  locale = \"de-DE\"\n  contentDir = \"content/de\"\n  weight = 2\n",
		filepath.Base(testkit.RepoRoot()),
	)
	mlPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                      mlCfg,
		"content/en/_index.md":           "+++\ntitle = \"Home EN\"\n+++\n",
		"content/en/blog/_index.md":      "+++\ntitle = \"Blog EN\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/en/blog/post/index.md":  "+++\ntitle = \"EN Post\"\ndate = \"2026-03-10\"\n+++\nHello.\n",
		"content/de/_index.md":           "+++\ntitle = \"Start DE\"\n+++\n",
		"content/de/blog/_index.md":      "+++\ntitle = \"Blog DE\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/de/blog/post/index.md":  "+++\ntitle = \"DE Beitrag\"\ndate = \"2026-03-10\"\n+++\nHallo.\n",
	})
	enFeed := parseRSSFile(t, mlPub, "blog/index.xml")
	deFeed := parseRSSFile(t, mlPub, "de/blog/index.xml")
	assertValidRSSFeed(t, enFeed, "en blog/index.xml")
	assertValidRSSFeed(t, deFeed, "de blog/index.xml")
	if enFeed.Channel.Language != "en-US" || len(enFeed.Channel.Items) != 1 || enFeed.Channel.Items[0].Title != "EN Post" {
		t.Fatalf("EN feed mismatch: %+v", enFeed.Channel)
	}
	if deFeed.Channel.Language != "de-DE" || len(deFeed.Channel.Items) != 1 || deFeed.Channel.Items[0].Title != "DE Beitrag" {
		t.Fatalf("DE feed mismatch: %+v", deFeed.Channel)
	}

	// 3. Fuzz safety for malformed [params.rss] types
	for _, tc := range []struct {
		name  string
		extra string
	}{
		{"rss-string", "  rss = \"bad\"\n"},
		{"sections-string", "[params.rss]\n  sections = \"blog\"\n  full_content = \"yes\"\n  author = 123\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fp := testkit.BuildSite(t, map[string]string{
				"hugo.toml":                 rssTestConfig(tc.extra),
				"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
				"content/blog/_index.md":    "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
				"content/blog/p1/index.md":  "+++\ntitle = \"P1\"\ndate = \"2026-03-10\"\n+++\nBody.\n",
			})
			feed := parseRSSFile(t, fp, "index.xml")
			assertValidRSSFeed(t, feed, tc.name+" index.xml")
			if len(feed.Channel.Items) != 1 {
				t.Fatalf("%s: expected 1 item, got %d", tc.name, len(feed.Channel.Items))
			}
		})
	}
}

func TestRSSCreatorProtocolRelativeImageAndSubpathBaseURL(t *testing.T) {
	t.Parallel()

	subCfg := strings.Replace(rssTestConfig(""), `baseURL = "https://example.test/"`, `baseURL = "https://example.test/sub/"`, 1)
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                      subCfg,
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":         "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/author-frag/index.md":   "+++\ntitle = \"Author Frag\"\ndate = \"2026-03-10\"\n+++\n",
		"content/blog/author-frag/content.md": "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"hero.png\"\n+++\nBody.\n",
		"content/blog/author-frag/author.md":  "+++\nfragment = \"author\"\nslot = \"content/after-content\"\nweight = 20\nname = \"Jane Doe\"\n+++\nBio\n",
		"content/blog/proto-rel/index.md":     "+++\nfragment = \"content\"\ntitle = \"Proto Rel\"\ndate = \"2026-03-09\"\n[asset]\n  image = \"//cdn.example.test/banner.png\"\n  self_host = false\n+++\nBody.\n",
		"content/blog/static-img/index.md":    "+++\nfragment = \"content\"\ntitle = \"Static Img\"\ndate = \"2026-03-08\"\n[asset]\n  image = \"static-card.png\"\n+++\nBody.\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/blog/author-frag/hero.png": testkit.PNG1x1,
		"static/images/static-card.png":     testkit.PNG1x1,
	}), testkit.WithExpectedWarnings(regexp.MustCompile(`External image "//cdn\.example\.test/banner\.png" will be loaded directly`)))

	blogFeed := parseRSSFile(t, pub, "blog/index.xml")
	assertValidRSSFeed(t, blogFeed, "subpath blog/index.xml")
	if blogFeed.Channel.link() != "https://example.test/sub/blog/" {
		t.Fatalf("subpath channel link = %q", blogFeed.Channel.link())
	}
	if al := blogFeed.Channel.atomLink(); al.Href != "https://example.test/sub/blog/index.xml" {
		t.Fatalf("subpath atom:link = %+v", al)
	}

	authorItem := findRSSItemByLink(t, blogFeed, "https://example.test/sub/blog/author-frag/", "subpath blog")
	if authorItem.Author != "" || authorItem.Creator != "Jane Doe" {
		t.Fatalf("author-frag author/creator = (%q, %q), want (\"\", \"Jane Doe\")", authorItem.Author, authorItem.Creator)
	}
	if authorItem.MediaContent == nil || authorItem.MediaContent.URL != "https://example.test/sub/blog/author-frag/hero.png" {
		t.Fatalf("author-frag media:content = %+v", authorItem.MediaContent)
	}

	protoItem := findRSSItemByLink(t, blogFeed, "https://example.test/sub/blog/proto-rel/", "subpath blog")
	if protoItem.Author != "" || protoItem.Creator != "Site Org" {
		t.Fatalf("proto-rel author/creator = (%q, %q), want (\"\", \"Site Org\")", protoItem.Author, protoItem.Creator)
	}
	if protoItem.MediaContent == nil || protoItem.MediaContent.URL != "https://cdn.example.test/banner.png" {
		t.Fatalf("proto-rel media:content = %+v, want https://cdn.example.test/banner.png", protoItem.MediaContent)
	}

	staticItem := findRSSItemByLink(t, blogFeed, "https://example.test/sub/blog/static-img/", "subpath blog")
	if staticItem.MediaContent == nil || staticItem.MediaContent.URL != "https://example.test/sub/images/static-card.png" {
		t.Fatalf("static-img media:content = %+v", staticItem.MediaContent)
	}
}

func TestRSSNonAbsoluteBaseURLWarningAndGuard(t *testing.T) {
	t.Parallel()

	relCfg := strings.Replace(
		rssTestConfig("relativeURLs = true\ncanonifyURLs = true\n"),
		`baseURL = "https://example.test/"`,
		`baseURL = "/"`,
		1,
	)
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               relCfg,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":  "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/p1/index.md": "+++\nfragment = \"content\"\ntitle = \"P1\"\ndate = \"2026-03-10\"\n[asset]\n  image = \"hero.png\"\n+++\nBody.\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/blog/p1/hero.png": testkit.PNG1x1,
	}), testkit.WithExpectedWarnings(regexp.MustCompile(`RSS feed "/(blog/)?" resolved a non-absolute URL`)))

	for _, rel := range []string{"index.xml", "blog/index.xml"} {
		feed := parseRSSFile(t, pub, rel)
		if len(feed.Channel.Items) != 1 {
			t.Fatalf("%s expected 1 item, got %d", rel, len(feed.Channel.Items))
		}
		it := feed.Channel.Items[0]
		if it.GUID.IsPermaLink != "false" {
			t.Fatalf("%s guid isPermaLink = %q, want \"false\" for relative URL %q", rel, it.GUID.IsPermaLink, it.GUID.Value)
		}
		if it.MediaContent != nil {
			t.Fatalf("%s unexpectedly emitted relative media:content = %+v", rel, it.MediaContent)
		}
	}
}

func TestExampleSiteRSSFeeds(t *testing.T) {
	t.Parallel()

	assertAllFeedsValid := func(t *testing.T, pubDir, label string) int {
		t.Helper()
		count := 0
		err := filepath.WalkDir(pubDir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Base(p) != "index.xml" {
				return err
			}
			rel, _ := filepath.Rel(pubDir, p)
			relSlash := filepath.ToSlash(rel)
			feedLabel := label + "/" + relSlash
			feed := parseRSSFile(t, pubDir, relSlash)
			assertValidRSSFeed(t, feed, feedLabel)
			if !strings.HasPrefix(feed.Channel.link(), "https://example.org/") {
				t.Fatalf("%s channel link = %q, want prefix https://example.org/", feedLabel, feed.Channel.link())
			}
			if al := feed.Channel.atomLink(); !strings.HasPrefix(al.Href, "https://example.org/") {
				t.Fatalf("%s atom:link href = %q, want prefix https://example.org/", feedLabel, al.Href)
			}
			for i, it := range feed.Channel.Items {
				if !strings.HasPrefix(it.Link, "https://example.org/") || !strings.HasPrefix(it.GUID.Value, "https://example.org/") {
					t.Fatalf("%s item[%d] link/guid = (%q, %q), want prefix https://example.org/", feedLabel, i, it.Link, it.GUID.Value)
				}
				if it.MediaContent != nil && !strings.HasPrefix(it.MediaContent.URL, "https://example.org/") {
					t.Fatalf("%s item[%d] media:content = %q, want prefix https://example.org/", feedLabel, i, it.MediaContent.URL)
				}
			}
			count++
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s feeds: %v", label, err)
		}
		if count == 0 {
			t.Fatalf("%s generated no index.xml feeds", label)
		}
		return count
	}

	prodPub, prodSrv, err := testkit.BuildOfflineExampleSiteOpts(t.TempDir(), testkit.RepoRoot(), testkit.ExampleSiteOptions{
		ConfigFile:  "config.toml",
		KeepBaseURL: true,
	})
	if err != nil {
		t.Fatalf("exampleSite config.toml build failed: %v", err)
	}
	defer func() { _ = prodSrv.Stop() }()

	assertFileNotExists(t, prodPub, "docs/index.xml")
	assertFileNotExists(t, prodPub, "fragments/index.xml")
	assertFileNotExists(t, prodPub, "categories/index.xml")
	assertAllFeedsValid(t, prodPub, "exampleSite/config.toml")

	prodHome := parseRSSFile(t, prodPub, "index.xml")
	prodBlog := parseRSSFile(t, prodPub, "blog/index.xml")
	if len(prodBlog.Channel.Items) != 3 {
		t.Fatalf("exampleSite blog/index.xml got %d items, want 3", len(prodBlog.Channel.Items))
	}
	if len(prodHome.Channel.Items) != 3 {
		t.Fatalf("exampleSite config.toml index.xml got %d items, want 3 (blog only)", len(prodHome.Channel.Items))
	}
	for _, it := range prodHome.Channel.Items {
		if !strings.Contains(it.Link, "/blog/") {
			t.Fatalf("exampleSite config.toml index.xml unexpectedly included non-blog link %q", it.Link)
		}
	}

	devPub, devSrv, err := testkit.BuildOfflineExampleSiteOpts(t.TempDir(), testkit.RepoRoot(), testkit.ExampleSiteOptions{
		ConfigFile:  "config-dev.toml",
		KeepBaseURL: true,
	})
	if err != nil {
		t.Fatalf("exampleSite config-dev.toml build failed: %v", err)
	}
	defer func() { _ = devSrv.Stop() }()

	assertFileNotExists(t, devPub, "docs/index.xml")
	assertFileNotExists(t, devPub, "fragments/index.xml")
	assertFileNotExists(t, devPub, "categories/index.xml")
	assertAllFeedsValid(t, devPub, "exampleSite/config-dev.toml")

	devHome := parseRSSFile(t, devPub, "index.xml")
	devBlog := parseRSSFile(t, devPub, "dev/blog/index.xml")
	if len(devBlog.Channel.Items) != 3 {
		t.Fatalf("exampleSite dev/blog/index.xml got %d items, want 3", len(devBlog.Channel.Items))
	}
	if len(devHome.Channel.Items) != 6 {
		t.Fatalf("exampleSite config-dev.toml index.xml got %d items, want 6 (blog + dev/blog)", len(devHome.Channel.Items))
	}
}
