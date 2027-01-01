import $ from './helpers/jq-helpers';
import ModalTemplate from './templates/modal';

let modalEl = null;
let modal = null;
let dialog = null;
let lastTrigger = null;

const focusableSelector =
  'a[href], area[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

const setImage = (image, alt, element) => {
  if (!element[0]) {
    return;
  }
  if (image) {
    element.removeClass('hidden');
    element[0].src = image;
    element[0].alt = alt || '';
  } else {
    element.addClass('hidden');
    element[0].removeAttribute('src');
    element[0].alt = '';
  }
};

function closeDialog() {
  if (!modalEl || !modalEl.classList.contains('show')) {
    return;
  }
  const trigger = lastTrigger;
  lastTrigger = null;
  if (
    trigger &&
    trigger.isConnected &&
    trigger !== document.body &&
    typeof trigger.focus === 'function'
  ) {
    trigger.focus();
  }
  if (
    modalEl.contains(document.activeElement) &&
    typeof document.activeElement.blur === 'function'
  ) {
    document.activeElement.blur();
  }
  $('body').removeClass('modal-open');
  modal.removeClass('show');
  modalEl.setAttribute('aria-hidden', 'true');
  dialog.$('.modal-body .content').html('');
  dialog.$('.badge-container').html('');
  dialog.$('.icon-container').html('');
}

function ensureModal() {
  if (modalEl) {
    return modalEl;
  }
  const holder = document.createElement('div');
  holder.innerHTML = ModalTemplate;
  modalEl = holder.querySelector('.modal');
  if (!modalEl) {
    return null;
  }
  document.body.appendChild(modalEl);
  modal = $(modalEl);
  dialog = modal.$('.modal-dialog');

  modal.$('[data-dismiss="modal"]').on('click', closeDialog);

  modal.on('click', (e) => {
    if (dialog[0] && !dialog[0].contains(e.target)) {
      closeDialog();
    }
  });

  document.addEventListener('keydown', (e) => {
    if (!modalEl || !modalEl.classList.contains('show')) {
      return;
    }
    if (e.key === 'Escape') {
      closeDialog();
      return;
    }
    if (e.key === 'Tab') {
      const focusables = Array.from(modalEl.querySelectorAll(focusableSelector)).filter(
        (el) => el.offsetParent !== null && !el.closest('.hidden'),
      );
      if (focusables.length === 0) {
        e.preventDefault();
        modalEl.focus();
        return;
      }
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      const active = document.activeElement;
      if (e.shiftKey) {
        if (active === first || !modalEl.contains(active)) {
          e.preventDefault();
          last.focus();
        }
      } else if (active === last || !modalEl.contains(active)) {
        e.preventDefault();
        first.focus();
      }
    }
  });
  return modalEl;
}

(window.syna || (window.syna = {})).showModal = function({
  title,
  subtitle,
  background,
  backgroundAlt,
  image,
  imageAlt,
  icon,
  content,
  labels,
  imageFit = '',
  size = '',
} = {}) {
  if (!ensureModal()) {
    return;
  }
  if (!modalEl.classList.contains('show')) {
    lastTrigger = document.activeElement;
  }
  $('body').addClass('modal-open');
  modal.addClass('show');
  modalEl.setAttribute('aria-hidden', 'false');
  modalEl.scrollTop = 0;
  dialog.$('.title').html(title || '');
  dialog.$('.subtitle').html(subtitle || '');

  setImage(image, imageAlt, dialog.$('.modal-asset-image'));
  setImage(background, backgroundAlt, dialog.$('.modal-background-image'));

  if (!background) {
    setImage(null, '', dialog.$('.modal-asset-image'));
    setImage(image, imageAlt, dialog.$('.modal-background-image'));
  }

  const modalBackground = dialog.$('.modal-background');
  if (!background && image && imageFit === 'contain') {
    modalBackground.addClass('modal-background-contain');
  } else {
    modalBackground.removeClass('modal-background-contain');
  }

  if (labels) {
    dialog.$('.badge-container').removeClass('hidden');
    dialog.$('.badge-container').html(labels || '');
  } else {
    dialog.$('.badge-container').addClass('hidden');
    dialog.$('.badge-container').html('');
  }

  if (icon) {
    dialog.$('.icon-container').removeClass('hidden');
    dialog.$('.icon-container').html(background || image ? icon : icon.replace(/fa-inverse/g, ''));
  } else {
    dialog.$('.icon-container').addClass('hidden');
    dialog.$('.icon-container').html('');
  }

  if (background || image || icon) {
    modalBackground.removeClass('hidden');
  } else {
    modalBackground.addClass('hidden');
  }

  if (content) {
    dialog.$('.modal-body .content').html(content);
    dialog.$('.modal-body .content').removeClass('hidden');
  } else {
    dialog.$('.modal-body .content').addClass('hidden');
    dialog.$('.modal-body .content').html('');
  }
  dialog.removeClass('md').removeClass('lg');
  if (size) {
    dialog.addClass(size);
  }
  const closeBtn = modalEl.querySelector('[data-dismiss="modal"]');
  if (closeBtn && typeof closeBtn.focus === 'function') {
    void modalEl.offsetHeight;
    closeBtn.focus({ preventScroll: true });
    if (document.activeElement !== closeBtn) {
      window.requestAnimationFrame(() => {
        if (modalEl.classList.contains('show')) {
          closeBtn.focus({ preventScroll: true });
        }
      });
    }
  }
};
