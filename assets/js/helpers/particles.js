import { tsParticles, loadSlim } from '@tsparticles/slim';

let engineReadyPromise = null;

function ensureEngine() {
  if (!engineReadyPromise) {
    engineReadyPromise = loadSlim(tsParticles);
  }
  return engineReadyPromise;
}

function isPlainObject(val) {
  return Boolean(val) && typeof val === 'object' && !Array.isArray(val);
}

function deepClone(val) {
  if (Array.isArray(val)) {
    return val.map(deepClone);
  }
  if (isPlainObject(val)) {
    const copy = {};
    Object.keys(val).forEach((k) => {
      copy[k] = deepClone(val[k]);
    });
    return copy;
  }
  return val;
}

function deepMerge(target, source) {
  const out = isPlainObject(target) ? deepClone(target) : {};
  if (!isPlainObject(source)) {
    return out;
  }
  Object.keys(source).forEach((key) => {
    const srcVal = source[key];
    if (isPlainObject(srcVal) && isPlainObject(out[key])) {
      out[key] = deepMerge(out[key], srcVal);
    } else {
      out[key] = deepClone(srcVal);
    }
  });
  return out;
}

const DEFAULT_HERO_OPTIONS = {
  fullScreen: { enable: false },
  pauseOnBlur: true,
  pauseOnOutsideViewport: true,
  fpsLimit: 60,
  detectRetina: true,
  particles: {
    number: {
      value: 80,
      density: {
        enable: true,
        width: 800,
        height: 1000,
      },
    },
    color: {
      value: '#ffffff',
    },
    shape: {
      type: 'circle',
    },
    opacity: {
      value: 0.5,
    },
    size: {
      value: { min: 0.1, max: 3 },
    },
    links: {
      enable: true,
      distance: 150,
      color: '#ffffff',
      opacity: 0.4,
      width: 1,
    },
    move: {
      enable: true,
      speed: 2,
      direction: 'none',
      random: false,
      straight: false,
      outModes: { default: 'out' },
    },
  },
  interactivity: {
    detectsOn: 'canvas',
    events: {
      onHover: {
        enable: true,
        mode: 'repulse',
      },
      onClick: {
        enable: true,
        mode: 'push',
      },
      resize: {
        enable: true,
      },
    },
    modes: {
      grab: {
        distance: 400,
        links: {
          opacity: 1,
        },
      },
      bubble: {
        distance: 400,
        size: 40,
        duration: 2,
        opacity: 1,
        speed: 3,
      },
      repulse: {
        distance: 200,
        duration: 0.4,
      },
      push: {
        quantity: 4,
      },
      remove: {
        quantity: 2,
      },
    },
  },
};

function isModernTsParticlesConfig(cfg) {
  if (!isPlainObject(cfg)) {
    return false;
  }
  const p = cfg.particles;
  const inter = cfg.interactivity;
  return (
    cfg.fpsLimit !== undefined ||
    cfg.fullScreen !== undefined ||
    cfg.pauseOnBlur !== undefined ||
    cfg.pauseOnOutsideViewport !== undefined ||
    cfg.smooth !== undefined ||
    cfg.detectRetina !== undefined ||
    cfg.autoPlay !== undefined ||
    Array.isArray(cfg.responsive) ||
    Array.isArray(cfg.themes) ||
    cfg.preset !== undefined ||
    cfg.backgroundMask !== undefined ||
    cfg.manualParticles !== undefined ||
    p?.links !== undefined ||
    p?.move?.outModes !== undefined ||
    p?.opacity?.animation !== undefined ||
    p?.size?.animation !== undefined ||
    p?.shape?.options !== undefined ||
    p?.life !== undefined ||
    p?.rotate !== undefined ||
    p?.zIndex !== undefined ||
    p?.groups !== undefined ||
    inter?.detectsOn !== undefined ||
    inter?.events?.onHover !== undefined ||
    inter?.events?.onClick !== undefined
  );
}

