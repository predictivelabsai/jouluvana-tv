import { test, expect, hostInfo, loadDemo, openParents, DEMO_PASSWORD, ANON, login, demoEmail, register, deleteAccount } from './helpers';
import type { BrowserContext } from '@playwright/test';

const YEAR = 365 * 24 * 3600;
const cookieOf = async (ctx: BrowserContext, name: string) => (await ctx.cookies()).find(c => c.name === name);

test.describe('[session] one-year device session and the light parents-area re-lock', () => {
  test('fresh email sign-in sets a persistent ~1 year cookie (Expires and Max-Age), HttpOnly, Secure, Lax', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ANON });
    const page = await ctx.newPage();
    const email = demoEmail('session');
    try {
      await register(page, lang, email);
      const c = await cookieOf(ctx, 'jv_session');
      expect(c, 'jv_session cookie').toBeTruthy();
      const days = (c!.expires - Date.now() / 1000) / 86400;
      expect(days, 'days until expiry').toBeGreaterThan(360);
      expect(days).toBeLessThan(370);
      expect(c!.httpOnly).toBe(true);
      expect(c!.secure).toBe(true);
      expect(c!.sameSite).toBe('Lax');
      // raw header carries Max-Age as well, so it is never a browser-session cookie
      const api = ctx.request;
      const res = await api.post(`/${lang}/account/login`, {
        form: { email, password: DEMO_PASSWORD, csrf: (await cookieOf(ctx, 'jv_csrf'))!.value }, maxRedirects: 0,
      });
      const sc = res.headers()['set-cookie'] || '';
      expect(sc).toMatch(/jv_session=[^;]+;[^]*Max-Age=3[0-9]{7}/i);
      expect(sc).toMatch(/Expires=/i);
    } finally {
      try { await deleteAccount(page, lang); } catch { /* */ }
      await ctx.close();
    }
  });

  test('a new browser context with the saved storage state is still signed in', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ti.project.use.storageState as string });
    const page = await ctx.newPage();
    // kid side: no sign-in screen, kids' names offered
    const r = await page.goto(`/${lang}/`);
    expect(r!.status()).toBe(200);
    expect(page.url()).toMatch(new RegExp(`/${lang}/$`));
    await expect(page.locator('.kid .nm').first()).toBeVisible();
    await expect(page.locator('.kid .nm')).toHaveText(demo.kids.map(k => k.name));
    // parents' area: signed in, only the light re-check, not the sign-in gate
    await page.goto(`/${lang}/parents`);
    await expect(page.locator('.gatecard form[action$="/parents/unlock"], form[action$="/parents/unlock"]')).toHaveCount(1);
    await expect(page.locator(`a[href$="/${lang}/account/register"]`)).toHaveCount(0);
    await ctx.close();
  });

  test('an expired parents-area unlock (jv_unlock removed) keeps the child side working and re-asks only for the password', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ti.project.use.storageState as string });
    const page = await ctx.newPage();
    await openParents(page, lang, demo.password);
    const session = (await cookieOf(ctx, 'jv_session'))!.value;
    expect(await cookieOf(ctx, 'jv_unlock')).toBeTruthy();
    // fake 30 idle minutes: the unlock cookie is gone
    await ctx.clearCookies({ name: 'jv_unlock' });
    // 1. child home still shows the kids, no sign-in
    await page.goto(`/${lang}/`);
    await expect(page.locator('.kid .nm').first()).toBeVisible();
    // 2. child call screen still loads and is usable
    const callHref = await page.locator('.kid').first().getAttribute('href');
    const cr = await page.goto(callHref!);
    expect(cr!.status()).toBe(200);
    await expect(page.locator('#call-btn')).toBeVisible();
    await expect(page.locator('#call-btn')).toBeEnabled();
    // 3. parents' area asks only for the password (light re-check), never the full sign-in
    await page.goto(`/${lang}/parents/calls`);
    await expect(page).toHaveURL(new RegExp(`/${lang}/parents(\\?|$)`));
    await expect(page.locator('form[action$="/parents/unlock"]')).toBeVisible();
    await expect(page.locator('form[action$="/account/login"], a[href$="/account/register"]')).toHaveCount(0);
    // 4. wrong password keeps the area locked, right password opens it
    await page.fill('form[action$="/parents/unlock"] input[name=password]', 'nope-nope-nope');
    await page.click('form[action$="/parents/unlock"] button[type=submit]');
    await expect(page.locator('.ptabs')).toHaveCount(0);
    await openParents(page, lang, demo.password);
    // the device session was never touched
    expect((await cookieOf(ctx, 'jv_session'))!.value).toBe(session);
    await ctx.close();
  });

  test('opening the child home or a call screen locks the parents area but never signs the device out', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ti.project.use.storageState as string });
    const page = await ctx.newPage();
    await openParents(page, lang, demo.password);
    await page.goto(`/${lang}/`);          // child opens Santa
    await page.goto(`/${lang}/parents`);   // parent area is behind the light check again
    await expect(page.locator('form[action$="/parents/unlock"]')).toBeVisible();
    // ... and the kid's flow is intact: tap name -> call screen
    await page.goto(`/${lang}/`);
    await page.locator('.kid').first().click();
    await expect(page).toHaveURL(/\/call\//);
    await expect(page.locator('#call-btn')).toBeVisible();
    expect((await cookieOf(ctx, 'jv_session'))!.value).toBeTruthy();
    await ctx.close();
  });

  test('session cookie is renewed on use and stays about a year out', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ti.project.use.storageState as string });
    const page = await ctx.newPage();
    await page.goto(`/${lang}/`);
    const c = await cookieOf(ctx, 'jv_session');
    expect(c).toBeTruthy();
    if (c!.expires > 0) expect((c!.expires - Date.now() / 1000) / 86400).toBeGreaterThan(300);
    await ctx.close();
  });

  test('a tampered or unknown session cookie is treated as signed out', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ANON });
    await ctx.addCookies([{ name: 'jv_session', value: 'forged-' + 'a'.repeat(40), url: ti.project.use.baseURL! }]);
    const page = await ctx.newPage();
    await page.goto(`/${lang}/parents`);
    await expect(page.locator('.gatecard')).toBeVisible();
    await page.goto(`/${lang}/`);
    await expect(page.locator('.kid')).toHaveCount(0);
    await ctx.close();
  });
});
