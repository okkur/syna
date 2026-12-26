import Chart from 'chart.js';
import $ from './helpers/jq-helpers';

const graphs = window.syna.api.getScope('graph') || {};
Object.keys(graphs).forEach((key) => {
  const config = graphs[key];
  if (!config) {
    return;
  }
  const chartConfig = config.config || {};
  window.syna.api.register(
    'graphCharts',
    'graphCharts-' + key,
    new Chart($(config.selector), {
      type: chartConfig.type || 'line',
      options: Object.assign(
        {
          maintainAspectRatio: false,
        },
        chartConfig.options,
      ),
      data: chartConfig.data,
    }),
  );
});
