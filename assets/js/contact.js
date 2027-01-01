import $ from './helpers/jq-helpers';
import Validator from './helpers/form-validator';

let activeCaptchaForm = null;
const validators = new WeakMap();
const inFlightForms = new WeakSet();
const pendingRecaptchaButtons = new WeakSet();
let recaptchaRetries = 0;
const MAX_RECAPTCHA_RETRIES = 50;

function getRecaptchaWidgetId(form) {
  const btn = form.querySelector('.g-recaptcha');
  if (!btn) {
    return 0;
  }
  if (btn.dataset && btn.dataset.recaptchaWidgetId !== undefined && btn.dataset.recaptchaWidgetId !== '') {
    return Number(btn.dataset.recaptchaWidgetId);
  }
  const idx = Array.from(document.querySelectorAll('.g-recaptcha')).indexOf(btn);
  return idx >= 0 ? idx : 0;
}

(function() {
  if ($('.g-recaptcha').length > 0) {
    checkReCaptcha();
  }
})();

const validatorConfig = {
  errorTemplate: '<span class="help-block form-error">%s</span>',
  onFormValidate: (isFormValid, form) => {
    const btn = form.querySelector('button.submit-btn');
    if (btn) {
      btn.disabled = !isFormValid || inFlightForms.has(form);
    }
  },
  onError: function(e, form) {
    $(form).$('.generic-error').removeClass('d-none');
  },
  onSuccess: function(e, form) {
    if (form.dataset.hasNetlify) {
      return;
    }

    e.preventDefault();
    if (inFlightForms.has(form)) {
      return false;
    }
    const pendingCaptchaFacade = form.querySelector('[data-consent-facade]:not([data-consent-revealed="true"])');
    if (pendingCaptchaFacade) {
      const loadBtn = pendingCaptchaFacade.querySelector('[data-consent-load-once]');
      if (loadBtn && typeof loadBtn.focus === 'function') {
        loadBtn.focus();
      }
      return false;
    }
    const $form = $(form);
    const action = $form.attr('action');
    const genericSuccess = $form.$('.generic-success');
    const genericError = $form.$('.generic-error');
    genericSuccess.addClass('hidden');
    genericError.addClass('d-none');
    $form.removeClass('error').removeClass('success');

    const serializedForm = $form.serialize();
    const hasCaptcha = Boolean(form.querySelector('.g-recaptcha'));
    const widgetId = hasCaptcha ? getRecaptchaWidgetId(form) : 0;
    if (hasCaptcha) {
      if (typeof grecaptcha === 'undefined' || typeof grecaptcha.getResponse !== 'function') {
        $form.$('.captcha-error').removeClass('d-none');
        return false;
      }
      if (grecaptcha.getResponse(widgetId) === '') {
        activeCaptchaForm = form;
        grecaptcha.execute(widgetId);
        return false;
      }
    }

    const resetCaptcha = () => {
      if (
        hasCaptcha &&
        typeof grecaptcha !== 'undefined' &&
        typeof grecaptcha.reset === 'function'
      ) {
        grecaptcha.reset(widgetId);
      }
    };

    const finishRequest = () => {
      inFlightForms.delete(form);
      $form.$('button.submit-btn').removeClass('disabled');
      const validator = validators.get(form);
      if (validator) {
        validator.validateForm(form);
      } else {
        $form.$('button.submit-btn').removeAttr('disabled');
      }
    };

    inFlightForms.add(form);
    $form
      .$('button.submit-btn')
      .attr('disabled', true)
      .addClass('disabled');
    $.post(action, serializedForm, {
      contentType: 'application/x-www-form-urlencoded',
    })
      .then(() => {
        resetCaptcha();
        genericSuccess.removeClass('hidden');
        $form.addClass('success');
        const fadeEl = form.querySelector('.should-fade');
        if (fadeEl) fadeEl.inert = true;
        finishRequest();
      })
      .catch(() => {
        resetCaptcha();
        genericError.removeClass('d-none');
        $form.addClass('error');
        finishRequest();
      });

    return false;
  },
};

document.addEventListener(
  'click',
  (e) => {
    const btn = e.target instanceof Element ? e.target.closest('form.contact .g-recaptcha') : null;
    if (btn) {
      activeCaptchaForm = btn.closest('form.contact');
    }
  },
  true,
);

document.querySelectorAll('form.contact').forEach((form) => {
  validators.set(form, new Validator(Object.assign({}, validatorConfig, { form })));
  $(form)
    .$('.generic-success [data-action="return-form"]')
    .on('click', () => {
      $(form)
        .$('.generic-success')
        .addClass('hidden');
      $(form).removeClass('success');
      const fadeEl = form.querySelector('.should-fade');
      if (fadeEl) fadeEl.inert = false;
      const target =
        form.querySelector('input:not([type="hidden"]):not([disabled]), textarea:not([disabled]), select:not([disabled]), button:not([disabled])') ||
        form;
      if (target === form && !form.hasAttribute('tabindex')) {
        form.setAttribute('tabindex', '-1');
      }
      if (typeof target.focus === 'function') {
        target.focus();
      }
    });
});

