const fs = require("fs");
const path = require("path");

const DEFAULT_PREFIX = "dev";

const DEFAULT_BLACKLIST = {
  items: ["items-no-content", "items-only", "logos-no-content", "logos-only"],
  embed: ["embed_video"],
  hero: ["header.jpg"],
};

function parseTomlMarkdown(raw) {
  const match = raw.match(
    /^(\s*\+\+\+\r?\n)([\s\S]*?)(\r?\n\+\+\+\r?\n?[\s\S]*)$/
  );
  if (!match) {
    return null;
  }
  const frontmatter = match[2];
  const tableIdx = frontmatter.search(/^\s*\[/m);
  const topLevel =
    tableIdx === -1 ? frontmatter : frontmatter.slice(0, tableIdx);
  const tables = tableIdx === -1 ? "" : frontmatter.slice(tableIdx);
  return { open: match[1], topLevel, tables, rest: match[3] };
}

function isBlacklisted(fragment, name, blacklist = DEFAULT_BLACKLIST) {
  return Boolean(blacklist[fragment] && blacklist[fragment].includes(name));
}

function parseCliOptions(argv, defaultOutSubpath) {
  const defaultRoot = path.resolve(__dirname, "../..");
  let root = defaultRoot;
  let outDir = null;

  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === "--root" && argv[i + 1]) {
      root = path.resolve(argv[++i]);
    } else if (arg === "--out" && argv[i + 1]) {
      outDir = path.resolve(argv[++i]);
    } else if (arg.startsWith("--root=")) {
      root = path.resolve(arg.slice("--root=".length));
    } else if (arg.startsWith("--out=")) {
      outDir = path.resolve(arg.slice("--out=".length));
    }
  }

  return {
    root,
    fragmentsDir: path.resolve(root, "exampleSite/content/fragments"),
    outDir: outDir || path.resolve(root, defaultOutSubpath),
  };
}

function createSectionTemplates({ title, sectionPath, variantLabel }) {
  const indexTemplate = `+++
title = "%fragment%"
fragment = "content"
weight = 100
+++

Different ${variantLabel} for %fragment% fragment
`;

  const index = `+++
title = "${title}"
+++
`;

  const content = `+++
title = "${title}"
fragment = "content"
weight = 100
headless = true
+++
`;

  const list = `+++
fragment = "list"
weight = 110
section = "${sectionPath}"
count = 1000
summary = false
tiled = true
subsections = false
+++
`;

  return { indexTemplate, index, content, list };
}

function scanFragments(fragmentsDir) {
  return fs
    .readdirSync(fragmentsDir)
    .sort()
    .reduce((tmp, dir) => {
      const fullDir = path.join(fragmentsDir, dir);
      if (dir.startsWith("_") || !fs.lstatSync(fullDir).isDirectory()) {
        return tmp;
      }

      const inside = fs.readdirSync(fullDir).sort();
      const flatFragments = inside
        .filter(
          (file) =>
            file.endsWith(".md") &&
            file !== "index.md" &&
            !file.startsWith("code-") &&
            !file.startsWith("docs")
        )
        .reduce((acc, file) => {
          acc[file.replace(/\.md$/, "")] = path.join(fullDir, file);
          return acc;
        }, {});

      const nested = inside
        .filter((file) => fs.lstatSync(path.join(fullDir, file)).isDirectory())
        .reduce((acc, nDir) => {
          if (nDir.startsWith("_")) {
            return acc;
          }

          const nestedDir = path.join(fullDir, nDir);
          acc[nDir] = fs
            .readdirSync(nestedDir)
            .sort()
            .filter(
              (file) => !file.startsWith("code-") && !file.startsWith("docs")
            )
            .reduce((filesAcc, file) => {
              filesAcc[file] = path.join(nestedDir, file);
              return filesAcc;
            }, {});
          return acc;
        }, {});

      tmp[dir] = {
        fragments: flatFragments,
        nested,
      };
      return tmp;
    }, {});
}

function rewriteWeight(topLevel, weightValue) {
  if (/^\s*weight\s*=\s*"?\d+"?/im.test(topLevel)) {
    return topLevel.replace(
      /^(\s*)weight\s*=\s*"?\d+"?/im,
      `$1weight = ${weightValue}`
    );
  }
  return `weight = ${weightValue}\n` + topLevel;
}

