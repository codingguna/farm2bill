/* ==========================================================================
   Farm2Bill — Offline Vector Code 128B Barcode Generator (Zero Dependencies)
   Produces crisp, DPI-independent inline <svg> barcodes for A4 sticker sheets
   and thermal label rolls (203 / 300 / 600 DPI).
   ========================================================================== */

(function (global) {
  'use strict';

  // Standard ISO/IEC 15417 Code 128 bar/space width patterns (107 entries: 0..106)
  // Each string has 6 digits (3 bar/space pairs), except STOP (106) which has 7 digits.
  const PATTERNS = [
    '212222', '222122', '222221', '121223', '121322', '131222', '122213', '122312',
    '132212', '221213', '221312', '231212', '112232', '122132', '122231', '113222',
    '123122', '123221', '223211', '221132', '221231', '213212', '223112', '312131',
    '311222', '321122', '321221', '312212', '322112', '322211', '212123', '212321',
    '232121', '111323', '131123', '131321', '112313', '132113', '132311', '211313',
    '231113', '231311', '112133', '112331', '132131', '113123', '113321', '133121',
    '313121', '211331', '231131', '213113', '213311', '213131', '311123', '311321',
    '331121', '312113', '312311', '332111', '314111', '221411', '431111', '111224',
    '111422', '121124', '121421', '141122', '141221', '112214', '112412', '122114',
    '122411', '142112', '142211', '241211', '221114', '413111', '241112', '134111',
    '111242', '121142', '121241', '114212', '124112', '124211', '411212', '421112',
    '421211', '212141', '214121', '412121', '111143', '111341', '131141', '114113',
    '114311', '411113', '411311', '113141', '114131', '311141', '411131',
    '211412', // 103: Start A
    '211214', // 104: Start B
    '211232', // 105: Start C
    '2331112' // 106: Stop
  ];

  const START_B = 104;
  const STOP = 106;

  function escapeXml(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  /**
   * Encodes an ASCII printable string (chars 32..126) into Code 128B symbol indices.
   */
  function encodeCode128B(value) {
    const clean = String(value || '').trim();
    if (!clean) return null;

    const codes = [START_B];
    let checksum = START_B;

    for (let i = 0; i < clean.length; i++) {
      let cc = clean.charCodeAt(i);
      if (cc < 32 || cc > 126) {
        cc = 63; // '?' fallback for non-ASCII characters
      }
      const codeVal = cc - 32;
      codes.push(codeVal);
      checksum += codeVal * (i + 1);
    }

    codes.push(checksum % 103);
    codes.push(STOP);
    return { codes, text: clean };
  }

  /**
   * Generates an inline SVG string for Code 128B barcode.
   * @param {string} value - Barcode text/digits.
   * @param {object} [opts] - { height, quietZone, showText, fontSize, className }
   * @returns {string} SVG markup.
   */
  function renderSVG(value, opts) {
    const o = opts || {};
    const encoded = encodeCode128B(value);
    if (!encoded) {
      return '<div class="barcode-svg-empty">No Barcode</div>';
    }

    const barHeight = Math.max(18, Number(o.height) || 40);
    const quietZone = o.quietZone !== undefined ? Number(o.quietZone) : 8;
    const showText = o.showText !== false;
    const fontSize = Math.max(8, Number(o.fontSize) || 10);
    const textGap = showText ? 3 : 0;
    const textHeight = showText ? fontSize + textGap + 1 : 0;
    const totalHeight = barHeight + textHeight;

    let x = quietZone;
    const rects = [];

    for (let i = 0; i < encoded.codes.length; i++) {
      const pattern = PATTERNS[encoded.codes[i]];
      for (let j = 0; j < pattern.length; j++) {
        const w = pattern.charCodeAt(j) - 48;
        if (j % 2 === 0) {
          rects.push(`<rect x="${x}" y="0" width="${w}" height="${barHeight}" />`);
        }
        x += w;
      }
    }

    const totalWidth = x + quietZone;
    const textEl = showText
      ? `<text x="${totalWidth / 2}" y="${barHeight + fontSize + 1}" text-anchor="middle" font-family="Consolas, 'Courier New', monospace" font-size="${fontSize}" font-weight="600" fill="#000" letter-spacing="0.6">${escapeXml(encoded.text)}</text>`
      : '';

    const cls = o.className ? ` class="${escapeXml(o.className)}"` : ' class="barcode-svg"';
    return `<svg${cls} xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${totalWidth} ${totalHeight}" preserveAspectRatio="xMidYMid meet" shape-rendering="crispEdges"><rect x="0" y="0" width="${totalWidth}" height="${totalHeight}" fill="#ffffff"/><g fill="#000000">${rects.join('')}</g>${textEl}</svg>`;
  }

  global.BarcodeEngine = {
    encodeCode128B,
    renderSVG
  };
})(window);
