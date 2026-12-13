// One short real hands-free call on prod with the demo account and a fake microphone playing a prepared Estonian clip.
// Usage: KID=Probe node handsfree-call.mjs <laptop|iphone|pixel> <out-prefix> [wav]
import { chromium, devices } from '@playwright/test';
import fs from 'node:fs';
const [profile, out, wav = '/workspace/jouluvana-callfix/wish-et-2turns.wav'] = process.argv.slice(2);
const creds = Object.fromEntries(fs.readFileSync('/workspace/jouluvana-gifs/.demo-creds', 'utf8').trim().split('\n').map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const dev = profile === 'iphone' ? devices['iPhone 13'] : profile === 'pixel' ? devices['Pixel 7'] : { viewport: { width: 1366, height: 768 } };
const browser = await chromium.launch({ executablePath: '/usr/bin/google-chrome', args: ['--no-sandbox', '--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', '--use-file-for-fake-audio-capture=' + wav + '%noloop', '--autoplay-policy=no-user-gesture-required'] });
const ctx = await browser.newContext({ ...dev, baseURL: 'https://jouluvana.tv', permissions: ['microphone'] });
const page = await ctx.newPage();
if (process.env.NOAEC) await page.addInitScript(() => { const md = navigator.mediaDevices; const o = md.getUserMedia.bind(md); md.getUserMedia = (c) => o({ audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: false, channelCount: 1 } }); });
await page.addInitScript(() => {
  window.__dbg = { sent: 0, recv: [], t0: Date.now() };
  window.__lvl = {};
  const og = AnalyserNode.prototype.getByteTimeDomainData;
  AnalyserNode.prototype.getByteTimeDomainData = function (arr) { og.call(this, arr); let m = 0; for (let i = 0; i < arr.length; i++) { const v = Math.abs(arr[i] - 128); if (v > m) m = v; } const k = Math.floor((Date.now() - window.__dbg.t0) / 1000); window.__lvl[k] = Math.max(window.__lvl[k] || 0, m); };
  const os = WebSocket.prototype.send;
  WebSocket.prototype.send = function (d) { try { if (typeof d === 'string' && d.indexOf('"audio"') > 0 && d.indexOf('"type":"audio"') > 0) { window.__dbg.sent++; const j = JSON.parse(d); const bin = atob(j.audio); let m = 0; for (let i = 0; i + 1 < bin.length; i += 2) { let v = bin.charCodeAt(i) | (bin.charCodeAt(i + 1) << 8); if (v > 32767) v -= 65536; if (Math.abs(v) > m) m = Math.abs(v); } const k = Math.floor((Date.now() - window.__dbg.t0) / 1000); (window.__pk = window.__pk || {})[k] = Math.max((window.__pk[k] || 0), m); window.__sr = j.sample_rate; window.__n = bin.length / 2; } } catch (e) {} return os.apply(this, arguments); };
  const oa = EventTarget.prototype.addEventListener;
  const wsProto = WebSocket.prototype;
  const desc = Object.getOwnPropertyDescriptor(wsProto, 'onmessage');
  Object.defineProperty(wsProto, 'onmessage', { set(fn) { desc.set.call(this, (m) => { try { const j = JSON.parse(m.data); window.__dbg.recv.push(((Date.now() - window.__dbg.t0) / 1000).toFixed(0) + ':' + j.type + (j.text ? '=' + String(j.text).slice(0, 40) : '')); } catch (e) {} return fn(m); }); }, get() { return desc.get.call(this); } });
});
const res = { profile }; const T0 = Date.now(); const t = () => Math.round((Date.now() - T0) / 100) / 10;
page.on('console', m => { if (m.type() === 'error') console.error('CONSOLE', m.text().slice(0, 150)); });
page.on('response', r => { if (/\/start$|\/end$/.test(r.url())) console.error(t(), 'RESP', r.status(), r.url().replace(/.*jouluvana.tv/, '').replace(/[0-9a-f]{32}/g, '<id>')); });
const tap = (sel) => dev.hasTouch ? page.tap(sel) : page.click(sel);
try {
  await page.goto('/et/account/login');
  await page.fill('input[name=email]', creds.email); await page.fill('input[name=password]', creds.password);
  await Promise.all([page.waitForLoadState('networkidle'), page.locator('form button[type=submit]').first().click()]);
  await page.goto('/et/');
  await page.evaluate(() => localStorage.setItem('jv_cc', '1'));
  await page.locator('.kid', { has: page.locator('.nm', { hasText: new RegExp('^' + (process.env.KID || 'Probe') + '$') }) }).click();
  await page.waitForURL('**/call/*');
  res.muteButton = await page.locator('#mute-btn').count();
  res.typeHidden = await page.locator('#type-btn').isHidden();
  await page.screenshot({ path: out + '-1-idle.png' });
  const [sr] = await Promise.all([page.waitForResponse(r => /\/start$/.test(r.url()), { timeout: 10000 }), tap('#call-btn')]);
  res.start = sr.status(); if (sr.status() !== 200) throw new Error('start refused ' + sr.status() + ' ' + (await sr.text()).slice(0, 160));
  try { await page.waitForFunction(() => { const v = document.getElementById('santa-video'); return v && v.videoWidth > 0 && !v.paused; }, null, { timeout: 12000 }); res.video = t(); } catch { res.video = false; }
  await page.screenshot({ path: out + '-2-connected.png' });
  res.hangVisible = await page.locator('#hang-btn').isVisible();
  res.muteAfter = await page.locator('#mute-btn').count();
  // wait, pressing nothing, for two spoken turns: greeting + (child, Santa) x 2
  const deadline = Date.now() + (+process.env.WAIT || 75) * 1000; let lines = [], shot = false;
  while (Date.now() < deadline) {
    lines = await page.$$eval('#call-lines li', els => els.map(e => e.className + ': ' + e.textContent.trim().replace(/\s+/g, ' ').slice(0, 90)));
    const child = lines.filter(l => l.startsWith('child')).length, santa = lines.filter(l => l.startsWith('santa')).length;
    if (!shot && child >= 1 && santa >= 2) { await page.screenshot({ path: out + '-3-turn1.png' }); shot = true; }
    if (child >= 2 && santa >= 3) break;
    await page.waitForTimeout(1000);
  }
  res.turnsAt = t(); res.lines = lines;
  res.dbg = await page.evaluate(() => ({ sent: window.__dbg.sent, recv: window.__dbg.recv.slice(0, 40), pk: Object.entries(window.__pk || {}).map(([k, v]) => k + ':' + v).join(' '), sr: window.__sr, n: window.__n, lvl: Object.entries(window.__lvl).map(([k, v]) => k + ':' + v).join(' ') }));
  await page.waitForTimeout(2500);
  await page.screenshot({ path: out + '-4-turn2.png' });
  await Promise.all([page.waitForURL(u => !/\/call\//.test(u.pathname), { timeout: 6000 }).catch(() => {}), tap('#hang-btn').catch(() => {})]);
  res.seconds = t();
} catch (e) { res.error = e.message.slice(0, 220); await page.screenshot({ path: out + '-error.png' }).catch(() => {}); }
await browser.close();
console.log(JSON.stringify(res, null, 1));
