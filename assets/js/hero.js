import { initParticles } from './helpers/particles';

const heros = window.syna.api.getScope('hero') || {};
Object.keys(heros).forEach((key) => {
  const config = heros[key];
  if (!config) {
    return;
  }
  void initParticles(config.selector, config.config);
});
