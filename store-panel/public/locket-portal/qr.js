/* ISO/IEC 18004 QR Code (Byte mode, ECC Level M, Versions 1..16, auto-mask) -> Crisp SVG */
(function (global) {
  'use strict';
  const EXP = new Uint8Array(512), LOG = new Uint8Array(256);
  for (let i = 0, x = 1; i < 255; i++) {
    EXP[i] = EXP[i + 255] = x;
    LOG[x] = i;
    x = x & 128 ? ((x << 1) ^ 0x11d) & 255 : (x << 1);
  }
  const gfMul = (a, b) => (a && b ? EXP[LOG[a] + LOG[b]] : 0);
  function rsGenPoly(n) {
    let p = [1];
    for (let i = 0; i < n; i++) {
      const next = new Array(p.length + 1).fill(0);
      for (let j = 0; j < p.length; j++) {
        next[j] ^= p[j];
        next[j + 1] ^= gfMul(p[j], EXP[i]);
      }
      p = next;
    }
    return p;
  }
  function rsEncode(data, ecLen) {
    const gen = rsGenPoly(ecLen);
    const res = new Uint8Array(data.length + ecLen);
    res.set(data);
    for (let i = 0; i < data.length; i++) {
      const c = res[i];
      if (!c) continue;
      for (let j = 0; j < gen.length; j++) res[i + j] ^= gfMul(gen[j], c);
    }
    return res.slice(data.length);
  }
  // Version 1..16 ECC-M: [totalDataBytes, ecBytesPerBlock, numBlocksGroup1, dataBytesG1, numBlocksGroup2, dataBytesG2]
  const SPEC = [
    null,
    [16, 10, 1, 16, 0, 0],
    [28, 16, 1, 28, 0, 0],
    [44, 26, 1, 44, 0, 0],
    [64, 18, 2, 32, 0, 0],
    [86, 24, 2, 43, 0, 0],
    [108, 16, 4, 27, 0, 0],
    [124, 18, 4, 31, 0, 0],
    [154, 22, 2, 38, 2, 39],
    [182, 22, 3, 36, 2, 37],
    [216, 26, 4, 43, 1, 44],
    [254, 30, 1, 50, 4, 51],
    [290, 22, 6, 36, 2, 37],
    [334, 22, 8, 37, 1, 38],
    [365, 24, 4, 40, 5, 41],
    [415, 24, 5, 41, 5, 42],
    [453, 28, 7, 45, 3, 46]
  ];
  const ALIGN = [
    [], [],
    [6, 18], [6, 22], [6, 26], [6, 30], [6, 34],
    [6, 22, 38], [6, 24, 42], [6, 26, 46], [6, 28, 50],
    [6, 30, 54], [6, 32, 58], [6, 34, 62],
    [6, 26, 46, 66], [6, 26, 48, 70], [6, 26, 50, 74]
  ];
  const MASKS = [
    (r, c) => (r + c) % 2 === 0,
    (r) => r % 2 === 0,
    (_r, c) => c % 3 === 0,
    (r, c) => (r + c) % 3 === 0,
    (r, c) => (Math.floor(r / 2) + Math.floor(c / 3)) % 2 === 0,
    (r, c) => ((r * c) % 2 + (r * c) % 3) === 0,
    (r, c) => (((r * c) % 2) + ((r * c) % 3)) % 2 === 0,
    (r, c) => (((r + c) % 2) + ((r * c) % 3)) % 2 === 0
  ];

  function formatBitsM(mask) {
    const rem = mask & 7;
    let d = rem << 10;
    for (let i = 4; i >= 0; i--) if ((d >> (i + 10)) & 1) d ^= 0x537 << i;
    return (((rem << 10) | d) ^ 0x5412);
  }
  function versionBits(ver) {
    let d = ver << 12;
    for (let i = 5; i >= 0; i--) if ((d >> (i + 12)) & 1) d ^= 0x1f25 << i;
    return (ver << 12) | d;
  }

  function applyFormat(grid, sz, mask, fixed) {
    const fmt = formatBitsM(mask);
    const set = (r, c, v) => {
      grid[r][c] = v ? 1 : 0;
      if (fixed) fixed[r][c] = 1;
    };
    for (let i = 0; i < 15; i++) {
      const bit = (fmt >> (14 - i)) & 1;
      if (i < 6) set(8, i, bit);
      else if (i === 6) set(8, 7, bit);
      else set(8, sz - 15 + i, bit);

      if (i < 7) set(sz - 1 - i, 8, bit);
      else if (i === 7) set(8, 8, bit);
      else if (i === 8) set(7, 8, bit);
      else set(14 - i, 8, bit);
    }
  }

  function penaltyScore(grid, sz) {
    let pen = 0;
    for (let r = 0; r < sz; r++) {
      let runC = 1, runR = 1;
      for (let c = 1; c < sz; c++) {
        if (grid[r][c] === grid[r][c - 1]) runC++;
        else { if (runC >= 5) pen += 3 + (runC - 5); runC = 1; }
        if (grid[c][r] === grid[c - 1][r]) runR++;
        else { if (runR >= 5) pen += 3 + (runR - 5); runR = 1; }
      }
      if (runC >= 5) pen += 3 + (runC - 5);
      if (runR >= 5) pen += 3 + (runR - 5);
    }
    for (let r = 0; r < sz - 1; r++) {
      for (let c = 0; c < sz - 1; c++) {
        const v = grid[r][c];
        if (v === grid[r][c + 1] && v === grid[r + 1][c] && v === grid[r + 1][c + 1]) pen += 3;
      }
    }
    let dark = 0;
    for (let r = 0; r < sz; r++) {
      for (let c = 0; c < sz; c++) {
        if (grid[r][c]) dark++;
        if (c <= sz - 11) {
          const rowPat =
            (grid[r][c] && !grid[r][c + 1] && grid[r][c + 2] && grid[r][c + 3] && grid[r][c + 4] && !grid[r][c + 5] && grid[r][c + 6] && !grid[r][c + 7] && !grid[r][c + 8] && !grid[r][c + 9] && !grid[r][c + 10]) ||
            (!grid[r][c] && !grid[r][c + 1] && !grid[r][c + 2] && !grid[r][c + 3] && grid[r][c + 4] && !grid[r][c + 5] && grid[r][c + 6] && grid[r][c + 7] && grid[r][c + 8] && !grid[r][c + 9] && grid[r][c + 10]);
          if (rowPat) pen += 40;
          const colPat =
            (grid[c][r] && !grid[c + 1][r] && grid[c + 2][r] && grid[c + 3][r] && grid[c + 4][r] && !grid[c + 5][r] && grid[c + 6][r] && !grid[c + 7][r] && !grid[c + 8][r] && !grid[c + 9][r] && !grid[c + 10][r]) ||
            (!grid[c][r] && !grid[c + 1][r] && !grid[c + 2][r] && !grid[c + 3][r] && grid[c + 4][r] && !grid[c + 5][r] && grid[c + 6][r] && grid[c + 7][r] && grid[c + 8][r] && !grid[c + 9][r] && grid[c + 10][r]);
          if (colPat) pen += 40;
        }
      }
    }
    const k = Math.floor(Math.abs(dark * 100 / (sz * sz) - 50) / 5);
    return pen + k * 10;
  }

  function encodeQR(text) {
    const bytes = new TextEncoder().encode(text);
    let ver = 1;
    while (ver < SPEC.length) {
      const cap = SPEC[ver][0];
      const hdrBytes = ver < 10 ? 2 : 3;
      if (bytes.length + hdrBytes <= cap) break;
      ver++;
    }
    if (ver >= SPEC.length) throw new Error('URL too long for QR v16');

    const sp = SPEC[ver], bits = [];
    const pushBits = (val, n) => { for (let i = n - 1; i >= 0; i--) bits.push((val >> i) & 1); };
    pushBits(4, 4); // Byte mode
    pushBits(bytes.length, ver < 10 ? 8 : 16);
    for (const b of bytes) pushBits(b, 8);
    const totalBits = sp[0] * 8;
    pushBits(0, Math.min(4, totalBits - bits.length));
    while (bits.length % 8) bits.push(0);
    const data = new Uint8Array(sp[0]);
    for (let i = 0; i < bits.length; i += 8) {
      let v = 0;
      for (let j = 0; j < 8; j++) v = (v << 1) | bits[i + j];
      data[i >> 3] = v;
    }
    for (let i = bits.length >> 3, p = 0; i < sp[0]; i++, p ^= 1) data[i] = p ? 0x11 : 0xec;

    const blocks = [], ecs = [];
    let off = 0;
    for (let g = 0; g < 2; g++) {
      const cnt = g === 0 ? sp[2] : sp[4], dLen = g === 0 ? sp[3] : sp[5];
      for (let b = 0; b < cnt; b++) {
        const blk = data.slice(off, off + dLen);
        off += dLen;
        blocks.push(blk);
        ecs.push(rsEncode(blk, sp[1]));
      }
    }
    const stream = [];
    const maxD = Math.max(sp[3], sp[5]);
    for (let i = 0; i < maxD; i++) for (const b of blocks) if (i < b.length) stream.push(b[i]);
    for (let i = 0; i < sp[1]; i++) for (const e of ecs) stream.push(e[i]);

    const sz = ver * 4 + 17;
    const base = Array.from({ length: sz }, () => new Int8Array(sz).fill(0));
    const fixed = Array.from({ length: sz }, () => new Uint8Array(sz));
    const setMod = (r, c, v, isFix) => {
      if (r >= 0 && c >= 0 && r < sz && c < sz) {
        base[r][c] = v ? 1 : 0;
        if (isFix) fixed[r][c] = 1;
      }
    };
    const drawFinder = (r0, c0) => {
      for (let dr = -1; dr <= 7; dr++) for (let dc = -1; dc <= 7; dc++) {
        const r = r0 + dr, c = c0 + dc;
        if (r < 0 || c < 0 || r >= sz || c >= sz) continue;
        const on = dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6 &&
          (dr === 0 || dr === 6 || dc === 0 || dc === 6 || (dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4));
        setMod(r, c, on, true);
      }
    };
    drawFinder(0, 0); drawFinder(0, sz - 7); drawFinder(sz - 7, 0);
    const al = ALIGN[ver];
    for (const r of al) for (const c of al) {
      if (fixed[r][c]) continue;
      for (let dr = -2; dr <= 2; dr++) for (let dc = -2; dc <= 2; dc++) {
        setMod(r + dr, c + dc, Math.max(Math.abs(dr), Math.abs(dc)) !== 1, true);
      }
    }
    for (let i = 8; i < sz - 8; i++) { setMod(6, i, i % 2 === 0, true); setMod(i, 6, i % 2 === 0, true); }
    setMod(sz - 8, 8, 1, true);
    applyFormat(base, sz, 0, fixed);
    if (ver >= 7) {
      const vi = versionBits(ver);
      for (let i = 0; i < 18; i++) {
        const bit = (vi >> i) & 1;
        setMod(Math.floor(i / 3), sz - 11 + (i % 3), bit, true);
        setMod(sz - 11 + (i % 3), Math.floor(i / 3), bit, true);
      }
    }

    let bitIdx = 0;
    const totalStreamBits = stream.length * 8;
    for (let right = sz - 1; right >= 1; right -= 2) {
      if (right === 6) right = 5;
      for (let step = 0; step < sz; step++) {
        const r = ((right + 1) & 2) === 0 ? sz - 1 - step : step;
        for (let lr = 0; lr < 2; lr++) {
          const c = right - lr;
          if (fixed[r][c]) continue;
          const b = bitIdx < totalStreamBits ? ((stream[bitIdx >> 3] >> (7 - (bitIdx & 7))) & 1) : 0;
          bitIdx++;
          base[r][c] = b;
        }
      }
    }

    let bestGrid = null, bestScore = Infinity;
    for (let m = 0; m < 8; m++) {
      const cand = base.map((row, r) => {
        const out = new Uint8Array(sz);
        for (let c = 0; c < sz; c++) {
          out[c] = fixed[r][c] ? row[c] : (row[c] ^ (MASKS[m](r, c) ? 1 : 0));
        }
        return out;
      });
      applyFormat(cand, sz, m, null);
      const sc = penaltyScore(cand, sz);
      if (sc < bestScore) { bestScore = sc; bestGrid = cand; }
    }
    return bestGrid;
  }

  global.buildLocketQRSvg = function (text, sizePx) {
    const grid = encodeQR(text);
    const n = grid.length, q = 4, tot = n + q * 2;
    let d = '';
    for (let r = 0; r < n; r++) for (let c = 0; c < n; c++) {
      if (grid[r][c] === 1) d += `M${c + q},${r + q}h1v1h-1z`;
    }
    const s = sizePx || 220;
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${tot} ${tot}" width="${s}" height="${s}" shape-rendering="crispEdges"><rect width="${tot}" height="${tot}" fill="#ffffff"/><path d="${d}" fill="#000000"/></svg>`;
  };
})(window);
