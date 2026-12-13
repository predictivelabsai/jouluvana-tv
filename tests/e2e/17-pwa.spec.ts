import { test, expect, ANON, hostInfo, loadDemo } from './helpers';
import { Page } from '@playwright/test';

// Installable app (PWA): per-domain manifest, minimal service worker, optional mobile install link.
const WANT: Record<string, { name: string; start: string; lang: string }> = {
  'jouluvana.tv': { name: 'Jõuluvana.tv', start: '/et/', lang: 'et' },
  'talktosanta.tv': { name: 'Talk to Santa', start: '/en/', lang: 'en' },
};
const TXT: Record<string, { app: string; ios: string }> = {
  et: { app: 'Paigalda äpp', ios: 'Lisa avakuvale' },
  en: { app: 'Install the app', ios: 'Add to Home Screen' },
  ru: { app: 'Установить приложение', ios: 'Домой' },
};

async function kind(page: Page) {
  const ua = await page.evaluate(() => navigator.userAgent);
  const w = page.viewportSize()!.width;
  if (w >= 900) return 'desktop';
  if (/iPhone|iPad/.test(ua)) return 'ios';
  if (/Android/.test(ua)) return 'android';
  return 'other';
}
async function firePrompt(page: Page) {
  await page.evaluate(() => {
    const e: any = new Event('beforeinstallprompt');
    e.prompt = () => { (window as any).__installPrompted = true; };
    e.userChoice = Promise.resolve({ outcome: 'dismissed' });
    window.dispatchEvent(e);
  });
  await page.waitForTimeout(150);
}

