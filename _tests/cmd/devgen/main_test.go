package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseTomlMarkdown(t *testing.T) {
	if _, ok := parseTomlMarkdown("# Just markdown\nNo frontmatter"); ok {
		t.Fatal("expected markdown without frontmatter to return ok=false")
	}

	lf, ok := parseTomlMarkdown("+++\nfragment = \"hero\"\nbackground = \"dark\"\n[header]\n  image = \"x.jpg\"\n+++\nBody\n")
	if !ok {
		t.Fatal("expected LF frontmatter to parse")
	}
	if !strings.Contains(lf.topLevel, `background = "dark"`) || !strings.Contains(lf.tables, "[header]") || !strings.Contains(lf.rest, "Body") {
		t.Fatalf("unexpected LF parse result: %+v", lf)
	}

	crlf, ok := parseTomlMarkdown("+++\r\nfragment = \"content\"\r\ntitle = \"Hi\"\r\n+++\r\nBody\r\n")
	if !ok {
		t.Fatal("expected CRLF frontmatter to parse")
	}
	if !strings.Contains(crlf.topLevel, `title = "Hi"`) || crlf.tables != "" || !strings.Contains(crlf.rest, "Body") {
		t.Fatalf("unexpected CRLF parse result: %+v", crlf)
	}

	fenced := "+++\nfragment = \"content\"\ntitle = \"Doc\"\n+++\n\n```\n+++\nfragment = \"content\"\ntitle = \"Example\"\n+++\n```\n"
	doc, ok := parseTomlMarkdown(fenced)
	if !ok {
		t.Fatal("expected frontmatter with fenced +++ block to parse")
	}
	if strings.Contains(doc.topLevel, `title = "Example"`) {
		t.Fatalf("frontmatter greedily swallowed fenced +++ block: %+v", doc)
	}
	if !strings.Contains(doc.rest, `title = "Example"`) {
		t.Fatalf("expected fenced +++ block to stay in rest: %+v", doc)
	}
}

func TestHelpers(t *testing.T) {
	if !isBlacklisted("items", "items-only") {
		t.Fatal("expected items/items-only to be blacklisted")
	}
	if !isBlacklisted("embed", "embed_video") {
		t.Fatal("expected embed/embed_video to be blacklisted")
	}
	if !isBlacklisted("hero", "hero-parallax") {
		t.Fatal("expected hero/hero-parallax to be blacklisted")
	}
	if isBlacklisted("items", "regular") {
		t.Fatal("expected items/regular not to be blacklisted")
	}

	cases := []struct {
		in, want string
		weight   int
	}{
		{"weight = 10\ntitle = \"A\"", "weight = 120\ntitle = \"A\"", 120},
		{"weight = \"10\"\ntitle = \"A\"", "weight = 120\ntitle = \"A\"", 120},
		{"  weight = 10\ntitle = \"A\"", "  weight = 120\ntitle = \"A\"", 120},
		{"title = \"A\"", "weight = 120\ntitle = \"A\"", 120},
	}
	for _, tc := range cases {
		if got := rewriteWeight(tc.in, tc.weight); got != tc.want {
			t.Errorf("rewriteWeight(%q, %d) = %q, want %q", tc.in, tc.weight, got, tc.want)
		}
	}
}

func TestGenerateForFileRejectsUnparseableFrontMatter(t *testing.T) {
	if _, err := generateForFile(colorsSpec(), t.TempDir(), "content", 10, "# no front matter\n", "broken", ""); err == nil {
		t.Fatal("expected error for unparseable TOML front matter, got nil")
	}
}

func TestParseCLI(t *testing.T) {
	root := filepath.Clean("/tmp/syna-root")

	opts, err := parseCLI([]string{"colors"}, root)
	if err != nil {
		t.Fatalf("parseCLI default colors failed: %v", err)
	}
	if opts.fragmentsDir != filepath.Join(root, "exampleSite", "content", "fragments") {
		t.Fatalf("unexpected fragmentsDir: %s", opts.fragmentsDir)
	}
	if opts.outDir != filepath.Join(root, "exampleSite", "content", "dev", "colors") {
		t.Fatalf("unexpected outDir: %s", opts.outDir)
	}

	opts, err = parseCLI([]string{"alignments", "--root", "/tmp/r1", "--out", "/tmp/o1"}, root)
	if err != nil {
		t.Fatalf("parseCLI space flags failed: %v", err)
	}
	if opts.root != filepath.Clean("/tmp/r1") || opts.outDir != filepath.Clean("/tmp/o1") {
		t.Fatalf("unexpected space-flag opts: %+v", opts)
	}

	opts, err = parseCLI([]string{"--root=/tmp/r2", "--out=/tmp/o2", "colors"}, root)
	if err != nil {
		t.Fatalf("parseCLI equals flags before mode failed: %v", err)
	}
	if opts.root != filepath.Clean("/tmp/r2") || opts.outDir != filepath.Clean("/tmp/o2") {
		t.Fatalf("unexpected equals-flag opts: %+v", opts)
	}

	opts, err = parseCLI([]string{"all", "--root", "/tmp/r3"}, root)
	if err != nil {
		t.Fatalf("parseCLI all failed: %v", err)
	}
	if opts.mode != "all" || opts.root != filepath.Clean("/tmp/r3") || opts.outDir != "" {
		t.Fatalf("unexpected all-mode opts: %+v", opts)
	}

	for _, bad := range [][]string{
		{},
		{"unknown"},
		{"colors", "--bogus"},
		{"colors", "--root"},
		{"colors", "--out"},
		{"all", "--out", "/tmp/o"},
	} {
		if _, err := parseCLI(bad, root); err == nil {
			t.Errorf("expected error for args %v", bad)
		}
	}
}

