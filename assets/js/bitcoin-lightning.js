import {
  bindCopyButtons,
  initBolt12Panel,
  renderLightningQR,
  stripLightningPrefix,
} from './helpers/bitcoin-lightning-core';

const BECH32_CHARSET = 'qpzry9x8gf2tvdw0s3jn54khce6mua7l';
const BECH32_GEN = [0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3];

function bech32Polymod(values) {
  let chk = 1;
  for (let i = 0; i < values.length; i++) {
    const top = chk >>> 25;
    chk = ((chk & 0x1ffffff) << 5) ^ values[i];
    for (let bit = 0; bit < 5; bit++) {
      if ((top >>> bit) & 1) {
        chk ^= BECH32_GEN[bit];
      }
    }
  }
  return chk;
}

function bech32HrpExpand(hrp) {
  const ret = [];
  for (let i = 0; i < hrp.length; i++) {
    ret.push(hrp.charCodeAt(i) >>> 5);
  }
  ret.push(0);
  for (let i = 0; i < hrp.length; i++) {
    ret.push(hrp.charCodeAt(i) & 31);
  }
  return ret;
}

function convertBits(data, fromBits, toBits, pad) {
  let acc = 0;
  let bits = 0;
  const ret = [];
  const maxv = (1 << toBits) - 1;
  for (let i = 0; i < data.length; i++) {
    const value = data[i];
    if (value < 0 || value >> fromBits !== 0) {
      return null;
    }
    acc = (acc << fromBits) | value;
    bits += fromBits;
    while (bits >= toBits) {
      bits -= toBits;
      ret.push((acc >> bits) & maxv);
    }
  }
  if (pad) {
    if (bits > 0) {
      ret.push((acc << (toBits - bits)) & maxv);
    }
  } else if (bits >= fromBits || ((acc << (toBits - bits)) & maxv)) {
    return null;
  }
  return ret;
}

function isLocalOrOnionHost(host) {
  const clean = String(host || '').toLowerCase();
  return (
    clean === 'localhost' ||
    clean.startsWith('localhost:') ||
    clean === '127.0.0.1' ||
    clean.startsWith('127.0.0.1:') ||
    clean === '[::1]' ||
    clean.startsWith('[::1]:') ||
    /\.onion(?::\d+)?$/.test(clean)
  );
}

export function decodeLnurl(rawInput) {
  const clean = stripLightningPrefix(rawInput);
  if (!clean) {
    throw new Error('Empty LNURL');
  }
  if (/^lnurlp:\/\//i.test(clean)) {
    const rest = clean.slice('lnurlp://'.length);
    const host = rest.split('/')[0];
    const scheme = isLocalOrOnionHost(host) ? 'http' : 'https';
    return `${scheme}://${rest}`;
  }
  if (/^https?:\/\//i.test(clean)) {
    return clean;
  }

  const hasLower = /[a-z]/.test(clean);
  const hasUpper = /[A-Z]/.test(clean);
  if (hasLower && hasUpper) {
    throw new Error('Mixed-case Bech32 LNURL');
  }
  const lower = clean.toLowerCase();
  const pos = lower.lastIndexOf('1');
  if (pos < 1 || pos + 7 > lower.length) {
    throw new Error('Invalid Bech32 LNURL');
  }
  const hrp = lower.slice(0, pos);
  if (hrp !== 'lnurl') {
    throw new Error('Unexpected LNURL HRP');
  }
  const data = [];
  for (let i = pos + 1; i < lower.length; i++) {
    const idx = BECH32_CHARSET.indexOf(lower[i]);
    if (idx === -1) {
      throw new Error('Invalid Bech32 character');
    }
    data.push(idx);
  }
  if (bech32Polymod(bech32HrpExpand(hrp).concat(data)) !== 1) {
    throw new Error('Invalid LNURL checksum');
  }
  const words = data.slice(0, data.length - 6);
  const bytes = convertBits(words, 5, 8, false);
  if (!bytes) {
    throw new Error('Invalid LNURL bit conversion');
  }
  const url = new TextDecoder().decode(new Uint8Array(bytes));
  if (!/^https?:\/\//i.test(url)) {
    throw new Error('Decoded LNURL is not HTTP(S)');
  }
  return url;
}

