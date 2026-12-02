/* Minimal ISO/IEC 18004 QR Code (Byte mode, ECC Level M, Versions 1..10) -> Crisp SVG */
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
  // Version 1..10 ECC-M: [totalDataBytes, ecBytesPerBlock, numBlocksGroup1, dataBytesG1, numBlocksG2, dataBytesG2]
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
    [216, 26, 4, 43, 1, 44]
  ];
  const ALIGN = [[], [], [6, 18], [6, 22], [6, 26], [6, 30], [6, 34], [6, 22, 38], [6, 24, 42], [6, 26, 46], [6, 28, 50]];
  const FMT_M = [0x5412, 0x5125, 0x5e7c, 0x5b4b, 0x45f9, 0x40ce, 0x4f97, 0x4aa0];
  const VER_INF = [0, 0, 0, 0, 0, 0, 0, 0x07c94, 0x085bc, 0x09a99, 0x0a4d3];

  function encodeQR(text) {
    const bytes = new TextEncoder().encode(text);
    let ver = 1;
    while (ver <= 10) {
      const cap = SPEC[ver][0];
      const hdrBytes = ver < 10 ? 2 : 3;
      if (bytes.length + hdrBytes <= cap) break;
      ver++;
    }
    if (ver > 10) throw new Error('URL too long for QR v10');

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
    const grid = Array.from({ length: sz }, () => new Int8Array(sz).fill(-1));
    const fixed = Array.from({ length: sz }, () => new Uint8Array(sz));
    const setMod = (r, c, v, isFix) => {
      if (r >= 0 && c >= 0 && r < sz && c < sz) {
        grid[r][c] = v ? 1 : 0;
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
    for (let i = 8; i < sz - 8; i++) { setMod(6, i, i % 2 === 0, true); setMod(i, 6, i % 2 === 0, true); }
    setMod(sz - 8, 8, 1, true);
    const al = ALIGN[ver];
    for (const r of al) for (const c of al) {
      if (fixed[r][c]) continue;
      for (let dr = -2; dr <= 2; dr++) for (let dc = -2; dc <= 2; dc++) {
        setMod(r + dr, c + dc, Math.max(Math.abs(dr), Math.abs(dc)) !== 1, true);
      }
    }
    for (let i = 0; i < 9; i++) { if (i !== 6) { fixed[8][i] = 1; fixed[i][8] = 1; } }
    for (let i = 0; i < 8; i++) { fixed[8][sz - 1 - i] = 1; fixed[sz - 1 - i][8] = 1; }
    if (ver >= 7) {
      const vi = VER_INF[ver];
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
          grid[r][c] = b ^ ((r + c) % 2 === 0 ? 1 : 0); // Mask 0: (r+c)%2==0
        }
      }
    }
    const fmt = FMT_M[0];
    for (let i = 0; i < 15; i++) {
      const bit = (fmt >> i) & 1;
      if (i < 6) setMod(8, i, bit, true);
      else if (i < 8) setMod(8, i + 1, bit, true);
      else setMod(8, sz - 15 + i, bit, true);
      if (i < 8) setMod(sz - 1 - i, 8, bit, true);
      else if (i < 9) setMod(15 - i, 8, bit, true);
      else setMod(14 - i, 8, bit, true);
    }
    return grid;
  }

  global.buildLocketQRSvg = function (text, sizePx) {
    const grid = encodeQR(text);
    const n = grid.length, q = 3, tot = n + q * 2;
    let d = '';
    for (let r = 0; r < n; r++) for (let c = 0; c < n; c++) {
      if (grid[r][c] === 1) d += `M${c + q},${r + q}h1v1h-1z`;
    }
    const s = sizePx || 220;
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${tot} ${tot}" width="${s}" height="${s}" shape-rendering="crispEdges"><rect width="${tot}" height="${tot}" fill="#fff"/><path d="${d}" fill="#111"/></svg>`;
  };
})(window);
