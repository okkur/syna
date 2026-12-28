package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContrastRegressionsAcrossCardsSlotsAndBlackBg(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":             "+++\ntitle = \"Contrast\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/pricing/index.md": "+++\nfragment = \"pricing\"\nweight = 10\ntitle = \"Pricing\"\n+++\n",
		"content/_index/pricing/p1.md": "+++\nweight = 10\ntitle = \"Pro\"\nsubtitle = \"See [details](https://example.test)\"\nprice = \"$10\"\nheader_bg = \"primary\"\nbg = \"dark\"\nbutton_text = \"Buy\"\n+++\n",
		"content/_index/dark_host.md":  "+++\nfragment = \"content\"\nweight = 20\nbackground = \"dark\"\ntitle = \"Dark\"\n+++\n> Quoted\n\n<footer class=\"blockquote-footer\">Author</footer>\n\n<div class=\"card\"><div class=\"card-body\">Card body text</div></div>\n",
		"content/_index/dark_author.md": "+++\nfragment = \"author\"\nslot = \"dark_host/after-content\"\nweight = 10\nname = \"Jane Doe\"\n+++\nBio text\n",
		"content/_index/prim_host.md":  "+++\nfragment = \"content\"\nweight = 30\nbackground = \"primary\"\ntitle = \"Primary\"\n+++\nBody\n",
		"content/_index/prim_stats.md": "+++\nfragment = \"stats\"\nslot = \"prim_host/after-content\"\nweight = 10\nstyle = \"flat\"\n[[metrics]]\n  value = \"42\"\n  label = \"Users\"\n+++\n",
		"content/_index/black_events.md": "+++\nfragment = \"events_github\"\nweight = 40\nbackground = \"black\"\nrepo = \"okkur/syna\"\n+++\n",
		"content/_index/black_search.md": "+++\nfragment = \"search\"\nweight = 50\nbackground = \"black\"\n+++\n",
		"content/_index/black_contact.md": "+++\nfragment = \"contact\"\nweight = 60\nbackground = \"black\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/prim_list.md":  "+++\nfragment = \"list\"\nweight = 70\nbackground = \"primary\"\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/posts/_index.md":      "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":          "+++\nfragment = \"content\"\ntitle = \"Post 1\"\n+++\nPost body\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.Visit("/")

	var results []struct {
		Name  string  `json:"name"`
		Ratio float64 `json:"ratio"`
	}
	b.Eval(`(() => {
		const parseRGB = (str) => {
			if (!str) return null;
			let m = str.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([\d.]+))?\)/);
			if (m) return { r: +m[1], g: +m[2], b: +m[3], a: m[4] === undefined ? 1 : +m[4] };
			m = str.match(/color\(srgb\s+([\d.]+)\s+([\d.]+)\s+([\d.]+)(?:\s*\/\s*([\d.]+))?\)/);
			if (m) return { r: Math.round(+m[1] * 255), g: Math.round(+m[2] * 255), b: Math.round(+m[3] * 255), a: m[4] === undefined ? 1 : +m[4] };
			return null;
		};
		const lum = ({ r, g, b }) => {
			const c = [r, g, b].map(v => {
				v /= 255;
				return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
			});
			return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];
		};
		const effBg = (el) => {
			let cur = el;
			while (cur && cur.nodeType === 1) {
				const c = parseRGB(getComputedStyle(cur).backgroundColor);
				if (c && c.a >= 0.9) return c;
				cur = cur.parentElement;
			}
			return { r: 255, g: 255, b: 255, a: 1 };
		};
		const ratio = (el) => {
			const fg = parseRGB(getComputedStyle(el).color);
			const bg = effBg(el);
			if (!fg || !bg) return 0;
			const l1 = lum(fg), l2 = lum(bg);
			return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
		};
		const out = [];
		const add = (name, sel) => {
			const el = document.querySelector(sel);
			out.push({ name, ratio: el ? Math.round(ratio(el) * 100) / 100 : -1 });
		};
		add('pricing-header-link', '#pricing .card-header.bg-primary a');
		add('dark-slot-author-name', '#dark_author h3');
		add('dark-blockquote-footer', '#dark_host .blockquote-footer');
		add('dark-plain-card-body', '#dark_host .card .card-body');
		add('prim-slot-stats-value', '#prim_stats .syna-stat__value');
		add('black-events-status', '#black_events .github-events__status');
		add('prim-list-chevron', '#prim_list .syna-collapse-icon');
		return out;
	})()`, &results)

	for _, r := range results {
		if r.Ratio < 4.5 {
			t.Errorf("%s contrast ratio = %.2f (want >= 4.50)", r.Name, r.Ratio)
		}
	}
}
