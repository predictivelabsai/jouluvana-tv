import { expect, test as base, Page, TestInfo } from '@playwright/test';
import * as fs from 'fs';

export const CYRILLIC = /[\u0400-\u04FF]/g;
export const ANON = { cookies: [], origins: [] };
// Password for the throwaway e2e parents. Never hardcode it: set DEMO_PASSWORD in the environment
// (the staging runners read it from the demo creds file).
function demoPassword(): string {
  const pw = process.env.DEMO_PASSWORD;
  if (!pw) throw new Error('DEMO_PASSWORD is not set: export it before running the e2e tests (see tests/README.md).');
  return pw;
}
export const DEMO_PASSWORD = demoPassword();

export type Demo = { email: string; password: string; host: string; kids: { id: string; name: string }[] };
export type Meta = { host: string; hostname: string; lang: string; target: 'prod' | 'staging' };

export function hostInfo(ti: TestInfo): Meta {
  return ti.project.metadata as Meta;
}
export const isMobile = (ti: TestInfo) => ti.project.name.endsWith(':mobile');
export const isStaging = (ti: TestInfo) => hostInfo(ti).target === 'staging';
export const stateKey = (m: Meta) => `${m.target}-${m.host}`;

export function demoEmail(tag: string) {
  // The "e2e-...@example.com" shape is what the server's PurgeE2E sweep matches (PURGE_E2E_ACCOUNTS=1).
  return `e2e-demo-${tag}-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}@example.com`;
}

export function loadDemo(ti: TestInfo): Demo {
  return JSON.parse(fs.readFileSync(`.auth/${stateKey(hostInfo(ti))}.meta.json`, 'utf8'));
}

/** Register a demo parent through the UI. Leaves the page on the parents dashboard. */
export async function register(page: Page, lang: string, email: string, password = DEMO_PASSWORD) {
  await page.goto(`/${lang}/account/register`);
  await page.fill('input[name=email]', email);
  await page.fill('input[name=password]', password);
  await page.fill('input[name=password2]', password);
  await Promise.all([page.waitForURL(/\/parents/), page.click('form:not(.minor) button[type=submit]')]);
}

export async function login(page: Page, lang: string, email: string, password = DEMO_PASSWORD) {
  await page.goto(`/${lang}/account/login`);
  await page.fill('input[name=email]', email);
  await page.fill('form:not(.minor) input[name=password]', password);
  await Promise.all([page.waitForURL(/\/parents/), page.click('form:not(.minor) button[type=submit]')]);
}

export async function addChild(page: Page, lang: string, name: string, age: string, childLang: string) {
  await page.goto(`/${lang}/parents`);
  const f = 'form[action$="/parents/child"]';
  await page.fill(f + ' input[name=name]', name);
  await page.fill(f + ' input[name=age]', age);
  await page.selectOption(f + ' select[name=language]', childLang);
  await page.check(f + ' input[name=consent]');
  await Promise.all([page.waitForURL(/\/parents/), page.click(f + ' button[type=submit]')]);
}

export async function kidIds(page: Page, lang: string) {
  await page.goto(`/${lang}/parents`);
  const kids: { id: string; name: string }[] = [];
  for (const a of await page.locator('.kcard').all()) {
    const href = (await a.locator('a.btn').getAttribute('href')) || '';
    kids.push({ id: href.split('/').pop()!, name: (await a.locator('h3').innerText()).trim() });
  }
  return kids;
}

/** Open the parents' area: if the device is signed in but locked, answer the light password re-check. */
export async function openParents(page: Page, lang: string, password = DEMO_PASSWORD, path = '/parents') {
  await page.goto(`/${lang}${path}`);
  const unlock = page.locator('form[action$="/parents/unlock"]');
  if (await unlock.count()) {
    await page.fill('form[action$="/parents/unlock"] input[name=password]', password);
    await Promise.all([page.waitForLoadState('load'), page.click('form[action$="/parents/unlock"] button[type=submit]')]);
    if (!page.url().includes(path)) await page.goto(`/${lang}${path}`);
  }
  await expect(page.locator('.ptabs')).toBeVisible();
}

