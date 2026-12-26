import $ from './helpers/jq-helpers';
import Validator from './helpers/form-validator';

let activeCaptchaForm = null;
const validators = new WeakMap();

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
      btn.disabled = !isFormValid;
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
    const $form = $(form);
    const action = $form.attr('action');
    const genericSuccess = $form.$('.generic-success');
    const genericError = $form.$('.generic-error');
    genericSuccess.addClass('hidden');
    genericError.addClass('d-none');
    $form.removeClass('error').removeClass('success');

    const serializedForm = $form.serialize();
    if (
      form.querySelector('.g-recaptcha') &&
      typeof grecaptcha !== 'undefined' &&
      grecaptcha.getResponse() === ''
    ) {
      activeCaptchaForm = form;
      grecaptcha.execute();
      return false;
    }

    $form
      .$('button.submit-btn')
      .attr('disabled', true)
      .addClass('disabled');
    $.post(action, serializedForm, {
      contentType: 'application/x-www-form-urlencoded',
    })
      .then(() => {
        genericSuccess.removeClass('hidden');
        $form.addClass('success');
        $form
          .$('button.submit-btn')
          .removeAttr('disabled')
          .removeClass('disabled');
      })
      .catch(() => {
        genericError.removeClass('d-none');
        $form.addClass('error');
        $form
          .$('button.submit-btn')
          .removeAttr('disabled')
          .removeClass('disabled');
      });

    return false;
  },
};

document.querySelectorAll('form.contact').forEach((form) => {
  validators.set(form, new Validator(Object.assign({}, validatorConfig, { form })));
  $(form)
    .$('.generic-success [data-action="return-form"]')
    .on('click', () => {
      $(form)
        .$('.generic-success')
        .addClass('hidden');
      $(form).removeClass('success');
    });
});

function checkReCaptcha() {
  if (!document.querySelector('.g-recaptcha-container')) {
    return;
  }
  if (typeof grecaptcha === 'undefined') {
    $('.captcha-error').removeClass('d-none');
    setTimeout(checkReCaptcha, 200);
  } else if (document.querySelector('.g-recaptcha-container div div')) {
    $('.captcha-error').addClass('d-none');
    $('.g-recaptcha-filler').addClass('d-none');
  } else {
    setTimeout(checkReCaptcha, 200);
  }
}

window.onContactCaptcha = function() {
  const targetForm = activeCaptchaForm || document.querySelector('form.contact');
  activeCaptchaForm = null;
  if (!targetForm) {
    return;
  }
  const customEvent = new Event('submit', { bubbles: true, cancelable: true });
  targetForm.dispatchEvent(customEvent);
};

window.syna.stream.subscribe('contact:update', function(payload) {
  if (!payload || typeof payload !== 'object') {
    return;
  }
  const { name, email, phone, message } = payload;
  const formEl = document.querySelector('form.contact');
  if (!formEl) {
    return;
  }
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
