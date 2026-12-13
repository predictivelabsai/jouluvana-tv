import { chromium } from '@playwright/test';
import fs from 'node:fs';
const lang = process.argv[2] || 'et';
const creds = Object.fromEntries(fs.readFileSync('/workspace/jouluvana-gifs/.demo-creds', 'utf8').trim().split('\n').map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const browser = await chromium.launch({ executablePath: '/usr/bin/google-chrome' });
const page = await (await browser.newContext({ baseURL: 'https://jouluvana.tv' })).newPage();
await page.goto('/' + lang + '/account/login');
await page.fill('input[name=email]', creds.email); await page.fill('input[name=password]', creds.password);
await Promise.all([page.waitForLoadState('networkidle'), page.locator('form button[type=submit], form input[type=submit]').first().click()]);
await page.goto('/' + lang + '/parents/calls');
if (await page.locator('form[action$="/parents/unlock"]').count()) { await page.fill('form[action$="/parents/unlock"] input[type=password]', creds.password); await Promise.all([page.waitForLoadState('networkidle'), page.locator('form[action$="/parents/unlock"] button').first().click()]); await page.goto('/' + lang + '/parents/calls'); }
const rows = await page.locator('.crow').evaluateAll(els => els.slice(0, 5).map(e => e.innerText.replace(/\s+/g, ' ').slice(0, 160)));
console.log(rows.join('\n'));
await page.goto('/' + lang + '/parents/gifts');
console.log('GIFTS:', (await page.locator('main').innerText()).replace(/\s+/g, ' ').slice(0, 600));
await browser.close();
