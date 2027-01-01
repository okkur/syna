package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

var (
	reFrontmatter = regexp.MustCompile(`(?s)^(\s*\+\+\+\r?\n)(.*?)(\r?\n\+\+\+\r?\n?.*)$`)
	reTableStart  = regexp.MustCompile(`(?m)^\s*\[`)
	reDisabled    = regexp.MustCompile(`(?im)^\s*disabled\s*=\s*true\b`)
	reFragment    = regexp.MustCompile(`(?im)^\s*fragment\s*=\s*"([^"]+)"`)
	reWeight      = regexp.MustCompile(`(?im)^(\s*)weight\s*=\s*"?\d+"?`)
	reBackground  = regexp.MustCompile(`(?im)^(\s*)background\s*=\s*".*"`)
	reHeroHeader  = regexp.MustCompile(`(?im)^\s*\[(?:background_asset|header)\]\s*\r?\n\s*image\s*=\s*"header\.jpg"\s*\r?\n?`)
	reTitle       = regexp.MustCompile(`(?im)^\s*title\s*=\s*".+"`)
	reTitleAlign  = regexp.MustCompile(`(?im)^\s*#?\s*title_align\s*=\s*"[^"]*"`)
	reItemAlign   = regexp.MustCompile(`(?im)^(\s*)align\s*=\s*"\w+"`)

	defaultBlacklist = map[string][]string{
		"items":   {"items-no-content", "items-only", "logos-no-content", "logos-only"},
		"item":    {"item-parallax"},
		"embed":   {"embed_video"},
		"hero":    {"header.jpg", "hero-parallax"},
		"content": {"content-slots", "slot-content-sidebar", "slot-content-before", "slot-content-after"},
		"list":    {"list-collapsible", "list-slots", "slot-list-before", "slot-list-after"},
		"toc":     {"toc-collapsible"},
		"stats":   {"stats-flat"},
	}
)

type parsedDoc struct {
	open, topLevel, tables, rest string
}

type sectionTemplates struct {
	indexTemplate, index, content, list string
}

type sectionSpec struct {
	defaultSubpath     string
	variants           []string
	templates          sectionTemplates
	shouldGenerate     func(fragType, topLevel string) bool
	transformVariant   func(fragment, variant string, weight int, topLevel, tables string) (string, string)
	transformCompanion func(fragment, filename, raw string, variants []string) string
}

type fileStatus int

const (
	fileSkipped fileStatus = iota
	fileGenerated
	fileCompanion
)

type companionFile struct {
	filename, raw string
}

type cliOptions struct {
	mode         string
	root         string
	fragmentsDir string
	outDir       string
}

func replaceFirst(re *regexp.Regexp, s, repl string) string {
	loc := re.FindStringSubmatchIndex(s)
	if loc == nil {
		return s
	}
	var dst []byte
	dst = append(dst, s[:loc[0]]...)
	dst = re.ExpandString(dst, repl, s, loc)
	dst = append(dst, s[loc[1]:]...)
	return string(dst)
}

func parseTomlMarkdown(raw string) (parsedDoc, bool) {
	m := reFrontmatter.FindStringSubmatch(raw)
	if m == nil {
		return parsedDoc{}, false
	}
	fm := m[2]
	topLevel, tables := fm, ""
	if idx := reTableStart.FindStringIndex(fm); idx != nil {
		topLevel, tables = fm[:idx[0]], fm[idx[0]:]
	}
	return parsedDoc{open: m[1], topLevel: topLevel, tables: tables, rest: m[3]}, true
}

func isBlacklisted(fragment, name string) bool {
	return slices.Contains(defaultBlacklist[fragment], name)
}

func rewriteWeight(topLevel string, weight int) string {
	if reWeight.MatchString(topLevel) {
		return replaceFirst(reWeight, topLevel, fmt.Sprintf("${1}weight = %d", weight))
	}
	return fmt.Sprintf("weight = %d\n%s", weight, topLevel)
}

