'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const { execFileSync } = require('node:child_process');
const path = require('node:path');

const { verifyLicenseKey } = require('../api/lib/license');

test('verifyLicenseKey rejects forged HMAC when secret is empty (fail-closed)', () => {
  const payloadB64 = Buffer.from(
    JSON.stringify({ key: 'B1S-2345-6789-ABCD', device: '', plan: 'vip', exp: 9999999999999 }),
  ).toString('base64url');
  const forgedSig = crypto.createHmac('sha256', '').update(payloadB64).digest('base64url');
  const forged = `B1S-2345-6789-ABCD.${payloadB64}.${forgedSig}`;

  const res = verifyLicenseKey(forged, '');
  assert.equal(res.ok, false);
  assert.equal(res.reason, 'no_secret');
});

test('admin auth fails closed when ADMIN_SECRET and ADMIN_PASSWORD are both empty', () => {
  const authPath = path.resolve(__dirname, '..', 'admin', 'lib', 'auth.js');
  const script = `
    const auth = require(${JSON.stringify(authPath)});
    const crypto = require('crypto');
    const payload = Buffer.from(JSON.stringify({ exp: 9999999999999 })).toString('base64url');
    const sig = crypto.createHmac('sha256', 'b1steam-locketgold-dev-secret').update(payload).digest('base64url');
    const res = auth.verifyAdminToken(payload + '.' + sig);
    console.log(JSON.stringify(res));
  `;
  const env = { ...process.env };
  delete env.ADMIN_SECRET;
  delete env.ADMIN_PASSWORD;
  const out = execFileSync(process.execPath, ['-e', script], { env, encoding: 'utf8' });
  const parsed = JSON.parse(out.trim());
  assert.equal(parsed.ok, false);
  assert.equal(parsed.reason, 'not_configured');
});
