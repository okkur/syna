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
  const hostBg = canvas.closest('.bg-dark, .bg-black, .bg-primary, .bg-secondary');
  if (hostBg) {
    const fg = getComputedStyle(hostBg).color;
    const gridColor = 'rgba(255, 255, 255, 0.18)';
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
