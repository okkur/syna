import $ from './helpers/jq-helpers';
import ModalTemplate from './templates/modal';

const holder = document.createElement('div');
holder.innerHTML = ModalTemplate;
const modalEl = holder.querySelector('.modal');
if (modalEl) {
  document.body.appendChild(modalEl);
}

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

if (modalEl) {
  const modal = $(modalEl);
  const dialog = modal.$('.modal-dialog');
  let lastTrigger = null;

  function closeDialog() {
    if (!modalEl.classList.contains('show')) {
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
  }

  modal.$('[data-dismiss="modal"]').on('click', closeDialog);

  modal.on('click', (e) => {
    if (dialog[0] && !dialog[0].contains(e.target)) {
      closeDialog();
    }
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && modalEl.classList.contains('show')) {
      closeDialog();
    }
  });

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
    size = '',
  } = {}) {
    lastTrigger = document.activeElement;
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

    if (labels) {
      dialog.$('.badge-container').removeClass('hidden');
      dialog.$('.badge-container').html(labels || '');
    } else {
      dialog.$('.badge-container').addClass('hidden');
    }

    if (icon) {
      dialog.$('.icon-container').removeClass('hidden');
      dialog.$('.icon-container').html(icon.replace(/fa-inverse/g, ''));
    } else {
      dialog.$('.icon-container').addClass('hidden');
    }

    if (content) {
      dialog.$('.modal-body .content').html(content);
      dialog.$('.modal-body .content').removeClass('hidden');
    } else {
      dialog.$('.modal-body .content').addClass('hidden');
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
}
