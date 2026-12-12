// Self-contained ISO/IEC 18004 QR Code SVG generator (Versions 1-40, EC Levels M and L).

const ALPHANUMERIC_CHARS = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:';

// Index 0 unused; indices 1..40 are QR versions 1..40.
const ECC_CODEWORDS_PER_BLOCK = {
  L: [
    0, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28,
    28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30,
  ],
  M: [
    0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26,
    26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28,
  ],
};

const NUM_ERROR_CORRECTION_BLOCKS = {
  L: [
    0, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7,
    8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25,
  ],
  M: [
    0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14,
    16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49,
  ],
};

const EC_FORMAT_BITS = { L: 1, M: 0 };

function getNumRawDataModules(ver) {
  const size = ver * 4 + 17;
  let func = 192 + 2 * (size - 16) + 31;
  if (ver >= 2) {
    const numAlign = Math.floor(ver / 7) + 2;
    func += (numAlign * numAlign - 3) * 25;
    if (numAlign > 2) {
      func -= (numAlign - 2) * 10;
    }
  }
  if (ver >= 7) {
    func += 36;
  }
  return size * size - func;
}

function getNumDataCodewords(ver, level) {
  const totalCodewords = Math.floor(getNumRawDataModules(ver) / 8);
  return totalCodewords - ECC_CODEWORDS_PER_BLOCK[level][ver] * NUM_ERROR_CORRECTION_BLOCKS[level][ver];
}

function getAlignmentPatternPositions(ver) {
  if (ver === 1) {
    return [];
  }
  const numAlign = Math.floor(ver / 7) + 2;
  const step = ver === 32 ? 26 : Math.ceil((ver * 4 + 4) / (numAlign * 2 - 2)) * 2;
  const result = [6];
  for (let pos = ver * 4 + 10; result.length < numAlign; pos -= step) {
    result.splice(1, 0, pos);
  }
  return result;
}

function isAlphanumeric(text) {
  for (let i = 0; i < text.length; i++) {
    if (ALPHANUMERIC_CHARS.indexOf(text[i]) === -1) {
      return false;
    }
  }
  return true;
}

function appendBits(buf, val, len) {
  for (let i = len - 1; i >= 0; i--) {
    buf.push((val >>> i) & 1);
  }
}

function encodePayload(text) {
  const alpha = isAlphanumeric(text);
  const bytes = alpha ? null : new TextEncoder().encode(text);
  const charCount = alpha ? text.length : bytes.length;

  const charCountBits = (ver) => {
    if (alpha) {
      return ver <= 9 ? 9 : ver <= 26 ? 11 : 13;
    }
    return ver <= 9 ? 8 : 16;
  };

  let chosenLevel = null;
  let chosenVersion = 0;
  for (const level of ['M', 'L']) {
    for (let ver = 1; ver <= 40; ver++) {
      const dataBits = 4 + charCountBits(ver) + (alpha
        ? Math.floor(charCount / 2) * 11 + (charCount % 2) * 6
        : charCount * 8);
      if (dataBits <= getNumDataCodewords(ver, level) * 8) {
        chosenVersion = ver;
        chosenLevel = level;
        break;
      }
    }
    if (chosenVersion > 0) {
      break;
    }
  }
  if (chosenVersion === 0) {
    throw new Error('QR payload too large');
  }

  const bits = [];
  appendBits(bits, alpha ? 0b0010 : 0b0100, 4);
  appendBits(bits, charCount, charCountBits(chosenVersion));
  if (alpha) {
    for (let i = 0; i + 1 < text.length; i += 2) {
      const v = ALPHANUMERIC_CHARS.indexOf(text[i]) * 45 + ALPHANUMERIC_CHARS.indexOf(text[i + 1]);
      appendBits(bits, v, 11);
    }
    if (text.length % 2 === 1) {
      appendBits(bits, ALPHANUMERIC_CHARS.indexOf(text[text.length - 1]), 6);
    }
  } else {
    for (let i = 0; i < bytes.length; i++) {
      appendBits(bits, bytes[i], 8);
    }
  }

  const dataCapBits = getNumDataCodewords(chosenVersion, chosenLevel) * 8;
  appendBits(bits, 0, Math.min(4, dataCapBits - bits.length));
  while (bits.length % 8 !== 0) {
    bits.push(0);
  }
  for (let padByte = 0xec; bits.length < dataCapBits; padByte ^= 0xec ^ 0x11) {
    appendBits(bits, padByte, 8);
  }

  const dataBytes = new Uint8Array(bits.length / 8);
  for (let i = 0; i < dataBytes.length; i++) {
    let b = 0;
    for (let j = 0; j < 8; j++) {
      b = (b << 1) | bits[i * 8 + j];
    }
    dataBytes[i] = b;
  }

  return { version: chosenVersion, level: chosenLevel, dataBytes };
}

