import { test, expect, ANON, hostInfo, isMobile, isStaging, demoEmail, register, deleteAccount } from './helpers';
import { adminToken } from './admin-cookie';

// Admin area: only kaljuvee@gmail.com (ADMIN_EMAILS) gets in, through Google sign-in. No parent session ever grants it.
// A real Google login needs Julian, so the allowlist logic is tested with cookies signed like the server signs them
// (needs STAGING_SESSION_SECRET) and with forged / tampered / wrong-secret cookies.
const ADMIN = 'kaljuvee@gmail.com';
const SECRET = process.env.STAGING_SESSION_SECRET || '';
const API = ['/admin/api/stats', '/admin/api/calls', '/admin/api/calls/some-id', '/admin/api/topics'];
const PAGES = ['/admin', '/admin/calls', '/admin/topics', '/admin/calls/some-id'];

test.use({ storageState: ANON });
test.beforeEach(async ({ request }, ti) => {
  test.skip(isMobile(ti), 'desktop only: server-side checks');
  const r = await request.get('/admin/api/stats', { maxRedirects: 0 });
  test.skip(!isStaging(ti) && r.status() === 404, 'admin area not deployed to production yet');
});

test.describe('[admin] allowlist and guards', () => {
  test('logged out: every admin API returns 401 JSON', async ({ request }) => {
    for (const p of API) {
      const r = await request.get(p, { maxRedirects: 0 });
      expect(r.status(), p).toBe(401);
      expect(r.headers()['content-type'] || '', p).toContain('application/json');
    }
    for (const p of ['/admin/api/classify', '/admin/classify', '/admin/logout']) {
      const r = await request.post(p, { maxRedirects: 0 });
      expect(r.status(), 'POST ' + p).toBeGreaterThanOrEqual(401);
      expect(r.status(), 'POST ' + p).not.toBe(404);
      expect(r.status()).toBeLessThan(500);
    }
    for (const p of ['/admin/api/unknown', '/admin/api/stats/../x']) {
      const r = await request.get(p, { maxRedirects: 0 });
      expect([401, 404]).toContain(r.status());
    }
  });

  test('logged out: admin pages never render; they go to Google admin sign-in or are refused', async ({ request }) => {
    for (const p of PAGES) {
      const r = await request.get(p, { maxRedirects: 0 });
      expect([302, 403], p).toContain(r.status());
      if (r.status() === 302) expect(r.headers()['location'], p).toMatch(/\/auth\/google\/start\?mode=admin/);
      expect(r.headers()['cache-control'] || '', p).toContain('no-store');
      expect(await r.text()).not.toMatch(/Dashboard|transcript/i);
    }
  });

  test('admin responses are noindex, no-store, not frameable; robots disallows /admin; sitemap omits it', async ({ request }) => {
    const r = await request.get('/admin/api/stats', { maxRedirects: 0 });
    expect(r.headers()['x-frame-options']).toBe('DENY');
    expect(r.headers()['x-robots-tag'] || '').toContain('noindex');
    expect(r.headers()['cache-control'] || '').toContain('no-store');
    expect(await (await request.get('/robots.txt')).text()).toMatch(/Disallow:\s*\/admin/);
    expect(await (await request.get('/sitemap.xml')).text()).not.toContain('/admin');
  });

  test('a parent session (email + password) never opens admin, not even with the admin\'s own address', async ({ page, context }, ti) => {
    test.skip(!isStaging(ti), 'registers an account named like the admin: staging only');
    const { lang } = hostInfo(ti);
    for (const email of [demoEmail('notadmin'), ADMIN]) {
      await context.clearCookies();
      try {
        await register(page, lang, email);
      } catch { test.skip(true, 'could not register ' + email); }
      for (const p of PAGES) {
        const r = await page.request.get(p, { maxRedirects: 0 });
        expect(r.status(), email + ' ' + p).toBe(403);
        expect(r.status()).not.toBe(200);
      }
      for (const p of API) expect((await page.request.get(p, { maxRedirects: 0 })).status(), email + ' ' + p).toBe(401);
      await deleteAccount(page, lang);
    }
  });

  test('Google sign-in for admin is started with mode=admin and uses this host\'s callback', async ({ request }, ti) => {
    const { hostname } = hostInfo(ti);
    const r = await request.get('/auth/google/start?mode=admin', { maxRedirects: 0 });
    expect(r.status(), 'Google must be enabled for admin sign-in').toBe(302);
    const loc = new URL(r.headers()['location']);
    expect(loc.hostname).toBe('accounts.google.com');
    expect(loc.searchParams.get('redirect_uri')).toBe('https://' + hostname + '/auth/google/callback');
  });

  test.describe('forged and signed cookies (staging, needs STAGING_SESSION_SECRET)', () => {
    test.beforeEach(({}, ti) => { test.skip(!isStaging(ti) || !SECRET, 'staging with STAGING_SESSION_SECRET only'); });
    const get = (request: any, token: string, p: string) => request.get(p, { maxRedirects: 0, headers: { Cookie: 'jv_admin=' + token } });

    test('correctly signed cookie for the allowlisted address gets in (dashboard + APIs)', async ({ request }) => {
      const tok = adminToken(SECRET, ADMIN);
      for (const p of ['/admin/api/stats', '/admin/api/calls', '/admin/api/topics']) {
        const r = await get(request, tok, p);
        expect(r.status(), p).toBe(200);
        expect(r.headers()['content-type']).toContain('application/json');
      }
      const page = await get(request, tok, '/admin');
      expect(page.status()).toBe(200);
      expect(await page.text()).toMatch(/Dashboard|dashboard/);
    });

    test('correctly signed cookies for any OTHER address are refused (403), including look-alikes', async ({ request }) => {
      const others = ['someone@gmail.com', 'minu@predictivelabs.ai', 'kaljuvee@gmail.co', 'kaljuvee@gmail.com.evil.com', 'kaljuvee+admin@gmail.com',
        'xkaljuvee@gmail.com', 'kaljuvee@googlemail.com', 'kaljuvee@gmail.com@evil.com', '@gmail.com', 'admin@jouluvana.tv'];
      for (const e of others) {
        const tok = adminToken(SECRET, e);
        for (const p of API) { const r = await get(request, tok, p); expect(r.status(), e + ' ' + p).toBe(403); }
        for (const p of PAGES) { const r = await get(request, tok, p); expect(r.status(), e + ' ' + p).toBe(403); }
      }
    });

    test('tampered, wrong-secret, expired and malformed cookies are refused', async ({ request }) => {
      const now = Math.floor(Date.now() / 1000);
      const good = adminToken(SECRET, ADMIN);
      const [b, exp, sig] = good.split('.');
      const bad: Record<string, string> = {
        'wrong secret': adminToken('not-the-secret', ADMIN),
        'expired': adminToken(SECRET, ADMIN, now - 60),
        'exp extended without re-signing': b + '.' + (now + 999999) + '.' + sig,
        'email swapped under a valid signature': Buffer.from('someone@gmail.com').toString('base64url') + '.' + exp + '.' + sig,
        'signature truncated': b + '.' + exp + '.' + sig.slice(0, 20),
        'empty signature': b + '.' + exp + '.',
        'two parts': b + '.' + exp,
        'garbage': 'AAAA.BBBB.CCCC',
        'alg-none style': b + '.' + exp + '.none',
      };
      for (const [name, tok] of Object.entries(bad)) {
        for (const p of API) {
          const r = await get(request, tok, p);
          expect(r.status(), name + ' ' + p).toBe(401);
        }
        const pg = await get(request, tok, '/admin');
        expect([302, 403], name).toContain(pg.status());
      }
    });

    test('admin cookie is scoped to /admin: it opens nothing in the parents or child areas', async ({ request }, ti) => {
      const { lang } = hostInfo(ti);
      const tok = adminToken(SECRET, ADMIN);
      const r = await request.get('/' + lang + '/parents/calls', { maxRedirects: 0, headers: { Cookie: 'jv_admin=' + tok } });
      expect(r.status()).toBe(302);
      const x = await request.get('/' + lang + '/parents/export', { maxRedirects: 0, headers: { Cookie: 'jv_admin=' + tok, Accept: 'application/json' } });
      expect(x.status()).toBe(401);
    });

    test('classify needs CSRF even for a valid admin', async ({ request }) => {
      const tok = adminToken(SECRET, ADMIN);
      const r = await request.post('/admin/api/classify', { maxRedirects: 0, headers: { Cookie: 'jv_admin=' + tok } });
      expect(r.status()).toBe(403);
    });
  });
});