test.describe('[pwa] installable app: manifest, service worker, install link', () => {
  test.use({ storageState: ANON });

  test('manifest is per domain, with 192/512 and maskable icons, and the host default start_url', async ({ page, request }, ti) => {
    const { host } = hostInfo(ti);
    const want = WANT[host];
    const r = await request.get('/manifest.webmanifest');
    expect(r.status()).toBe(200);
    expect(r.headers()['content-type']).toContain('application/manifest+json');
    const m = await r.json();
    if (want && !/staging/i.test(m.name)) {
      expect(m.name).toBe(want.name);
      expect(m.start_url).toBe(want.start);
      expect(m.lang).toBe(want.lang);
    } else {
      expect(m.start_url).toBe('/' + want.lang + '/');
    }
    expect(m.scope).toBe('/');
    expect(m.display).toBe('standalone');
    expect(m.short_name).toBeTruthy();
    const icons: any[] = m.icons || [];
    for (const [size, purpose] of [['192x192', 'any'], ['512x512', 'any'], ['192x192', 'maskable'], ['512x512', 'maskable']]) {
      const ic = icons.find(i => i.sizes === size && i.purpose === purpose);
      expect(ic, `icon ${size} ${purpose}`).toBeTruthy();
      const ir = await request.get(ic.src);
      expect(ir.status()).toBe(200);
      expect(ir.headers()['content-type']).toContain('image/png');
    }
    for (const l of ['et', 'en', 'ru']) {
      await page.goto('/' + l + '/');
      await expect(page.locator('link[rel=manifest]')).toHaveAttribute('href', '/manifest.webmanifest');
      await expect(page.locator('link[rel=apple-touch-icon]')).toHaveCount(1);
      await expect(page.locator('meta[name=apple-mobile-web-app-capable]')).toHaveAttribute('content', 'yes');
    }
    const apple = await request.get('/static/icons/apple-touch-icon.png');
    expect(apple.status()).toBe(200);
  });

  test('service worker is served, registers, and caches only /static/ files', async ({ page, request }, ti) => {
    const r = await request.get('/sw.js');
    expect(r.status()).toBe(200);
    expect(r.headers()['content-type']).toContain('javascript');
    const sw = await r.text();
    expect(sw).toContain('addEventListener("fetch"');
    expect(sw).toContain('/static/');
    await page.goto('/');
    const state = await page.evaluate(async () => {
      const reg = await navigator.serviceWorker.ready;
      const sw = reg.active;
      if (sw && sw.state !== 'activated') {
        await new Promise<void>(res => { const t = setTimeout(res, 10000); sw.addEventListener('statechange', () => { if (sw.state === 'activated' || sw.state === 'redundant') { clearTimeout(t); res(); } }); });
      }
      return sw ? sw.state + ' ' + reg.scope : 'none';
    });
    expect(state).toContain('activated');
    await page.reload();
    await page.goto('/' + hostInfo(ti).lang + '/privacy');
    await page.waitForTimeout(500);
    const cached = await page.evaluate(async () => {
      const out: string[] = [];
      for (const k of await caches.keys()) for (const q of await (await caches.open(k)).keys()) out.push(new URL(q.url).pathname);
      return out;
    });
    for (const p of cached) expect(p.startsWith('/static/'), 'cached ' + p).toBeTruthy();
    expect(await page.evaluate(() => !!navigator.serviceWorker.controller)).toBeTruthy();
  });

  test('install link: mobile only, translated, dismiss remembered, never on the call screen, never pushes Santa off screen', async ({ page, browser }, ti) => {
    const k = await kind(page);
    for (const l of ['et', 'en', 'ru']) {
      await page.goto('/' + l + '/');
      await page.evaluate(() => localStorage.removeItem('jv_install_dismissed'));
      await page.reload();
      await page.waitForTimeout(800);
      if (k === 'android') await firePrompt(page);
      const box = page.locator('#install');
      if (k === 'desktop' || k === 'other') {
        await firePrompt(page);
        await expect(box, l + ' desktop: no install link').toBeHidden();
        continue;
      }
      await expect(box, l + ' ' + k + ': install link visible').toBeVisible();
      const text = await box.innerText();
      expect(text).toContain(k === 'ios' ? TXT[l].ios : TXT[l].app);
      // below the first screen: Santa and the call button stay above the fold
      const vh = page.viewportSize()!.height;
      const cb = (await page.locator('.callbtn').first().boundingBox())!;
      expect(cb.y + cb.height, 'call button above the fold').toBeLessThanOrEqual(vh);
      const ib = (await box.boundingBox())!;
      expect(ib.y, 'install link starts at or below the bottom of the first screen').toBeGreaterThanOrEqual(vh - 1);
    }
    if (k === 'desktop' || k === 'other') return;
    const { lang } = hostInfo(ti);
    // dismiss is remembered
    await page.goto('/' + lang + '/');
    if (k === 'android') await firePrompt(page);
    await page.click('#install-x');
    await expect(page.locator('#install')).toBeHidden();
    await page.reload();
    await page.waitForTimeout(500);
    if (k === 'android') await firePrompt(page);
    await expect(page.locator('#install'), 'dismissed install link stays hidden').toBeHidden();

    // signed-in family: parents' area shows it, the child call screen never does
    const ua = await page.evaluate(() => navigator.userAgent);
    const ctx = await browser.newContext({ storageState: `.auth/${ti.project.metadata.target}-${ti.project.metadata.host}.json`, baseURL: new URL(page.url()).origin, userAgent: ua, viewport: page.viewportSize()!, isMobile: true, hasTouch: true });
    const p2 = await ctx.newPage();
    const demo = loadDemo(ti);
    await p2.goto('/' + lang + '/call/' + demo.kids[0].id);
    await p2.waitForTimeout(800);
    if (k === 'android') await firePrompt(p2);
    await expect(p2.locator('#install'), 'no install link on the child call screen').toHaveCount(0);
    await ctx.close();
  });

});

test.describe("[pwa] parents' area install link", () => {
  test('parents\' area shows the install link on phones', async ({ page }, ti) => {
    const k = await kind(page);
    test.skip(k === 'desktop' || k === 'other', 'mobile only');
    const { lang } = hostInfo(ti);
    await page.goto('/' + lang + '/parents');
    await page.evaluate(() => localStorage.removeItem('jv_install_dismissed'));
    await page.reload();
    await page.waitForTimeout(800);
    if (k === 'android') await firePrompt(page);
    await expect(page.locator('#install')).toBeVisible();
    await expect(page.locator('#call-screen')).toHaveCount(0);
  });
});
