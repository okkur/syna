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
  const motionOptions = reduceMotion
    ? { animation: { duration: 0 }, hover: { animationDuration: 0 }, responsiveAnimationDuration: 0 }
    : {};
  window.syna.api.register(
    'graphCharts',
    'graphCharts-' + key,
    new Chart(canvas, {
      type: chartConfig.type || 'line',
      options: Object.assign(
        {
          maintainAspectRatio: false,
        },
        chartConfig.options,
        motionOptions,
      ),
      data: chartConfig.data,
    }),
  );
});