export function resolveLightningAddress(address) {
  const clean = stripLightningPrefix(address);
  const match = /^([^@\s]+)@([^@\s]+)$/.exec(clean);
  if (!match) {
    throw new Error('Invalid Lightning Address');
  }
  const [, user, host] = match;
  const scheme = isLocalOrOnionHost(host) ? 'http' : 'https';
  return `${scheme}://${host}/.well-known/lnurlp/${encodeURIComponent(user)}`;
}

function parseNormalizedNumber(token) {
  if (typeof token !== 'string') {
    return NaN;
  }
  const clean = token.trim();
  if (!clean || clean.startsWith('-')) {
    return NaN;
  }
  const unsigned = clean.startsWith('+') ? clean.slice(1) : clean;
  if (!unsigned) {
    return NaN;
  }
  const hasComma = unsigned.includes(',');
  const hasDot = unsigned.includes('.');
  let normalized = null;
  if (hasComma && hasDot) {
    if (/^[1-9]\d{0,2}(?:,\d{3})+\.\d+$/.test(unsigned)) {
      normalized = unsigned.replace(/,/g, '');
    } else if (/^[1-9]\d{0,2}(?:\.\d{3})+,\d+$/.test(unsigned)) {
      normalized = unsigned.replace(/\./g, '').replace(',', '.');
    } else {
      return NaN;
    }
  } else if (hasComma) {
    if (/^[1-9]\d{0,2}(?:,\d{3})+$/.test(unsigned)) {
      normalized = unsigned.replace(/,/g, '');
    } else if (/^\d+,\d+$/.test(unsigned)) {
      normalized = unsigned.replace(',', '.');
    } else {
      return NaN;
    }
  } else if (/^\d+(?:\.\d+)?$/.test(unsigned)) {
    normalized = unsigned;
  } else {
    return NaN;
  }
  const num = Number(normalized);
  return Number.isFinite(num) ? num : NaN;
}

function extractUnitAnchored(raw, unitSuffixRe, unitPrefixRe) {
  if (unitPrefixRe) {
    const pm = unitPrefixRe.exec(raw);
    if (pm && pm[1]) {
      return pm[1];
    }
  }
  if (unitSuffixRe) {
    const sm = unitSuffixRe.exec(raw);
    if (sm && sm[1]) {
      return sm[1];
    }
  }
  return null;
}

function extractSingleNumber(raw) {
  const matches = raw.match(/[+-]?\d[\d.,]*/g);
  if (!matches || matches.length !== 1) {
    return null;
  }
  return matches[0];
}

export function parseIncomingAmount(price, currency, satsLabel) {
  const unit = satsLabel || 'sats';
  const cur = String(currency || '').trim().toUpperCase();
  const raw = String(price || '').trim();
  const hasFiatSymbol = /[$€£¥₹₩₽₺₦₱₫₴]/.test(raw);
  const hasFiatCode = /\b(USD|EUR|GBP|CHF|CAD|AUD|NZD|JPY|CNY|INR|KRW|RUB|TRY|BRL|MXN|PLN|SEK|NOK|DKK|HKD|SGD|ZAR|NGN|PHP|VND|UAH)\b/i.test(raw);
  const hasFiat = hasFiatSymbol || hasFiatCode;
  const hasBtcText = /\bbtc\b/i.test(raw);
  const hasBtcSymbol = /\u20bf/.test(raw);
  const hasSatText = /\bsats?\b/i.test(raw);

  if (cur === 'BTC' || (!cur && (hasBtcText || hasBtcSymbol) && !hasSatText)) {
    const anchored = extractUnitAnchored(
      raw,
      /([+-]?\d[\d.,]*)\s*btc\b/i,
      /\u20bf\s*([+-]?\d[\d.,]*)/,
    );
    const token = anchored !== null ? anchored : (cur === 'BTC' || !hasFiat ? extractSingleNumber(raw) : null);
    if (token !== null) {
      const num = parseNormalizedNumber(token);
      if (Number.isFinite(num) && num > 0) {
        const converted = Math.round(num * 100000000);
        return { ok: true, sats: converted, label: `${converted} ${unit}` };
      }
      return { ok: false, fiat: false };
    }
    return { ok: false, fiat: hasFiat };
  }

  if (cur === 'SAT' || cur === 'SATS' || (!cur && (!hasFiat || hasSatText))) {
    const anchored = extractUnitAnchored(raw, /([+-]?\d[\d.,]*)\s*sats?\b/i, null);
    const token = anchored !== null ? anchored : (cur === 'SAT' || cur === 'SATS' || !hasFiat ? extractSingleNumber(raw) : null);
    if (token !== null) {
      const num = parseNormalizedNumber(token);
      if (Number.isFinite(num) && num > 0 && Number.isInteger(num)) {
        return { ok: true, sats: num, label: `${num} ${unit}` };
      }
      return { ok: false, fiat: false };
    }
    return { ok: false, fiat: hasFiat };
  }

  return { ok: false, fiat: true };
}