function hasLegacyPjsKeys(cfg) {
  if (!isPlainObject(cfg)) {
    return false;
  }
  const p = cfg.particles;
  const inter = cfg.interactivity;
  return (
    cfg.retina_detect !== undefined ||
    p?.line_linked !== undefined ||
    p?.number?.density?.value_area !== undefined ||
    p?.shape?.polygon?.nb_sides !== undefined ||
    p?.shape?.stroke !== undefined ||
    p?.shape?.image !== undefined ||
    p?.opacity?.anim !== undefined ||
    typeof p?.opacity?.random === 'boolean' ||
    p?.size?.anim !== undefined ||
    typeof p?.size?.random === 'boolean' ||
    p?.move?.out_mode !== undefined ||
    p?.move?.bounce !== undefined ||
    p?.move?.attract?.rotateX !== undefined ||
    p?.move?.attract?.rotateY !== undefined ||
    inter?.detect_on !== undefined ||
    inter?.events?.onhover !== undefined ||
    inter?.events?.onclick !== undefined ||
    typeof inter?.events?.resize === 'boolean' ||
    inter?.modes?.grab?.line_linked !== undefined ||
    inter?.modes?.push?.particles_nb !== undefined ||
    inter?.modes?.remove?.particles_nb !== undefined
  );
}