func createSectionTemplates(title, sectionPath, variantLabel string) sectionTemplates {
	return sectionTemplates{
		indexTemplate: fmt.Sprintf("+++\ntitle = \"%%fragment%%\"\nfragment = \"content\"\nweight = 100\n+++\n\nDifferent %s for %%fragment%% fragment\n", variantLabel),
		index:         fmt.Sprintf("+++\ntitle = %q\n+++\n", title),
		content:       fmt.Sprintf("+++\ntitle = %q\nfragment = \"content\"\nweight = 100\nheadless = true\n+++\n", title),
		list:          fmt.Sprintf("+++\nfragment = \"list\"\nweight = 110\nsection = %q\ncount = 1000\nlayout = \"tiles\"\nsummary = false\nsubsections = false\n+++\n", sectionPath),
	}
}

func colorsSpec() sectionSpec {
	return sectionSpec{
		defaultSubpath: "exampleSite/content/dev/colors",
		variants:       []string{"white", "light", "secondary", "dark", "primary"},
		templates:      createSectionTemplates("Colors", "dev/colors", "colors"),
		shouldGenerate: func(_, topLevel string) bool {
			return reBackground.MatchString(topLevel)
		},
		transformVariant: func(fragment, variant string, weight int, topLevel, tables string) (string, string) {
			top := replaceFirst(reBackground, topLevel, fmt.Sprintf("${1}background = %q", variant))
			top = rewriteWeight(top, weight)
			tbl := tables
			if fragment == "hero" && isBlacklisted("hero", "header.jpg") {
				tbl = replaceFirst(reHeroHeader, tbl, "")
			}
			return top, tbl
		},
		transformCompanion: func(fragment, filename, raw string, variants []string) string {
			if fragment != "react-portal" || filename != "config" {
				return raw
			}
			parsed, ok := parseTomlMarkdown(raw)
			if !ok {
				return raw
			}
			variantsJSON, _ := json.Marshal(variants)
			portalsScript := fmt.Sprintf("\n\n[[config]]\n  type = \"js\"\n  html = '''\n  <script>\n    document.addEventListener('DOMContentLoaded', function() {\n      if (window.synaPortals && window.synaPortals.counter && window.synaPortals.counter.component) {\n        var CounterComponent = window.synaPortals.counter.component;\n        window.synaPortals.counter = %s.map(function(bg) {\n          return { component: CounterComponent, container: \"#counter-\" + bg + \" [data-portal]\" };\n        });\n        if (typeof window.synaRenderPortals === 'function') {\n          window.synaRenderPortals();\n        }\n      }\n    });\n  </script>\n  '''", variantsJSON)
			return parsed.open + parsed.topLevel + parsed.tables + portalsScript + parsed.rest
		},
	}
}

func alignmentsSpec() sectionSpec {
	return sectionSpec{
		defaultSubpath: "exampleSite/content/dev/alignments",
		variants:       []string{"left", "center", "right"},
		templates:      createSectionTemplates("Alignments", "dev/alignments", "alignments"),
		shouldGenerate: func(fragType, topLevel string) bool {
			return fragType != "footer" && reTitle.MatchString(topLevel)
		},
		transformVariant: func(fragment, variant string, weight int, topLevel, tables string) (string, string) {
			top := topLevel
			if reTitleAlign.MatchString(top) {
				top = replaceFirst(reTitleAlign, top, fmt.Sprintf("title_align = %q", variant))
			} else {
				top = fmt.Sprintf("title_align = %q\n%s", variant, top)
			}
			if fragment == "item" && reItemAlign.MatchString(top) {
				top = replaceFirst(reItemAlign, top, fmt.Sprintf("${1}align = %q", variant))
			}
			top = rewriteWeight(top, weight)
			return top, tables
		},
	}
}

