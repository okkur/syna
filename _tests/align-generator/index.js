const {
  DEFAULT_BLACKLIST,
  parseCliOptions,
  rewriteWeight,
  runDevGenerator,
} = require("../lib/dev-generator");
const templates = require("./templates");

const alignments = ["left", "center", "right"];

function generateAlignmentsSite({ fragmentsDir, outDir }) {
  runDevGenerator({
    variants: alignments,
    outDir,
    fragmentsDir,
    templates,
    blacklist: DEFAULT_BLACKLIST,
    shouldGenerate: ({ topLevel }) => /^\s*title\s*=\s*".+"/im.test(topLevel),
    transformVariant: ({ fragment, variant, weight, topLevel, tables }) => {
      let top = topLevel;
      if (/^\s*#?\s*title_align\s*=\s*"[^"]*"/im.test(top)) {
        top = top.replace(
          /^\s*#?\s*title_align\s*=\s*"[^"]*"/im,
          `title_align = "${variant}"`
        );
      } else {
        top = `title_align = "${variant}"\n` + top;
      }

      if (fragment === "item" && /^\s*align\s*=\s*"\w+"/im.test(top)) {
        top = top.replace(/^(\s*)align\s*=\s*"\w+"/im, `$1align = "${variant}"`);
      }

      top = rewriteWeight(top, weight);
      return { top, tbl: tables };
    },
  });
}

if (require.main === module) {
  const opts = parseCliOptions(process.argv.slice(2), "exampleSite/content/dev/alignments");
  generateAlignmentsSite(opts);
}

module.exports = { alignments, generateAlignmentsSite };
