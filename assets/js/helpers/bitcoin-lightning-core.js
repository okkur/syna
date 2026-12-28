import { renderQRCodeSVG } from './qrcode';

export function stripLightningPrefix(val) {
  return String(val || '')
    .trim()
    .replace(/^lightning:/i, '');
}

function isAsciiAlnumQR(str) {
  return /^[0-9A-Za-z $%*+\-./:]+$/.test(str);
}

export function renderLightningQR(container, rawPayload, altText) {
  if (!container) return;
  const clean = stripLightningPrefix(rawPayload);
  if (!clean) {
    container.innerHTML = '';
    return;
  }
  const uri = isAsciiAlnumQR(clean)
    ? `LIGHTNING:${clean.toUpperCase()}`
    : `lightning:${clean}`;
  container.innerHTML = renderQRCodeSVG(uri, altText || 'Lightning payment QR code');
}

function resolveInput(targetSel, rootEl) {
  if (!targetSel || typeof targetSel !== 'string') {
    return null;
  }
  const trimmed = targetSel.trim();
  if (!trimmed) {
    return null;
  }
  if (trimmed[0] === '#' && !/[\s>+~.[(:]/.test(trimmed.slice(1))) {
    const el = document.getElementById(trimmed.slice(1));
    return el && rootEl.contains(el) ? el : el;
  }
  try {
    return rootEl.querySelector(trimmed);
  } catch (_) {
    return null;
  }
}

export function bindCopyButtons(rootEl) {
  if (!rootEl) return;
  const copyLabel = rootEl.dataset.i18nCopy || 'Copy';
  const copiedLabel = rootEl.dataset.i18nCopied || 'Copied!';
  rootEl.querySelectorAll('[data-action="copy-ln"]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const targetSel = btn.getAttribute('data-copy-target');
      const input = resolveInput(targetSel, rootEl);
      if (!input) return;
      const value = input.value || '';

      const markCopied = () => {
        btn.textContent = copiedLabel;
        if (btn._copyTimer) {
          clearTimeout(btn._copyTimer);
        }
        btn._copyTimer = setTimeout(() => {
          btn.textContent = copyLabel;
        }, 1500);
      };

      if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
        navigator.clipboard.writeText(value).then(markCopied).catch(() => {
          input.select();
          try {
            document.execCommand('copy');
          } catch (e) {}
          markCopied();
        });
      } else {
        input.select();
        try {
          document.execCommand('copy');
        } catch (e) {}
        markCopied();
      }
    });
  });
}

export function initBolt12Panel(rootEl) {
  if (!rootEl) return;
  const offer = stripLightningPrefix(rootEl.dataset.offer || '');
  if (!offer) return;
  const qrEl = rootEl.querySelector('[data-ln-bolt12-qr]');
  if (qrEl) {
    try {
      renderLightningQR(qrEl, offer, rootEl.dataset.i18nQrAlt);
    } catch (_) {
      qrEl.innerHTML = '';
    }
  }
}