func TestSyntheticEdgeCases(t *testing.T) {
	tmp := t.TempDir()
	fragRoot := filepath.Join(tmp, "fragments")
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(fragRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("hero/hero.md", "+++\nfragment = \"hero\"\nbackground = \"dark\"\ntitle = \"Hero\"\n[background_asset]\n  image = \"header.jpg\"\n+++\n")
	write("hero/legacy-hero.md", "+++\nfragment = \"hero\"\nbackground = \"dark\"\ntitle = \"LegacyHero\"\n[header]\n  image = \"header.jpg\"\n+++\n")
	write("hero/nested-hero/index.md", "+++\nfragment = \"hero\"\nbackground = \"light\"\ntitle = \"NestedHero\"\n+++\n")
	write("hero/nested-hero/keep.png", "PNGDATA")
	write("hero/nested-hero/header.jpg", "SKIPME")
	write("embed/embed_video.md", "+++\nfragment = \"embed\"\nbackground = \"light\"\ntitle = \"Skip\"\n+++\n")
	write("404/notfound.md", "+++\nfragment = \"404\"\nbackground = \"light\"\ntitle = \"404\"\n+++\n")
	write("react-portal/counter.md", "+++\nfragment = \"react-portal\"\nbackground = \"light\"\ntitle = \"Counter\"\n+++\n")
	write("react-portal/config.md", "+++\nfragment = \"config\"\n[[config]]\n  type = \"js\"\n  resource = \"counter.js\"\n+++\n")
	write("react-portal/helper.md", "+++\nfragment = \"content\"\ndisabled = true\n+++\nDisabled companion\n")
	write("toc/toc.md", "+++\nfragment = \"toc\"\nbackground = \"secondary\"\ncontent = \"content.md\"\n+++\n")
	write("toc/content.md", "+++\nfragment = \"content\"\nweight = 112\n+++\n## Sample header 1\n")
	write("footer/footer.md", "+++\nfragment = \"footer\"\nbackground = \"secondary\"\ntitle = \"Logo Title\"\n+++\n")
	write("item/item.md", "+++\nfragment = \"item\"\nbackground = \"light\"\ntitle = \"Item\"\nalign = \"left\"\n#title_align = \"center\"\n+++\n")

	colorsOut := filepath.Join(tmp, "out-colors")
	if err := generateSection(colorsSpec(), fragRoot, colorsOut); err != nil {
		t.Fatalf("generateSection colors failed: %v", err)
	}

	for _, skipped := range []string{"dev-embed", "dev-404"} {
		if _, err := os.Stat(filepath.Join(colorsOut, skipped)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be skipped", skipped)
		}
	}

	prevWeight := -1
	for _, bg := range []string{"white", "light", "secondary", "dark", "primary"} {
		heroBytes, err := os.ReadFile(filepath.Join(colorsOut, "dev-hero", "hero-"+bg+".md"))
		if err != nil {
			t.Fatalf("read hero-%s.md: %v", bg, err)
		}
		heroStr := string(heroBytes)
		if !strings.Contains(heroStr, `background = "`+bg+`"`) {
			t.Fatalf("hero-%s.md missing background", bg)
		}
		if strings.Contains(heroStr, "header.jpg") {
			t.Fatalf("hero-%s.md should strip header.jpg", bg)
		}
		legacyHeroBytes, err := os.ReadFile(filepath.Join(colorsOut, "dev-hero", "legacy-hero-"+bg+".md"))
		if err != nil {
			t.Fatalf("read legacy-hero-%s.md: %v", bg, err)
		}
		if strings.Contains(string(legacyHeroBytes), "header.jpg") {
			t.Fatalf("legacy-hero-%s.md should strip legacy [header] header.jpg", bg)
		}
		doc, ok := parseTomlMarkdown(heroStr)
		if !ok {
			t.Fatalf("hero-%s.md invalid frontmatter", bg)
		}
		w := -1
		for _, line := range strings.Split(doc.topLevel, "\n") {
			if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "weight = "); ok {
				for _, ch := range strings.TrimSpace(rest) {
					if ch >= '0' && ch <= '9' {
						if w < 0 {
							w = 0
						}
						w = w*10 + int(ch-'0')
					}
				}
			}
		}
		if w <= prevWeight {
			t.Fatalf("hero-%s.md weight=%d not strictly increasing after prev=%d", bg, w, prevWeight)
		}
		prevWeight = w

		keepBytes, err := os.ReadFile(filepath.Join(colorsOut, "dev-hero", "nested-hero-"+bg, "keep.png"))
		if err != nil || string(keepBytes) != "PNGDATA" {
			t.Fatalf("nested-hero-%s/keep.png mismatch: %q, %v", bg, string(keepBytes), err)
		}
		if _, err := os.Stat(filepath.Join(colorsOut, "dev-hero", "nested-hero-"+bg, "header.jpg")); !os.IsNotExist(err) {
			t.Fatalf("nested-hero-%s/header.jpg should not be copied", bg)
		}
	}

	cfgBytes, err := os.ReadFile(filepath.Join(colorsOut, "dev-react-portal", "config.md"))
	if err != nil {
		t.Fatalf("read react-portal config.md: %v", err)
	}
	if !strings.Contains(string(cfgBytes), `#counter-" + bg + " [data-portal]`) {
		t.Fatalf("react-portal config.md missing portal script")
	}
	helperGot, err := os.ReadFile(filepath.Join(colorsOut, "dev-react-portal", "helper.md"))
	if err != nil || !strings.Contains(string(helperGot), "Disabled companion") {
		t.Fatalf("expected disabled companion helper.md to be copied with exact contents: %q, %v", string(helperGot), err)
	}
	tocCompGot, err := os.ReadFile(filepath.Join(colorsOut, "dev-toc", "content.md"))
	if err != nil || !strings.Contains(string(tocCompGot), "## Sample header 1") {
		t.Fatalf("expected enabled toc companion content.md to be copied with exact contents: %q, %v", string(tocCompGot), err)
	}

	alignOut := filepath.Join(tmp, "out-align")
	if err := generateSection(alignmentsSpec(), fragRoot, alignOut); err != nil {
		t.Fatalf("generateSection alignments failed: %v", err)
	}
	for _, align := range []string{"left", "center", "right"} {
		itemBytes, err := os.ReadFile(filepath.Join(alignOut, "dev-item", "item-"+align+".md"))
		if err != nil {
			t.Fatalf("read item-%s.md: %v", align, err)
		}
		itemStr := string(itemBytes)
		if !strings.Contains(itemStr, `title_align = "`+align+`"`) {
			t.Fatalf("item-%s.md missing title_align", align)
		}
		if !strings.Contains(itemStr, `align = "`+align+`"`) {
			t.Fatalf("item-%s.md missing align", align)
		}
		// hero had no title_align field at all; alignments must insert it
		heroAlignBytes, err := os.ReadFile(filepath.Join(alignOut, "dev-hero", "hero-"+align+".md"))
		if err != nil {
			t.Fatalf("read alignments hero-%s.md: %v", align, err)
		}
		if !strings.Contains(string(heroAlignBytes), `title_align = "`+align+`"`) {
			t.Fatalf("alignments hero-%s.md missing inserted title_align", align)
		}
	}
	// Title-less toc and non-alignable footer must be skipped by alignmentsSpec
	for _, skippedAlign := range []string{"dev-toc", "dev-footer"} {
		if _, err := os.Stat(filepath.Join(alignOut, skippedAlign)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be skipped in alignments output", skippedAlign)
		}
	}
	if _, err := os.Stat(filepath.Join(colorsOut, "dev-footer", "footer-white.md")); err != nil {
		t.Fatalf("expected dev-footer to be generated in colors output: %v", err)
	}
}

