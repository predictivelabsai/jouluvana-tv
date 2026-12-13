import { test, expect, ANON, hostInfo, openMenu, expectLanguage, mainText } from './helpers';

test.use({ storageState: ANON });

const SLUGS = ['terms', 'privacy', 'cookies'];

test.describe('[legal] terms, privacy and cookie policy in et / en / ru', () => {
  for (const l of ['et', 'en', 'ru']) {
    test(`/${l}: menu links terms, privacy and cookies; each page is 200 and in ${l}`, async ({ page }) => {
      await page.goto(`/${l}/`);
      await openMenu(page);
      for (const s of SLUGS) {
        const link = page.locator(`#menu-panel a[href="/${l}/${s}"]`);
        await expect(link, `menu link /${l}/${s}`).toHaveCount(1);
        await expect(link).toBeVisible();
      }
      const titles = new Set<string>();
      for (const s of SLUGS) {
        const res = await page.goto(`/${l}/${s}`);
        expect(res!.status(), s).toBe(200);
        await expect(page.locator('html')).toHaveAttribute('lang', l);
        const h1 = (await page.locator('h1').first().innerText()).trim();
        expect(h1.length).toBeGreaterThan(3);
        titles.add(h1);
        const text = await mainText(page);
        expect(text.length, s + ' has substantial text').toBeGreaterThan(1500);
        expectLanguage(text.slice(0, 3000), l);
        expect(text, 'names the operator').toContain('Predictive Labs');
      }
      expect(titles.size, 'three distinct pages').toBe(3);
    });
  }

  test('privacy covers children, parental consent, transcripts and processors; terms mention the service', async ({ page }) => {
    await page.goto('/en/privacy');
    const t = (await mainText(page)).toLowerCase();
    for (const w of ['parent', 'consent', 'transcript', 'mistral', 'liveavatar', 'delete']) expect(t, w).toContain(w);
    await page.goto('/en/terms');
    expect((await mainText(page)).toLowerCase()).toContain('santa');
    await page.goto('/en/cookies');
    expect((await mainText(page)).toLowerCase()).toContain('jv_session');
  });

  test('legal links are in the footer too, and keep the page language', async ({ page }) => {
    for (const l of ['et', 'en', 'ru']) {
      await page.goto(`/${l}/`);
      for (const s of SLUGS) await expect(page.locator(`footer a[href="/${l}/${s}"]`), `footer ${l}/${s}`).toHaveCount(1);
    }
  });

  test('legal pages are in the sitemap and are not redirected away', async ({ request }, ti) => {
    const res = await request.get('/sitemap.xml');
    expect(res.status()).toBe(200);
    const xml = await res.text();
    for (const s of SLUGS) expect(xml, s).toContain(`/${s}`);
    for (const l of ['et', 'en', 'ru']) for (const s of SLUGS) {
      const r = await request.get(`/${l}/${s}`, { maxRedirects: 0 });
      expect(r.status(), `${l}/${s}`).toBe(200);
    }
  });
});