func generateForFile(spec sectionSpec, outDir, fragment string, weight int, raw, filename, dir string) (fileStatus, error) {
	if isBlacklisted(fragment, filename) || (dir != "" && isBlacklisted(fragment, dir)) {
		return fileSkipped, nil
	}
	parsed, ok := parseTomlMarkdown(raw)
	if !ok {
		return fileSkipped, fmt.Errorf("failed to parse TOML front matter in %s/%s", fragment, filename)
	}
	isDisabled := reDisabled.MatchString(parsed.topLevel)
	fragType := ""
	if m := reFragment.FindStringSubmatch(parsed.topLevel); m != nil {
		fragType = m[1]
	}
	if dir == "" && (isDisabled || fragType == "config" || (fragment == "toc" && filename == "content")) {
		return fileCompanion, nil
	}
	if isDisabled || fragType == "config" || fragType == "404" || !spec.shouldGenerate(fragType, parsed.topLevel) {
		return fileSkipped, nil
	}

	fragmentDir := filepath.Join(outDir, "dev-"+fragment)
	if err := os.MkdirAll(fragmentDir, 0o755); err != nil {
		return fileSkipped, err
	}
	if dir != "" {
		for _, v := range spec.variants {
			if err := os.MkdirAll(filepath.Join(fragmentDir, dir+"-"+v), 0o755); err != nil {
				return fileSkipped, err
			}
		}
	}
	indexContent := strings.ReplaceAll(spec.templates.indexTemplate, "%fragment%", fragment)
	if err := os.WriteFile(filepath.Join(fragmentDir, "index.md"), []byte(indexContent), 0o644); err != nil {
		return fileSkipped, err
	}
	for i, v := range spec.variants {
		top, tbl := spec.transformVariant(fragment, v, weight+i, parsed.topLevel, parsed.tables)
		target := filepath.Join(fragmentDir, fmt.Sprintf("%s-%s.md", filename, v))
		if dir != "" {
			target = filepath.Join(fragmentDir, dir+"-"+v, filename+".md")
		}
		if err := os.WriteFile(target, []byte(parsed.open+top+tbl+parsed.rest), 0o644); err != nil {
			return fileSkipped, err
		}
	}
	return fileGenerated, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func generateSection(spec sectionSpec, fragmentsDir, outDir string) error {
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(outDir, "_index"), 0o755); err != nil {
		return err
	}
	for rel, content := range map[string]string{
		"_index.md":       spec.templates.index,
		"_index/index.md": spec.templates.content,
		"_index/list.md":  spec.templates.list,
	} {
		if err := os.WriteFile(filepath.Join(outDir, rel), []byte(content), 0o644); err != nil {
			return err
		}
	}

	fragDirs, err := os.ReadDir(fragmentsDir)
	if err != nil {
		return err
	}
	for _, fd := range fragDirs {
		fragment := fd.Name()
		if strings.HasPrefix(fragment, "_") || !fd.IsDir() {
			continue
		}
		fullDir := filepath.Join(fragmentsDir, fragment)
		inside, err := os.ReadDir(fullDir)
		if err != nil {
			return err
		}

		weight := 100
		generatedAny := false
		var companions []companionFile

		for _, e := range inside {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".md") || name == "index.md" ||
				strings.HasPrefix(name, "code-") || strings.HasPrefix(name, "docs") {
				continue
			}
			rawBytes, err := os.ReadFile(filepath.Join(fullDir, name))
			if err != nil {
				return err
			}
			weight += 20
			base := strings.TrimSuffix(name, ".md")
			status, err := generateForFile(spec, outDir, fragment, weight, string(rawBytes), base, "")
			if err != nil {
				return err
			}
			if status == fileGenerated {
				generatedAny = true
			} else if status == fileCompanion {
				companions = append(companions, companionFile{filename: base, raw: string(rawBytes)})
			}
		}

		for _, e := range inside {
			nDir := e.Name()
			if !e.IsDir() || strings.HasPrefix(nDir, "_") {
				continue
			}
			nestedPath := filepath.Join(fullDir, nDir)
			nestedEntries, err := os.ReadDir(nestedPath)
			if err != nil {
				return err
			}
			var filtered []string
			hasIndex := false
			for _, ne := range nestedEntries {
				n := ne.Name()
				if strings.HasPrefix(n, "code-") || strings.HasPrefix(n, "docs") {
					continue
				}
				filtered = append(filtered, n)
				if n == "index.md" {
					hasIndex = true
				}
			}
			if !hasIndex {
				continue
			}
			rawBytes, err := os.ReadFile(filepath.Join(nestedPath, "index.md"))
			if err != nil {
				return err
			}
			weight += 20
			status, err := generateForFile(spec, outDir, fragment, weight, string(rawBytes), "index", nDir)
			if err != nil {
				return err
			}
			if status != fileGenerated {
				continue
			}
			generatedAny = true
			for _, n := range filtered {
				if n == "index.md" || isBlacklisted(fragment, n) {
					continue
				}
				for _, v := range spec.variants {
					dst := filepath.Join(outDir, "dev-"+fragment, nDir+"-"+v, n)
					if err := copyFile(filepath.Join(nestedPath, n), dst); err != nil {
						return err
					}
				}
			}
		}

		if generatedAny {
			for _, c := range companions {
				out := c.raw
				if spec.transformCompanion != nil {
					out = spec.transformCompanion(fragment, c.filename, c.raw, spec.variants)
				}
				dst := filepath.Join(outDir, "dev-"+fragment, c.filename+".md")
				if err := os.WriteFile(dst, []byte(out), 0o644); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func defaultRepoRoot() string {
	walkUp := func(start string) (string, bool) {
		dir, err := filepath.Abs(start)
		if err != nil {
			return "", false
		}
		for {
			if _, err := os.Stat(filepath.Join(dir, "theme.toml")); err == nil {
				if info, err := os.Stat(filepath.Join(dir, "layouts")); err == nil && info.IsDir() {
					return dir, true
				}
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				return "", false
			}
			dir = parent
		}
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		if root, found := walkUp(filepath.Dir(file)); found {
			return root
		}
	}
	if wd, err := os.Getwd(); err == nil {
		if root, found := walkUp(wd); found {
			return root
		}
	}
	wd, _ := os.Getwd()
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func parseCLI(argv []string, defaultRoot string) (cliOptions, error) {
	root := defaultRoot
	outDir := ""
	mode := ""
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "--root" || arg == "-root":
			if i+1 >= len(argv) {
				return cliOptions{}, errors.New("missing value for --root")
			}
			i++
			root = argv[i]
		case strings.HasPrefix(arg, "--root="):
			root = strings.TrimPrefix(arg, "--root=")
		case strings.HasPrefix(arg, "-root="):
			root = strings.TrimPrefix(arg, "-root=")
		case arg == "--out" || arg == "-out":
			if i+1 >= len(argv) {
				return cliOptions{}, errors.New("missing value for --out")
			}
			i++
			outDir = argv[i]
		case strings.HasPrefix(arg, "--out="):
			outDir = strings.TrimPrefix(arg, "--out=")
		case strings.HasPrefix(arg, "-out="):
			outDir = strings.TrimPrefix(arg, "-out=")
		case strings.HasPrefix(arg, "-"):
			return cliOptions{}, fmt.Errorf("unknown flag: %s", arg)
		default:
			if mode != "" {
				return cliOptions{}, fmt.Errorf("unexpected argument: %s", arg)
			}
			mode = arg
		}
	}
	if mode != "colors" && mode != "alignments" && mode != "all" {
		return cliOptions{}, fmt.Errorf("usage: devgen <colors|alignments|all> [--root <dir>] [--out <dir>]")
	}
	if mode == "all" && outDir != "" {
		return cliOptions{}, errors.New("--out cannot be used with mode 'all'")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return cliOptions{}, err
	}
	opts := cliOptions{
		mode:         mode,
		root:         absRoot,
		fragmentsDir: filepath.Join(absRoot, "exampleSite", "content", "fragments"),
	}
	if outDir != "" {
		absOut, err := filepath.Abs(outDir)
		if err != nil {
			return cliOptions{}, err
		}
		opts.outDir = absOut
	} else if mode == "colors" {
		opts.outDir = filepath.Join(absRoot, filepath.FromSlash(colorsSpec().defaultSubpath))
	} else if mode == "alignments" {
		opts.outDir = filepath.Join(absRoot, filepath.FromSlash(alignmentsSpec().defaultSubpath))
	}
	return opts, nil
}

func run(argv []string) error {
	opts, err := parseCLI(argv, defaultRepoRoot())
	if err != nil {
		return err
	}
	switch opts.mode {
	case "colors":
		return generateSection(colorsSpec(), opts.fragmentsDir, opts.outDir)
	case "alignments":
		return generateSection(alignmentsSpec(), opts.fragmentsDir, opts.outDir)
	case "all":
		if err := generateSection(colorsSpec(), opts.fragmentsDir, filepath.Join(opts.root, filepath.FromSlash(colorsSpec().defaultSubpath))); err != nil {
			return err
		}
		return generateSection(alignmentsSpec(), opts.fragmentsDir, filepath.Join(opts.root, filepath.FromSlash(alignmentsSpec().defaultSubpath)))
	default:
		return fmt.Errorf("unknown mode: %s", opts.mode)
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "devgen: %v\n", err)
		os.Exit(1)
	}
}