func TestCommittedDevSectionsParity(t *testing.T) {
	root := defaultRepoRoot()
	fragmentsDir := filepath.Join(root, "exampleSite", "content", "fragments")

	for _, tc := range []struct {
		name string
		spec sectionSpec
	}{
		{"colors", colorsSpec()},
		{"alignments", alignmentsSpec()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			genDir := filepath.Join(t.TempDir(), tc.name)
			if err := generateSection(tc.spec, fragmentsDir, genDir); err != nil {
				t.Fatalf("generateSection(%s) failed: %v", tc.name, err)
			}
			refDir := filepath.Join(root, filepath.FromSlash(tc.spec.defaultSubpath))

			genFiles := listRelFiles(t, genDir)
			refFiles := listRelFiles(t, refDir)
			if !slices.Equal(genFiles, refFiles) {
				t.Fatalf("file list mismatch for %s:\ngot:  %v\nwant: %v", tc.name, genFiles, refFiles)
			}
			for _, rel := range refFiles {
				got, err := os.ReadFile(filepath.Join(genDir, rel))
				if err != nil {
					t.Fatal(err)
				}
				want, err := os.ReadFile(filepath.Join(refDir, rel))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("byte mismatch in dev/%s/%s:\ngot:\n%s\nwant:\n%s", tc.name, rel, got, want)
				}
			}
		})
	}
}

func listRelFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	slices.Sort(files)
	return files
}