function runDevGenerator({
  variants,
  outDir,
  fragmentsDir,
  templates,
  shouldGenerate,
  transformVariant,
  transformCompanion,
  blacklist = DEFAULT_BLACKLIST,
  prefix = DEFAULT_PREFIX,
}) {
  if (fs.existsSync(outDir)) {
    fs.rmSync(outDir, { recursive: true, force: true });
  }

  const fragments = scanFragments(fragmentsDir);

  fs.mkdirSync(path.join(outDir, "_index"), { recursive: true });
  fs.writeFileSync(path.join(outDir, "_index.md"), templates.index, "utf8");
  fs.writeFileSync(
    path.join(outDir, "_index", "index.md"),
    templates.content,
    "utf8"
  );
  fs.writeFileSync(
    path.join(outDir, "_index", "list.md"),
    templates.list,
    "utf8"
  );

  function generateForFile(fragment, weight, rawContent, filename, dir) {
    if (
      isBlacklisted(fragment, filename, blacklist) ||
      (dir && isBlacklisted(fragment, dir, blacklist))
    ) {
      return false;
    }

    const parsed = parseTomlMarkdown(rawContent);
    if (!parsed) {
      return false;
    }

    const { open, topLevel, tables, rest } = parsed;
    const isDisabled = /^\s*disabled\s*=\s*true\b/im.test(topLevel);
    const fragMatch = topLevel.match(/^\s*fragment\s*=\s*"([^"]+)"/im);
    const fragType = fragMatch ? fragMatch[1] : "";

    if (!dir && (isDisabled || fragType === "config")) {
      return "companion";
    }

    if (isDisabled || fragType === "config" || fragType === "404") {
      return false;
    }

    if (!shouldGenerate({ fragment, topLevel, tables, fragType })) {
      return false;
    }

    const fragmentDir = path.join(outDir, `${prefix}-${fragment}`);
    fs.mkdirSync(fragmentDir, { recursive: true });

    if (dir) {
      variants.forEach((variant) => {
        fs.mkdirSync(path.join(fragmentDir, `${dir}-${variant}`), {
          recursive: true,
        });
      });
    }

    fs.writeFileSync(
      path.join(fragmentDir, "index.md"),
      templates.indexTemplate.replace(/%fragment%/g, fragment),
      "utf8"
    );

    variants.forEach((variant, i) => {
      const { top, tbl } = transformVariant({
        fragment,
        variant,
        weight: weight + i,
        topLevel,
        tables,
        blacklist,
      });
      const targetPath = dir
        ? path.join(fragmentDir, `${dir}-${variant}`, `${filename}.md`)
        : path.join(fragmentDir, `${filename}-${variant}.md`);
      fs.writeFileSync(targetPath, open + top + tbl + rest, "utf8");
    });

    return true;
  }

  Object.keys(fragments).forEach((fragment) => {
    let weight = 100;
    let generatedAny = false;
    const companionFiles = [];

    Object.keys(fragments[fragment].fragments).forEach((filename) => {
      const filePath = fragments[fragment].fragments[filename];
      const raw = fs.readFileSync(filePath, "utf8");
      weight += 20;
      const result = generateForFile(fragment, weight, raw, filename);
      if (result === true) {
        generatedAny = true;
      } else if (result === "companion") {
        companionFiles.push({ filename, raw });
      }
    });

    Object.keys(fragments[fragment].nested).forEach((dir) => {
      const indexFile = fragments[fragment].nested[dir]["index.md"];
      if (!indexFile) {
        return;
      }
      weight += 20;
      if (
        generateForFile(
          fragment,
          weight,
          fs.readFileSync(indexFile, "utf8"),
          "index",
          dir
        ) !== true
      ) {
        return;
      }
      generatedAny = true;

      Object.keys(fragments[fragment].nested[dir]).forEach((filename) => {
        if (
          filename === "index.md" ||
          isBlacklisted(fragment, filename, blacklist)
        ) {
          return;
        }

        variants.forEach((variant) => {
          fs.copyFileSync(
            fragments[fragment].nested[dir][filename],
            path.join(outDir, `${prefix}-${fragment}`, `${dir}-${variant}`, filename)
          );
        });
      });
    });

    if (generatedAny) {
      companionFiles.forEach(({ filename, raw }) => {
        const out = transformCompanion
          ? transformCompanion({ fragment, filename, raw, variants })
          : raw;
        fs.writeFileSync(
          path.join(outDir, `${prefix}-${fragment}`, `${filename}.md`),
          out,
          "utf8"
        );
      });
    }
  });
}

module.exports = {
  DEFAULT_BLACKLIST,
  DEFAULT_PREFIX,
  parseTomlMarkdown,
  isBlacklisted,
  parseCliOptions,
  createSectionTemplates,
  scanFragments,
  rewriteWeight,
  runDevGenerator,
};
