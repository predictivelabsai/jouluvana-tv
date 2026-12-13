import { test, expect, hostInfo, loadDemo, openParents, ANON, mainText, expectLanguage, isMobile } from './helpers';

test.describe('[parents] parents\' area tabs and guards', () => {
  test('children tab lists both kids, stats and the add-child form', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await openParents(page, lang, demo.password);
    await expect(page.locator('.kcard h3')).toHaveText(demo.kids.map(k => k.name));
    await expect(page.locator('.stats > div')).toHaveCount(4);
    await expect(page.locator('form[action$="/parents/child"]')).toBeVisible();
    await expect(page.locator('.kcard .chip.ok')).toHaveCount(2); // consent recorded
    await expect(page.locator('.ptabs a')).toHaveCount(4);
    await expect(page.locator('.ptabs a[aria-current=page]')).toHaveCount(1);
  });

  test('calls and transcripts tab renders (list or empty state)', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await openParents(page, lang, demo.password, '/parents/calls');
    await expect(page.locator('h2.ph2')).toBeVisible();
    await expect(page.locator('.clist .crow, .empty').first()).toBeVisible();
    await expect(page.locator('.ptabs a[aria-current=page]')).toHaveAttribute('href', new RegExp('/parents/calls$'));
  });

  test('wishes and gifts tab renders (wishes with buy links, or empty state)', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await openParents(page, lang, demo.password, '/parents/gifts');
    await expect(page.locator('h2.ph2')).toBeVisible();
    await expect(page.locator('.wishcard').first()).toBeVisible();
    for (const a of await page.locator('a.buy').all()) {
      await expect(a).toHaveAttribute('rel', /noopener/);
      await expect(a).toHaveAttribute('href', /^https:\/\//);
    }
    await expect(page.locator('section.card h2').last()).toBeVisible(); // letters section
  });

  test('settings tab: sign-in methods, lock, export, delete', async ({ page, request }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await openParents(page, lang, demo.password, '/parents/settings');
    await expect(page.locator('.methods li')).not.toHaveCount(0);
    await expect(page.locator('form[action$="/parents/lock"]')).toBeVisible();
    await expect(page.locator('form[action$="/account/logout"]')).toBeVisible();
    await expect(page.locator('form[action$="/parents/delete"]')).toBeVisible();
    await expect(page.locator('main')).toContainText(demo.email);
    const exp = await page.request.get(`/${lang}/parents/export`);
    expect(exp.status()).toBe(200);
    expect(await exp.text()).toContain(demo.kids[0].name);
  });

  test('child detail page renders', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await openParents(page, lang, demo.password, `/parents/child/${demo.kids[0].id}`);
    await expect(page.locator('main')).toContainText(demo.kids[0].name);
  });

  test('parents\' area follows the page language in et, en and ru', async ({ page }, ti) => {
    const demo = loadDemo(ti);
    for (const l of ['ru', 'et', 'en']) {
      await openParents(page, l, demo.password, '/parents/gifts');
      await expect(page.locator('html')).toHaveAttribute('lang', l);
      expectLanguage((await page.locator('.ptabs').innerText()) + ' ' + (await page.locator('h2.ph2').innerText()), l);
    }
  });

  test('tabs are reachable from the bottom tab bar', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await openParents(page, lang, demo.password);
    for (const tab of ['calls', 'gifts', 'settings']) {
      await page.locator(`.ptabs a[href$="/parents/${tab}"]`).click();
      await expect(page).toHaveURL(new RegExp(`/parents/${tab}$`));
      await expect(page.locator('.ptabs')).toBeVisible();
    }
    if (isMobile(ti)) {
      const box = await page.locator('.ptabs').boundingBox();
      const vh = page.viewportSize()!.height;
      expect(box!.y + box!.height, 'tab bar sits at the bottom of the phone screen').toBeGreaterThan(vh * 0.85);
    }
  });
});

test.describe('[guards] parents routes are guarded server-side', () => {
  test.use({ storageState: ANON });
  const GETS = ['/parents/calls', '/parents/gifts', '/parents/settings', '/parents/export', '/parents/child/anything', '/parents/call/anything'];

  test('logged out: GET parent routes redirect (302) to the gate', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    for (const p of GETS) {
      const res = await request.get(`/${lang}${p}`, { maxRedirects: 0 });
      expect(res.status(), p).toBe(302);
      expect(res.headers()['location'], p).toContain(`/${lang}/parents`);
      expect(res.headers()['cache-control'] || '', p).toContain('no-store');
    }
  });

  test('logged out: JSON/XHR and POST parent actions return 401', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    for (const p of GETS) {
      const res = await request.get(`/${lang}${p}`, { maxRedirects: 0, headers: { Accept: 'application/json' } });
      expect(res.status(), 'json ' + p).toBe(401);
    }
    for (const p of ['/parents/child', '/parents/lock', '/parents/delete']) {
      const res = await request.post(`/${lang}${p}`, { maxRedirects: 0, form: { name: 'x' } });
      expect(res.status(), 'POST ' + p).toBe(401);
    }
  });

  test('logged out: call screens and call APIs refuse', async ({ request }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    const page = await request.get(`/${lang}/call/${demo.kids[0].id}`, { maxRedirects: 0 });
    expect(page.status()).toBe(302);
    expect(page.headers()['location']).toContain('/account/login');
    for (const [m, p] of [['post', `/${lang}/call/${demo.kids[0].id}/start`], ['post', '/api/calls/x/turn'], ['post', '/api/calls/x/end'], ['get', '/api/calls/x/live'], ['get', '/api/calls/x/ws']] as const) {
      const res = await (request as any)[m](p, { maxRedirects: 0 });
      expect([302, 401, 403, 404], m + ' ' + p).toContain(res.status());
      expect(res.status(), m + ' ' + p + ' must never succeed').toBeGreaterThanOrEqual(300);
    }
  });

  test('a signed-in device without the unlock is also refused on parent routes (302 / 401)', async ({ browser }, ti) => {
    const { lang } = hostInfo(ti);
    const ctx = await browser.newContext({ baseURL: ti.project.use.baseURL, storageState: ti.project.use.storageState as string });
    const r1 = await ctx.request.get(`/${lang}/parents/gifts`, { maxRedirects: 0 });
    expect(r1.status()).toBe(302);
    const r2 = await ctx.request.get(`/${lang}/parents/export`, { maxRedirects: 0, headers: { Accept: 'application/json' } });
    expect(r2.status()).toBe(401);
    await ctx.close();
  });
});
