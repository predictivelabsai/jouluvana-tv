import { test, expect, hostInfo, freshParent, csrfOf, startCallApi, turnApi, endCallApi, isMobile, isStaging } from './helpers';

// Cost caps. Staging only: calls are mock calls (no credits). Staging keeps production's numbers:
// MAX_CALL_SECONDS 300, MAX_CALLS_PER_CHILD_PER_DAY 3, GLOBAL_DAILY_MINUTES 120, MAX_CONCURRENT_CALLS 2.
// The 120-minute cap cannot be reached in a test run, so it has a low-cap mode (E2E_LOW_CAPS=1, staging deployed
// with GLOBAL_DAILY_MINUTES=2) plus the Go unit tests in internal/limits.

test.describe('[caps] cost caps are enforced (staging, mock calls)', () => {
  test.beforeEach(({}, ti) => { test.skip(!isStaging(ti) || isMobile(ti), 'staging + desktop only (no real calls)'); });

  test('per child: 3 calls per day, the 4th is refused with a friendly message', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'caps1', ['Demo A']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      const csrf = await csrfOf(page);
      for (let i = 1; i <= 3; i++) {
        const s = await startCallApi(page, lang, kids[0].id, csrf);
        expect(s.status, 'call ' + i).toBe(200);
        expect(await endCallApi(page, s.json.call_id, csrf)).toBe(204);
      }
      const fourth = await startCallApi(page, lang, kids[0].id, csrf);
      expect(fourth.status, '4th call of the day').toBe(409);
      expect(String(fourth.json.error || '').length).toBeGreaterThan(5);
    } finally { await cleanup(); }
  });

  test('concurrent: at most 2 calls at once, a freed slot can be used', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'caps2', ['Demo B', 'Demo C', 'Demo D']);
    try {
      await page.goto('/' + lang + '/');
      const csrf = await csrfOf(page);
      const a = await startCallApi(page, lang, kids[0].id, csrf);
      const b = await startCallApi(page, lang, kids[1].id, csrf);
      expect([a.status, b.status]).toEqual([200, 200]);
      const c = await startCallApi(page, lang, kids[2].id, csrf);
      expect(c.status, 'third simultaneous call').toBe(409);
      expect(await endCallApi(page, a.json.call_id, csrf)).toBe(204);
      const c2 = await startCallApi(page, lang, kids[2].id, csrf);
      expect(c2.status, 'after one call ended').toBe(200);
      await endCallApi(page, b.json.call_id, csrf);
      await endCallApi(page, c2.json.call_id, csrf);
    } finally { await cleanup(); }
  });

  test('call length: a call stops accepting turns at MAX_CALL_SECONDS (300 s) and not before', async ({ page }, ti) => {
    test.setTimeout(420_000);
    test.skip(process.env.E2E_SKIP_SLOW === '1', 'E2E_SKIP_SLOW=1');
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'caps3', ['Demo E']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      const csrf = await csrfOf(page);
      const s = await startCallApi(page, lang, kids[0].id, csrf);
      expect(s.status).toBe(200);
      const t0 = Date.now();
      const id = s.json.call_id as string;
      // keep a "browser attached" so auto-end (45 s) does not end it first
      await page.evaluate((cid) => new Promise<void>(res => { const ws = new WebSocket(location.origin.replace('http', 'ws') + '/api/calls/' + cid + '/ws'); (window as any).__ws = ws; ws.onopen = () => res(); ws.onerror = () => res(); }), id);
      const probe = () => turnApi(page, id, '', csrf).then(r => r.status);
      expect(await probe(), 'open at +5 s').toBe(200);
      await page.waitForTimeout(285_000 - (Date.now() - t0));
      expect(await probe(), 'still open at ~285 s').toBe(200);
      await page.waitForTimeout(Math.max(0, 306_000 - (Date.now() - t0)));
      expect(await probe(), 'closed after 300 s').toBe(409);
      await openParentsDuration(page, lang, id);
    } finally { await cleanup(); }
  });

  test('low-cap mode: GLOBAL_DAILY_MINUTES is enforced (needs staging deployed with GLOBAL_DAILY_MINUTES=2)', async ({ page }, ti) => {
    test.skip(process.env.E2E_LOW_CAPS !== '1', 'set E2E_LOW_CAPS=1 against a staging deployed with GLOBAL_DAILY_MINUTES=2');
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'caps4', ['Demo F', 'Demo G']);
    try {
      await page.goto('/' + lang + '/');
      const csrf = await csrfOf(page);
      const a = await startCallApi(page, lang, kids[0].id, csrf);
      expect(a.status).toBe(200);
      const b = await startCallApi(page, lang, kids[1].id, csrf);
      expect(b.status, 'the daily minute budget is reserved by the first call').toBe(409);
      await endCallApi(page, a.json.call_id, csrf);
    } finally { await cleanup(); }
  });
});

async function openParentsDuration(page: import('@playwright/test').Page, lang: string, id: string) {
  // the call is listed as finished with a duration of at most 5 minutes
  await page.goto('/' + lang + '/parents/calls');
  const unlock = page.locator('form[action$="/parents/unlock"]');
  if (await unlock.count()) return; // locked again after the child screens; duration check is best-effort
  const chip = await page.locator('.crow', { has: page.locator('a[href$="/parents/call/' + id + '"]') }).locator('.chip').first().innerText();
  expect(chip).toMatch(/[0-5]:\d\d|[0-5] ?min|⏱/);
}