function renderContainerRecaptcha(container) {
  const btn = container.querySelector('.g-recaptcha');
  if (
    !btn ||
    btn.dataset.recaptchaWidgetId ||
    container.querySelector('div div') ||
    typeof grecaptcha === 'undefined' ||
    pendingRecaptchaButtons.has(btn)
  ) {
    return;
  }
  const doRender = () => {
    pendingRecaptchaButtons.delete(btn);
    if (
      btn.dataset.recaptchaWidgetId ||
      container.querySelector('div div') ||
      typeof grecaptcha === 'undefined' ||
      typeof grecaptcha.render !== 'function'
    ) {
      return;
    }
    try {
      const wid = grecaptcha.render(btn);
      if (wid !== undefined && wid !== null) {
        btn.dataset.recaptchaWidgetId = String(wid);
      }
      checkReCaptcha();
    } catch (_) {
      // Widget may already be initialized
    }
  };
  pendingRecaptchaButtons.add(btn);
  if (typeof grecaptcha.ready === 'function') {
    grecaptcha.ready(doRender);
  } else {
    doRender();
  }
}

function checkReCaptcha() {
  const containers = Array.from(document.querySelectorAll('.g-recaptcha-container'));
  if (!containers.length) {
    return;
  }
  const hasGlobal = typeof grecaptcha !== 'undefined';
  let allReady = hasGlobal;
  containers.forEach((container) => {
    const form = container.closest('form.contact');
    const captchaErr = form ? form.querySelector('.captcha-error') : null;
    const filler = container.querySelector('.g-recaptcha-filler');
    let widgetReady = hasGlobal && Boolean(container.querySelector('div div'));
    if (hasGlobal && !widgetReady) {
      renderContainerRecaptcha(container);
      widgetReady = Boolean(container.querySelector('div div'));
    }
    const isCustomGated = container.getAttribute('data-consent-custom-gated') === 'true';
    if (widgetReady) {
      container.removeAttribute('data-consent-custom-gated');
      if (captchaErr) captchaErr.classList.add('d-none');
      if (filler) filler.classList.add('d-none');
    } else if (isCustomGated && !hasGlobal) {
      allReady = false;
    } else {
      allReady = false;
      if (!hasGlobal && captchaErr) {
        captchaErr.classList.remove('d-none');
      }
    }
  });
  if (!allReady && recaptchaRetries < MAX_RECAPTCHA_RETRIES) {
    recaptchaRetries += 1;
    setTimeout(checkReCaptcha, 200);
  }
}

document.addEventListener('syna:consent:reveal', (e) => {
  const root = e && e.detail && e.detail.container;
  if (!root || typeof root.querySelectorAll !== 'function') {
    return;
  }
  const containers = root.matches && root.matches('.g-recaptcha-container')
    ? [root]
    : Array.from(root.querySelectorAll('.g-recaptcha-container'));
  if (!containers.length) {
    return;
  }
  containers.forEach((container) => {
    const form = container.closest('form.contact');
    if (form) {
      const validator = validators.get(form);
      if (validator) {
        validator.validateForm(form);
      }
    }
    renderContainerRecaptcha(container);
  });
  recaptchaRetries = 0;
  checkReCaptcha();
});

window.onContactCaptcha = function() {
  let targetForm = activeCaptchaForm;
  activeCaptchaForm = null;
  if (!targetForm) {
    const firstCaptchaBtn = document.querySelector('form.contact .g-recaptcha');
    targetForm = firstCaptchaBtn ? firstCaptchaBtn.closest('form.contact') : null;
  }
  if (!targetForm) {
    return;
  }
  const customEvent = new Event('submit', { bubbles: true, cancelable: true });
  targetForm.dispatchEvent(customEvent);
};

function resolveContactForm(val) {
  if (typeof val !== 'string') {
    return null;
  }
  const trimmed = val.trim();
  if (!trimmed) {
    return null;
  }
  let el = null;
  if (trimmed.startsWith('#') && !/[\s>+~.[(:]/.test(trimmed.slice(1))) {
    el = document.getElementById(trimmed.slice(1));
  } else {
    if (!/[\s>+~.[(:]/.test(trimmed)) {
      el = document.getElementById(trimmed);
    }
    if (!el) {
      try {
        el = document.querySelector(trimmed);
      } catch (_) {
        el = null;
      }
    }
  }
  if (!el) {
    return null;
  }
  return el.tagName === 'FORM' ? el : el.querySelector('form.contact');
}

window.syna.stream.subscribe('contact:update', function(payload) {
  if (!payload || typeof payload !== 'object') {
    return;
  }
  const { name, email, phone, message, id, fragment, target, form } = payload;
  const candidates = [id, fragment, target, form];
  const hasTarget = candidates.some((c) => typeof c === 'string' && c.trim() !== '');
  let formEl = null;
  for (const cand of candidates) {
    formEl = resolveContactForm(cand);
    if (formEl) {
      break;
    }
  }
  if (!formEl) {
    if (hasTarget) {
      return;
    }
    formEl = document.querySelector('form.contact');
  }
  if (!formEl) {
    return;
  }
  const $formEl = $(formEl);
  $formEl.$('.generic-success').addClass('hidden');
  $formEl.$('.generic-error').addClass('d-none');
  $formEl.removeClass('success').removeClass('error');
  const fadeEl = formEl.querySelector('.should-fade');
  if (fadeEl) fadeEl.inert = false;
  const setField = (selector, val) => {
    const el = formEl.querySelector(selector);
    if (el && val !== undefined) {
      el.value = val || '';
    }
    return el;
  };
  const nameEl = setField('input[name=name]', name);
  if (nameEl) {
    nameEl.focus();
  }
  formEl.scrollIntoView({ behavior: 'instant', block: 'center' });
  setField('input[name=email]', email);
  setField('input[name=phone]', phone);
  setField('textarea[name=message]', message);

  const validator = validators.get(formEl);
  if (validator) {
    validator.validateForm(formEl);
  }
});