function gfMul(x, y) {
  let z = 0;
  for (let i = 7; i >= 0; i--) {
    z = (z << 1) ^ ((z >>> 7) * 0x11d);
    z ^= ((y >>> i) & 1) * x;
  }
  return z;
}

function rsComputeDivisor(degree) {
  const result = new Uint8Array(degree);
  result[degree - 1] = 1;
  let root = 1;
  for (let i = 0; i < degree; i++) {
    for (let j = 0; j < result.length; j++) {
      result[j] = gfMul(result[j], root);
      if (j + 1 < result.length) {
        result[j] ^= result[j + 1];
      }
    }
    root = gfMul(root, 0x02);
  }
  return result;
}

function rsComputeRemainder(data, divisor) {
  const result = new Uint8Array(divisor.length);
  for (let i = 0; i < data.length; i++) {
    const factor = data[i] ^ result[0];
    result.copyWithin(0, 1);
    result[result.length - 1] = 0;
    for (let j = 0; j < divisor.length; j++) {
      result[j] ^= gfMul(divisor[j], factor);
    }
  }
  return result;
}

function addEccAndInterleave(data, ver, level) {
  const numBlocks = NUM_ERROR_CORRECTION_BLOCKS[level][ver];
  const blockEccLen = ECC_CODEWORDS_PER_BLOCK[level][ver];
  const rawCodewords = Math.floor(getNumRawDataModules(ver) / 8);
  const numShortBlocks = numBlocks - (rawCodewords % numBlocks);
  const shortBlockLen = Math.floor(rawCodewords / numBlocks);

  const blocks = [];
  const rsDiv = rsComputeDivisor(blockEccLen);
  let k = 0;
  for (let i = 0; i < numBlocks; i++) {
    const datLen = shortBlockLen - blockEccLen + (i < numShortBlocks ? 0 : 1);
    const dat = data.subarray(k, k + datLen);
    k += datLen;
    const ecc = rsComputeRemainder(dat, rsDiv);
    const block = new Uint8Array(shortBlockLen + 1);
    block.set(dat, 0);
    block.set(ecc, datLen);
    blocks.push({ datLen, eccLen: blockEccLen, data: dat, ecc });
  }

  const result = new Uint8Array(rawCodewords);
  let out = 0;
  const maxDatLen = shortBlockLen - blockEccLen + (numShortBlocks < numBlocks ? 1 : 0);
  for (let i = 0; i < maxDatLen; i++) {
    for (let j = 0; j < numBlocks; j++) {
      if (i < blocks[j].datLen) {
        result[out++] = blocks[j].data[i];
      }
    }
  }
  for (let i = 0; i < blockEccLen; i++) {
    for (let j = 0; j < numBlocks; j++) {
      result[out++] = blocks[j].ecc[i];
    }
  }
  return result;
}

