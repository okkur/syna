import Chart from 'chart.js';

function resolveCanvas(selector) {
  if (!selector || typeof selector !== 'string') {
    return null;
  }
  const trimmed = selector.trim();
  if (!trimmed) {
    return null;
  }
  if (trimmed[0] === '#' && !/[\s>+~.[(:]/.test(trimmed.slice(1))) {
    return document.getElementById(trimmed.slice(1));
  }
  try {
    return document.querySelector(trimmed);
  } catch (_) {
    return null;
  }
}

function findNearestSurface(el) {
  let cur = el ? el.parentElement : null;
  while (cur && cur !== document.body && cur !== document.documentElement) {
    if (cur.matches('.bg-white, .bg-light, .bg-dark, .bg-black, .bg-primary, .bg-secondary, .card')) {
      return cur;
    }
    cur = cur.parentElement;
  }
  return null;
}

function parseColor(str) {
  if (!str) return null;
  const s = str.trim();
  const hex = s.match(/^#([0-9a-f]{3}|[0-9a-f]{6})$/i);
  if (hex) {
    const h = hex[1].length === 3
      ? hex[1][0] + hex[1][0] + hex[1][1] + hex[1][1] + hex[1][2] + hex[1][2]
      : hex[1];
    return {
      r: parseInt(h.slice(0, 2), 16),
      g: parseInt(h.slice(2, 4), 16),
      b: parseInt(h.slice(4, 6), 16),
    };
  }
  const rgb = s.match(/rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)/i);
  if (rgb) {
    return { r: Number(rgb[1]), g: Number(rgb[2]), b: Number(rgb[3]) };
  }
  const srgb = s.match(/color\(srgb\s+([\d.]+)\s+([\d.]+)\s+([\d.]+)/i);
  if (srgb) {
    return {
      r: Math.round(Number(srgb[1]) * 255),
      g: Math.round(Number(srgb[2]) * 255),
      b: Math.round(Number(srgb[3]) * 255),
    };
  }
  return null;
}

function relativeLuminance({ r, g, b }) {
  const c = [r, g, b].map((v) => {
    const n = v / 255;
    return n <= 0.03928 ? n / 12.92 : Math.pow((n + 0.055) / 1.055, 2.4);
  });
  return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2];
}

function surfaceForeground(surface) {
  const cs = getComputedStyle(surface);
  const varMap = [
    ['bg-primary', '--syna-on-primary'],
    ['bg-secondary', '--syna-on-secondary'],
    ['bg-dark', '--syna-on-dark'],
    ['bg-black', '--syna-on-black'],
  ];
  for (const [cls, prop] of varMap) {
    if (surface.classList.contains(cls)) {
      const val = cs.getPropertyValue(prop).trim();
      if (val) return val;
    }
  }
  return cs.color;
}

const reduceMotion =
  window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const graphs = window.syna.api.getScope('graph') || {};
Object.keys(graphs).forEach((key) => {
  const config = graphs[key];
  if (!config) {
    return;
  }
  const canvas = resolveCanvas(config.selector);
  if (!canvas) {
    return;
  }
  const chartConfig = config.config || {};
  const userOptions = chartConfig.options || {};
  const options = Object.assign({ maintainAspectRatio: false }, userOptions);
  if (reduceMotion) {
    options.animation = Object.assign({}, userOptions.animation, { duration: 0 });
    options.hover = Object.assign({}, userOptions.hover, { animationDuration: 0 });
    options.responsiveAnimationDuration = 0;
  }
  const hostBg = findNearestSurface(canvas);
  if (hostBg && hostBg.matches('.bg-dark, .bg-black, .bg-primary, .bg-secondary')) {
    const fg = surfaceForeground(hostBg);
    const parsedFg = parseColor(fg);
    const fgIsDark = parsedFg ? relativeLuminance(parsedFg) < 0.5 : false;
    const gridColor = fgIsDark ? 'rgba(0, 0, 0, 0.12)' : 'rgba(255, 255, 255, 0.18)';
    const legend = Object.assign({}, options.legend);
    legend.labels = Object.assign({ fontColor: fg }, legend.labels);
    options.legend = legend;
    if (options.title) {
      options.title = Object.assign({ fontColor: fg }, options.title);
    }
    if (options.scales) {
      const scales = Object.assign({}, options.scales);
      ['xAxes', 'yAxes'].forEach((axis) => {
        if (Array.isArray(scales[axis])) {
          scales[axis] = scales[axis].map((a) =>
            Object.assign({}, a, {
              ticks: Object.assign({ fontColor: fg }, a && a.ticks),
              gridLines: Object.assign({ color: gridColor }, a && a.gridLines),
            }),
          );
        }
      });
      options.scales = scales;
    }
  }
  window.syna.api.register(
    'graphCharts',
    'graphCharts-' + key,
    new Chart(canvas, {
      type: chartConfig.type || 'line',
      options,
      data: chartConfig.data,
    }),
  );
});
