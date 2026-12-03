const fs = require("fs");
const path = require("path");
const prefix = "dev";
const { indexTemplate, index, content, list } = require("./templates");

const root = path.resolve(`${__dirname}/../..`);
const paths = {
  content: path.resolve(`${root}/exampleSite/content`),
  fragments: path.resolve(`${root}/exampleSite/content/fragments`),
  devAligns: path.resolve(`${root}/exampleSite/content/dev/alignments`)
};

const blacklist = {
  items: ["items-no-content", "items-only", "logos-no-content", "logos-only"],
  embed: ["embed_video"],
  hero: ["header.jpg"]
};

const alignments = ["left", "center", "right"];

function parseTomlMarkdown(raw) {
  const match = raw.match(/^(\s*\+\+\+\r?\n)([\s\S]*?)(\r?\n\+\+\+\r?\n?[\s\S]*)$/);
  if (!match) {
    return null;
  }
  const frontmatter = match[2];
  const tableIdx = frontmatter.search(/^\s*\[/m);
  const topLevel = tableIdx === -1 ? frontmatter : frontmatter.slice(0, tableIdx);
  const tables = tableIdx === -1 ? "" : frontmatter.slice(tableIdx);
  return { open: match[1], topLevel, tables, rest: match[3] };
}

function isBlacklisted(fragment, name) {
  return Boolean(blacklist[fragment] && blacklist[fragment].includes(name));
}

if (fs.existsSync(paths.devAligns)) {
  fs.rmSync(paths.devAligns, { recursive: true, force: true });
}

const fragments = fs
  .readdirSync(paths.fragments)
  .sort()
  .reduce((tmp, dir) => {
    if (dir.startsWith("_") || !fs.lstatSync(`${paths.fragments}/${dir}`).isDirectory()) {
      return tmp;
    }

    const contents = fs.readdirSync(`${paths.fragments}/${dir}`).sort();
    const flatFragments = contents
      .filter(
        filename =>
          filename.endsWith(".md") &&
          filename !== "index.md" &&
          !filename.startsWith("code-") &&
          !filename.startsWith("docs")
      )
      .reduce((acc, file) => {
        acc[file.replace(/\.md$/, "")] = `${paths.fragments}/${dir}/${file}`;
        return acc;
      }, {});

    const nested = contents
      .filter(file => fs.lstatSync(`${paths.fragments}/${dir}/${file}`).isDirectory())
      .reduce((acc, nDir) => {
        if (nDir.startsWith("_")) {
          return acc;
        }

        acc[nDir] = fs
          .readdirSync(`${paths.fragments}/${dir}/${nDir}`)
          .sort()
          .filter(file => !file.startsWith("code-") && !file.startsWith("docs"))
          .reduce((filesAcc, file) => {
            filesAcc[file] = `${paths.fragments}/${dir}/${nDir}/${file}`;
            return filesAcc;
          }, {});
        return acc;
      }, {});

    tmp[dir] = {
      fragments: flatFragments,
      nested
    };

    return tmp;
  }, {});

fs.mkdirSync(`${paths.devAligns}/_index`, { recursive: true });
fs.writeFileSync(`${paths.devAligns}/_index.md`, index, "utf8");
fs.writeFileSync(`${paths.devAligns}/_index/index.md`, content, "utf8");
fs.writeFileSync(`${paths.devAligns}/_index/list.md`, list, "utf8");

Object.keys(fragments).forEach(fragment => {
  let weight = 100;
  let generatedAny = false;
  const companionFiles = [];

  Object.keys(fragments[fragment].fragments).forEach(filename => {
    const filePath = fragments[fragment].fragments[filename];
    const raw = fs.readFileSync(filePath, "utf8");
    weight += 20;
    const result = generateAlignments(fragment, weight, raw, filename);
    if (result === true) {
      generatedAny = true;
    } else if (result === "companion") {
      companionFiles.push({ filename, raw });
    }
  });

  Object.keys(fragments[fragment].nested).forEach(dir => {
    const indexFile = fragments[fragment].nested[dir]["index.md"];
    if (!indexFile) {
      return;
    }
    weight += 20;
    if (generateAlignments(fragment, weight, fs.readFileSync(indexFile, "utf8"), "index", dir) !== true) {
      return;
    }
    generatedAny = true;

    Object.keys(fragments[fragment].nested[dir]).forEach(filename => {
      if (filename === "index.md" || isBlacklisted(fragment, filename)) {
        return;
      }

      alignments.forEach(alignment => {
        fs.copyFileSync(
          fragments[fragment].nested[dir][filename],
          `${paths.devAligns}/${prefix}-${fragment}/${dir}-${alignment}/${filename}`
        );
      });
    });
  });

  if (generatedAny) {
    companionFiles.forEach(({ filename, raw }) => {
      fs.writeFileSync(`${paths.devAligns}/${prefix}-${fragment}/${filename}.md`, raw, "utf8");
    });
  }
});

function generateAlignments(fragment, weight, rawContent, filename, dir) {
  if (isBlacklisted(fragment, filename) || (dir && isBlacklisted(fragment, dir))) {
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

  if (!/^\s*title\s*=\s*".+"/im.test(topLevel)) {
    return false;
  }

  const fragmentDir = `${paths.devAligns}/${prefix}-${fragment}`;
  fs.mkdirSync(fragmentDir, { recursive: true });

  if (dir) {
    alignments.forEach(alignment => {
      fs.mkdirSync(`${fragmentDir}/${dir}-${alignment}`, { recursive: true });
    });
  }

  fs.writeFileSync(
    `${fragmentDir}/index.md`,
    indexTemplate.replace(/%fragment%/g, fragment),
    "utf8"
  );

  alignments.forEach((alignment, i) => {
    let top = topLevel;
    if (/^\s*#?\s*title_align\s*=\s*"[^"]*"/im.test(top)) {
      top = top.replace(/^\s*#?\s*title_align\s*=\s*"[^"]*"/im, `title_align = "${alignment}"`);
    } else {
      top = `title_align = "${alignment}"\n` + top;
    }

    if (fragment === "item" && /^\s*align\s*=\s*"\w+"/im.test(top)) {
      top = top.replace(/^(\s*)align\s*=\s*"\w+"/im, `$1align = "${alignment}"`);
    }

    if (/^\s*weight\s*=\s*"?\d+"?/im.test(top)) {
      top = top.replace(/^(\s*)weight\s*=\s*"?\d+"?/im, `$1weight = ${weight + i}`);
    } else {
      top = `weight = ${weight + i}\n` + top;
    }

    const targetPath = dir
      ? `${fragmentDir}/${dir}-${alignment}/${filename}.md`
      : `${fragmentDir}/${filename}-${alignment}.md`;
    fs.writeFileSync(targetPath, open + top + tables + rest, "utf8");
  });

  return true;
}