export async function deleteAccount(page: Page, lang: string, password = DEMO_PASSWORD) {
  await openParents(page, lang, password, '/parents/settings');
  await page.check('form[action$="/parents/delete"] input[name=confirm]');
  await Promise.all([page.waitForLoadState('load'), page.click('form[action$="/parents/delete"] button[type=submit]')]);
}

export async function openMenu(page: Page) {
  const d = page.locator('#site-menu');
  if (!(await d.evaluate((e: HTMLDetailsElement) => e.open))) await page.locator('#site-menu > summary').click();
  await expect(page.locator('#menu-panel')).toBeVisible();
}

export function cyrillicShare(text: string): number {
  const letters = text.match(/\p{L}/gu) || [];
  const cyr = text.match(CYRILLIC) || [];
  return letters.length ? cyr.length / letters.length : 0;
}

export async function mainText(page: Page) {
  return (await page.locator('main#content').innerText()).trim();
}

/** Assert that visible page text really is in the given language (cheap, script- and word-based). */
export function expectLanguage(text: string, lang: string) {
  const share = cyrillicShare(text);
  if (lang === 'ru') expect(share, 'Cyrillic share of letters').toBeGreaterThan(0.5);
  else expect(share, 'Cyrillic share of letters').toBeLessThan(0.05);
  // brand names (Jõuluvana, Predictive Labs OÜ, Rävala) are Estonian on every page, so test stop-words instead
  if (lang === 'et') expect(text).toMatch(/[äõöü]|\b(ja|on|ei|sa|kui|oma|ole|või|helista|lapsed|kõned|kingitused|seaded|jõuluvana)\b/i);
  if (lang === 'en') {
    expect(text).toMatch(/\b(the|and|you|your|to|of|call|santa|children|calls|gifts|settings|wishes?|parents?)\b/i);
    expect((text.match(/\b(ja|ning|või|oled|sinu)\b/gi) || []).length, 'Estonian stop-words on an English page').toBeLessThan(3);
  }
}

// ---- call API (same endpoints the call page uses) ----
export async function csrfOf(page: Page): Promise<string> {
  const c = await page.locator('meta[name=csrf]').getAttribute('content');
  return c || '';
}
export async function startCallApi(page: Page, lang: string, childId: string, csrf: string) {
  const res = await page.request.post(`/${lang}/call/${childId}/start`, {
    headers: { Accept: 'application/json', 'X-CSRF': csrf }, form: { csrf }, maxRedirects: 0,
  });
  let json: any = null;
  try { json = await res.json(); } catch { /* not json */ }
  return { status: res.status(), json };
}
export async function turnApi(page: Page, callId: string, text: string, csrf: string) {
  const res = await page.request.post(`/api/calls/${callId}/turn`, { headers: { 'X-CSRF': csrf }, data: { text }, maxRedirects: 0 });
  let json: any = null;
  try { json = await res.json(); } catch { /* */ }
  return { status: res.status(), json };
}
export async function endCallApi(page: Page, callId: string, csrf: string) {
  const res = await page.request.post(`/api/calls/${callId}/end`, { headers: { 'X-CSRF': csrf }, maxRedirects: 0 });
  return res.status();
}

/** Fresh demo parent + children in this browser context. Returns ids and a cleanup function. */
export async function freshParent(page: Page, ti: TestInfo, tag: string, kidNames: string[]) {
  const { lang } = hostInfo(ti);
  const email = demoEmail(tag);
  await register(page, lang, email);
  for (const n of kidNames) await addChild(page, lang, n, '6', lang);
  const kids = await kidIds(page, lang);
  const cleanup = async () => { try { await deleteAccount(page, lang); } catch (e) { console.log('cleanup failed for', email, String(e).slice(0, 120)); } };
  return { email, kids, cleanup };
}

export const test = base;
export { expect };
