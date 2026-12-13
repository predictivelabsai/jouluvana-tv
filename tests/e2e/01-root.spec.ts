import { test, expect, ANON, hostInfo } from './helpers';

test.use({ storageState: ANON });

const LANG_HEADERS = ['ru', 'en-GB', 'et', 'ru-RU,ru;q=0.9,en;q=0.5', 'en-US,en;q=0.9'];

function locationPath(loc: string | undefined): string {
  if (!loc) return '';
  return new URL(loc, 'https://x.invalid').pathname;
}

test.describe('[root] landing on the host default language', () => {
  for (const al of LANG_HEADERS) {
    test(`root ignores Accept-Language: ${al}`, async ({ request }, ti) => {
      const { lang } = hostInfo(ti);
      const res = await request.get('/', { maxRedirects: 0, headers: { 'Accept-Language': al } });
      expect(res.status(), 'root must be a temporary redirect, never 301/308').toBe(302);
      expect(locationPath(res.headers()['location'])).toBe(`/${lang}/`);
    });
  }

  test('stale language cookie jv_lang=ru does not move the root', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    for (const al of ['ru', 'en-GB', 'et']) {
      const res = await request.get('/', { maxRedirects: 0, headers: { Cookie: 'jv_lang=ru', 'Accept-Language': al } });
      expect(res.status()).toBe(302);
      expect(locationPath(res.headers()['location'])).toBe(`/${lang}/`);
    }
  });

  test('geo / IP hints do not change the target (London visitor)', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    const res = await request.get('/', {
      maxRedirects: 0,
      headers: { 'X-Forwarded-For': '81.2.69.142', 'CF-IPCountry': 'GB', 'Accept-Language': 'en-GB,en;q=0.9' },
    });
    expect(res.status()).toBe(302);
    expect(locationPath(res.headers()['location'])).toBe(`/${lang}/`);
  });

  test('root redirect is not cacheable and not permanent', async ({ request }) => {
    const res = await request.get('/', { maxRedirects: 0 });
    expect([301, 308], 'permanent redirects are cached by browsers').not.toContain(res.status());
    const cc = (res.headers()['cache-control'] || '').toLowerCase();
    expect(cc, 'Cache-Control').toMatch(/no-store|no-cache|max-age=0/);
    expect(res.headers()['expires'] || '', 'no far-future Expires').not.toMatch(/20(2[8-9]|[3-9]\d)/);
  });

  test('cookie-less sub-paths without a language also use the host default (302)', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    for (const p of ['/story', '/faq', '/privacy', '/parents']) {
      const res = await request.get(p, { maxRedirects: 0, headers: { 'Accept-Language': 'ru', Cookie: 'jv_lang=ru' } });
      expect(res.status(), p).toBe(302);
      expect(locationPath(res.headers()['location']), p).toBe(`/${lang}${p}`);
    }
  });

  test('a browser with ru locale and a stale ru cookie still lands on the default home', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const ctx = await browser.newContext({
      baseURL: ti.project.use.baseURL, locale: 'ru-RU', timezoneId: 'Europe/London',
      extraHTTPHeaders: { 'Accept-Language': 'ru-RU,ru;q=0.9' },
    });
    await ctx.addCookies([{ name: 'jv_lang', value: 'ru', url: ti.project.use.baseURL! }]);
    const page = await ctx.newPage();
    await page.goto('/');
    await expect(page).toHaveURL(new RegExp(`/${lang}/$`));
    await expect(page.locator('html')).toHaveAttribute('lang', lang);
    await ctx.close();
  });

  test('explicit /ru/ is Russian, and does not stick to the root afterwards', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const r = await page.goto('/ru/');
    expect(r!.status()).toBe(200);
    await expect(page.locator('html')).toHaveAttribute('lang', 'ru');
    await page.goto('/');
    await expect(page).toHaveURL(new RegExp(`/${lang}/$`));
    await expect(page.locator('html')).toHaveAttribute('lang', lang);
  });

  test('default-language home is served as 200 with the right html lang', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const r = await page.goto(`/${lang}/`);
    expect(r!.status()).toBe(200);
    await expect(page.locator('html')).toHaveAttribute('lang', lang);
    // the other host's default language is still reachable explicitly
    const other = lang === 'et' ? 'en' : 'et';
    expect((await page.goto(`/${other}/`))!.status()).toBe(200);
  });
});
