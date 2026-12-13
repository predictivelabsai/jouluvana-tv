import { test, expect, ANON, hostInfo, register, login, demoEmail, deleteAccount, DEMO_PASSWORD, isMobile } from './helpers';

test.use({ storageState: ANON });

test.describe('[signin] parent sign-in: email and password', () => {
  test('logged-out parents entry is a gate with sign-in and create-account', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const r = await page.goto(`/${lang}/parents`);
    expect(r!.status()).toBe(200);
    await expect(page.locator('.gatecard')).toBeVisible();
    await expect(page.locator(`a[href$="/${lang}/account/login"]`).first()).toBeVisible();
    await expect(page.locator(`a[href$="/${lang}/account/register"]`).first()).toBeVisible();
    await expect(page.locator('.ptabs')).toHaveCount(0);
  });

  test('register, sign out, sign in again; wrong password is refused', async ({ page, context }, ti) => {
    test.skip(isMobile(ti) && false, '');
    const { lang } = hostInfo(ti);
    const email = demoEmail('signin');
    try {
      await register(page, lang, email);
      await expect(page.locator('.ptabs')).toBeVisible();
      expect((await context.cookies()).some(c => c.name === 'jv_session')).toBe(true);
      // sign out from settings
      await page.goto(`/${lang}/parents/settings`);
      await Promise.all([page.waitForLoadState('load'), page.click('form[action$="/account/logout"] button')]);
      expect((await context.cookies()).some(c => c.name === 'jv_session' && c.value)).toBe(false);
      await page.goto(`/${lang}/parents`);
      await expect(page.locator('.gatecard')).toBeVisible();
      // wrong password
      await page.goto(`/${lang}/account/login`);
      await page.fill('input[name=email]', email);
      await page.fill('form:not(.minor) input[name=password]', 'Wrong-pass-0000!');
      await page.click('form:not(.minor) button[type=submit]');
      await expect(page.locator('.error[role=alert]')).toBeVisible();
      expect((await context.cookies()).some(c => c.name === 'jv_session' && c.value)).toBe(false);
      // right password
      await login(page, lang, email);
      await expect(page.locator('.ptabs')).toBeVisible();
    } finally {
      try { await deleteAccount(page, lang); } catch { /* account may not exist */ }
    }
  });

  test('registration validates: mismatched passwords and duplicate email are refused', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    await page.goto(`/${lang}/account/register`);
    await page.fill('input[name=email]', demoEmail('mismatch'));
    await page.fill('input[name=password]', DEMO_PASSWORD);
    await page.fill('input[name=password2]', DEMO_PASSWORD + 'x');
    await page.click('form:not(.minor) button[type=submit]');
    await expect(page.locator('.error[role=alert]')).toBeVisible();
    await expect(page).not.toHaveURL(/\/parents/);
  });
});

test.describe('[signin] Google sign-in (stops at accounts.google.com; a full Google login needs real credentials)', () => {
  for (const path of ['account/login', 'account/register', 'parents']) {
    test(`"Continue with Google" button with the official multicolour G on /${path}`, async ({ page }, ti) => {
      const { lang } = hostInfo(ti);
      await page.goto(`/${lang}/${path}`);
      const btn = page.locator('a.gbtn').first();
      await expect(btn, 'Google is not enabled on this target (GOOGLE_CLIENT_ID unset)').toBeVisible();
      await expect(btn).toContainText(/Google/);
      await expect(btn).toHaveAttribute('href', /\/auth\/google\/start/);
      const fills = await btn.locator('svg path').evaluateAll(ps => ps.map(p => (p.getAttribute('fill') || '').toUpperCase()));
      expect(fills.sort()).toEqual(['#34A853', '#4285F4', '#EA4335', '#FBBC05']);
      const box = await btn.boundingBox();
      expect(box!.height, 'tap target height').toBeGreaterThanOrEqual(40);
    });
  }

  for (const lang of ['et', 'en', 'ru']) {
    test(`/auth/google/start (lang=${lang}) redirects to accounts.google.com with this host's callback`, async ({ request }, ti) => {
      const { hostname } = hostInfo(ti);
      const res = await request.get(`/auth/google/start?lang=${lang}`, { maxRedirects: 0 });
      expect(res.status(), 'start must redirect (404 = Google not enabled on this target)').toBe(302);
      const loc = new URL(res.headers()['location']);
      expect(loc.origin + loc.pathname).toMatch(/^https:\/\/accounts\.google\.com\//);
      const q = loc.searchParams;
      expect(q.get('redirect_uri')).toBe(`https://${hostname}/auth/google/callback`);
      expect(q.get('response_type')).toBe('code');
      expect(q.get('scope')).toContain('openid');
      expect(q.get('scope')).toContain('email');
      expect(q.get('client_id'), 'client_id present').toBeTruthy();
      expect(q.get('state')!.length).toBeGreaterThan(16);
      expect(q.get('code_challenge_method')).toBe('S256');
      expect(q.get('hl')).toBe(lang);
      expect(res.headers()['cache-control'] || '').toMatch(/no-store/);
      const cookie = (res.headers()['set-cookie'] || '').toLowerCase();
      expect(cookie).toContain('httponly');
    });
  }

  test('callback with a missing or forged state never signs anyone in', async ({ request, page, context }, ti) => {
    const { lang } = hostInfo(ti);
    for (const q of ['', '?code=forged&state=forged', '?error=access_denied']) {
      const res = await request.get('/auth/google/callback' + q, { maxRedirects: 0 });
      expect(res.status(), q).not.toBe(500);
      expect(res.headers()['set-cookie'] || '', q).not.toMatch(/jv_session=[^;]+;/);
    }
    await page.goto('/auth/google/callback?code=forged&state=forged');
    expect((await context.cookies()).some(c => c.name === 'jv_session' && c.value)).toBe(false);
    await page.goto(`/${lang}/parents`);
    await expect(page.locator('.gatecard')).toBeVisible();
  });
});