function normalizeParticlesConfig(rawConfig) {
  if (!isPlainObject(rawConfig)) {
    return deepClone(DEFAULT_HERO_OPTIONS);
  }

  const isModern = isModernTsParticlesConfig(rawConfig);
  const isLegacy = hasLegacyPjsKeys(rawConfig);
  const isLegacyOrMinimal = isLegacy || !isModern;

  let out = deepClone(rawConfig);

  if (isModern && isPlainObject(out.particles)) {
    if (out.particles.move?.enable === undefined) {
      out.particles.move = {
        ...(isPlainObject(out.particles.move) ? out.particles.move : {}),
        enable: true,
      };
    }
  }

  if (out.retina_detect !== undefined) {
    if (out.detectRetina === undefined) {
      out.detectRetina = Boolean(out.retina_detect);
    }
    delete out.retina_detect;
  }

  if (isPlainObject(out.particles)) {
    const p = out.particles;

    if (isPlainObject(p.number) && isPlainObject(p.number.density)) {
      const d = p.number.density;
      if (d.value_area !== undefined || d.area !== undefined) {
        d.width = d.width ?? d.value_area ?? d.area;
        d.height = d.height ?? 1000;
        delete d.value_area;
        delete d.area;
      }
    }

    if (p.line_linked !== undefined) {
      if (p.links === undefined) {
        p.links = p.line_linked;
      }
      delete p.line_linked;
    }

    if (isPlainObject(p.shape)) {
      const s = p.shape;
      if (s.stroke !== undefined) {
        if (p.stroke === undefined && isPlainObject(s.stroke)) {
          p.stroke = {
            width: s.stroke.width ?? 0,
            color:
              typeof s.stroke.color === 'string'
                ? { value: s.stroke.color }
                : s.stroke.color || { value: '#000000' },
          };
        }
        delete s.stroke;
      }

      if (
        s.polygon !== undefined ||
        s.star !== undefined ||
        s.image !== undefined ||
        s.character !== undefined ||
        s.char !== undefined
      ) {
        s.options = isPlainObject(s.options) ? s.options : {};
      }

      if (isPlainObject(s.polygon)) {
        s.options.polygon = {
          ...(isPlainObject(s.options.polygon) ? s.options.polygon : {}),
          sides: s.polygon.nb_sides ?? s.polygon.sides ?? 5,
        };
        delete s.polygon;
      }

      if (isPlainObject(s.star)) {
        s.options.star = {
          ...(isPlainObject(s.options.star) ? s.options.star : {}),
          sides: s.star.nb_sides ?? s.star.sides ?? 5,
        };
        delete s.star;
      }

      if (isPlainObject(s.image)) {
        s.options.image = {
          ...(isPlainObject(s.options.image) ? s.options.image : {}),
          src: s.image.src,
          width: s.image.width,
          height: s.image.height,
          replaceColor: s.image.replace_color ?? s.image.replaceColor,
        };
        delete s.image;
      }

      const charObj = isPlainObject(s.character)
        ? s.character
        : isPlainObject(s.char)
          ? s.char
          : null;
      if (charObj) {
        if (s.type === 'char' || s.type === 'character') {
          s.type = 'emoji';
        } else if (Array.isArray(s.type)) {
          s.type = s.type.map((t) => (t === 'char' || t === 'character' ? 'emoji' : t));
        }
        s.options.emoji = {
          ...(isPlainObject(s.options.emoji) ? s.options.emoji : {}),
          value: charObj.value,
          font: charObj.font,
        };
        delete s.character;
        delete s.char;
      }
    }

    if (isPlainObject(p.opacity)) {
      const op = p.opacity;
      const anim = isPlainObject(op.anim) ? op.anim : null;
      const rand = op.random;
      if ((rand === true || anim?.enable === true) && typeof op.value === 'number') {
        op.value = {
          min: anim?.opacity_min ?? 0.1,
          max: op.value,
        };
      }
      if (anim && op.animation === undefined) {
        op.animation = {
          enable: Boolean(anim.enable),
          speed: anim.speed ?? 1,
          sync: Boolean(anim.sync),
          startValue: !rand && anim.enable ? 'max' : 'random',
        };
      }
      delete op.anim;
      if (typeof op.random === 'boolean') {
        delete op.random;
      }
    }

    if (isPlainObject(p.size)) {
      const sz = p.size;
      const anim = isPlainObject(sz.anim) ? sz.anim : null;
      const rand = sz.random;
      if ((rand === true || anim?.enable === true) && typeof sz.value === 'number') {
        sz.value = {
          min: anim?.size_min ?? 0.1,
          max: sz.value,
        };
      }
      if (anim && sz.animation === undefined) {
        sz.animation = {
          enable: Boolean(anim.enable),
          speed: anim.speed ?? 40,
          sync: Boolean(anim.sync),
          startValue: !rand && anim.enable ? 'max' : 'random',
        };
      }
      delete sz.anim;
      if (typeof sz.random === 'boolean') {
        delete sz.random;
      }
    }

    if (isPlainObject(p.move)) {
      const mv = p.move;
      if (mv.out_mode !== undefined) {
        if (mv.outModes === undefined) {
          mv.outModes = mv.out_mode;
        }
        delete mv.out_mode;
      }
      if (typeof mv.bounce === 'boolean') {
        if (p.collisions === undefined) {
          p.collisions = { enable: mv.bounce };
        }
        delete mv.bounce;
      }
      if (
        isPlainObject(mv.attract) &&
        (mv.attract.rotateX !== undefined || mv.attract.rotateY !== undefined)
      ) {
        mv.attract.rotate = mv.attract.rotate || {
          x: mv.attract.rotateX ?? 3000,
          y: mv.attract.rotateY ?? 3000,
        };
        delete mv.attract.rotateX;
        delete mv.attract.rotateY;
      }
      if (
        isLegacyOrMinimal &&
        typeof rawConfig.particles?.move?.speed === 'number' &&
        typeof mv.speed === 'number'
      ) {
        mv.speed = mv.speed / 3;
      }
    }
  }

  if (isPlainObject(out.interactivity)) {
    const inter = out.interactivity;
    if (inter.detect_on !== undefined) {
      if (inter.detectsOn === undefined) {
        inter.detectsOn = inter.detect_on;
      }
      delete inter.detect_on;
    }

    if (isPlainObject(inter.events)) {
      const ev = inter.events;
      if (ev.onhover !== undefined) {
        if (ev.onHover === undefined) {
          ev.onHover = ev.onhover;
        }
        delete ev.onhover;
      }
      if (ev.onclick !== undefined) {
        if (ev.onClick === undefined) {
          ev.onClick = ev.onclick;
        }
        delete ev.onclick;
      }
      if (typeof ev.resize === 'boolean') {
        ev.resize = { enable: ev.resize };
      }
    }

    if (isPlainObject(inter.modes)) {
      const m = inter.modes;
      if (isPlainObject(m.grab) && m.grab.line_linked !== undefined) {
        if (m.grab.links === undefined) {
          m.grab.links = m.grab.line_linked;
        }
        delete m.grab.line_linked;
      }
      if (isPlainObject(m.bubble) && typeof m.bubble.opacity === 'number' && m.bubble.opacity > 1) {
        m.bubble.opacity = 1;
      }
      if (isPlainObject(m.push) && m.push.particles_nb !== undefined) {
        if (m.push.quantity === undefined) {
          m.push.quantity = m.push.particles_nb;
        }
        delete m.push.particles_nb;
      }
      if (isPlainObject(m.remove) && m.remove.particles_nb !== undefined) {
        if (m.remove.quantity === undefined) {
          m.remove.quantity = m.remove.particles_nb;
        }
        delete m.remove.particles_nb;
      }
    }
  }

  if (isLegacyOrMinimal && !isModern) {
    out = deepMerge(DEFAULT_HERO_OPTIONS, out);
  }

  if (out.fullScreen === undefined) {
    out.fullScreen = { enable: false };
  }
  if (out.pauseOnBlur === undefined) {
    out.pauseOnBlur = true;
  }
  if (out.pauseOnOutsideViewport === undefined) {
    out.pauseOnOutsideViewport = true;
  }
  if (out.fpsLimit === undefined) {
    out.fpsLimit = 60;
  }
  if (out.detectRetina === undefined) {
    out.detectRetina = true;
  }

  return out;
}