function buildMatrix(ver, level, allCodewords) {
  const size = ver * 4 + 17;
  const modules = Array.from({ length: size }, () => new Uint8Array(size));
  const isFunc = Array.from({ length: size }, () => new Uint8Array(size));

  const setFunc = (x, y, isDark) => {
    modules[y][x] = isDark ? 1 : 0;
    isFunc[y][x] = 1;
  };

  // Timing patterns
  for (let i = 0; i < size; i++) {
    setFunc(6, i, i % 2 === 0);
    setFunc(i, 6, i % 2 === 0);
  }

  // Finder patterns + separators
  const drawFinder = (cx, cy) => {
    for (let dy = -4; dy <= 4; dy++) {
      for (let dx = -4; dx <= 4; dx++) {
        const xx = cx + dx;
        const yy = cy + dy;
        if (xx >= 0 && xx < size && yy >= 0 && yy < size) {
          const dist = Math.max(Math.abs(dx), Math.abs(dy));
          setFunc(xx, yy, dist !== 2 && dist !== 4);
        }
      }
    }
  };
  drawFinder(3, 3);
  drawFinder(size - 4, 3);
  drawFinder(3, size - 4);

  // Alignment patterns
  const alignPos = getAlignmentPatternPositions(ver);
  for (let i = 0; i < alignPos.length; i++) {
    for (let j = 0; j < alignPos.length; j++) {
      if (
        (i === 0 && j === 0) ||
        (i === 0 && j === alignPos.length - 1) ||
        (i === alignPos.length - 1 && j === 0)
      ) {
        continue;
      }
      const cx = alignPos[i];
      const cy = alignPos[j];
      for (let dy = -2; dy <= 2; dy++) {
        for (let dx = -2; dx <= 2; dx++) {
          setFunc(cx + dx, cy + dy, Math.max(Math.abs(dx), Math.abs(dy)) !== 1);
        }
      }
    }
  }

  // Reserve format info & dark module
  const drawFormatBits = (mask) => {
    const data = (EC_FORMAT_BITS[level] << 3) | mask;
    let rem = data;
    for (let i = 0; i < 10; i++) {
      rem = (rem << 1) ^ ((rem >>> 9) * 0x537);
    }
    const bits = ((data << 10) | rem) ^ 0x5412;
    for (let i = 0; i <= 5; i++) setFunc(8, i, ((bits >>> i) & 1) !== 0);
    setFunc(8, 7, ((bits >>> 6) & 1) !== 0);
    setFunc(8, 8, ((bits >>> 7) & 1) !== 0);
    setFunc(7, 8, ((bits >>> 8) & 1) !== 0);
    for (let i = 9; i < 15; i++) setFunc(14 - i, 8, ((bits >>> i) & 1) !== 0);
    for (let i = 0; i < 8; i++) setFunc(size - 1 - i, 8, ((bits >>> i) & 1) !== 0);
    for (let i = 8; i < 15; i++) setFunc(8, size - 15 + i, ((bits >>> i) & 1) !== 0);
    setFunc(8, size - 8, true);
  };
  drawFormatBits(0);

  // Version info for ver >= 7
  if (ver >= 7) {
    let rem = ver;
    for (let i = 0; i < 12; i++) {
      rem = (rem << 1) ^ ((rem >>> 11) * 0x1f25);
    }
    const bits = (ver << 12) | rem;
    for (let i = 0; i < 18; i++) {
      const bit = ((bits >>> i) & 1) !== 0;
      const a = size - 11 + (i % 3);
      const b = Math.floor(i / 3);
      setFunc(a, b, bit);
      setFunc(b, a, bit);
    }
  }

  // Place data codewords in zig-zag order
  let bitIdx = 0;
  const totalBits = allCodewords.length * 8;
  for (let right = size - 1; right >= 1; right -= 2) {
    if (right === 6) right = 5;
    for (let vert = 0; vert < size; vert++) {
      for (let j = 0; j < 2; j++) {
        const x = right - j;
        const upward = ((right + 1) & 2) === 0;
        const y = upward ? size - 1 - vert : vert;
        if (!isFunc[y][x] && bitIdx < totalBits) {
          modules[y][x] = (allCodewords[bitIdx >>> 3] >>> (7 - (bitIdx & 7))) & 1;
          bitIdx++;
        }
      }
    }
  }

  // Evaluate all 8 masks and pick the lowest penalty
  const applyMask = (mask) => {
    for (let y = 0; y < size; y++) {
      for (let x = 0; x < size; x++) {
        if (isFunc[y][x]) continue;
        let inv = false;
        switch (mask) {
          case 0: inv = (x + y) % 2 === 0; break;
          case 1: inv = y % 2 === 0; break;
          case 2: inv = x % 3 === 0; break;
          case 3: inv = (x + y) % 3 === 0; break;
          case 4: inv = (Math.floor(x / 3) + Math.floor(y / 2)) % 2 === 0; break;
          case 5: inv = ((x * y) % 2) + ((x * y) % 3) === 0; break;
          case 6: inv = (((x * y) % 2) + ((x * y) % 3)) % 2 === 0; break;
          case 7: inv = (((x + y) % 2) + ((x * y) % 3)) % 2 === 0; break;
        }
        if (inv) modules[y][x] ^= 1;
      }
    }
  };

  const calcPenalty = () => {
    let penalty = 0;
    // Rule 1: 5+ same-color modules in row/col
    for (let y = 0; y < size; y++) {
      let runColor = -1;
      let runLen = 0;
      for (let x = 0; x < size; x++) {
        if (modules[y][x] === runColor) {
          runLen++;
          if (runLen === 5) penalty += 3;
          else if (runLen > 5) penalty += 1;
        } else {
          runColor = modules[y][x];
          runLen = 1;
        }
      }
    }
    for (let x = 0; x < size; x++) {
      let runColor = -1;
      let runLen = 0;
      for (let y = 0; y < size; y++) {
        if (modules[y][x] === runColor) {
          runLen++;
          if (runLen === 5) penalty += 3;
          else if (runLen > 5) penalty += 1;
        } else {
          runColor = modules[y][x];
          runLen = 1;
        }
      }
    }
    // Rule 2: 2x2 blocks
    for (let y = 0; y < size - 1; y++) {
      for (let x = 0; x < size - 1; x++) {
        const c = modules[y][x];
        if (c === modules[y][x + 1] && c === modules[y + 1][x] && c === modules[y + 1][x + 1]) {
          penalty += 3;
        }
      }
    }
    // Rule 3: 1:1:3:1:1 patterns (finder-like)
    const finderA = [1, 0, 1, 1, 1, 0, 1, 0, 0, 0, 0];
    const finderB = [0, 0, 0, 0, 1, 0, 1, 1, 1, 0, 1];
    for (let y = 0; y < size; y++) {
      for (let x = 0; x <= size - 11; x++) {
        let mA = true;
        let mB = true;
        for (let k = 0; k < 11; k++) {
          if (modules[y][x + k] !== finderA[k]) mA = false;
          if (modules[y][x + k] !== finderB[k]) mB = false;
        }
        if (mA) penalty += 40;
        if (mB) penalty += 40;
      }
    }
    for (let x = 0; x < size; x++) {
      for (let y = 0; y <= size - 11; y++) {
        let mA = true;
        let mB = true;
        for (let k = 0; k < 11; k++) {
          if (modules[y + k][x] !== finderA[k]) mA = false;
          if (modules[y + k][x] !== finderB[k]) mB = false;
        }
        if (mA) penalty += 40;
        if (mB) penalty += 40;
      }
    }
    // Rule 4: dark/total ratio deviation from 50%
    let dark = 0;
    for (let y = 0; y < size; y++) {
      for (let x = 0; x < size; x++) {
        if (modules[y][x]) dark++;
      }
    }
    const total = size * size;
    const k = Math.ceil(Math.abs(dark * 20 - total * 10) / total) - 1;
    if (k > 0) penalty += k * 10;
    return penalty;
  };

  let bestMask = 0;
  let bestPenalty = Infinity;
  for (let mask = 0; mask < 8; mask++) {
    applyMask(mask);
    drawFormatBits(mask);
    const p = calcPenalty();
    if (p < bestPenalty) {
      bestPenalty = p;
      bestMask = mask;
    }
    applyMask(mask);
  }
  applyMask(bestMask);
  drawFormatBits(bestMask);

  return { size, modules };
}

function escapeAttr(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

export function renderQRCodeSVG(text, altText = 'QR Code') {
  const { version, level, dataBytes } = encodePayload(String(text));
  const codewords = addEccAndInterleave(dataBytes, version, level);
  const { size, modules } = buildMatrix(version, level, codewords);

  const quiet = 4;
  const viewSize = size + quiet * 2;
  const parts = [];
  for (let y = 0; y < size; y++) {
    let x = 0;
    while (x < size) {
      if (modules[y][x]) {
        const startX = x;
        while (x < size && modules[y][x]) x++;
        parts.push(`M${startX + quiet},${y + quiet}h${x - startX}v1h-${x - startX}z`);
      } else {
        x++;
      }
    }
  }

  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${viewSize} ${viewSize}" ` +
    `role="img" aria-label="${escapeAttr(altText)}" shape-rendering="crispEdges">` +
    `<rect width="${viewSize}" height="${viewSize}" fill="#ffffff"/>` +
    `<path d="${parts.join('')}" fill="#000000"/>` +
    `</svg>`
  );
}
