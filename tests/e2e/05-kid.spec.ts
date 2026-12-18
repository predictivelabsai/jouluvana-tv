import { test, expect, hostInfo, loadDemo, csrfOf, expectLanguage, ANON, mainText } from './helpers';

test.describe('[kid] child flow: names, call screen, start/end wiring, subtitles toggle', () => {
  test('child home shows the kids to tap, with no sign-in or parent UI, and Santa first', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    const r = await page.goto(`/${lang}/`);
    expect(r!.status()).toBe(200);
    expect(new URL(page.url()).pathname).toBe(`/${lang}/`);
    await expect(page.locator('.santa-img').first()).toBeVisible();
    await expect(page.locator('.kid .nm')).toHaveText(demo.kids.map(k => k.name));
    await expect(page.locator('form[action$="/parents/unlock"], input[type=password], .ptabs, .stats')).toHaveCount(0);
    // sister-channel link belongs in the footer / parents area only, never on child screens
    await expect(page.locator('a[href*="tehisaru.tv"]')).toHaveCount(0);
    const html = await page.content();
    expect(html).not.toContain(demo.email);
  });

  test('tapping a name reaches that child\'s call screen', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.goto(`/${lang}/`);
    await page.locator('.kid', { hasText: demo.kids[1].name }).click();
    await expect(page).toHaveURL(new RegExp(`/${lang}/call/${demo.kids[1].id}`));
    await expect(page.locator('#santa-poster')).toBeVisible();
    await expect(page.locator('.whochip')).toContainText(demo.kids[1].name);
    await expect(page.locator('#call-btn')).toBeEnabled();
    await expect(page.locator('a[href*="tehisaru.tv"]')).toHaveCount(0);
    await expect(page.locator('form[action$="/parents/unlock"]')).toHaveCount(0);
  });

  test('call button POSTs to the start API with the CSRF token (mocked: no call is created)', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    let seen: { url: string; csrf: string | undefined; accept: string | undefined } | null = null;
    await page.route('**/call/*/start', async route => {
      const rq = route.request();
      seen = { url: rq.url(), csrf: rq.headers()['x-csrf'], accept: rq.headers()['accept'] };
      await route.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: 'e2e mock: no call started' }) });
    });
    await page.goto(`/${lang}/call/${demo.kids[0].id}`);
    const csrf = await csrfOf(page);
    await page.click('#call-btn');
    await expect.poll(() => seen, { timeout: 8000 }).not.toBeNull();
    expect(seen!.url).toContain(`/${lang}/call/${demo.kids[0].id}/start`);
    expect(seen!.csrf).toBe(csrf);
    expect(seen!.accept).toContain('application/json');
    // the UI recovers and shows the message instead of hanging
    await expect(page.locator('#live-status')).toContainText('e2e mock');
    await expect(page.locator('#call-btn')).toBeEnabled();
  });

  test('call screen language follows the page language (ru is Russian, et is Estonian, en is English)', async ({ page }, ti) => {
    const demo = loadDemo(ti);
    for (const l of ['ru', 'et', 'en']) {
      await page.goto(`/${l}/call/${demo.kids[0].id}`);
      await expect(page.locator('html')).toHaveAttribute('lang', l);
      const label = await page.locator('#call-btn').innerText();
      const busy = (await page.locator('#call-screen').getAttribute('data-busy')) || '';
      if (l === 'ru') expectLanguage(label + ' ' + busy, 'ru'); else expect(label + busy).not.toMatch(/[\u0400-\u04FF]/);
    }
  });

  test('another family\'s child id is a 404 and the start API refuses without a session', async ({ page, browser }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    expect((await page.goto(`/${lang}/call/not-a-real-child`))!.status()).toBe(404);
    const anon = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ANON });
    const res = await anon.request.post(`/${lang}/call/${demo.kids[0].id}/start`, { headers: { Accept: 'application/json' }, maxRedirects: 0 });
    expect([302, 401, 403]).toContain(res.status());
    const api = await anon.request.post('/api/calls/anything/turn', { data: { text: 'hi' }, maxRedirects: 0 });
    expect([401, 403, 404]).toContain(api.status());
    await anon.close();
  });

  test('subtitle toggle exists on the call screen, is on by default and toggles captions', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.goto(`/${lang}/call/${demo.kids[0].id}`);
    const cc = page.locator('#cc-btn');
    await expect(cc, 'subtitle toggle (#cc-btn) is not deployed on this target').toBeVisible();
    await expect(cc).toHaveAttribute('aria-pressed', 'true');
    await cc.click();
    await expect(cc).toHaveAttribute('aria-pressed', 'false');
    expect(await page.evaluate(() => localStorage.getItem('jv_cc'))).toBe('0');
    await page.reload();
    await expect(page.locator('#cc-btn')).toHaveAttribute('aria-pressed', 'false');
    await page.locator('#cc-btn').click();
    await expect(page.locator('#cc-btn')).toHaveAttribute('aria-pressed', 'true');
    expect(await page.evaluate(() => localStorage.getItem('jv_cc'))).toBe('1');
    // label is in the page language
    const label = await page.locator('#cc-btn span').innerText();
    expect(label.length).toBeGreaterThan(2);
  });

  test('subtitle toggle label is localised', async ({ page }, ti) => {
    const demo = loadDemo(ti);
    const labels: string[] = [];
    for (const l of ['et', 'en', 'ru']) {
      await page.goto(`/${l}/call/${demo.kids[0].id}`);
      labels.push((await page.locator('#cc-btn span').innerText()).trim());
    }
    expect(new Set(labels).size).toBe(3);
  });
});
