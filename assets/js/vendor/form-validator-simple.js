(function (global, factory) {
  typeof exports === 'object' && typeof module !== 'undefined' ? module.exports = factory() :
  typeof define === 'function' && define.amd ? define(factory) :
  (global.Alpha = factory());
}(this, (function () { 'use strict';

  var _extends = Object.assign || function (target) { for (var i = 1; i < arguments.length; i++) { var source = arguments[i]; for (var key in source) { if (Object.prototype.hasOwnProperty.call(source, key)) { target[key] = source[key]; } } } return target; };

  function _classCallCheck(instance, Constructor) { if (!(instance instanceof Constructor)) { throw new TypeError("Cannot call a class as a function"); } }

  var options = {
    errors: {
      email: 'Invalid email',
      default: 'Invalid value'
    },
    regexes: {
      email: /^([A-Za-z0-9_\-\.])+\@([A-Za-z0-9_\-\.])+\.([A-Za-z]{2,4})$/
    }
  };

  var Validator = function () {
    function Validator() {
      var _ref = arguments.length > 0 && arguments[0] !== undefined ? arguments[0] : {},
          _ref$regexes = _ref.regexes,
          regexes = _ref$regexes === undefined ? {} : _ref$regexes,
          _ref$errors = _ref.errors,
          errors = _ref$errors === undefined ? {} : _ref$errors,
          onFormValidate = _ref.onFormValidate,
          onError = _ref.onError,
          onSuccess = _ref.onSuccess,
          _ref$errorTemplate = _ref.errorTemplate,
          errorTemplate = _ref$errorTemplate === undefined ? '' : _ref$errorTemplate,
          form = _ref.form;

      _classCallCheck(this, Validator);

      this.regexes = _extends({}, options.regexes, regexes);
      this.errors = _extends({}, options.errors, errors);
      this.onError = onError;
      this.onSuccess = onSuccess;
      this.errorTemplate = errorTemplate;

      this._fieldTimers = {};

      if (onFormValidate) {
        this._onFormValidate = this._onFormValidate(onFormValidate);
      } else {
        this._onFormValidate = function () {};
      }

      if (form) {
        this.init(form);
      }

      this._validate = this._validate.bind(this);
      this.init = this.init.bind(this);
    }

    Validator.prototype.init = function init(form) {
      var _this = this;

      var fields = {};

      try {
        fields = form.querySelectorAll('[data-validation]');
      } catch (err) {
        throw new Error('Finding inputs in the form failed. Are you sure "form" is an HTML element?');
      }

      if (fields.length > 0) {
        form.onsubmit = this._handleSubmit(form);
      }

      fields.forEach(function (field) {
        field.setAttribute('data-validation-valid', _this._validateInput(field));

        var id = Math.random();
        field.addEventListener('input', _this._validate(field));
        field.addEventListener('focus', function () {
          _this._fieldTimers[id] = setInterval(_this._validate(field), 200);
        });
        field.addEventListener('blur', function () {
          clearInterval(_this._fieldTimers[id]);
          _this._fieldTimers[id] = null;
        });
      });

      var isFormValid = this._isFormValid(form);
      this._onFormValidate(isFormValid, form);
      form.setAttribute('data-validation-valid', isFormValid);
    };

    Validator.prototype._handleSubmit = function _handleSubmit(form) {
      var _this2 = this;

      return function (e) {
        if (form.getAttribute('data-validation-valid') === 'false') {
          e.preventDefault();
          e.stopPropagation();

          if (_this2.onError) {
            _this2.onError(e, form);
          }

          return false;
        } else if (_this2.onSuccess) {
          _this2.onSuccess(e, form);
        }
      };
    };

    Validator.prototype._isFormValid = function _isFormValid(form) {
      return !Array.from(form.querySelectorAll('[data-validation]')).some(function (field) {
        return field.getAttribute('data-validation-valid') === 'false';
      });
    };

    Validator.prototype._onFormValidate = function _onFormValidate(callback) {
      return function (validity, form) {
        callback(validity, form);
      };
    };

    Validator.prototype._validate = function _validate(field) {
      var _this3 = this;

      return function () {
        var form = field.closest('form');
        var errorContainer = field.closest('div').querySelector('[data-error]');
        var isFieldValid = _this3._validateInput(field);
        var isFormValid = isFieldValid ? _this3._isFormValid(form) : false;
        field.setAttribute('data-validation-valid', isFieldValid);

        if (isFieldValid) {
          form.setAttribute('data-validation-valid', isFormValid);
          field.classList.remove('error');
          field.classList.add('valid');
          _this3._hideError(field, errorContainer);
        } else {
          form.setAttribute('data-validation-valid', false);
          field.classList.add('error');
          field.classList.remove('valid');
          _this3._displayError(field, errorContainer);
        }

        _this3._onFormValidate(isFormValid, form);
      };
    };

    Validator.prototype._displayError = function _displayError(field, errorContainer) {
      if (errorContainer) {
        var errorMsg = field.getAttribute('data-validation-error-msg');
        errorContainer.innerHTML = this._formatError(errorMsg || this.errors[field.getAttribute('data-validation')] || this.errors.default);
        errorContainer.classList.add('has-error');
      }
    };

    Validator.prototype._hideError = function _hideError(field, errorContainer) {
      if (errorContainer) {
        errorContainer.innerHTML = '';
        errorContainer.classList.remove('has-error');
      }
    };

    Validator.prototype._validateInput = function _validateInput(field) {
      var value = field.value;
      var validation = field.getAttribute('data-validation');
      var regex = field.getAttribute('data-validation-regex');
      var required = field.required;

      switch (validation) {
        case '':
          return required ? !!value : true;

        case 'regex':
          return new RegExp(regex).test(value);

        default:
          return new RegExp(this.regexes[validation]).test(value);
      }
    };

    Validator.prototype._formatError = function _formatError(string) {
      return this.errorTemplate.replace('%s', string);
    };

    return Validator;
  }();

  return Validator;

})));
