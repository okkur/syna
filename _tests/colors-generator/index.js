const {
  DEFAULT_BLACKLIST,
  isBlacklisted,
  parseCliOptions,
  parseTomlMarkdown,
  rewriteWeight,
  runDevGenerator,
} = require("../lib/dev-generator");
const templates = require("./templates");

const backgrounds = ["white", "light", "secondary", "dark", "primary"];

function generateColorsSite({ fragmentsDir, outDir }) {
  runDevGenerator({
    variants: backgrounds,
    outDir,
    fragmentsDir,
    templates,
    blacklist: DEFAULT_BLACKLIST,
    shouldGenerate: ({ topLevel }) => /^\s*background\s*=\s*".*"/im.test(topLevel),
    transformVariant: ({ fragment, variant, weight, topLevel, tables, blacklist }) => {
      let top = topLevel.replace(
        /^(\s*)background\s*=\s*".*"/im,
        `$1background = "${variant}"`
      );
      top = rewriteWeight(top, weight);

      let tbl = tables;
      if (fragment === "hero" && isBlacklisted("hero", "header.jpg", blacklist)) {
        tbl = tbl.replace(
          /^\s*\[header\]\s*\r?\n\s*image\s*=\s*"header\.jpg"\s*\r?\n?/im,
          ""
        );
      }

      return { top, tbl };
    },
    transformCompanion: ({ fragment, filename, raw, variants }) => {
      if (fragment === "react-portal" && filename === "config") {
        const parsed = parseTomlMarkdown(raw);
        if (parsed) {
          const portalsScript = `\n\n[[config]]\n  type = "js"\n  html = '''\n  <script>\n    if (window.synaPortals && window.synaPortals.counter && window.synaPortals.counter.component) {\n      var CounterComponent = window.synaPortals.counter.component;\n      window.synaPortals.counter = ${JSON.stringify(variants)}.map(function(bg) {\n        return { component: CounterComponent, container: "#counter-" + bg + " [data-portal]" };\n      });\n    }\n  </script>\n  '''`;
          return parsed.open + parsed.topLevel + parsed.tables + portalsScript + parsed.rest;
        }
      }
      return raw;
    },
  });
}

if (require.main === module) {
  const opts = parseCliOptions(process.argv.slice(2), "exampleSite/content/dev/colors");
  generateColorsSite(opts);
}

module.exports = { backgrounds, generateColorsSite };
