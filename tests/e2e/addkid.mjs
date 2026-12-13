import { chromium } from '@playwright/test';
import fs from 'node:fs';
const [lang, name] = process.argv.slice(2);
const creds = Object.fromEntries(fs.readFileSync('/workspace/jouluvana-gifs/.demo-creds', 'utf8').trim().split('\n').map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const browser = await chromium.launch({ executablePath: '/usr/bin/google-chrome' });
const page = await (await browser.newContext({ baseURL: 'https://jouluvana.tv' })).newPage();
await page.goto('/' + lang + '/account/login');
await page.fill('input[name=email]', creds.email); await page.fill('input[name=password]', creds.password);
await Promise.all([page.waitForLoadState('networkidle'), page.locator('form button[type=submit], form input[type=submit]').first().click()]);
await page.goto('/' + lang + '/parents');
if (await page.locator('form[action$="/parents/unlock"]').count()) { await page.fill('form[action$="/parents/unlock"] input[type=password]', creds.password); await Promise.all([page.waitForLoadState('networkidle'), page.locator('form[action$="/parents/unlock"] button').first().click()]); await page.goto('/' + lang + '/parents'); }
const csrf = await page.locator('meta[name=csrf]').getAttribute('content');
const r = await page.request.post('/' + lang + '/parents/child', { form: { csrf, name, age: '6', language: lang, consent: 'yes' }, maxRedirects: 0 });
console.log('add child', r.status());
await page.goto('/' + lang + '/');
console.log((await page.locator('.kid').allInnerTexts()).map(t => t.replace(/\s+/g, ' ')).join(' | '));
await browser.close();
