const DEFAULT_OPTIONS = {
  errors: {
    email: 'Invalid email',
    default: 'Invalid value',
  },
  regexes: {
    email: /^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$/,
  },
};

const boundForms = new WeakSet();

export default class Validator {
  constructor({
    regexes = {},
    errors = {},
    onFormValidate,
    onError,
    onSuccess,
    errorTemplate = '',
    form,
  } = {}) {
    this.regexes = { ...DEFAULT_OPTIONS.regexes, ...regexes };
    this.errors = { ...DEFAULT_OPTIONS.errors, ...errors };
    this.onFormValidate = onFormValidate || (() => {});
    this.onError = onError;
    this.onSuccess = onSuccess;
    this.errorTemplate = errorTemplate;
    if (form) this.init(form);
  }

  init(form) {
    let fields;
    try {
      fields = form.querySelectorAll('[data-validation]');
    } catch {
      throw new Error(
        'Finding inputs in the form failed. Are you sure "form" is an HTML element?',
      );
    }

    if (!boundForms.has(form)) {
      form.addEventListener('submit', this._handleSubmit(form));
      boundForms.add(form);
    }

    fields.forEach((field) => {
      field.setAttribute('data-validation-valid', this._validateInput(field));
      const validate = () => this._validateField(field, form);
      ['input', 'focus', 'blur', 'change'].forEach((evt) =>
        field.addEventListener(evt, validate),
      );
    });

    const isFormValid = this._isFormValid(form);
    form.setAttribute('data-validation-valid', isFormValid);
    this.onFormValidate(isFormValid, form);
  }

  _handleSubmit(form) {
    return (e) => {
      this.validateForm(form);
      if (form.getAttribute('data-validation-valid') === 'false') {
        e.preventDefault();
        e.stopPropagation();
        this.onError?.(e, form);
        return false;
      }
      this.onSuccess?.(e, form);
    };
  }

  _isFormValid(form) {
    return !Array.from(form.querySelectorAll('[data-validation]')).some(
      (field) => field.getAttribute('data-validation-valid') === 'false',
    );
  }

  _validateField(field, form) {
    const isFieldValid = this._validateInput(field);
    field.setAttribute('data-validation-valid', isFieldValid);
    const isFormValid = isFieldValid ? this._isFormValid(form) : false;
    form.setAttribute('data-validation-valid', isFormValid);
    field.classList.toggle('valid', isFieldValid);
    field.classList.toggle('error', !isFieldValid);
    if (isFieldValid) {
      field.removeAttribute('aria-invalid');
    } else {
      field.setAttribute('aria-invalid', 'true');
    }

    const errorContainer =
      field.closest('div')?.querySelector('[data-error]') ||
      field.closest('.input-group')?.parentElement?.querySelector('[data-error]');
    if (errorContainer) {
      if (isFieldValid) {
        errorContainer.innerHTML = '';
        errorContainer.classList.remove('has-error');
      } else {
        const msg =
          field.getAttribute('data-validation-error-msg') ||
          this.errors[field.getAttribute('data-validation')] ||
          this.errors.default;
        const tpl = this.errorTemplate || '%s';
        const marker = '__SYNA_ERR__';
        const wrapper = document.createElement('div');
        wrapper.innerHTML = tpl.replace('%s', marker);
        const walker = document.createTreeWalker(wrapper, NodeFilter.SHOW_TEXT);
        let node;
        while ((node = walker.nextNode())) {
          if (node.nodeValue && node.nodeValue.includes(marker)) {
            node.nodeValue = node.nodeValue.replace(marker, () => msg);
          }
        }
        errorContainer.innerHTML = '';
        while (wrapper.firstChild) {
          errorContainer.appendChild(wrapper.firstChild);
        }
        errorContainer.classList.add('has-error');
      }
    }

    this.onFormValidate(isFormValid, form);
  }

  validateForm(form) {
    form.querySelectorAll('[data-validation]').forEach((field) => {
      const isFieldValid = this._validateInput(field);
      field.setAttribute('data-validation-valid', isFieldValid);
      field.classList.toggle('valid', isFieldValid);
      field.classList.toggle('error', !isFieldValid);
      const errorContainer =
        field.closest('div')?.querySelector('[data-error]') ||
        field.closest('.input-group')?.parentElement?.querySelector('[data-error]');
      if (isFieldValid) {
        field.removeAttribute('aria-invalid');
        if (errorContainer) {
          errorContainer.innerHTML = '';
          errorContainer.classList.remove('has-error');
        }
      } else {
        field.setAttribute('aria-invalid', 'true');
        if (errorContainer) {
          const msg =
            field.getAttribute('data-validation-error-msg') ||
            this.errors[field.getAttribute('data-validation')] ||
            this.errors.default;
          const tpl = this.errorTemplate || '%s';
          const marker = '__SYNA_ERR__';
          const wrapper = document.createElement('div');
          wrapper.innerHTML = tpl.replace('%s', marker);
          const walker = document.createTreeWalker(wrapper, NodeFilter.SHOW_TEXT);
          let node;
          while ((node = walker.nextNode())) {
            if (node.nodeValue && node.nodeValue.includes(marker)) {
              node.nodeValue = node.nodeValue.replace(marker, () => msg);
            }
          }
          errorContainer.innerHTML = '';
          while (wrapper.firstChild) {
            errorContainer.appendChild(wrapper.firstChild);
          }
          errorContainer.classList.add('has-error');
        }
      }
    });
    const isFormValid = this._isFormValid(form);
    form.setAttribute('data-validation-valid', isFormValid);
    this.onFormValidate(isFormValid, form);
    return isFormValid;
  }

  _validateInput(field) {
    if (field.disabled || field.closest('.hidden, .d-none')) {
      return true;
    }
    const validation = field.getAttribute('data-validation');
    if (!validation) return field.checkValidity();
    if (validation === 'regex') {
      const pattern = field.getAttribute('data-validation-regex');
      if (!pattern) return field.checkValidity();
      try {
        return new RegExp(pattern).test(field.value);
      } catch (_) {
        return false;
      }
    }
    if (!this.regexes[validation]) {
      return field.checkValidity();
    }
    return new RegExp(this.regexes[validation]).test(field.value);
  }
}
