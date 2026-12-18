import { test, expect, ANON, hostInfo } from './helpers';

// Added languages (fi fr sv da lt lv it es pt de): render, own footer links, thirteen-language menu, path switching on staging,
// roots keep the host default, legal pages exist, no tehisaru.tv outside the footer.
const NEW = ['fi', 'fr', 'sv', 'da', 'lt', 'lv', 'it', 'es', 'pt', 'de'];
const ALL = ['et', 'en', 'fi', 'sv', 'da', 'fr', 'lt', 'lv', 'it', 'es', 'pt', 'de', 'ru'];

test.describe('[langs] six more languages', () => {
  test.use({ storageState: ANON });

  for (const l of NEW) {
    test(`/${l}/ renders with its own copy, footer links and thirteen-language menu`, async ({ page }) => {
      const res = await page.goto(`/${l}/`);
      expect(res!.status()).toBe(200);
      await expect(page.locator('html')).toHaveAttribute('lang', l);
      const f = page.locator('footer');
      await expect(f.locator('a[href="https://mistral.ai"]')).toHaveText('Mistral AI');
      await expect(f.locator('a[href="https://predictivelabs.ee"]')).toBeVisible();
      expect(await f.innerText()).not.toContain('Powered by Mistral AI');
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
      const codes = await page.locator('.langs a').evaluateAll(els => els.map(e => e.getAttribute('hreflang')));
      expect(codes.sort()).toEqual([...ALL].sort());
      // on a staging host the menu switches by path, never to another domain
      for (const h of await page.locator('.langs a').evaluateAll(els => els.map(e => e.getAttribute('href')!))) expect(h).toMatch(/^\/[a-z]{2}\//);
      // no sister-channel link above the footer, none in the call button area
      const top = await page.evaluate(() => document.body.innerHTML.split('<footer')[0]);
      expect(top.toLowerCase()).not.toContain('tehisaru.tv');
    });
    test(`/${l}/ legal pages and FAQ load`, async ({ request }) => {
      for (const p of ['terms', 'privacy', 'cookies', 'faq', 'story']) expect((await request.get(`/${l}/${p}`)).status(), p).toBe(200);
    });
  }

  test('roots still land on the host language and ignore cookie and Accept-Language', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    const r = await request.get('/', { maxRedirects: 0, headers: { 'Accept-Language': 'fi,fr;q=0.9', Cookie: 'jv_lang=fi' } });
    expect(r.status()).toBe(302);
    expect(r.headers()['location']).toBe(`/${lang}/`);
  });

  test('the old languages still work', async ({ request }) => {
    for (const l of ['et', 'en', 'ru']) expect((await request.get(`/${l}/`)).status()).toBe(200);
  });

  test('sitemap lists all thirteen languages', async ({ request }) => {
    const t = await (await request.get('/sitemap.xml')).text();
    for (const l of ALL) expect(t).toContain(`/${l}/`);
  });

  test('a parent can add a child with an added language', async ({ browser }, ti) => {
    test.skip(true, 'covered by the eval runs, which create children in every language');
  });
});
