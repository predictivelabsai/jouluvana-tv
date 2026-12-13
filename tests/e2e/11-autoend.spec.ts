import { test, expect, hostInfo, freshParent, csrfOf, startCallApi, turnApi, endCallApi, isMobile, isStaging } from './helpers';

// Abandoned calls stop burning minutes: 20 s after the browser disconnects, 45 s after the start if no browser ever connects.
// "open" is probed with an empty turn: 200 while the call is open, 409 once it has ended. It sends nothing to the model.
test.describe('[autoend] abandoned calls end by themselves (staging, mock calls)', () => {
  test.beforeEach(({}, ti) => { test.skip(!isStaging(ti) || isMobile(ti), 'staging + desktop only'); });

  test('no browser ever connects: ended about 45 s after the start', async ({ page }, ti) => {
    test.setTimeout(120_000);
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'auto1', ['Demo H']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      const csrf = await csrfOf(page);
      const s = await startCallApi(page, lang, kids[0].id, csrf);
      expect(s.status).toBe(200);
      const t0 = Date.now(), id = s.json.call_id;
      expect((await turnApi(page, id, '', csrf)).status, 'open right after the start').toBe(200);
      let closedAt = 0;
      while (Date.now() - t0 < 80_000) {
        await page.waitForTimeout(2500);
        if ((await turnApi(page, id, '', csrf)).status === 409) { closedAt = (Date.now() - t0) / 1000; break; }
      }
      expect(closedAt, 'seconds until the call closed (0 = never)').toBeGreaterThan(40);
      expect(closedAt).toBeLessThan(55);
    } finally { await cleanup(); }
  });

  test('browser connects then disconnects: ended about 20 s after the disconnect, not before', async ({ page }, ti) => {
    test.setTimeout(120_000);
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'auto2', ['Demo I']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      const csrf = await csrfOf(page);
      const s = await startCallApi(page, lang, kids[0].id, csrf);
      expect(s.status).toBe(200);
      const id = s.json.call_id;
      await page.evaluate((cid) => new Promise<void>((res, rej) => {
        const ws = new WebSocket(location.origin.replace('http', 'ws') + '/api/calls/' + cid + '/ws');
        (window as any).__ws = ws; ws.onopen = () => res(); ws.onerror = () => rej(new Error('ws failed'));
      }), id);
      // stays open well past the 45 s "never connected" limit while the browser is attached
      await page.waitForTimeout(50_000);
      expect((await turnApi(page, id, '', csrf)).status, 'still open at +50 s with the browser attached').toBe(200);
      await page.evaluate(() => (window as any).__ws.close());
      const t1 = Date.now();
      await page.waitForTimeout(8000);
      expect((await turnApi(page, id, '', csrf)).status, '8 s after disconnect: still open').toBe(200);
      let closedAt = 0;
      while (Date.now() - t1 < 40_000) {
        await page.waitForTimeout(2000);
        if ((await turnApi(page, id, '', csrf)).status === 409) { closedAt = (Date.now() - t1) / 1000; break; }
      }
      expect(closedAt, 'seconds after disconnect until closed (0 = never)').toBeGreaterThan(17);
      expect(closedAt).toBeLessThan(30);
    } finally { await cleanup(); }
  });

  test('hanging up ends the call immediately', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'auto3', ['Demo J']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      const csrf = await csrfOf(page);
      const s = await startCallApi(page, lang, kids[0].id, csrf);
      expect(await endCallApi(page, s.json.call_id, csrf)).toBe(204);
      expect((await turnApi(page, s.json.call_id, '', csrf)).status).toBe(409);
    } finally { await cleanup(); }
  });
});
