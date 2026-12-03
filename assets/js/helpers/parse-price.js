function filterNumbers(str) {
  return str.replace(/[^\d]/g, '');
}

function filterNumbersDotsAndCommas(str) {
  return str.replace(/[^\d.,]/g, '').replace(/[.,]$/, '');
}

function getDecimalSymbol(str) {
  const filtered = filterNumbersDotsAndCommas(str);
  const endsWithZero = filtered[filtered.length - 1] === '0';
  for (let i = filtered.length; i > 0; i--) {
    if (filtered.length - i + 1 > 3 && endsWithZero) return;
    const ch = filtered[i - 1];
    if (ch === ',' || ch === '.') return ch;
  }
}

export default function parsePrice(input) {
  const str = String(input);
  const decimalSymbol = getDecimalSymbol(str);
  const [integerPart, decimalPart = '00'] = decimalSymbol
    ? str.split(decimalSymbol)
    : [str];
  return Number(`${filterNumbers(integerPart)}.${filterNumbers(decimalPart)}`);
}