const instances = [];

function initInstance(rootEl) {
  initBolt12Panel(rootEl);
  bindCopyButtons(rootEl);

  const fragName = rootEl.dataset.fragmentName || rootEl.id;
  const address = (rootEl.dataset.address || '').trim();
  const lnurl = (rootEl.dataset.lnurl || '').trim();
  const offer = (rootEl.dataset.offer || '').trim();
  const hasDynamic = Boolean(address || lnurl);

  if (!hasDynamic) {
    if (window.syna && window.syna.api) {
      window.syna.api.register('bitcoin-lightning', `bitcoin-lightning-${fragName}`, {
        id: fragName,
        mode: 'bolt12',
        offer,
      });
    }
    return;
  }

  const tabs = Array.from(rootEl.querySelectorAll('[data-ln-tab]'));
  const panels = Array.from(rootEl.querySelectorAll('[data-ln-panel]'));
  const form = rootEl.querySelector('form.bitcoin-lightning__form');
  const productWrap = rootEl.querySelector('[data-render="product"]');
  const productNameEl = rootEl.querySelector('[data-render="product-name"]');
  const priceDisplayEl = rootEl.querySelector('[data-render="price"]');
  const priceValueEl = rootEl.querySelector('[data-render="price-value"]');
  const amountRow = rootEl.querySelector('[data-ln-amount-row]');
  const customWrap = rootEl.querySelector('[data-ln-custom-wrap]');
  const customInput = rootEl.querySelector('input[name="custom_sats"]');
  const customErrorEl = rootEl.querySelector('[data-ln-custom-error]');
  const customFlagInput = rootEl.querySelector('input[name="custom_value"]');
  const toggleCustomBtn = rootEl.querySelector('[data-action="toggle-price-change"]');
  const commentInput = rootEl.querySelector('input[name="comment"]');
  const fiatNoticeEl = rootEl.querySelector('[data-ln-fiat-notice]');
  const errorEl = rootEl.querySelector('[data-ln-error]');
  const defaultErrorHtml = errorEl ? errorEl.innerHTML : '';
  const submitBtn = form ? form.querySelector('button.submit-btn') : null;
  const invoiceBox = rootEl.querySelector('[data-ln-invoice]');
  const qrBox = rootEl.querySelector('[data-ln-qr]');
  const invoiceInput = rootEl.querySelector('[data-ln-invoice-text]');
  const walletLink = rootEl.querySelector('[data-ln-wallet-link]');
  const weblnBtn = rootEl.querySelector('[data-action="pay-webln"]');
  const verifyStatusEl = rootEl.querySelector('[data-ln-verify-status]');
  const successBox = rootEl.querySelector('[data-ln-success]');
  const successActionEl = rootEl.querySelector('[data-ln-success-action]');
  const returnBtn = rootEl.querySelector('[data-action="return-form"]');

  let verifyTimer = null;
  let verifyRunId = 0;
  let invoiceRunId = 0;
  let inFlight = false;
  let cachedMetaUrl = null;
  let cachedMeta = null;
  let currentPr = '';
  let currentSuccessAction = null;
  let dynamicPriceOverride = null;
  let customTouched = false;
  let isCustomMode = customFlagInput ? customFlagInput.value === 'true' : false;

  const stopVerify = () => {
    verifyRunId++;
    if (verifyTimer) {
      clearTimeout(verifyTimer);
      verifyTimer = null;
    }
    if (verifyStatusEl) {
      verifyStatusEl.classList.add('d-none');
    }
  };

  const clearError = () => {
    if (!errorEl) return;
    errorEl.classList.add('d-none');
    errorEl.innerHTML = defaultErrorHtml;
  };

  const showError = (msg) => {
    if (!errorEl) return;
    if (msg) {
      errorEl.textContent = msg;
    } else {
      errorEl.innerHTML = defaultErrorHtml;
    }
    errorEl.classList.remove('d-none');
  };

  const clearInvoice = () => {
    invoiceRunId++;
    inFlight = false;
    stopVerify();
    currentPr = '';
    currentSuccessAction = null;
    if (invoiceBox) invoiceBox.classList.add('d-none');
    if (qrBox) qrBox.innerHTML = '';
    if (invoiceInput) invoiceInput.value = '';
    if (walletLink) walletLink.removeAttribute('href');
    if (weblnBtn) weblnBtn.classList.add('d-none');
    if (submitBtn) {
      submitBtn.classList.remove('disabled');
      validateAmount();
    }
  };

  const showSuccess = (successAction) => {
    stopVerify();
    clearError();
    if (invoiceBox) invoiceBox.classList.add('d-none');
    if (successActionEl) {
      if (successAction && successAction.tag === 'message' && successAction.message) {
        successActionEl.textContent = successAction.message;
        successActionEl.classList.remove('d-none');
      } else {
        successActionEl.textContent = '';
        successActionEl.classList.add('d-none');
      }
    }
    if (successBox) successBox.classList.remove('d-none');
    if (form) form.classList.add('success');
  };

  const switchTab = (targetName, focusTab = false) => {
    if (tabs.length === 0) return;
    tabs.forEach((tab) => {
      const isMatch = tab.dataset.lnTab === targetName;
      tab.setAttribute('aria-selected', isMatch ? 'true' : 'false');
      tab.setAttribute('tabindex', isMatch ? '0' : '-1');
      tab.classList.toggle('btn-primary', isMatch);
      tab.classList.toggle('btn-secondary', !isMatch);
      if (isMatch && focusTab) {
        tab.focus();
      }
    });
    panels.forEach((panel) => {
      panel.classList.toggle('d-none', panel.dataset.lnPanel !== targetName);
    });
  };

  tabs.forEach((tab, idx) => {
    tab.addEventListener('click', () => switchTab(tab.dataset.lnTab));
    tab.addEventListener('keydown', (e) => {
      if (tabs.length < 2) return;
      let nextIdx = -1;
      if (e.key === 'ArrowRight') nextIdx = (idx + 1) % tabs.length;
      else if (e.key === 'ArrowLeft') nextIdx = (idx - 1 + tabs.length) % tabs.length;
      else if (e.key === 'Home') nextIdx = 0;
      else if (e.key === 'End') nextIdx = tabs.length - 1;
      if (nextIdx >= 0) {
        e.preventDefault();
        switchTab(tabs[nextIdx].dataset.lnTab, true);
      }
    });
  });

  const getSelectedRadio = () => {
    if (!form) return null;
    return form.querySelector('input[name="price_text"]:checked');
  };

  const getCustomSats = () => {
    if (!customInput) return NaN;
    const raw = String(customInput.value || '').trim();
    if (!/^\d+$/.test(raw)) return NaN;
    return parseInt(raw, 10);
  };

  const validateAmount = () => {
    if (!submitBtn) return true;
    if (isCustomMode && customInput) {
      const sats = getCustomSats();
      const min = parseInt(customInput.getAttribute('min') || '1', 10);
      const maxAttr = customInput.getAttribute('max');
      const max = maxAttr ? parseInt(maxAttr, 10) : 0;
      const valid =
        Number.isFinite(sats) &&
        sats >= (Number.isFinite(min) ? min : 1) &&
        (max <= 0 || sats <= max);
      const showErr = !valid && customTouched;
      customInput.classList.toggle('is-invalid', showErr);
      customInput.classList.toggle('error', showErr);
      if (customErrorEl) {
        customErrorEl.textContent = showErr ? rootEl.dataset.i18nAmountError || 'Invalid amount' : '';
        customErrorEl.style.display = showErr ? 'block' : 'none';
      }
      submitBtn.disabled = !valid;
      if (priceValueEl) {
        priceValueEl.textContent = valid ? `${sats} ${rootEl.dataset.i18nSats || 'sats'}` : '';
      }
      return valid;
    }

    if (customInput) {
      customInput.classList.remove('is-invalid', 'error');
    }
    if (customErrorEl) {
      customErrorEl.textContent = '';
      customErrorEl.style.display = 'none';
    }
    const sats = getActiveSats();
    let valid = Number.isFinite(sats) && sats > 0;
    if (valid && dynamicPriceOverride !== null && customInput) {
      const min = parseInt(customInput.getAttribute('min') || '1', 10);
      const maxAttr = customInput.getAttribute('max');
      const max = maxAttr ? parseInt(maxAttr, 10) : 0;
      const effectiveMin = Number.isFinite(min) ? min : 1;
      valid = sats >= effectiveMin && (max <= 0 || sats <= max);
      if (customErrorEl) {
        customErrorEl.textContent = valid ? '' : rootEl.dataset.i18nAmountError || 'Invalid amount';
        customErrorEl.style.display = valid ? 'none' : 'block';
      }
      if (!valid) {
        customInput.classList.add('is-invalid', 'error');
      }
    }
    submitBtn.disabled = !valid;
    return valid;
  };

  const getActiveSats = () => {
    if (isCustomMode && customInput) {
      return getCustomSats();
    }
    if (dynamicPriceOverride !== null) {
      return dynamicPriceOverride;
    }
    const radio = getSelectedRadio();
    if (radio) {
      return parseInt(radio.dataset.sats || '0', 10);
    }
    return NaN;
  };

  const setCustomMode = (enableCustom) => {
    isCustomMode = Boolean(enableCustom);
    if (customFlagInput) {
      customFlagInput.value = isCustomMode ? 'true' : 'false';
    }
    if (priceDisplayEl) {
      priceDisplayEl.classList.toggle('d-none', isCustomMode);
    }
    if (customWrap) {
      customWrap.classList.toggle('d-none', !isCustomMode);
    }
    if (!isCustomMode) {
      const checked = getSelectedRadio();
      if (priceValueEl && checked) {
        priceValueEl.textContent = checked.value;
      }
    }
    validateAmount();
  };

  const radios = form ? Array.from(form.querySelectorAll('input[name="price_text"]')) : [];
  if (radios.length > 0) {
    radios[0].checked = true;
    radios[0].setAttribute('checked', 'true');
    if (radios[0].parentElement) {
      radios[0].parentElement.classList.add('active');
    }
    if (priceValueEl && !isCustomMode) {
      priceValueEl.textContent = radios[0].value;
    }
  }

  if (form) {
    form.addEventListener('change', (e) => {
      if (e.target && e.target.name === 'price_text') {
        dynamicPriceOverride = null;
        radios.forEach((r) => {
          if (r.parentElement) {
            r.parentElement.classList.toggle('active', r.checked);
          }
        });
        if (priceValueEl) {
          priceValueEl.textContent = e.target.value;
        }
        if (fiatNoticeEl) fiatNoticeEl.classList.add('d-none');
        clearInvoice();
        clearError();
        validateAmount();
      }
    });
  }

  if (customInput) {
    customInput.addEventListener('input', () => {
      customTouched = true;
      dynamicPriceOverride = null;
      if (fiatNoticeEl) fiatNoticeEl.classList.add('d-none');
      clearInvoice();
      clearError();
      validateAmount();
    });
  }

  if (toggleCustomBtn) {
    toggleCustomBtn.addEventListener('click', () => {
      clearInvoice();
      clearError();
      setCustomMode(!isCustomMode);
    });
  }

  validateAmount();

  const resolveEndpoint = () => {
    if (address) return resolveLightningAddress(address);
    return decodeLnurl(lnurl);
  };

  const startVerifyPoll = (verifyUrl) => {
    if (!verifyUrl) return;
    stopVerify();
    const runId = verifyRunId;
    if (verifyStatusEl) {
      verifyStatusEl.classList.remove('d-none');
    }
    let validVerifyUrl = '';
    try {
      const u = new URL(verifyUrl);
      if (u.protocol === 'https:' || u.protocol === 'http:') {
        validVerifyUrl = u.toString();
      }
    } catch (_) {
      validVerifyUrl = '';
    }
    if (!validVerifyUrl) {
      return;
    }
    let attempts = 0;
    const poll = async () => {
      if (runId !== verifyRunId) {
        return;
      }
      if (attempts >= 60) {
        stopVerify();
        return;
      }
      attempts++;
      try {
        const res = await fetch(validVerifyUrl, { headers: { Accept: 'application/json' } });
        if (runId !== verifyRunId) {
          return;
        }
        if (res.ok) {
          const data = await res.json();
          if (runId !== verifyRunId) {
            return;
          }
          if (data && data.settled === true) {
            showSuccess(currentSuccessAction);
            return;
          }
        }
      } catch (e) {
        // Ignore transient poll errors
      }
      if (runId !== verifyRunId) {
        return;
      }
      verifyTimer = setTimeout(poll, 3000);
    };
    verifyTimer = setTimeout(poll, 3000);
  };

  if (weblnBtn) {
    weblnBtn.addEventListener('click', async () => {
      if (!currentPr || !window.webln || typeof window.webln.sendPayment !== 'function') {
        return;
      }
      const runId = invoiceRunId;
      const pr = currentPr;
      const action = currentSuccessAction;
      clearError();
      weblnBtn.disabled = true;
      try {
        if (typeof window.webln.enable === 'function') {
          await window.webln.enable();
        }
        if (runId !== invoiceRunId) {
          return;
        }
        await window.webln.sendPayment(pr);
        if (runId !== invoiceRunId) {
          return;
        }
        showSuccess(action);
      } catch (err) {
        if (runId === invoiceRunId) {
          showError((err && err.message) || rootEl.dataset.i18nDefaultError);
        }
      } finally {
        weblnBtn.disabled = false;
      }
    });
  }

  if (returnBtn) {
    returnBtn.addEventListener('click', () => {
      stopVerify();
      clearError();
      clearInvoice();
      if (successBox) successBox.classList.add('d-none');
      if (form) form.classList.remove('success');
      validateAmount();
      const panel = form || rootEl;
      const focusTarget =
        panel.querySelector('input:not([type="hidden"]):not([disabled]), button:not([disabled]), a[href]') ||
        panel;
      if (focusTarget === panel && !panel.hasAttribute('tabindex')) {
        panel.setAttribute('tabindex', '-1');
      }
      if (typeof focusTarget.focus === 'function') {
        focusTarget.focus();
      }
    });
  }

  if (form) {
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (inFlight) return;
      customTouched = true;
      if (!validateAmount()) return;

      const sats = getActiveSats();
      if (!Number.isFinite(sats) || sats <= 0) {
        showError(rootEl.dataset.i18nAmountError);
        return;
      }

      clearError();
      clearInvoice();
      const runId = ++invoiceRunId;
      inFlight = true;
      if (submitBtn) {
        submitBtn.disabled = true;
        submitBtn.classList.add('disabled');
      }
      if (successBox) successBox.classList.add('d-none');
      form.classList.remove('success');

      try {
        const endpoint = resolveEndpoint();
        if (!cachedMeta || cachedMetaUrl !== endpoint) {
          const metaRes = await fetch(endpoint, { headers: { Accept: 'application/json' } });
          if (runId !== invoiceRunId) return;
          if (!metaRes.ok) {
            throw new Error(rootEl.dataset.i18nDefaultError);
          }
          let meta = null;
          try {
            meta = await metaRes.json();
          } catch (_) {
            meta = null;
          }
          if (runId !== invoiceRunId) return;
          if (!meta || meta.status === 'ERROR') {
            throw new Error((meta && meta.reason) || rootEl.dataset.i18nDefaultError);
          }
          if (meta.tag !== 'payRequest' || !meta.callback) {
            throw new Error(rootEl.dataset.i18nDefaultError);
          }
          cachedMetaUrl = endpoint;
          cachedMeta = meta;
        }

        const amountMsat = sats * 1000;
        const minMsat = Number(cachedMeta.minSendable || 1000);
        const maxMsat = Number(cachedMeta.maxSendable || 0);
        if (amountMsat < minMsat || (maxMsat > 0 && amountMsat > maxMsat)) {
          const minSats = Math.ceil(minMsat / 1000);
          const maxSats = Math.floor(maxMsat / 1000);
          const rangeTpl = rootEl.dataset.i18nAmountRangeError || 'Amount must be between {min} and {max} sats.';
          const minTpl = rootEl.dataset.i18nAmountMinError || 'Amount must be at least {min} sats.';
          throw new Error(
            (maxSats > 0 ? rangeTpl : minTpl)
              .replace('{min}', String(minSats))
              .replace('{max}', String(maxSats)),
          );
        }

        let cbUrl;
        try {
          cbUrl = new URL(cachedMeta.callback);
        } catch (_) {
          throw new Error(rootEl.dataset.i18nDefaultError);
        }
        if (cbUrl.protocol !== 'https:' && cbUrl.protocol !== 'http:') {
          throw new Error(rootEl.dataset.i18nDefaultError);
        }
        cbUrl.searchParams.set('amount', String(amountMsat));
        if (commentInput) {
          const note = commentInput.value.trim();
          const maxComment = Number(cachedMeta.commentAllowed || 0);
          if (note && maxComment > 0) {
            cbUrl.searchParams.set('comment', note.slice(0, maxComment));
          }
        }

        const invRes = await fetch(cbUrl.toString(), { headers: { Accept: 'application/json' } });
        if (runId !== invoiceRunId) return;
        let inv = null;
        try {
          inv = await invRes.json();
        } catch (_) {
          inv = null;
        }
        if (runId !== invoiceRunId) return;
        if (!invRes.ok || !inv || inv.status === 'ERROR' || typeof inv.pr !== 'string' || !inv.pr.trim()) {
          throw new Error((inv && inv.reason) || rootEl.dataset.i18nDefaultError);
        }

        currentPr = stripLightningPrefix(inv.pr);
        if (!currentPr) {
          throw new Error(rootEl.dataset.i18nDefaultError);
        }
        currentSuccessAction = inv.successAction || null;
        renderLightningQR(qrBox, currentPr, rootEl.dataset.i18nQrAlt);
        if (invoiceInput) invoiceInput.value = currentPr;
        if (walletLink) walletLink.setAttribute('href', `lightning:${currentPr}`);
        if (invoiceBox) invoiceBox.classList.remove('d-none');

        if (weblnBtn && window.webln && typeof window.webln.sendPayment === 'function') {
          weblnBtn.classList.remove('d-none');
        }
        if (typeof inv.verify === 'string' && inv.verify.trim()) {
          startVerifyPoll(inv.verify.trim());
        }
      } catch (err) {
        if (runId === invoiceRunId) {
          showError((err && err.message) || rootEl.dataset.i18nDefaultError);
        }
      } finally {
        if (runId === invoiceRunId) {
          inFlight = false;
          if (submitBtn) {
            submitBtn.classList.remove('disabled');
            validateAmount();
          }
        }
      }
    });
  }

  const instance = {
    id: rootEl.id,
    fragId: rootEl.dataset.fragId || '',
    fragName,
    fixedPrice: rootEl.dataset.fixedPrice === 'true',
    allowUrlEvents: rootEl.dataset.allowUrlEvents || '',
    applyPricingChange({ product, title, price, currency }, shouldScroll = true) {
      switchTab('dynamic');
      clearInvoice();
      clearError();
      if (successBox) successBox.classList.add('d-none');
      if (form) form.classList.remove('success');

      const resolvedProduct = product !== undefined ? product : title;
      if (productNameEl && productWrap) {
        if (resolvedProduct) {
          productNameEl.textContent = resolvedProduct;
          productWrap.classList.remove('d-none');
        } else if (product === '' || title === '') {
          productNameEl.textContent = '';
          productWrap.classList.add('d-none');
        }
      }

      if (price !== undefined && price !== null && String(price).trim() !== '') {
        radios.forEach((r) => {
          r.checked = false;
          if (r.parentElement) {
            r.parentElement.classList.remove('active');
          }
        });
        const parsed = parseIncomingAmount(price, currency, rootEl.dataset.i18nSats);
        if (parsed.ok) {
          if (fiatNoticeEl) fiatNoticeEl.classList.add('d-none');
          dynamicPriceOverride = parsed.sats;
          if (customInput) {
            customInput.value = String(parsed.sats);
          }
          if (amountRow && customWrap && !priceDisplayEl) {
            amountRow.classList.remove('d-none');
          }
          if (customWrap && !isCustomMode && !priceDisplayEl) {
            setCustomMode(true);
          } else if (isCustomMode) {
            validateAmount();
          } else {
            if (priceValueEl) {
              priceValueEl.textContent = parsed.label;
            }
            validateAmount();
          }
        } else if (parsed.fiat) {
          dynamicPriceOverride = null;
          if (fiatNoticeEl) fiatNoticeEl.classList.remove('d-none');
          if (customInput && customWrap) {
            if (amountRow) amountRow.classList.remove('d-none');
            customTouched = false;
            customInput.value = '';
            setCustomMode(true);
          } else if (submitBtn) {
            submitBtn.disabled = true;
          }
        } else {
          dynamicPriceOverride = null;
          if (fiatNoticeEl) fiatNoticeEl.classList.add('d-none');
          if (priceValueEl) {
            priceValueEl.textContent = '';
          }
          if (customInput && customWrap) {
            customInput.value = '';
            validateAmount();
          } else if (submitBtn) {
            submitBtn.disabled = true;
          }
        }
      }

      if (shouldScroll) {
        rootEl.scrollIntoView({ behavior: 'instant', block: 'center' });
      }
    },
  };

  instances.push(instance);

  if (window.syna && window.syna.api) {
    window.syna.api.register('bitcoin-lightning', `bitcoin-lightning-${fragName}`, {
      id: fragName,
      mode: offer ? 'dual' : 'dynamic',
      address,
      lnurl,
      offer,
    });
  }
}

document.querySelectorAll('[data-bitcoin-lightning]').forEach(initInstance);

if (window.syna && window.syna.stream) {
  window.syna.stream.subscribe('pricing:change', (payload, meta) => {
    if (!payload) return;
    const isUrlEvent = Boolean(meta && meta.source === 'url');
    const target = String(payload.fragment || payload.target || '').trim();
    const matched = instances.filter((inst) => {
      if (isUrlEvent && (inst.allowUrlEvents === 'false' || (inst.fixedPrice && inst.allowUrlEvents !== 'true'))) {
        return false;
      }
      if (!target) {
        return true;
      }
      return inst.fragName === target || inst.fragId === target || inst.id === target;
    });
    matched.forEach((inst, idx) => inst.applyPricingChange(payload, idx === 0));
  });
}