export async function initParticles(selector, rawConfig) {
  if (!selector || typeof document === 'undefined') {
    return null;
  }
  if (!document.getElementById(selector)) {
    return null;
  }

  await ensureEngine();

  const host = document.getElementById(selector);
  if (!host) {
    return null;
  }

  const options = normalizeParticlesConfig(rawConfig);
  const container = await tsParticles.load({ id: selector, options });
  if (!container) {
    return null;
  }

  if (container.canvas?.element) {
    container.canvas.element.classList.add('particles-js-canvas-el');
  }

  const respectReducedMotion =
    rawConfig?.reduceMotion !== false && rawConfig?.motion?.disable !== false;
  const mql =
    respectReducedMotion && typeof window.matchMedia === 'function'
      ? window.matchMedia('(prefers-reduced-motion: reduce)')
      : null;

  let inViewport = true;
  const origPlay = container.play.bind(container);
  container.play = (force) => {
    if (mql?.matches) {
      return;
    }
    return origPlay(force);
  };

  if (mql?.matches) {
    container.particles.draw({ value: 0, factor: 0 });
    container.pause();
  }

  if (mql?.addEventListener) {
    mql.addEventListener('change', (evt) => {
      if (container.destroyed) {
        return;
      }
      if (evt.matches) {
        container.particles.draw({ value: 0, factor: 0 });
        container.pause();
      } else if (inViewport && !document.hidden) {
        container.play();
      }
    });
  }

  if (
    options.pauseOnOutsideViewport !== false &&
    options.interactivity?.detectsOn === 'window' &&
    typeof IntersectionObserver === 'function'
  ) {
    const observer = new IntersectionObserver((entries) => {
      if (container.destroyed) {
        observer.disconnect();
        return;
      }
      entries.forEach((entry) => {
        if (entry.target !== host) {
          return;
        }
        inViewport = entry.isIntersecting;
        if (inViewport && !mql?.matches && !document.hidden) {
          container.play();
        } else {
          container.pause();
        }
      });
    });
    observer.observe(host);
  }

  return container;
}

if (typeof window !== 'undefined') {
  window.tsParticles = tsParticles;
  window.particlesJS = (tagId, params) => {
    void initParticles(tagId || 'particles-js', params);
  };
  window.particlesJS.load = (tagId, pathConfigJson, callback) => {
    fetch(pathConfigJson)
      .then((res) => {
        if (!res.ok) {
          throw new Error(`HTTP ${res.status}`);
        }
        return res.json();
      })
      .then((cfg) => initParticles(tagId || 'particles-js', cfg))
      .then((container) => {
        if (callback) {
          callback(container);
        }
      })
      .catch(() => {
        if (callback) {
          callback();
        }
      });
  };
  window.particlesJS.setOnClickHandler = (cb) => {
    tsParticles.setOnClickHandler(cb);
  };
  Object.defineProperty(window, 'pJSDom', {
    configurable: true,
    get: () => tsParticles.dom(),
  });
}
