const fs = require("fs");
const path = require("path");
const prefix = "dev";
const { indexTemplate, index, content, list } = require("./templates");

const root = path.resolve(`${__dirname}/../..`);
const paths = {
  content: path.resolve(`${root}/exampleSite/content`),
  fragments: path.resolve(`${root}/exampleSite/content/fragments`),
  devColors: path.resolve(`${root}/exampleSite/content/dev/colors`)
};

const blacklist = {
  items: ["items-no-content", "items-only", "logos-no-content", "logos-only"],
  embed: ["embed_video"],
  hero: ["header.jpg"]
};

const backgrounds = ["white", "light", "secondary", "dark", "primary"];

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

if (fs.existsSync(paths.devColors)) {
  fs.rmSync(paths.devColors, { recursive: true, force: true });
}

const fragments = fs
  .readdirSync(paths.fragments)
  .sort()
  .reduce((tmp, dir) => {
    if (dir.startsWith("_") || !fs.lstatSync(`${paths.fragments}/${dir}`).isDirectory()) {
      return tmp;
    }

    const inside = fs.readdirSync(`${paths.fragments}/${dir}`).sort();
    const flatFragments = inside
      .filter(
        file =>
          file.endsWith(".md") &&
          !file.startsWith("code-") &&
          !file.startsWith("docs") &&
          file !== "index.md"
      )
      .reduce((acc, file) => {
        acc[file.replace(/\.md$/, "")] = `${paths.fragments}/${dir}/${file}`;
        return acc;
      }, {});

    const nested = inside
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

fs.mkdirSync(`${paths.devColors}/_index`, { recursive: true });
fs.writeFileSync(`${paths.devColors}/_index.md`, index, "utf8");
fs.writeFileSync(`${paths.devColors}/_index/index.md`, content, "utf8");
fs.writeFileSync(`${paths.devColors}/_index/list.md`, list, "utf8");

Object.keys(fragments).forEach(fragment => {
  let weight = 100;
  let generatedAny = false;
  const companionFiles = [];

  Object.keys(fragments[fragment].fragments).forEach(filename => {
    const filePath = fragments[fragment].fragments[filename];
    const raw = fs.readFileSync(filePath, "utf8");
    weight += 20;
    const result = generateColors(fragment, weight, raw, filename);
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
    if (generateColors(fragment, weight, fs.readFileSync(indexFile, "utf8"), "index", dir) !== true) {
      return;
    }
    generatedAny = true;

    Object.keys(fragments[fragment].nested[dir]).forEach(filename => {
      if (filename === "index.md" || isBlacklisted(fragment, filename)) {
        return;
      }

      backgrounds.forEach(background => {
        fs.copyFileSync(
          fragments[fragment].nested[dir][filename],
          `${paths.devColors}/${prefix}-${fragment}/${dir}-${background}/${filename}`
        );
      });
    });
  });

  if (generatedAny) {
    companionFiles.forEach(({ filename, raw }) => {
      let out = raw;
      if (fragment === "react-portal" && filename === "config") {
        const parsed = parseTomlMarkdown(raw);
        if (parsed) {
          const portalsScript = `\n\n[[config]]\n  type = "js"\n  html = '''\n  <script>\n    if (window.synaPortals && window.synaPortals.counter && window.synaPortals.counter.component) {\n      var CounterComponent = window.synaPortals.counter.component;\n      window.synaPortals.counter = ${JSON.stringify(backgrounds)}.map(function(bg) {\n        return { component: CounterComponent, container: "#counter-" + bg + " [data-portal]" };\n      });\n    }\n  </script>\n  '''`;
          out = parsed.open + parsed.topLevel + parsed.tables + portalsScript + parsed.rest;
        }
      }
      fs.writeFileSync(`${paths.devColors}/${prefix}-${fragment}/${filename}.md`, out, "utf8");
    });
  }
});

function generateColors(fragment, weight, rawContent, filename, dir) {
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

  if (!/^\s*background\s*=\s*".*"/im.test(topLevel)) {
    return false;
  }

  const fragmentDir = `${paths.devColors}/${prefix}-${fragment}`;
  fs.mkdirSync(fragmentDir, { recursive: true });

  if (dir) {
    backgrounds.forEach(background => {
      fs.mkdirSync(`${fragmentDir}/${dir}-${background}`, { recursive: true });
    });
  }

  fs.writeFileSync(
    `${fragmentDir}/index.md`,
    indexTemplate.replace(/%fragment%/g, fragment),
    "utf8"
  );

  backgrounds.forEach((background, i) => {
    let top = topLevel.replace(/^(\s*)background\s*=\s*".*"/im, `$1background = "${background}"`);
    if (/^\s*weight\s*=\s*"?\d+"?/im.test(top)) {
      top = top.replace(/^(\s*)weight\s*=\s*"?\d+"?/im, `$1weight = ${weight + i}`);
    } else {
      top = `weight = ${weight + i}\n` + top;
    }

    let tbl = tables;
    if (fragment === "hero" && isBlacklisted("hero", "header.jpg")) {
      tbl = tbl.replace(/^\s*\[header\]\s*\r?\n\s*image\s*=\s*"header\.jpg"\s*\r?\n?/im, "");
    }

    const targetPath = dir
      ? `${fragmentDir}/${dir}-${background}/${filename}.md`
      : `${fragmentDir}/${filename}-${background}.md`;
    fs.writeFileSync(targetPath, open + top + tbl + rest, "utf8");
  });

  return true;
}
