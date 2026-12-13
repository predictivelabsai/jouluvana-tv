// One short real call on prod with the demo account, subtitles on. Usage: node realcall.mjs <et|ru> <out.png>
import { chromium, devices } from '@playwright/test';
import fs from 'node:fs';
const [lang, out] = process.argv.slice(2);
const creds = Object.fromEntries(fs.readFileSync('/workspace/jouluvana-gifs/.demo-creds', 'utf8').trim().split('\n').map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const WISH = { et: 'Ma soovin punast jalgratast.', ru: 'Я хочу красный велосипед.' };
const browser = await chromium.launch({ executablePath: '/usr/bin/google-chrome', args: ['--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream', '--autoplay-policy=no-user-gesture-required'] });
const ctx = await browser.newContext({ ...devices['iPhone 13'], baseURL: 'https://jouluvana.tv', permissions: ['microphone', 'camera'] });
const page = await ctx.newPage();
const res = { lang };
const T0 = Date.now(); const lg = (m) => console.error(((Date.now() - T0) / 1000).toFixed(1), m); page.on('close', () => lg('PAGE CLOSED')); page.on('framenavigated', f => { if (f === page.mainFrame()) lg('NAV ' + f.url().replace(/.*jouluvana.tv/, '')); }); page.on('crash', () => console.error('PAGE CRASH'));
page.on('response', r => { if (/\/start$|\/end$|live/.test(r.url())) console.error('RESP', r.status(), r.url().replace(/.*jouluvana.tv/, '')); });
page.on('console', m => { if (m.type() === 'error') console.error('CONSOLE', m.text().slice(0, 150)); });
if (process.env.DRY) await page.route('**/call/*/start', r => r.fulfill({ status: 409, contentType: 'application/json', body: '{"error":"dry"}' }));
try {
  await page.goto('/' + lang + '/account/login');
  await page.fill('input[name=email]', creds.email);
  await page.fill('input[name=password]', creds.password);
  await Promise.all([page.waitForLoadState('networkidle'), page.locator('form button[type=submit], form input[type=submit]').first().click()]);
  await page.goto('/' + lang + '/');
  await page.evaluate(() => localStorage.setItem('jv_cc', '1'));
  await (process.env.KID ? page.locator('.kid', { hasText: process.env.KID }) : page.locator('.kid').first()).click();
  await page.waitForURL('**/call/*');
  res.callUrl = page.url().replace(/.*\/call\//, '');
  res.ccPressed = await page.locator('#cc-btn').getAttribute('aria-pressed');
  if (res.ccPressed !== 'true') { await page.click('#cc-btn'); res.ccPressed = await page.locator('#cc-btn').getAttribute('aria-pressed'); }
  const t0 = Date.now();
  lg('click call'); const [sr] = await Promise.all([page.waitForResponse(r => /\/start$/.test(r.url()), { timeout: 8000 }), page.click('#call-btn')]); res.start = sr.status(); if (sr.status() !== 200) throw new Error('start refused ' + sr.status() + ' ' + (await sr.text()).slice(0, 120));
  try { await page.waitForFunction(() => { const v = document.getElementById('santa-video'); return v && v.videoWidth > 0 && !v.paused; }, null, { timeout: 9000 }); res.video = true; } catch { res.video = false; }
  await page.click('#type-btn').catch(() => {});
  await page.fill('#text-form input[name=text]', WISH[lang], { timeout: 3000 }).catch(e => res.typeErr = e.message.slice(0, 80));
  await page.press('#text-form input[name=text]', 'Enter').catch(() => {});
  const greet = (await page.locator('#cap-santa').textContent().catch(() => '')).trim();
  res.greetCaption = greet.slice(0, 60);
  await page.click('#type-btn').catch(() => {}); // close the typing panel so the captions show
  try { await page.waitForFunction((g) => { const s = (document.getElementById('cap-santa')?.textContent || '').trim(); return s.length > 3 && s !== g; }, greet, { timeout: Math.max(1000, 16500 - (Date.now() - t0)) }); res.replyCaption = true; } catch { res.replyCaption = false; }
  await page.waitForTimeout(300);
  res.capYou = (await page.locator('#cap-you').textContent().catch(() => '')).trim().slice(0, 80);
  res.capSanta = (await page.locator('#cap-santa').textContent().catch(() => '')).trim().slice(0, 120);
  res.capsVisible = await page.locator('#caps').isVisible().catch(() => false);
  await page.screenshot({ path: out });
  await Promise.all([page.waitForURL(u => !/\/call\//.test(u.pathname), { timeout: 5000 }).catch(() => {}), page.click('#hang-btn').catch(() => {})]);
  res.seconds = Math.round((Date.now() - t0) / 100) / 10;
} catch (e) { res.error = e.message.slice(0, 200); await page.screenshot({ path: out }).catch(() => {}); }
await browser.close();
console.log(JSON.stringify(res));
